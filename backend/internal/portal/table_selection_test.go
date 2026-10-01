package portal

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func selectionRequest(mode string, ids ...string) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	return r.WithContext(context.WithValue(r.Context(), tableSelectionKey{}, &tableSelection{Mode: mode, IDs: ids}))
}

func TestTableRowIDsSurviveSourceReorderingAndPreserveDuplicates(t *testing.T) {
	a := map[string]any{"certificate": "A", "sourceRow": float64(1)}
	b := map[string]any{"certificate": "B", "sourceRow": float64(2)}
	one := normalizeTable("sparta", url.Values{}, tableSourceResponse{Records: []map[string]any{a, b, a}})
	two := normalizeTable("sparta", url.Values{}, tableSourceResponse{Records: []map[string]any{b, a, a}})
	if one.Records[0].ID != two.Records[1].ID || one.Records[1].ID != two.Records[0].ID || one.Records[2].ID != two.Records[2].ID {
		t.Fatal("selection IDs must remain stable when source order changes")
	}
	if one.Records[0].ID == one.Records[2].ID {
		t.Fatal("exact duplicate source rows must remain separately selectable")
	}
}

func TestSelectedTableExportsRowsAcrossPagesAndRecalculatesChart(t *testing.T) {
	data := testTableData(t)
	data.Page, data.PageSize = 3, 1
	first, last := data.Records[0].ID, data.Records[2].ID
	if err := selectTableRows(data, selectionRequest("include", last, first)); err != nil {
		t.Fatal(err)
	}
	if data.Total != 2 || data.Undated != 1 || data.Records[0].ID != first || data.Records[1].ID != last {
		t.Fatal("export must preserve source order and selections outside the visible page")
	}
	data.Chart = buildTableChart(data, "Bidang")
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(output), "\xef\xbb\xbf"))).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != "S.26-001" || rows[2][0] != "S.26-003" {
		t.Fatalf("incorrect selected CSV: %v %v", rows, err)
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	for cell, want := range map[string]string{"B2": "1", "B3": "1"} {
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("selected chart must count only selected rows: %s=%s %v", cell, value, err)
		}
	}
}

func TestSelectAllResultsAndUncheckedExceptions(t *testing.T) {
	data := testTableData(t)
	if err := selectTableRows(data, selectionRequest("exclude")); err != nil || data.Total != 3 {
		t.Fatalf("select-all must include every result: %d %v", data.Total, err)
	}
	id := data.Records[0].ID
	if err := selectTableRows(data, selectionRequest("exclude", id)); err != nil || data.Total != 2 || data.Undated != 1 {
		t.Fatalf("unchecked row was not excluded: %d %v", data.Total, err)
	}
	data = testTableData(t)
	filterTable(data, "massa", "2026-09-07", "2026-09-08")
	if err := selectTableRows(data, selectionRequest("exclude", id)); err != nil || data.Total != 1 || data.Undated != 0 || data.Records[0].Cells[0] != "S.26-002" {
		t.Fatalf("all-results selection must respect search/date and exceptions: %+v %v", data, err)
	}
}

func TestSelectionRejectsUnknownAndOutOfFilterIDs(t *testing.T) {
	for _, mode := range []string{"include", "exclude"} {
		data := testTableData(t)
		outside := data.Records[2].ID
		filterTable(data, "massa", "", "")
		for _, id := range []string{"another-source:1", outside} {
			if err := selectTableRows(data, selectionRequest(mode, id)); err == nil {
				t.Fatalf("%s accepted an ID outside the authorized filtered source", mode)
			}
		}
	}
}

func TestFullExportBypassesOnlyTableFilters(t *testing.T) {
	r := httptest.NewRequest("GET", "/?view=mrq&metric=certificates&chartId=mrq-customer-split&scope=Massa&relation=external&month=5&q=abc&category=Massa&filters=extra&bounds=extra&from=2026-09-01&to=2026-09-30&page=2&pageSize=5&exportScope=all", nil)
	request, _, err := prepareTableRequest(httptest.NewRecorder(), r, true)
	if err != nil {
		t.Fatal(err)
	}
	query := request.URL.Query()
	if query.Get("q") != "" || query.Get("from") != "" || query.Get("to") != "" || query.Get("category") != "" || query.Get("filters") != "" || query.Get("bounds") != "" {
		t.Fatal("full export must ignore table search, category and date limits")
	}
	for _, key := range []string{"view", "metric", "chartId", "scope", "relation", "month", "page", "pageSize"} {
		if query.Get(key) != r.URL.Query().Get(key) {
			t.Fatalf("full export lost source parameter %s", key)
		}
	}
	if r.URL.Query().Get("q") != "abc" {
		t.Fatal("request preparation must not mutate the original request")
	}
}

