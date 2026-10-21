package portal

import (
	"net/url"
	"reflect"
	"testing"
)

func TestFixedSourceYearUsesRecordedDatesAndPreservesAllYearRows(t *testing.T) {
	for _, view := range []string{"sparta", "validated", "activities", "mrq"} {
		for _, year := range []string{"", "0", "2025", "2026", "2024"} {
			data := &tableData{Records: []tableRow{{ID: "old", Date: "2025-12-31"}, {ID: "current", Date: "2026-01-01"}, {ID: "undated"}}}
			if err := filterTableSourceYear(data, url.Values{"view": {view}, "year": {year}}); err != nil {
				t.Fatal(err)
			}
			ids := []string{}
			for _, row := range data.Records {
				ids = append(ids, row.ID)
			}
			expected := map[string][]string{"": {"old", "current", "undated"}, "0": {"old", "current", "undated"}, "2025": {"old"}, "2026": {"current"}, "2024": {}}[year]
			if !reflect.DeepEqual(ids, expected) {
				t.Fatalf("%s/%s: %v != %v", view, year, ids, expected)
			}
		}
	}
}

func TestFixedSourceYearRejectsInvalidPeriod(t *testing.T) {
	for _, year := range []string{"20261", "-1", "1899", "2201", "abcd"} {
		if filterTableSourceYear(&tableData{}, url.Values{"view": {"activities"}, "year": {year}}) == nil {
			t.Fatal(year)
		}
	}
}

func TestPeriodMetadataKeepsSourceYearsRatherThanAnInventedRange(t *testing.T) {
	data := &tableData{Records: []tableRow{{Date: "2026-01-01", Groups: map[string]string{"Tahun": "2025"}}, {Groups: map[string]string{"Tahun Sumber": "2022"}}, {Groups: map[string]string{"Tahun": "Tidak tercatat"}}}}
	configureTablePeriod(data, url.Values{"year": {"0"}})
	if !reflect.DeepEqual(data.Period.Years, []string{"2022", "2025", "2026"}) {
		t.Fatal(data.Period)
	}
	configureTablePeriod(data, url.Values{"view": {"validated"}, "year": {"2025"}})
	if data.Period.Label != "Kejadian 2025 · kohort sertifikat terbit 2026" {
		t.Fatal(data.Period.Label)
	}
	configureTablePeriod(data, url.Values{"view": {"sparta"}, "year": {"2025"}})
	if data.Period.Label != "Pengesahan 2025 · kohort ekspor sertifikat 2026" {
		t.Fatal("selected authorization year confused with source cohort", data.Period.Label)
	}
}
