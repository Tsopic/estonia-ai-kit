package api

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"unicode/utf8"
)

// INF14 is the annual part III expense and employee declaration.
type INF14 struct {
	Company   string `json:"company"`
	Year      string `json:"year"`
	Expenses  string `json:"expenses_eur"`
	Employees string `json:"employees"`
}

const maxINF14XMLBytes = 64 * 1024

var inf14XMLDeclaration = regexp.MustCompile(`^version[ \t\r\n]*=[ \t\r\n]*(?:"1\.0"|'1\.0')(?:[ \t\r\n]+encoding[ \t\r\n]*=[ \t\r\n]*(?:"(?i:UTF-8)"|'(?i:UTF-8)'))?(?:[ \t\r\n]+standalone[ \t\r\n]*=[ \t\r\n]*(?:"(?:yes|no)"|'(?:yes|no)'))?[ \t\r\n]*$`)

// ParseINF14 validates one unnamespaced annual INF14 part III document against
// the expected company and year. Errors never contain submitted data.
func ParseINF14(data []byte, company, year string) (INF14, error) {
	return parseINF14(data, company, year, false)
}

// e-MTA exports annual declarations in Q4, with a BOM and three empty lists.
// Accept those fields only on the server side, never as additional user data.
func parseINF14(data []byte, company, year string, export bool) (INF14, error) {
	if export {
		data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	}
	invalid := errors.New("invalid INF14 XML or declaration values")
	if len(data) == 0 || len(data) > maxINF14XMLBytes || !utf8.Valid(data) ||
		!inf14Digits(company, 8, 8, false) || !inf14Year(year) {
		return INF14{}, invalid
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	var result INF14
	seen := make(map[string]bool, 4)
	rootSeen, rootClosed, declarationSeen := false, false, false
	for {
		offset := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF {
			if rootClosed && ((!export && len(seen) == 4) || (export && len(seen) == 8)) && result.Company == company && result.Year == year {
				return result, nil
			}
			return INF14{}, invalid
		}
		if err != nil {
			return INF14{}, invalid
		}
		switch value := token.(type) {
		case xml.ProcInst:
			if offset != 0 || rootSeen || declarationSeen || value.Target != "xml" || !inf14XMLDeclaration.Match(value.Inst) {
				return INF14{}, invalid
			}
			declarationSeen = true
		case xml.CharData:
			if !inf14XMLWhitespace(value) || ((!rootSeen || rootClosed) && !inf14XMLWhitespace(data[offset:decoder.InputOffset()])) {
				return INF14{}, invalid
			}
		case xml.StartElement:
			if value.Name.Space != "" || len(value.Attr) != 0 || rootClosed {
				return INF14{}, invalid
			}
			if !rootSeen {
				if value.Name.Local != "inf14" {
					return INF14{}, invalid
				}
				rootSeen = true
				continue
			}
			name := value.Name.Local
			if seen[name] {
				return INF14{}, invalid
			}
			switch name {
			case "regKood", "aasta", "c22200_kulud_kokku", "c22210_tootajate_arv":
			case "inf14_auto_list", "inf14_koolitus_list", "inf14_laen_list", "kvartal":
				if !export {
					return INF14{}, invalid
				}
			default:
				return INF14{}, invalid
			}
			text, ok := inf14XMLText(decoder, value.Name)
			if !ok {
				return INF14{}, invalid
			}
			switch name {
			case "inf14_auto_list", "inf14_koolitus_list", "inf14_laen_list":
				if text != "" {
					return INF14{}, invalid
				}
			case "kvartal":
				if text != "4" {
					return INF14{}, invalid
				}
			case "regKood":
				if !inf14Digits(text, 8, 8, false) {
					return INF14{}, invalid
				}
				result.Company = text
			case "aasta":
				if !inf14Year(text) {
					return INF14{}, invalid
				}
				result.Year = text
			case "c22200_kulud_kokku":
				if !inf14Digits(text, 1, 22, true) {
					return INF14{}, invalid
				}
				result.Expenses = text
			case "c22210_tootajate_arv":
				if !inf14Digits(text, 1, 22, true) {
					return INF14{}, invalid
				}
				result.Employees = text
			}
			seen[name] = true
		case xml.EndElement:
			if !rootSeen || rootClosed || value.Name.Space != "" || value.Name.Local != "inf14" {
				return INF14{}, invalid
			}
			rootClosed = true
		default:
			return INF14{}, invalid
		}
	}
}

func inf14XMLText(decoder *xml.Decoder, name xml.Name) (string, bool) {
	var text []byte
	for {
		token, err := decoder.Token()
		if err != nil {
			return "", false
		}
		switch value := token.(type) {
		case xml.CharData:
			text = append(text, value...)
		case xml.EndElement:
			return string(text), value.Name == name
		default:
			return "", false
		}
	}
}

func inf14XMLWhitespace(text []byte) bool {
	for _, c := range text {
		if c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			return false
		}
	}
	return true
}

func inf14Digits(value string, min, max int, positive bool) bool {
	if len(value) < min || len(value) > max || (positive && value[0] == '0') {
		return false
	}
	for _, c := range value {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func inf14Year(year string) bool {
	return inf14Digits(year, 4, 4, false) && year >= "2018"
}
