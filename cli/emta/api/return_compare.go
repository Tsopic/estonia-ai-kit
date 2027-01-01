package api

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ReturnComparison describes only the compared fields. Neither local file proves submission.
type ReturnComparison struct {
	Form    string            `json:"form"`
	Company string            `json:"company"`
	Period  string            `json:"period"`
	Amounts map[string]string `json:"amounts_eur"`
}

var errReturn = errors.New("unsupported or mismatched return, company, period or amounts")
var xmlMoney = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

const limitReturn = 512 << 10

// Read the two supported shallow XML layouts. Keep parent boundaries and
// reject duplicate fields, attributes, directives, mixed content and extra roots.
func returnFields(raw []byte, root, group string) (map[string]string, error) {
	if len(raw) > limitReturn {
		return nil, errReturn
	}
	raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	d := xml.NewDecoder(bytes.NewReader(raw))
	fields := map[string]string{}
	var stack []string
	started, groupSeen := false, false
	for {
		off := d.InputOffset()
		tok, err := d.Token()
		if err == io.EOF && groupSeen && len(stack) == 0 {
			return fields, nil
		}
		if err != nil {
			return nil, errReturn
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if off != 0 || t.Target != "xml" || !inf14XMLDeclaration.Match(t.Inst) {
				return nil, errReturn
			}
		case xml.CharData:
			if !inf14XMLWhitespace(t) {
				return nil, errReturn
			}
		case xml.StartElement:
			if len(t.Attr) != 0 || t.Name.Space != "" {
				return nil, errReturn
			}
			name := t.Name.Local
			if len(stack) == 0 {
				if started || name != root {
					return nil, errReturn
				}
				started = true
				stack = append(stack, name)
				continue
			}
			if len(stack) == 1 && name == group {
				if groupSeen {
					return nil, errReturn
				}
				groupSeen = true
				stack = append(stack, name)
				continue
			}
			if len(stack) == 2 {
				name = group + "/" + name
			}
			if _, exists := fields[name]; exists {
				return nil, errReturn
			}
			value, ok := inf14XMLText(d, t.Name)
			if !ok {
				return nil, errReturn
			}
			fields[name] = value
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != t.Name.Local {
				return nil, errReturn
			}
			stack = stack[:len(stack)-1]
		default:
			return nil, errReturn
		}
	}
}

func takeField(fields map[string]string, k, want string) bool {
	v, ok := fields[k]
	delete(fields, k)
	return ok && v == want
}

func takeCents(fields map[string]string, k string) (int64, error) {
	v := fields[k]
	delete(fields, k)
	if !xmlMoney.MatchString(v) {
		return 0, errReturn
	}
	n, e := dividendCents(v)
	if e != nil {
		return 0, errReturn
	}
	return n, nil
}

func returnPeriod(company, period string) (string, string, error) {
	date, err := time.Parse("2006-01", period)
	if err != nil || !companyPattern.MatchString(company) || date.Year() < 2025 {
		return "", "", errReturn
	}
	return period[:4], strconv.Itoa(int(date.Month())), nil
}

// CompareContribution supports a single new contribution in a TSD annex 7,
// with neither earlier balances nor other transactions or tax liabilities.
func CompareContribution(source, export []byte, company, period string) (ReturnComparison, error) {
	yr, mo, err := returnPeriod(company, period)
	if err != nil {
		return ReturnComparison{}, err
	}
	const group = "tsd_L7_0/"
	var contribution int64
	for i, data := range [][]byte{source, export} {
		f, e := returnFields(data, "tsd_vorm", "tsd_L7_0")
		if e != nil || !takeField(f, "regKood", company) || !takeField(f, "c108_Aasta", yr) || !takeField(f, "c109_Kuu", mo) || !takeField(f, "vorm", "TSD") || !takeField(f, "laadimisViis", "P") {
			return ReturnComparison{}, errReturn
		}
		value, e := takeCents(f, group+"c7030_OmakapSm")
		if e != nil || value <= 0 {
			return ReturnComparison{}, errReturn
		}
		if i == 0 {
			if len(f) != 0 {
				return ReturnComparison{}, errReturn
			}
			contribution = value
			continue
		}
		if value != contribution {
			return ReturnComparison{}, errReturn
		}
		for _, k := range []string{"c7040_OmakapSmKokku", "c7050_OmakapSmKorrig", "c7070_OmakapValjamaksmata"} {
			n, err := takeCents(f, group+k)
			if err != nil || n != value {
				return ReturnComparison{}, errReturn
			}
		}
		for _, k := range []string{"c114_TmEj", "c118_KohustKokku", group + "c7200_TasutavTm"} {
			n, err := takeCents(f, k)
			if err != nil || n != 0 {
				return ReturnComparison{}, errReturn
			}
		}
		for k, v := range f {
			if (k == "tsd_L1_0" || k == "tsd_L2_0") && v == "" {
				continue
			}
			if !strings.HasPrefix(k, "c") && !strings.HasPrefix(k, group+"c") {
				return ReturnComparison{}, errReturn
			}
			if n, err := takeCents(f, k); err != nil || n != 0 {
				return ReturnComparison{}, errReturn
			}
		}
	}
	eur := dividendEUR(contribution)
	return ReturnComparison{"TSD annex 7", company, period, map[string]string{"7030": eur, "7040": eur, "7050": eur, "7070": eur, "7200": "0.00", "114": "0.00", "118": "0.00"}}, nil
}

