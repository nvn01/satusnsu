package portal

import "testing"

func TestMaintenanceHistoryPreservesYearsFormulaMissingZeroAndSourceIdentity(t *testing.T) {
	book := mrbBook{"Pemeliharaan SARPRAS": {
		6:  {Cells: map[string]any{"B": 2025.0}},
		7:  {ID: "old-formula", Cells: map[string]any{"B": 1.0, "C": "Massa dan Turunannya", "D": "Perbaikan lama", "E": "=108780000*2", "F": "Selesai"}},
		8:  {ID: "old-missing", Cells: map[string]any{"B": 2.0, "C": "Panjang", "D": "Didanai unit lain", "F": "Selesai (BKU)"}},
		24: {Cells: map[string]any{"C": "TOTAL (anggaran SNSU MRB)", "E": "=E7"}},
		25: {Cells: map[string]any{"B": 2026.0}},
		26: {ID: "new-zero", Cells: map[string]any{"B": 1.0, "C": "Biologi", "D": "Pekerjaan tahun berjalan", "E": 0.0}},
		27: {ID: "new-dash", Cells: map[string]any{"B": 2.0, "C": "Biologi", "D": "Belum diestimasi", "E": "-"}},
	}}
	data := buildMrbPerformance(book, 7)
	for _, plot := range data.Charts {
		if plot.ID != "maintenance-estimates" {
			continue
		}
		if len(plot.Observations) != 4 || len(plot.Categories) != 4 {
			t.Fatalf("year rows lost or total row counted: %+v", plot.Observations)
		}
		old, absent, zero, dash := plot.Observations[0], plot.Observations[1], plot.Observations[2], plot.Observations[3]
		if old.Year != "2025" || old.Value == nil || *old.Value != 217560000 || absent.Value != nil {
			t.Fatal("historical formula/missing cost changed")
		}
		if zero.Year != "2026" || zero.Value == nil || *zero.Value != 0 || dash.Value != nil {
			t.Fatal("zero and unavailable estimate collapsed")
		}
		if zero.ID != "new-zero:maintenance-estimates:E" || old.Cell != "E7" || old.Category == zero.Category {
			t.Fatal("source row identity or cross-year category identity changed")
		}
		return
	}
	t.Fatal("maintenance estimates missing")
}
