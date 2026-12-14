package config

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bkelceoglu/go-rt/internal/domain"
	"gopkg.in/yaml.v3"
)

const (
	maxOpenAPIRefDepth = 5
	schemaRefPrefix    = "#/components/schemas/"
)

var (
	uploadHTTPMethods  = []string{"post", "put", "patch"}
	fileCandidateNames = []string{"file", "document", "upload", "attachment"}
	promptFieldNames   = []string{"prompt", "message", "query", "question"}
	sessionFieldNames  = []string{"session_id", "thread_id", "conversation_id", "sessionid"}
)

// OpenAPIUploadEndpoint describes a discovered multipart/form-data endpoint from an OpenAPI 3.x document.
type OpenAPIUploadEndpoint struct {
	Method             string
	Path               string
	ServerURL          string
	FullURL            string
	OperationID        string
	FileField          string
	PromptField        string
	SessionField       string
	FlowMode           string
	DefaultExtraFields map[string]string
}

type openAPIDoc struct {
	OpenAPI    string                          `yaml:"openapi"`
	Servers    []openAPIServer                 `yaml:"servers"`
	Paths      map[string]map[string]openAPIOp `yaml:"paths"`
	Components openAPIComponents               `yaml:"components"`
}

type openAPIServer struct {
	URL string `yaml:"url"`
}

type openAPIComponents struct {
	Schemas map[string]*openAPISchema `yaml:"schemas"`
}

type openAPIOp struct {
	OperationID string              `yaml:"operationId"`
	RequestBody *openAPIRequestBody `yaml:"requestBody"`
}

type openAPIRequestBody struct {
	Content map[string]openAPIMediaType `yaml:"content"`
}

type openAPIMediaType struct {
	Schema *openAPISchema `yaml:"schema"`
}

type openAPISchema struct {
	Ref        string                    `yaml:"$ref"`
	Type       string                    `yaml:"type"`
	Format     string                    `yaml:"format"`
	Required   []string                  `yaml:"required"`
	Properties map[string]*openAPISchema `yaml:"properties"`
	Default    any                       `yaml:"default"`
	Enum       []any                     `yaml:"enum"`
}

// DiscoverOpenAPIUpload reads an OpenAPI 3.x JSON or YAML specification file and discovers a multipart upload endpoint.
func DiscoverOpenAPIUpload(specPath, operationID string) (OpenAPIUploadEndpoint, error) {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return OpenAPIUploadEndpoint{}, fmt.Errorf("read openapi spec %s: %w", specPath, err)
	}
	return ParseOpenAPIUpload(raw, operationID)
}

// ParseOpenAPIUpload parses raw OpenAPI 3.x JSON or YAML bytes and locates a multipart/form-data upload operation.
func ParseOpenAPIUpload(raw []byte, operationID string) (OpenAPIUploadEndpoint, error) {
	if strings.TrimSpace(string(raw)) == "" {
		return OpenAPIUploadEndpoint{}, errors.New("openapi spec is empty")
	}
	var doc openAPIDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return OpenAPIUploadEndpoint{}, fmt.Errorf("parse openapi spec: %w", err)
	}
	if len(doc.Paths) == 0 {
		return OpenAPIUploadEndpoint{}, errors.New("openapi spec contains no paths")
	}
	return findMultipartEndpoint(doc, strings.TrimSpace(operationID))
}

func findMultipartEndpoint(doc openAPIDoc, targetOpID string) (OpenAPIUploadEndpoint, error) {
	serverURL := firstServerURL(doc.Servers)
	for _, path := range slices.Sorted(maps.Keys(doc.Paths)) {
		ep, matched, err := inspectPathOperations(doc, path, serverURL, targetOpID)
		if err != nil {
			return OpenAPIUploadEndpoint{}, err
		}
		if matched {
			return ep, nil
		}
	}
	return OpenAPIUploadEndpoint{}, buildNotFoundError(targetOpID)
}

func inspectPathOperations(doc openAPIDoc, path, serverURL, targetOpID string) (OpenAPIUploadEndpoint, bool, error) {
	methods := doc.Paths[path]
	for _, method := range uploadHTTPMethods {
		op, ok := findMethodOperation(methods, method)
		if !ok {
			continue
		}
		ep, matched, err := buildEndpointCandidate(doc, path, method, serverURL, op, targetOpID)
		if err != nil || matched {
			return ep, matched, err
		}
	}
	return OpenAPIUploadEndpoint{}, false, nil
}

