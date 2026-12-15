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
	for _, sheet := range []string{"Tracking Tenggat", "Rincian Tenggat", "Sertifikat", "Rekap Rincian Sertifikat"} {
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
	if i, _ := w.GetSheetIndex("Cakupan Menu"); i >= 0 {
		t.Fatal("removed coverage sheet remains")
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
	for _, sheet := range []string{"Tracking Tenggat", "Rincian Tenggat"} {
		if bounds, err := reopened.GetSheetDimension(sheet); err != nil || bounds == "" || bounds == "A1" {
			t.Fatalf("missing export range for %s: %q %v", sheet, bounds, err)
		}
	}
	if width, _ := reopened.GetColWidth("Rincian Tenggat", "J"); width < 60 {
		t.Fatal("source column width was lost during streaming")
	}
	if merges, _ := reopened.GetMergeCells("Rincian Tenggat"); len(merges) < 3 {
		t.Fatal("streamed title/section merges were lost")
	}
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

func TestMRBSourceAppendicesPersistReadableColumnsAndSeparateActivitySections(t *testing.T) {
	makeData := func(view, order, parameter string) *tableData {
		data := newExplorationTable("Kegiatan", "Tanggal", []tableColumn{{"No. Order", "text"}, {"Parameter", "text"}, {"Nama Pelaksana", "text"}, {"Tanggal laporan", "date"}}, []string{"Nama Pelaksana"})
		addExplorationRow(data, order, "source", order, "2026-09-18", []any{order, parameter, "Nama Pelaksana Lengkap", "2026-09-18"}, nil)
		data.Query = url.Values{"view": {view}}
		data.Chart = buildTableChart(data, "Nama Pelaksana")
		return data
	}
	long := strings.Repeat("Parameter pengukuran lengkap. ", 30)
	items := []mrbAnalyticsTable{
		{Spec: mrbAnalyticsSpec{Sheet: "Layanan SPARTA", Title: "Permohonan layanan", Appendix: "Sumber Layanan"}, Data: makeData("services", "ORDER-LAYANAN", long)},
		{Spec: mrbAnalyticsSpec{Sheet: "Aktivitas Layanan", Title: "Kegiatan terkait sertifikat 2026", Appendix: "Sumber Aktivitas"}, Data: makeData("validated", "ORDER-VALIDATED", "Kegiatan bertanggal")},
		{Spec: mrbAnalyticsSpec{Sheet: "Aktivitas Layanan", Title: "Riwayat ekspor sumber", Appendix: "Sumber Aktivitas"}, Data: makeData("activities", "ORDER-HISTORY", "Riwayat sumber")},
	}
	w, err := standardMRBReport(mrbBook{}, mrbPerformanceData{}, nil, items)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	buffer, err := w.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := excelize.OpenReader(buffer)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if index, _ := reopened.GetSheetIndex("Sumber Riwayat Aktivitas"); index >= 0 {
		t.Fatal("activity history must share Sumber Aktivitas without a duplicate sheet")
	}
	for _, tc := range []struct{ sheet, cell, want string }{
		{"Sumber Layanan", "C7", long},
		{"Sumber Aktivitas", "B8", "ORDER-VALIDATED"},
		{"Sumber Aktivitas", "B14", "ORDER-HISTORY"},
	} {
		if value, _ := reopened.GetCellValue(tc.sheet, tc.cell); value != tc.want {
			t.Fatalf("source value changed at %s!%s: %q", tc.sheet, tc.cell, value)
		}
	}
	for _, sheet := range []string{"Sumber Layanan", "Sumber Aktivitas"} {
		if width, _ := reopened.GetColWidth(sheet, "C"); width < 60 {
			t.Fatal("streamed parameter width missing: " + sheet)
		}
	}
	styleID, _ := reopened.GetCellStyle("Sumber Layanan", "C7")
	style, _ := reopened.GetStyle(styleID)
	if style.Alignment == nil || !style.Alignment.WrapText {
		t.Fatal("service source narrative must wrap while retaining its full value")
	}
	if height, _ := reopened.GetRowHeight("Sumber Layanan", 7); height <= 28 {
		t.Fatal("long service source narrative must have room for its wrapped lines")
	}
	if note, _ := reopened.GetCellValue("Sumber Aktivitas", "B6"); !strings.Contains(note, "sertifikat terbit 2026") {
		t.Fatal("validated activity section lost its coverage note")
	}
	if note, _ := reopened.GetCellValue("Sumber Aktivitas", "B12"); !strings.Contains(note, "tidak dijumlahkan") {
		t.Fatal("raw history section must explain that its count is separate")
	}
}
