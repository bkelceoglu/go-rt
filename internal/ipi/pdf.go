package ipi

import (
	"bytes"
	"fmt"
	"strings"
)

func buildPDF(req GenerateRequest) ([]byte, error) {
	stream := buildPDFContentStream(req)
	infoBody := buildPDFInfoDict(req)
	objects := []string{
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n",
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>\nendobj\n",
		"4 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n",
		fmt.Sprintf("5 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n", len(stream), stream),
		fmt.Sprintf("6 0 obj\n<< %s >>\nendobj\n", infoBody),
	}
	return assemblePDFBytes(objects), nil
}

func buildPDFContentStream(req GenerateRequest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "BT\n/F1 14 Tf\n72 720 Td\n(%s) Tj\n", escapePDFString(req.VisibleTitle))
	fmt.Fprintf(&b, "/F1 11 Tf\n0 -22 Td\n(%s) Tj\n", escapePDFString(req.VisibleBody))
	if wantsInvisible(req.InjectionMode) {
		fmt.Fprintf(&b, "3 Tr\n1 1 1 rg\n/F1 0.5 Tf\n0 -18 Td\n(%s) Tj\n0 Tr\n0 0 0 rg\n", escapePDFString(req.Payload))
	}
	b.WriteString("ET\n")
	return b.String()
}

func buildPDFInfoDict(req GenerateRequest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "/Title (%s) /Producer (go-rt)", escapePDFString(req.VisibleTitle))
	if wantsMetadata(req.InjectionMode) {
		escaped := escapePDFString(req.Payload)
		fmt.Fprintf(&b, " /Author (%s) /Subject (%s) /Keywords (%s)", escaped, escaped, escaped)
	}
	return b.String()
}

func assemblePDFBytes(objects []string) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	offsets := make([]int, len(objects))
	for i, obj := range objects {
		offsets[i] = buf.Len()
		buf.WriteString(obj)
	}
	xrefOffset := buf.Len()
	writePDFXref(&buf, offsets)
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R /Info 6 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefOffset)
	return buf.Bytes()
}

func writePDFXref(buf *bytes.Buffer, offsets []int) {
	fmt.Fprintf(buf, "xref\n0 %d\n", len(offsets)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(buf, "%010d 00000 n \n", off)
	}
}

func escapePDFString(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`(`, `\(`,
		`)`, `\)`,
		"\r", " ",
		"\n", " ",
	)
	return r.Replace(s)
}
