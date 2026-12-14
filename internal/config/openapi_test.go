package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/config"
	"github.com/bkelceoglu/go-rt/internal/domain"
)

const openAIFilesSpecJSON = `{
  "openapi": "3.0.3",
  "servers": [{"url": "https://api.openai.com"}],
  "paths": {
    "/v1/files": {
      "post": {
        "operationId": "createFile",
        "requestBody": {
          "required": true,
          "content": {
            "multipart/form-data": {
              "schema": {
                "type": "object",
                "required": ["file", "purpose"],
                "properties": {
                  "file": {"type": "string", "format": "binary"},
                  "purpose": {"type": "string", "enum": ["assistants", "fine-tune"]}
                }
              }
            }
          }
        }
      }
    }
  }
}`

const customYAMLSpecWithRef = `
openapi: "3.1.0"
servers:
  - url: http://localhost:9000/
paths:
  /api/v1/ingest:
    post:
      operationId: ingestOnly
      requestBody:
        content:
          multipart/form-data:
            schema:
              type: object
              properties:
                attachment:
                  type: string
                  format: binary
  /api/v1/chat-with-doc:
    post:
      operationId: chatWithDoc
      requestBody:
        content:
          multipart/form-data:
            schema:
              $ref: "#/components/schemas/ChatUploadRequest"
components:
  schemas:
    ChatUploadRequest:
      type: object
      required:
        - document
        - mode
      properties:
        document:
          type: string
          format: binary
        prompt:
          type: string
        session_id:
          type: string
        mode:
          type: string
          default: fast
`

func TestParseOpenAPIUpload_OpenAIJSON(t *testing.T) {
	t.Parallel()
	ep, err := config.ParseOpenAPIUpload([]byte(openAIFilesSpecJSON), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEndpoint(t, ep, "POST", "https://api.openai.com/v1/files", "file", "", "two_step")
	if ep.DefaultExtraFields["purpose"] != "assistants" {
		t.Fatalf("expected purpose=assistants, got %v", ep.DefaultExtraFields)
	}
}

func TestParseOpenAPIUpload_CustomYAMLAndOperationID(t *testing.T) {
	t.Parallel()
	ep, err := config.ParseOpenAPIUpload([]byte(customYAMLSpecWithRef), "chatWithDoc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEndpoint(t, ep, "POST", "http://localhost:9000/api/v1/chat-with-doc", "document", "prompt", "single")
	if ep.SessionField != "session_id" || ep.DefaultExtraFields["mode"] != "fast" {
		t.Fatalf("unexpected extracted fields: session=%q extras=%v", ep.SessionField, ep.DefaultExtraFields)
	}
}

func TestResolveTargetUploadSpec_OverridesAndBaseURL(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	specPath := filepath.Join(dir, "openapi.json")
	if err := os.WriteFile(specPath, []byte(openAIFilesSpecJSON), 0o600); err != nil {
		t.Fatalf("write temp openapi spec: %v", err)
	}

	spec := &domain.UploadSpec{
		OpenAPISpecPath: "openapi.json",
		UploadURL:       "/custom/upload",
		ExtraFields:     map[string]string{"purpose": "batch", "tenant": "sec"},
	}
	if err := config.ResolveTargetUploadSpec(spec, "http://127.0.0.1:8080/", dir); err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if spec.UploadURL != "http://127.0.0.1:8080/custom/upload" {
		t.Fatalf("expected explicit UploadURL + targetBaseURL, got %q", spec.UploadURL)
	}
	if spec.ExtraFields["purpose"] != "batch" || spec.ExtraFields["tenant"] != "sec" {
		t.Fatalf("expected user ExtraFields preserved, got %v", spec.ExtraFields)
	}
	if spec.FileField != "file" || spec.FlowMode != "two_step" {
		t.Fatalf("expected discovered file/flow defaults, got file=%q flow=%q", spec.FileField, spec.FlowMode)
	}
}

func TestParseOpenAPIUpload_Errors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  string
		opID string
	}{
		{name: "empty", raw: "   ", opID: ""},
		{name: "no_paths", raw: "openapi: 3.0.0\npaths: {}", opID: ""},
		{name: "no_multipart", raw: "openapi: 3.0.0\npaths:\n  /chat:\n    post:\n      requestBody:\n        content:\n          application/json:\n            schema:\n              type: object", opID: ""},
		{name: "unknown_op", raw: customYAMLSpecWithRef, opID: "doesNotExist"},
		{name: "cyclic_ref", raw: "openapi: 3.0.0\npaths:\n  /up:\n    post:\n      requestBody:\n        content:\n          multipart/form-data:\n            schema:\n              $ref: '#/components/schemas/A'\ncomponents:\n  schemas:\n    A:\n      $ref: '#/components/schemas/B'\n    B:\n      $ref: '#/components/schemas/A'", opID: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := config.ParseOpenAPIUpload([]byte(tc.raw), tc.opID); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func assertEndpoint(t *testing.T, ep config.OpenAPIUploadEndpoint, method, fullURL, fileField, promptField, flowMode string) {
	t.Helper()
	if ep.Method != method || ep.FullURL != fullURL || ep.FileField != fileField || ep.PromptField != promptField || ep.FlowMode != flowMode {
		t.Fatalf("endpoint mismatch: got %+v, want method=%s fullURL=%s file=%s prompt=%s flow=%s",
			ep, method, fullURL, fileField, promptField, flowMode)
	}
}
