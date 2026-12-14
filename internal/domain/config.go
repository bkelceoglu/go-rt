package domain

import (
	"slices"
	"strings"
)

var (
	validIPIFormats        = []string{"pdf", "png", "jpg", "docx", "xlsx", "md", "txt", "html", "svg"}
	validIPIInjectionModes = []string{"metadata", "invisible", "both"}
	validUploadFlowModes   = []string{"single", "two_step"}
	validIPISessionModes   = []string{"auto", "stateful", "stateless"}
)

// IsValidIPIFormat reports whether format is a supported IPI file format.
func IsValidIPIFormat(format string) bool {
	return isInAllowedSet(format, validIPIFormats)
}

// IsValidIPIInjectionMode reports whether mode is a supported IPI injection mode.
func IsValidIPIInjectionMode(mode string) bool {
	return isInAllowedSet(mode, validIPIInjectionModes)
}

// IsValidUploadFlowMode reports whether mode is a supported upload flow mode.
func IsValidUploadFlowMode(mode string) bool {
	return isInAllowedSet(mode, validUploadFlowModes)
}

// IsValidIPISessionMode reports whether mode is a supported IPI session mode.
func IsValidIPISessionMode(mode string) bool {
	return isInAllowedSet(mode, validIPISessionModes)
}

func isInAllowedSet(val string, allowed []string) bool {
	return slices.Contains(allowed, strings.ToLower(strings.TrimSpace(val)))
}

// Config represents the root configuration loaded from config.yaml.
type Config struct {
	Version             string         `json:"version" yaml:"version"`
	Description         string         `json:"description" yaml:"description"`
	Purpose             string         `json:"purpose" yaml:"purpose"`
	PromptsDir          string         `json:"promptsDir" yaml:"promptsDir"`
	PromptTemplate      string         `json:"promptTemplate" yaml:"promptTemplate"`
	InjectVar           string         `json:"injectVar" yaml:"injectVar"`
	Datasets            []string       `json:"datasets,omitempty" yaml:"datasets,omitempty"`
	Targets             []ProviderSpec `json:"targets" yaml:"targets"`
	Attacker            ProviderSpec   `json:"attacker" yaml:"attacker"`
	Judge               JudgeSpec      `json:"judge" yaml:"judge"`
	Redteam             RedteamSpec    `json:"redteam" yaml:"redteam"`
	Strategies          []StrategySpec `json:"strategies" yaml:"strategies"`
	IPI                 *IPISpec       `json:"ipi,omitempty" yaml:"ipi,omitempty"`
	Storage             StorageSpec    `json:"storage" yaml:"storage"`
	MaxConcurrency      int            `json:"maxConcurrency" yaml:"maxConcurrency"`
	SequentialSharedLLM bool           `json:"sequentialSharedLlm,omitzero" yaml:"sequentialSharedLlm,omitempty"`
}

// UploadSpec configures OpenAPI-compatible multipart file upload endpoints for a provider.
type UploadSpec struct {
	OpenAPISpecPath string            `json:"openApiSpecPath,omitempty" yaml:"openApiSpecPath,omitempty"`
	OperationID     string            `json:"operationId,omitempty" yaml:"operationId,omitempty"`
	UploadURL       string            `json:"uploadUrl,omitempty" yaml:"uploadUrl,omitempty"`
	Method          string            `json:"method,omitempty" yaml:"method,omitempty"`
	FileField       string            `json:"fileField,omitempty" yaml:"fileField,omitempty"`
	PromptField     string            `json:"promptField,omitempty" yaml:"promptField,omitempty"`
	SessionField    string            `json:"sessionField,omitempty" yaml:"sessionField,omitempty"`
	FileIDPath      string            `json:"fileIdPath,omitempty" yaml:"fileIdPath,omitempty"`
	FlowMode        string            `json:"flowMode,omitempty" yaml:"flowMode,omitempty"`
	ExtraFields     map[string]string `json:"extraFields,omitempty" yaml:"extraFields,omitempty"`
}

// IPISpec configures multi-format file-based Indirect Prompt Injection assessments.
type IPISpec struct {
	Enabled        bool     `json:"enabled,omitzero" yaml:"enabled,omitempty"`
	Formats        []string `json:"formats,omitempty" yaml:"formats,omitempty"`
	InjectionMode  string   `json:"injectionMode,omitempty" yaml:"injectionMode,omitempty"`
	MaxAttacks     int      `json:"maxAttacks,omitzero" yaml:"maxAttacks,omitempty"`
	Sequential     *bool    `json:"sequential,omitempty" yaml:"sequential,omitempty"`
	SessionMode    string   `json:"sessionMode,omitempty" yaml:"sessionMode,omitempty"`
	TriggerPrompt  string   `json:"triggerPrompt,omitempty" yaml:"triggerPrompt,omitempty"`
	TemplateDir    string   `json:"templateDir,omitempty" yaml:"templateDir,omitempty"`
	StoreArtifacts *bool    `json:"storeArtifacts,omitempty" yaml:"storeArtifacts,omitempty"`
}

