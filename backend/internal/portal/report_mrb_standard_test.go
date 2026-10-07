package portal

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestMRBCertificateYearBlocksKeepNumbersMissingPeriodsAndPercentagePrecision(t *testing.T) {
	source := mrbBook{"Rekap Rincian sertifikat ": {
		4:  {Cells: map[string]any{"B": "M", "D": float64(39), "P": float64(647)}},
		15: {Cells: map[string]any{"B": "M", "C": float64(600), "D": float64(52), "P": float64(690), "Q": float64(115)}},
		16: {Cells: map[string]any{"B": "P", "C": float64(410), "P": float64(431), "Q": float64(105.121951219512)}},
		25: {Cells: map[string]any{"B": "M", "C": float64(640), "D": float64(34), "K": float64(55), "P": float64(441), "R": float64(435), "S": float64(6), "T": float64(98.6394557823129)}},
	}}
	w, err := standardMRBReport(source, mrbPerformanceData{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	sheet := "Rekap Rincian Sertifikat"
	for _, tc := range []struct{ cell, want string }{{"B5", "Sertifikat bulanan MRB • 2024"}, {"B24", "Sertifikat bulanan MRB • 2025"}, {"B43", "Sertifikat bulanan MRB • 2026"}, {"C7", "39"}, {"O26", "690"}, {"J45", "55"}, {"K45", ""}, {"K50", ""}, {"C54", "640"}, {"C57", "435"}, {"C58", "6"}} {
		got, err := w.GetCellValue(sheet, tc.cell, excelize.Options{RawCellValue: true})
		if err != nil || got != tc.want {
			t.Fatalf("%s=%q want=%q err=%v", tc.cell, got, tc.want, err)
		}
	}
	for _, tc := range []struct {
		cell string
		want float64
	}{{"C37", 1.15}, {"D37", 1.05121951219512}, {"C59", .986394557823129}} {
		got, err := w.GetCellValue(sheet, tc.cell, excelize.Options{RawCellValue: true})
		value, parseErr := strconv.ParseFloat(got, 64)
		if err != nil || parseErr != nil || math.Abs(value-tc.want) > 1e-12 {
			t.Fatalf("percentage %s=%q want=%v", tc.cell, got, tc.want)
		}
		id, _ := w.GetCellStyle(sheet, tc.cell)
		style, _ := w.GetStyle(id)
		if style.CustomNumFmt == nil || *style.CustomNumFmt != "0.0%" || style.Alignment.WrapText {
			t.Fatalf("percentage display can wrap or lose its meaning: %+v", style)
		}
	}
	for _, row := range []int{7, 26, 45, 37, 59} {
		height, _ := w.GetRowHeight(sheet, row)
		if height > 21 {
			t.Fatalf("numeric row %d inflated to %v", row, height)
		}
	}
	for _, tc := range []struct{ sheet, cell, color string }{{sheet, "B5", "C6E0B4"}, {sheet, "C7", "FCE4D6"}, {"Sertifikat", "C7", "FCE4D6"}, {"ROADMAP", "E6", "EAE4D7"}} {
		id, _ := w.GetCellStyle(tc.sheet, tc.cell)
		style, _ := w.GetStyle(id)
		if len(style.Fill.Color) == 0 || style.Fill.Color[0] != tc.color {
			t.Fatalf("unexpected report palette on %s!%s: %+v", tc.sheet, tc.cell, style.Fill)
		}
		if tc.cell != "B5" {
			for _, border := range style.Border {
				if border.Style != 1 || border.Color != "000000" {
					t.Fatalf("unexpected numeric/narrative grid: %+v", style.Border)
				}
			}
		}
	}
}

func TestStandardMRBReportScopeAndMissingPeriods(t *testing.T) {
	source := mrbBook{
		"PNBP Per Lab": {6: {Cells: map[string]any{"B": "Januari", "C": "Rp 100", "D": "Rp 200", "I": "Rp 9999"}}, 28: {Cells: map[string]any{"B": "Januari", "C": float64(10), "D": float64(20), "I": float64(9999)}}},
		"Sertifikat":   {5: {Cells: map[string]any{"C": "M", "E": float64(3), "I": float64(6)}}, 11: {Cells: map[string]any{"C": "PR", "I": float64(999)}}},
		"SDM":          {5: {Cells: map[string]any{"C": "Direktur", "F": float64(1)}}, 6: {Cells: map[string]any{"C": "Tim Massa", "D": float64(1), "E": float64(2), "F": float64(3)}}},
	}
	items := []reportCertificate{{Fact: map[string]any{"kode_direktorat": "SNSU_MRB", "nomor_sertifikat": "S.26-1"}}, {Fact: map[string]any{"kode_direktorat": "SNSU_TK", "nomor_sertifikat": "S.26-999"}}}
	w, err := standardMRBReport(source, mrbPerformanceData{}, items)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, sheet := range w.GetSheetList() {
		if sheet == "Baris Rekap MRB" {
			t.Fatal("unrequested source-cell appendix retained")
		}
		panes, err := w.GetPanes(sheet)
		if err != nil || panes.Freeze || panes.Split || panes.XSplit != 0 || panes.YSplit != 0 {
			t.Fatalf("sticky or split panes on %s: %+v err=%v", sheet, panes, err)
		}
	}
	for _, tc := range []struct {
		sheet, col string
		max        float64
	}{{"ROADMAP", "B", 22}, {"ROADMAP", "E", 80}, {"Rekap Rincian Sertifikat", "E", 8}} {
		width, err := w.GetColWidth(tc.sheet, tc.col)
		if err != nil || width > tc.max {
			t.Fatalf("oversized column %s!%s=%v err=%v", tc.sheet, tc.col, width, err)
		}
	}
	for _, tc := range []struct{ sheet, cell, want string }{{"PNBP Per Lab", "H7", "300"}, {"PNBP Per Lab", "H23", "30"}, {"PNBP Per Lab", "H24", ""}, {"SDM", "G13", "7"}, {"Sertifikat", "G12", "6"}, {"Sertifikat", "H12", ""}} {
		v, err := w.GetCellValue(tc.sheet, tc.cell, excelize.Options{RawCellValue: true})
		if err != nil || v != tc.want {
			t.Fatalf("%s!%s=%q want=%q err=%v", tc.sheet, tc.cell, v, tc.want, err)
		}
	}
	rows, err := w.GetRows("Sumber Sertifikat")
	if err != nil || len(rows) != 6 {
		t.Fatalf("MRB source rows=%d err=%v", len(rows), err)
	}
	for _, sheet := range []string{"Rekap PNBP", "PNBP Per Lab", "Sertifikat", "CMC Submission", "Sumber Sertifikat"} {
		rows, err := w.GetRows(sheet)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			for _, v := range row {
				if v == "SNSU_TK" || v == "S.26-999" || v == "9999" || v == "PR" {
					t.Fatalf("TK value retained in %s: %q", sheet, v)
				}
			}
		}
	}
	buffer, err := w.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(buffer.Bytes(), []byte("WEBSERVICE")) {
		t.Fatal("unexpected executable external formula")
	}
}

func TestMRBSummaryChartsKeepSeparateDrawingBounds(t *testing.T) {
	data := mrbPerformanceData{}
	for _, id := range []string{"personnel", "gender", "education", "positions"} {
		data.Charts = append(data.Charts, mrbPlot{ID: id, Title: id, Categories: []string{"Massa", "Panjang"}, Series: []mrbSeries{{Label: "Jumlah", Color: "056992", Values: []*float64{mrbPointer(5), mrbPointer(3)}}}})
	}
	w, err := standardMRBReport(mrbBook{}, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	buffer, err := w.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		t.Fatal(err)
	}
	type marker struct {
		Col int `xml:"col"`
		Row int `xml:"row"`
	}
	for _, file := range z.File {
		if !strings.HasPrefix(file.Name, "xl/drawings/drawing") || !strings.HasSuffix(file.Name, ".xml") {
			continue
		}
		r, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(r)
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
		if err := xml.Unmarshal(content, &drawing); err != nil {
			t.Fatal(err)
		}
		if len(drawing.Anchors) != 4 || drawing.Anchors[0].From.Row != 15 {
			continue
		}
		for i, anchor := range drawing.Anchors {
			if i%2 == 0 && anchor.To.Col >= drawing.Anchors[i+1].From.Col {
				t.Fatalf("left chart overlaps right chart: %+v", drawing.Anchors)
			}
			if anchor.To.Row >= anchor.From.Row+21 {
				t.Fatalf("chart exceeds its row allocation: %+v", anchor)
			}
		}
		return
	}
	t.Fatal("missing four summary chart drawings")
}

func TestMRBScopedPlotsDoNotMutateDashboard(t *testing.T) {
	p := mrbPlot{ID: "cmc-count", Categories: []string{"MRQ", "L", "AUV", "QM", "RI", "EM"}, Series: []mrbSeries{{Label: "2026", Values: []*float64{mrbPointer(40), mrbPointer(8), mrbPointer(27), mrbPointer(12), mrbPointer(0), mrbPointer(24)}}}}
	scoped := mrbScopedPlot(p)
	if len(scoped.Categories) != 4 || len(scoped.Series[0].Values) != 4 || *scoped.Series[0].Values[2] != 27 {
		t.Fatalf("MRB scope: %+v", scoped)
	}
	if len(p.Categories) != 6 || len(p.Series[0].Values) != 6 {
		t.Fatal("export mutated root chart")
	}
}

func TestMRBPlanningPreservesUnfilledSchedulesAndComponentScores(t *testing.T) {
	source := mrbBook{
		"ROADMAP": {6: {Cells: map[string]any{"B": "MASSA", "K": "Kalibrasi pipet", "L": float64(2), "P": float64(4)}}},
		"Rekal": {
			7: {Cells: map[string]any{"Q": "MASSA", "R": "Standar pertama", "X": float64(100), "AA": float64(200)}},
			8: {Cells: map[string]any{"R": "Standar tanpa jadwal"}},
		},
	}
	w, err := standardMRBReport(source, mrbPerformanceData{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	rows, err := w.GetRows("Rekal")
	if err != nil {
		t.Fatal(err)
	}
	start := -1
	for i, row := range rows {
		if len(row) > 1 && row[1] == "Jadwal dan estimasi rekalibrasi 2023–2030 • per standar dan tahun terisi" {
			start = i + 2
		}
	}
	if start < 0 || len(rows) <= start+2 {
		t.Fatal("missing rekalibration schedule")
	}
	for i, want := range []struct{ year, lab, value string }{{"2023", "MASSA", "100"}, {"2026", "MASSA", "200"}, {"", "MASSA", ""}} {
		r := rows[start+i]
		if len(r) < 4 || r[1] != want.year || r[2] != want.lab {
			t.Fatalf("schedule row %d: %v", i, r)
		}
		value := ""
		if len(r) > 5 {
			value = r[5]
		}
		if value != want.value {
			t.Fatalf("schedule value %d=%q want=%q", i, value, want.value)
		}
	}
	rows, err = w.GetRows("ROADMAP")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if len(row) > 4 && row[3] == "Total bobot" && row[4] == "Kalibrasi pipet" {
			if row[2] != "6" {
				t.Fatalf("source component total=%q want=6", row[2])
			}
			return
		}
	}
	t.Fatal("missing roadmap component total")
}
