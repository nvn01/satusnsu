package portal

import (
	"encoding/csv"
	"net/url"
	"strings"
	"testing"
)

func categoryFixture() *tableData {
	data := normalizeTable("sparta", url.Values{}, tableSourceResponse{Records: []map[string]any{
		{"certificate": "A", "division": "panjang", "instrument": "Caliper", "authorized": "2026-09-07"},
		{"certificate": "B", "division": "panjang", "instrument": "Gauge", "authorized": "2026-09-08"},
		{"certificate": "C", "division": "suhu", "instrument": "Termometer dengan panjang gelombang", "authorized": "2026-09-08"},
	}})
	data.SourceTotal = len(data.Records)
	return data
}

func TestCalendarChartFiltersKeepTheCompleteSourceOptions(t *testing.T) {
	fixture := func() *tableData {
		data := &tableData{Groups: []string{"Tahun", "Bulan", "Triwulan"}, SourceTotal: 3, Records: []tableRow{
			{ID: "old", Groups: map[string]string{"Tahun": "2025", "Bulan": "2025-01", "Triwulan": "TW 1"}},
			{ID: "new", Groups: map[string]string{"Tahun": "2026", "Bulan": "2026-07", "Triwulan": "TW 3"}},
			{ID: "undated", Groups: map[string]string{"Tahun": "", "Bulan": "Tanpa tanggal", "Triwulan": "Tanpa tanggal"}},
		}}
		buildTableFilterOptions(data)
		return data
	}
	for _, test := range []struct{ filters, id string }{
		{`{"Tahun":["2025"]}`, "old"},
		{`{"Bulan":["2026-07"]}`, "new"},
		{`{"Triwulan":["TW 3"]}`, "new"},
		{`{"Tahun":["2025"],"Bulan":["2025-01"]}`, "old"},
		{`{"Bulan":["Tanpa tanggal"]}`, "undated"},
	} {
		data := fixture()
		if err := filterTableFacets(data, url.Values{"filters": {test.filters}}); err != nil {
			t.Fatalf("chart calendar selection rejected: %s: %v", test.filters, err)
		}
		if len(data.Records) != 1 || data.Records[0].ID != test.id || data.SourceTotal != 3 {
			t.Fatalf("calendar filter selected the wrong cohort: %s", test.filters)
		}
		if len(data.Facets) != 3 || len(data.Facets[1].Options) != 5 || len(data.Facets[0].Options) != 25 {
			t.Fatal("filtering must keep options for all source years, months, quarters and missing dates")
		}
	}
	for _, filters := range []string{`{"Bulan":["2026-12"]}`, `{"Triwulan":["TW 4"]}`} {
		data := fixture()
		if err := filterTableFacets(data, url.Values{"filters": {filters}}); err != nil || len(data.Records) != 0 {
			t.Fatalf("zero calendar marks must select an empty table: %s: %v", filters, err)
		}
	}
	for _, filters := range []string{`{"Tahun":["2027"]}`, `{"Bulan":["2026-13"]}`, `{"Triwulan":["TW 5"]}`} {
		data := fixture()
		if err := filterTableFacets(data, url.Values{"filters": {filters}}); err == nil || len(data.Records) != 3 {
			t.Fatalf("calendar filters must reject values outside the source: %s", filters)
		}
	}
}

func TestExactCategoryExcludesSearchMatchesInOtherColumns(t *testing.T) {
	data := categoryFixture()
	filterTable(data, "panjang", "", "")
	if data.Total != 3 {
		t.Fatal("global search must still search tool names")
	}
	data = categoryFixture()
	if err := filterTableCategory(data, "Panjang"); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "panjang", "", "")
	data.Page, data.PageSize = 2, 1
	data.Chart = buildTableChart(data, "Bidang")
	if data.Total != 2 || data.SourceTotal != 3 || len(data.Chart.Points) != 1 || data.Chart.Points[0].Label != "Panjang" || data.Chart.Points[0].Value != 2 {
		t.Fatal("exact category must select and aggregate only its column, before pagination")
	}
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(output), "\xef\xbb\xbf"))).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != "A" || rows[2][0] != "B" {
		t.Fatalf("category export must include all matching pages, without the Suhu row: %v %v", rows, err)
	}
	filterTable(data, "panjang", "2026-09-08", "2026-09-08")
	if data.Total != 1 || data.Records[0].Cells[0] != "B" || strings.Join(data.CategoryFilter.Options, ",") != "Panjang,Suhu" {
		t.Fatal("date/search must combine with category without shrinking the available options")
	}
}

func TestCategoryRejectsUnknownAndOutOfCategorySelections(t *testing.T) {
	data := categoryFixture()
	if err := filterTableCategory(data, "Panj"); err == nil || len(data.Records) != 3 {
		t.Fatal("category must reject partial/unknown values without modifying rows")
	}
	outside := data.Records[2].ID
	if err := filterTableCategory(data, "Panjang"); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "", "")
	if err := selectTableRows(data, selectionRequest("include", outside)); err == nil {
		t.Fatal("selection must not bring a row back from outside the category filter")
	}
	if err := filterTableCategory(&tableData{Columns: []tableColumn{{"Alat", "text"}}}, "Panjang"); err == nil {
		t.Fatal("tables without a category column must reject that filter")
	}
}

func TestComparisonCategoryKeepsDistinctCohorts(t *testing.T) {
	data := &tableData{Columns: []tableColumn{{"Sublingkup", "text"}}, Records: []tableRow{
		{ID: "requests:1", Cells: []any{"Massa"}},
		{ID: "certificates:1", Cells: []any{"Massa"}},
		{ID: "certificates:2", Cells: []any{"Gaya"}},
	}}
	if err := filterTableCategory(data, "Massa"); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "", "")
	if data.Total != 2 || data.CategoryFilter.Label != "Sublingkup" || data.Records[0].ID != "requests:1" || data.Records[1].ID != "certificates:1" {
		t.Fatal("comparison category must retain matching rows from both independent cohorts")
	}
}
