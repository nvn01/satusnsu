package portal

import (
	"net/url"
	"testing"
)

func TestExecutiveSelectedYearsDeduplicateCustomersAndExcludeMiddleYears(t *testing.T) {
	items := executiveFixture()
	items = append(items, reportCertificate{Fact: map[string]any{"tanggal_pengesahan": "2023-01-02", "kode_direktorat": "SNSU_MRB", "bidang_pengukuran": "massa", "kode_relasi_pelanggan": "E", "nama_pemilik": "SHARED OFFICE", "harga_tagihan_rupiah": 0.0}})
	items = append(items, reportCertificate{Fact: map[string]any{"tanggal_pengesahan": "2025-01-02", "kode_direktorat": "SNSU_TK", "bidang_pengukuran": "suhu", "kode_relasi_pelanggan": "E", "nama_pemilik": "Excluded customer"}})
	requests := []explorationRequest{{Year: 2023, Directorate: "SNSU_MRB", Kind: "kalibrasi"}, {Year: 2025, Directorate: "SNSU_TK", Kind: "kalibrasi"}, {Year: 2026, Directorate: "SNSU_TK", Kind: "kalibrasi", AnalyticalStatus: "diproses"}}
	d, err := aggregateExecutivePeriod(items, executiveGroups(requests), "2026,2023", "", "2026-09-23")
	if err != nil || d.Certificates != 4 || d.Customers != 2 || d.Requests != 2 || d.Queue != 1 || d.MissingAmount != 1 || d.Amount != 3000000 || len(d.Annual) != 2 || d.Annual[0].Year != 2023 || len(d.Comparison) != 2 {
		t.Fatal(d, err)
	}
	if d.Comparison[0].Customers+d.Comparison[1].Customers == d.Customers {
		t.Fatal("annual customers summed instead of deduplicated")
	}
	tk, err := aggregateExecutivePeriod(items, executiveGroups(requests), "2023,2026", "SNSU_TK", "")
	if err != nil || tk.Certificates != 1 || tk.Requests != 1 || tk.Unmapped != 0 {
		t.Fatal("scope widened", tk, err)
	}
	all, err := aggregateExecutivePeriod(items, executiveGroups(requests), "0", "", "")
	if err != nil || all.Certificates != 5 || all.Customers != 3 || all.Requests != 3 || len(all.Years) != 3 {
		t.Fatal(all, err)
	}
}

func TestExecutiveCountsRespectWeightsScopeAndUnknownYears(t *testing.T) {
	groups := []executiveRequests{
		{2026, "SNSU_MRB", "kalibrasi", 21, 3},
		{2026, "SNSU_TK", "kalibrasi", 10, 4},
		{2025, "SNSU_MRB", "kalibrasi", 5, 1},
		{0, "", "bahan_acuan", 2, 1},
	}
	d := summarizeExecutive(nil, groups, 2026, "SNSU_MRB", "2026-12-01")
	if d.Requests != 21 || d.Queue != 3 || d.Kinds[0].Count != 21 || d.Directorates[0].Requests != 21 || d.Directorates[0].Queue != 3 {
		t.Fatal("summary counted groups as requests or mixed directorates", d)
	}
	all, err := aggregateExecutivePeriod(nil, groups, "0", "", "2026-12-01")
	if err != nil || all.Requests != 38 || all.Queue != 9 || len(all.Comparison) != 3 || all.Comparison[2].Requests != 2 {
		t.Fatal("all years must preserve unknown dates and the queue", all, err)
	}
}

func TestSelectedTableYearsUseAnnualCustomerCohortAndPreserveUnknownValues(t *testing.T) {
	q := url.Values{"view": {"recap"}, "year": {"0"}, "years": {"2023,2026"}, "compareYears": {"1"}}
	d := newExplorationTable("fixture", "date", []tableColumn{{"Amount", "currency"}}, []string{"Tahun", "Bidang"})
	d.AmountCol = 0
	d.Records = []tableRow{
		{ID: "a", Date: "2026-01-01", Cells: []any{nil}, Groups: map[string]string{"Tahun": "2023", "Bidang": "Massa"}},
		{ID: "b", Date: "2025-01-01", Cells: []any{100.0}, Groups: map[string]string{"Tahun": "2025", "Bidang": "Massa"}},
		{ID: "c", Date: "2023-01-01", Cells: []any{0.0}, Groups: map[string]string{"Tahun": "2026", "Bidang": "Massa"}},
		{ID: "undated", Cells: []any{1000.0}, Groups: map[string]string{"Bidang": "Massa"}},
	}
	configureTablePeriod(d, q)
	if err := filterTableYears(d, q); err != nil || len(d.Records) != 2 || d.Records[0].ID != "a" || d.Records[1].ID != "c" {
		t.Fatal("cohort filtered by latest date", d.Records, err)
	}
	d.Chart = buildTableChart(d, "Bidang")
	configureTableYearComparison(d, q)
	if len(d.Chart.Series) != 2 || !d.Chart.Series[0].Missing[0] || d.Chart.Series[1].Missing[0] || d.Chart.Series[1].Values[0] != 0 {
		t.Fatal("missing/explicit zero changed", d.Chart)
	}
	if len(d.Period.SelectedYears) != 2 {
		t.Fatal("selected years missing in title metadata")
	}
	for _, bad := range []url.Values{{"year": {"2026"}, "years": {"2023,2026"}}, {"year": {"0"}, "years": {"2023,0"}}} {
		if validateTableYears(bad) == nil {
			t.Fatal("invalid selection accepted", bad)
		}
	}
}

