package portal

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestDeadlineHistoryDoesNotInventOrderForSameDayOrUndatedEvents(t *testing.T) {
	items := []deadlineEvent{
		{ID: "undated", RequestID: "mixed", OldTarget: "2026-01-01", NewTarget: "2026-01-02"},
		{ID: "dated", RequestID: "mixed", Day: "2026-02-01", OldTarget: "2026-02-02", NewTarget: "2026-02-03", CurrentTarget: "2026-02-03"},
		{ID: "one", RequestID: "tie", Day: "2026-01-01", OldTarget: "2026-01-02", NewTarget: "2026-01-03"},
		{ID: "two", RequestID: "tie", Day: "2026-01-01", OldTarget: "2026-01-09", NewTarget: "2026-01-10", CurrentTarget: "2026-01-10"},
		{ID: "a", RequestID: "gap", Day: "2026-01-01", OldTarget: "2026-01-02", NewTarget: "2026-01-03"},
		{ID: "b", RequestID: "gap", Day: "2026-01-02", OldTarget: "2026-01-09", NewTarget: "2026-01-10", CurrentTarget: "2026-01-11"},
	}
	h := deadlineHistories(items)
	if !strings.Contains(h["mixed"].Quality, "belum lengkap") || strings.Contains(h["mixed"].Quality, "tidak tersambung") {
		t.Fatalf("undated event became a chronological gap: %+v", h["mixed"])
	}
	if !strings.Contains(h["tie"].Quality, "hari yang sama") || strings.Contains(h["tie"].Quality, "tidak tersambung") || !strings.Contains(h["tie"].Snapshot, "belum diketahui") {
		t.Fatalf("same-day events got an invented order: %+v", h["tie"])
	}
	if !strings.Contains(h["gap"].Quality, "tidak tersambung") || !strings.Contains(h["gap"].Snapshot, "Berbeda") {
		t.Fatal("distinct-day gap/snapshot mismatch lost")
	}
}

func TestPostponementFrequencyUsesCanonicalItemsAndFilteredRows(t *testing.T) {
	items := []deadlineEvent{
		{ID: "a", RequestID: "one", Order: "SAME", Day: "2025-01-01", OldTarget: "2025-01-02", NewTarget: "2025-01-03", Reason: "Old cohort"},
		{ID: "b", RequestID: "one", Order: "SAME", Day: "2026-01-01", OldTarget: "2026-01-02", NewTarget: "2026-01-03", Reason: "Report"},
		{ID: "c", RequestID: "one", Order: "SAME", Day: "2026-01-02", OldTarget: "2026-01-03", NewTarget: "2026-01-04", Reason: "Equipment"},
		{ID: "d", RequestID: "two", Order: "SAME", Day: "2026-01-02", OldTarget: "2026-01-03", NewTarget: "2026-01-04", Reason: "Report"},
	}
	h := deadlineHistories(items)
	selected := append([]deadlineEvent{}, items[1:]...)
	for i := range selected {
		history := h[selected[i].RequestID]
		selected[i].History = &history
	}
	data := buildDeadlineTable(selected, "target_selesai")
	r := summarizePostponements(data)
	if r.Events != 3 || r.Instruments != 2 || r.RepeatedInstruments != 1 || len(r.Frequency) != 2 {
		t.Fatalf("shared order text merged items: %+v", r)
	}
	if data.Records[0].Groups["Pengunduran alat (riwayat tersimpan)"] != "3" {
		t.Fatal("year-filtered count replaced all-history context")
	}
	configureTableFilters(data, url.Values{"view": {"deadlines"}, "direction": {"postponed"}})
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, url.Values{"filters": {`{"Alasan":["Report"]}`}}); err != nil {
		t.Fatal(err)
	}
	filtered := summarizePostponements(data)
	if filtered.Events != 2 || filtered.Instruments != 2 || filtered.RepeatedInstruments != 0 || filtered.Frequency[0].Events != 1 || filtered.Frequency[0].Instruments != 2 {
		t.Fatalf("frequency ignored active reason filter: %+v", filtered)
	}
	if data.Records[0].Groups["Pengunduran alat (riwayat tersimpan)"] != "3" {
		t.Fatal("filter rewrote all-history context")
	}
}