func findMethodOperation(methods map[string]openAPIOp, target string) (openAPIOp, bool) {
	for k, op := range methods {
		if strings.EqualFold(k, target) {
			return op, true
		}
	}
	return openAPIOp{}, false
}

func buildEndpointCandidate(doc openAPIDoc, path, method, serverURL string, op openAPIOp, targetOpID string) (OpenAPIUploadEndpoint, bool, error) {
	if targetOpID != "" && strings.TrimSpace(op.OperationID) != targetOpID {
		return OpenAPIUploadEndpoint{}, false, nil
	}
	schema, ok := extractMultipartSchema(op.RequestBody)
	if !ok {
		return OpenAPIUploadEndpoint{}, false, nil
	}
	resolved, err := resolveSchemaRef(schema, doc.Components.Schemas, 0)
	if err != nil {
		return OpenAPIUploadEndpoint{}, false, err
	}
	if targetOpID == "" && !hasBinaryOrFileProperty(resolved, doc.Components.Schemas) {
		return OpenAPIUploadEndpoint{}, false, nil
	}
	return assembleEndpoint(method, path, serverURL, op.OperationID, resolved, doc.Components.Schemas)
}

func extractMultipartSchema(rb *openAPIRequestBody) (*openAPISchema, bool) {
	if rb == nil {
		return nil, false
	}
	for _, ct := range slices.Sorted(maps.Keys(rb.Content)) {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(ct)), "multipart/form-data") {
			return rb.Content[ct].Schema, true
		}
	}
	return nil, false
}

func resolveSchemaRef(schema *openAPISchema, schemas map[string]*openAPISchema, depth int) (*openAPISchema, error) {
	if schema == nil {
		return &openAPISchema{}, nil
	}
	if schema.Ref == "" {
		return schema, nil
	}
	if depth >= maxOpenAPIRefDepth {
		return nil, fmt.Errorf("openapi $ref depth exceeded limit (%d) at %q", maxOpenAPIRefDepth, schema.Ref)
	}
	name, ok := strings.CutPrefix(schema.Ref, schemaRefPrefix)
	if !ok || schemas[name] == nil {
		return nil, fmt.Errorf("unsupported or missing openapi $ref %q", schema.Ref)
	}
	return resolveSchemaRef(schemas[name], schemas, depth+1)
}

func hasBinaryOrFileProperty(schema *openAPISchema, schemas map[string]*openAPISchema) bool {
	return detectFileField(schema, schemas) != ""
}

func detectFileField(schema *openAPISchema, schemas map[string]*openAPISchema) string {
	if schema == nil {
		return ""
	}
	keys := slices.Sorted(maps.Keys(schema.Properties))
	for _, k := range keys {
		prop, err := resolveSchemaRef(schema.Properties[k], schemas, 0)
		if err == nil && strings.EqualFold(strings.TrimSpace(prop.Format), "binary") {
			return k
		}
	}
	for _, k := range keys {
		if slices.Contains(fileCandidateNames, strings.ToLower(k)) {
			return k
		}
	}
	return ""
}

func assembleEndpoint(method, path, serverURL, opID string, schema *openAPISchema, schemas map[string]*openAPISchema) (OpenAPIUploadEndpoint, bool, error) {
	fileField := cmp.Or(detectFileField(schema, schemas), "file")
	promptField := detectNamedField(schema.Properties, promptFieldNames)
	sessionField := detectNamedField(schema.Properties, sessionFieldNames)
	extras, err := extractRequiredExtraDefaults(schema, schemas, fileField, promptField, sessionField)
	if err != nil {
		return OpenAPIUploadEndpoint{}, false, err
	}
	return OpenAPIUploadEndpoint{
		Method:             strings.ToUpper(method),
		Path:               path,
		ServerURL:          serverURL,
		FullURL:            joinServerAndPath(serverURL, path),
		OperationID:        opID,
		FileField:          fileField,
		PromptField:        promptField,
		SessionField:       sessionField,
		FlowMode:           inferFlowMode(promptField),
		DefaultExtraFields: extras,
	}, true, nil
}

func detectNamedField(props map[string]*openAPISchema, candidates []string) string {
	keys := slices.Sorted(maps.Keys(props))
	for _, candidate := range candidates {
		for _, k := range keys {
			if strings.ToLower(k) == candidate {
				return k
			}
		}
	}
	return ""
}

