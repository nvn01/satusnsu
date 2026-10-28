package sistu

import "testing"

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
	if v.DueAt != "" || v.DueYear != 2026 || v.Period != "Mei-Juni 2026" || v.AssetID != "" || v.State != "REPORTED" || v.CostKind != "ESTIMATE" || v.CostRupiah == nil || *v.CostRupiah != 25000000 {
		t.Fatalf("source semantics lost: %#v", v)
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
