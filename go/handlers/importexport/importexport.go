// Package importexport handles contacts CSV/XLSX import and CSV/XLSX
// export of contacts and reports. PHP parity: maatwebsite/excel import
// (header row skipped, cols number|name|email), report exports are CSV;
// XLSX export is added here with a minimal stdlib writer (no new deps).
package importexport

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/sms"
)

// ImportContacts accepts a multipart CSV/XLSX upload (field "file"),
// header row skipped, columns number|name|email (PHP NumberImport).
// Invalid numbers are skipped and counted; duplicates by phone are skipped.
func ImportContacts(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	file, header, err := r.FormFile("file")
	if err != nil {
		return web.Back().WithError("file", "Please provide a CSV/XLSX file.")
	}
	defer file.Close()
	if header.Size > 10<<20 {
		return web.Back().WithError("file", "Maximum file size is 10MB.")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := ReadSpreadsheetRows(data, header.Filename)
	if err != nil {
		return web.Back().WithError("file", "Could not read file: "+err.Error())
	}
	// PHP bulk-contacts Status select: imported contacts get this status.
	importStatus := r.FormValue("status") != "0" && !strings.EqualFold(r.FormValue("status"), "deactive")
	groupID, _ := strconv.ParseInt(r.FormValue("group_id"), 10, 64)
	var group *models.ContactGroup
	if groupID > 0 {
		g, err := model.Query[models.ContactGroup]().
			WhereEq("id", groupID).WhereEq("user_id", user.ID).First(r)
		if err != nil {
			return web.Back().WithError("group_id", "Group not found.")
		}
		group = &g
	}
	imported, skipped := 0, 0
	for i, row := range rows {
		if i == 0 || len(row) == 0 {
			continue // header
		}
		phone, err := sms.NormalizeNumber(strings.TrimSpace(row[0]))
		if err != nil {
			skipped++
			continue
		}
		exists, _ := model.Query[models.Contact]().
			WhereEq("user_id", user.ID).WhereEq("phone", phone).Exists(r)
		if exists {
			skipped++
			continue
		}
		name := phone
		if len(row) > 1 && strings.TrimSpace(row[1]) != "" {
			name = strings.TrimSpace(row[1])
		}
		contact := models.Contact{UserID: user.ID, Name: name, Phone: phone, Status: importStatus}
		if len(row) > 2 && strings.Contains(row[2], "@") {
			email := strings.TrimSpace(row[2])
			contact.Email = &email
		}
		if err := model.Create(r, &contact); err != nil {
			skipped++
			continue
		}
		if !importStatus {
			contact.Status = false
			_ = model.Save(r, &contact)
		}
		if group != nil {
			_ = model.Attach(r, &contact, *group)
		}
		imported++
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d contacts imported, %d skipped.", imported, skipped))
	return web.Back()
}

// ExportContacts downloads contacts as CSV (default) or XLSX (?format=xlsx).
func ExportContacts(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	contacts, err := model.Query[models.Contact]().
		WhereEq("user_id", user.ID).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := [][]string{{"Number", "Name", "Email", "Status"}}
	for _, c := range contacts {
		email, status := "", "Active"
		if c.Email != nil {
			email = *c.Email
		}
		if !c.Status {
			status = "Deactive"
		}
		rows = append(rows, []string{c.Phone, c.Name, email, status})
	}
	return download(r, "contacts", rows)
}

// ExportReports downloads the user's message report (traffic CSV parity).
func ExportReports(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	messages, err := model.Query[models.Message]().
		WhereEq("user_id", user.ID).Latest().Latest("id").Limit(5000).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := [][]string{{"ID", "Recipient", "Body", "Encoding", "Segments", "Cost (paisa)", "Status", "Provider ID", "Created"}}
	for _, m := range messages {
		provider := ""
		if m.ProviderID != nil {
			provider = *m.ProviderID
		}
		rows = append(rows, []string{
			strconv.FormatInt(m.ID, 10), m.Recipient, m.Body, m.Encoding,
			strconv.FormatInt(m.Segments, 10), strconv.FormatInt(m.CostPaisa, 10),
			m.Status, provider, m.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return download(r, "sms-report", rows)
}

// TemplateFile downloads the import template (PHP download-contacts-file).
func TemplateFile(r *web.Request) *web.Response {
	rows := [][]string{{"Number", "Name", "Email"}, {"01712345678", "Example Name", "example@example.com"}}
	return download(r, "contacts-template", rows)
}

func download(r *web.Request, name string, rows [][]string) *web.Response {
	if r.URL.Query().Get("format") == "xlsx" {
		data, err := writeXLSX(rows)
		if err != nil {
			return web.Fail(err)
		}
		return web.Attachment(name+".xlsx", bytes.NewReader(data))
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	return web.Attachment(name+".csv", bytes.NewReader(buf.Bytes()))
}

// ---- minimal XLSX read/write (inline strings, first sheet) ----

type xlsxSharedStrings struct {
	Items []struct {
		Text string `xml:"t"`
	} `xml:"si"`
}

type xlsxSheet struct {
	Rows []struct {
		Cells []struct {
			Ref    string `xml:"r,attr"`
			Type   string `xml:"t,attr"`
			Value  string `xml:"v"`
			Inline *struct {
				Text string `xml:"t"`
			} `xml:"is"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

func readXLSX(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var shared []string
	var sheetData []byte
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			continue
		}
		content, _ := io.ReadAll(rc)
		rc.Close()
		switch {
		case f.Name == "xl/sharedStrings.xml":
			var ss xlsxSharedStrings
			if err := xml.Unmarshal(content, &ss); err == nil {
				for _, item := range ss.Items {
					shared = append(shared, item.Text)
				}
			}
		case strings.HasPrefix(f.Name, "xl/worksheets/sheet"):
			if sheetData == nil {
				sheetData = content
			}
		}
	}
	if sheetData == nil {
		return nil, fmt.Errorf("no worksheet found")
	}
	var sheet xlsxSheet
	if err := xml.Unmarshal(sheetData, &sheet); err != nil {
		return nil, err
	}
	rows := make([][]string, 0, len(sheet.Rows))
	for _, row := range sheet.Rows {
		cells := make([]string, 0, len(row.Cells))
		for _, cell := range row.Cells {
			// Pad to column index from ref (A=0, B=1…).
			col := 0
			for _, ch := range cell.Ref {
				if ch >= 'A' && ch <= 'Z' {
					col = col*26 + int(ch-'A'+1)
				} else {
					break
				}
			}
			for len(cells) < col-1 {
				cells = append(cells, "")
			}
			value := cell.Value
			if cell.Type == "s" {
				if idx, err := strconv.Atoi(value); err == nil && idx < len(shared) {
					value = shared[idx]
				}
			} else if cell.Inline != nil {
				value = cell.Inline.Text
			}
			cells = append(cells, value)
		}
		rows = append(rows, cells)
	}
	return rows, nil
}

func writeXLSX(rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.worksheet+xml"/></Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
	}
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for i, row := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, i+1)
		for j, value := range row {
			ref := fmt.Sprintf("%s%d", columnName(j), i+1)
			var esc bytes.Buffer
			_ = xml.EscapeText(&esc, []byte(value))
			fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, esc.String())
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	files["xl/worksheets/sheet1.xml"] = sheet.String()
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(content)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func columnName(index int) string {
	name := ""
	for index >= 0 {
		name = string(rune('A'+index%26)) + name
		index = index/26 - 1
	}
	return name
}

var _ = http.StatusOK
