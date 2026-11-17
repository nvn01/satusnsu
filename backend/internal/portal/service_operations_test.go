package portal

import "testing"

func TestOperationsCountsUniqueRequestsAndRetainsBlankNumbers(t *testing.T) {
	data := buildServiceRequestTable([]explorationRequest{
		{ID: "known", Field: "massa", Kind: "kalibrasi", Year: 2026, Order: "SAME", CurrentSnapshot: true},
		{ID: "new", Field: "massa", Kind: "kalibrasi", Year: 2026, CurrentSnapshot: true},
		{ID: "history", Field: "massa", Kind: "kalibrasi", Year: 2026, Order: "SAME"},
	}, "2026-11-06", "requests", "Massa")
	review := summarizeServiceOperations(data)
	if review.Orders != 3 || review.CurrentSnapshot != 2 || review.HistoricalOnly != 1 || review.WithoutOrderNumber != 1 {
		t.Fatal("source coverage/unnumbered identities must not be lost or counted as order numbers", review)
	}
	filterTable(data, "SAME", "", "")
	review = summarizeServiceOperations(data)
	if review.Orders != 2 || review.CurrentSnapshot != 1 || review.HistoricalOnly != 1 {
		t.Fatal("summary must follow the table's filtered population", review)
	}
}

func TestOperationMonthsUseStageDatesAcrossRegistrationYears(t *testing.T) {
	items := []explorationRequest{
		{ID: "old-registration", Kind: "kalibrasi", Field: "massa", Registered: "2025-12-01", Supervised: "2026-01-02"},
		{ID: "later-stage", Kind: "kalibrasi", Field: "massa", Registered: "2026-12-01", Supervised: "2027-01-02"},
		{ID: "blank", Kind: "kalibrasi", Field: "massa", Registered: "2026-02-01"},
		{ID: "invalid", Kind: "kalibrasi", Field: "massa", Supervised: "2026-02-31"},
	}
	data := buildServiceOperationTable(items, 2026, "supervision")
	if len(data.Records) != 1 || data.Records[0].Groups["ID Permohonan"] != "old-registration" || data.Records[0].Date != "2026-01-02" {
		t.Fatal("stage year was confused with registration year or empty dates counted as activity", data.Records)
	}
}
