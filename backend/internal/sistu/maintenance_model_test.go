package sistu

import (
	"net/http/httptest"
	"testing"
)

func TestMaintenanceSourcePrecisionAndCost(t *testing.T) {
	v := maintenanceData{Name: "Crane", Year: 2026, State: "PLANNED", CostKind: "ESTIMATE", Source: "Pemeliharaan SARPRAS!D7:E7"}
	if err := v.validate("MAINTENANCE"); err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	v.CostRupiah = &zero
	if err := v.validate("MAINTENANCE"); err != nil {
		t.Fatal("explicit zero must be retained", err)
	}
	negative := int64(-1)
	v.CostRupiah = &negative
	if err := v.validate("MAINTENANCE"); err == nil {
		t.Fatal("negative cost accepted")
	}
	v.CostRupiah = nil
	v.DueYear, v.Period = 2027, "Mei–Juni 2027"
	if err := v.validate("RECALIBRATION_PLAN"); err != nil {
		t.Fatal(err)
	}
	if v.DueAt != "" {
		t.Fatal("year/month period acquired a fabricated day")
	}
	v.DueAt = "2027-05-01"
	if err := v.validate("RECALIBRATION_PLAN"); err == nil {
		t.Fatal("exact date and year simultaneously accepted")
	}
}

func TestMaintenanceBusinessIdentitySurvivesSourceRowMove(t *testing.T) {
	a := maintenanceData{Name: "Load Cell", Year: 2026, Specification: "2 MN", Manufacturer: "GTM", Source: "Rekal_MRB!C12", State: "REPORTED", CostKind: "ESTIMATE"}
	b := a
	b.Source = "Rekal_MRB!C22"
	if maintenanceBusinessHash(a) != maintenanceBusinessHash(b) {
		t.Fatal("source coordinate changed business value")
	}
	if maintenanceSourceKey("RECALIBRATION_PLAN", "M", a) != maintenanceSourceKey("RECALIBRATION_PLAN", "M", b) {
		t.Fatal("row move changed identity")
	}
	b.Period = "Juni 2026"
	if maintenanceSourceKey("RECALIBRATION_PLAN", "M", a) != maintenanceSourceKey("RECALIBRATION_PLAN", "M", b) {
		t.Fatal("schedule correction became another identity")
	}
	if maintenanceBusinessHash(a) == maintenanceBusinessHash(b) {
		t.Fatal("schedule correction not detected")
	}
}

func TestMaintenanceCurrencyParsingDoesNotInventCash(t *testing.T) {
	for _, input := range []string{"", "-", "=108780000*2", "Belum diketahui", "Sertifikat terbit"} {
		if n := maintenanceRupiah(input); n != nil {
			t.Fatalf("ambiguous input %q became %d", input, *n)
		}
	}
	for _, input := range []string{"Rp. 12.338.760,-", "12338760", "12,338,760"} {
		n := maintenanceRupiah(input)
		if n == nil || *n != 12338760 {
			t.Fatalf("amount %q parsed as %v", input, n)
		}
	}
}

func TestMaintenanceMultiYearSelectionIsUnionNotPrefix(t *testing.T) {
	rows := []maintenanceRecord{{ID: "first", Data: maintenanceData{Year: 2024, State: "REPORTED"}}, {ID: "middle", Data: maintenanceData{Year: 2025, State: "REPORTED"}}, {ID: "last", Data: maintenanceData{Year: 2026, State: "REPORTED"}}}
	request := httptest.NewRequest("GET", "/api/sistu/maintenance?year=2024,2026", nil)
	filtered, err := maintenanceFilter(request, rows)
	if err != nil || len(filtered) != 2 || filtered[0].ID != "first" || filtered[1].ID != "last" {
		t.Fatal(filtered, err)
	}
	if _, err = maintenanceFilter(httptest.NewRequest("GET", "/api/sistu/maintenance?year=2026garbage", nil), rows); err == nil {
		t.Fatal("invalid year prefix accepted")
	}
}
