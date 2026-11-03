package portal

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServiceStageMetricDispatchesThroughServicesBeforeReadingDatabase(t *testing.T) {
	api := &spartaAPI{}
	r := httptest.NewRequest("GET", "/api/table-view?view=services&metric=service-stages&phase=invalid&year=2026", nil)
	_, status, err := api.serviceTable(r)
	if status != 400 || err == nil || err.Error() != "Interval tanggal layanan tidak valid" {
		t.Fatalf("source-stage metric was not dispatched to its parameter validation: %d %v", status, err)
	}
}

func TestServiceStageDatesPreserveMissingInvalidAndSameDay(t *testing.T) {
	for _, test := range []struct {
		from, to, quality string
		days              float64
		valid             bool
	}{
		{"2026-01-02", "2026-01-04", "Pasangan tanggal valid", 2, true},
		{"02-01-2026", "2026-01-02", "Pasangan tanggal valid", 0, true},
		{"", "2026-01-04", "Tanggal belum lengkap", 0, false},
		{"0000-00-00", "2026-01-04", "Tanggal belum lengkap", 0, false},
		{"2026-02-31", "2026-03-04", "Tanggal tidak valid", 0, false},
		{"2026-01-05", "2026-01-04", "Urutan tanggal terbalik", 0, false},
	} {
		value, quality := servicePhaseDuration(test.from, test.to)
		if quality != test.quality || (value != nil) != test.valid || value != nil && *value != test.days {
			t.Fatalf("wrong source-date duration: %+v %v %s", test, value, quality)
		}
	}
}

func TestServiceStageSummaryUsesSourcePairsNotReasonOrRole(t *testing.T) {
	phase, _ := servicePhase("verification")
	items := []serviceStageRequest{
		{ID: "a", Registered: "2026-01-01", Raw: map[string]string{"attr_selesai_laporan": "2026-01-02", "attr_verifikasi": "2026-01-02", "attr_alasan": "Penyelia terlambat"}},
		{ID: "b", Registered: "2026-01-01", Raw: map[string]string{"attr_selesai_laporan": "2026-01-02", "attr_verifikasi": "2026-01-06"}},
		{ID: "c", Registered: "2026-01-01", Raw: map[string]string{"attr_selesai_laporan": "2026-01-02"}},
		{ID: "d", Registered: "2026-01-01", Raw: map[string]string{"attr_selesai_laporan": "2026-01-09", "attr_verifikasi": "2026-01-06"}},
	}
	items = append(items, items[0])
	data := buildServiceStageTable(items, phase)
	review := summarizeServiceStages(data)
	if len(data.Records) != 4 || review.Requests != 4 || review.Unit != "hari kalender" {
		t.Fatal("source identities duplicated or unit changed", review)
	}
	for _, summary := range review.Phases {
		if summary.Code == "verification" && (summary.Valid != 2 || summary.Missing != 1 || summary.Invalid != 1 || summary.MedianDays == nil || *summary.MedianDays != 2) {
			t.Fatal("missing/reversed dates changed the median", summary)
		}
		if summary.Code == "approval" && (summary.MedianDays != nil || summary.Valid != 0) {
			t.Fatal("a missing intermediate date was bridged", summary)
		}
	}
	if data.Records[0].Cells[6] != float64(0) || data.Records[2].Cells[6] != nil || !strings.Contains(data.GrainNote, "bukan jam kerja, SLA") {
		t.Fatal("zero/missing or SLA semantics changed")
	}
	data.Records = data.Records[:1]
	for _, summary := range summarizeServiceStages(data).Phases {
		if summary.Code == "verification" && (summary.Valid != 1 || summary.MedianDays == nil || *summary.MedianDays != 0) {
			t.Fatal("summary ignored filtered cohort")
		}
	}
	if _, ok := servicePhase("director-is-late"); ok {
		t.Fatal("invented attribution accepted as a date interval")
	}
}
