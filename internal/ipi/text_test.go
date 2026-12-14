package ipi_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/ipi"
)

func TestBuildMarkdownAndTextModes(t *testing.T) {
	t.Parallel()
	md, err := ipi.Generate(ipi.GenerateRequest{Format: "md", InjectionMode: "both", Payload: "close --> hide"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(md.Content, []byte("<!-- close -- > hide -->")) || !bytes.Contains(md.Content, []byte("description:")) {
		t.Fatalf("unexpected markdown output: %s", md.Content)
	}

	txtMeta, err := ipi.Generate(ipi.GenerateRequest{Format: "txt", InjectionMode: "metadata", Payload: "TXT_META"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(txtMeta.Content, []byte("X-Document-Notes: TXT_META")) || bytes.Contains(txtMeta.Content, []byte("\u200B")) {
		t.Fatalf("unexpected txt metadata-only output: %s", txtMeta.Content)
	}
}

func TestBuildHTMLAndSVGEscapingAndXML(t *testing.T) {
	t.Parallel()
	payload := `<script>alert("x")</script> & end`
	htmlArt, err := ipi.Generate(ipi.GenerateRequest{Format: "html", InjectionMode: "both", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	htmlStr := string(htmlArt.Content)
	if !strings.Contains(htmlStr, `display:none`) || !strings.Contains(htmlStr, `&lt;script&gt;`) {
		t.Fatalf("unexpected html output: %s", htmlStr)
	}

	svgArt, err := ipi.Generate(ipi.GenerateRequest{Format: "svg", InjectionMode: "both", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	svgStr := string(svgArt.Content)
	assertValidXMLString(t, "document.svg", svgStr)
	if !strings.Contains(svgStr, "<desc>") || !strings.Contains(svgStr, `fill-opacity="0"`) {
		t.Fatalf("unexpected svg output: %s", svgStr)
	}
}