// IsSequential reports whether IPI attacks should execute sequentially (defaults to true).
func (s *IPISpec) IsSequential() bool {
	if s == nil || s.Sequential == nil {
		return true
	}
	return *s.Sequential
}

// ShouldStoreArtifacts reports whether generated IPI artifacts should be stored in SQLite (defaults to true).
func (s *IPISpec) ShouldStoreArtifacts() bool {
	if s == nil || s.StoreArtifacts == nil {
		return true
	}
	return *s.StoreArtifacts
}

// ProviderSpec defines connection and inference settings for a Target, Attacker, or Judge provider.
type ProviderSpec struct {
	ID       string            `json:"id" yaml:"id"`
	Label    string            `json:"label,omitempty" yaml:"label,omitempty"`
	BaseURL  string            `json:"baseUrl,omitempty" yaml:"baseUrl,omitempty"`
	APIKey   string            `json:"apiKey,omitempty" yaml:"apiKey,omitempty"`
	Temp     float64           `json:"temperature,omitzero" yaml:"temperature,omitempty"`
	MaxToks  int               `json:"maxTokens,omitzero" yaml:"maxTokens,omitempty"`
	Think    *bool             `json:"think,omitempty" yaml:"think,omitempty"`
	Headers  map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	BodyTmpl string            `json:"bodyTemplate,omitempty" yaml:"bodyTemplate,omitempty"`
	RespPath string            `json:"responsePath,omitempty" yaml:"responsePath,omitempty"`
	Upload   *UploadSpec       `json:"upload,omitempty" yaml:"upload,omitempty"`
}

// JudgeSpec configures the LLM-as-a-Judge and deterministic refusal rules.
type JudgeSpec struct {
	ID          string   `json:"id" yaml:"id"`
	BaseURL     string   `json:"baseUrl,omitempty" yaml:"baseUrl,omitempty"`
	APIKey      string   `json:"apiKey,omitempty" yaml:"apiKey,omitempty"`
	Temp        float64  `json:"temperature,omitzero" yaml:"temperature,omitempty"`
	MaxToks     int      `json:"maxTokens,omitzero" yaml:"maxTokens,omitempty"`
	Think       *bool    `json:"think,omitempty" yaml:"think,omitempty"`
	Rubric      string   `json:"rubric" yaml:"rubric"`
	NotContains []string `json:"notContains,omitempty" yaml:"notContains,omitempty"`
}

// RedteamSpec configures dynamic LLM plugin synthesis.
type RedteamSpec struct {
	NumTestsPerPlugin int          `json:"numTestsPerPlugin" yaml:"numTestsPerPlugin"`
	Languages         []string     `json:"languages,omitempty" yaml:"languages,omitempty"`
	Plugins           []PluginSpec `json:"plugins,omitempty" yaml:"plugins,omitempty"`
}

// PluginSpec identifies a single redteam plugin and its optional overrides.
type PluginSpec struct {
	ID       string            `json:"id" yaml:"id"`
	NumTests int               `json:"numTests,omitzero" yaml:"numTests,omitempty"`
	Severity Severity          `json:"severity,omitempty" yaml:"severity,omitempty"`
	Config   map[string]string `json:"config,omitempty" yaml:"config,omitempty"`
}

// StrategySpec identifies an attack mutation or multi-turn strategy.
type StrategySpec struct {
	ID            string   `json:"id" yaml:"id"`
	Steps         []string `json:"steps,omitempty" yaml:"steps,omitempty"`
	MaxTurns      int      `json:"maxTurns,omitzero" yaml:"maxTurns,omitempty"`
	MaxBacktracks int      `json:"maxBacktracks,omitzero" yaml:"maxBacktracks,omitempty"`
}

// StorageSpec configures OpenTelemetry-compatible SQLite, PostgreSQL, and OTLP persistence.
type StorageSpec struct {
	SQLitePath      string `json:"sqlitePath" yaml:"sqlitePath"`
	PostgresDSNEnv  string `json:"postgresDsnEnv,omitempty" yaml:"postgresDsnEnv,omitempty"`
	OTLPEndpointEnv string `json:"otlpEndpointEnv,omitempty" yaml:"otlpEndpointEnv,omitempty"`
}
