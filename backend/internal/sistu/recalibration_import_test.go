package sistu

import (
	"os"
	"strings"
	"testing"
)

func TestRecalibrationImportKeepsPrecisionAndLabBoundary(t *testing.T) {
	sheets := []maintenanceSourceSheet{{Name: "Rekal_MRB", Rows: [][]string{
		{"TA 2026"},
		{"1", "M", "Load Cell", "GTM", "2 MN", "Standard", "Mei-Juni 2026", "Selesai", "KRISS", "KRW", "1000", "Rp. 25.000.000,-"},
		{"2", "P", "Laser", "Keysight", "", "", "2026", "", "NMIT"},
	}, Years: map[int]int{}}}
	labs := []Lab{{ID: "00000000-0000-0000-0000-000000000001", Code: "SNSU-MASSA", Name: "Massa", CanEdit: true}}
	items, excluded := maintenanceParseSheets(sheets, "RECALIBRATION_PLAN", "source.xlsx", labs)
	if len(items) != 1 || excluded != 1 {
		t.Fatal(len(items), excluded)
	}
	v := items[0].Data
	if v.DueAt != "" || v.DueYear != 2026 || v.Period != "Mei-Juni 2026" || v.AssetID != "" || v.State != "REPORTED" || v.CostKind != "UNKNOWN" || v.CostRupiah == nil || *v.CostRupiah != 25000000 {
		t.Fatalf("source semantics lost: %#v", v)
	}
}