func TestTargetDatesPreserveLiteralsAndDoNotComputeImpossibleDurations(t *testing.T) {
	for _, test := range []struct {
		old, next string
		days      any
		label     string
	}{
		{"2024-02-28", "2024-03-01", float64(2), "Dimundurkan"},
		{"2026-01-02", "2026-01-02", float64(0), "Tanggal tetap"},
		{"2026-01-03", "2026-01-02", float64(-1), "Dimajukan"},
		{"", "2026-01-02", nil, "Tanggal target belum lengkap"},
		{"0005-02-06", "2022-10-20", nil, "Tanggal target perlu diperiksa"},
		{"28 Januari", "2021-02-19", nil, "Tanggal target perlu diperiksa"},
	} {
		days, label := targetDifference(test.old, test.next)
		if days != test.days || label != test.label {
			t.Fatalf("%q → %q: %v %s", test.old, test.next, days, label)
		}
	}
	data := buildDeadlineTable([]deadlineEvent{{ID: "source", OldRaw: "04-03-2022", NewRaw: "2022-03-09", DayRaw: "2022-03-07", NewTarget: "2022-03-09", Day: "2022-03-07", Executors: "Assigned staff"}}, "target_selesai")
	row := data.Records[0]
	if row.Cells[6] != nil || row.Groups["Target Lama (literal sumber)"] != "04-03-2022" || !strings.Contains(row.Groups["Catatan hitung tanggal"], "tidak dihitung") || row.Groups["Pengubah target"] != "Belum tersedia pada sumber" {
		t.Fatal("raw literal lost, null became zero, or assigned staff became actor")
	}
	terima := buildDeadlineTable([]deadlineEvent{{ID: "receive", OldRaw: "wrong raw mapping"}}, "target_terima_alat")
	if _, present := terima.Records[0].Groups["Target Lama (literal sumber)"]; present {
		t.Fatal("finish-target context leaked into arrival-target view")
	}
	data.Chart = buildTableChart(data, "Bidang")
	data.Query = url.Values{"view": {"deadlines"}}
	configureTablePeriod(data, data.Query)
	book, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	notes, err := book.GetRows("Catatan data")
	if err != nil || len(notes) < 4 {
		t.Fatal("snapshot/grain notes missing from real workbook")
	}
	if bounds, err := book.GetSheetDimension("Catatan data"); err != nil || bounds != fmt.Sprintf("A1:B%d", len(notes)) {
		t.Fatalf("notes outside worksheet range %s: %v", bounds, err)
	}
	columns, exported := tableExportRows(data)
	literals := map[string]string{"Target Lama (literal sumber)": "04-03-2022", "Target Baru (literal sumber)": "2022-03-09", "Tanggal Perubahan (literal sumber)": "2022-03-07"}
	for i, col := range columns {
		if want, literal := literals[col.Label]; literal {
			cell, err := excelize.CoordinatesToCellName(i+1, 2)
			if err != nil {
				t.Fatal(err)
			}
			value, err := book.GetCellValue("Data", cell)
			if err != nil || col.Type != "text" || exported[0][i] != want || value != want {
				t.Fatalf("literal changed by XLSX date formatting: %s = %q, want %q (%v)", col.Label, value, want, err)
			}
		}
	}
}

func TestDelayedSnapshotPatternsAreNotInventedStageDurations(t *testing.T) {
	for _, test := range []struct {
		start, end, label string
		gap               any
	}{
		{"2026-01-01", "2026-01-05", "Pengukuran selesai paling lambat target; pengesahan sesudah target", float64(7)},
		{"2026-01-11", "2026-01-12", "Pengukuran mulai setelah target terakhir", float64(0)},
		{"2026-01-01", "2026-01-11", "Pengukuran selesai setelah target terakhir", float64(1)},
		{"2026-01-01", "", "Tanggal pengukuran belum lengkap", nil},
		{"2026-01-09", "2026-01-01", "Urutan / tanggal pengukuran perlu diperiksa", nil},
		{"2026-01-01", "2026-01-13", "Urutan / tanggal pengukuran perlu diperiksa", nil},
	} {
		label, gap := delayedMeasurementPattern(lateServiceRequest{Target: "2026-01-10", Authorized: "2026-01-12", MeasurementStart: test.start, MeasurementEnd: test.end})
		if label != test.label || gap != test.gap {
			t.Fatalf("%s → %s: %s %v", test.start, test.end, label, gap)
		}
	}
}
