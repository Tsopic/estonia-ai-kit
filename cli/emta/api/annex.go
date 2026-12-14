package api

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Scalar codes from the MTA form valid for payments from 2025-01-01:
// https://www.emta.ee/sites/default/files/documents/2025-05/vorm_tsd_lisa_7_2025.pdf
// Detail grids with multiple dimensions are intentionally unsupported.
var annex7ScalarCodes = strings.Fields("7008 7080 7012 7014 7016 7217 7218 7219 7200 7030 7040 7050 7060 7070 7160 7170 7180 7190 7022 7290 7300 7310 7320 7330 7301 7302 7311 7331 7303 7304 7312 7332 7600 7610 7620 7630 7640 7660")

var annexPersonalCode = regexp.MustCompile(`\b[0-9]{11}\b`)
var annex7CodeShape = regexp.MustCompile(`^7[0-9]{3}$`)
var annexDecimal = regexp.MustCompile(`^[+-]?[0-9]+([.,][0-9]+)?$`)

// ParseAnnex reads display tables, never calculates tax or fills absent values.
// INF 1 identifiers are always masked; address and contact columns are omitted.
func ParseAnnex(data []byte, kind string) ([][]string, error) {
	if kind != "annex7" && kind != "inf1" {
		return nil, fmt.Errorf("unsupported annex kind %q", kind)
	}
	tables := htmlTables(data, kind == "inf1")
	if len(tables) == 0 {
		rows, err := CSVRows(data)
		if err != nil {
			return nil, fmt.Errorf("reading %s table: invalid CSV", kind)
		}
		tables = [][][]string{rows}
	}
	var result [][]string
	for _, table := range tables {
		var rows [][]string
		var err error
		if kind == "annex7" {
			rows, err = parseAnnex7Table(table)
		} else {
			rows, err = parseINF1Table(table)
		}
		if err != nil {
			return nil, err
		}
		if len(rows) > 1 {
			if result != nil && strings.Join(result[0], "\x00") != strings.Join(rows[0], "\x00") {
				return nil, fmt.Errorf("inconsistent %s table columns", kind)
			}
			if result == nil {
				result = rows
			} else {
				result = append(result, rows[1:]...)
			}
		}
	}
	if len(result) < 2 {
		return nil, fmt.Errorf("no recognized %s records: unsupported layout, empty data, or wrong annex", kind)
	}
	return result, nil
}

func annexSafe(s string) string {
	return annexPersonalCode.ReplaceAllString(CleanCell(s), "[redacted]")
}

func annexAmount(s string) (string, bool) {
	s = CleanCell(s)
	if s == "" {
		return "", true
	}
	// Retain the supplied decimal and grouping text, without float conversion.
	compact := strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "").Replace(s)
	return s, annexDecimal.MatchString(compact)
}

func parseAnnex7Table(table [][]string) ([][]string, error) {
	rows := [][]string{{"Code", "Description", "Amount"}}
	for _, row := range table {
		if len(row) == 1 && annex7CodeShape.MatchString(CleanCell(row[0])) {
			return nil, fmt.Errorf("unsupported annex7 scalar row layout: missing amount cell")
		}
		codeIndex := -1
		for i, cell := range row {
			if i == len(row)-1 {
				continue
			}
			for _, code := range annex7ScalarCodes {
				if CleanCell(cell) == code {
					if codeIndex >= 0 {
						return nil, fmt.Errorf("unsupported annex7 layout: multiple form codes in one row")
					}
					codeIndex = i
				}
			}
		}
		if codeIndex < 0 {
			for _, cell := range row[:max(0, len(row)-1)] {
				if annex7CodeShape.MatchString(CleanCell(cell)) {
					return nil, fmt.Errorf("unsupported annex7 detail or unknown code layout")
				}
			}
			continue
		}
		// Supported scalar layouts: code/amount, code/description/amount,
		// and description/code/amount. No amount cell means missing data.
		if len(row) < 2 || len(row) > 3 || codeIndex == len(row)-1 {
			return nil, fmt.Errorf("unsupported annex7 scalar row layout")
		}
		amount, ok := annexAmount(row[len(row)-1])
		if !ok {
			return nil, fmt.Errorf("invalid annex7 amount for code %s", CleanCell(row[codeIndex]))
		}
		description := ""
		if len(row) == 3 {
			description = annexSafe(row[1-codeIndex])
		}
		rows = append(rows, []string{CleanCell(row[codeIndex]), description, amount})
	}
	return rows, nil
}

