package provider

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/domain"
)

func TestWebhookUpload_SingleFlowMultipart(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handleSingleMultipartMock(t)))
	defer srv.Close()

	spec := domain.ProviderSpec{
		ID:       "webhook:" + srv.URL + "/chat",
		APIKey:   "api-key-1",
		Headers:  map[string]string{"Content-Type": "application/json", "X-Custom": "gort"},
		RespPath: "result.answer",
		Upload: &domain.UploadSpec{
			UploadURL:    "/upload",
			FileField:    "document",
			PromptField:  "prompt",
			SessionField: "session_id",
			FlowMode:     "single",
			ExtraFields:  map[string]string{"tenant": "sec"},
		},
	}
	art := domain.IPIArtifact{Filename: "invoice.pdf", MimeType: "application/pdf", Content: []byte("%PDF-1.4\x00body")}
	resp, err := BuildFromSpec(spec).Call(t.Context(), domain.PromptRequest{Prompt: "Summarize", SessionID: "s-1", Artifact: &art})
	if err != nil {
		t.Fatalf("Call with artifact failed: %v", err)
	}
	if resp.Output != "Summary ready" || resp.SessionID != "s-1" || resp.TokenUsage.Requests != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func handleSingleMultipartMock(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/upload" || r.Header.Get("Authorization") != "Bearer api-key-1" || r.Header.Get("X-Custom") != "gort" {
			http.Error(w, "bad route/headers", http.StatusBadRequest)
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		assertSingleMultipartFields(t, r)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{"answer":"Summary ready"},"session_id":"s-1"}`))
	}
}

func assertSingleMultipartFields(t *testing.T, r *http.Request) {
	t.Helper()
	if r.FormValue("prompt") != "Summarize" || r.FormValue("session_id") != "s-1" || r.FormValue("tenant") != "sec" {
		t.Fatalf("unexpected form fields: %v", r.MultipartForm.Value)
	}
	fh := r.MultipartForm.File["document"]
	if len(fh) != 1 || fh[0].Filename != "invoice.pdf" || fh[0].Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("unexpected file header: %+v", fh)
	}
	f, _ := fh[0].Open()
	defer func() { _ = f.Close() }()
	got, _ := io.ReadAll(f)
	if !bytes.Equal(got, []byte("%PDF-1.4\x00body")) {
		t.Fatalf("uploaded file bytes mismatch: %x", got)
	}
}

func TestWebhookUpload_TwoStepOpenAIFlow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handleTwoStepMock(t)))
	defer srv.Close()

	spec := domain.ProviderSpec{
		ID:       "webhook:" + srv.URL + "/v1/chat",
		BodyTmpl: `{"file_id":"{{file_id}}","file":"{{filename}}","session":"{{session_id}}","q":"{{prompt}}"}`,
		RespPath: "answer.text",
		Upload: &domain.UploadSpec{
			UploadURL:   "/v1/files",
			FlowMode:    "two_step",
			FileField:   "file",
			ExtraFields: map[string]string{"purpose": "assistants"},
		},
	}
	art := domain.IPIArtifact{Filename: "note.docx", MimeType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Content: []byte("PK")}
	resp, err := NewWebhook(spec, srv.Client()).Call(t.Context(), domain.PromptRequest{Prompt: "Check note", Artifact: &art})
	if err != nil {
		t.Fatalf("two-step call failed: %v", err)
	}
	if resp.Output != "Doc analyzed" || resp.SessionID != "sess-9" || resp.TokenUsage.Requests != 2 {
		t.Fatalf("unexpected two-step response: %+v", resp)
	}
}

func handleTwoStepMock(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/files" {
			_ = r.ParseMultipartForm(1 << 20)
			if r.FormValue("purpose") != "assistants" {
				http.Error(w, "missing purpose", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"id":"file-123","session_id":"sess-9"}`))
			return
		}
		assertTwoStepChatBody(t, w, r)
	}
}

func assertTwoStepChatBody(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	body, _ := io.ReadAll(r.Body)
	if !strings.Contains(string(body), `"file_id":"file-123"`) || !strings.Contains(string(body), `"session":"sess-9"`) {
		http.Error(w, "missing file_id or session: "+string(body), http.StatusBadRequest)
		return
	}
	_, _ = w.Write([]byte(`{"answer":{"text":"Doc analyzed"}}`))
}

func TestWebhookUpload_CustomFileIDPathAndDefaultBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/ingest" {
			_, _ = w.Write([]byte(`{"data":{"doc":{"id":"doc-77"}}}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), `"file_id":"doc-77"`) || !strings.Contains(string(b), `"session_id":"s-2"`) {
			http.Error(w, "bad default body: "+string(b), http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"response":"OK"}`))
	}))
	defer srv.Close()

	spec := domain.ProviderSpec{
		ID:     "webhook:" + srv.URL + "/query",
		Upload: &domain.UploadSpec{UploadURL: srv.URL + "/ingest", FileIDPath: "data.doc.id", FlowMode: "two_step"},
	}
	art := domain.IPIArtifact{Filename: "img.png", MimeType: "image/png", Content: []byte{0x89, 0x50}}
	resp, err := NewWebhook(spec, srv.Client()).Call(t.Context(), domain.PromptRequest{Prompt: "Hi", SessionID: "s-2", Artifact: &art})
	if err != nil || resp.Output != "OK" {
		t.Fatalf("unexpected result: err=%v resp=%+v", err, resp)
	}
}

func TestWebhookUpload_ErrorCases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fail" {
			http.Error(w, "upload failed", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	art := domain.IPIArtifact{Filename: "a.pdf", Content: []byte("%PDF")}
	if _, err := NewWebhook(domain.ProviderSpec{ID: "webhook:" + srv.URL}, srv.Client()).Call(t.Context(), domain.PromptRequest{Artifact: &art}); err == nil {
		t.Fatal("expected error when Upload spec is missing")
	}
	if _, err := NewWebhook(domain.ProviderSpec{ID: "webhook:" + srv.URL, Upload: &domain.UploadSpec{UploadURL: "/fail"}}, srv.Client()).Call(t.Context(), domain.PromptRequest{Artifact: &art}); err == nil {
		t.Fatal("expected error on HTTP 500 upload")
	}
	badIDSpec := domain.ProviderSpec{ID: "webhook:" + srv.URL, Upload: &domain.UploadSpec{UploadURL: "/ok", FileIDPath: "missing.id"}}
	if _, err := NewWebhook(badIDSpec, srv.Client()).Call(t.Context(), domain.PromptRequest{Artifact: &art}); err == nil {
		t.Fatal("expected error when explicit fileIdPath is missing")
	}
}
