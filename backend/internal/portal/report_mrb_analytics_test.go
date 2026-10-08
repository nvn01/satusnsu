package portal

import (
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestMRBAnalyticsReportAddsTrackedSourceRowsWithoutReplacingReportingData(t *testing.T) {
	reason := strings.Repeat("Menunggu data pelanggan. ", 18)
	data := buildDeadlineTable([]deadlineEvent{
		{ID: "event1", SourceTable: "target_changes", SourceID: "101", RequestID: "request1", Order: "ORDER1", Field: "massa", Day: "2026-01-02", OldTarget: "2026-01-03", NewTarget: "2026-01-13", Reason: reason},
		{ID: "event2", SourceTable: "target_changes", SourceID: "102", RequestID: "request2", Order: "ORDER2", Field: "panjang", Day: "2026-01-04", NewTarget: "2026-01-14"},
	}, "target_selesai")
	data.Chart = buildTableChart(data, "Bidang")
	data.Chart.Type = "bar"
	data.Query = url.Values{}
	source := mrbBook{"Rekap Rincian sertifikat ": {4: {Cells: map[string]any{"B": "M", "D": float64(39), "P": float64(647)}}}}
	w, err := standardMRBReport(source, mrbPerformanceData{}, nil, []mrbAnalyticsTable{{Spec: mrbAnalyticsSpec{Sheet: "Tracking Tenggat", Title: "Perubahan tenggat", Appendix: "Rincian Tenggat"}, Data: data}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, sheet := range []string{"Tracking Tenggat", "Rincian Tenggat", "Cakupan Menu", "Sertifikat", "Rekap Rincian Sertifikat"} {
		if i, _ := w.GetSheetIndex(sheet); i < 0 {
			t.Fatal("missing sheet " + sheet)
		}
	}
	for _, tc := range []struct{ sheet, cell, want string }{
		{"Rekap Rincian Sertifikat", "C7", "39"},
		{"Rincian Tenggat", "B7", "ORDER1"}, {"Rincian Tenggat", "F7", "2026-01-03"}, {"Rincian Tenggat", "G7", "2026-01-13"},
		{"Rincian Tenggat", "H7", "10"}, {"Rincian Tenggat", "F8", ""}, {"Rincian Tenggat", "H8", ""},
	} {
		if got, err := w.GetCellValue(tc.sheet, tc.cell, excelize.Options{RawCellValue: true}); err != nil || got != tc.want {
			t.Fatalf("%s!%s=%q want %q err=%v", tc.sheet, tc.cell, got, tc.want, err)
		}
	}
	rows, err := w.GetRows("Cakupan Menu")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 34 {
		t.Fatalf("coverage inventory lost menus: %d", len(rows))
	}
	buffer, err := w.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := excelize.OpenReader(buffer)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if value, _ := reopened.GetCellValue("Rincian Tenggat", "B8"); value != "ORDER2" {
		t.Fatal("streamed source appendix did not survive export")
	}
	if value, _ := reopened.GetCellValue("Rincian Tenggat", "J7"); value != strings.TrimSpace(reason) {
		t.Fatal("long source reason was lost")
	}
	if height, _ := reopened.GetRowHeight("Rincian Tenggat", 7); height <= 42 {
		t.Fatal("long source reason is clipped by a fixed row height")
	}
	if height, _ := reopened.GetRowHeight("Tracking Tenggat", 10); height <= 42 {
		t.Fatal("tracking grain note is clipped by a fixed row height")
	}
}
