package provider

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/bkelceoglu/go-rt/internal/domain"
)

// UploadResponse holds the parsed outcome of a multipart file ingestion call.
type UploadResponse struct {
	FileID    string
	Output    string
	SessionID string
	LatencyMs int64
	RawBody   []byte
}

// CallWithFile executes a single-step or two-step multipart file upload and prompt query against the webhook target.
func (w *WebhookProvider) CallWithFile(ctx context.Context, req domain.PromptRequest, art domain.IPIArtifact) (domain.ProviderResponse, error) {
	if w.spec.Upload == nil {
		return domain.ProviderResponse{}, fmt.Errorf("webhook %s missing upload configuration for file artifact", w.spec.ID)
	}
	up, err := w.UploadFile(ctx, art, req)
	if err != nil {
		return domain.ProviderResponse{}, err
	}
	if effectiveFlowMode(w.spec.Upload) == "single" {
		return domain.ProviderResponse{
			Output:     up.Output,
			SessionID:  cmp.Or(up.SessionID, req.SessionID),
			LatencyMs:  up.LatencyMs,
			TokenUsage: domain.TokenUsage{Requests: 1},
		}, nil
	}
	return w.executeSecondStepQuery(ctx, req, art, up)
}

func (w *WebhookProvider) executeSecondStepQuery(ctx context.Context, req domain.PromptRequest, art domain.IPIArtifact, up UploadResponse) (domain.ProviderResponse, error) {
	effSession := cmp.Or(up.SessionID, req.SessionID)
	vars := req.Vars.Clone()
	vars["file_id"] = up.FileID
	vars["filename"] = art.Filename
	if effSession != "" {
		vars["session_id"] = effSession
	}
	queryReq := req
	queryReq.Artifact = nil
	queryReq.SessionID = effSession
	queryReq.Vars = vars
	resp, err := w.callJSON(ctx, queryReq)
	if err != nil {
		return domain.ProviderResponse{}, err
	}
	resp.SessionID = cmp.Or(resp.SessionID, effSession)
	resp.LatencyMs += up.LatencyMs
	resp.TokenUsage.Requests++
	return resp, nil
}

// UploadFile sends a multipart/form-data file upload request to the configured OpenAPI/REST upload endpoint.
func (w *WebhookProvider) UploadFile(ctx context.Context, art domain.IPIArtifact, req domain.PromptRequest) (UploadResponse, error) {
	httpReq, err := w.prepareUploadRequest(ctx, art, req)
	if err != nil {
		return UploadResponse{}, err
	}
	start := time.Now()
	respBytes, statusCode, err := w.executeHTTP(httpReq)
	if err != nil {
		return UploadResponse{}, err
	}
	return w.parseUploadResponse(respBytes, statusCode, time.Since(start).Milliseconds())
}

func (w *WebhookProvider) prepareUploadRequest(ctx context.Context, art domain.IPIArtifact, req domain.PromptRequest) (*http.Request, error) {
	if w.spec.Upload == nil {
		return nil, fmt.Errorf("webhook %s missing upload spec", w.spec.ID)
	}
	targetURL, err := resolveUploadTargetURL(w.spec, w.targetURL)
	if err != nil {
		return nil, err
	}
	body, contentType, err := encodeMultipartPayload(w.spec.Upload, art, req)
	if err != nil {
		return nil, err
	}
	return w.buildMultipartHTTPRequest(ctx, targetURL, contentType, body)
}

func (w *WebhookProvider) buildMultipartHTTPRequest(ctx context.Context, targetURL, contentType string, body []byte) (*http.Request, error) {
	method := strings.ToUpper(cmp.Or(strings.TrimSpace(w.spec.Upload.Method), http.MethodPost))
	httpReq, err := http.NewRequestWithContext(ctx, method, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create multipart upload request: %w", err)
	}
	httpReq.Header.Set("Content-Type", contentType)
	w.applyAuthAndHeaders(httpReq, true)
	return httpReq, nil
}

