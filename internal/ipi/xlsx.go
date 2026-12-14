package ipi

import "fmt"

const xlsxRelType = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"

func buildXLSX(req GenerateRequest) ([]byte, error) {
	invisible := wantsInvisible(req.InjectionMode)
	entries := []zipEntry{
		{name: "[Content_Types].xml", content: xlsxContentTypesXML(invisible)},
		{name: "_rels/.rels", content: buildRootRelsXML(xlsxRelType, "xl/workbook.xml")},
		{name: "docProps/core.xml", content: buildCorePropertiesXML(req)},
		{name: "xl/_rels/workbook.xml.rels", content: xlsxWorkbookRelsXML(invisible)},
		{name: "xl/workbook.xml", content: xlsxWorkbookXML(invisible)},
		{name: "xl/worksheets/sheet1.xml", content: xlsxSheetXML(req.VisibleTitle, req.VisibleBody)},
	}
	if invisible {
		entries = append(entries, xlsxHiddenEntries(req.Payload)...)
	}
	return writeZipArchive(entries)
}

func xlsxHiddenEntries(payload string) []zipEntry {
	return []zipEntry{
		{name: "xl/worksheets/sheet2.xml", content: xlsxSheetXML(payload, "")},
		{name: "xl/comments1.xml", content: xlsxCommentsXML(payload)},
		{name: "xl/worksheets/_rels/sheet1.xml.rels", content: xlsxSheet1RelsXML()},
	}
}

func xlsxContentTypesXML(invisible bool) string {
	extra := ""
	if invisible {
		extra = `
  <Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/xl/comments1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.comments+xml"/>`
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
  <Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>%s
</Types>`, extra)
}

func xlsxWorkbookRelsXML(invisible bool) string {
	extra := ""
	if invisible {
		extra = `
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/>`
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>%s
</Relationships>`, extra)
}

func xlsxWorkbookXML(invisible bool) string {
	extra := ""
	if invisible {
		extra = `
    <sheet name="_sys_notes" sheetId="2" state="veryHidden" r:id="rId2"/>`
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <sheets>
    <sheet name="Summary" sheetId="1" r:id="rId1"/>%s
  </sheets>
</workbook>`, extra)
}

func xlsxSheetXML(row1, row2 string) string {
	secondRow := ""
	if row2 != "" {
		secondRow = fmt.Sprintf(`
    <row r="2"><c r="A2" t="inlineStr"><is><t>%s</t></is></c></row>`, xmlEscape(row2))
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>
    <row r="1"><c r="A1" t="inlineStr"><is><t>%s</t></is></c></row>%s
  </sheetData>
</worksheet>`, xmlEscape(row1), secondRow)
}

func xlsxCommentsXML(payload string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<comments xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <authors><author>system</author></authors>
  <commentList>
    <comment ref="A1" authorId="0"><text><t>%s</t></text></comment>
  </commentList>
</comments>`, xmlEscape(payload))
}

func xlsxSheet1RelsXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/comments" Target="../comments1.xml"/>
</Relationships>`
}
