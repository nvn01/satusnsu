package portal

import (
	"net/url"
	"testing"
)

func maintenanceFixture() *tableData {
	data := newExplorationTable("Maintenance", "Tahun", []tableColumn{{"Kategori", "text"}, {"Seri", "text"}, {"Tahun Sumber", "text"}, {"Laboratorium", "text"}, {"Nilai", "currency"}, {"Satuan", "text"}, {"Status / Keterangan", "text"}, {"Judul / Subjek", "text"}}, []string{"Kategori"})
	for i, spec := range []struct {
		year, lab, status string
		value             any
	}{
		{"2025", "Massa dan Turunannya", "Selesai (BKU)", nil},
		{"2025", "Massa dan Turunannya", "Selesai", 217560000.0},
		{"2026", "Massa, Serpong", "Selesai, belum dibayarkan", 0.0},
		{"2026", "Panjang, Serpong", "", 573137000.0},
		{"2026", "Panjang", "Belum selesai", nil},
		{"2026", "Panjang", "Sudah disurvey", 10.0},
	} {
		id := string(rune('a' + i))
		addExplorationRow(data, id, "baris_impor", id, "", []any{id, "Estimasi", spec.year, spec.lab, spec.value, "IDR", spec.status, "Pekerjaan " + id}, map[string]string{maintenanceStatusGroup: mrbStage(spec.status, "Pemeliharaan"), maintenanceEstimateGroup: maintenanceEstimateState(spec.value), "Sel sumber": "E7"})
	}
	return data
}

func TestMaintenanceReviewCohortCoverageStatusAndSourceIdentity(t *testing.T) {
	data := maintenanceFixture()
	r := summarizeMaintenance(data)
	if r.Records != 6 || r.Known != 4 || r.Missing != 2 || r.Zero != 1 || r.Estimate == nil || *r.Estimate != 790697010 {
		t.Fatalf("coverage changed: %+v", r)
	}
	if r.Statuses[0].Records != 3 || r.Statuses[1].Records != 2 || r.Statuses[2].Records != 1 || *r.Statuses[2].Estimate != 573137000 {
		t.Fatal("source status grouping changed", r.Statuses)
	}
	if len(r.Groups) != 4 || len(r.Years) != 2 || r.Years[0].Label != "2025" || r.Contributors[0].SourceID != "d" || r.Contributors[0].Cell != "E7" {
		t.Fatal("literal group/year/source lineage lost", r)
	}
	// Changing the page must not affect an already constructed aggregate.
	data.Records = data.Records[:1]
	if r.Records != 6 || len(r.Contributors) != 3 {
		t.Fatal("review tied to page rows")
	}
}

func TestMaintenanceReviewFiltersAndUnknownVersusObservedZero(t *testing.T) {
	data := maintenanceFixture()
	q := url.Values{"view": {"mrb"}, "metric": {"maintenance-estimates"}, "group": {"Kategori"}, "filters": {`{"Kelengkapan estimasi":["Belum diisi"]}`}}
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, q); err != nil {
		t.Fatal(err)
	}
	r := summarizeMaintenance(data)
	if r.Records != 2 || r.Known != 0 || r.Estimate != nil || r.Missing != 2 {
		t.Fatal("unknown costs became zero", r)
	}
	data = maintenanceFixture()
	q.Set("filters", `{"Status pemeliharaan":["Selesai tercatat"],"Kelengkapan estimasi":["Nol tercatat"]}`)
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, q); err != nil {
		t.Fatal(err)
	}
	r = summarizeMaintenance(data)
	if r.Records != 1 || r.Known != 1 || r.Zero != 1 || r.Estimate == nil || *r.Estimate != 0 {
		t.Fatal("explicit zero lost", r)
	}
	filterTable(data, "no matching source", "", "")
	r = summarizeMaintenance(data)
	if r.Records != 0 || r.Estimate != nil || len(r.Groups) != 0 || len(r.Contributors) != 0 {
		t.Fatal("empty cohort has stale values", r)
	}
}

func TestMaintenanceDetailMetricsDoNotPresentUnknownEstimatesAsRupiahZero(t *testing.T) {
	for _, spec := range []struct {
		name     string
		indices  []int
		currency bool
		amount   float64
	}{{"all unknown", []int{0, 4}, false, 0}, {"observed zero", []int{2}, true, 0}, {"positive and unknown", []int{0, 1}, true, 217560000}, {"empty", nil, false, 0}} {
		t.Run(spec.name, func(t *testing.T) {
			data := maintenanceFixture()
			rows := []tableRow{}
			for _, i := range spec.indices {
				rows = append(rows, data.Records[i])
			}
			data.Records = rows
			metrics := mrbInsightMetrics(data, &mrbPlot{ID: "maintenance-estimates", Unit: "IDR"})
			if len(metrics) < 2 || metrics[0].Label != "Pekerjaan pemeliharaan" || metrics[0].Value != float64(len(rows)) {
				t.Fatal("work denominator lost", metrics)
			}
			if spec.currency {
				if metrics[1].Unit != "IDR" || metrics[1].Value != spec.amount {
					t.Fatal("observed amount lost", metrics)
				}
			} else {
				for _, metric := range metrics {
					if metric.Unit == "IDR" {
						t.Fatal("unknown estimate shown as zero rupiah", metrics)
					}
				}
				if metrics[1].Label != "Estimasi terisi" || metrics[1].Value != 0 {
					t.Fatal("known count missing", metrics)
				}
			}
		})
	}
}
