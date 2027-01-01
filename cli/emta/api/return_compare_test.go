package api

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestCompareContribution(t *testing.T) {
	const start = "<tsd_vorm><c108_Aasta>2026</c108_Aasta><c109_Kuu>3</c109_Kuu><regKood>12345678</regKood><laadimisViis>P</laadimisViis><vorm>TSD</vorm>"
	const amt = "<tsd_L7_0><c7030_OmakapSm>65.37</c7030_OmakapSm>"
	const end = "</tsd_L7_0></tsd_vorm>"
	src := []byte(start + amt + end)
	export := "\ufeff" + start + "<c114_TmEj>0</c114_TmEj><c118_KohustKokku>0</c118_KohustKokku><tsd_L1_0/>" + amt + "<c7040_OmakapSmKokku>65.37</c7040_OmakapSmKokku><c7050_OmakapSmKorrig>65.37</c7050_OmakapSmKorrig><c7070_OmakapValjamaksmata>65.37</c7070_OmakapValjamaksmata><c7200_TasutavTm>0</c7200_TasutavTm>" + end
	check := func(s string) (ReturnComparison, error) {
		return CompareContribution(src, []byte(s), "12345678", "2026-03")
	}
	if r, e := check(export); e != nil || r.Amounts["7070"] != "65.37" {
		t.Fatal(r, e)
	}
	for _, change := range [][2]string{{"12345678", "87654321"}, {">3<", ">2<"}, {"65.37", "65.36"}, {"0</c118", "1</c118"}, {"<tsd_L1_0/>", "<tsd_L1_0><x>1</x></tsd_L1_0>"}, {amt, amt + "<c7030_OmakapSm>65.37</c7030_OmakapSm>"}, {"65.37</c7070", "65.38</c7070"}, {end, "<c7200_TasutavTm>0</c7200_TasutavTm>" + end}, {end, end + "<other/>"}} {
		if _, e := check(strings.Replace(export, change[0], change[1], 1)); e == nil {
			t.Errorf("accepted changed %s", change[0])
		}
	}
}

func TestCompareKMD(t *testing.T) {
	const src = `<vatDeclaration><taxPayerRegCode>12345678</taxPayerRegCode><year>2026</year><month>11</month><declarationType>1</declarationType><version>KMD6</version><declarationBody><noSales>true</noSales><noPurchases>true</noPurchases><sumPerPartnerSales>false</sumPerPartnerSales><sumPerPartnerPurchases>false</sumPerPartnerPurchases><transactions24>50.07</transactions24><inputVatTotal>15.50</inputVatTotal><euAcquisitionsGoodsAndServicesTotal>5.20</euAcquisitionsGoodsAndServicesTotal><euAcquisitionsGoods>5.20</euAcquisitionsGoods></declarationBody></vatDeclaration>`
	var header, values [31]string
	header[0] = "KMD part"
	header[1] = "Supply taxable at 24% value added tax rate"
	header[12] = "Total amount of value added tax"
	header[13] = "Value added tax payable upon the import of the goods"
	header[14] = "Total amount of input value added tax subject to deduction pursuant to law, incl"
	header[21] = "Intra-Community acquisition of goods and services, total, incl"
	header[22] = "intra-Community acquisition of goods"
	header[29] = "Amount of value added tax due"
	header[30] = "Overpaid amount of value added tax"
	values[0] = "KMD põhivorm"
	values[1] = "50,07"
	values[12] = "12,02"
	values[13] = "0,00"
	values[14] = "15,50"
	values[21] = "5,20"
	values[22] = "5,20"
	values[29] = "0,00"
	values[30] = "3,48"
	csv := "Example;12345678;2026 / 11\n" + strings.Join(header[:], ";") + "\n" + strings.Join(values[:], ";") + "\n"
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, e := z.Create("example.csv")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write([]byte(csv)); e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	check := func(data []byte) (ReturnComparison, error) {
		return CompareKMD([]byte(src), data, "12345678", "2026-11")
	}
	for _, data := range [][]byte{b.Bytes(), []byte(csv)} {
		if r, e := check(data); e != nil || r.Amounts["13"] != "3.48" || r.Amounts["4"] != "12.02" {
			t.Fatal(r, e)
		}
	}
	for _, change := range [][2]string{{"12345678", "87654321"}, {"2026 / 11", "2026 / 12"}, {"12,02", "12,01"}, {"3,48", "3,49"}, {"5,20", "5,21"}, {"15,50", ""}, {"24%", "22%"}, {"50,07;;", "50,07;1;"}} {
		if _, e := check([]byte(strings.Replace(csv, change[0], change[1], 1))); e == nil {
			t.Errorf("accepted changed %s", change[0])
		}
	}
	if _, e := check(b.Bytes()[:19]); e == nil {
		t.Error("accepted corrupt ZIP")
	}
	if _, e := CompareKMD([]byte(strings.Replace(src, "</declarationBody>", "<extra>1</extra></declarationBody>", 1)), []byte(csv), "12345678", "2026-11"); e == nil {
		t.Error("accepted extra tax data")
	}
}
