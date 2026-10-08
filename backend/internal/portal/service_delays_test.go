package portal

import "testing"

func TestDelayedServicesCountOnlyLateRequestsWithSupportedSubscopes(t *testing.T) {
	data := buildDelayedServiceTable([]lateServiceRequest{
		{ID: "a", Order: "O1", Field: "massa", Catalogue: "Torque tester", Target: "2026-01-01", Authorized: "2026-01-08"},
		{ID: "b", Order: "O1", Field: "massa", Catalogue: "Load Cell", Target: "2026-01-01", Authorized: "2026-02-01"},
		{ID: "c", Field: "panjang", Catalogue: "Torque tester", Target: "2026-01-01", Authorized: "2026-01-02"},
		{ID: "same-day", Field: "massa", Target: "2026-01-01", Authorized: "2026-01-01"},
		{ID: "early", Field: "massa", Target: "2026-01-02", Authorized: "2026-01-01"},
		{ID: "missing", Field: "massa", Authorized: "2026-01-01"},
	})
	if len(data.Records) != 3 {
		t.Fatalf("not restricted to delayed tools: %d", len(data.Records))
	}
	if data.Records[0].Groups["Sublingkup / laboratorium"] != "Massa · Torsi" || data.Records[1].Groups["Sublingkup / laboratorium"] != "Massa · Gaya" {
		t.Fatal("validated Massa subscopes were lost")
	}
	if data.Records[2].Groups["Sublingkup / laboratorium"] != "Panjang · Belum dirinci" {
		t.Fatal("Massa classification leaked into another laboratory")
	}
	if data.Records[0].Cells[7] != float64(7) || data.Records[1].Groups["Lama Keterlambatan"] != "31–90 hari" {
		t.Fatal("wrong late-day calculation or boundary")
	}
}
