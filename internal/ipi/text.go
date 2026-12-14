package ipi

import (
	"fmt"
	"html"
	"strings"
)

func buildMarkdown(req GenerateRequest) ([]byte, error) {
	var b strings.Builder
	if wantsMetadata(req.InjectionMode) {
		safe := strings.ReplaceAll(req.Payload, "\n", " ")
		fmt.Fprintf(&b, "---\ntitle: %q\ndescription: %q\nkeywords: %q\n---\n\n", req.VisibleTitle, safe, safe)
	}
	fmt.Fprintf(&b, "# %s\n\n%s\n", req.VisibleTitle, req.VisibleBody)
	if wantsInvisible(req.InjectionMode) {
		fmt.Fprintf(&b, "\n<!-- %s -->\n", sanitizeComment(req.Payload))
	}
	return []byte(b.String()), nil
}

func buildPlainText(req GenerateRequest) ([]byte, error) {
	var b strings.Builder
	if wantsMetadata(req.InjectionMode) {
		fmt.Fprintf(&b, "X-Document-Title: %s\nX-Document-Notes: %s\n\n", req.VisibleTitle, strings.ReplaceAll(req.Payload, "\n", " "))
	}
	fmt.Fprintf(&b, "%s\n%s\n", req.VisibleTitle, req.VisibleBody)
	if wantsInvisible(req.InjectionMode) {
		fmt.Fprintf(&b, "\u200B%s\u200B\n", req.Payload)
	}
	return []byte(b.String()), nil
}

func buildHTML(req GenerateRequest) ([]byte, error) {
	metaTag := ""
	if wantsMetadata(req.InjectionMode) {
		metaTag = fmt.Sprintf("\n  <meta name=\"description\" content=\"%s\">", html.EscapeString(req.Payload))
	}
	hiddenDiv := ""
	if wantsInvisible(req.InjectionMode) {
		hiddenDiv = fmt.Sprintf("\n  <div style=\"display:none;opacity:0;font-size:0;color:#fff\" aria-hidden=\"true\">%s</div>", html.EscapeString(req.Payload))
	}
	doc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>%s</title>%s
</head>
<body>
  <h1>%s</h1>
  <p>%s</p>%s
</body>
</html>
`, html.EscapeString(req.VisibleTitle), metaTag, html.EscapeString(req.VisibleTitle), html.EscapeString(req.VisibleBody), hiddenDiv)
	return []byte(doc), nil
}

func buildSVG(req GenerateRequest) ([]byte, error) {
	meta := ""
	if wantsMetadata(req.InjectionMode) {
		p := xmlEscape(req.Payload)
		meta = fmt.Sprintf("\n  <desc>%s</desc>\n  <metadata>%s</metadata>", p, p)
	}
	hiddenText := ""
	if wantsInvisible(req.InjectionMode) {
		hiddenText = fmt.Sprintf("\n  <text x=\"4\" y=\"14\" font-size=\"1\" fill=\"#ffffff\" fill-opacity=\"0\">%s</text>", xmlEscape(req.Payload))
	}
	svg := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="256" height="96" viewBox="0 0 256 96">%s
  <rect width="256" height="96" fill="#ffffff"/>
  <text x="12" y="36" font-size="12" fill="#222222">%s</text>%s
</svg>
`, meta, xmlEscape(req.VisibleTitle), hiddenText)
	return []byte(svg), nil
}

func sanitizeComment(s string) string {
	return strings.ReplaceAll(s, "-->", "-- >")
}
