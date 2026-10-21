package portal

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
)

func TestYearComparisonFacetsFilterTheClickedYearMonthAndCategory(t *testing.T) {
	q := url.Values{"view": {"history"}, "year": {"0"}, "years": {"2025,2026"}, "compareYears": {"1"}, "group": {"Bulan"}}
	data := newExplorationTable("Sertifikat", "Tanggal pengesahan", []tableColumn{{"Bidang", "text"}}, []string{"Bidang", "Bulan"})
	for index, row := range [][2]string{{"Massa", "2025-07-01"}, {"Massa", "2026-07-01"}, {"Massa", "2026-08-01"}, {"Tekanan", "2026-07-01"}, {"Massa", ""}} {
		addExplorationRow(data, strconv.Itoa(index), "authorized-source", strconv.Itoa(index), row[1], []any{row[0]}, nil)
	}
	configureTablePeriod(data, q)
	configureTableFilters(data, q)
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	for _, label := range []string{"Tahun perbandingan", "Bulan kalender"} {
		count := 0
		for _, facet := range data.Facets {
			if facet.Label == label {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("comparison dimension %s missing or duplicated: %+v", label, data.Facets)
		}
	}
	q.Set("filters", `{"Tahun perbandingan":["2026"],"Bulan kalender":["Jul"],"Bidang":["Massa"]}`)
	if err := filterTableFacets(data, q); err != nil {
		t.Fatal(err)
	}
	if len(data.Records) != 1 || data.Records[0].ID != "1" {
		t.Fatalf("comparison click widened across year, month or category: %+v", data.Records)
	}
	q.Set("filters", `{"Tahun perbandingan":["2024"]}`)
	if err := filterTableFacets(data, q); err == nil {
		t.Fatal("year absent from the authorized source was accepted")
	}
}

func TestYearComparisonFacetAliasesRequirePreparedSourceFields(t *testing.T) {
	for _, spec := range []struct {
		name, compare, year, day string
		wantYear, wantMonth      bool
	}{
		{"annual-cohort-without-date", "1", "2023", "", true, true},
		{"dated-source", "1", "", "2026-07-01", true, true},
		{"unknown-source", "1", "", "", true, true},
		{"comparison-disabled", "0", "2023", "2026-07-01", false, false},
	} {
		t.Run(spec.name, func(t *testing.T) {
			q := url.Values{"view": {"recap"}, "year": {"0"}, "compareYears": {spec.compare}}
			data := newExplorationTable("Cohort", "Tahun sumber", []tableColumn{{"Tahun", "text"}}, []string{"Tahun"})
			addExplorationRow(data, "authorized", "source", "1", spec.day, []any{spec.year}, nil)
			configureTablePeriod(data, q)
			configureTableFilters(data, q)
			buildTableFilterOptions(data)
			for label, want := range map[string]bool{"Tahun perbandingan": spec.wantYear, "Bulan kalender": spec.wantMonth} {
				if got := containsTableLabel(data.FacetLabels, label); got != want {
					t.Fatalf("%s offered=%v, want %v: %+v", label, got, want, data.FacetLabels)
				}
			}
			if spec.wantYear && spec.year != "" && tableFacetValue(data, data.Records[0], "Tahun perbandingan") != spec.year {
				t.Fatal("comparison facet replaced the annual cohort with the latest event year")
			}
			if spec.compare == "1" && spec.year == "" && spec.day == "" && tableFacetValue(data, data.Records[0], "Tahun perbandingan") != tableUnknownYear {
				t.Fatal("unknown source year was replaced by an invented year")
			}
			if spec.wantMonth && spec.day == "" && tableFacetValue(data, data.Records[0], "Bulan kalender") != tableUnknownMonth {
				t.Fatal("missing source date was replaced by an invented calendar month")
			}
		})
	}
}

func TestYearComparisonZeroCellsKeepCalendarAndSelectedYearFilters(t *testing.T) {
	for _, selection := range []struct {
		name, year, month string
	}{
		{"covered-zero-month", "2026", "Jan"},
		{"selected-year-without-rows", "2027", "Jan"},
	} {
		t.Run(selection.name, func(t *testing.T) {
			q := url.Values{"view": {"history"}, "year": {"0"}, "years": {"2025,2026,2027"}, "compareYears": {"1"}, "group": {"Bulan"}}
			data := newExplorationTable("Sertifikat", "Tanggal pengesahan", nil, []string{"Bulan"})
			addExplorationRow(data, "old", "source", "1", "2025-01-01", nil, nil)
			addExplorationRow(data, "new", "source", "2", "2026-02-01", nil, nil)
			configureTablePeriod(data, q)
			configureTableFilters(data, q)
			buildTableFilterOptions(data)
			for _, facet := range data.Facets {
				if facet.Label == "Bulan kalender" && len(facet.Options) != 12 {
					t.Fatalf("zero months missing: %+v", facet.Options)
				}
				if facet.Label == "Tahun perbandingan" && len(facet.Options) != 3 {
					t.Fatalf("selected missing year absent: %+v", facet.Options)
				}
			}
			q.Set("filters", fmt.Sprintf(`{"Tahun perbandingan":["%s"],"Bulan kalender":["%s"]}`, selection.year, selection.month))
			if err := filterTableFacets(data, q); err != nil || len(data.Records) != 0 {
				t.Fatalf("zero comparison cell must select an empty table: %+v %v", data.Records, err)
			}
		})
	}
}
