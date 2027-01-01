package api

import (
	"strings"
	"testing"
)

const inf14SyntheticXML = `<inf14><regKood>12345678</regKood><aasta>2026</aasta><c22200_kulud_kokku>400</c22200_kulud_kokku><c22210_tootajate_arv>2</c22210_tootajate_arv></inf14>`

func TestParseINF14Valid(t *testing.T) {
	for name, data := range map[string]string{
		"plain":                     inf14SyntheticXML,
		"double quoted declaration": `<?xml version="1.0" encoding="UTF-8"?>` + inf14SyntheticXML,
		"single quoted declaration": `<?xml version='1.0' encoding='UTF-8'?>` + inf14SyntheticXML,
		"version only":              `<?xml version='1.0'?>` + inf14SyntheticXML,
		"standalone":                `<?xml version="1.0" encoding="utf-8" standalone="yes"?>` + inf14SyntheticXML,
		"whitespace":                "\n\t" + strings.ReplaceAll(inf14SyntheticXML, "><", ">\n<") + "\r\n",
		"different order":           `<inf14><c22210_tootajate_arv>2</c22210_tootajate_arv><c22200_kulud_kokku>400</c22200_kulud_kokku><aasta>2026</aasta><regKood>12345678</regKood></inf14>`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ParseINF14([]byte(data), "12345678", "2026")
			want := INF14{Company: "12345678", Year: "2026", Expenses: "400", Employees: "2"}
			if err != nil || got != want {
				t.Fatalf("got %#v, %v; want %#v", got, err, want)
			}
		})
	}
	for _, field := range []string{"c22200_kulud_kokku", "c22210_tootajate_arv"} {
		for _, value := range []string{"1", strings.Repeat("9", 22)} {
			data := replaceINF14Field(inf14SyntheticXML, field, value)
			if _, err := ParseINF14([]byte(data), "12345678", "2026"); err != nil {
				t.Fatalf("valid %s boundary rejected: %v", field, err)
			}
		}
	}
	data := replaceINF14Field(inf14SyntheticXML, "aasta", "2018")
	if _, err := ParseINF14([]byte(data), "12345678", "2018"); err != nil {
		t.Fatalf("first supported year rejected: %v", err)
	}
}

