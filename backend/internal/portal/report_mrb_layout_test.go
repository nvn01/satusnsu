package portal

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestMRBCertificateSourcePersistsGeometryAndFullValues(t *testing.T) {
	long := strings.Repeat("Rincian alasan sumber tetap lengkap. ", 12)
	fact := map[string]any{
		"kode_direktorat": "SNSU_MRB",
		"id":              "00000000-1111-2222-3333-444444444444",
		"tanggal_terima":  "2026-08-06 12:34:56",
	}
	// Reach beyond the template's preformatted columns.
	for i := 0; i < 18; i++ {
		fact[fmt.Sprintf("field_%02d", i)] = fmt.Sprintf("Nilai %d", i)
	}
	w, err := standardMRBReport(mrbBook{}, mrbPerformanceData{}, []reportCertificate{{Fact: fact, Source: map[string]any{"Alasan Pembatalan": long}}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	sheet := "Sumber Sertifikat"
	rows, err := w.GetRows(sheet)
	if err != nil || len(rows) != 6 {
		t.Fatalf("certificate rows=%d err=%v", len(rows), err)
	}
	found := map[string]bool{}
	for i, header := range rows[4] {
		if header == "" {
			continue
		}
		column := mrbColName(i + 1)
		width, err := w.GetColWidth(sheet, column)
		if err != nil || width < 20 {
			t.Fatalf("source column %s lost its width: %v err=%v", column, width, err)
		}
		want, minWidth := "", 0.0
		switch header {
		case "DB · id":
			want, minWidth = fact["id"].(string), 39
		case "DB · tanggal_terima":
			want, minWidth = fact["tanggal_terima"].(string), 28
		case "Sumber · Alasan Pembatalan":
			want, minWidth = long, 65
		default:
			continue
		}
		found[header] = true
		value, err := w.GetCellValue(sheet, column+"6", excelize.Options{RawCellValue: true})
		if err != nil || value != want || width < minWidth {
			t.Fatalf("%s: value=%q width=%v err=%v", header, value, width, err)
		}
		id, err := w.GetCellStyle(sheet, column+"6")
		if err != nil {
			t.Fatal(err)
		}
		style, err := w.GetStyle(id)
		if err != nil || style.Font == nil || style.Font.Family != "Calibri" || style.Font.Size != 11 || style.Alignment == nil || !style.Alignment.WrapText || len(style.Fill.Color) == 0 || style.Fill.Color[0] != "FCFAF6" {
			t.Fatalf("source theme or wrapping changed: %+v err=%v", style, err)
		}
		for _, border := range style.Border {
			if border.Style != 1 || border.Color != "000000" {
				t.Fatalf("source grid changed: %+v", border)
			}
		}
	}
	if len(found) != 3 {
		t.Fatal("source columns were omitted")
	}
	if height, _ := w.GetRowHeight(sheet, 6); height <= 30 {
		t.Fatal("long certificate source narrative has no room to wrap")
	}
	merges, err := w.GetMergeCells(sheet)
	if err != nil || len(merges) != 2 {
		t.Fatalf("streamed source title merges=%v err=%v", merges, err)
	}
	assertMRBSourcePrintLayout(t, w, sheet, 5)
}

func TestMRBSurveySourceQuestionsKeepEqualWidthsAndOriginalAnswers(t *testing.T) {
	cols := []tableColumn{{"No. Order", "text"}}
	values := []any{"ORDER-SYNTHETIC"}
	for question := 1; question <= 19; question++ {
		cols = append(cols, tableColumn{fmt.Sprintf("P%d", question), "text"})
		values = append(values, fmt.Sprint(question))
	}
	data := newExplorationTable("Survei", "Tanggal", cols, []string{"No. Order"})
	addExplorationRow(data, "survey", "source", "ORDER-SYNTHETIC", "2026-08-06", values, nil)
	data.Query = url.Values{"view": {"survey"}}
	data.Chart = buildTableChart(data, "No. Order")
	items := []mrbAnalyticsTable{{Spec: mrbAnalyticsSpec{Sheet: "Survei SPARTA", Title: "Isian survei", Appendix: "Sumber Survei"}, Data: data}}
	w, err := standardMRBReport(mrbBook{}, mrbPerformanceData{}, nil, items)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	rows, err := w.GetRows("Sumber Survei")
	if err != nil || len(rows) < 7 {
		t.Fatalf("survey source rows=%d err=%v", len(rows), err)
	}
	questions := 0
	for i, label := range rows[5] {
		for question := 1; question <= 19; question++ {
			if label != fmt.Sprintf("P%d", question) {
				continue
			}
			column := mrbColName(i + 1)
			width, _ := w.GetColWidth("Sumber Survei", column)
			value, _ := w.GetCellValue("Sumber Survei", column+"7", excelize.Options{RawCellValue: true})
			if width != 10 || value != fmt.Sprint(question) {
				t.Fatalf("%s: width=%v value=%q", label, width, value)
			}
			questions++
		}
	}
	if questions != 19 {
		t.Fatalf("retained %d of 19 survey answers", questions)
	}
	assertMRBSourcePrintLayout(t, w, "Sumber Survei", 6)
}

func assertMRBSourcePrintLayout(t *testing.T, w *excelize.File, sheet string, headerRow int) {
	t.Helper()
	layout, err := w.GetPageLayout(sheet)
	if err != nil || layout.Orientation == nil || *layout.Orientation != "landscape" || layout.FitToWidth == nil || *layout.FitToWidth != 0 || layout.AdjustTo == nil || *layout.AdjustTo != 100 {
		t.Fatalf("source appendix can be shrunk to one page: %+v err=%v", layout, err)
	}
	props, err := w.GetSheetProps(sheet)
	// Excel omits an explicitly false fitToPage attribute on some streamed
	// sheets. Both omitted and false mean native-scale printing; the page
	// layout above separately verifies scale=100 and fitToWidth=0.
	if err != nil || props.FitToPage != nil && *props.FitToPage {
		t.Fatalf("source appendix still fits all columns on one page: %+v err=%v", props, err)
	}
	for _, name := range w.GetDefinedName() {
		if name.Scope == sheet && name.Name == "_xlnm.Print_Titles" && name.RefersTo == fmt.Sprintf("'%s'!$%d:$%d", sheet, headerRow, headerRow) {
			return
		}
	}
	t.Fatal("source header is not repeated on printed pages")
}

func TestMRBChartsUseFinalColumnWidthsAndStayInsidePrintArea(t *testing.T) {
	w := excelize.NewFile()
	defer w.Close()
	sheet := "Sheet1"
	b := &mrbReport{w: w, values: map[string]map[string]*reportCell{}, next: map[string]int{}, widths: map[string][]float64{}, styles: map[string]int{}}
	b.makeStyles()
	start, end := b.table(sheet, "Bagian pertama", []string{"Kategori", "Total"}, []float64{20, 20}, [][]any{{"A", 5}})
	chart := excelize.Chart{Type: excelize.Bar, Dimension: excelize.ChartDimension{Width: 760, Height: 600}, Series: []excelize.ChartSeries{{Categories: fmt.Sprintf("'%s'!$B$%d:$B$%d", sheet, start, end), Values: fmt.Sprintf("'%s'!$C$%d:$C$%d", sheet, start, end)}}}
	b.chart(sheet, "B10", 10, &chart)
	b.next[sheet] = 10 + mrbChartRows(&chart) + 1
	// The next table widens a column that is shared with the earlier drawing.
	b.table(sheet, "Bagian berikutnya", []string{"Kategori", "Total"}, []float64{62, 24}, [][]any{{"B", 7}})
	b.finish()
	if b.err != nil {
		t.Fatal(b.err)
	}
	buffer, err := w.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		t.Fatal(err)
	}
	type marker struct {
		Column int   `xml:"col"`
		Offset int64 `xml:"colOff"`
		Row    int   `xml:"row"`
	}
	for _, file := range z.File {
		if file.Name != "xl/drawings/drawing1.xml" {
			continue
		}
		r, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		var drawing struct {
			Anchors []struct {
				From marker `xml:"from"`
				To   marker `xml:"to"`
			} `xml:"twoCellAnchor"`
		}
		if err := xml.Unmarshal(raw, &drawing); err != nil || len(drawing.Anchors) != 1 {
			t.Fatalf("chart drawing missing: err=%v", err)
		}
		anchor := drawing.Anchors[0]
		pixels := float64(anchor.To.Offset-anchor.From.Offset) / 9525
		for col := anchor.From.Column; col < anchor.To.Column; col++ {
			width, _ := w.GetColWidth(sheet, mrbColName(col+1))
			pixels += math.Floor(width*8 + 0.5)
		}
		if math.Abs(pixels-760) > 1 || anchor.To.Row >= 10+mrbChartRows(&chart) {
			t.Fatalf("chart stretched or exceeds its reserved rows: width=%v anchor=%+v", pixels, anchor)
		}
		for _, name := range w.GetDefinedName() {
			if name.Scope != sheet || name.Name != "_xlnm.Print_Area" {
				continue
			}
			endCell := strings.ReplaceAll(strings.Split(name.RefersTo, ":")[1], "$", "")
			col, _, err := excelize.CellNameToCoordinates(endCell)
			if err != nil || col <= anchor.To.Column {
				t.Fatalf("print area cuts the chart: %s err=%v", name.RefersTo, err)
			}
			return
		}
		t.Fatal("chart print area is missing")
	}
	t.Fatal("chart was not written")
}
