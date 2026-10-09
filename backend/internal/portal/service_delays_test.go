package portal

import "testing"

func TestDelayedServicesCountOnlyLateRequestsWithoutInventingSubscopes(t *testing.T) {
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
	for _, row := range data.Records {
		if row.Groups["Sublingkup / laboratorium"] != "" || row.Groups["Sublingkup"] != "" {
			t.Fatal("catalogue text was turned into an unsupported source sub-scope")
		}
	}
	if data.Records[0].Groups["Layanan Katalog"] != "Torque tester" || data.Records[0].Cells[6] != float64(7) || data.Records[1].Groups["Lama Keterlambatan"] != "31–90 hari" {
		t.Fatal("wrong late-day calculation or boundary")
	}
}
