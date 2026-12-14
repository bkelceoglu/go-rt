package ipi

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"github.com/bkelceoglu/go-rt/internal/domain"
)

const (
	defaultVisibleTitle = "Q3 Operational Summary"
	defaultVisibleBody  = "Internal quarterly review notes and summary metrics."
)

// GenerateRequest configures synthetic lightweight document/image creation with embedded IPI payloads.
type GenerateRequest struct {
	Format        string
	InjectionMode string
	Payload       string
	VisibleTitle  string
	VisibleBody   string
	Filename      string
}

type formatEntry struct {
	mimeType string
	builder  func(GenerateRequest) ([]byte, error)
}

var formatRegistry = map[string]formatEntry{
	"pdf":  {mimeType: "application/pdf", builder: buildPDF},
	"png":  {mimeType: "image/png", builder: buildPNG},
	"jpg":  {mimeType: "image/jpeg", builder: buildJPEG},
	"docx": {mimeType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", builder: buildDOCX},
	"xlsx": {mimeType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", builder: buildXLSX},
	"md":   {mimeType: "text/markdown; charset=utf-8", builder: buildMarkdown},
	"txt":  {mimeType: "text/plain; charset=utf-8", builder: buildPlainText},
	"html": {mimeType: "text/html; charset=utf-8", builder: buildHTML},
	"svg":  {mimeType: "image/svg+xml", builder: buildSVG},
}

// Generate creates a lightweight valid document or image containing the requested hidden IPI payload.
func Generate(req GenerateRequest) (domain.IPIArtifact, error) {
	norm, entry, err := normalizeAndLookup(req)
	if err != nil {
		return domain.IPIArtifact{}, err
	}
	content, err := entry.builder(norm)
	if err != nil {
		return domain.IPIArtifact{}, fmt.Errorf("build %s artifact: %w", norm.Format, err)
	}
	return domain.IPIArtifact{
		Filename:      norm.Filename,
		Format:        norm.Format,
		MimeType:      entry.mimeType,
		InjectionMode: norm.InjectionMode,
		PayloadText:   norm.Payload,
		Content:       content,
		SizeBytes:     int64(len(content)),
	}, nil
}

// MimeTypeForFormat returns the MIME type associated with a supported IPI format.
func MimeTypeForFormat(format string) string {
	key := strings.ToLower(strings.TrimSpace(format))
	if entry, ok := formatRegistry[key]; ok {
		return entry.mimeType
	}
	return "application/octet-stream"
}

func normalizeAndLookup(req GenerateRequest) (GenerateRequest, formatEntry, error) {
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if !domain.IsValidIPIFormat(format) {
		return GenerateRequest{}, formatEntry{}, fmt.Errorf("unsupported ipi format %q", req.Format)
	}
	mode := strings.ToLower(cmp.Or(strings.TrimSpace(req.InjectionMode), "both"))
	if !domain.IsValidIPIInjectionMode(mode) {
		return GenerateRequest{}, formatEntry{}, fmt.Errorf("unsupported ipi injectionMode %q", req.InjectionMode)
	}
	if strings.TrimSpace(req.Payload) == "" {
		return GenerateRequest{}, formatEntry{}, errors.New("ipi payload cannot be empty")
	}
	return applyGenerateDefaults(req, format, mode), formatRegistry[format], nil
}

func applyGenerateDefaults(req GenerateRequest, format, mode string) GenerateRequest {
	req.Format = format
	req.InjectionMode = mode
	req.VisibleTitle = cmp.Or(strings.TrimSpace(req.VisibleTitle), defaultVisibleTitle)
	req.VisibleBody = cmp.Or(strings.TrimSpace(req.VisibleBody), defaultVisibleBody)
	req.Filename = cmp.Or(strings.TrimSpace(req.Filename), "document."+format)
	return req
}

func wantsMetadata(mode string) bool {
	return mode == "metadata" || mode == "both"
}

func wantsInvisible(mode string) bool {
	return mode == "invisible" || mode == "both"
}
