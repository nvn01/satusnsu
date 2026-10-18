package portal

import (
	"encoding/xml"
	"net/url"
	"reflect"
	"testing"
)

func TestAnnualDefaultsKeepSeriesAndSourceRows(t *testing.T) {
	for _, metric := range []string{"training", "budget"} {
		points := []tablePoint{{Label: "2026", Value: 4}, {Label: "2025", Value: 8}}
		if metric == "budget" {
			points = append(points, tablePoint{Label: "2024", Value: 0, Missing: true})
		}
		values := []float64{4, 8}
		missing := []bool{false, false}
		if metric == "budget" {
			values, missing = append(values, 0), append(missing, true)
		}
		data := &tableData{Chart: tableChart{Type: "grouped-column", Group: "Kategori", Points: points, Series: []tableSeries{{Label: "Program / pagu", Values: values, Missing: missing}}}, Records: []tableRow{{ID: "source:one"}, {ID: "source:two"}}}
		configureTableVisual(data, url.Values{"view": {"mrb"}, "metric": {metric}})
		wantType := "line"
		if metric == "budget" {
			wantType = "grouped-column"
		}
		if data.Chart.Type != wantType || data.Chart.Points[len(points)-1].Label != "2026" || len(data.Records) != 2 || data.Records[0].ID != "source:one" {
			t.Fatal("annual presentation changed observations or chronology", metric, data.Chart)
		}
		if metric == "training" && !reflect.DeepEqual(data.Chart.Series[0].Values, []float64{8, 4}) {
			t.Fatal("training periods were separated from their values", data.Chart)
		}
		if metric == "budget" && (!data.Chart.Series[0].Missing[0] || !data.Chart.Points[0].Missing || !reflect.DeepEqual(data.Chart.Series[0].Values, []float64{0, 8, 4})) {
			t.Fatal("missing budget became an observed zero", data.Chart)
		}
	}
}

func TestQuarterLineDefaultRetainsCoverageAndCategoricalComparisons(t *testing.T) {
	data := &tableData{Chart: tableChart{Type: "column", Group: "Triwulan", Points: []tablePoint{{Label: "TW 4", Missing: true}, {Label: "TW 1", Value: 3}, {Label: "TW 2", Value: 0}, {Label: "TW 3", Value: 4}}}}
	configureTableVisual(data, url.Values{"view": {"validated"}})
	if data.Chart.Type != "line" || data.Chart.Points[0].Value != 3 || data.Chart.Points[1].Missing || !data.Chart.Points[3].Missing {
		t.Fatal("quarterly coverage changed", data.Chart)
	}
	for _, test := range []struct {
		metric, kind string
		labels       []string
	}{
		{"training", "column", []string{"2026"}},
		{"training", "column", []string{"2025", "Tidak tercatat"}},
		{"budget", "grouped-column", []string{"2026"}},
		{"pnbp", "grouped-column", []string{"2025", "2026"}},
		{"papers", "heatmap", []string{"Massa", "Panjang"}},
		{"personnel", "column", []string{"Massa", "Panjang"}},
	} {
		chart := tableChart{Type: test.kind, Group: "Kategori"}
		for _, label := range test.labels {
			chart.Points = append(chart.Points, tablePoint{Label: label, Value: 1})
		}
		d := &tableData{Chart: chart}
		configureTableVisual(d, url.Values{"view": {"mrb"}, "metric": {test.metric}})
		if d.Chart.Type != test.kind {
			t.Fatal("categorical or single-period comparison became a trend", test.metric, d.Chart)
		}
	}
}

func TestNativeTimeSeriesExportUsesLineWithExactCachedValues(t *testing.T) {
	query := url.Values{"view": {"history"}, "year": {"0"}}
	data := normalizeTable("history", query, tableSourceResponse{Records: []map[string]any{
		{"certificate": "one", "authorized": "2025-01-02", "field": "Massa"},
		{"certificate": "two", "authorized": "2025-03-02", "field": "Panjang"},
		{"certificate": "three", "authorized": "2026-02-02", "field": "Massa"},
	}})
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Tahun")
	configureTableVisual(data, query)
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	parts := workbookExportParts(t, workbook)
	var chart struct {
		Values []struct {
			Value float64 `xml:"v"`
		} `xml:"chart>plotArea>lineChart>ser>val>numRef>numCache>pt"`
	}
	if err = xml.Unmarshal(parts["xl/charts/chart1.xml"], &chart); err != nil {
		t.Fatal(err)
	}
	if len(chart.Values) != len(data.Chart.Points) {
		t.Fatal("line export lost source points", chart)
	}
	for i, value := range chart.Values {
		if value.Value != data.Chart.Points[i].Value {
			t.Fatal("line cache differs from source total", i, value.Value, data.Chart.Points[i].Value)
		}
	}
}
