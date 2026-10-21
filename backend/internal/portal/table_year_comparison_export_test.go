package portal

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func comparisonExportRow(t *testing.T, data *tableData, id string) string {
	t.Helper()
	for index, row := range data.Records {
		if row.ID == id {
			return strconv.Itoa(index + 2)
		}
	}
	t.Fatalf("source row %s missing from export", id)
	return ""
}

func reopenComparisonWorkbook(t *testing.T, workbook *excelize.File) *excelize.File {
	t.Helper()
	// CalcCellValue caches previously read date values within a File. Reopen the
	// edited workbook to test a fresh calculation instead of that engine cache.
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if err := workbook.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := excelize.OpenReader(buffer)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func TestYearComparisonCurrencyExportRecalculatesRupiah(t *testing.T) {
	q := url.Values{"view": {"mrq"}, "metric": {"pnbp"}, "year": {"0"}, "years": {"2025,2026,2027"}, "compareYears": {"1"}}
	data := newExplorationTable("PNBP", "Tanggal bayar", []tableColumn{{"ID", "text"}, {"Bidang", "text"}, {"Nilai Tagihan", "currency"}, {"Tanggal Bayar", "date"}}, []string{"Bidang"})
	data.AmountCol, data.DateCol = 2, 3
	for index, source := range []struct {
		day    string
		amount any
	}{{"2025-01-02", 1250000.0}, {"2026-01-02", 2500000.0}, {"2026-02-02", 750000.0}, {"2026-03-02", nil}} {
		addExplorationRow(data, strconv.Itoa(index), "source", strconv.Itoa(index), source.day, []any{strconv.Itoa(index), "Massa", source.amount, source.day}, nil)
	}
	addExplorationRow(data, "unknown-amount", "source", "4", "2025-01-03", []any{"4", "Kosong", nil, "2025-01-03"}, nil)
	addExplorationRow(data, "explicit-zero", "source", "5", "2026-01-03", []any{"5", "Kosong", 0.0, "2026-01-03"}, nil)
	configureTablePeriod(data, q)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bidang")
	configureTableYearComparison(data, q)
	data.Query = q
	if data.WeightCol != nil || !data.Chart.Currency || len(data.Chart.Series) != 3 {
		t.Fatal("fixture must exercise amount-only comparison series", data.Chart)
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	for cell, want := range map[string]string{"B2": "1250000", "C2": "3250000", "E2": "4500000", "C3": "0", "E3": "0"} {
		cached, err := workbook.GetCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || cached != want {
			t.Fatalf("saved currency %s=%s %v, want %s", cell, cached, err, want)
		}
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("recalculated currency %s=%s %v, want %s", cell, value, err, want)
		}
	}
	formula, err := workbook.GetCellFormula("Diagram", "C2")
	if err != nil || !strings.HasPrefix(formula, "SUMIFS('Data'!$C$2:$C$7,") {
		t.Fatalf("amount series must sum source rupiah: %s %v", formula, err)
	}
	for _, cell := range []string{"D2", "B3"} {
		formula, err := workbook.GetCellFormula("Diagram", cell)
		if err != nil || formula != "" {
			t.Fatalf("unavailable year or amount must remain blank in %s: %s %v", cell, formula, err)
		}
		value, err := workbook.GetCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != "" {
			t.Fatalf("unknown currency was replaced by zero in %s: %s %v", cell, value, err)
		}
	}
	if err := workbook.SetCellValue("Data", "C"+comparisonExportRow(t, data, "1"), 3750000); err != nil {
		t.Fatal(err)
	}
	for cell, want := range map[string]string{"B2": "1250000", "C2": "4500000", "E2": "5750000"} {
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("edited currency %s=%s %v, want %s", cell, value, err, want)
		}
	}
}

