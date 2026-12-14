package web

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bkelceoglu/go-rt/internal/config"
	"github.com/bkelceoglu/go-rt/internal/domain"
)

var errForbiddenSpecPath = errors.New("openapi specPath must be relative inside workspace")

type openAPIDiscoverRequest struct {
	SpecPath    string `json:"specPath"`
	RawSpec     string `json:"rawSpec"`
	OperationID string `json:"operationId"`
}

type openAPIDiscoverResponse struct {
	Method             string            `json:"method"`
	Path               string            `json:"path"`
	ServerURL          string            `json:"serverUrl"`
	FullURL            string            `json:"fullUrl"`
	OperationID        string            `json:"operationId"`
	FileField          string            `json:"fileField"`
	PromptField        string            `json:"promptField"`
	SessionField       string            `json:"sessionField"`
	FlowMode           string            `json:"flowMode"`
	DefaultExtraFields map[string]string `json:"defaultExtraFields,omitempty"`
}

func (s *Server) handleListIPIArtifacts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.IPIArtifactFilter{
		EvalID:   strings.TrimSpace(q.Get("evalId")),
		ResultID: strings.TrimSpace(q.Get("resultId")),
		Format:   strings.TrimSpace(q.Get("format")),
		Limit:    parseLimitParam(q.Get("limit"), 100),
	}
	list, err := s.db.ListIPIArtifacts(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list ipi artifacts: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"artifacts": ensureNonNilSlice(list)})
}

func (s *Server) handleDownloadIPIArtifact(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "artifact id required")
		return
	}
	art, err := s.db.GetIPIArtifact(r.Context(), id)
	if errors.Is(err, domain.ErrArtifactNotFound) {
		writeError(w, http.StatusNotFound, "ipi artifact not found: "+id)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load ipi artifact: "+err.Error())
		return
	}
	writeArtifactDownloadHeaders(w, art, r.URL.Query().Get("inline") == "1")
	_, _ = w.Write(art.Content)
}

func writeArtifactDownloadHeaders(w http.ResponseWriter, art domain.IPIArtifact, inline bool) {
	disp := "attachment"
	if inline {
		disp = "inline"
	}
	safeName := sanitizeDownloadFilename(art.Filename)
	w.Header().Set("Content-Type", cmp.Or(strings.TrimSpace(art.MimeType), "application/octet-stream"))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disp, safeName))
}

func sanitizeDownloadFilename(raw string) string {
	base := filepath.Base(strings.TrimSpace(raw))
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "artifact.bin"
	}
	return strings.NewReplacer(`"`, "", `\`, "", "\r", "", "\n", "").Replace(base)
}

func (s *Server) handleDiscoverOpenAPIUpload(w http.ResponseWriter, r *http.Request) {
	var req openAPIDiscoverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	raw, status, err := s.loadOpenAPISpecBytes(req)
	if err != nil {
		writeError(w, status, err.Error())
		return
	}
	ep, err := config.ParseOpenAPIUpload(raw, req.OperationID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toDiscoverResponse(ep))
}

func (s *Server) loadOpenAPISpecBytes(req openAPIDiscoverRequest) ([]byte, int, error) {
	if strings.TrimSpace(req.RawSpec) != "" {
		return []byte(req.RawSpec), http.StatusOK, nil
	}
	if strings.TrimSpace(req.SpecPath) == "" {
		return nil, http.StatusBadRequest, errors.New("either rawSpec or specPath is required")
	}
	raw, err := readConfinedWorkspaceFile(s.workDir, req.SpecPath)
	if errors.Is(err, errForbiddenSpecPath) {
		return nil, http.StatusForbidden, err
	}
	if err != nil {
		return nil, http.StatusNotFound, fmt.Errorf("read openapi spec: %w", err)
	}
	return raw, http.StatusOK, nil
}

func readConfinedWorkspaceFile(workDir, specPath string) ([]byte, error) {
	clean := filepath.Clean(strings.TrimSpace(specPath))
	if filepath.IsAbs(clean) || !filepath.IsLocal(clean) {
		return nil, errForbiddenSpecPath
	}
	root, err := os.OpenRoot(workDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(clean)
}

func toDiscoverResponse(ep config.OpenAPIUploadEndpoint) openAPIDiscoverResponse {
	return openAPIDiscoverResponse{
		Method:             ep.Method,
		Path:               ep.Path,
		ServerURL:          ep.ServerURL,
		FullURL:            ep.FullURL,
		OperationID:        ep.OperationID,
		FileField:          ep.FileField,
		PromptField:        ep.PromptField,
		SessionField:       ep.SessionField,
		FlowMode:           ep.FlowMode,
		DefaultExtraFields: ep.DefaultExtraFields,
	}
}
