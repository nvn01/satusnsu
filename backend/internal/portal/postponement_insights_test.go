package portal

import (
	"fmt"
	"net/url"
	"testing"
)

func TestPostponementInsightsUseOriginalPositiveDaysAndEveryBinBoundary(t *testing.T) {
	data := buildDeadlineTable(nil, "target_selesai", true)
	for i, days := range []any{1, 7, 8, 14, 15, 30, 31, 60, 61, 90, 91, 97, nil, "unreadable", 0, -2} {
		row := tableRow{ID: fmt.Sprint(i), Cells: make([]any, 7), Groups: map[string]string{"ID Permohonan": fmt.Sprint(i)}}
		row.Cells[6] = days
		data.Records = append(data.Records, row)
	}
	review := summarizePostponements(data)
	if review.ExtensionEvents != 12 || review.MedianExtensionDays == nil || *review.MedianExtensionDays != 30.5 || review.UndatedEvents != 16 || len(review.Monthly) != 0 {
		t.Fatalf("missing/invalid/nonpositive values contaminated median: %+v", review)
	}
	for _, bin := range review.ExtensionBins {
		if bin.Events != 2 {
			t.Fatalf("wrong boundary in %+v", review.ExtensionBins)
		}
	}
}

func TestPostponementInsightsKeepObservedTimeSpacingAndPartialMonth(t *testing.T) {
	data := buildDeadlineTable([]deadlineEvent{
		{ID: "1", RequestID: "a", Day: "2025-12-31", OldTarget: "2025-12-01", NewTarget: "2025-12-08"},
		{ID: "2", RequestID: "a", Day: "2026-02-15", OldTarget: "2026-02-01", NewTarget: "2026-02-10"},
		{ID: "3", RequestID: "b", Day: "not-a-date", OldTarget: "literal", NewTarget: "2026-02-10"},
	}, "target_selesai", true)
	review := summarizePostponements(data)
	if review.FirstDate != "2025-12-31" || review.LastDate != "2026-02-15" || !review.LastMonthPartial || review.UndatedEvents != 1 || len(review.Monthly) != 3 || review.Monthly[1].Month != "2026-01" || review.Monthly[1].Events != 0 || review.Monthly[2].Events != 1 || *review.MedianExtensionDays != 8 {
		t.Fatalf("wrong observed range or calendar spacing: %+v", review)
	}
	data.Records = data.Records[:1]
	review = summarizePostponements(data)
	if review.LastMonthPartial || len(review.Monthly) != 1 || *review.MedianExtensionDays != 7 {
		t.Fatal("month end flagged partial or single-event median lost")
	}
}

func TestPostponementInsightsFollowFilteredCohortAndEmptyMedianIsNull(t *testing.T) {
	data := buildDeadlineTable([]deadlineEvent{
		{ID: "1", RequestID: "a", Day: "2026-01-02", OldTarget: "2026-01-01", NewTarget: "2026-01-08", ExecutorPeople: []deadlinePerson{{"11", "A"}}},
		{ID: "2", RequestID: "a", Day: "2026-02-02", OldTarget: "2026-02-01", NewTarget: "2026-02-16", ExecutorPeople: []deadlinePerson{{"11", "A"}}},
		{ID: "3", RequestID: "b", Day: "2026-02-03", OldTarget: "2026-02-01", NewTarget: "2026-03-05", ExecutorPeople: []deadlinePerson{{"22", "B"}}},
	}, "target_selesai", true)
	if err := selectPostponementEvents(data, eventQuery(url.Values{"executorId": {"11"}})); err != nil {
		t.Fatal(err)
	}
	review := summarizePostponements(data)
	if review.Events != 2 || review.Instruments != 1 || review.RepeatedInstruments != 1 || review.Monthly[1].Events != 1 || review.ExtensionEvents != 2 || *review.MedianExtensionDays != 11 {
		t.Fatalf("aggregates mixed a different cohort: %+v", review)
	}
	if err := selectPostponementEvents(data, eventQuery(url.Values{"executorId": {"99"}})); err != nil {
		t.Fatal(err)
	}
	review = summarizePostponements(data)
	if review.MedianExtensionDays != nil || review.ExtensionEvents != 0 || len(review.Monthly) != 0 || review.FirstDate != "" || review.LastDate != "" || review.LastMonthPartial {
		t.Fatalf("empty cohort retained a stale finding: %+v", review)
	}
}
