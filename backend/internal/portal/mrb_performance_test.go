package portal

import (
	"net/url"
	"strings"
	"testing"
)

func TestMrbScopedPivotFilters(t *testing.T) {
	d := newExplorationTable("MRB", "Periode", []tableColumn{{"Kategori", "text"}, {"Laboratorium", "text"}, {"Nilai", "number"}}, []string{"Kategori", "Laboratorium"})
	d.FacetLabels = []string{"Kategori", "Laboratorium"}
	addExplorationRow(d, "a", "test", "1", "", []any{"S1", "Team A", 7.0}, nil)
	addExplorationRow(d, "b", "test", "2", "", []any{"S1", "Team B", 3.0}, nil)
	addExplorationRow(d, "c", "test", "3", "", []any{"S2", "Team A", 2.0}, nil)
	buildTableFilterOptions(d)
	q := url.Values{"filters": {`{"Kategori":["S1"],"Laboratorium":["Team A"]}`}}
	if err := filterTableFacets(d, q); err != nil {
		t.Fatal(err)
	}
	if len(d.Records) != 1 || d.Records[0].Cells[2] != 7.0 {
		t.Fatal("pivot selection lost its numeric observation")
	}
}

func TestMrbBoundedFormulaAndMissingValues(t *testing.T) {
	b := mrbBook{"A": {1: {Cells: map[string]any{"A": 2.0, "B": 3.0, "C": "=SUM(A1:B2)*10/2", "D": "='Second sheet'!A1+A1", "E": "=1/0", "F": "=G1", "G": "=F1", "H": "=[1]External!A1", "I": "=WEBSERVICE(\"https://example.invalid\")", "J": "=SUM(E1:E1)", "K": "=SUM(A2:B2)", "L": "=1+2*3", "M": "=(1+2)*3"}}}, "Second sheet": {1: {Cells: map[string]any{"A": 4.0}}}}
	for cell, want := range map[string]float64{"C1": 25, "D1": 6, "K1": 0, "L1": 7, "M1": 9} {
		n := b.number("A", cell)
		if n == nil || *n != want {
			t.Errorf("%s got %v want %v", cell, n, want)
		}
	}
	for _, cell := range []string{"A2", "E1", "F1", "H1", "I1", "J1"} {
		if n := b.number("A", cell); n != nil {
			t.Errorf("invalid/missing %s evaluated %v", cell, *n)
		}
	}
	if mrbNumeric(nil) != nil {
		t.Fatal("missing converted to zero")
	}
	if n := mrbNumeric("Rp 1,234,500"); n == nil || *n != 1234500 {
		t.Fatal("imported currency grouping")
	}
}
func TestMrbObservationWeightsAndNulls(t *testing.T) {
	b := mrbBook{"Test": {1: {ID: "1", Sheet: "Test", Row: 1, Cells: map[string]any{"A": 8.0}}, 2: {ID: "2", Sheet: "Test", Row: 2, Cells: map[string]any{"A": 12.0}}, 3: {ID: "3", Sheet: "Test", Row: 3, Cells: map[string]any{}}}}
	p := mrbNewPlot("test", "Personnel", "line", "Missing is not zero", "orang")
	p.add(b, "Test", 1, "A", "Team", "2025", "2025", "MRB", "orang", mrbPointer(8), "", "")
	p.add(b, "Test", 2, "A", "Team", "2025", "2025", "MRB", "orang", mrbPointer(12), "", "")
	p.add(b, "Test", 3, "A", "Team", "2026", "2026", "MRB", "orang", nil, "", "")
	mrbFinishPlot(&p)
	if *p.Series[0].Values[0] != 20 || p.Series[1].Values[0] != nil {
		t.Fatal("aggregate observations counted as rows or missing converted to zero")
	}
	d := mrbPerformanceData{Charts: []mrbPlot{p}, Source: map[string]any{}, Unavailable: []string{}}
	w, n, err := mrbWorkbook(d)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if n != 3 {
		t.Fatal(n)
	}
	v, err := w.GetCellValue("Grafik", "C3")
	if err != nil || v != "" {
		t.Fatalf("missing value exported as %q %v", v, err)
	}
}
func TestMrbNegativeCompletionText(t *testing.T) {
	if strings.HasPrefix(mrbStage("belum selesai", "Rekal"), "Selesai") {
		t.Fatal("unfinished work classified complete")
	}
}

func TestMrbCMCComparesSeparateLabsAndPreservesYearsAndMissingValues(t *testing.T) {
	b := mrbBook{"CMC Submission": {
		5: {Cells: map[string]any{"I": "MRQ", "J": 41.0, "K": 40.0}},
		6: {Cells: map[string]any{"I": "L", "J": 8.0, "K": 8.0}},
		7: {Cells: map[string]any{"I": "AUV", "J": 27.0, "K": 27.0}},
		8: {Cells: map[string]any{"I": "RI", "K": 0.0}},
		9: {Cells: map[string]any{"I": "EM", "J": 99.0, "K": 100.0}},
	}}
	d := scopeMrbPerformance(buildMrbPerformance(b, 5))
	for _, p := range d.Charts {
		if p.ID != "cmc-profile" {
			continue
		}
		if p.Type != "grouped-column" || len(p.Categories) != 4 || len(p.Series) != 2 || p.Series[0].Label != "2025" || p.Series[1].Label != "2026" {
			t.Fatalf("CMC lost its lab/year grain: %+v", p)
		}
		if *p.Series[0].Values[0] != 41 || *p.Series[1].Values[0] != 40 || p.Series[0].Values[3] != nil || *p.Series[1].Values[3] != 0 {
			t.Fatal("CMC observations or missing period changed")
		}
		return
	}
	t.Fatal("CMC profile missing")
}

func TestMrbIKUSourcePreservesSheetWhitespace(t *testing.T) {
	b := mrbBook{"Renstra & IKU ": {59: {ID: "iku", Sheet: "Renstra & IKU ", Row: 59, Cells: map[string]any{"C": "Added capability", "D": "5 CMC", "E": "6 CMC", "G": "3 CMC"}}}}
	d := buildMrbPerformance(b, 1)
	for _, p := range d.Charts {
		if p.ID == "iku" {
			if len(p.Observations) != 2 || p.Observations[0].Sheet != "Renstra & IKU " || p.Observations[0].Cell != "D59:E59" || *p.Series[0].Values[0] != 120 || p.Series[1].Values[0] != nil {
				t.Fatal("IKU source discarded or missing actual converted to zero")
			}
			return
		}
	}
	t.Fatal("IKU plot absent")
}
