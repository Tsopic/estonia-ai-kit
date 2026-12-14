package api

import (
	"strings"
	"testing"
)

func TestPrepaymentPreservesEvidenceAndExactAmounts(t *testing.T) {
	body := "\ufeffKuupäev;Summa;Kande liik;Selgitus;Viitenumber\n01.12.2026;1 234,56;Laekumine;Panga ülekanne;000123\n02.12.2026;-1 234,56;Nõude tasumine;Käibemaks;000123\n03.12.2026;1234,56;Muu;Sama summa;000999\n"
	result, err := ParsePrepayment([]byte(body), "2026-12-01", "2026-12-03")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Transactions) != 3 || result.Currency != "EUR" {
		t.Fatalf("unexpected result: %+v", result)
	}
	for i, want := range []struct{ date, amount, kind string }{{"2026-12-01", "1234.56", "inflow"}, {"2026-12-02", "-1234.56", "settlement"}, {"2026-12-03", "1234.56", "unknown"}} {
		got := result.Transactions[i]
		if got.Date != want.date || got.Amount != want.amount || got.Kind != want.kind {
			t.Errorf("row %d: %+v", i, got)
		}
	}
	if result.Columns[4] != "Viitenumber" || result.Transactions[0].Cells[4] != "000123" || result.Transactions[1].Cells[3] != "Käibemaks" {
		t.Fatalf("source evidence lost: %+v", result)
	}
	filtered, err := ParsePrepayment([]byte(body), "2026-12-02", "2026-12-02")
	if err != nil || len(filtered.Transactions) != 1 || filtered.Transactions[0].Kind != "settlement" {
		t.Fatalf("inclusive filter: %+v, %v", filtered, err)
	}
}

func TestPrepaymentDedicatedColumnsAndHTML(t *testing.T) {
	body := []byte(`<html><table><tr><th>Other</th></tr><tr><td>ignored</td></tr></table><table><tr><th>Date</th><th>Inflow</th><th>Settlement</th><th>Description</th></tr><tr><td>2026-12-01</td><td>9007199254740993.01</td><td></td><td>A &amp; B</td></tr><tr><td>2026-12-02</td><td>0.00</td><td>20.5</td><td>VAT</td></tr></table></html>`)
	result, err := ParsePrepayment(body, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Transactions) != 2 || result.Transactions[0].Inflow != "9007199254740993.01" || result.Transactions[0].Kind != "inflow" || result.Transactions[0].Cells[3] != "A & B" || result.Transactions[1].Settlement != "20.50" || result.Transactions[1].Kind != "settlement" {
		t.Fatalf("unexpected HTML result: %+v", result)
	}
	result, err = ParsePrepayment([]byte("Date,Amount,Description\n2026-12-01,\"1,25\",\"quoted, details\"\n"), "", "")
	if err != nil || result.Transactions[0].Amount != "1.25" || result.Transactions[0].Cells[2] != "quoted, details" {
		t.Fatalf("quoted CSV: %+v %v", result, err)
	}
}

func TestPrepaymentRejectsMalformedExportsBeforeFiltering(t *testing.T) {
	for _, tc := range []struct{ name, input, from, to string }{
		{name: "invalid money", input: "Date;Amount\n2026-12-01;NaN\n"},
		{name: "excess precision", input: "Date;Amount\n2026-12-01;1.001\n"},
		{name: "ambiguous separators", input: "Date;Amount\n2026-12-01;1,234.56\n"},
		{name: "invalid grouping", input: "Date;Amount\n2026-12-01;12 34,56\n"},
		{name: "invalid calendar day", input: "Date;Amount\n2026-02-30;1\n"},
		{name: "unfiltered invalid row", input: "Date;Amount\n2026-12-01;1\n2026-12-02;bad\n", from: "2026-12-01", to: "2026-12-01"},
		{name: "short row", input: "Date;Amount;Description\n2026-12-01;1\n"},
		{name: "duplicate monetary role", input: "Date;Amount;Summa\n2026-12-01;1;2\n"},
		{name: "missing date header", input: "Something;Amount\nx;1\n"},
		{name: "missing amount", input: "Date;Inflow;Settlement\n2026-12-01;;\n"},
		{name: "non EUR", input: "Date;Amount;Currency\n2026-12-01;1;USD\n"},
		{name: "conflicting type", input: "Date;Inflow;Type\n2026-12-01;1;Settlement\n"},
		{name: "invalid from", input: "Date;Amount\n", from: "01.12.2026"},
		{name: "reversed range", input: "Date;Amount\n", from: "2026-12-02", to: "2026-12-01"},
		{name: "broken quoting", input: "Date;Amount\n2026-12-01;\"1\n"},
		{name: "invalid encoding", input: "Date;Amount\n2026-12-01;\xff\n"},
		{name: "multiple tables", input: strings.Repeat("<table><tr><th>Date</th><th>Amount</th></tr></table>", 2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParsePrepayment([]byte(tc.input), tc.from, tc.to)
			if err == nil || result != nil {
				t.Fatalf("accepted malformed export: %+v, %v", result, err)
			}
		})
	}
}