func TestYearComparisonCurrencyExportKeepsAllUnknownTotalsBlank(t *testing.T) {
	q := url.Values{"view": {"mrq"}, "metric": {"pnbp"}, "year": {"0"}, "years": {"2025,2026"}, "compareYears": {"1"}}
	data := newExplorationTable("PNBP", "Tanggal bayar", []tableColumn{{"Bidang", "text"}, {"Tanggal Bayar", "date"}, {"Nilai Tagihan", "currency"}}, []string{"Bidang"})
	data.DateCol, data.AmountCol = 1, 2
	for index, day := range []string{"2025-01-02", "2026-01-02"} {
		id := strconv.Itoa(index)
		addExplorationRow(data, id, "source", id, day, []any{"Massa", day, nil}, nil)
	}
	configureTablePeriod(data, q)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bidang")
	configureTableYearComparison(data, q)
	data.Query = q
	if len(data.Chart.Points) != 1 || !data.Chart.Points[0].Missing {
		t.Fatal("fixture requires all comparison-year amounts to be unknown", data.Chart)
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	for _, cell := range []string{"B2", "C2", "D2"} {
		formula, err := workbook.GetCellFormula("Diagram", cell)
		if err != nil || formula != "" {
			t.Fatalf("all-unknown annual/total cell %s acquired a formula: %s %v", cell, formula, err)
		}
		value, err := workbook.GetCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != "" {
			t.Fatalf("all-unknown annual/total cell %s must remain blank: %s %v", cell, value, err)
		}
	}
}

func TestYearComparisonRemainderExportRecalculatesEachYear(t *testing.T) {
	for _, spec := range []struct {
		name, view, metric, group string
		limit                     int
		oldValue, newValue        float64
		currency, weighted        bool
	}{
		{"institution-count", "recap", "government", "Instansi", 12, 1, 1, false, false},
		{"institution-rupiah", "recap", "government", "Instansi", 12, 1000, 2000, true, false},
		{"institution-weight", "recap", "government", "Instansi", 12, 2, 3, false, true},
		{"province-count", "services", "locations", "Provinsi", 10, 1, 1, false, false},
	} {
		t.Run(spec.name, func(t *testing.T) {
			q := url.Values{"view": {spec.view}, "metric": {spec.metric}, "group": {spec.group}, "year": {"0"}, "years": {"2025,2026"}, "compareYears": {"1"}}
			kind := "number"
			if spec.currency {
				kind = "currency"
			}
			data := newExplorationTable("Distribution", "Tanggal sumber", []tableColumn{{"ID", "text"}, {spec.group, "text"}, {"Nilai", kind}, {"Tanggal Sumber", "date"}}, []string{spec.group})
			data.DateCol = 3
			if spec.currency {
				data.AmountCol = 2
			}
			if spec.weighted {
				weightCol := 2
				data.WeightCol = &weightCol
			}
			for category := 0; category < spec.limit+2; category++ {
				for index, year := range []int{2025, 2026} {
					value := spec.oldValue
					if index == 1 {
						value = spec.newValue
					}
					id, day := fmt.Sprintf("%d-%d", category, year), fmt.Sprintf("%d-01-02", year)
					addExplorationRow(data, id, "source", id, day, []any{id, fmt.Sprintf("Category %02d", category), value, day}, nil)
				}
			}
			configureTablePeriod(data, q)
			filterTable(data, "", "", "")
			data.Chart = buildTableChart(data, spec.group)
			configureExplorationChart(data, q)
			configureTableYearComparison(data, q)
			data.Query = q
			if len(data.Chart.Points) != spec.limit+1 || !data.Chart.Points[spec.limit].Remainder || len(data.Chart.Series) != 2 {
				t.Fatal("fixture must retain a comparison remainder", data.Chart)
			}
			workbook, err := excelTableWorkbook(data)
			if err != nil {
				t.Fatal(err)
			}
			defer workbook.Close()
			row := spec.limit + 2
			for cell, want := range map[string]float64{
				fmt.Sprintf("B%d", row): 2 * spec.oldValue,
				fmt.Sprintf("C%d", row): 2 * spec.newValue,
				fmt.Sprintf("D%d", row): 2 * (spec.oldValue + spec.newValue),
			} {
				value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
				expected := strconv.FormatFloat(want, 'f', -1, 64)
				if err != nil || value != expected {
					t.Fatalf("remainder %s=%s %v, want %s", cell, value, err, expected)
				}
			}
			// Moving a 2025 source row outside the plotted top must affect only
			// that year's top-category and remainder values after recalculation.
			if err := workbook.SetCellValue("Data", "B"+comparisonExportRow(t, data, "0-2025"), "New category"); err != nil {
				t.Fatal(err)
			}
			for cell, want := range map[string]float64{
				"B2":                    0,
				"C2":                    spec.newValue,
				fmt.Sprintf("B%d", row): 3 * spec.oldValue,
				fmt.Sprintf("C%d", row): 2 * spec.newValue,
				fmt.Sprintf("D%d", row): 3*spec.oldValue + 2*spec.newValue,
			} {
				value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
				expected := strconv.FormatFloat(want, 'f', -1, 64)
				if err != nil || value != expected {
					t.Fatalf("edited remainder %s=%s %v, want %s", cell, value, err, expected)
				}
			}
		})
	}
}

func TestYearComparisonCalendarExportFollowsEditedSourceDates(t *testing.T) {
	q := url.Values{"view": {"history"}, "year": {"0"}, "compareYears": {"1"}}
	data := newExplorationTable("Sertifikat", "Tanggal pengesahan", []tableColumn{{"ID", "text"}, {"Tanggal Pengesahan", "date"}}, []string{"Bulan"})
	data.DateCol = 1
	for index, day := range []string{"2025-01-02", "2026-03-02", "2026-12-02", ""} {
		id := strconv.Itoa(index)
		addExplorationRow(data, id, "source", id, day, []any{id, day}, nil)
	}
	configureTablePeriod(data, q)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bulan")
	configureTableYearComparison(data, q)
	data.Query = q
	if len(data.Chart.Points) != 13 || len(data.Chart.Series) != 3 || data.Chart.Series[2].Label != tableUnknownYear {
		t.Fatal("fixture requires two dated years and an explicit unknown bucket", data.Chart)
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = workbook.Close() }()
	for cell, want := range map[string]string{"B2": "1", "C4": "1", "C13": "1", "D14": "1"} {
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("initial calendar %s=%s %v, want %s", cell, value, err, want)
		}
	}
	sourceRow := comparisonExportRow(t, data, "0")
	if err := workbook.SetCellValue("Data", "B"+sourceRow, time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	workbook = reopenComparisonWorkbook(t, workbook)
	for cell, want := range map[string]string{"B2": "0", "C3": "1", "D14": "1"} {
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("date moved across year/month %s=%s %v, want %s", cell, value, err, want)
		}
	}
	if err := workbook.SetCellValue("Data", "B"+sourceRow, nil); err != nil {
		t.Fatal(err)
	}
	workbook = reopenComparisonWorkbook(t, workbook)
	for cell, want := range map[string]string{"C3": "0", "D14": "2"} {
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("cleared date must move to explicit unknown %s=%s %v, want %s", cell, value, err, want)
		}
	}
	for cell, want := range map[string]string{"C" + sourceRow: tableUnknownYear, "D" + sourceRow: tableUnknownMonth} {
		value, err := workbook.CalcCellValue("Data", cell)
		if err != nil || value != want {
			t.Fatalf("cleared source alias %s=%s %v, want %s", cell, value, err, want)
		}
	}
}

