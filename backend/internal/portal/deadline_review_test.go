package portal

import "testing"

func TestDeadlineReviewKeepsOriginalReasonAndLinkedActorContext(t *testing.T) {
	items := []deadlineEvent{
		{ID: "1", Reason: ".", OldTarget: "2026-01-10", NewTarget: "2026-01-15", Day: "2026-01-11", MeasurementStart: "2026-01-12", MeasurementEnd: "2026-01-13", Executors: "A, B"},
		{ID: "2", Reason: "Proses kalibrasi", OldTarget: "2026-01-10", NewTarget: "2026-01-20", MeasurementStart: "2026-01-08", MeasurementEnd: "2026-01-12"},
		{ID: "3", Reason: "Pelaksana ada penugasan lain dari pimpinan", OldTarget: "2026-01-10", NewTarget: "2026-01-20", MeasurementStart: "2026-01-08", MeasurementEnd: "2026-01-09"},
	}
	data := buildDeadlineTable(items, "target_selesai")
	if len(data.Records) != 3 || data.Records[0].Cells[8] != "." || data.Records[0].Cells[16] != "A, B" {
		t.Fatal("source reason changed or multi-actor event multiplied")
	}
	if data.Records[0].Groups["Kelengkapan Alasan"] != "Alasan belum rinci" || data.Records[0].Groups["Waktu Perubahan"] != "Sesudah target lama" || data.Records[0].Groups["Pengukuran vs Target Lama"] != "Mulai setelah target lama" {
		t.Fatal("wrong review context")
	}
	if data.Records[1].Groups["Kelengkapan Alasan"] != "Alasan terisi" || data.Records[1].Groups["Pengukuran vs Target Lama"] != "Selesai setelah target lama" {
		t.Fatal("wrong measurement context")
	}
	if data.Records[2].Groups["Alasan sumber"] != items[2].Reason || data.Records[2].Groups["Pengukuran vs Target Lama"] != "Selesai paling lambat target lama" {
		t.Fatal("literal source reason changed or date context lost")
	}
}

func TestDeadlineReviewDoesNotTreatIncompleteOrImpossibleDatesAsEvidence(t *testing.T) {
	for _, item := range []deadlineEvent{{OldTarget: "2026-01-10"}, {OldTarget: "0002-01-10", MeasurementStart: "2026-01-01", MeasurementEnd: "2026-01-02"}, {OldTarget: "2026-01-10", MeasurementStart: "2026-01-09", MeasurementEnd: "2026-01-08"}} {
		got := deadlineMeasurementContext(item)
		if got != "Tanggal pengukuran belum lengkap" && got != "Tanggal target perlu diperiksa" && got != "Urutan tanggal pengukuran perlu diperiksa" {
			t.Fatalf("invalid dates implied lateness: %s", got)
		}
	}
	if deadlineReasonQuality("Cuti bersama") != "Alasan terisi" {
		t.Fatal("short concrete reason marked vague merely by length")
	}
	if deadlineReasonQuality("null") != "Alasan belum rinci" {
		t.Fatal("placeholder counted as a concrete reason")
	}
}
