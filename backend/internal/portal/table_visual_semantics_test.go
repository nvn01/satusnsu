package portal

import (
	"encoding/xml"
	"net/url"
	"reflect"
	"testing"
)

func TestNativeExcelRetainsQueueAttentionColors(t *testing.T) {
	data := &tableData{Title: "Antrean sintetis", AmountCol: -1, DateCol: -1, Columns: []tableColumn{{"Kelompok Umur", "text"}}, Groups: []string{"Kelompok Umur"}, Records: []tableRow{
		{Cells: []any{"0–30 hari"}, Groups: map[string]string{"Kelompok Umur": "0–30 hari"}},
		{Cells: []any{"91–180 hari"}, Groups: map[string]string{"Kelompok Umur": "91–180 hari"}},
		{Cells: []any{">180 hari"}, Groups: map[string]string{"Kelompok Umur": ">180 hari"}},
	}}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Kelompok Umur")
	configureTableVisual(data, url.Values{"view": {"services"}, "metric": {"queue"}})
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	parts := workbookExportParts(t, workbook)
	var native struct {
		Points []struct {
			Index struct {
				Value int `xml:"val,attr"`
			} `xml:"idx"`
			Color struct {
				Value string `xml:"val,attr"`
			} `xml:"spPr>solidFill>srgbClr"`
		} `xml:"chart>plotArea>barChart>ser>dPt"`
	}
	if err = xml.Unmarshal(parts["xl/charts/chart1.xml"], &native); err != nil {
		t.Fatal(err)
	}
	if len(native.Points) != 3 {
		t.Fatal("native bars lost category colors", native)
	}
	for _, point := range native.Points {
		if point.Color.Value != data.Chart.Points[point.Index.Value].Color {
			t.Fatal("native bar no longer matches source category", point)
		}
	}
	if native.Points[1].Color.Value != chartWarning || native.Points[2].Color.Value != chartDanger {
		t.Fatal(native)
	}
}

func TestTemporalPreviewOrdersValuesAndRetainsObservedZero(t *testing.T) {
	data := &tableData{Chart: tableChart{Group: "Tahun", Type: "column", Points: []tablePoint{{Label: "2026", Value: 5}, {Label: "2024", Value: 9}, {Label: "2025", Value: 0}}, Series: []tableSeries{{Values: []float64{5, 9, 0}, Missing: []bool{false, false, false}}}}}
	configureTableVisual(data, url.Values{"view": {"history"}})
	if data.Chart.Type != "line" || data.Chart.Points[0].Label != "2024" || !reflect.DeepEqual(data.Chart.Series[0].Values, []float64{9, 0, 5}) {
		t.Fatal(data.Chart)
	}
	if data.Chart.Points[1].Missing {
		t.Fatal("an observed zero became missing")
	}
	monthly := &tableData{Period: &tablePeriod{LastDate: "2026-07-23"}, Chart: tableChart{Type: "column", Group: "Bulan", Points: []tablePoint{{Label: "2026-06", Value: 0}, {Label: "2026-07", Value: 12}, {Label: "2026-08", Value: 0}}}}
	configureTableVisual(monthly, url.Values{"view": {"sparta"}, "chartId": {"sparta-months"}})
	if monthly.Chart.Type != "line" || monthly.Chart.Points[0].Missing || !monthly.Chart.Points[2].Missing || monthly.Chart.Points[2].Value != 0 {
		t.Fatal(monthly.Chart)
	}
}

