package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func dividendFixture() (*TSDSummary, [][]string, [][]string) {
	summary := &TSDSummary{Currency: "EUR", Lines: []TSDSummaryLine{
		{Code: "110", Amount: "10,01"}, {Code: "114", Amount: "348,20"},
		{Code: "115", Amount: "20,02"}, {Code: "116", Amount: "3,03"},
		{Code: "117", Amount: "4,04"}, {Code: "118", Amount: "385,30"}, {Code: "119", Amount: ""},
	}}
	annex := [][]string{{"Code", "Description", "Amount"},
		{"7008", "Dividends", "1 234,56"}, {"7217", "", "348,20"},
		{"7218", "", "348.20"}, {"7200", "", "348,20"}, {"7080", "", ""},
		{"7012", "", "0"}, {"7014", "", ""}, {"7016", "", ""},
		{"7180", "", ""}, {"7040", "", "5 000,00"}, {"7050", "", "5 000,00"}, {"7070", "", "5 000,00"},
	}
	inf := [][]string{
		{"Recipient ID (masked)", "Foreign ID (masked)", "Recipient", "Payment type", "Amount", "Taxed equity payment", "Tax-exempt amount", "Withholding rate", "Withheld income tax"},
		{"[redacted]", "", "Synthetic Recipient", "DK", "1\u00a0234,56", "", "0,00", "", ""},
	}
	return summary, annex, inf
}

func TestDividendPlanUsesDeclaredTaxAndPreservesOtherTaxes(t *testing.T) {
	summary, annex, inf := dividendFixture()
	plan, err := PlanDividendRemoval(summary, annex, inf, "1234.56")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	// The declared tax intentionally does not encode a presumed statutory rate.
	if string(encoded) != `{"amount":"1234.56","tax":"348.20","before":"385.30","after":"37.10"}` {
		t.Fatalf("unexpected plan: %s", encoded)
	}
	if annex[10][2] != "5 000,00" || summary.Lines[5].Amount != "385,30" || inf[1][4] != "1\u00a0234,56" {
		t.Fatal("planning mutated source records")
	}
}

func TestDividendPlanAllowsBlankUnusedValues(t *testing.T) {
	summary, annex, inf := dividendFixture()
	for i := range summary.Lines {
		if summary.Lines[i].Code != "114" && summary.Lines[i].Code != "118" {
			summary.Lines[i].Amount = ""
		}
	}
	summary.Lines[5].Amount = "348,20"
	// The portal may omit unused annex rows and optional INF numeric columns.
	annex = annex[:5]
	inf = [][]string{inf[0][:5], inf[1][:5]}
	plan, err := PlanDividendRemoval(summary, annex, inf, "1234.56")
	if err != nil {
		t.Fatal(err)
	}
	if *plan != (DividendPlan{Amount: "1234.56", Tax: "348.20", Before: "348.20", After: "0.00"}) {
		t.Fatalf("unexpected full removal: %+v", plan)
	}
}

func TestDividendPlanRejectsUnsupportedDeclarations(t *testing.T) {
	type fixture struct {
		summary    *TSDSummary
		annex, inf [][]string
		amount     string
	}
	tests := []struct {
		name, want string
		change     func(*fixture)
	}{
		{"CLI locale", "format", func(f *fixture) { f.amount = "1 234,56" }},
		{"CLI fractional cent", "format", func(f *fixture) { f.amount = "1234.567" }},
		{"zero payout", "positive", func(f *fixture) { f.amount = "0.00" }},
		{"overflow payout", "range", func(f *fixture) { f.amount = "92233720368547758.08" }},
		{"wrong currency", "EUR TSD", func(f *fixture) { f.summary.Currency = "USD" }},
		{"missing summary", "EUR TSD", func(f *fixture) { f.summary = nil }},
		{"missing tax line", "missing summary", func(f *fixture) { f.summary.Lines = f.summary.Lines[1:] }},
		{"duplicate summary", "duplicate summary", func(f *fixture) { f.summary.Lines = append(f.summary.Lines, f.summary.Lines[0]) }},
		{"unbalanced summary", "does not balance", func(f *fixture) { f.summary.Lines[5].Amount = "385.31" }},
		{"overstated components", "does not balance", func(f *fixture) { f.summary.Lines[5].Amount = "300" }},
		{"refund", "zero refund", func(f *fixture) { f.summary.Lines[6].Amount = "1" }},
		{"zero tax", "positive code 114", func(f *fixture) { f.summary.Lines[1].Amount = "0" }},
		{"negative tax", "exact-cent", func(f *fixture) { f.summary.Lines[1].Amount = "-348.20" }},
		{"fractional cent tax", "exact-cent", func(f *fixture) { f.summary.Lines[1].Amount = "348.201" }},
		{"unsupported summary tax", "unsupported nonzero summary", func(f *fixture) { f.summary.Lines = append(f.summary.Lines, TSDSummaryLine{Code: "120", Amount: "1"}) }},
		{"wrong full payout", "7008", func(f *fixture) { f.amount = "1234.55" }},
		{"duplicate annex", "duplicate annex", func(f *fixture) { f.annex = append(f.annex, f.annex[1]) }},
		{"missing annex tax", "7217", func(f *fixture) { f.annex = append(f.annex[:2], f.annex[3:]...) }},
		{"different annex tax", "7218", func(f *fixture) { f.annex[3][2] = "348.19" }},
		{"different payable tax", "7200", func(f *fixture) { f.annex[4][2] = "348.19" }},
		{"other payout", "7080", func(f *fixture) { f.annex[5][2] = "0.01" }},
		{"other annex income", "7012", func(f *fixture) { f.annex[6][2] = "1" }},
		{"tax credit", "7180", func(f *fixture) { f.annex[9][2] = "1" }},
		{"exempt payout", "7300", func(f *fixture) { f.annex = append(f.annex, []string{"7300", "", "1"}) }},
		{"malformed grouping", "exact-cent", func(f *fixture) { f.annex[1][2] = "12 34,56" }},
		{"extra recipient", "exactly one", func(f *fixture) { f.inf = append(f.inf, f.inf[1]) }},
		{"unnamed recipient", "named domestic", func(f *fixture) { f.inf[1][2] = "" }},
		{"foreign recipient", "named domestic", func(f *fixture) { f.inf[1][1] = "[redacted]" }},
		{"no domestic ID", "named domestic", func(f *fixture) { f.inf[1][0] = "" }},
		{"different payment type", "named domestic", func(f *fixture) { f.inf[1][3] = "MDK" }},
		{"partial recipient amount", "full requested", func(f *fixture) { f.inf[1][4] = "1200" }},
		{"equity recipient payment", "13070", func(f *fixture) { f.inf[1][5] = "1" }},
		{"exempt recipient amount", "13072", func(f *fixture) { f.inf[1][6] = "1" }},
		{"recipient withholding rate", "13073", func(f *fixture) { f.inf[1][7] = "7" }},
		{"recipient withholding tax", "13074", func(f *fixture) { f.inf[1][8] = "1" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			summary, annex, inf := dividendFixture()
			f := &fixture{summary, annex, inf, "1234.56"}
			test.change(f)
			plan, err := PlanDividendRemoval(f.summary, f.annex, f.inf, f.amount)
			if err == nil || !strings.Contains(err.Error(), test.want) || plan != nil {
				t.Fatalf("plan=%+v err=%v, want refusal containing %q", plan, err, test.want)
			}
		})
	}
}