func TestRecalibrationMonitoringWorkbookFixture(t *testing.T) {
	path := os.Getenv("AKIP_TEST_SOURCE_WORKBOOK")
	if path == "" {
		t.Skip("real source workbook supplied only in isolated Oracle checks")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	book, err := openMaintenanceWorkbook(content)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	sheets, err := maintenanceSheets(book)
	if err != nil {
		t.Fatal(err)
	}
	labs := []Lab{}
	for _, code := range []string{"SNSU-MASSA", "SNSU-PANJANG", "SNSU-AKUSTIK-VIBRASI", "SNSU-RADIASI-PENGION", "SNSU-KELISTRIKAN", "SNSU-FOTOMETRI-RADIOMETRI", "SNSU-WAKTU-FREKUENSI", "SNSU-SUHU"} {
		labs = append(labs, Lab{ID: code, Code: code, CanEdit: true})
	}
	items, excluded := maintenanceParseSheets(sheets, "RECALIBRATION_PLAN", "source.xlsx", labs)
	if len(items) != 32 || excluded != 0 {
		t.Fatalf("expected 32 instrument rows, not source headers: rows=%d excluded=%d", len(items), excluded)
	}
	mass, unknown := 0, 0
	for _, item := range items {
		if item.LaboratoryID == "SNSU-MASSA" {
			mass++
		}
		if item.Data.Year == 0 {
			unknown++
		}
		if item.Sheet == "Rekal_TK" && item.Row == 24 && (item.Data.Year != 2026 || item.Data.DueYear != 0 || item.Data.DueAt != "") {
			t.Fatal("unscheduled AC Power Meter lost planning year or acquired a due date", item)
		}
		if item.Data.AssetID != "" || item.Data.State != "REPORTED" || item.Data.CostKind != "UNKNOWN" || item.Data.DueAt != "" {
			t.Fatal("import invented asset, approval, cost basis or full date", item)
		}
	}
	if mass != 7 || unknown != 2 {
		t.Fatalf("source population changed: Massa=%d unknown-year=%d", mass, unknown)
	}
}

func TestMaintenanceKnownSourceLocationsDoNotLoseCurrentYearRows(t *testing.T) {
	for label, code := range map[string]string{
		"Massa, Serpong": "SNSU-MASSA", "Panjang, Serpong": "SNSU-PANJANG", "Panjang 430": "SNSU-PANJANG",
		"Akustik Vibrasi, Serpong": "SNSU-AKUSTIK-VIBRASI", "Radiasi Pengion, Mampang": "SNSU-RADIASI-PENGION",
	} {
		if got := maintenanceLabKey(label); got != code {
			t.Fatalf("known source label %q mapped to %q", label, got)
		}
	}
	if maintenanceLabKey("Massa, lab lain") != "" || maintenanceLabKey("Panjang laboratory unknown") != "" {
		t.Fatal("unknown source lab suffix widened access")
	}
	labs := []Lab{{ID: "00000000-0000-0000-0000-000000000001", Code: "SNSU-MASSA", CanEdit: true}}
	sheets := []maintenanceSourceSheet{{Name: "Pemeliharaan SARPRAS", Rows: [][]string{
		{"", "2026"}, {"", "5", "Massa, Serpong", "Perbaikan kompresor", "86891050", "Pekan depan", "Catatan sumber"},
		{"", "3", "Panjang, Serpong", "Perbaikan alat", "0"},
	}}}
	items, excluded := maintenanceParseSheets(sheets, "MAINTENANCE", "source.xlsx", labs)
	if len(items) != 1 || excluded != 1 || items[0].Data.Year != 2026 || items[0].Data.CostRupiah == nil || *items[0].Data.CostRupiah != 86891050 || !strings.Contains(items[0].Data.Notes, "Catatan tambahan: Catatan sumber") {
		t.Fatal("source location, monetary value or original note lost", items, excluded)
	}
}

func TestMaintenanceStoredNumericCellsKeepDecimalRepresentation(t *testing.T) {
	row, err := maintenanceStoredRow([]byte(`{"B":5,"C":"Massa, Serpong","D":"Perbaikan kompresor","E":86891050,"F":"Rencana"}`))
	if err != nil || maintenanceCell(row, 4) != "86891050" {
		t.Fatal("stored amount became scientific notation", row, err)
	}
	if _, err = maintenanceStoredRow([]byte(`{"E":`)); err == nil {
		t.Fatal("invalid source JSON accepted")
	}
}

func TestRecalibrationPlanningSectionAndUnconfirmedAmounts(t *testing.T) {
	rows := [][]string{{"PERENCANAAN REKAL 2026"},
		{"No", "Lab", "Standard", "Manufacturer", "Specification", "Tujuan", "Jadwal", "Status", "NMI", "Currency", "Fee", "IDR", "Ekspedisi", "Realisasi"},
		{"4", "Kelistrikan", "AC Power Meter", "", "", "", "", "", "NMIA", "", "", "20000000", "", "Sertifikat terbit"},
	}
	labs := []Lab{{ID: "00000000-0000-0000-0000-000000000001", Code: "SNSU-KELISTRIKAN", CanEdit: true}}
	items, excluded := maintenanceParseSheets([]maintenanceSourceSheet{{Name: "Rekal_TK", Rows: rows}}, "RECALIBRATION_PLAN", "source.xlsx", labs)
	if len(items) != 1 || excluded != 0 {
		t.Fatal("header interpreted as calibration", items, excluded)
	}
	v := items[0].Data
	if v.Year != 2026 || v.DueYear != 0 || v.DueAt != "" || v.Period != "" || v.CostKind != "UNKNOWN" || !strings.Contains(v.Notes, "Sertifikat terbit") {
		t.Fatal("planning year, due-date precision or cost evidence lost", v)
	}
	rows[1][11] = "Estimasi biaya IDR"
	items, _ = maintenanceParseSheets([]maintenanceSourceSheet{{Name: "Rekal_TK", Rows: rows}}, "RECALIBRATION_PLAN", "source.xlsx", labs)
	if items[0].Data.CostKind != "ESTIMATE" {
		t.Fatal("explicit estimate heading ignored")
	}
}
func TestMaintenanceSourceDuplicateIsConflict(t *testing.T) {
	row := []string{"", "1", "Massa dan Turunannya", "Crane", "0", "Selesai"}
	sheets := []maintenanceSourceSheet{{Name: "Pemeliharaan SARPRAS", Rows: [][]string{{"", "2026"}, row, row}}}
	labs := []Lab{{ID: "00000000-0000-0000-0000-000000000001", Code: "SNSU-MASSA", CanEdit: true}}
	items, _ := maintenanceParseSheets(sheets, "MAINTENANCE", "source.xlsx", labs)
	if len(items) != 2 || items[0].Status != "CONFLICT" || items[1].Status != "CONFLICT" {
		t.Fatal(items)
	}
}
