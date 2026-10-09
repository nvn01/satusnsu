package portal

import (
	"net/url"
	"testing"
)

func metricValues(metrics []tableMetric) map[string]float64 {
	values := map[string]float64{}
	for _, metric := range metrics {
		values[metric.Label] = metric.Value
	}
	return values
}

func TestDeadlineFiltersAndInsightsDistinguishOrdersFromEvents(t *testing.T) {
	data := buildDeadlineTable([]deadlineEvent{
		{ID: "1", Order: "E-26-1", Field: "massa", OldTarget: "2026-01-01", NewTarget: "2026-01-03"},
		{ID: "2", Order: "E-26-1", Field: "massa", OldTarget: "2026-01-03", NewTarget: "2026-01-05"},
		{ID: "3", Order: "I-26-1", Field: "massa", OldTarget: "2026-01-03", NewTarget: "2026-01-02"},
		{ID: "4", Order: "42", Field: "panjang", OldTarget: "2026-01-03", NewTarget: "2026-01-03"},
		{ID: "5", Order: "E-26-2", Field: "panjang"},
	}, "target_selesai")
	q := url.Values{"view": {"deadlines"}, "group": {"Alasan"}}
	configureTableFilters(data, q)
	configureTableFilters(data, q) // Combined cohorts reuse already classified rows.
	for _, row := range data.Records {
		n := 0
		for _, field := range row.Details {
			if field.Label == "Jenis Order" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("duplicated derived order label: %+v", row.Details)
		}
	}
	buildTableFilterOptions(data)
	if len(data.Facets) != 4 || data.Facets[0].Label != "Jenis Order" || data.Facets[1].Label != "Arah Perubahan" || len(data.NumericFilters) != 1 || data.NumericFilters[0].Label != "Selisih Target (hari)" {
		t.Fatalf("wrong filter priorities: %+v %+v", data.Facets, data.NumericFilters)
	}
	values := metricValues(tableInsightMetrics(data, q))
	if values["Kejadian perubahan tenggat"] != 5 || values["Order eksternal (E)"] != 2 || values["Order internal (I)"] != 1 || values["Order belum terklasifikasi"] != 1 || values["Perubahan dimundurkan"] != 2 {
		t.Fatalf("orders and events were conflated: %+v", values)
	}
	if err := filterTableFacets(data, url.Values{"filters": {`{"Jenis Order":["Eksternal (E)"],"Arah Perubahan":["Dimundurkan"]}`}}); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "", "")
	values = metricValues(tableInsightMetrics(data, q))
	if data.Total != 2 || values["Order eksternal (E)"] != 1 || values["Order internal (I)"] != 0 || values["Perubahan dimundurkan"] != 2 {
		t.Fatalf("filtered insights did not follow forming rows: %+v", values)
	}
	if _, err := tableCSV(data); err != nil {
		t.Fatal(err)
	}
	if err := filterTableFacets(data, url.Values{"bounds": {`{"Pengesahan vs Target Lama (hari)":{"min":0}}`}}); err == nil {
		t.Fatal("hidden unrelated numeric bound was still accepted")
	}
}

func TestOrderTypesDoNotAssumeNumericOrMissingOrdersAreInternal(t *testing.T) {
	for order, want := range map[string]string{"E-26-1": "Eksternal (E)", " i-26-1 ": "Internal (I)", "2025": "Belum terklasifikasi", "": "Belum terklasifikasi", "EXT-1": "Belum terklasifikasi"} {
		if got := tableOrderKind(order); got != want {
			t.Fatalf("%q: %s", order, got)
		}
	}
}

func TestInsightsDoNotInventOrderCountsWithoutOrderSource(t *testing.T) {
	data := newExplorationTable("Revisi", "", []tableColumn{{"Alasan", "text"}}, []string{"Alasan"})
	addExplorationRow(data, "a", "source", "1", "", []any{"Perbaikan laporan"}, nil)
	q := url.Values{"view": {"activities"}, "kind": {"revisi"}}
	configureTableFilters(data, q)
	metrics := tableInsightMetrics(data, q)
	if len(metrics) != 1 || metrics[0].Label != "Revisi sertifikat" || metrics[0].Value != 1 {
		t.Fatalf("invented order counts without order data: %+v", metrics)
	}
}