func TestYearComparisonExportKeepsReportingYearSourcePrecedence(t *testing.T) {
	for _, view := range []string{"recap", "services"} {
		t.Run(view, func(t *testing.T) {
			q := url.Values{"view": {view}, "year": {"0"}, "compareYears": {"1"}}
			data := newExplorationTable("Annual cohort", "Tanggal sumber", []tableColumn{{"ID", "text"}, {"Tahun Sumber", "text"}, {"Tahun", "text"}, {"Tahun Survei", "text"}, {"Bidang", "text"}, {"Tanggal Sumber", "date"}}, []string{"Bidang"})
			data.DateCol = 5
			for index, source := range [][4]string{
				{"2024", "2025", "2026", "2026-02-01"},
				{"2025", "2025", "2025", "2025-03-01"},
				{"2026", "2026", "2026", "2026-03-01"},
				{"", "", "", ""},
			} {
				id := strconv.Itoa(index)
				addExplorationRow(data, id, "source", id, source[3], []any{id, source[0], source[1], source[2], "Massa", source[3]}, nil)
			}
			configureTablePeriod(data, q)
			filterTable(data, "", "", "")
			data.Chart = buildTableChart(data, "Bidang")
			configureTableYearComparison(data, q)
			data.Query = q
			workbook, err := excelTableWorkbook(data)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = workbook.Close() }()
			sourceRow := comparisonExportRow(t, data, "0")
			checkYear := func(want string) {
				t.Helper()
				alias, err := workbook.CalcCellValue("Data", "G"+sourceRow)
				if err != nil || alias != want {
					t.Fatalf("reporting-year alias=%s %v, want %s", alias, err, want)
				}
				for index, series := range data.Chart.Series {
					count := 0
					if series.Label == "2025" || series.Label == "2026" || series.Label == tableUnknownYear {
						count = 1
					}
					if series.Label == want {
						count++
					}
					cell, err := excelize.CoordinatesToCellName(index+2, 2)
					if err != nil {
						t.Fatal(err)
					}
					value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
					if err != nil || value != strconv.Itoa(count) {
						t.Fatalf("cohort %s=%s %v, want %d", series.Label, value, err, count)
					}
				}
			}
			type edit struct {
				cell  string
				value any
				year  string
			}
			var edits []edit
			if view == "recap" {
				checkYear("2025")
				edits = []edit{
					{"F2", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), "2025"},
					{"B2", "2026", "2025"},
					{"C2", "2026", "2026"},
					{"C2", "2e03", "2026"},
					{"F2", time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC), "2025"},
					{"F2", nil, tableUnknownYear},
					{"C2", "0000", tableUnknownYear},
					{"F2", time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), tableUnknownYear},
				}
			} else {
				checkYear("2024")
				edits = []edit{
					{"F2", time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), "2024"},
					{"B2", "2e03", "2025"},
					{"C2", "invalid", "2026"},
					{"D2", "", "2025"},
					{"F2", nil, tableUnknownYear},
					{"B2", "0000", tableUnknownYear},
					{"C2", "2026", tableUnknownYear},
					{"B2", "", "2026"},
				}
			}
			for _, change := range edits {
				if err := workbook.SetCellValue("Data", strings.TrimSuffix(change.cell, "2")+sourceRow, change.value); err != nil {
					t.Fatal(err)
				}
				workbook = reopenComparisonWorkbook(t, workbook)
				checkYear(change.year)
			}
		})
	}
}

func TestComparisonExportAliasesRequireTheComparisonQuery(t *testing.T) {
	data := newExplorationTable("MRB", "Tanggal sumber", []tableColumn{{"Bidang", "text"}, {"Tanggal Sumber", "date"}}, []string{"Bidang"})
	data.DateCol = 1
	addExplorationRow(data, "one", "source", "1", "2026-01-02", []any{"Massa", "2026-01-02"}, map[string]string{"Tahun perbandingan": "2026", "Bulan kalender": "Jan"})
	data.Query = url.Values{"view": {"mrb"}}
	data.Chart = buildTableChart(data, "Bidang")
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	columns, _ := tableExportRows(data)
	for index, column := range columns {
		if column.Label != "Tahun perbandingan" && column.Label != "Bulan kalender" {
			continue
		}
		cell, err := excelize.CoordinatesToCellName(index+1, 2)
		if err != nil {
			t.Fatal(err)
		}
		formula, err := workbook.GetCellFormula("Data", cell)
		if err != nil || formula != "" {
			t.Fatalf("ordinary MRB export acquired a comparison formula in %s: %s %v", cell, formula, err)
		}
	}
}
