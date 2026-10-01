package portal

import (
	"bytes"
	"encoding/xml"
	"math"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func testSplitTable(t *testing.T) *tableData {
	t.Helper()
	data := &tableData{Title: "Sertifikat MRQ 2026", AmountCol: -1, DateCol: -1,
		Columns: []tableColumn{{"No. Sertifikat", "text"}, {"Sublingkup", "text"}, {"Jenis Pelanggan", "text"}}}
	for index, pair := range [][2]string{{"Massa", "Eksternal"}, {"Massa", "Eksternal"}, {"Massa", "Internal/antar lab"}, {"Tekanan", "Eksternal"}, {"Tekanan", "Tidak diketahui"}, {"Gaya", "Internal/antar lab"}} {
		data.Records = append(data.Records, tableRow{ID: strconv.Itoa(index), Cells: []any{strconv.Itoa(index), pair[0], pair[1]}, Groups: map[string]string{"Sublingkup": pair[0], "Jenis Pelanggan": pair[1]}})
	}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Sublingkup")
	if err := configureTableChart(data, url.Values{"view": {"mrq"}, "metric": {"certificates"}, "chartType": {"stacked-bar"}}); err != nil {
		t.Fatal(err)
	}
	return data
}

func testBillingChartTable(t *testing.T, kind string) *tableData {
	t.Helper()
	data := &tableData{Title: "Tagihan dibayar MRQ 2026", AmountCol: 2, DateCol: -1,
		Columns: []tableColumn{{"Kode Tagihan", "text"}, {"Sublingkup", "text"}, {"Nilai Tagihan", "currency"}}}
	amounts := map[string]float64{"Massa": 473025000, "Tekanan": 205000000, "Gaya": 100000000, "Volume": 7100000, "Torsi": 57500000, "Densitas": 11000000, "Flow": 11800000}
	for index, scope := range mrqScopeOrder {
		if amount := amounts[scope]; amount > 0 {
			data.Records = append(data.Records, tableRow{ID: strconv.Itoa(index), Cells: []any{strconv.Itoa(index), scope, amount}, Groups: map[string]string{"Sublingkup": scope}})
		}
	}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Sublingkup")
	if err := configureTableChart(data, url.Values{"view": {"mrq"}, "metric": {"pnbp"}, "chartType": {kind}}); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestExplicitChartContractsPreserveFilteredSeries(t *testing.T) {
	data := testSplitTable(t)
	if data.Chart.Type != "stacked-bar" || len(data.Chart.Points) != 8 || len(data.Chart.Series) != 3 {
		t.Fatalf("missing source scope/series dimensions: %+v", data.Chart)
	}
	for index, point := range data.Chart.Points {
		var total float64
		for _, series := range data.Chart.Series {
			total += series.Values[index]
		}
		if total != point.Value {
			t.Fatalf("scope %s: series total %v, want %v", point.Label, total, point.Value)
		}
	}
	if data.Chart.Series[0].Values[0] != 2 || data.Chart.Series[1].Values[0] != 1 || data.Chart.Series[2].Values[1] != 1 {
		t.Fatal("customer relationships must stay separate inside each scope")
	}
	filterTable(data, "Internal/antar lab", "", "")
	data.Chart = buildTableChart(data, "Sublingkup")
	if err := configureTableChart(data, url.Values{"view": {"mrq"}, "metric": {"certificates"}, "chartType": {"stacked-bar"}}); err != nil {
		t.Fatal(err)
	}
	var total float64
	for _, series := range data.Chart.Series {
		for _, value := range series.Values {
			total += value
		}
	}
	if total != 2 || data.Total != 2 {
		t.Fatal("series must use all filtered rows, rather than the unfiltered dashboard or current page")
	}
	for _, query := range []url.Values{
		{"view": {"mrq"}, "metric": {"requests"}, "chartType": {"stacked-bar"}},
		{"view": {"mrq"}, "metric": {"certificates"}, "chartType": {"summary-table"}},
		{"chartType": {"map"}}, {"chartType": {"unknown"}},
	} {
		if configureTableChart(data, query) == nil {
			t.Fatalf("invalid presentation accepted: %v", query)
		}
	}
}

func TestExcelStackedSeriesCachesAndSourceEdits(t *testing.T) {
	data := testSplitTable(t)
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	parts := workbookExportParts(t, workbook)
	var chart struct {
		Bar struct {
			Grouping struct {
				Value string `xml:"val,attr"`
			} `xml:"grouping"`
			Series []struct {
				Name   string `xml:"tx>strRef>strCache>pt>v"`
				Values struct {
					Formula string `xml:"f"`
					Points  []struct {
						Value float64 `xml:"v"`
					} `xml:"numCache>pt"`
				} `xml:"val>numRef"`
			} `xml:"ser"`
		} `xml:"chart>plotArea>barChart"`
	}
	if err := xml.Unmarshal(parts["xl/charts/chart1.xml"], &chart); err != nil {
		t.Fatal(err)
	}
	if chart.Bar.Grouping.Value != "stacked" || len(chart.Bar.Series) != 3 {
		t.Fatal("export must remain a native three-series stacked chart")
	}
	for index, series := range chart.Bar.Series {
		if series.Name != data.Chart.Series[index].Label || len(series.Values.Points) != len(data.Chart.Points) {
			t.Fatalf("missing native series cache: %+v", series)
		}
		for pointIndex, point := range series.Values.Points {
			if point.Value != data.Chart.Series[index].Values[pointIndex] {
				t.Fatalf("series %d point %d has the wrong cache", index, pointIndex)
			}
		}
	}
	if err := workbook.SetCellValue("Data", "C2", "Internal/antar lab"); err != nil {
		t.Fatal(err)
	}
	for cell, expected := range map[string]string{"B2": "1", "C2": "2", "D2": "0", "E2": "3"} {
		value, err := workbook.CalcCellValue("Diagram", cell)
		if err != nil || value != expected {
			t.Fatalf("relationship edit: %s=%s %v, want %s", cell, value, err, expected)
		}
	}
	if err := workbook.SetCellValue("Data", "B2", "Tekanan"); err != nil {
		t.Fatal(err)
	}
	for cell, expected := range map[string]string{"C2": "1", "C3": "1", "E2": "2", "E3": "3"} {
		value, err := workbook.CalcCellValue("Diagram", cell)
		if err != nil || value != expected {
			t.Fatalf("scope edit: %s=%s %v, want %s", cell, value, err, expected)
		}
	}
}

func TestExcelAxisFontsAndDoughnutLabelsAreReadable(t *testing.T) {
	workbook, err := excelTableWorkbook(testTableData(t))
	if err != nil {
		t.Fatal(err)
	}
	parts := workbookExportParts(t, workbook)
	workbook.Close()
	var native struct {
		Axes []struct {
			Text struct {
				Color struct {
					Value string `xml:"val,attr"`
				} `xml:"p>pPr>defRPr>solidFill>srgbClr"`
			} `xml:"txPr"`
		} `xml:"chart>plotArea>catAx"`
		ValueAxes []struct {
			Text struct {
				Color struct {
					Value string `xml:"val,attr"`
				} `xml:"p>pPr>defRPr>solidFill>srgbClr"`
			} `xml:"txPr"`
		} `xml:"chart>plotArea>valAx"`
	}
	if err := xml.Unmarshal(parts["xl/charts/chart1.xml"], &native); err != nil {
		t.Fatal(err)
	}
	if len(native.Axes) != 1 || len(native.ValueAxes) != 1 || native.Axes[0].Text.Color.Value != "173D52" || native.ValueAxes[0].Text.Color.Value != "173D52" {
		t.Fatalf("both axes need explicit dark text: %+v", native)
	}
	data := testBillingChartTable(t, "doughnut")
	workbook, err = excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	parts = workbookExportParts(t, workbook)
	var doughnut struct {
		Series struct {
			Labels struct {
				ShowVal struct {
					Value bool `xml:"val,attr"`
				} `xml:"showVal"`
				ShowPercent struct {
					Value bool `xml:"val,attr"`
				} `xml:"showPercent"`
				Points []struct {
					Index struct {
						Value int `xml:"val,attr"`
					} `xml:"idx"`
					Delete struct {
						Value bool `xml:"val,attr"`
					} `xml:"delete"`
					Position struct {
						Value string `xml:"val,attr"`
					} `xml:"dLblPos"`
				} `xml:"dLbl"`
			} `xml:"dLbls"`
		} `xml:"chart>plotArea>doughnutChart>ser"`
	}
	if err := xml.Unmarshal(parts["xl/charts/chart1.xml"], &doughnut); err != nil {
		t.Fatal(err)
	}
	labels := doughnut.Series.Labels
	if labels.ShowVal.Value || !labels.ShowPercent.Value || len(labels.Points) != 7 {
		t.Fatal("doughnuts need percentages rather than overlapping money values")
	}
	for _, label := range labels.Points {
		point := data.Chart.Points[label.Index.Value]
		small := point.Value/865425000 < .065
		if label.Delete.Value != small || !small && label.Position.Value != "ctr" {
			t.Fatalf("slice %s has an unsafe label layout: %+v", point.Label, label)
		}
	}
}

func TestExcelGrandTotalIsAFormulaSummaryRatherThanABar(t *testing.T) {
	data := testBillingChartTable(t, "summary-table")
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	parts := workbookExportParts(t, workbook)
	for name := range parts {
		if strings.HasPrefix(name, "xl/charts/") {
			t.Fatal("Grand Total must export a scorecard and summary table")
		}
	}
	for cell, expected := range map[string]string{"A3": "865425000", "C6": "473025000", "C9": "7100000", "C12": "11800000"} {
		value, err := workbook.GetCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != expected {
			t.Fatalf("saved summary: %s=%s %v, want %s", cell, value, err, expected)
		}
	}
	if !bytes.Contains(parts["xl/worksheets/sheet2.xml"], []byte("<conditionalFormatting")) {
		t.Fatal("summary heatmap must keep native formatting")
	}
	var formatting struct {
		Rules []struct {
			Thresholds []struct {
				Type string `xml:"type,attr"`
			} `xml:"cfRule>colorScale>cfvo"`
		} `xml:"conditionalFormatting"`
	}
	if err := xml.Unmarshal(parts["xl/worksheets/sheet2.xml"], &formatting); err != nil {
		t.Fatal(err)
	}
	if len(formatting.Rules) != 2 {
		t.Fatal("summary needs percentage and amount heatmaps")
	}
	for _, rule := range formatting.Rules {
		if len(rule.Thresholds) != 2 || rule.Thresholds[0].Type != "min" || rule.Thresholds[1].Type != "max" {
			t.Fatalf("invalid native color scale thresholds: %+v", rule)
		}
	}
	if err := workbook.SetCellValue("Data", "C2", 473026000); err != nil {
		t.Fatal(err)
	}
	for cell, expected := range map[string]string{"A3": "865426000", "C6": "473026000"} {
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != expected {
			t.Fatalf("amount edit: %s=%s %v, want %s", cell, value, err, expected)
		}
	}
	value, err := workbook.CalcCellValue("Diagram", "B6", excelize.Options{RawCellValue: true})
	share, parseErr := strconv.ParseFloat(value, 64)
	if err != nil || parseErr != nil || math.Abs(share-473026000.0/865426000.0) > 1e-12 {
		t.Fatalf("share must recalculate from the edited grand total: %s %v", value, err)
	}
}