func TestSelectedTableMonthsShareCalendarAndPreserveFutureBlanks(t *testing.T) {
	q := url.Values{"view": {"history"}, "year": {"0"}, "years": {"2025,2026"}, "compareYears": {"1"}}
	d := newExplorationTable("fixture", "date", nil, []string{"Bulan"})
	d.Records = []tableRow{{Date: "2025-12-01", Groups: map[string]string{"Bulan": "2025-12"}}, {Date: "2026-01-01", Groups: map[string]string{"Bulan": "2026-01"}}}
	configureTablePeriod(d, q)
	d.Chart = buildTableChart(d, "Bulan")
	configureTableYearComparison(d, q)
	if len(d.Chart.Points) != 12 || len(d.Chart.Series) != 2 || d.Chart.Series[0].Values[11] != 1 || d.Chart.Series[0].Missing[11] || !d.Chart.Series[1].Missing[11] || d.Chart.Series[1].Missing[0] {
		t.Fatal(d.Chart)
	}
}

func TestAllYearsRetainUndatedRegistrationsInComparison(t *testing.T) {
	requests := []explorationRequest{{Year: 2023, Directorate: "SNSU_MRB", Kind: "kalibrasi"}, {Directorate: "SNSU_MRB", Kind: "kalibrasi", AnalyticalStatus: "diproses"}}
	all, err := aggregateExecutivePeriod(nil, executiveGroups(requests), "0", "SNSU_MRB", "")
	if err != nil || all.Year != 0 || all.Requests != 2 || all.Queue != 1 || len(all.Comparison) != 2 || all.Comparison[1].Year != 0 || all.Comparison[1].Requests != 1 || all.Comparison[1].Queue != 1 {
		t.Fatal("all-year projection lost undated registrations", all, err)
	}
	selected, err := aggregateExecutivePeriod(nil, executiveGroups(requests), "2023", "SNSU_MRB", "")
	if err != nil || selected.Requests != 1 || selected.Queue != 0 || len(selected.Comparison) != 1 {
		t.Fatal("undated registrations acquired a year", selected, err)
	}
	q := url.Values{"view": {"services"}, "year": {"0"}, "years": {"0"}, "compareYears": {"1"}}
	for _, group := range []string{"Bidang", "Bulan"} {
		d := newExplorationTable("fixture", "date", nil, []string{group})
		d.Records = []tableRow{
			{Date: "2023-02-01", Groups: map[string]string{"Bidang": "Massa", "Tahun Sumber": "2023", "Bulan": "2023-02"}},
			{Groups: map[string]string{"Bidang": "Massa", "Tahun Sumber": "2026", "Bulan": "Tidak tercatat"}},
			{Groups: map[string]string{"Bidang": "Massa", "Bulan": "Tidak tercatat"}},
		}
		configureTablePeriod(d, q)
		d.Chart = buildTableChart(d, group)
		configureTableYearComparison(d, q)
		total := 0.0
		for _, p := range d.Chart.Points {
			total += p.Value
		}
		if total != 3 || len(d.Chart.Series) != 3 || d.Chart.Series[2].Label != tableUnknownYear {
			t.Fatal("all-year chart lost unknown-year or unknown-month rows", group, d.Chart)
		}
		if group == "Bulan" && (len(d.Chart.Points) != 13 || d.Chart.Points[12].Label != tableUnknownMonth || d.Chart.Series[1].Values[12] != 1 || d.Chart.Series[2].Values[12] != 1 || !d.Chart.Series[2].Missing[0]) {
			t.Fatal("missing source date acquired a calendar month", d.Chart)
		}
	}
}

func TestSelectedFeedbackYearsPreserveStatusDenominator(t *testing.T) {
	f, err := parseFeedbackFilter(url.Values{"year": {"2023,2026"}, "status": {"DONE"}})
	if err != nil {
		t.Fatal(err)
	}
	items := []feedbackItem{{Year: "2023", Status: "DONE"}, {Year: "2025", Status: "DONE"}, {Year: "2026", Status: "UNTRACKED"}, {Year: "", Status: "DONE"}}
	if len(filterFeedback(items, f, false)) != 2 || len(filterFeedback(items, f, true)) != 1 {
		t.Fatal("selection/status denominator changed")
	}
}
