package importexport

// Spreadsheet reading for the PHP upload fields (.csv/.ods/.xlsx/.xls
// on Bulk SMS + Bulk Contacts). CSV/XLSX reuse the existing readers;
// ODS is parsed from content.xml table rows; legacy binary .xls has no
// stdlib reader, so its printable cell strings are recovered as one
// pseudo-row per line of text — enough for the number extraction both
// callers do, and honest about not being a full BIFF parser.

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"regexp"
	"strings"

	"archive/zip"
)

// ReadSpreadsheetRows returns rows for an uploaded spreadsheet by
// filename extension; unknown extensions fall back to CSV/text.
func ReadSpreadsheetRows(data []byte, filename string) ([][]string, error) {
	name := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(name, ".xlsx"):
		return readXLSX(data)
	case strings.HasSuffix(name, ".ods"):
		return readODS(data)
	case strings.HasSuffix(name, ".xls"):
		return readXLSText(data), nil
	default:
		return csv.NewReader(bytes.NewReader(data)).ReadAll()
	}
}

// SpreadsheetText flattens rows to plain text for number extraction.
func SpreadsheetText(rows [][]string) string {
	var b strings.Builder
	for _, row := range rows {
		b.WriteString(strings.Join(row, ","))
		b.WriteByte('\n')
	}
	return b.String()
}

type odsDocument struct {
	Rows []struct {
		Cells []struct {
			Paragraphs []string `xml:"p"`
		} `xml:"table-cell"`
	} `xml:"body>spreadsheet>table>table-row"`
}

func readODS(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name != "content.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		// Strip namespace prefixes so encoding/xml path tags match.
		content = regexp.MustCompile(`</[a-zA-Z0-9]+:`).ReplaceAll(content, []byte("</"))
		content = regexp.MustCompile(`<[a-zA-Z0-9]+:`).ReplaceAll(content, []byte("<"))
		content = regexp.MustCompile(`\s[a-zA-Z0-9]+:[a-zA-Z0-9-]+="[^"]*"`).ReplaceAll(content, nil)
		var doc odsDocument
		if err := xml.Unmarshal(content, &doc); err != nil {
			return nil, err
		}
		rows := make([][]string, 0, len(doc.Rows))
		for _, row := range doc.Rows {
			cells := make([]string, 0, len(row.Cells))
			for _, cell := range row.Cells {
				cells = append(cells, strings.Join(cell.Paragraphs, " "))
			}
			rows = append(rows, cells)
		}
		return rows, nil
	}
	return nil, io.ErrUnexpectedEOF
}

// readXLSText recovers printable strings (ASCII + UTF-16LE runs) from a
// legacy .xls so embedded phone numbers survive extraction.
func readXLSText(data []byte) [][]string {
	var rows [][]string
	flush := func(s string) {
		if strings.TrimSpace(s) != "" {
			rows = append(rows, []string{s})
		}
	}
	var ascii strings.Builder
	for _, b := range data {
		if b >= 0x20 && b < 0x7f {
			ascii.WriteByte(b)
		} else {
			if ascii.Len() >= 4 {
				flush(ascii.String())
			}
			ascii.Reset()
		}
	}
	if ascii.Len() >= 4 {
		flush(ascii.String())
	}
	// UTF-16LE runs: printable byte followed by a zero byte.
	var wide strings.Builder
	for i := 0; i+1 < len(data); i += 2 {
		if data[i] >= 0x20 && data[i] < 0x7f && data[i+1] == 0 {
			wide.WriteByte(data[i])
		} else {
			if wide.Len() >= 4 {
				flush(wide.String())
			}
			wide.Reset()
		}
	}
	if wide.Len() >= 4 {
		flush(wide.String())
	}
	return rows
}
