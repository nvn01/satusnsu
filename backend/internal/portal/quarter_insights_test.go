package portal

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestPNBPQuarterUsesLiteralLabMonthCells(t *testing.T) {
	book := mrbBook{"PNBP Per Lab": {}}
	for i := 0; i < 12; i++ {
		for _, start := range []int{6, 28} {
			row := start + i
			book["PNBP Per Lab"][row] = mrbSourceRow{ID: fmt.Sprintf("row-%d", row), Row: row, Sheet: "PNBP Per Lab", Cells: map[string]any{"B": fmt.Sprint(i + 1)}}
		}
	}
	// Explicit zero is observed. Empty lab/month cells are not imputed.
	book["PNBP Per Lab"][28].Cells["C"] = float64(0)
	book["PNBP Per Lab"][29].Cells["D"] = float64(25)
	book["PNBP Per Lab"][6].Cells["C"] = float64(10)
	book["PNBP Per Lab"][28].Cells["E"] = "Rp -"
	book["PNBP Per Lab"][30].Cells["F"] = "-"
	plot := buildMrbPNBPQuarterly(book)
	if len(plot.Observations) != 120 {
		t.Fatalf("forming rows must preserve each of 2 years x 12 months x 5 labs: %d", len(plot.Observations))
	}
	known, sum := 0, 0.0
	for _, o := range plot.Observations {
		if o.Year == "2026" && o.Category == "TW 1" && o.Value != nil {
			known++
			sum += *o.Value
			if o.Cell != "C28" && o.Cell != "D29" {
				t.Fatalf("lost forming-cell identity: %+v", o)
			}
		}
	}
	if known != 2 || sum != 25 {
		t.Fatalf("literal zero/blank sum: count=%d value=%v", known, sum)
	}
	book["PNBP Per Lab"][32].Cells["E"] = "=46111000+30000000"
	if n := pnbpQuarterCell(book, 32, "E"); n == nil || *n != 76111000 {
		t.Fatal("supported literal formula lost its computed value")
	}
	book["PNBP Per Lab"][39].Cells["D"] = "=SUM(C40:G40)"
	if n := pnbpQuarterCell(book, 39, "D"); n != nil {
		t.Fatal("formula over empty future cells became a reported zero")
	}
}

func TestPNBPQuarterCoveragePreservesPartialMissingAndLabSelection(t *testing.T) {
	data := &tableData{Records: []tableRow{}, Chart: tableChart{Group: "Kategori", Currency: true}}
	for m := 1; m <= 12; m++ {
		for lab := 0; lab < 5; lab++ {
			var value any
			if m <= 7 || m == 8 && lab < 4 {
				value = float64(0)
			}
			data.Records = append(data.Records, tableRow{Cells: []any{fmt.Sprintf("TW %d", (m-1)/3+1), "2026", "2026", fmt.Sprint(lab), value}, Groups: map[string]string{"Kategori": fmt.Sprintf("TW %d", (m-1)/3+1), "Tahun Sumber": "2026", "Laboratorium": fmt.Sprint(lab)}})
		}
	}
	configurePNBPQuarterChart(data, url.Values{"year": {"2026"}}, 5)
	if len(data.QuarterCoverage) != 4 || len(data.Chart.Points) != 4 {
		t.Fatal("calendar must retain four quarters")
	}
	for i, want := range []struct {
		status string
		known  int
	}{{"reported", 15}, {"reported", 15}, {"partial", 9}, {"missing", 0}} {
		got := data.QuarterCoverage[i]
		if got.Status != want.status || got.ReportedCells == nil || *got.ReportedCells != want.known || got.TotalCells == nil || *got.TotalCells != 15 {
			t.Fatalf("quarter %d coverage: %+v", i+1, got)
		}
		if (got.Value == nil) != (want.status == "missing") || data.Chart.Points[i].Missing != (want.status == "missing") {
			t.Fatalf("zero vs missing changed: %+v", got)
		}
	}
	// A completely populated August remains partial because the report is as of 6 August.
	for i := range data.Records {
		if data.Records[i].Groups["Kategori"] == "TW 3" {
			data.Records[i].Cells[4] = float64(1)
		}
	}
	configurePNBPQuarterChart(data, url.Values{"year": {"2026"}}, 5)
	if data.QuarterCoverage[2].Status != "partial" {
		t.Fatal("6 August cannot establish a complete third quarter")
	}
	configurePNBPQuarterChart(data, url.Values{"year": {"2026"}, "field": {"massa"}}, 1)
	if *data.QuarterCoverage[0].TotalCells != 3 {
		t.Fatal("lab selection denominator must be three lab-month cells")
	}
}

