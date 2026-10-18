package portal

import (
	"net/url"
	"testing"
)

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

func TestP09StatusBarsAndBudgetComparisonsRetainObservedValues(t *testing.T) {
	status := &tableData{AmountCol: -1, Records: []tableRow{
		{Groups: map[string]string{"Seri": "Selesai tercatat"}},
		{Groups: map[string]string{"Seri": "Selesai tercatat"}},
		{Groups: map[string]string{"Seri": "Proses / rencana lainnya"}},
	}, Chart: tableChart{Group: "Kategori", Points: []tablePoint{{Label: "2026", Value: 3}}, ValueLabel: "kegiatan"}}
	configureTableVisual(status, url.Values{"view": {"mrb"}, "metric": {"maintenance"}, "year": {"2026"}})
	if status.Chart.Type != "bar" || len(status.Chart.Points) != 2 || status.Chart.Points[0].Value != 2 || status.Chart.Points[1].Value != 1 {
		t.Fatal("maintenance status partition changed", status.Chart)
	}
	budget := &tableData{Chart: tableChart{Group: "Kategori", Type: "line", Currency: true,
		Points: []tablePoint{{Label: "2023", Missing: true}, {Label: "2024", Value: 10}, {Label: "2025", Value: 14}},
		Series: []tableSeries{{Label: "Pagu", Values: []float64{0, 10, 14}, Missing: []bool{true, false, false}}, {Label: "Penggunaan", Values: []float64{0, 0, 0}, Missing: []bool{true, true, false}}}}}
	configureTableVisual(budget, url.Values{"view": {"mrb"}, "metric": {"budget"}, "chartType": {"grouped-column"}})
	if budget.Chart.Type != "grouped-column" || !budget.Chart.Points[0].Missing || budget.Chart.Series[1].Missing[2] || budget.Chart.Series[1].Values[2] != 0 {
		t.Fatal("budget bars changed a missing or observed zero", budget.Chart)
	}
	configureTableVisual(budget, url.Values{"view": {"mrb"}, "metric": {"budget"}, "chartType": {"line"}})
	if budget.Chart.Type != "line" {
		t.Fatal("explicit alternative presentation lost", budget.Chart)
	}
}

func TestHistoricalCertificateLinesRequireTemporalGrouping(t *testing.T) {
	for _, group := range []string{"Bulan", "Triwulan", "Tahun"} {
		data := &tableData{Chart: tableChart{Group: group, Points: []tablePoint{{Label: "2025-01", Value: 7}, {Label: "2025-03", Value: 0}}}, Records: []tableRow{{ID: "one"}}}
		if err := configureTableChart(data, url.Values{"view": {"history"}, "chartType": {"line"}}); err != nil {
			t.Fatal(group, err)
		}
		if data.Chart.Type != "line" || len(data.Chart.Points) != 2 || data.Chart.Points[1].Value != 0 || data.Records[0].ID != "one" {
			t.Fatal("temporal presentation changed forming rows or zero", data.Chart)
		}
	}
	for _, query := range []url.Values{{"view": {"history"}, "chartType": {"line"}}, {"view": {"services"}, "chartType": {"line"}}} {
		if err := configureTableChart(&tableData{Chart: tableChart{Group: "Bidang"}}, query); err == nil {
			t.Fatal("line accepted for a categorical or unsupported source")
		}
	}
}
