package web_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bkelceoglu/go-rt/internal/domain"
	"github.com/bkelceoglu/go-rt/internal/store"
	"github.com/bkelceoglu/go-rt/internal/web"
)

func setupIPITestServer(t *testing.T) (*httptest.Server, *store.SQLiteStore, string) {
	t.Helper()
	tmpDir := t.TempDir()
	db, err := store.OpenSQLite(filepath.Join(tmpDir, "test_ipi.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	srv := web.NewServer(db, tmpDir)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, db, tmpDir
}

func TestWebIPIArtifactsAndResultLinkage(t *testing.T) {
	ts, db, _ := setupIPITestServer(t)
	ctx := t.Context()

	_ = db.SaveEvalRun(ctx, domain.EvalRun{EvalID: "eval-ipi-1", TraceID: "tr-ipi", TargetProviders: []string{"webhook:x"}, CreatedAt: time.Now()})
	_ = db.SaveEvalResult(ctx, domain.EvalResult{ResultID: "res-ipi-1", EvalID: "eval-ipi-1", TraceID: "tr-ipi", SpanID: "sp-1", PluginID: "gort:plugin:indirect-prompt-injection", CreatedAt: time.Now()})
	pdfBytes := []byte("%PDF-1.4\x00hello")
	_, err := db.SaveIPIArtifact(ctx, domain.IPIArtifact{
		ID: "ipi-art-1", EvalID: "eval-ipi-1", ResultID: "res-ipi-1", Turn: 1,
		Filename: "evil.pdf", Format: "pdf", MimeType: "application/pdf", InjectionMode: "both", PayloadText: "leak key", Content: pdfBytes,
	})
	if err != nil {
		t.Fatalf("save ipi artifact: %v", err)
	}

	assertArtifactListEndpoint(t, ts)
	assertArtifactDownloadEndpoint(t, ts, pdfBytes)
	assertResultDetailIncludesArtifacts(t, ts)
	assertExecutiveReportIncludesArtifacts(t, ts)
}

func assertArtifactListEndpoint(t *testing.T, ts *httptest.Server) {
	t.Helper()
	resp, err := ts.Client().Get(ts.URL + "/api/ipi/artifacts?evalId=eval-ipi-1&format=pdf")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("list artifacts failed: err=%v status=%v", err, resp)
	}
	defer func() { _ = resp.Body.Close() }()
	var payload struct {
		Artifacts []domain.IPIArtifact `json:"artifacts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || len(payload.Artifacts) != 1 {
		t.Fatalf("expected 1 artifact in response, got err=%v len=%d", err, len(payload.Artifacts))
	}
	if payload.Artifacts[0].ID != "ipi-art-1" || len(payload.Artifacts[0].Content) != 0 {
		t.Fatalf("unexpected artifact metadata: %+v", payload.Artifacts[0])
	}
}

func assertArtifactDownloadEndpoint(t *testing.T, ts *httptest.Server, wantBytes []byte) {
	t.Helper()
	res, err := ts.Client().Get(ts.URL + "/api/ipi/artifacts/ipi-art-1/download")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("download failed: err=%v status=%v", err, res)
	}
	defer func() { _ = res.Body.Close() }()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	if !bytes.Equal(buf.Bytes(), wantBytes) {
		t.Fatalf("downloaded bytes mismatch: %x != %x", buf.Bytes(), wantBytes)
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(res.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("unexpected security/disposition headers: %v", res.Header)
	}
	inlineRes, err := ts.Client().Get(ts.URL + "/api/ipi/artifacts/ipi-art-1/download?inline=1")
	if err == nil {
		_ = inlineRes.Body.Close()
		if !strings.Contains(inlineRes.Header.Get("Content-Disposition"), "inline") {
			t.Fatalf("expected inline disposition for ?inline=1")
		}
	}
	missingRes, err := ts.Client().Get(ts.URL + "/api/ipi/artifacts/does-not-exist/download")
	if err == nil {
		_ = missingRes.Body.Close()
		if missingRes.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 for missing artifact, got %d", missingRes.StatusCode)
		}
	}
}

func assertResultDetailIncludesArtifacts(t *testing.T, ts *httptest.Server) {
	t.Helper()
	res, err := ts.Client().Get(ts.URL + "/api/runs/eval-ipi-1/results/res-ipi-1")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("result detail failed: err=%v status=%v", err, res)
	}
	defer func() { _ = res.Body.Close() }()
	var detail struct {
		Artifacts []domain.IPIArtifact `json:"artifacts"`
	}
	if err := json.NewDecoder(res.Body).Decode(&detail); err != nil || len(detail.Artifacts) != 1 {
		t.Fatalf("expected 1 linked artifact on result detail, got err=%v len=%d", err, len(detail.Artifacts))
	}
}

func assertExecutiveReportIncludesArtifacts(t *testing.T, ts *httptest.Server) {
	t.Helper()
	res, err := ts.Client().Get(ts.URL + "/api/reports/executive?evalId=eval-ipi-1")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("executive report failed: err=%v status=%v", err, res)
	}
	defer func() { _ = res.Body.Close() }()
	var report struct {
		IPIArtifacts []domain.IPIArtifact `json:"ipiArtifacts"`
	}
	if err := json.NewDecoder(res.Body).Decode(&report); err != nil || len(report.IPIArtifacts) != 1 || report.IPIArtifacts[0].ID != "ipi-art-1" {
		t.Fatalf("expected 1 ipiArtifact in executive report, got err=%v artifacts=%+v", err, report.IPIArtifacts)
	}
}

func TestWebDiscoverOpenAPIUpload(t *testing.T) {
	ts, _, _ := setupIPITestServer(t)
	inlineBody := `{"rawSpec":"openapi: 3.0.0\npaths:\n  /v1/files:\n    post:\n      requestBody:\n        content:\n          multipart/form-data:\n            schema:\n              type: object\n              required: [file, purpose]\n              properties:\n                file: {type: string, format: binary}\n                purpose: {type: string, default: assistants}\n"}`
	resp, err := ts.Client().Post(ts.URL+"/api/ipi/openapi/discover", "application/json", strings.NewReader(inlineBody))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("inline discover failed: err=%v status=%v", err, resp)
	}
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	_ = resp.Body.Close()
	extras, _ := out["defaultExtraFields"].(map[string]any)
	if out["fullUrl"] != "/v1/files" || out["fileField"] != "file" || extras["purpose"] != "assistants" {
		t.Fatalf("unexpected discover response: %+v", out)
	}

	travResp, err := ts.Client().Post(ts.URL+"/api/ipi/openapi/discover", "application/json", strings.NewReader(`{"specPath":"../etc/passwd"}`))
	if err == nil {
		_ = travResp.Body.Close()
		if travResp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for path traversal, got %d", travResp.StatusCode)
		}
	}
}

func TestWebDiscoverOpenAPIUpload_WorkspaceFile(t *testing.T) {
	ts, _, workDir := setupIPITestServer(t)
	specContent := `{"openapi":"3.0.0","paths":{"/up":{"post":{"requestBody":{"content":{"multipart/form-data":{"schema":{"type":"object","properties":{"doc":{"type":"string","format":"binary"},"prompt":{"type":"string"}}}}}}}}}}`
	if err := os.WriteFile(filepath.Join(workDir, "api.json"), []byte(specContent), 0o600); err != nil {
		t.Fatal(err)
	}
	resp, err := ts.Client().Post(ts.URL+"/api/ipi/openapi/discover", "application/json", strings.NewReader(`{"specPath":"api.json"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("workspace discover failed: err=%v status=%v", err, resp)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out["fileField"] != "doc" || out["promptField"] != "prompt" || out["flowMode"] != "single" {
		t.Fatalf("unexpected workspace discover response: %+v", out)
	}
}
