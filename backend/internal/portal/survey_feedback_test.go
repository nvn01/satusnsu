package portal

import (
	"net/url"
	"strings"
	"testing"
)

func TestFeedbackKeepsSourceRowsButCountsRepeatedOrderCommentsOnce(t *testing.T) {
	items := []surveyResponse{
		{ID: "a", SourceID: "10", Order: "E-26-01-001", Field: "massa", Year: "2026", Date: "2026-01-02", Comment: "baik"},
		{ID: "b", SourceID: "11", Order: "E-26-01-001", Field: "massa", Year: "2026", Date: "2026-01-03", Comment: " Baik  "},
		{ID: "c", SourceID: "12", Order: "E-26-01-002", Field: "massa", Year: "2026", Date: "2026-01-04", Comment: "baik"},
		{ID: "d", SourceID: "13", Order: "E-26-01-003", Field: "panjang", Year: "2026", Date: "2026-01-05", Comment: "-"},
		{ID: "e", SourceID: "14", Order: "I-26-01-001", Field: "panjang", Year: "2026", Date: "2026-01-06", Comment: "komentar baru belum ditinjau"},
	}
	data := buildSurveyFeedbackTable(items, "comments", "MRB")
	q := url.Values{"view": {"survey"}, "metric": {"comments"}, "group": {"Bidang"}}
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bidang")
	configureSurveyChart(data, "comments")
	metrics := metricValues(tableInsightMetrics(data, q))
	if data.Total != 4 || metrics["Masukan berbeda"] != 3 || metrics["Isian dengan komentar"] != 4 || data.Chart.RecordCount != 3 {
		t.Fatalf("comments, source rows and customers were conflated: %+v", metrics)
	}
	if data.Records[0].SourceID != "14" || data.Records[0].Cells[4] != "Belum dikelompokkan" || data.Records[1].Cells[4] != "Belum dikelompokkan" {
		t.Fatal("newest-first order lost or dashboard-authored categories were treated as source facts")
	}
	if err := filterTableFacets(data, url.Values{"filters": {`{"Bidang":["Massa"],"Jenis Order":["Eksternal (E)"]}`}}); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "2026-01-03", "2026-01-04")
	data.Chart = buildTableChart(data, "Bidang")
	configureSurveyChart(data, "comments")
	if data.Total != 2 || len(data.Chart.Points) != 1 || data.Chart.Points[0].Value != 2 {
		t.Fatal("date and field filters did not apply before distinct feedback counts")
	}
	content, err := tableCSV(data)
	if err != nil || !strings.Contains(string(content), "Baik") || strings.Contains(string(content), "komentar baru") {
		t.Fatal("filtered comment export disagrees with forming rows")
	}
}

func TestFeedbackTopicsRetainLiteralTextWithoutDashboardAuthoredCategories(t *testing.T) {
	comment := "Pertahankan kualitas pelayanan yang sudah baik, tingkatkan komunikasi kepada pelanggan serta optimalkan ketepatan waktu penyelesaian pekerjaan"
	item := surveyResponse{ID: "a", SourceID: "1", Order: "E-26-01-001", Year: "2026", Date: "2026-01-02", Field: "massa", Comment: comment}
	data := buildSurveyFeedbackTable([]surveyResponse{item}, "topics", "MRB")
	if len(data.Records) != 1 || data.Records[0].Cells[3] != comment || data.Records[0].Cells[4] != "Belum dikelompokkan" {
		t.Fatal("literal feedback was duplicated into inferred categories")
	}
	q := url.Values{"view": {"survey"}, "metric": {"topics"}, "group": {"Topik"}}
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Topik")
	configureSurveyChart(data, "topics")
	if len(data.Chart.Points) != 1 || metricValues(tableInsightMetrics(data, q))["Masukan berbeda"] != 1 {
		t.Fatal("unclassified source feedback count changed")
	}
	if err := filterTableFacets(data, url.Values{"filters": {`{"Topik":["Belum dikelompokkan"]}`}}); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "", "")
	if data.Total != 1 || data.Records[0].Cells[3] != comment {
		t.Fatal("topic drill-down lost source comment")
	}
	if surveyCommentTopics("komunikasi sangat buruk tetapi belum ditinjau")[0] != "Belum dikelompokkan" {
		t.Fatal("unreviewed text was classified by keyword or sentiment")
	}
	for _, empty := range []string{"", "-", " NULL ", "N/A", "na"} {
		if usableSurveyComment(empty) {
			t.Fatalf("empty marker retained: %q", empty)
		}
	}
}

func TestFeedbackWorkbookRecalculatesDistinctMasukanInsteadOfSourceRows(t *testing.T) {
	item := surveyResponse{ID: "a", SourceID: "1", Order: "E-26-01-001", Year: "2026", Date: "2026-01-02", Field: "massa", Comment: "baik"}
	copy := item
	copy.ID, copy.SourceID = "b", "2"
	data := buildSurveyFeedbackTable([]surveyResponse{item, copy}, "comments", "MRB")
	q := url.Values{"view": {"survey"}, "metric": {"comments"}, "group": {"Bidang"}}
	configureTableFilters(data, q)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bidang")
	configureSurveyChart(data, "comments")
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	formula, err := workbook.GetCellFormula("Diagram", "B2")
	if err != nil || !strings.HasPrefix(formula, "SUMIF(") {
		t.Fatalf("Excel still counts all source rows: %s", formula)
	}
	value, err := workbook.CalcCellValue("Diagram", "B2")
	if err != nil || value != "1" {
		t.Fatalf("Excel/portal distinct counts diverge: %q, %v", value, err)
	}
}