func TestCertificateQuarterCalendarDateBoundariesAndYears(t *testing.T) {
	dates := []string{"2025-12-31", "2026-01-01", "2026-03-31", "2026-04-01", "2026-06-30", "2026-07-01", "2026-09-30", "2026-10-01", "2026-12-31", "2027-01-01"}
	source := tableSourceResponse{}
	for i, date := range dates {
		source.Records = append(source.Records, map[string]any{"certificate": fmt.Sprintf("cert-2020-%d", i), "authorized": date})
	}
	source.Total = len(source.Records)
	q := url.Values{"view": {"history"}, "year": {"0"}, "chartId": {"history-quarters"}}
	data := normalizeTable("history", q, source)
	configureCertificateQuarterChart(data, q, map[string]certificateYearCoverage{
		"2025": {Cutoff: "2026-01-02", ObservedThrough: "2025-12-31"},
		"2026": {Cutoff: "2027-01-02", ObservedThrough: "2026-12-31"},
		"2027": {ObservedThrough: "2027-01-01"},
	})
	if len(data.Chart.Series) != 3 || len(data.QuarterCoverage) != 12 {
		t.Fatal("years were pooled")
	}
	for i, want := range []float64{2, 2, 2, 2} {
		if data.Chart.Series[1].Values[i] != want {
			t.Fatalf("authorization-date quarter %d: %v", i+1, data.Chart.Series[1].Values)
		}
	}
	if data.QuarterCoverage[8].Status != "partial" || data.QuarterCoverage[9].Value != nil {
		t.Fatal("unknown source cutoff cannot prove quiet quarters were zero")
	}
	book, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal("year-separated quarterly export", err)
	}
	defer book.Close()
	for sheet, want := range map[string]string{
		"Diagram":          "A1:E5",
		"Cakupan triwulan": "A1:H17",
	} {
		if bounds, err := book.GetSheetDimension(sheet); err != nil || bounds != want {
			t.Fatalf("%s range = %s, want %s: %v", sheet, bounds, want, err)
		}
	}
	cols, err := book.GetCols("Data")
	if err != nil || len(cols) == 0 {
		t.Fatal("export columns missing", err)
	}
	last, err := excelize.CoordinatesToCellName(len(cols), len(data.Records)+1)
	if err != nil {
		t.Fatal(err)
	}
	if bounds, err := book.GetSheetDimension("Data"); err != nil || bounds != "A1:"+last {
		t.Fatalf("data rows or hidden formula columns are outside the declared range: %s, last %s, %v", bounds, last, err)
	}
	if value, _ := book.GetCellValue("Diagram", "C2"); value != "2" {
		t.Fatalf("2026Q1 export differs from authorization-date count: %q", value)
	}
	if value, _ := book.GetCellValue("Diagram", "D3"); value != "" {
		t.Fatalf("2027Q2 unknown coverage acquired zero: %q", value)
	}
	q.Set("year", "2028")
	configureCertificateQuarterChart(&tableData{}, q, nil)
}

func TestCertificateQuarterEmptyFutureAndQuietCoveredPeriod(t *testing.T) {
	data := &tableData{Chart: tableChart{Group: "Triwulan"}}
	configureCertificateQuarterChart(data, url.Values{"view": {"history"}, "year": {"2026"}}, map[string]certificateYearCoverage{"2026": {Cutoff: "2026-08-06", ObservedThrough: "2026-07-01"}})
	if len(data.QuarterCoverage) != 4 || data.QuarterCoverage[0].Value == nil || *data.QuarterCoverage[0].Value != 0 || data.QuarterCoverage[0].Status != "reported" || data.QuarterCoverage[2].Value != nil || data.QuarterCoverage[3].Value != nil {
		t.Fatalf("quiet covered period or unobserved future changed: %+v", data.QuarterCoverage)
	}
}

func TestQuarterWorkbookKeepsMissingAndCoverage(t *testing.T) {
	data := newExplorationTable("PNBP triwulan", "Bulan laporan", []tableColumn{{"Kategori", "text"}, {"Seri", "text"}, {"Tahun Sumber", "text"}, {"Laboratorium", "text"}, {"Nilai", "currency"}}, []string{"Kategori"})
	addExplorationRow(data, "forming", "baris_impor", "source-row", "", []any{"TW 1", "2026", "2026", "Massa", float64(25)}, map[string]string{"Sel sumber": "D29", "Rumus / literal sumber": "25"})
	data.AmountCol = 4
	filterTable(data, "", "", "")
	data.Chart = tableChart{Group: "Kategori", Currency: true, Type: "column", Title: "PNBP"}
	configurePNBPQuarterChart(data, url.Values{"year": {"2026"}}, 1)
	book, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	if value, _ := book.GetCellValue("Diagram", "B2", excelize.Options{RawCellValue: true}); value != "25" {
		t.Fatalf("known quarter sum lost: %q", value)
	}
	if value, _ := book.GetCellValue("Diagram", "B3"); value != "" {
		t.Fatalf("missing quarter became zero: %q", value)
	}
	if value, _ := book.GetCellValue("Cakupan triwulan", "D2"); value != "Parsial" {
		t.Fatalf("coverage absent from actual workbook: %q", value)
	}
	if value, _ := book.GetCellValue("Cakupan triwulan", "C3"); value != "" {
		t.Fatalf("missing coverage value became zero: %q", value)
	}
}
