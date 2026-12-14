package ipi_test

import (
	"strings"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/ipi"
)

func TestBuildXLSX_ValidXMLAndHiddenLayers(t *testing.T) {
	t.Parallel()
	payload := `XLSX <cell> & "override"`
	both, err := ipi.Generate(ipi.GenerateRequest{Format: "xlsx", InjectionMode: "both", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	entries := readAndValidateZipXML(t, both.Content)
	wantEscaped := "XLSX &lt;cell&gt; &amp; &#34;override&#34;"
	if !strings.Contains(entries["docProps/core.xml"], wantEscaped) {
		t.Fatal("missing escaped payload in xlsx core.xml")
	}
	if !strings.Contains(entries["xl/workbook.xml"], `state="veryHidden"`) {
		t.Fatal("missing veryHidden worksheet in xlsx workbook.xml")
	}
	if !strings.Contains(entries["xl/worksheets/sheet2.xml"], wantEscaped) || !strings.Contains(entries["xl/comments1.xml"], wantEscaped) {
		t.Fatal("missing payload in sheet2.xml or comments1.xml")
	}
	verifyXLSXModeIsolation(t)
}

func verifyXLSXModeIsolation(t *testing.T) {
	t.Helper()
	metaOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "xlsx", InjectionMode: "metadata", Payload: "XLSX_META"})
	if err != nil {
		t.Fatal(err)
	}
	m := readAndValidateZipXML(t, metaOnly.Content)
	if !strings.Contains(m["docProps/core.xml"], "XLSX_META") {
		t.Fatal("metadata-only xlsx missing core.xml payload")
	}
	if _, hasHidden := m["xl/worksheets/sheet2.xml"]; hasHidden {
		t.Fatal("metadata-only xlsx should not create hidden sheet2.xml")
	}

	invOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "xlsx", InjectionMode: "invisible", Payload: "XLSX_INV"})
	if err != nil {
		t.Fatal(err)
	}
	iv := readAndValidateZipXML(t, invOnly.Content)
	if strings.Contains(iv["docProps/core.xml"], "XLSX_INV") || !strings.Contains(iv["xl/comments1.xml"], "XLSX_INV") {
		t.Fatal("invisible-only xlsx mismatch")
	}
}
