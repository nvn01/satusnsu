package portal

import "testing"

func TestBacklogV2KeepsUnnumberedAndInvalidDates(t *testing.T) {
	source := &serviceBacklogSource{PublicationID: "published", DeclaredCutoff: "2026-11-06", ObservedLatest: "2026-11-09"}
	orders := []serviceBacklogOrder{
		{id: "1", code: "3", registered: "2026-10-07"},
		{id: "2", code: "10", registered: "2026-10-06", number: "CI-2", hasProcess: true},
		{id: "3", code: "13", registered: "2026-11-06", number: "CI-3", hasProcess: true},
		{id: "4", code: "16", registered: "2026-10-30", number: "CI-4", hasProcess: true, signed: "2026-11-05"},
		{id: "5", code: "8", registered: "2026-02-31"},
	}
	data := buildServiceBacklogTable(orders, source, 2026, "", "")
	review := data.ServiceBacklogReview
	if len(data.Records) != 4 || review.WithoutOrderNumber != 1 || review.WithoutDeliveryDate != 1 ||
		review.Source.AgeReference != "2026-11-06" || review.Source.UndatedMassa != 1 {
		t.Fatal("backlog population or date quality did not follow the source", review)
	}
	if bins := review.Age["process"]; bins[0].Count != 1 || bins[1].Count != 1 {
		t.Fatal("30 and 31 days must fall in adjacent age groups", bins)
	}
	combined := buildServiceBacklogTable(orders, source, 0, "", "process-signed")
	if len(combined.Records) != 4 || combined.Records[3].Cells[6] != nil ||
		combined.Records[3].Groups[backlogAgeGroup] != backlogUnknownAge {
		t.Fatal("all-year scope must retain invalid registration evidence with unknown age", combined.Records)
	}
	filterTable(combined, "CI-2", "", "")
	filtered := summarizeServiceBacklog(combined)
	if filtered.Orders != 1 || filtered.Groups[backlogProcess] != 1 || filtered.Age["process"][1].Count != 1 {
		t.Fatal("summary did not follow the filtered record cohort", filtered)
	}
}
