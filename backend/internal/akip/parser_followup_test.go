package akip

import (
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"
)

func supportingFixture(t *testing.T, sheet string, rows map[int]map[string]any) *excelize.File {
	t.Helper()
	f := excelize.NewFile()
	t.Cleanup(func() { _ = f.Close() })
	if _, err := f.NewSheet(sheet); err != nil {
		t.Fatal(err)
	}
	for row, values := range rows {
		for col, value := range values {
			cell := col + strconv.Itoa(row)
			if err := f.SetCellValue(sheet, cell, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	return f
}

func TestSupportingHeadersAreNotBusinessRecords(t *testing.T) {
	for _, tc := range []struct {
		sheet string
		rows  map[int]map[string]any
		want  int
	}{
		{"Rekal_MRB", map[int]map[string]any{7: {"B": "REKALIBRASI PERALATAN STANDAR", "C": "REKALIBRASI PERALATAN STANDAR"}, 9: {"A": 1, "B": "M", "C": "Load Cell", "G": "2025"}}, 1},
		{"Rekal_TK", map[int]map[string]any{8: {"A": "No", "B": "Lab", "C": "Alat"}, 9: {"A": 1, "B": "Kelistrikan", "C": "LCR Meter", "G": "2025"}, 20: {"A": "No", "B": "Lab", "C": "Alat"}}, 1},
		{"PNBP Biologi", map[int]map[string]any{8: {"A": "No", "D": "No Order", "E": "Jenis UP"}, 9: {"A": "No", "D": "No Order", "E": "Jenis UP"}}, 0},
	} {
		t.Run(tc.sheet, func(t *testing.T) {
			f := supportingFixture(t, tc.sheet, tc.rows)
			if got := parseSupporting(f, tc.sheet, 2026, "2026-10"); len(got) != tc.want {
				t.Fatalf("got %d records, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}

func TestNarasumberOccurrencesKeepLiteralDateRanges(t *testing.T) {
	f := supportingFixture(t, "Narsum_Capaian di Luar PK_TK", map[int]map[string]any{
		5: {"B": "Narasumber", "C": "Suhu", "D": "Peserta A", "E": "Pelatihan pengukuran", "F": "Penyelenggara", "G": "2–3 Juni 2026"},
		6: {"B": "Narasumber", "C": "Suhu", "D": "Peserta A", "E": "Pelatihan pengukuran", "F": "Penyelenggara", "G": "9–10 Juni 2026"},
	})
	rows := parseSupporting(f, "Narsum_Capaian di Luar PK_TK", 2026, "2026-10")
	if len(rows) != 2 || rows[0].Key == rows[1].Key {
		t.Fatalf("distinct source date ranges collided: %+v", rows)
	}
	if rows[0].After.StartDate != "" || rows[1].After.StartDate != "" {
		t.Fatal("partial date range became an invented day")
	}
}

func TestEventOccurrencesKeepDateAndLocation(t *testing.T) {
	f := supportingFixture(t, "Kegiatan MRB", map[int]map[string]any{
		5: {"B": "Juni", "C": "9–11 Juni 2026", "F": "Workshop metrologi", "G": "NIMT", "H": "PIC A"},
		6: {"B": "Juni", "C": "9–10 Juni 2026", "F": "Workshop metrologi", "G": "Virtual", "H": "PIC A"},
	})
	rows := parseSupporting(f, "Kegiatan MRB", 2026, "2026-10")
	if len(rows) != 2 || rows[0].Key == rows[1].Key {
		t.Fatalf("different workshop occurrences collided: %+v", rows)
	}
}

func TestCooperationImplementationUsesSourceMeetingDates(t *testing.T) {
	f := supportingFixture(t, "Kerja sama_MRB", map[int]map[string]any{
		4: {"A": "IMPLEMENTASI KERJA SAMA"},
		5: {"B": "Tanggal", "C": "Kegiatan", "D": "Detail"},
		6: {"B": "2025-06-13", "C": "Rapat koordinasi", "D": "Pertemuan pertama"},
		7: {"B": "2025-06-20", "C": "Rapat koordinasi", "D": "Pertemuan kedua"},
	})
	rows := parseSupporting(f, "Kerja sama_MRB", 2026, "2026-10")
	if len(rows) != 2 || rows[0].Key == rows[1].Key || rows[0].Year != 2025 || rows[0].Period != "2025-06" {
		t.Fatalf("meeting dates lost: %+v", rows)
	}
}

func TestInternationalParticipationAndOrganizationRemainDifferentEvidence(t *testing.T) {
	f := supportingFixture(t, "OI_MRB", map[int]map[string]any{
		4:  {"A": "PARTISIPASI KEGIATAN"},
		5:  {"A": "No", "B": "Tanggal", "C": "Kegiatan", "D": "Nama peserta", "E": "Kontribusi"},
		6:  {"A": 1, "B": "2026-06-13", "C": "Working group", "D": "Peserta A", "E": "Anggota"},
		8:  {"A": "PENYELENGGARA KEGIATAN"},
		9:  {"A": "No", "B": "Tanggal", "C": "Kegiatan", "D": "Status", "E": "PIC"},
		10: {"A": 1, "B": "2026-06-13", "C": "Working group", "D": "Selesai", "E": "PIC A"},
	})
	rows := parseSupporting(f, "OI_MRB", 2026, "2026-10")
	if len(rows) != 2 || rows[0].Key == rows[1].Key {
		t.Fatalf("participation and organization collided: %+v", rows)
	}
}

func TestUndatedSupportingRecordDoesNotAcquireImportMonth(t *testing.T) {
	f := supportingFixture(t, "Panduan_MRB", map[int]map[string]any{5: {"B": "Massa", "C": "Panduan pengukuran"}})
	rows := parseSupporting(f, "Panduan_MRB", 2026, "2026-10")
	if len(rows) != 1 || rows[0].Period != "" {
		t.Fatalf("undated source received import month: %+v", rows)
	}
}