func TestSelectionRequestValidation(t *testing.T) {
	for _, test := range []struct {
		name, scope, body string
		valid             bool
	}{
		{"explicit IDs", "selected", `{"selection":{"mode":"include","ids":["a","b"]}}`, true},
		{"all results", "selected", `{"selection":{"mode":"exclude","ids":[]}}`, true},
		{"filtered", "filtered", `{}`, true},
		{"full", "all", `{}`, true},
		{"missing selection", "selected", `{}`, false},
		{"empty explicit IDs", "selected", `{"selection":{"mode":"include","ids":[]}}`, false},
		{"duplicate IDs", "selected", `{"selection":{"mode":"include","ids":["a","a"]}}`, false},
		{"unknown mode", "selected", `{"selection":{"mode":"all","ids":[]}}`, false},
		{"unknown scope", "page", `{}`, false},
		{"selection outside selected scope", "all", `{"selection":{"mode":"include","ids":["a"]}}`, false},
		{"unknown field", "selected", `{"selection":{"mode":"include","ids":["a"]},"sql":"arbitrary"}`, false},
		{"trailing body", "selected", `{"selection":{"mode":"include","ids":["a"]}}{}`, false},
		{"invalid base64", "all", `{"chartImage":"invalid"}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/?exportScope="+test.scope, strings.NewReader(test.body))
			r.Header.Set("Content-Type", "application/json; charset=utf-8")
			request, _, err := prepareTableRequest(httptest.NewRecorder(), r, true)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%v, got %v", test.valid, err)
			}
			if test.valid && test.scope == "selected" {
				if selection, _ := request.Context().Value(tableSelectionKey{}).(*tableSelection); selection == nil {
					t.Fatal("selection must be available to the full table adapter")
				}
			}
		})
	}
	body, _ := json.Marshal(tableRequestBody{ChartImage: []byte("test")})
	r := httptest.NewRequest("POST", "/", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")
	if _, _, err := prepareTableRequest(httptest.NewRecorder(), r, false); err == nil {
		t.Fatal("table preview must reject images")
	}
	r = httptest.NewRequest("GET", "/?exportScope=selected", nil)
	if _, _, err := prepareTableRequest(httptest.NewRecorder(), r, true); err == nil {
		t.Fatal("selected export must not accept missing POST selection")
	}
}

func TestSelectedComparisonKeepsBothCohortIDs(t *testing.T) {
	data := &tableData{Title: "Daftar vs. Sertifikat", AmountCol: -1, DateCol: -1,
		Columns: []tableColumn{{"No. Order", "text"}, {"Sublingkup", "text"}, {"Jenis data", "text"}},
		Records: []tableRow{
			{ID: "requests:1", Cells: []any{"same-order", "Massa", "Daftar (Permohonan)"}, Groups: map[string]string{"Sublingkup": "Massa", "Jenis data": "Daftar (Permohonan)"}},
			{ID: "certificates:1", Cells: []any{"same-order", "Massa", "Sertifikat Disahkan"}, Groups: map[string]string{"Sublingkup": "Massa", "Jenis data": "Sertifikat Disahkan"}},
			{ID: "certificates:2", Cells: []any{"other-order", "Massa", "Sertifikat Disahkan"}, Groups: map[string]string{"Sublingkup": "Massa", "Jenis data": "Sertifikat Disahkan"}},
		}}
	filterTable(data, "", "", "")
	if err := selectTableRows(data, selectionRequest("include", "requests:1", "certificates:1")); err != nil {
		t.Fatal(err)
	}
	data.Chart = buildTableChart(data, "Sublingkup")
	applyDashboardChart(data, url.Values{}, dashboardChartContracts["mrq-comparison"])
	if data.Total != 2 || data.Chart.Series[0].Values[0] != 1 || data.Chart.Series[1].Values[0] != 1 {
		t.Fatal("matching orders in independent cohorts must remain separately selectable")
	}
}
