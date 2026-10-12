package portal

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestImportedRupiahKeepsGroupingDecimalsAndExplicitZero(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  float64
	}{
		{"Rp. 1.125.000,-", 1125000}, {"Rp. 4.000.000,-", 4000000},
		{"Rp 1.125.000,50", 1125000.5}, {"1.125.000,-", 1125000},
		{"Rp. 0,-", 0}, {"0,00", 0}, {"1.284", 1284},
		{"1,234.50", 1234.5}, {"0.45", .45}, {"2.3e+07", 23000000},
		{"(Rp. 1.125.000,-)", -1125000}, {float64(.45), .45},
		{json.Number("1.234"), 1.234}, {int64(1125000), 1125000},
	} {
		got, available := parseTableNumber(tc.value)
		if !available || math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("%v: got=%v available=%v want=%v", tc.value, got, available, tc.want)
		}
	}
	for _, value := range []any{nil, "", "-", "–", "Rp. belum diisi", "Rp. 1.125.000,-oops", "1.2.3", "1,2,3", "NaN", "+Inf", math.NaN(), math.Inf(1), true} {
		if _, available := parseTableNumber(value); available || tableNumericValue(value) != nil {
			t.Fatalf("invalid input %v became an available number", value)
		}
	}
}

func TestBillingNormalizationAndExportsKeepInvalidDistinctFromZero(t *testing.T) {
	source := tableSourceResponse{Total: 3, Columns: []string{"No. Order", "Harga Final", "Tanggal Tagih"}, Records: []map[string]any{}}
	for i, value := range []string{"Rp. 1.125.000,-", "Rp. belum diisi", "Rp. 0,-"} {
		source.Records = append(source.Records, map[string]any{"sourceRow": i + 1, "fields": map[string]any{
			"No. Order": "SYNTHETIC", "Harga Final": value, "Tanggal Tagih": "2026-09-01",
		}})
	}
	data := normalizeTable("activities", url.Values{"kind": {"billing"}}, source)
	if data.Records[0].Cells[1] != float64(1125000) || data.Records[1].Cells[1] != nil || data.Records[2].Cells[1] != float64(0) {
		t.Fatalf("billing values lost availability: %+v", data.Records)
	}
	for i, row := range data.Records {
		found := false
		for _, detail := range row.Details {
			if detail.Label == "Harga Final (teks sumber)" && detail.Value == source.Records[i]["fields"].(map[string]any)["Harga Final"] {
				found = true
			}
		}
		if !found {
			t.Fatalf("row %d lost original currency text", i)
		}
	}
	data.Chart = buildTableChart(data, "Bulan")
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(output), "\xef\xbb\xbf"))).ReadAll()
	if err != nil || rows[1][1] != "1125000" || rows[2][1] != "" || rows[3][1] != "0" {
		t.Fatalf("CSV did not preserve numeric availability: %v, %v", rows, err)
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	for cell, expected := range map[string]string{"B2": "1125000", "B3": "", "B4": "0"} {
		got, err := workbook.GetCellValue("Data", cell, excelize.Options{RawCellValue: true})
		if err != nil || got != expected {
			t.Fatalf("Excel %s=%q want=%q err=%v", cell, got, expected, err)
		}
	}
}
