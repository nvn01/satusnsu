package portal

import (
	"net/url"
	"testing"
)

func scoreFixture(id, first string) surveyResponse {
	item := surveyResponse{ID: id, SourceID: id, Order: "E-26-01-" + id, Field: "massa", Date: "2026-01-02", Year: "2026"}
	for i := range item.Answers {
		item.Answers[i] = "4"
	}
	item.Answers[0] = first
	return item
}

func TestQuestionScoresRetainDistributionsAndExcludeMissingAndInvalidAnswers(t *testing.T) {
	data := buildSurveyFormTable([]surveyResponse{scoreFixture("1", "4"), scoreFixture("2", "2"), scoreFixture("3", "8"), scoreFixture("4", "")}, "scores", "MRB", "p19")
	data.Chart = buildTableChart(data, "Pertanyaan")
	configureSurveyChart(data, "scores")
	if len(data.Records) != 76 || len(data.Chart.Scores) != 19 {
		t.Fatal("forming answers or questions lost")
	}
	first := data.Chart.Scores[0]
	if first.Question != "P1" || first.Valid != 2 || first.Missing != 1 || first.Invalid != 1 || first.Mean == nil || *first.Mean != 3 || first.Counts != [4]int{0, 1, 0, 1} {
		t.Fatalf("wrong P1: %+v", first)
	}
	if data.Chart.Scores[9].Question != "P10" || data.Chart.Scores[18].Question != "P19" {
		t.Fatal("question order is lexical")
	}
	metrics := tableInsightMetrics(data, url.Values{"view": {"survey"}, "metric": {"scores"}, "form": {"p19"}})
	values := map[string]float64{}
	for _, m := range metrics {
		values[m.Label] = m.Value
	}
	if values["Isian survei"] != 4 || values["Jawaban valid 1–4"] != 74 || values["Jawaban kosong"] != 1 || values["Jawaban di luar skala"] != 1 {
		t.Fatalf("wrong coverage: %+v", metrics)
	}
	configureTableMeaning(data, url.Values{"view": {"survey"}, "metric": {"scores"}})
	if data.Chart.ValueLabel != "Rata-rata skor (1–4)" {
		t.Fatal("means mislabeled as counts")
	}
}

func TestQuestionScoreFiltersRecomputeFromFormingRowsWithoutMixingForms(t *testing.T) {
	long := scoreFixture("1", "2")
	short := scoreFixture("2", "4")
	for i := 10; i < 19; i++ {
		short.Answers[i] = ""
	}
	data := buildSurveyFormTable([]surveyResponse{long, short}, "scores", "MRB", "p10")
	if len(data.Records) != 10 {
		t.Fatal("form versions mixed")
	}
	// Selecting one question through the table filter must not leave other
	// questions' stale averages or invent absent questions as score zero.
	selected := []tableRow{}
	for _, row := range data.Records {
		if row.Groups["Pertanyaan"] == "P1" {
			selected = append(selected, row)
		}
	}
	data.Records = selected
	configureSurveyScores(data)
	if len(data.Chart.Scores) != 1 || data.Chart.Scores[0].Mean == nil || *data.Chart.Scores[0].Mean != 4 {
		t.Fatal("score ignored filtered answers")
	}
	data = buildSurveyFormTable([]surveyResponse{scoreFixture("3", "")}, "scores", "MRB", "p19")
	configureSurveyScores(data)
	if data.Chart.Scores[0].Mean != nil || !data.Chart.Points[0].Missing {
		t.Fatal("unavailable score became zero")
	}
}

func TestLikertChartRejectsIncompatibleSourceOrGrouping(t *testing.T) {
	data := &tableData{Chart: tableChart{Group: "Bidang"}}
	if configureTableChart(data, url.Values{"chartType": {"likert"}, "view": {"survey"}, "metric": {"scores"}}) == nil {
		t.Fatal("wrong grouping accepted")
	}
	data.Chart.Group = "Pertanyaan"
	if err := configureTableChart(data, url.Values{"chartType": {"likert"}, "view": {"survey"}, "metric": {"scores"}}); err != nil {
		t.Fatal(err)
	}
}