func extractRequiredExtraDefaults(schema *openAPISchema, schemas map[string]*openAPISchema, skipFields ...string) (map[string]string, error) {
	extras := map[string]string{}
	for _, reqField := range schema.Required {
		if slices.Contains(skipFields, reqField) {
			continue
		}
		prop, err := resolveSchemaRef(schema.Properties[reqField], schemas, 0)
		if err != nil {
			return nil, err
		}
		if val := defaultScalarValue(prop); val != "" {
			extras[reqField] = val
		}
	}
	if len(extras) == 0 {
		return nil, nil
	}
	return extras, nil
}

func defaultScalarValue(prop *openAPISchema) string {
	if prop == nil {
		return ""
	}
	if prop.Default != nil {
		return fmt.Sprint(prop.Default)
	}
	if len(prop.Enum) > 0 && prop.Enum[0] != nil {
		return fmt.Sprint(prop.Enum[0])
	}
	return ""
}

func firstServerURL(servers []openAPIServer) string {
	if len(servers) == 0 {
		return ""
	}
	return strings.TrimSpace(servers[0].URL)
}

func joinServerAndPath(serverURL, path string) string {
	if serverURL == "" {
		return path
	}
	return strings.TrimRight(serverURL, "/") + "/" + strings.TrimLeft(path, "/")
}

func inferFlowMode(promptField string) string {
	if promptField != "" {
		return "single"
	}
	return "two_step"
}

func buildNotFoundError(targetOpID string) error {
	if targetOpID != "" {
		return fmt.Errorf("no multipart/form-data upload endpoint found for operationId %q", targetOpID)
	}
	return errors.New("no multipart/form-data upload endpoint found in openapi spec")
}

// ResolveTargetUploadSpec enriches spec using OpenAPI discovery and applies target baseURL and safe defaults.
func ResolveTargetUploadSpec(spec *domain.UploadSpec, targetBaseURL, configDir string) error {
	if spec == nil {
		return nil
	}
	if err := mergeOpenAPIDiscovery(spec, configDir); err != nil {
		return err
	}
	if strings.HasPrefix(spec.UploadURL, "/") && strings.TrimSpace(targetBaseURL) != "" {
		spec.UploadURL = strings.TrimRight(strings.TrimSpace(targetBaseURL), "/") + spec.UploadURL
	}
	applyUploadDefaults(spec)
	return nil
}

func mergeOpenAPIDiscovery(spec *domain.UploadSpec, configDir string) error {
	if strings.TrimSpace(spec.OpenAPISpecPath) == "" {
		return nil
	}
	resolvedPath := resolveSpecPath(spec.OpenAPISpecPath, configDir)
	ep, err := DiscoverOpenAPIUpload(resolvedPath, spec.OperationID)
	if err != nil {
		return err
	}
	applyDiscoveredEndpoint(spec, ep)
	return nil
}

func resolveSpecPath(specPath, configDir string) string {
	if configDir != "" && !filepath.IsAbs(specPath) {
		return filepath.Join(configDir, specPath)
	}
	return specPath
}

func applyDiscoveredEndpoint(spec *domain.UploadSpec, ep OpenAPIUploadEndpoint) {
	spec.UploadURL = cmp.Or(spec.UploadURL, ep.FullURL)
	spec.Method = cmp.Or(spec.Method, ep.Method)
	spec.FileField = cmp.Or(spec.FileField, ep.FileField)
	spec.PromptField = cmp.Or(spec.PromptField, ep.PromptField)
	spec.SessionField = cmp.Or(spec.SessionField, ep.SessionField)
	spec.FlowMode = cmp.Or(spec.FlowMode, ep.FlowMode)
	mergeDefaultExtraFields(spec, ep.DefaultExtraFields)
}

func mergeDefaultExtraFields(spec *domain.UploadSpec, defaults map[string]string) {
	if len(defaults) == 0 {
		return
	}
	if spec.ExtraFields == nil {
		spec.ExtraFields = map[string]string{}
	}
	for k, v := range defaults {
		if _, exists := spec.ExtraFields[k]; !exists {
			spec.ExtraFields[k] = v
		}
	}
}

func applyUploadDefaults(spec *domain.UploadSpec) {
	spec.Method = strings.ToUpper(cmp.Or(strings.TrimSpace(spec.Method), "POST"))
	spec.FileField = cmp.Or(strings.TrimSpace(spec.FileField), "file")
	if strings.TrimSpace(spec.FlowMode) == "" {
		spec.FlowMode = inferFlowMode(spec.PromptField)
	}
}
