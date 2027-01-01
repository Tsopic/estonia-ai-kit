package api

import (
	"encoding/csv"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// PrepaymentTransaction retains every exported field alongside normalized values.
// Amounts are decimal strings in EUR, never floating point numbers. Kind is
// evidence from a type or dedicated column, never a guess from an amount/sign.
type PrepaymentTransaction struct {
	Date       string   `json:"date"`
	Amount     string   `json:"amount,omitempty"`
	Inflow     string   `json:"inflow,omitempty"`
	Settlement string   `json:"settlement,omitempty"`
	Kind       string   `json:"kind"`
	Cells      []string `json:"cells"`
}

type PrepaymentStatement struct {
	Company      string                  `json:"company,omitempty"`
	Account      string                  `json:"account,omitempty"`
	From         string                  `json:"from,omitempty"`
	To           string                  `json:"to,omitempty"`
	Currency     string                  `json:"currency"`
	Columns      []string                `json:"columns"`
	Transactions []PrepaymentTransaction `json:"transactions"`
}

// ParsePrepayment parses a UTF-8 CSV export or a saved HTML table, locally.
// Header aliases are supported input shapes, not a claim of a stable EMTA API.
// All rows are validated before an inclusive date filter is applied.
func ParsePrepayment(body []byte, from, to string) (*PrepaymentStatement, error) {
	for _, bound := range []string{from, to} {
		if bound != "" {
			if _, err := time.Parse("2006-01-02", bound); err != nil {
				return nil, fmt.Errorf("date bounds must use YYYY-MM-DD")
			}
		}
	}
	if from != "" && to != "" && from > to {
		return nil, fmt.Errorf("from date must not be after to date")
	}
	if !utf8.Valid(body) {
		return nil, fmt.Errorf("export must use UTF-8 encoding")
	}
	input := strings.TrimPrefix(string(body), "\ufeff")
	var rows [][]string
	if strings.HasPrefix(strings.TrimSpace(input), "<") {
		for _, candidate := range HTMLTables([]byte(input)) {
			if len(candidate) == 0 {
				continue
			}
			if _, err := prepaymentHeaders(candidate[0]); err != nil {
				continue
			}
			if rows != nil {
				return nil, fmt.Errorf("multiple prepayment tables found; export a single statement")
			}
			rows = candidate
		}
		if rows == nil {
			return nil, fmt.Errorf("no supported prepayment table found")
		}
	} else {
		for _, delim := range []rune{';', ',', '\t'} {
			r := csv.NewReader(strings.NewReader(input))
			r.Comma = delim
			header, err := r.Read()
			if err != nil {
				continue
			}
			if _, err = prepaymentHeaders(header); err != nil {
				continue
			}
			if rows != nil {
				return nil, fmt.Errorf("ambiguous CSV delimiter")
			}
			candidate := [][]string{header}
			for {
				row, err := r.Read()
				if err == io.EOF {
					break
				}
				if err != nil {
					return nil, fmt.Errorf("malformed CSV: %w", err)
				}
				candidate = append(candidate, row)
			}
			rows = candidate
		}
		if rows == nil {
			return nil, fmt.Errorf("unsupported CSV headers: require date and amount, inflow or settlement columns")
		}
	}
	cols, err := prepaymentHeaders(rows[0])
	if err != nil {
		return nil, err
	}
	result := &PrepaymentStatement{Currency: "EUR", Columns: rows[0], Transactions: []PrepaymentTransaction{}}
	for n, row := range rows[1:] {
		if len(row) != len(rows[0]) {
			return nil, fmt.Errorf("row %d: inconsistent column count", n+2)
		}
		tx := PrepaymentTransaction{Cells: row, Kind: "unknown"}
		var explicit string
		for role, i := range cols {
			value := strings.TrimSpace(row[i])
			switch role {
			case "date":
				var date time.Time
				for _, layout := range []string{"2006-01-02", "02.01.2006"} {
					date, err = time.Parse(layout, value)
					if err == nil {
						break
					}
				}
				if err != nil {
					return nil, fmt.Errorf("row %d: invalid date", n+2)
				}
				tx.Date = date.Format("2006-01-02")
			case "currency":
				if value != "EUR" {
					return nil, fmt.Errorf("row %d: currency must be EUR", n+2)
				}
			case "type":
				explicit = prepaymentKind(value)
			case "amount", "inflow", "settlement":
				if value == "" && role != "amount" {
					continue
				}
				money, e := prepaymentMoney(value)
				if e != nil {
					return nil, fmt.Errorf("row %d: invalid %s", n+2, role)
				}
				switch role {
				case "amount":
					tx.Amount = money
				case "inflow":
					tx.Inflow = money
				case "settlement":
					tx.Settlement = money
				}
			}
		}
		hasInflow := tx.Inflow != "" && tx.Inflow != "0.00"
		hasSettlement := tx.Settlement != "" && tx.Settlement != "0.00"
		if tx.Amount == "" && tx.Inflow == "" && tx.Settlement == "" {
			return nil, fmt.Errorf("row %d: missing monetary value", n+2)
		}
		if hasInflow && !hasSettlement {
			tx.Kind = "inflow"
		}
		if hasSettlement && !hasInflow {
			tx.Kind = "settlement"
		}
		if explicit != "unknown" && explicit != "" {
			if (tx.Kind != "unknown" && tx.Kind != explicit) || (hasInflow && hasSettlement) {
				return nil, fmt.Errorf("row %d: conflicting transaction classification", n+2)
			}
			tx.Kind = explicit
		}
		if (from == "" || tx.Date >= from) && (to == "" || tx.Date <= to) {
			result.Transactions = append(result.Transactions, tx)
		}
	}
	return result, nil
}

func prepaymentHeaders(header []string) (map[string]int, error) {
	aliases := map[string]string{
		"date": "date", "transaction date": "date", "kuupäev": "date", "kande kuupäev": "date", "tehingu kuupäev": "date",
		"amount": "amount", "amount (eur)": "amount", "summa": "amount", "summa (eur)": "amount",
		"inflow": "inflow", "receipts": "inflow", "laekumine": "inflow", "laekumised": "inflow", "laekunud": "inflow",
		"settlement": "settlement", "settlements": "settlement", "tasumine": "settlement", "tasumised": "settlement", "tasutud": "settlement",
		"type": "type", "transaction type": "type", "kande liik": "type", "tehingu liik": "type", "liik": "type",
		"currency": "currency", "valuuta": "currency",
	}
	cols := map[string]int{}
	seen := map[string]bool{}
	for i, h := range header {
		key := strings.ToLower(strings.Join(strings.Fields(h), " "))
		if key == "" || seen[key] {
			return nil, fmt.Errorf("blank or duplicate export header")
		}
		seen[key] = true
		if role := aliases[key]; role != "" {
			if _, exists := cols[role]; exists {
				return nil, fmt.Errorf("duplicate %s column", role)
			}
			cols[role] = i
		}
	}
	if _, ok := cols["date"]; !ok {
		return nil, fmt.Errorf("missing date column")
	}
	for _, role := range []string{"amount", "inflow", "settlement"} {
		if _, ok := cols[role]; ok {
			return cols, nil
		}
	}
	return nil, fmt.Errorf("missing monetary column")
}

var prepaymentMoneyPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+|[0-9]{1,3}(?: [0-9]{3})+)(?:[.,][0-9]{1,2})?$`)

func prepaymentMoney(value string) (string, error) {
	value = strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(value)
	if !prepaymentMoneyPattern.MatchString(value) {
		return "", fmt.Errorf("invalid decimal money")
	}
	negative := strings.HasPrefix(value, "-")
	value = strings.TrimPrefix(strings.TrimPrefix(value, "-"), "+")
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, ",", ".")
	parts := strings.Split(value, ".")
	fraction := "00"
	if len(parts) == 2 {
		fraction = parts[1]
		if len(fraction) == 1 {
			fraction += "0"
		}
	}
	whole := new(big.Int)
	whole.SetString(parts[0], 10)
	result := whole.String() + "." + fraction
	if negative && result != "0.00" {
		result = "-" + result
	}
	return result, nil
}

func prepaymentKind(value string) string {
	switch strings.ToLower(strings.Join(strings.Fields(value), " ")) {
	case "inflow", "receipt", "laekumine", "laekumised":
		return "inflow"
	case "settlement", "tax settlement", "tasumine", "tasumised", "nõude tasumine":
		return "settlement"
	default:
		return "unknown"
	}
}
