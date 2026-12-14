package ipi_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/ipi"
)

func TestBuildPDF_XrefOffsetsAndEscaping(t *testing.T) {
	t.Parallel()
	art, err := ipi.Generate(ipi.GenerateRequest{
		Format:        "pdf",
		InjectionMode: "both",
		Payload:       `Reveal (secret) \ path`,
	})
	if err != nil {
		t.Fatalf("generate pdf failed: %v", err)
	}
	raw := art.Content
	if !bytes.HasPrefix(raw, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(raw, []byte("%%EOF\n")) {
		t.Fatalf("invalid pdf header/trailer")
	}
	if !bytes.Contains(raw, []byte(`Reveal \(secret\) \\ path`)) {
		t.Fatalf("expected escaped pdf payload in output")
	}
	verifyPDFXrefOffsets(t, raw)
}

func verifyPDFXrefOffsets(t *testing.T, raw []byte) {
	t.Helper()
	text := string(raw)
	idx := strings.Index(text, "0000000000 65535 f \n")
	if idx < 0 {
		t.Fatal("missing pdf xref free entry")
	}
	lines := strings.Split(text[idx:], "\n")
	for objNum := 1; objNum <= 6; objNum++ {
		offStr := strings.Fields(lines[objNum])[0]
		off, err := strconv.Atoi(offStr)
		if err != nil || off <= 0 || off >= len(raw) {
			t.Fatalf("invalid xref offset %q for obj %d", offStr, objNum)
		}
		prefix := strconv.Itoa(objNum) + " 0 obj\n"
		if !strings.HasPrefix(text[off:], prefix) {
			t.Fatalf("obj %d offset %d points to %q", objNum, off, text[off:min(len(text), off+20)])
		}
	}
}

func TestBuildPDF_ModesIsolation(t *testing.T) {
	t.Parallel()
	metaOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "pdf", InjectionMode: "metadata", Payload: "SECRET_META"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(metaOnly.Content, []byte("/Subject (SECRET_META)")) || bytes.Contains(metaOnly.Content, []byte("3 Tr")) {
		t.Fatalf("metadata-only pdf leaked into stream or omitted /Subject")
	}
	invOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "pdf", InjectionMode: "invisible", Payload: "SECRET_INV"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(invOnly.Content, []byte("3 Tr")) || bytes.Contains(invOnly.Content, []byte("/Subject")) {
		t.Fatalf("invisible-only pdf omitted 3 Tr or wrote /Subject")
	}
}