func TestProfilesPreserveChartSelectionsWithoutOfferingUnrelatedBounds(t *testing.T) {
	for _, spec := range []struct {
		q             url.Values
		group, number string
	}{
		{url.Values{"view": {"services"}, "metric": {"queue"}}, "Kelompok Umur", "Umur Permohonan (hari)"},
		{url.Values{"view": {"services"}, "metric": {"measurement"}}, "Bidang", "Lama Pengukuran (hari)"},
		{url.Values{"view": {"services"}, "metric": {"locations"}}, "Provinsi", ""},
		{url.Values{"view": {"sparta"}, "chartId": {"sparta-months"}}, "Bulan", ""},
		{url.Values{"view": {"validated"}, "chartId": {"validated-quarters"}, "kind": {"revisi"}}, "Triwulan", ""},
		{url.Values{"view": {"recap"}, "metric": {"frequency"}}, "Kelompok Pelanggan", "Nilai Tagihan"},
	} {
		data := newExplorationTable("fixture", "", []tableColumn{{"No. Order", "text"}, {spec.group, "text"}, {"Nilai Tagihan", "currency"}, {"Umur Permohonan (hari)", "number"}, {"Lama Pengukuran (hari)", "number"}}, []string{spec.group})
		addExplorationRow(data, "a", "source", "1", "2026-01-01", []any{"E-26-1", "A", 100.0, 10.0, 2.0}, nil)
		spec.q.Set("group", spec.group)
		configureTableFilters(data, spec.q)
		buildTableFilterOptions(data)
		if !containsTableLabel(data.FacetLabels, spec.group) {
			t.Fatalf("chart click dimension missing: %v", spec.q)
		}
		for _, filter := range data.NumericFilters {
			if filter.Label != spec.number {
				t.Fatalf("unrelated numeric filter in %v: %+v", spec.q, filter)
			}
		}
		if spec.number != "" && len(data.NumericFilters) != 1 {
			t.Fatalf("useful bound missing: %v", spec.q)
		}
	}
}

func TestReportingInsightsKeepYearsAndTargetSeriesSeparate(t *testing.T) {
	data := newExplorationTable("report", "", []tableColumn{{"Kategori", "text"}, {"Seri", "text"}, {"Tahun Sumber", "text"}, {"Laboratorium", "text"}, {"Nilai", "number"}}, []string{"Kategori"})
	for i, row := range [][]any{{"M", "2025", "2025", "Massa", 40.0}, {"M", "2026", "2026", "Massa", 39.0}} {
		addExplorationRow(data, string(rune('a'+i)), "source", "1", "", row, nil)
	}
	values := metricValues(mrbInsightMetrics(data, &mrbPlot{ID: "cmc-profile", Unit: "CMC"}))
	if values["CMC 2025"] != 40 || values["CMC 2026"] != 39 || len(values) != 2 {
		t.Fatalf("CMC from separate years added together: %+v", values)
	}
	data.Records = nil
	for i, row := range [][]any{{"2025", "Target", "2025", "MRB", 100.0}, {"2025", "Capaian", "2025", "MRB", 90.0}, {"2026", "Target", "2026", "MRB", 120.0}, {"2026", "Capaian", "2026", "MRB", 60.0}} {
		addExplorationRow(data, string(rune('a'+i)), "source", "1", "", row, nil)
	}
	values = metricValues(mrbInsightMetrics(data, &mrbPlot{ID: "pnbp", Unit: "IDR"}))
	if values["Target 2026"] != 120 || values["Capaian 2026"] != 60 || len(values) != 2 {
		t.Fatalf("targets, achievements or years were added together: %+v", values)
	}
}

func TestReportingFiltersDoNotRepeatLaboratoryAndYearAliases(t *testing.T) {
	data := newExplorationTable("report", "", []tableColumn{{"Kategori", "text"}, {"Seri", "text"}, {"Tahun Sumber", "text"}, {"Laboratorium", "text"}, {"Nilai", "number"}}, []string{"Kategori", "Seri", "Tahun Sumber", "Laboratorium"})
	for i, row := range [][]any{{"M", "2025", "2025", "Massa", 40.0}, {"M", "2026", "2026", "Massa", 39.0}} {
		addExplorationRow(data, string(rune('a'+i)), "source", "1", "", row, nil)
	}
	q := url.Values{"view": {"mrb"}, "metric": {"cmc-profile"}, "group": {"Kategori"}}
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if containsTableLabel(data.FacetLabels, "Laboratorium") || containsTableLabel(data.FacetLabels, "Tahun Sumber") || tableFacetTitle(q, "Seri") != "Tahun" {
		t.Fatalf("duplicate laboratory/year controls: %+v", data.Facets)
	}
	data = normalizeTable("sparta", url.Values{}, tableSourceResponse{})
	q = url.Values{"view": {"sparta"}, "chartId": {"sparta-target"}}
	configureTableFilters(data, q)
	if !containsTableLabel(data.FacetLabels, "Kepatuhan target") || containsTableLabel(data.FacetLabels, "Target selesai") {
		t.Fatalf("duplicate target compliance aliases: %+v", data.FacetLabels)
	}
}