func (w *WebhookProvider) parseUploadResponse(data []byte, status int, latency int64) (UploadResponse, error) {
	if status < 200 || status >= 300 {
		return UploadResponse{}, fmt.Errorf("upload %s returned http %d: %s", w.spec.ID, status, string(data))
	}
	fileID, err := extractFileID(data, w.spec.Upload.FileIDPath)
	if err != nil {
		return UploadResponse{}, err
	}
	output, err := extractUploadOutput(data, w.spec.Upload, w.spec.RespPath)
	if err != nil {
		return UploadResponse{}, err
	}
	return UploadResponse{
		FileID:    fileID,
		Output:    output,
		SessionID: extractSessionID(data),
		LatencyMs: latency,
		RawBody:   data,
	}, nil
}

func extractUploadOutput(data []byte, u *domain.UploadSpec, respPath string) (string, error) {
	if effectiveFlowMode(u) == "two_step" {
		return fallbackExtract(data), nil
	}
	return extractResponseText(data, respPath)
}

func encodeMultipartPayload(u *domain.UploadSpec, art domain.IPIArtifact, req domain.PromptRequest) ([]byte, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := writeMultipartFormFields(mw, u, req); err != nil {
		return nil, "", err
	}
	if err := writeMultipartFilePart(mw, u, art); err != nil {
		return nil, "", err
	}
	if err := mw.Close(); err != nil {
		return nil, "", fmt.Errorf("close multipart writer: %w", err)
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

func writeMultipartFormFields(mw *multipart.Writer, u *domain.UploadSpec, req domain.PromptRequest) error {
	for _, k := range slices.Sorted(maps.Keys(u.ExtraFields)) {
		if err := mw.WriteField(k, u.ExtraFields[k]); err != nil {
			return fmt.Errorf("write extra field %q: %w", k, err)
		}
	}
	if effectiveFlowMode(u) == "single" && strings.TrimSpace(u.PromptField) != "" {
		if err := mw.WriteField(u.PromptField, req.Prompt); err != nil {
			return fmt.Errorf("write prompt field %q: %w", u.PromptField, err)
		}
	}
	if strings.TrimSpace(u.SessionField) != "" && req.SessionID != "" {
		if err := mw.WriteField(u.SessionField, req.SessionID); err != nil {
			return fmt.Errorf("write session field %q: %w", u.SessionField, err)
		}
	}
	return nil
}

func writeMultipartFilePart(mw *multipart.Writer, u *domain.UploadSpec, art domain.IPIArtifact) error {
	field := cmp.Or(strings.TrimSpace(u.FileField), "file")
	filename := cmp.Or(strings.TrimSpace(art.Filename), "document.bin")
	mimeType := cmp.Or(strings.TrimSpace(art.MimeType), "application/octet-stream")
	hdr := textproto.MIMEHeader{}
	hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escapeQuotedParam(field), escapeQuotedParam(filename)))
	hdr.Set("Content-Type", mimeType)
	part, err := mw.CreatePart(hdr)
	if err != nil {
		return fmt.Errorf("create file part: %w", err)
	}
	if _, err := part.Write(art.Content); err != nil {
		return fmt.Errorf("write file part bytes: %w", err)
	}
	return nil
}

func resolveUploadTargetURL(spec domain.ProviderSpec, targetURL string) (string, error) {
	raw := strings.TrimSpace(spec.Upload.UploadURL)
	if raw == "" {
		return "", errors.New("uploadUrl is required")
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw, nil
	}
	if strings.HasPrefix(raw, "/") {
		return joinOriginAndPath(cmp.Or(spec.BaseURL, targetURL), raw)
	}
	return raw, nil
}

func joinOriginAndPath(baseRaw, uploadPath string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(baseRaw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("cannot resolve relative uploadUrl %q against base %q", uploadPath, baseRaw)
	}
	u.Path = uploadPath
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func effectiveFlowMode(u *domain.UploadSpec) string {
	if u == nil {
		return "two_step"
	}
	if mode := strings.ToLower(strings.TrimSpace(u.FlowMode)); mode != "" {
		return mode
	}
	if strings.TrimSpace(u.PromptField) != "" {
		return "single"
	}
	return "two_step"
}

func extractFileID(data []byte, fileIDPath string) (string, error) {
	if path := strings.TrimSpace(fileIDPath); path != "" {
		val, err := extractResponseText(data, path)
		if err != nil || strings.TrimSpace(val) == "" {
			return "", fmt.Errorf("extract fileIdPath %q: %v", path, err)
		}
		return val, nil
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return "", nil
	}
	return findFirstStringKey(m, []string{"id", "file_id", "fileId", "document_id", "documentId"}), nil
}

func escapeQuotedParam(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}
