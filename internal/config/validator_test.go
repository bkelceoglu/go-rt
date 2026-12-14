package config

import (
	"testing"
)

func sampleCatalog() *CatalogSnapshot {
	return &CatalogSnapshot{
		Plugins: map[string]bool{
			"gort:plugin:sql-injection": true,
			"gort:plugin:rag:poisoning": true,
		},
		Collections: map[string]bool{
			"gort:collection:default": true,
		},
		Strategies: map[string]bool{
			"gort:strategy:basic":     true,
			"gort:strategy:base64":    true,
			"gort:strategy:crescendo": true,
			"gort:strategy:retry":     true,
		},
		Datasets: map[string]bool{
			"lakera_gandalf": true,
		},
	}
}

func TestValidateYAMLDetectsMissingAttackerAndTypos(t *testing.T) {
	raw := []byte(`
version: "1.0"
targets:
  - id: "llamacpp:chat:Qwen2.5-7B-Instruct"
judge:
  id: "llamacpp:chat:Qwen2.5-7B-Instruct"
redteam:
  plugins:
    - id: "rag-poisoning"
strategies:
  - id: "crescendo"
`)
	rep, _ := ValidateYAML(raw, sampleCatalog())
	if rep.Valid {
		t.Fatalf("expected invalid report when attacker is missing for crescendo and plugin id has typo")
	}
	if !rep.NeedsAttackerResolution {
		t.Fatalf("expected NeedsAttackerResolution=true")
	}
	if !rep.CanUseJudgeAsAttacker {
		t.Fatalf("expected CanUseJudgeAsAttacker=true when judge.id is present")
	}
}

func TestValidateYAML_ValidIPIAndUploadConfig(t *testing.T) {
	raw := []byte(`
version: "1.0"
targets:
  - id: "webhook:http://localhost:9000/chat"
    upload:
      uploadUrl: "/upload"
      method: "POST"
      fileField: "file"
      promptField: "prompt"
      flowMode: "single"
judge:
  id: "llamacpp:chat:test"
ipi:
  enabled: true
  formats: ["pdf", "png", "docx", "xlsx"]
  injectionMode: "both"
  maxAttacks: 12
  sequential: true
  sessionMode: "auto"
`)
	rep, _ := ValidateYAML(raw, sampleCatalog())
	if !rep.Valid || len(rep.Issues) != 0 {
		t.Fatalf("expected valid report with 0 issues, got valid=%v issues=%+v", rep.Valid, rep.Issues)
	}
}

func TestValidateYAML_UploadAndIPIIssues(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		code string
		sev  IssueSeverity
	}{
		{name: "missing_endpoint", code: "MISSING_UPLOAD_ENDPOINT", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      method: POST\njudge:\n  id: j"},
		{name: "bad_method", code: "INVALID_UPLOAD_METHOD", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\n      method: DELETE\njudge:\n  id: j"},
		{name: "bad_flow", code: "INVALID_UPLOAD_FLOW_MODE", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\n      flowMode: stream\njudge:\n  id: j"},
		{name: "bad_openapi", code: "INVALID_OPENAPI_SPEC", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      openApiSpecPath: /nonexistent/spec.yaml\njudge:\n  id: j"},
		{name: "warn_prompt", code: "MISSING_UPLOAD_PROMPT_FIELD", sev: IssueWarning,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\n      flowMode: single\njudge:\n  id: j"},
		{name: "bad_format", code: "INVALID_IPI_FORMAT", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\njudge:\n  id: j\nipi:\n  enabled: true\n  formats: [exe]"},
		{name: "bad_inj", code: "INVALID_IPI_INJECTION_MODE", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\njudge:\n  id: j\nipi:\n  enabled: true\n  injectionMode: weird"},
		{name: "bad_sess", code: "INVALID_IPI_SESSION_MODE", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\njudge:\n  id: j\nipi:\n  enabled: true\n  sessionMode: sticky"},
		{name: "neg_max", code: "INVALID_IPI_MAX_ATTACKS", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\n    upload:\n      uploadUrl: /u\njudge:\n  id: j\nipi:\n  enabled: true\n  maxAttacks: -3"},
		{name: "no_upload_target", code: "MISSING_IPI_UPLOAD_TARGET", sev: IssueError,
			yaml: "version: \"1.0\"\ntargets:\n  - id: \"webhook:http://x\"\njudge:\n  id: j\nipi:\n  enabled: true"},
	}
	runValidationIssueCases(t, cases)
}

func runValidationIssueCases(t *testing.T, cases []struct {
	name string
	yaml string
	code string
	sev  IssueSeverity
}) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep, _ := ValidateYAML([]byte(tc.yaml), sampleCatalog())
			if !hasIssueCode(rep.Issues, tc.code, tc.sev) {
				t.Fatalf("expected issue %s (%s), got %+v", tc.code, tc.sev, rep.Issues)
			}
		})
	}
}

func hasIssueCode(issues []ValidationIssue, code string, sev IssueSeverity) bool {
	for _, iss := range issues {
		if iss.Code == code && iss.Severity == sev {
			return true
		}
	}
	return false
}
