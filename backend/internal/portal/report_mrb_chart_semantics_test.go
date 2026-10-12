package portal

import (
	"encoding/xml"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestMRBIKUExportExplainsMissingSeriesAndUsesNativeTargetReference(t *testing.T) {
	plot := mrbPlot{ID: "iku", Title: "Capaian IKU terhadap target", Type: "bullet",
		Categories: []string{"Indikator satu", "Indikator dua", "Indikator tiga", "Indikator empat", "Indikator lima", "Indikator enam"},
		Series: []mrbSeries{
			{Label: "2025", Values: []*float64{mrbPointer(100), mrbPointer(116.66666666666667), mrbPointer(104.50526315789475), mrbPointer(110.24590163934427), nil, mrbPointer(101.03061224489795)}},
			{Label: "2026", Values: make([]*float64, 6)},
		},
	}
	w, err := standardMRBReport(mrbBook{}, mrbPerformanceData{Charts: []mrbPlot{plot}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for cell, want := range map[string]string{"C6": "2025", "D6": "2026 (belum tersedia)", "C7": "100", "C11": "", "D7": "", "D12": ""} {
		value, err := w.GetCellValue("Data Grafik", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("IKU data changed at %s: %q, want %q, err=%v", cell, value, want, err)
		}
	}
	rows, err := w.GetRows("Renstra & IKU")
	if err != nil {
		t.Fatal(err)
	}
	note := ""
	for _, row := range rows {
		note += strings.Join(row, " ") + " "
	}
	for _, required := range []string{"2026 belum tersedia", "IKU 5 (2025) belum tersedia", "100% berarti target tercapai", "bukan nol"} {
		if !strings.Contains(note, required) {
			t.Fatalf("missing IKU explanation %q in %q", required, note)
		}
	}
	var native struct {
		Bar struct {
			Direction struct {
				Value string `xml:"val,attr"`
			} `xml:"barDir"`
			Series []struct {
				Points []struct {
					Index int     `xml:"idx,attr"`
					Value float64 `xml:"v"`
				} `xml:"val>numRef>numCache>pt"`
				Color struct {
					Value string `xml:"val,attr"`
				} `xml:"spPr>solidFill>srgbClr"`
			} `xml:"ser"`
		} `xml:"chart>plotArea>barChart"`
		Axis struct {
			Minimum *struct {
				Value float64 `xml:"val,attr"`
			} `xml:"scaling>min"`
			Maximum struct {
				Value float64 `xml:"val,attr"`
			} `xml:"scaling>max"`
			MajorUnit struct {
				Value float64 `xml:"val,attr"`
			} `xml:"majorUnit"`
			GridLines *struct{} `xml:"majorGridlines"`
			Format    struct {
				Value string `xml:"formatCode,attr"`
			} `xml:"numFmt"`
		} `xml:"chart>plotArea>valAx"`
		Blanks struct {
			Value string `xml:"val,attr"`
		} `xml:"chart>dispBlanksAs"`
	}
	parts := workbookExportParts(t, w)
	if err := xml.Unmarshal(parts["xl/charts/chart1.xml"], &native); err != nil {
		t.Fatal(err)
	}
	if native.Bar.Direction.Value != "bar" || len(native.Bar.Series) != 2 {
		t.Fatalf("IKU bars/years changed: %+v", native.Bar)
	}
	if native.Axis.Minimum == nil || native.Axis.Minimum.Value != 0 || native.Axis.Maximum.Value != 120 || native.Axis.MajorUnit.Value != 100 || native.Axis.GridLines == nil || native.Axis.Format.Value != `0"%"` || native.Blanks.Value != "gap" {
		t.Fatalf("native value axis lost its zero baseline, target reference or blank semantics: %+v", native)
	}
	if native.Bar.Series[0].Color.Value != "4472C4" || native.Bar.Series[1].Color.Value != "ED7D31" {
		t.Fatal("existing year colors changed")
	}
	if len(native.Bar.Series[0].Points) != 5 || len(native.Bar.Series[1].Points) != 0 {
		t.Fatal("missing values became measurements in the chart cache", native.Bar)
	}
	for _, point := range native.Bar.Series[0].Points {
		if point.Index == 4 || point.Value != *plot.Series[0].Values[point.Index] {
			t.Fatal("IKU cache changed or invented a value", point)
		}
	}
	if plot.Series[1].Label != "2026" || plot.Series[0].Values[4] != nil {
		t.Fatal("workbook presentation mutated the source plot")
	}
}

func TestMRBIKUReferenceDoesNotClipAboveTargetOrLabelZeroAsMissing(t *testing.T) {
	plot := mrbPlot{Categories: []string{"A", "B"}, Series: []mrbSeries{{Label: "2026", Values: []*float64{mrbPointer(0), mrbPointer(257)}}}}
	chart := excelize.Chart{}
	configureMRBIKUChart(&chart, plot)
	if chart.YAxis.Maximum == nil || *chart.YAxis.Maximum < 257 || mrbSeriesUnavailable(plot.Series[0], 2) || strings.Contains(mrbIKUCoverageNote(plot), "2026 belum tersedia") {
		t.Fatal("available zero/high attainment was misrepresented")
	}
}

func TestMRBAnalyticsExportKeepsCalendarBlanksZerosAndUndatedSourceRows(t *testing.T) {
	items := []mrbAnalyticsTable{}
	for _, tc := range []struct{ sheet, view, id, group string }{
		{"Sertifikat SPARTA", "sparta", "sparta-months", "Bulan"},
		{"Aktivitas Layanan", "validated", "validated-quarters", "Triwulan"},
		{"Riwayat Aktivitas", "activities", "activity-months", "Bulan"},
	} {
		query := url.Values{"view": {tc.view}, "chartId": {tc.id}, "kind": {"pelaksana"}}
		data := &tableData{Title: tc.sheet, AmountCol: -1, DateCol: 1, Query: query, DateLabel: "Tanggal kejadian",
			Columns: []tableColumn{{Label: "Identitas", Type: "text"}, {Label: "Tanggal kejadian", Type: "date"}},
			Period:  &tablePeriod{LastDate: "2026-01-15", Cutoff: "2026-09-18"},
			Records: []tableRow{{ID: "dated", Cells: []any{"dated", "2026-01-15"}, Date: "2026-01-15", Groups: map[string]string{"Bulan": "2026-01", "Triwulan": "TW 1"}}},
		}
		appendix := ""
		if tc.view == "activities" {
			data.Records = append(data.Records, tableRow{ID: "undated", Cells: []any{"undated", nil}, Groups: map[string]string{"Bulan": "Tanpa tanggal"}})
			appendix = "Sumber Aktivitas"
		}
		data.Chart = buildTableChart(data, tc.group)
		contract, _, _ := resolveDashboardChart(query)
		applyDashboardChart(data, query, contract)
		items = append(items, mrbAnalyticsTable{Spec: mrbAnalyticsSpec{Sheet: tc.sheet, Title: tc.sheet, Appendix: appendix}, Data: data})
	}
	w, err := standardMRBReport(mrbBook{}, mrbPerformanceData{}, nil, items)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, tc := range []struct{ sheet, cell, want string }{
		{"Sertifikat SPARTA", "C7", "1"}, {"Sertifikat SPARTA", "C15", "0"},
		{"Sertifikat SPARTA", "C16", ""}, {"Sertifikat SPARTA", "C17", ""}, {"Sertifikat SPARTA", "C18", ""},
		{"Aktivitas Layanan", "C7", "1"}, {"Aktivitas Layanan", "C8", "0"}, {"Aktivitas Layanan", "C9", "0"}, {"Aktivitas Layanan", "C10", ""},
		{"Sumber Aktivitas", "B9", "undated"}, {"Sumber Aktivitas", "C9", ""},
	} {
		got, err := w.GetCellValue(tc.sheet, tc.cell, excelize.Options{RawCellValue: true})
		if err != nil || got != tc.want {
			t.Fatalf("%s!%s=%q, want %q, err=%v", tc.sheet, tc.cell, got, tc.want, err)
		}
	}
	for _, tc := range []struct{ sheet, text string }{
		{"Sertifikat SPARTA", "Cutoff sumber: 2026-09-18"},
		{"Aktivitas Layanan", "Slot kalender setelah batas cakupan data ditampilkan kosong"},
		{"Riwayat Aktivitas", "1 catatan belum bertanggal; tidak diplot"},
	} {
		rows, err := w.GetRows(tc.sheet)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, row := range rows {
			found = found || strings.Contains(strings.Join(row, " "), tc.text)
		}
		if !found {
			t.Fatalf("coverage note missing from %s: %q", tc.sheet, tc.text)
		}
	}
	// Read the generated native caches as well as worksheet cells. Missing
	// periods have no numeric point; covered empty periods remain explicit zero.
	parts := workbookExportParts(t, w)
	for number, wantPoints := range []int{9, 3} {
		var native struct {
			Points []struct {
				Index int     `xml:"idx,attr"`
				Value float64 `xml:"v"`
			} `xml:"chart>plotArea>barChart>ser>val>numRef>numCache>pt"`
		}
		path := "xl/charts/chart" + strconv.Itoa(number+1) + ".xml"
		if err := xml.Unmarshal(parts[path], &native); err != nil {
			t.Fatal(err)
		}
		if len(native.Points) != wantPoints {
			t.Fatalf("calendar cache %s: %d points, want %d", path, len(native.Points), wantPoints)
		}
		for _, point := range native.Points {
			if point.Index >= wantPoints || point.Index > 0 && point.Value != 0 {
				t.Fatal("calendar cache lost an observed zero or fabricated a future value", point)
			}
		}
	}
}
