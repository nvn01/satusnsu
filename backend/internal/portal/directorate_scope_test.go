package portal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDirectorateReportingScopeDoesNotGrantApplicationAccess(t *testing.T) {
	for _, tc := range []struct {
		query, code string
		status      int
	}{
		{"", "", 200}, {"?directorate=mrb", "SNSU_MRB", 200},
		{"?directorate=mrb&field=biologi", "SNSU_MRB", 200},
		{"?directorate=mrb&field=pr", "", 400}, {"?directorate=tk", "SNSU_TK", 200},
	} {
		w := httptest.NewRecorder()
		called := false
		withDirectorateScope(func(w http.ResponseWriter, r *http.Request) {
			called = true
			if got := directorateScope(r.Context()); got != tc.code {
				t.Fatalf("%s scope=%s", tc.query, got)
			}
			api := &spartaAPI{division: "massa"}
			if api.reportField(r) != "massa" {
				t.Fatal("query scope replaced the application lab grant")
			}
			w.WriteHeader(200)
		})(w, httptest.NewRequest("GET", "/api/table-view"+tc.query, nil))
		if w.Code != tc.status || called != (tc.status == 200) {
			t.Fatalf("%s status=%d called=%v", tc.query, w.Code, called)
		}
	}
}

func TestMRBChartAndFormingRowsExcludeTKWithoutMutatingSharedSource(t *testing.T) {
	b := mrbBook{"CMC": {1: {ID: "1", Sheet: "CMC", Row: 1, Cells: map[string]any{"A": 8}}, 2: {ID: "2", Sheet: "CMC", Row: 2, Cells: map[string]any{"A": 14}}}}
	p := mrbNewPlot("cmc-count", "All labs", "column", "", "CMC")
	p.add(b, "CMC", 1, "A", "MRQ", "2026", "2026", "Massa", "CMC", mrbPointer(8), "", "")
	p.add(b, "CMC", 2, "A", "PR", "2026", "2026", "PR", "CMC", mrbPointer(14), "", "")
	mrbFinishPlot(&p)
	all := mrbPerformanceData{Charts: []mrbPlot{p}}
	before, _ := json.Marshal(all)
	scoped := scopeMrbPerformance(all)
	if len(scoped.Charts[0].Categories) != 1 || scoped.Charts[0].Categories[0] != "MRQ" || len(scoped.Charts[0].Observations) != 1 || scoped.Charts[0].Observations[0].Category != "MRQ" {
		t.Fatal("TK leaked into MRB chart or forming records")
	}
	scoped.Charts[0].Series[0].Values[0] = mrbPointer(99)
	after, _ := json.Marshal(all)
	if string(before) != string(after) {
		t.Fatal("MRB reporting changed the deputy source")
	}
}

func TestBudgetPreservesUnfilledUsageAndDoesNotCopyTargetPNBP(t *testing.T) {
	b := mrbBook{"Rekap PNBP": {}}
	for row := 7; row <= 11; row++ {
		b["Rekap PNBP"][row] = mrbSourceRow{ID: "budget", Sheet: "Rekap PNBP", Row: row, Cells: map[string]any{"B": float64(2022 + row - 7), "C": 999.0, "E": 100.0}}
	}
	b["Rekap PNBP"][10].Cells["F"] = 75.0
	p := buildMrbBudget(b)
	if len(p.Observations) != 10 || p.Observations[1].Value != nil || p.Observations[0].Value == nil || *p.Observations[0].Value != 100 {
		t.Fatal("PNBP target or missing value used as budget usage")
	}
	if p.Observations[7].Value == nil || *p.Observations[7].Value != 75 {
		t.Fatal("reported budget usage lost")
	}
}