// INF 1 source, valid for payments from 2025-01-01:
// https://www.emta.ee/sites/default/files/documents/2025-01/tsd_inf_1_vorm_2025.pdf
var inf1Fields = []struct {
	code, label string
	aliases     []string
	amount      bool
}{
	{"13000", "Recipient ID (masked)", []string{"isikukood", "isiku- või registrikood", "isiku- või registrikood eestis", "recipient id", "personal code"}, false},
	{"13010", "Foreign ID (masked)", []string{"foreign id"}, false},
	{"13020", "Recipient", []string{"nimi", "ees- ja perekonnanimi või nimi", "recipient", "recipient name", "name", "saaja"}, false},
	{"13050", "Payment type", []string{"liik", "väljamakse liik", "payment type"}, false},
	{"13060", "Amount", []string{"summa", "väljamakse summa", "amount", "payment amount"}, true},
	{"13070", "Taxed equity payment", nil, true},
	{"13072", "Tax-exempt amount", nil, true},
	{"13073", "Withholding rate", nil, true},
	{"13074", "Withheld income tax", nil, true},
}

// In the e-MTA view the header label is translated, with the stable field
// code in italics. A payment type includes an abbreviation and a full list
// of possible options. Only the selected option is a transaction value.
func inf1Cell(n *html.Node) string {
	for el := range n.Descendants() {
		if el.Type != html.ElementNode {
			continue
		}
		if n.Data == "th" && el.Data == "i" {
			code := nodeText(el)
			if len(code) == 5 && strings.HasPrefix(code, "130") && declarationIDPattern.MatchString(code) {
				return code
			}
		}
		if el.Data == "select" {
			for opt := range el.Descendants() {
				if opt.Type != html.ElementNode || opt.Data != "option" {
					continue
				}
				for _, a := range opt.Attr {
					if a.Key == "selected" {
						return CleanCell(attribute(opt, "value"))
					}
				}
			}
			return ""
		}
	}
	return nodeText(n)
}

func inf1Header(row []string) map[int]int {
	columns := map[int]int{}
	for i, cell := range row {
		s := strings.ToLower(CleanCell(cell))
		for field, spec := range inf1Fields {
			if s == spec.code {
				columns[field] = i
				continue
			}
			for _, alias := range spec.aliases {
				if s == alias {
					columns[field] = i
				}
			}
		}
	}
	return columns
}

func isINF1Header(columns map[int]int) bool {
	_, paymentType := columns[3]
	_, amount := columns[4]
	_, name := columns[2]
	_, identifier := columns[0]
	return paymentType && amount && (name || identifier)
}

func parseINF1Table(table [][]string) ([][]string, error) {
	var rows [][]string
	var columns map[int]int
	var fields []int
	width := 0
	for _, row := range table {
		candidate := inf1Header(row)
		if isINF1Header(candidate) {
			if columns != nil {
				if len(candidate) != len(columns) || len(row) != width {
					return nil, fmt.Errorf("inconsistent INF 1 table headers")
				}
				// A repeated header may not silently change column positions.
				for field, col := range columns {
					if other, ok := candidate[field]; !ok || other != col {
						return nil, fmt.Errorf("inconsistent INF 1 table headers")
					}
				}
				continue
			}
			columns = candidate
			width = len(row)
			header := []string{}
			for field, spec := range inf1Fields {
				if _, ok := columns[field]; ok {
					fields = append(fields, field)
					header = append(header, spec.label)
				}
			}
			rows = [][]string{header}
			continue
		}
		if columns == nil {
			continue
		}
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		if len(row) != width {
			return nil, fmt.Errorf("unsupported INF 1 row width")
		}
		if CleanCell(row[columns[3]]) == "" {
			return nil, fmt.Errorf("missing INF 1 payment type")
		}
		record := []string{}
		for _, field := range fields {
			s := row[columns[field]]
			if field == 0 || field == 1 {
				if CleanCell(s) != "" {
					s = "[redacted]"
				}
			} else if inf1Fields[field].amount {
				var ok bool
				s, ok = annexAmount(s)
				if !ok {
					return nil, fmt.Errorf("invalid INF 1 numeric value in column %s", inf1Fields[field].code)
				}
			}
			if inf1Fields[field].amount {
				record = append(record, s)
			} else {
				record = append(record, annexSafe(s))
			}
		}
		rows = append(rows, record)
	}
	return rows, nil
}
