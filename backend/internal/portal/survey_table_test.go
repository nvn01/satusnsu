package portal

import (
	"encoding/csv"
	"net/url"
	"strings"
	"testing"
)

func TestSurveyLinksRequireRegistrationAndOrderBeforeDirectorateScope(t *testing.T) {
	requests := []surveyRequest{
		{Registration: "6158", Order: "E-22-11-090", Field: "massa", Directorate: "SNSU_MRB"},
		{Registration: "6159", Order: "E-22-11-090", Field: "suhu", Directorate: "SNSU_TK"},
		{Registration: "20", Order: "E-26-01-002", Field: "massa", Directorate: "SNSU_MRB"},
		{Registration: "20", Order: "E-26-01-002", Field: "suhu", Directorate: "SNSU_TK"},
	}
	raw := []surveyResponse{
		{SourceID: "1", OrderRef: "6158 E-22-11-090"},
		{SourceID: "2", OrderRef: "6159 E-22-11-090"},
		{SourceID: "3", OrderRef: "6236 E-22-11-090"}, // primary request id is not attr_urut
		{SourceID: "4", OrderRef: "6158 E-22-11-091"},
		{SourceID: "5", OrderRef: "6158 E-22-11-090 / E-22-11-091"},
		{SourceID: "6", OrderRef: "20 E-26-01-002"}, // ambiguous across directorates
		{SourceID: "7", OrderRef: "6158 E-22-11-090"},
		{SourceID: "7", OrderRef: "6158 E-22-11-090"}, // duplicated survey identity
	}
	for scope, want := range map[string]int{"": 2, "SNSU_MRB": 1, "SNSU_TK": 1} {
		got := linkSurveyResponses(raw, requests, scope)
		if len(got) != want {
			t.Fatalf("%s: unsafe survey attribution: %+v", scope, got)
		}
		for _, item := range got {
			if scope != "" && item.Directorate != scope {
				t.Fatalf("survey crossed authorized scope: %+v", item)
			}
		}
	}
}

func TestSurveyAnswersRetainGrainMissingAndUnexpectedValues(t *testing.T) {
	items := []surveyResponse{
		{ID: "a", SourceID: "100", Order: "E-26-01-001", Registration: "500", Field: "massa", Date: "2026-01-02", Year: "2026", Answers: [19]string{"4", "3", "2", "1", "", "8", "4", "3", "4", "2", "8"}},
		{ID: "b", SourceID: "101", Order: "E-26-01-001", Registration: "501", Field: "panjang", Date: "2026-01-03", Year: "2026", Answers: [19]string{"4", "4", "4", "4", "4", "4", "4", "4", "4"}},
	}
	responses := buildSurveyTable(items, "responses", "MRB")
	if len(responses.Records) != 2 || len(responses.Columns) != 25 || responses.Records[0].Groups["P11"] != "8" {
		t.Fatal("respondent table lost original P1-P19 values")
	}
	answers := buildSurveyTable(items, "answers", "MRB")
	q := url.Values{"view": {"survey"}, "metric": {"answers"}, "group": {"Nilai Jawaban"}}
	configureTableFilters(answers, q)
	buildTableFilterOptions(answers)
	filterTable(answers, "", "", "")
	metrics := metricValues(tableInsightMetrics(answers, q))
	if len(answers.Records) != 18 || metrics["Isian survei"] != 2 || metrics["Order eksternal (E)"] != 1 || metrics["Jawaban P1–P9"] != 18 || metrics["Jawaban lain / belum diisi"] != 2 {
		t.Fatalf("isian, order and answers were conflated: %+v", metrics)
	}
	if len(answers.Facets) != 6 || answers.Facets[0].Label != "Pertanyaan" || answers.Facets[1].Label != "Nilai Jawaban" {
		t.Fatalf("missing useful question/score filters: %+v", answers.Facets)
	}
	answers.Chart = buildTableChart(answers, "Nilai Jawaban")
	configureSurveyChart(answers, "answers")
	if answers.Chart.Points[0].Label != "1" || answers.Chart.Points[4].Label != "8" || answers.Chart.Points[5].Label != "Belum diisi" {
		t.Fatalf("scores or missingness were reclassified: %+v", answers.Chart.Points)
	}
	if err := filterTableFacets(answers, url.Values{"filters": {`{"Pertanyaan":["P1"],"Nilai Jawaban":["4"],"Bidang":["Massa"]}`}}); err != nil {
		t.Fatal(err)
	}
	filterTable(answers, "", "2026-01-01", "2026-01-31")
	metrics = metricValues(tableInsightMetrics(answers, q))
	if answers.Total != 1 || metrics["Isian survei"] != 1 || metrics["Jawaban P1–P9"] != 1 {
		t.Fatalf("summary did not follow filtered answers: %+v", metrics)
	}
	exported, err := tableCSV(answers)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(exported), "\xef\xbb\xbf"))).ReadAll()
	if err != nil || len(rows) != 2 || strings.Contains(string(exported), "attr_email") || strings.Contains(string(exported), "attr_telepon") {
		t.Fatal("export lost selection or included private contact fields")
	}
}

func TestSurveyPatternsUseRecordedColumnsAndKeepQuestionGrainsSeparate(t *testing.T) {
	old9 := surveyResponse{ID: "9", SourceID: "9", Year: "2026", Answers: [19]string{"4", "3", "4", "4", "3", "4", "3", "4", "4"}}
	old10 := old9
	old10.ID, old10.SourceID, old10.Answers[9] = "10", "10", "2"
	new19 := old10
	new19.ID, new19.SourceID, new19.Year, new19.Answers[18] = "19", "19", "2022", "8"
	if surveyForm(old9) != "p9" || surveyForm(old10) != "p10" || surveyForm(new19) != "p19" || surveyForm(surveyResponse{}) != "unknown" {
		t.Fatal("survey pattern was inferred from year or empty columns")
	}
	for form, want := range map[string]int{"p9": 9, "p10": 10, "p19": 19} {
		data := buildSurveyFormTable([]surveyResponse{old9, old10, new19}, "answers", "MRB", form)
		if len(data.Records) != want {
			t.Fatalf("%s: %d answers instead of %d", form, len(data.Records), want)
		}
		for _, row := range data.Records {
			if row.Groups["Pola Isian"] != surveyFormLabel(form) {
				t.Fatal("different patterns mixed")
			}
		}
		if form == "p19" && data.Records[18].Groups["Nilai Jawaban"] != "8" {
			t.Fatal("original answer 8 was discarded")
		}
	}
}
