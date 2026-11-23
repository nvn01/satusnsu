package portal

import (
	"net/url"
	"strings"
	"testing"
)

func TestServiceStandardDelaysCountOrdersAndRetainLiteralV2History(t *testing.T) {
	data, _ := standardFixtureTable(t)
	s := data.ServiceStandardReview.Delay
	if s.LateOrders != 6 || s.LateObservations != 10 || s.FinalLateOrders != 0 || s.FinalWithinOrders != 10 || s.FinalUnknownOrders != 17 || s.TargetChangedOrders != 1 || s.FinalInvalidOrders != 0 {
		t.Fatal("pilot delay counts differ from the 27 source orders", s)
	}
	if err := filterServiceStandardDelays(data, url.Values{"delayView": {"late"}, "lateStage": {"3"}}); err != nil || len(data.Records) != 5 {
		t.Fatal("stage filter lost the unique-order grain", err)
	}
	filterTable(data, "24270", "", "")
	if len(data.Records) != 1 {
		t.Fatal("order not found")
	}
	order := *data.Records[0].ServiceStandards
	if serviceStandardLateLabels(order) != "Penyeliaan; Kalab" || serviceStandardFinalResult(order) != finalWithin || !strings.Contains(serviceStandardTargetHistory(order), "2026-10-23 → 2026-10-29") {
		t.Fatal("co-occurrence was lost or final result changed", order)
	}
	for _, invalid := range []url.Values{{"delayView": {"unknown"}}, {"lateStage": {"00"}}, {"lateStage": {"6"}}} {
		if filterServiceStandardDelays(data, invalid) == nil {
			t.Fatal("invalid filter accepted", invalid)
		}
	}
}

func TestServiceStandardFinalDateQualityNeverRepairsDates(t *testing.T) {
	for _, fixture := range []struct{ authorized, target, expected string }{
		{"2026-10-28", "2026-10-29", finalWithin}, {"2026-10-29", "2026-10-29", finalWithin},
		{"2026-10-30", "2026-10-29", finalLate}, {"", "2026-10-29", finalUnknown},
		{"0000-00-00", "2026-10-29", finalUnknown}, {"2026-02-30", "2026-10-29", finalInvalid},
		{"2026-10-28", "2026-10-01", finalInvalid}, {"2026-10-01", "2026-10-29", finalInvalid},
	} {
		order := serviceStandardOrder{Registered: "2026-10-08", Milestones: map[string]string{"tgl_pengesahan": fixture.authorized, "tgl_target_selesai": fixture.target}}
		if got := serviceStandardFinalResult(order); got != fixture.expected || order.Milestones["tgl_target_selesai"] != fixture.target {
			t.Fatal("missing/invalid source date was evaluated or repaired", fixture, got)
		}
	}
}

func TestServiceStandardDelayFiltersDoNotTreatUnknownAsOnTime(t *testing.T) {
	data, _ := standardFixtureTable(t)
	if err := filterServiceStandardDelays(data, url.Values{"delayView": {"missing"}}); err != nil || len(data.Records) != 17 {
		t.Fatal("incomplete monitoring count changed", len(data.Records), err)
	}
	data, _ = standardFixtureTable(t)
	if err := filterServiceStandardDelays(data, url.Values{"delayView": {"final-late"}}); err != nil || len(data.Records) != 0 {
		t.Fatal("late stages became final-target violations", len(data.Records), err)
	}
}

func TestServiceStandardChangeContextPreservesTemporalUncertainty(t *testing.T) {
	order := serviceStandardOrder{Registered: "2026-10-01", Milestones: map[string]string{
		"tgl_ukur_mulai": "2026-10-05", "tgl_ukur_selesai": "2026-10-10", "tgl_laporan_selesai": "2026-10-12",
	}}
	if got := serviceStandardChangeContext(order, "2026-10-07"); got != "Setelah Mulai pengukuran; sebelum Selesai pengukuran" {
		t.Fatal("valid adjacent interval was lost", got)
	}
	for _, day := range []string{"2026-10-10", "2026-02-30", "2026-10-04", ""} {
		if got := serviceStandardChangeContext(order, day); strings.HasPrefix(got, "Setelah ") {
			t.Fatal("same-day, missing or invalid boundaries became a stage", day, got)
		}
	}
	order.Milestones["tgl_persetujuan"], order.Milestones["tgl_pengesahan"] = "2026-10-06", "2026-10-09"
	if got := serviceStandardChangeContext(order, "2026-10-07"); !strings.Contains(got, "bertentangan") {
		t.Fatal("overlapping intervals became an exact stage", got)
	}
}
