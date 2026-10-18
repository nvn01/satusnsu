package portal

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPostponementIndicationUsesOnlyStrictAdjacentMilestones(t *testing.T) {
	base := deadlineEvent{ReceivedLab: "2026-01-01", MeasurementStart: "2026-01-03", MeasurementEnd: "2026-01-05", ReportEnd: "2026-01-07", Verified: "2026-01-09", Approval: "2026-01-11", SourceAuthorized: "2026-01-13", Authorized: "2026-02-01"}
	for i, code := range []string{"waiting-measurement", "measurement", "report", "verification", "approval", "authorization"} {
		item := base
		item.Day = fmt.Sprintf("2026-01-%02d", 2+i*2)
		stage, dates := indicatePostponementStage(item)
		if stage.Code != code || !stage.Certain || len(dates) != 10 || !strings.Contains(stage.Evidence, item.Day) {
			t.Fatalf("wrong bounded evidence: %+v", stage)
		}
	}
	for _, scenario := range []struct{ day, verified, code string }{
		{"2026-01-09", "2026-01-09", "same-day"},
		{"2026-01-08", "", "insufficient"},
		{"2026-01-08", "2026-01-04", "date-order"},
		{"2025-12-31", "2026-01-09", "before-lab"},
		{"2026-01-14", "2026-01-09", "after-authorization"},
		{"", "2026-01-09", "insufficient"},
	} {
		item := base
		item.Day = scenario.day
		item.Verified = scenario.verified
		stage, _ := indicatePostponementStage(item)
		if stage.Code != scenario.code || stage.Certain {
			t.Fatalf("uncertainty was attributed: %+v", stage)
		}
	}
}

func directorFixture() *tableData {
	return buildDeadlineTable([]deadlineEvent{
		{ID: "1", RequestID: "a", Day: "2026-01-02", ReceivedLab: "2026-01-01", MeasurementStart: "2026-01-03", ExecutorPeople: []deadlinePerson{{"11", "Name A"}, {"11", "Name A variant"}, {"22", "Name A"}}},
		{ID: "2", RequestID: "a", Day: "2026-01-04", ExecutorPeople: []deadlinePerson{{"11", "Name A variant"}}},
		{ID: "3", RequestID: "b", ExecutorPeople: []deadlinePerson{{"", "Name A"}}},
	}, "target_selesai", true)
}

func TestIndividualMembershipUsesSourceIdentityAndKeepsSharedEventsUnique(t *testing.T) {
	data := directorFixture()
	review := summarizePostponements(data)
	if review.Events != 3 || review.Instruments != 2 || review.SharedEvents != 1 || review.PersonEventPairs != 3 || review.UnidentifiedEvents != 1 || len(review.Executors) != 2 || review.Executors[0].Events != 2 {
		t.Fatalf("wrong individual grain: %+v", review)
	}
	if data.Records[0].MultiGroups[postponementPersonGroup][0] != data.Records[1].MultiGroups[postponementPersonGroup][0] {
		t.Fatal("same ID with variant names changed export membership")
	}
	data.Chart = buildTableChart(data, postponementPersonGroup)
	q := eventQuery(url.Values{"group": {postponementPersonGroup}})
	configurePostponementChart(data, q)
	if configureTableChart(data, url.Values{"chartType": {"pie"}}) == nil || chartCanShowComposition(data.Chart) {
		t.Fatal("nonadditive people offered as a composition")
	}
	if !data.Chart.Overlapping || data.Chart.RequestOutcomes || len(data.Chart.Points) != 3 || data.Chart.Points[0].Value != 2 {
		t.Fatal("people were combined or a shared event was duplicated as a row")
	}
	data.Query = q
	book, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	value, err := book.CalcCellValue("Diagram", "B2")
	if err != nil || value != "2" {
		t.Fatalf("actual workbook membership did not recalculate per ID: %q %v", value, err)
	}
	if err := selectPostponementEvents(data, eventQuery(url.Values{"executorId": {"22"}, "stage": {"waiting-measurement"}})); err != nil || len(data.Records) != 1 || data.Records[0].ID != "deadline:1" {
		t.Fatalf("crossfilter duplicated/lost event: %v", err)
	}
}

func TestDirectorSelectionValidationAndLegacyScope(t *testing.T) {
	for _, q := range []url.Values{
		eventQuery(url.Values{"executorId": {"11"}, "eventSort": {"invalid"}}),
		eventQuery(url.Values{"executorId": {"Name A"}}),
		eventQuery(url.Values{"stage": {"director-is-cause"}}),
		{"view": {"services"}, "executorId": {"11"}},
	} {
		data := directorFixture()
		if selectPostponementEvents(data, q) == nil || len(data.Records) != 3 {
			t.Fatal("invalid request changed event set")
		}
	}
	for _, kind := range []string{"target_selesai", "target_terima_alat"} {
		data := buildDeadlineTable([]deadlineEvent{{ID: "a"}}, kind)
		if containsTableLabel(data.Groups, postponementPersonGroup) || data.Records[0].Postponement != nil {
			t.Fatal("legacy all-change/receipt view changed semantics")
		}
	}
	r := httptest.NewRequest("GET", "/api/table-view?view=deadlines&direction=postponed&executorId=11&stage=verification&exportScope=all", nil)
	prepared, _, err := prepareTableRequest(httptest.NewRecorder(), r, false)
	if err != nil || prepared.URL.Query().Get("executorId") != "" || prepared.URL.Query().Get("stage") != "" {
		t.Fatal("all export retained hidden individual/stage filter")
	}
}