func TestAttentionUsesSourceMeaningRatherThanGenericLabColor(t *testing.T) {
	late := &tableData{Chart: tableChart{Type: "bar", Group: "Bidang", Points: []tablePoint{{Label: "Massa", Value: 3}}}}
	configureTableVisual(late, url.Values{"view": {"delays"}})
	if late.Chart.Points[0].Color != chartDanger || late.Chart.Points[0].Attention != "danger" {
		t.Fatal(late.Chart)
	}
	postponed := &tableData{Chart: tableChart{Type: "bar", Group: "Bidang", Points: []tablePoint{{Label: "Massa", Value: 3}}}}
	configureTableVisual(postponed, url.Values{"view": {"deadlines"}, "direction": {"postponed"}})
	if postponed.Chart.Points[0].Color != chartWarning || postponed.Chart.Points[0].Attention != "warning" {
		t.Fatal("postponement is not proof of failure", postponed.Chart)
	}
	queue := &tableData{Chart: tableChart{Type: "bar", Group: "Kelompok Umur", Points: []tablePoint{{Label: ">180 hari", Value: 20}, {Label: "0–30 hari", Value: 2}, {Label: "Tanggal tidak valid / belum diisi", Value: 1}, {Label: "91–180 hari", Value: 3}}}}
	configureTableVisual(queue, url.Values{"view": {"services"}, "metric": {"queue"}})
	if queue.Chart.Points[0].Label != "0–30 hari" || queue.Chart.Points[1].Color != chartWarning || queue.Chart.Points[2].Color != chartDanger || queue.Chart.Points[3].Attention != "unknown" {
		t.Fatal(queue.Chart)
	}
	ordinary := &tableData{Chart: tableChart{Type: "bar", Group: "Bidang", Points: []tablePoint{{Label: "Massa", Value: 3, Color: "DC5B41"}}}}
	configureTableVisual(ordinary, url.Values{"view": {"sparta"}, "chartId": {"sparta-divisions"}})
	if ordinary.Chart.Points[0].Attention != "" || ordinary.Chart.Points[0].Color == chartDanger {
		t.Fatal("lab size is not failure", ordinary.Chart)
	}
}

func TestCompositionRemainsCategoricalAndLimitsSlices(t *testing.T) {
	data := &tableData{Chart: tableChart{Type: "bar", Group: "Status Analitik", Points: []tablePoint{{Label: "Bersertifikat menurut SPARTA", Value: 8}, {Label: "Masih diproses", Value: 2}, {Label: "Ditolak", Value: 1}, {Label: "Tidak tercatat", Value: 1}}}}
	configureTableVisual(data, url.Values{"view": {"services"}, "metric": {"requests"}})
	if data.Chart.Type != "doughnut" || data.Chart.Points[1].Color != chartWarning || data.Chart.Points[2].Color != chartDanger || data.Chart.Points[3].Color != chartUnknown {
		t.Fatal(data.Chart)
	}
	if chartHasTimeAxis(data.Chart, url.Values{"view": {"services"}}) {
		t.Fatal("statuses must not be connected by a line")
	}
	data.Chart.Group = "Bidang"
	if chartHasTimeAxis(data.Chart, url.Values{}) {
		t.Fatal("independent laboratories are not a time axis")
	}
	data.Chart.Group, data.Chart.Type = "Jenis Layanan", "bar"
	data.Chart.Points = append(data.Chart.Points, tablePoint{Label: "five"}, tablePoint{Label: "six"})
	configureTableVisual(data, url.Values{"view": {"services"}, "metric": {"requests"}})
	if data.Chart.Type != "bar" {
		t.Fatal("too many pie slices", data.Chart)
	}
}

func TestILCMatrixKeepsLaboratoryKindAndExactFormingRows(t *testing.T) {
	data := &tableData{Chart: tableChart{Group: "Kategori", Type: "heatmap", Points: []tablePoint{{Label: "Key Comparison", Value: 2}, {Label: "Pilot Study", Value: 1}}}, Records: []tableRow{
		{Cells: []any{"Key Comparison", "Partisipasi", "Lintas periode", "Panjang", 1}, Groups: map[string]string{"Kategori": "Key Comparison", "Laboratorium": "Panjang"}},
		{Cells: []any{"Key Comparison", "Partisipasi", "Lintas periode", "Akustik dan Vibrasi", 1}, Groups: map[string]string{"Kategori": "Key Comparison", "Laboratorium": "Akustik dan Vibrasi"}},
		{Cells: []any{"Pilot Study", "Partisipasi", "Lintas periode", "Panjang", 1}, Groups: map[string]string{"Kategori": "Pilot Study", "Laboratorium": "Panjang"}},
	}}
	configureILCComparison(data)
	if len(data.Records) != 3 || data.Chart.SeriesGroup != "Laboratorium" || len(data.Chart.Series) != 2 || !reflect.DeepEqual(data.Chart.Series[0].Values, []float64{1, 0}) || !reflect.DeepEqual(data.Chart.Series[1].Values, []float64{1, 1}) {
		t.Fatal(data.Chart)
	}
	// Filtering by one laboratory still counts original participation records.
	data.Records = data.Records[2:]
	configureILCComparison(data)
	if len(data.Chart.Series) != 1 || !reflect.DeepEqual(data.Chart.Series[0].Values, []float64{0, 1}) {
		t.Fatal(data.Chart)
	}
}