func TestParseINF14RejectsInvalidDocument(t *testing.T) {
	cases := map[string]string{
		"empty":                  "",
		"oversized":              strings.Repeat(" ", maxINF14XMLBytes+1),
		"wrong root":             strings.ReplaceAll(inf14SyntheticXML, "inf14", "INF14"),
		"root attribute":         strings.Replace(inf14SyntheticXML, "<inf14>", `<inf14 private="secret">`, 1),
		"root namespace":         strings.Replace(inf14SyntheticXML, "<inf14>", `<inf14 xmlns="urn:test">`, 1),
		"namespace declaration":  strings.Replace(inf14SyntheticXML, "<inf14>", `<inf14 xmlns:x="urn:test">`, 1),
		"unbound prefix":         strings.ReplaceAll(inf14SyntheticXML, "regKood", "x:regKood"),
		"field namespace":        strings.Replace(inf14SyntheticXML, "<regKood>", `<regKood xmlns="urn:test">`, 1),
		"field attribute":        strings.Replace(inf14SyntheticXML, "<aasta>", `<aasta value="2026">`, 1),
		"other section":          strings.Replace(inf14SyntheticXML, "</inf14>", "<osa1>1</osa1></inf14>", 1),
		"quarter":                strings.Replace(inf14SyntheticXML, "</inf14>", "<kvartal>1</kvartal></inf14>", 1),
		"nested":                 replaceINF14Field(inf14SyntheticXML, "regKood", "<code>12345678</code>"),
		"root mixed content":     strings.Replace(inf14SyntheticXML, "<inf14>", "<inf14>secret", 1),
		"field mixed content":    replaceINF14Field(inf14SyntheticXML, "regKood", "1234<code/>5678"),
		"comment":                strings.Replace(inf14SyntheticXML, "<inf14>", "<inf14><!--secret-->", 1),
		"field comment":          replaceINF14Field(inf14SyntheticXML, "regKood", "1234<!--secret-->5678"),
		"doctype":                `<!DOCTYPE inf14>` + inf14SyntheticXML,
		"external entity":        `<!DOCTYPE inf14 [<!ENTITY x SYSTEM "file:///private">]>` + inf14SyntheticXML,
		"processing instruction": `<?private secret?>` + inf14SyntheticXML,
		"late declaration":       " \n<?xml version='1.0'?>" + inf14SyntheticXML,
		"duplicate declaration":  `<?xml version='1.0'?><?xml version='1.0'?>` + inf14SyntheticXML,
		"wrong encoding":         `<?xml version='1.0' encoding='ISO-8859-1'?>` + inf14SyntheticXML,
		"invalid declaration":    `<?xml encoding='UTF-8'?>` + inf14SyntheticXML,
		"mismatched quotes":      `<?xml version='1.0"?>` + inf14SyntheticXML,
		"leading CDATA":          "<![CDATA[ ]]>" + inf14SyntheticXML,
		"trailing CDATA":         inf14SyntheticXML + "<![CDATA[ ]]>",
		"leading reference":      "&#32;" + inf14SyntheticXML,
		"trailing reference":     inf14SyntheticXML + "&#32;",
		"declaration form feed":  "<?xml version=\"1.0\"\f?>" + inf14SyntheticXML,
		"trailing text":          inf14SyntheticXML + "secret",
		"trailing element":       inf14SyntheticXML + "<private/>",
		"second document":        inf14SyntheticXML + inf14SyntheticXML,
		"trailing comment":       inf14SyntheticXML + "<!--secret-->",
		"truncated":              strings.TrimSuffix(inf14SyntheticXML, "</inf14>"),
		"mismatched tags":        strings.Replace(inf14SyntheticXML, "</aasta>", "</year>", 1),
		"unknown entity":         replaceINF14Field(inf14SyntheticXML, "regKood", "&private;"),
		"invalid utf8":           inf14SyntheticXML + string([]byte{0xff}),
		"invalid control":        inf14SyntheticXML + "\x00",
	}
	for _, field := range []string{"regKood", "aasta", "c22200_kulud_kokku", "c22210_tootajate_arv"} {
		cases["missing "+field] = replaceINF14Field(inf14SyntheticXML, field, "")
		cases["duplicate "+field] = strings.Replace(inf14SyntheticXML, "</inf14>", "<"+field+">1</"+field+"></inf14>", 1)
		start := strings.Index(inf14SyntheticXML, "<"+field+">")
		end := strings.Index(inf14SyntheticXML, "</"+field+">") + len(field) + 3
		cases["absent "+field] = inf14SyntheticXML[:start] + inf14SyntheticXML[end:]
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			assertINF14Rejected(t, data, "12345678", "2026")
		})
	}
}

func TestParseINF14RejectsInvalidValues(t *testing.T) {
	for _, field := range []string{"c22200_kulud_kokku", "c22210_tootajate_arv"} {
		for _, value := range []string{"0", "00", "01", "-1", "+1", "1.0", "1,0", "1e2", " 1", "1 ", "1\n", "１", strings.Repeat("9", 23)} {
			t.Run(field+"="+value, func(t *testing.T) {
				assertINF14Rejected(t, replaceINF14Field(inf14SyntheticXML, field, value), "12345678", "2026")
			})
		}
	}
	for _, company := range []string{"", "1234567", "123456789", "1234567x", " 12345678", "87654321"} {
		assertINF14Rejected(t, inf14SyntheticXML, company, "2026")
		assertINF14Rejected(t, replaceINF14Field(inf14SyntheticXML, "regKood", company), "12345678", "2026")
	}
	for _, year := range []string{"", "2017", "026", "10000", "20x6", "2026 ", "2025"} {
		assertINF14Rejected(t, inf14SyntheticXML, "12345678", year)
		assertINF14Rejected(t, replaceINF14Field(inf14SyntheticXML, "aasta", year), "12345678", "2026")
	}
}

func assertINF14Rejected(t *testing.T, data, company, year string) {
	t.Helper()
	got, err := ParseINF14([]byte(data), company, year)
	if err == nil || got != (INF14{}) {
		t.Fatalf("expected rejection with empty result, got %#v, %v", got, err)
	}
	if err.Error() != "invalid INF14 XML or declaration values" {
		t.Fatalf("error must be redacted, got %q", err)
	}
}

func replaceINF14Field(data, field, value string) string {
	start := strings.Index(data, "<"+field+">") + len(field) + 2
	end := strings.Index(data, "</"+field+">")
	return data[:start] + value + data[end:]
}