// Accept a single English main-form CSV, zipped as supplied by e-MTA or unpacked.
func kmdExport(data []byte, company, period string) ([]string, error) {
	if len(data) > limitReturn {
		return nil, errReturn
	}
	if bytes.HasPrefix(data, []byte("PK")) {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil || len(z.File) != 1 || !strings.HasSuffix(z.File[0].Name, ".csv") || z.File[0].UncompressedSize64 > limitReturn {
			return nil, errReturn
		}
		f, err := z.File[0].Open()
		if err != nil {
			return nil, errReturn
		}
		defer f.Close()
		data, err = io.ReadAll(io.LimitReader(f, limitReturn+1))
		if err != nil || len(data) > limitReturn {
			return nil, errReturn
		}
	}
	if !utf8.Valid(data) {
		return nil, errReturn
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	r.Comma = ';'
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 3 || len(rows[0]) != 3 || len(rows[1]) != 31 || len(rows[2]) != 31 ||
		rows[0][1] != company || rows[0][2] != strings.Replace(period, "-", " / ", 1) || rows[2][0] != "KMD põhivorm" {
		return nil, errReturn
	}
	for i, s := range map[int]string{
		0:  "KMD part",
		1:  "Supply taxable at 24% value added tax rate",
		12: "Total amount of value added tax",
		13: "Value added tax payable upon the import of the goods",
		14: "Total amount of input value added tax subject to deduction pursuant to law, incl",
		21: "Intra-Community acquisition of goods and services, total, incl",
		22: "intra-Community acquisition of goods",
		29: "Amount of value added tax due",
		30: "Overpaid amount of value added tax",
	} {
		if rows[1][i] != s {
			return nil, errReturn
		}
	}
	return rows[2], nil
}

// CompareKMD checks a KMD6 main form with only 24% transactions, input VAT
// and optional EU goods. It does not check INF files or infer filing status.
func CompareKMD(source, export []byte, company, period string) (ReturnComparison, error) {
	yr, mo, err := returnPeriod(company, period)
	if err != nil {
		return ReturnComparison{}, err
	}
	f, err := returnFields(source, "vatDeclaration", "declarationBody")
	if err != nil || !takeField(f, "taxPayerRegCode", company) || !takeField(f, "year", yr) || !takeField(f, "month", mo) || !takeField(f, "version", "KMD6") || !takeField(f, "declarationType", "1") {
		return ReturnComparison{}, errReturn
	}
	const body = "declarationBody/"
	for k, want := range map[string]string{"noSales": "true", "noPurchases": "true", "sumPerPartnerSales": "false", "sumPerPartnerPurchases": "false"} {
		if !takeField(f, body+k, want) {
			return ReturnComparison{}, errReturn
		}
	}
	row, err := kmdExport(export, company, period)
	if err != nil {
		return ReturnComparison{}, err
	}
	var sums [31]int64
	for i := 1; i < len(row); i++ {
		if row[i] == "" {
			continue
		}
		if strings.TrimSpace(row[i]) == "" {
			return ReturnComparison{}, errReturn
		}
		n, e := dividendCents(row[i])
		if e != nil {
			return ReturnComparison{}, errReturn
		}
		switch i {
		case 1, 12, 14, 21, 22, 29, 30:
			sums[i] = n
		default:
			if n != 0 {
				return ReturnComparison{}, errReturn
			}
		}
	}
	for i, k := range map[int]string{1: "transactions24", 14: "inputVatTotal", 21: "euAcquisitionsGoodsAndServicesTotal", 22: "euAcquisitionsGoods"} {
		if _, ok := f[body+k]; !ok && (i == 21 || i == 22) && row[i] == "" {
			continue
		}
		n, e := takeCents(f, body+k)
		if e != nil || row[i] == "" || sums[i] != n {
			return ReturnComparison{}, errReturn
		}
	}
	// Compute cents with half-up rounding, without floating point or multiplying the entire base.
	output := sums[1]/100*24 + (sums[1]%100*24+50)/100
	if len(f) != 0 || row[12] == "" || row[29] == "" || row[30] == "" ||
		(row[21] == "") != (row[22] == "") || sums[21] != sums[22] ||
		sums[12] != output || sums[29] != max(output-sums[14], 0) || sums[30] != max(sums[14]-output, 0) {
		return ReturnComparison{}, errReturn
	}
	amounts := map[string]string{}
	for i, k := range map[int]string{1: "1", 12: "4", 14: "5", 21: "6", 22: "6.1", 29: "12", 30: "13"} {
		if row[i] != "" {
			amounts[k] = dividendEUR(sums[i])
		}
	}
	return ReturnComparison{"KMD6 main form", company, period, amounts}, nil
}
