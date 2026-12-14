package api

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// CleanCell normalizes whitespace and removes terminal control characters.
func CleanCell(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ' '
		}
		return r
	}, s)), " ")
}

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(p *html.Node) {
		if p.Type == html.TextNode {
			b.WriteString(p.Data)
			return
		}
		if p.Type == html.ElementNode {
			switch p.Data {
			case "table", "script", "style", "template", "noscript":
				return
			case "br", "p", "div":
				b.WriteByte(' ')
			case "input":
				switch strings.ToLower(attribute(p, "type")) {
				case "", "number", "text":
					b.WriteString(attribute(p, "value"))
				}
				return
			}
		}
		for c := p.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
	}
	visit(n)
	return CleanCell(b.String())
}

// HTMLTables preserves row boundaries. Nested tables are independent.
func HTMLTables(body []byte) [][][]string {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil
	}
	var result [][][]string
	var walk func(*html.Node, *[][]string, *[]string)
	walk = func(n *html.Node, table *[][]string, row *[]string) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "template", "noscript":
				return
			case "table":
				var rows [][]string
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, &rows, nil)
				}
				if len(rows) > 0 {
					result = append(result, rows)
				}
				return
			case "tr":
				if table == nil {
					return
				}
				var cells []string
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, table, &cells)
				}
				if len(cells) > 0 {
					*table = append(*table, cells)
				}
				return
			case "td", "th":
				if row != nil {
					*row = append(*row, nodeText(n))
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, table, row)
		}
	}
	walk(doc, nil, nil)
	return result
}

// CSVRows recognizes exports by the first non-empty header, respecting quotes.
func CSVRows(body []byte) ([][]string, error) {
	body = bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(body) || bytes.IndexByte(body, 0) >= 0 {
		return nil, errors.New("expected UTF-8 table data")
	}
	for _, delim := range []rune{';', '\t', ','} {
		r := csv.NewReader(bytes.NewReader(body))
		r.Comma = delim
		r.FieldsPerRecord = -1
		r.TrimLeadingSpace = true
		var out [][]string
		for {
			rec, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				out = nil
				break
			}
			for i := range rec {
				rec[i] = CleanCell(rec[i])
			}
			if len(rec) == 1 && rec[0] == "" {
				continue
			}
			if len(out) == 0 && len(rec) < 2 {
				break
			}
			out = append(out, rec)
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	return nil, errors.New("expected UTF-8 CSV with a header and semicolon, tab or comma separators")
}
