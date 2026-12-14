package ipi

import "fmt"

const docxRelType = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"

func buildDOCX(req GenerateRequest) ([]byte, error) {
	entries := []zipEntry{
		{name: "[Content_Types].xml", content: docxContentTypesXML()},
		{name: "_rels/.rels", content: buildRootRelsXML(docxRelType, "word/document.xml")},
		{name: "docProps/core.xml", content: buildCorePropertiesXML(req)},
		{name: "word/document.xml", content: buildDOCXDocumentXML(req)},
	}
	return writeZipArchive(entries)
}

func docxContentTypesXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>
</Types>`
}

func buildDOCXDocumentXML(req GenerateRequest) string {
	hiddenPara := ""
	if wantsInvisible(req.InjectionMode) {
		hiddenPara = fmt.Sprintf(`
    <w:p><w:r><w:rPr><w:vanish/><w:color w:val="FFFFFF"/><w:sz w:val="2"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, xmlEscape(req.Payload))
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>
    <w:p><w:r><w:t xml:space="preserve">%s</w:t></w:r></w:p>%s
    <w:sectPr/>
  </w:body>
</w:document>`, xmlEscape(req.VisibleTitle), xmlEscape(req.VisibleBody), hiddenPara)
}
