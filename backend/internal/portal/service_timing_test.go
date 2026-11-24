package portal

import (
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestServiceTimingRejectsUnknownModesBeforeReadingDatabase(t *testing.T) {
	api := &spartaAPI{}
	for _, mode := range []string{"", "0", "authorization", "nonsense"} {
		_, status, err := api.serviceTimingTable(httptest.NewRequest("GET", "/api/table-view?view=services&metric=service-timing&timing="+mode, nil))
		if status != 400 || err == nil {
			t.Fatal("invalid timing mode must be rejected before reading source rows", mode, status, err)
		}
	}
	_, status, err := api.serviceTimingTable(httptest.NewRequest("GET", "/api/table-view?view=services&metric=service-timing&timing=duration&customerType=external", nil))
	if status != 400 || err == nil {
		t.Fatal("unsupported customer attribution must not silently broaden timing data", status, err)
	}
}

func TestServiceTimingActiveBlanksAndInvalidLiteralsNeverFallBackToHistory(t *testing.T) {
	item := serviceTimingRequest{ID: "canonical", PublicationID: "active", Registered: "2026-01-01", Authorized: "2026-01-02", Target: "2026-01-03", Started: "2026-01-01", Finished: "2026-01-02"}
	legacy := map[string]string{"attr_tanggal_daftar": "2025-01-01", "attr_pengesahan": "2025-02-01", "attr_target": "2025-02-02"}
	applyServiceTimingDates(&item, legacy, map[string]string{"tgl_pendaftaran": "2026-02-01"}, map[string]string{"tgl_pengesahan": "", "tgl_target_selesai": "2026-02-30"})
	if !item.Current || item.Registered != "2026-02-01" || item.Authorized != "" || item.Target != "2026-02-30" || item.Started != "" || item.Finished != "" {
		t.Fatal("active source gaps were repaired using historical or projected dates", item)
	}
	var dates map[string]string
	if err := timingDateFields([]byte(`{"id":1234,"status":true,"tgl_pengesahan":null,"tgl_target_selesai":123,"tgl_ukur_mulai":"2026-03-01"}`), &dates); err != nil {
		t.Fatal(err)
	}
	if dates["tgl_pengesahan"] != "" || dates["tgl_target_selesai"] != "123" || dates["tgl_ukur_mulai"] != "2026-03-01" {
		t.Fatal("non-date IDs or malformed date values changed the literal evidence", dates)
	}
}

func timingUnitTable(items []serviceTimingRequest, mode string, year int) *tableData {
	data := buildServiceTimingTable(items, mode, year)
	group := "Bidang"
	if mode == "duration" {
		group = timingDurationGroup
	}
	data.Chart = buildTableChart(data, group)
	configureServiceTimingChart(data, url.Values{"view": {"services"}, "metric": {serviceTimingMetric}, "timing": {mode}})
	return data
}

func TestServiceTimingValidZeroMissingInvalidAndReversedStayDistinct(t *testing.T) {
	items := []serviceTimingRequest{
		{ID: "same-day", Field: "massa", Registered: "2026-01-01", Authorized: "2026-01-01"},
		{ID: "missing", Field: "massa", Authorized: "2026-01-02"},
		{ID: "invalid", Field: "massa", Registered: "2026-02-30", Authorized: "2026-03-01"},
		{ID: "reversed", Field: "massa", Registered: "2026-03-02", Authorized: "2026-03-01"},
		{ID: "same-day", Field: "massa", Registered: "2026-01-01", Authorized: "2026-01-01"},
	}
	data := timingUnitTable(items, "duration", 2026)
	review := data.ServiceTimingReview
	if len(data.Records) != 4 || review.Requests != 4 || review.Valid != 1 || review.Missing != 1 || review.Invalid != 2 || review.Median == nil || *review.Median != 0 {
		t.Fatal("date quality or canonical deduplication changed the observations", review)
	}
	if len(data.Chart.Points) != 5 || data.Chart.Points[0].Value != 1 || data.Chart.Points[0].Missing || data.Records[1].Cells[10] != nil || data.Records[3].Cells[10] != nil {
		t.Fatal("unknown/reversed intervals became a zero-day bin", data.Chart, data.Records)
	}
	if data.Records[2].Groups["Tanggal Pendaftaran"] != "2026-02-30" {
		t.Fatal("invalid source literal was lost")
	}
	if review.Unit != "order" || review.DurationUnit != "hari kalender" || review.YearBasis != "Tahun pengesahan" || data.Chart.RecordUnit != "order" {
		t.Fatal("order grain or date cohort metadata changed", review, data.Chart)
	}
}

func TestServiceTimingCohortUsesOnlyItsOwnRecordedDate(t *testing.T) {
	items := []serviceTimingRequest{
		{ID: "cross-year", Field: "massa", Registered: "2025-12-31", Authorized: "2026-01-02", Started: "2025-12-31", Finished: "2026-01-01"},
		{ID: "undated-auth", Field: "massa", Registered: "2026-01-01", Started: "2026-01-01", Finished: "2026-01-01"},
		{ID: "invalid-auth", Field: "massa", Registered: "2026-01-01", Authorized: "2026-02-30"},
	}
	if got := timingUnitTable(items, "duration", 2026); len(got.Records) != 1 || got.ServiceTimingReview.Valid != 1 {
		t.Fatal("authorization year was inferred from registration or an invalid date", got)
	}
	if got := timingUnitTable(items, "measurement", 2025); len(got.Records) != 1 || got.ServiceTimingReview.Valid != 1 || got.ServiceTimingReview.YearBasis != "Tahun pendaftaran" {
		t.Fatal("measurement cohort followed authorization instead of registration", got)
	}
	if got := timingUnitTable(items, "duration", 0); len(got.Records) != 3 || got.ServiceTimingReview.Missing != 1 || got.ServiceTimingReview.Invalid != 1 {
		t.Fatal("all-year source lost unknown cohort dates", got)
	}
}

func TestServiceTimingTargetKnownDenominatorIsNeverInflatedByUnknowns(t *testing.T) {
	items := []serviceTimingRequest{
		{ID: "within", Field: "massa", Registered: "2026-03-01", Authorized: "2026-01-01", Target: "2026-01-01"},
		{ID: "late", Field: "massa", Authorized: "2026-01-02", Target: "2026-01-01"},
		{ID: "missing", Field: "massa", Authorized: "2026-01-02"},
		{ID: "invalid", Field: "massa", Authorized: "2026-01-02", Target: "bad date"},
		{ID: "only-unknown", Field: "panjang", Authorized: "2026-01-02"},
	}
	data := timingUnitTable(items, "target", 2026)
	r := data.ServiceTimingReview
	if r.Requests != 5 || r.Valid != 2 || r.Within != 1 || r.Late != 1 || r.Missing != 2 || r.Invalid != 1 {
		t.Fatal("target comparison added a registration-order rule or lost unknown dates", r)
	}
	chart := data.Chart
	if chart.Type != "target" || !chart.Percentage || len(chart.Series) != 2 || chart.Series[0].Label != timingWithin || chart.Series[1].Label != timingLate || chart.Points[0].Value != 2 || chart.Series[0].Values[0] != 1 || chart.Series[1].Values[0] != 1 || chart.Points[0].Missing {
		t.Fatal("known-target ratio is not one within / two known", chart)
	}
	if chart.Points[1].Value != 0 || !chart.Points[1].Missing || !chart.Series[0].Missing[1] {
		t.Fatal("unknown-only lab became an assessed zero", chart)
	}
}

func TestServiceTimingFilteredCoverageAndYearComparisonMatchValidObservations(t *testing.T) {
	items := []serviceTimingRequest{
		{ID: "valid-2025", Field: "massa", Registered: "2025-01-01", Started: "2025-01-01", Finished: "2025-01-02"},
		{ID: "missing-2025", Field: "massa", Registered: "2025-01-01"},
		{ID: "valid-2026", Field: "massa", Registered: "2026-01-01", Started: "2026-01-01", Finished: "2026-01-01"},
	}
	data := timingUnitTable(items, "measurement", 0)
	q := url.Values{"view": {"services"}, "metric": {serviceTimingMetric}, "timing": {"measurement"}, "year": {"0"}, "years": {"2025,2026"}, "compareYears": {"1"}}
	configureTablePeriod(data, q)
	configureServiceTimingYearComparison(data, q)
	if len(data.Chart.Series) != 2 || data.Chart.Series[0].Values[0] != 1 || data.Chart.Series[1].Values[0] != 1 || data.ServiceTimingReview.Requests != 3 {
		t.Fatal("year comparison reintroduced missing intervals or mutated Data coverage", data.Chart, data.ServiceTimingReview)
	}
	data.Records = data.Records[1:2]
	configureServiceTimingChart(data, q)
	if data.ServiceTimingReview.Requests != 1 || data.ServiceTimingReview.Valid != 0 || data.ServiceTimingReview.Missing != 1 || !data.Chart.Points[0].Missing {
		t.Fatal("filtered source coverage retained stale valid observations", data.ServiceTimingReview)
	}
}
