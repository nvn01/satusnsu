package portal

import (
	"net/url"
	"testing"
)

func TestPNBPSourceCellsRespectDirectorateAndIgnoreAmbiguousTotals(t *testing.T) {
	row := mrbSourceRow{Sheet: "PNBP Per Lab", Cells: map[string]any{"B": "Januari", "C": 10, "D": 20, "I": 30, "M": 0, "N": 99999, "R": 12345}}
	for _, scope := range []string{"SNSU_MRB", "SNSU_TK", "SNSU"} {
		cells := pnbpSourceCells(row, scope)
		if _, ok := cells["N"]; ok {
			t.Fatal("ambiguous source TOTAL exposed")
		}
		if _, ok := cells["R"]; ok {
			t.Fatal("side TOTAL exposed")
		}
		if _, ok := cells["C"]; ok != (scope != "SNSU_TK") {
			t.Fatal("MRB source isolation", scope, cells)
		}
		if _, ok := cells["I"]; ok != (scope != "SNSU_MRB") {
			t.Fatal("TK source isolation", scope, cells)
		}
		if scope != "SNSU_MRB" && cells["M"] != 0 {
			t.Fatal("explicit zero lost")
		}
	}
	if pnbpQuarterLabCount(url.Values{}, "SNSU_TK") != 5 || pnbpQuarterLabCount(url.Values{}, "SNSU") != 10 || pnbpQuarterLabCount(url.Values{"field": {"suhu"}}, "SNSU_TK") != 1 {
		t.Fatal("wrong forming cell denominator")
	}
}

func TestTKPNBPDoesNotInheritMRBCutoffOrOtherMRBPermissions(t *testing.T) {
	for _, metric := range []string{"pnbp", "pnbp-monthly", "pnbp-quarterly"} {
		q := url.Values{"view": {"mrb"}, "metric": {metric}}
		if restrictedMRBSource("/api/table-view/export", q) {
			t.Fatal("scoped PNBP incorrectly unavailable", metric)
		}
	}
	for _, metric := range []string{"budget", "maintenance", "personnel", "certificates"} {
		if !restrictedMRBSource("/api/table-view/export", url.Values{"view": {"mrb"}, "metric": {metric}}) {
			t.Fatal("MRB-only data accessible to TK", metric)
		}
	}
	data := &tableData{ReportingDirectorate: "SNSU_TK", Chart: tableChart{}}
	configurePNBPQuarterChart(data, url.Values{"year": {"2026"}}, 5)
	for _, q := range data.QuarterCoverage {
		if q.Cutoff != "" || q.Value != nil || q.Status != "missing" {
			t.Fatal("invented TK coverage", q)
		}
	}
}
