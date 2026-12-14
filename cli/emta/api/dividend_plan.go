package api

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// DividendPlan describes removal of one entirely erroneous domestic DK payment.
// Amounts come from the declaration; no tax rate is inferred or recalculated.
type DividendPlan struct {
	Amount string `json:"amount"`
	Tax    string `json:"tax"`
	Before string `json:"before"`
	After  string `json:"after"`
}

var dividendCLIAmount = regexp.MustCompile(`^[0-9]+\.[0-9]{2}$`)
var dividendPortalAmount = regexp.MustCompile(`^([0-9]+|[0-9]{1,3}( [0-9]{3})+)([.,][0-9]{1,2})?$`)

func dividendCents(s string) (int64, error) {
	s = strings.TrimSpace(strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(s))
	if s == "" {
		return 0, nil
	}
	if !dividendPortalAmount.MatchString(s) {
		return 0, fmt.Errorf("invalid exact-cent EUR amount")
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), ",", ".")
	parts := strings.Split(s, ".")
	fraction := "00"
	if len(parts) == 2 {
		fraction = (parts[1] + "0")[:2]
	}
	cents, err := strconv.ParseInt(parts[0]+fraction, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("EUR amount exceeds supported range")
	}
	return cents, nil
}

func dividendEUR(cents int64) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// PlanDividendRemoval validates parser output offline. The caller must separately
// obtain the owner's confirmation that the entire declared payment never occurred.
func PlanDividendRemoval(summary *TSDSummary, annex, inf [][]string, amount string) (*DividendPlan, error) {
	if !dividendCLIAmount.MatchString(amount) {
		return nil, fmt.Errorf("amount must use positive EUR format 1234.56")
	}
	target, err := dividendCents(amount)
	if err != nil || target <= 0 {
		return nil, fmt.Errorf("amount must be positive exact-cent EUR within supported range")
	}
	if summary == nil || summary.Currency != "EUR" {
		return nil, fmt.Errorf("an EUR TSD summary is required")
	}
	required := map[string]bool{"110": true, "114": true, "115": true, "116": true, "117": true, "118": true, "119": true}
	totals := map[string]int64{}
	for _, line := range summary.Lines {
		code := strings.TrimSpace(line.Code)
		if _, exists := totals[code]; exists {
			return nil, fmt.Errorf("duplicate summary code %s", code)
		}
		value, e := dividendCents(line.Amount)
		if e != nil {
			return nil, fmt.Errorf("summary code %s: %w", code, e)
		}
		if !required[code] && value != 0 {
			return nil, fmt.Errorf("unsupported nonzero summary code %s", code)
		}
		totals[code] = value
	}
	for code := range required {
		if _, ok := totals[code]; !ok {
			return nil, fmt.Errorf("missing summary code %s", code)
		}
	}
	tax, before := totals["114"], totals["118"]
	if tax <= 0 || totals["119"] != 0 {
		return nil, fmt.Errorf("summary requires positive code 114 and zero refund 119")
	}
	remaining := before
	for _, code := range []string{"110", "114", "115", "116", "117"} {
		if totals[code] > remaining {
			return nil, fmt.Errorf("summary code 118 does not balance")
		}
		remaining -= totals[code]
	}
	if remaining != 0 {
		return nil, fmt.Errorf("summary code 118 does not balance")
	}
	if len(annex) < 2 || strings.Join(annex[0], "\x00") != "Code\x00Description\x00Amount" {
		return nil, fmt.Errorf("unsupported annex 7 parser output")
	}
	values := map[string]int64{}
	for _, row := range annex[1:] {
		if len(row) != 3 {
			return nil, fmt.Errorf("unsupported annex 7 row width")
		}
		code := row[0]
		if _, exists := values[code]; exists {
			return nil, fmt.Errorf("duplicate annex 7 code %s", code)
		}
		value, e := dividendCents(row[2])
		if e != nil {
			return nil, fmt.Errorf("annex 7 code %s: %w", code, e)
		}
		switch code {
		case "7008", "7217", "7218", "7200", "7040", "7050", "7070":
		default:
			if value != 0 {
				return nil, fmt.Errorf("unsupported nonzero annex 7 code %s", code)
			}
		}
		values[code] = value
	}
	if values["7008"] != target {
		return nil, fmt.Errorf("annex 7 code 7008 must equal the full requested amount")
	}
	for _, code := range []string{"7217", "7218", "7200"} {
		if values[code] != tax {
			return nil, fmt.Errorf("annex 7 code %s must equal summary tax 114", code)
		}
	}
	if len(inf) != 2 || len(inf[0]) != len(inf[1]) {
		return nil, fmt.Errorf("exactly one INF 1 recipient is required")
	}
	fields := map[string]string{}
	for i, label := range inf[0] {
		if _, exists := fields[label]; exists {
			return nil, fmt.Errorf("duplicate INF 1 column")
		}
		known := false
		for _, spec := range inf1Fields {
			if spec.label == label {
				known = true
				break
			}
		}
		if !known {
			return nil, fmt.Errorf("unsupported INF 1 column")
		}
		fields[label] = strings.TrimSpace(inf[1][i])
	}
	if fields["Recipient ID (masked)"] != "[redacted]" || fields["Foreign ID (masked)"] != "" || fields["Recipient"] == "" || fields["Recipient"] == "[redacted]" || fields["Payment type"] != "DK" {
		return nil, fmt.Errorf("INF 1 requires one named domestic DK recipient")
	}
	payout, e := dividendCents(fields["Amount"])
	if e != nil || payout != target {
		return nil, fmt.Errorf("INF 1 amount must equal the full requested amount")
	}
	for _, spec := range inf1Fields {
		if !spec.amount || spec.label == "Amount" {
			continue
		}
		value, e := dividendCents(fields[spec.label])
		if e != nil || value != 0 {
			return nil, fmt.Errorf("INF 1 column %s must be blank or zero", spec.code)
		}
	}
	return &DividendPlan{Amount: dividendEUR(target), Tax: dividendEUR(tax), Before: dividendEUR(before), After: dividendEUR(before - tax)}, nil
}
