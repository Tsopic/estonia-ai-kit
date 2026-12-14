package api

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseAnnex7PreservesAmountsAndMissingValues(t *testing.T) {
	// Synthetic display rows use the public 2025 form's code meanings.
	input := `<table><tr><th>Description</th><th>Kood</th><th>Summa</th></tr>
<tr><td>Dividends</td><td>7008</td><td>7 200,00</td></tr>
<tr><td>Income tax payable</td><td>7200</td><td>0.00</td></tr>
<tr><td>Equity contributions</td><td>7030</td><td></td></tr></table>`
	want := [][]string{{"Code", "Description", "Amount"}, {"7008", "Dividends", "7 200,00"}, {"7200", "Income tax payable", "0.00"}, {"7030", "Equity contributions", ""}}
	got, err := ParseAnnex([]byte(input), "annex7")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v; want %#v", got, err, want)
	}
	got, err = ParseAnnex([]byte("Kood;Summa\n7008;7200\n7200;2030.769230769230769230\n"), "annex7")
	want = [][]string{{"Code", "Description", "Amount"}, {"7008", "", "7200"}, {"7200", "", "2030.769230769230769230"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("CSV got %#v, %v; want %#v", got, err, want)
	}
}

func TestParseINF1MasksIdentifiersAndOmitsContacts(t *testing.T) {
	// These are fictional placeholders, not real persons or captured portal data.
	input := "13000;13010;13020;13030;13040;13050;13060;13070;13074\n00000000000;FOREIGN-TEST-1;Example Person;EE;private@example.invalid;DK;9007199254740993,01;;0\n"
	want := [][]string{
		{"Recipient ID (masked)", "Foreign ID (masked)", "Recipient", "Payment type", "Amount", "Taxed equity payment", "Withheld income tax"},
		{"[redacted]", "[redacted]", "Example Person", "DK", "9007199254740993,01", "", "0"},
	}
	got, err := ParseAnnex([]byte(input), "inf1")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v; want %#v", got, err, want)
	}
	got, err = ParseAnnex([]byte(`<table><tr><th>Recipient</th><th>Payment type</th><th>Amount</th></tr><tr><td>Example 00000000000</td><td>DK</td><td>0,00</td></tr></table>`), "inf1")
	want = [][]string{{"Recipient", "Payment type", "Amount"}, {"Example [redacted]", "DK", "0,00"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("HTML got %#v, %v; want %#v", got, err, want)
	}
}

func TestParseAnnexRejectsUnrecognizedOrAmbiguousData(t *testing.T) {
	for _, tc := range []struct{ name, kind, input, errorText string }{
		{"unsupported kind", "annex1", "", "unsupported annex kind"},
		{"login", "annex7", "<html><form>Sign in</form></html>", "invalid CSV"},
		{"wrong annex7", "annex7", "13020;13050;13060\nExample;DK;100\n", "no recognized annex7 records"},
		{"wrong inf1", "inf1", "Kood;Summa\n7008;100\n", "no recognized inf1 records"},
		{"empty inf1", "inf1", "13020;13050;13060\n", "no recognized inf1 records"},
		{"missing amount cell", "annex7", "Kood;Summa\n7008\n", "missing amount cell"},
		{"invalid amount", "annex7", "Kood;Summa\n7008;not available\n", "invalid annex7 amount"},
		{"unsupported detail", "annex7", "Kood;Summa\n7008;100\n7101;foreign-company\n", "unsupported annex7 detail"},
		{"invalid inf1 amount", "inf1", "13020;13050;13060\nExample;DK;unknown\n", "invalid INF 1 numeric value"},
		{"short inf1 row", "inf1", "13020;13050;13060\nExample;DK\n", "unsupported INF 1 row width"},
		{"inconsistent inf1 tables", "inf1", "<table><tr><th>13020</th><th>13050</th><th>13060</th></tr><tr><td>Example</td><td>DK</td><td>1</td></tr></table><table><tr><th>13000</th><th>13050</th><th>13060</th></tr><tr><td>00000000000</td><td>DK</td><td>2</td></tr></table>", "inconsistent inf1 table columns"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := ParseAnnex([]byte(tc.input), tc.kind)
			if err == nil || !strings.Contains(err.Error(), tc.errorText) || rows != nil {
				t.Fatalf("got %#v, %v; want nil rows and error containing %q", rows, err, tc.errorText)
			}
		})
	}
}

func TestPortalINF1ReadsSelectedPaymentOnly(t *testing.T) {
	const page = `<table id="Inf1Table1"><thead><tr>
<th>Isik<br><i>13000</i></th><th>Nimi<br><i>13020</i></th>
<th>Väljamakse liik<br><i>13050</i></th><th>Summa<br><i>13060</i></th>
</tr></thead>
<tbody class="template group viewing"><tr><td>template</td></tr></tbody>
<tbody class="group viewing"><tr>
<td><input type="hidden" value="sensitive"><input type="text" value="00000000000"></td>
<td><input type="text" value="Example"></td>
<td><abbr>DK</abbr><select><option value="AOT">Other</option><option selected="selected" value="DK">Dividend</option></select></td>
<td><input disabled type="text" value="2 000,00"><input type="hidden" value="1000"></td>
</tr></tbody><tbody class="total-line-group"><tr><td colspan="3">Total</td><td>0</td></tr></tbody></table>`
	rows, err := ParseAnnex([]byte(page), "inf1")
	want := [][]string{{"Recipient ID (masked)", "Recipient", "Payment type", "Amount"}, {"[redacted]", "Example", "DK", "2 000,00"}}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	if _, err := ParseAnnex([]byte(strings.Replace(page, `selected="selected"`, "", 1)), "inf1"); err == nil {
		t.Fatal("unselected option treated as a payment")
	}
}
