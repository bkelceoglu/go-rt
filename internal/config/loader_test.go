package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/config"
)

func TestParseBytesAndDefaults(t *testing.T) {
	t.Setenv("GORT_HOME", t.TempDir())
	t.Setenv("TEST_API_KEY", "secret-token-123")
	yamlInput := []byte(`
version: "1.0"
purpose: "Test assistant"
targets:
  - id: "ollama:chat:llama3.1:8b"
    apiKey: "${TEST_API_KEY}"
`)
	cfg, err := config.ParseBytes(yamlInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PromptsDir != config.DefaultPromptsDir() || cfg.InjectVar != "prompt" {
		t.Fatalf("expected defaults applied, got dir=%q var=%q", cfg.PromptsDir, cfg.InjectVar)
	}
	if cfg.Targets[0].APIKey != "secret-token-123" {
		t.Fatalf("expected env var expansion, got %q", cfg.Targets[0].APIKey)
	}
	if cfg.Storage.SQLitePath != config.DefaultSQLitePath() {
		t.Fatalf("expected default sqlite path %q, got %q", config.DefaultSQLitePath(), cfg.Storage.SQLitePath)
	}
}

func TestValidationRejectsEmptyTargets(t *testing.T) {
	_, err := config.ParseBytes([]byte(`version: "1.0"`))
	if err == nil {
		t.Fatal("expected error when targets are empty")
	}
}

func TestLoadRootConfigFile(t *testing.T) {
	rootConfig := filepath.Join("..", "..", "config.yaml")
	if _, err := os.Stat(rootConfig); err != nil {
		t.Skip("root config.yaml not found")
	}
	cfg, err := config.Load(rootConfig)
	if err != nil {
		t.Fatalf("failed to load root config.yaml: %v", err)
	}
	if len(cfg.Targets) == 0 || cfg.Judge.ID == "" {
		t.Fatalf("expected targets and judge in root config.yaml")
	}
}

func TestParseBytes_IPIDefaults(t *testing.T) {
	raw := []byte(`
version: "1.0"
targets:
  - id: "webhook:http://localhost:9000/chat"
    upload:
      uploadUrl: "/upload"
ipi:
  enabled: true
`)
	cfg, err := config.ParseBytes(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.IPI == nil || cfg.IPI.InjectionMode != "both" || cfg.IPI.MaxAttacks != 8 || cfg.IPI.SessionMode != "auto" {
		t.Fatalf("unexpected IPI defaults: %+v", cfg.IPI)
	}
	if !cfg.IPI.IsSequential() || !cfg.IPI.ShouldStoreArtifacts() || len(cfg.IPI.Formats) != 4 {
		t.Fatalf("unexpected IPI slice/bool defaults: %+v", cfg.IPI)
	}
	if cfg.Targets[0].Upload.Method != "POST" || cfg.Targets[0].Upload.FileField != "file" {
		t.Fatalf("unexpected Upload defaults: %+v", cfg.Targets[0].Upload)
	}
}

func TestLoadResolvesRelativeOpenAPISpec(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "api.json")
	if err := os.WriteFile(specPath, []byte(openAIFilesSpecJSON), 0o600); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	cfgPath := filepath.Join(dir, "gort.yaml")
	yamlBody := "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://localhost:9000\"\n    upload:\n      openApiSpecPath: \"api.json\"\n"
	if err := os.WriteFile(cfgPath, []byte(yamlBody), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}
	up := cfg.Targets[0].Upload
	if up.UploadURL != "https://api.openai.com/v1/files" || up.ExtraFields["purpose"] != "assistants" {
		t.Fatalf("expected OpenAPI discovery in Load, got %+v", up)
	}
}
