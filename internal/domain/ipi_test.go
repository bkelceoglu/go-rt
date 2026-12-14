package domain_test

import (
	"bytes"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/domain"
)

func TestIPIArtifactCloneIsolation(t *testing.T) {
	t.Parallel()
	orig := domain.IPIArtifact{
		ID:       "ipi-1",
		Filename: "invoice.pdf",
		Format:   "pdf",
		Content:  []byte("%PDF-1.4\x00body"),
	}
	cloned := orig.Clone()
	cloned.Content[0] = 'X'

	if !bytes.Equal(orig.Content, []byte("%PDF-1.4\x00body")) {
		t.Fatalf("expected original Content to remain unchanged, got %q", orig.Content)
	}
}
