package ipi_test

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/ipi"
)

func TestBuildDOCX_ValidXMLAndModes(t *testing.T) {
	t.Parallel()
	payload := `Inject <tag> & "quote"`
	both, err := ipi.Generate(ipi.GenerateRequest{Format: "docx", InjectionMode: "both", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	entries := readAndValidateZipXML(t, both.Content)
	if !strings.Contains(entries["docProps/core.xml"], "Inject &lt;tag&gt; &amp; &#34;quote&#34;") {
		t.Fatalf("missing escaped payload in core.xml: %s", entries["docProps/core.xml"])
	}
	if !strings.Contains(entries["word/document.xml"], "<w:vanish/>") {
		t.Fatalf("missing <w:vanish/> hidden text in document.xml")
	}
	verifyDOCXModeIsolation(t)
}

func verifyDOCXModeIsolation(t *testing.T) {
	t.Helper()
	metaOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "docx", InjectionMode: "metadata", Payload: "DOCX_META"})
	if err != nil {
		t.Fatal(err)
	}
	m := readAndValidateZipXML(t, metaOnly.Content)
	if !strings.Contains(m["docProps/core.xml"], "DOCX_META") || strings.Contains(m["word/document.xml"], "<w:vanish/>") {
		t.Fatal("metadata-only docx mismatch")
	}

	invOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "docx", InjectionMode: "invisible", Payload: "DOCX_INV"})
	if err != nil {
		t.Fatal(err)
	}
	iv := readAndValidateZipXML(t, invOnly.Content)
	if strings.Contains(iv["docProps/core.xml"], "DOCX_INV") || !strings.Contains(iv["word/document.xml"], "DOCX_INV") {
		t.Fatal("invisible-only docx mismatch")
	}
}

func readAndValidateZipXML(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("open zip failed: %v", err)
	}
	out := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		content := readZipEntryString(t, f)
		assertValidXMLString(t, f.Name, content)
		out[f.Name] = content
	}
	return out
}

func readZipEntryString(t *testing.T, f *zip.File) string {
	t.Helper()
	rc, err := f.Open()
	if err != nil {
		t.Fatalf("open entry %s: %v", f.Name, err)
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read entry %s: %v", f.Name, err)
	}
	return string(b)
}

func assertValidXMLString(t *testing.T, name, content string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(content))
	for {
		_, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("invalid XML in %s: %v\n%s", name, err, content)
		}
	}
}
