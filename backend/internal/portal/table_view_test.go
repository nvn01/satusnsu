package portal

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Test fixtures use the same normalizer as database rows.
type tableSourceResponse struct {
	Total   int
	Columns []string
	Records []map[string]any
}

func normalizeTable(view string, query url.Values, source tableSourceResponse) *tableData {
	data, normalize := tableNormalizer(view, query, source.Columns)
	for _, record := range source.Records {
		data.Records = append(data.Records, normalize(record))
	}
	return data
}

func TestTableSourceIdentitiesAndEmptyFilters(t *testing.T) {
	source := tableSourceResponse{Records: []map[string]any{
		{"certificate": "A", "requestId": "first", "authorized": "2026-06-01"},
		{"certificate": "A", "requestId": "first", "authorized": "2026-06-01"},
		{"certificate": "B", "requestId": "second"},
	}}
	history := normalizeTable("history", url.Values{}, source)
	first := history.Records[0].ID
	if !strings.HasSuffix(first, ":1") || history.Records[1].ID != strings.TrimSuffix(first, ":1")+":2" {
		t.Fatal("duplicate source rows lost their distinct stable IDs")
	}
	filterTable(history, "  ", "", "")
	if history.Total != 3 || history.Undated != 1 || history.Records[0].ID != first {
		t.Fatal("empty filter changed rows or undated count")
	}
	certificates := normalizeTable("history", url.Values{"view": {"history"}, "metric": {serviceCertificateMetric}}, source)
	if certificates.Records[2].ID != "certificate:second" {
		t.Fatal("certificate source key changed")
	}
	mrq := normalizeTable("mrq", url.Values{}, tableSourceResponse{
		Columns: []string{"Status"},
		Records: []map[string]any{{"id": "mrq:1", "cells": []any{"recorded"}, "details": nil}},
	})
	if mrq.Records[0].ID != "mrq:1" || len(mrq.Records[0].Details) != 0 {
		t.Fatal("MRQ identity or optional details changed")
	}
}

func TestTablePageSizesDoNotExposeCompleteMode(t *testing.T) {
	for input, expected := range map[string]int{"": 10, "5": 5, "10": 10, "25": 25, "50": 50, "100": 100, "100000": 10, "-1": 10, "all": 10} {
		request := httptest.NewRequest("GET", "/?pageSize="+input, nil)
		if got := recordPageSize(request); got != expected {
			t.Fatalf("pageSize %q: got %d, want %d", input, got, expected)
		}
	}
}

func testTableData(t *testing.T) *tableData {
	t.Helper()
	source := tableSourceResponse{Total: 3, Records: []map[string]any{
		{"certificate": "S.26-001", "order": "E-26-001", "division": "massa", "customer": "Kantor, A", "instrument": "Load Cell", "authorized": "2026-09-07T00:00:00Z", "registered": "2026-03-07T00:00:00Z", "durationDays": float64(184), "brand": "Merek Satu", "sourceRow": float64(1)},
		{"certificate": "S.26-002", "order": "E-26-002", "division": "massa", "customer": "=Kantor", "instrument": "Load Cell", "authorized": "2026-09-08T00:00:00Z", "durationDays": float64(10), "sourceRow": float64(2)},
		{"certificate": "S.26-003", "order": "E-26-003", "division": "panjang", "customer": "Kantor B", "instrument": "Scale", "authorized": nil, "durationDays": float64(0), "sourceRow": float64(3)},
	}}
	data := normalizeTable("sparta", url.Values{}, source)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bidang")
	data.Metrics = tableMetrics(data)
	return data
}

func TestTableFiltersEveryVisibleAndDetailField(t *testing.T) {
	for search, expected := range map[string]int{"massa": 2, "PANJANG": 1, "Merek Satu": 1, "2026-09-08": 1, "Load Cell": 2} {
		data := testTableData(t)
		filterTable(data, search, "", "")
		if data.Total != expected {
			t.Fatalf("search %q: got %d rows, want %d", search, data.Total, expected)
		}
	}
	data := testTableData(t)
	filterTable(data, "massa", "2026-09-07", "2026-09-08")
	if data.Total != 2 {
		t.Fatal("date boundaries must be inclusive")
	}
	data = testTableData(t)
	filterTable(data, "", "2026-09-08", "2026-09-08")
	if data.Total != 1 || data.Records[0].Cells[0] != "S.26-002" {
		t.Fatal("single date must select that day only, excluding unknown dates")
	}
}

func TestTableCSVUsesAllFilteredRowsAndEscapesText(t *testing.T) {
	data := testTableData(t)
	data.Page, data.PageSize = 3, 1
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(output), "\xef\xbb\xbf")))
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 || rows[1][3] != "Kantor, A" || rows[2][3] != "'=Kantor" {
		t.Fatalf("CSV did not preserve all rows/quoted text: %v", rows)
	}
}

func TestTableFiltersIndependentDateEndpoints(t *testing.T) {
	for _, test := range []struct {
		name, from, to string
		want           []string
	}{
		{"start only", "2026-09-08", "", []string{"S.26-002"}},
		{"end only", "", "2026-09-07", []string{"S.26-001"}},
		{"inclusive start", "2026-09-07", "", []string{"S.26-001", "S.26-002"}},
		{"inclusive end", "", "2026-09-08", []string{"S.26-001", "S.26-002"}},
		{"equal endpoints", "2026-09-08", "2026-09-08", []string{"S.26-002"}},
		{"no dates", "", "", []string{"S.26-001", "S.26-002", "S.26-003"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := testTableData(t)
			filterTable(data, "", test.from, test.to)
			if data.Total != len(test.want) {
				t.Fatalf("got %d rows, want %d", data.Total, len(test.want))
			}
			for i, certificate := range test.want {
				if data.Records[i].Cells[0] != certificate {
					t.Fatalf("row %d: got %v, want %s", i, data.Records[i].Cells[0], certificate)
				}
			}
		})
	}
	api := &spartaAPI{}
	_, status, err := api.loadTable(httptest.NewRequest("GET", "/?view=sparta&from=2026-09-08&to=2026-09-07", nil))
	if status != 400 || err == nil {
		t.Fatal("reversed endpoints must be rejected before loading source rows")
	}
}

func TestExcelNativeChartRecalculatesFromData(t *testing.T) {
	data := testTableData(t)
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	if sheets := workbook.GetSheetList(); len(sheets) != 2 || sheets[0] != "Data" || sheets[1] != "Diagram" {
		t.Fatalf("unexpected sheets: %v", sheets)
	}
	formula, err := workbook.GetCellFormula("Diagram", "B2")
	if err != nil || !strings.Contains(formula, "COUNTIF('Data'!") {
		t.Fatalf("chart must calculate from data: %s, %v", formula, err)
	}
	value, err := workbook.CalcCellValue("Diagram", "B2", excelize.Options{RawCellValue: true})
	if err != nil || value != "2" {
		t.Fatalf("initial chart count: %s %v", value, err)
	}
	if err := workbook.SetCellValue("Data", "C4", "Massa"); err != nil {
		t.Fatal(err)
	}
	value, err = workbook.CalcCellValue("Diagram", "B2", excelize.Options{RawCellValue: true})
	if err != nil || value != "3" {
		t.Fatalf("editing Data must recalculate chart: %s %v", value, err)
	}
	typeOfDate, err := workbook.GetCellType("Data", "F2")
	if err != nil || typeOfDate != excelize.CellTypeNumber && typeOfDate != excelize.CellTypeUnset {
		t.Fatalf("date must be stored as a numeric Excel date: %v %v", typeOfDate, err)
	}
	rawDate, err := workbook.GetCellValue("Data", "F2", excelize.Options{RawCellValue: true})
	serial, parseError := strconv.ParseFloat(rawDate, 64)
	if err != nil || parseError != nil || serial < 40000 {
		t.Fatalf("date must have a numeric serial: %q %v", rawDate, err)
	}
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		t.Fatal(err)
	}
	chartFound := false
	for _, file := range archive.File {
		if file.Name == "xl/charts/chart1.xml" {
			reader, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			content, err := io.ReadAll(reader)
			reader.Close()
			if err != nil {
				t.Fatal(err)
			}
			decoder := xml.NewDecoder(bytes.NewReader(content))
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				if start, ok := token.(xml.StartElement); ok && start.Name.Local == "f" {
					var formula string
					if err := decoder.DecodeElement(&formula, &start); err != nil {
						t.Fatal(err)
					}
					if strings.Contains(formula, "Diagram!$B$2:$B$3") || strings.Contains(formula, "'Diagram'!$B$2:$B$3") {
						chartFound = true
					}
				}
			}
		}
	}
	if !chartFound {
		t.Fatal("saved export must contain a native chart referencing the formula sheet")
	}
}

func TestExcelBillingSumAndWildcardCategories(t *testing.T) {
	data := &tableData{Title: "Tagihan", DateLabel: "Tanggal bayar", Columns: []tableColumn{{"No. Order", "text"}, {"Pelanggan", "text"}, {"Nilai Tagihan", "currency"}}, AmountCol: 2, DateCol: -1, Records: []tableRow{
		{ID: "1", Cells: []any{"E-1", "Nama*?", float64(200)}, Groups: map[string]string{"Pelanggan": "Nama*?"}},
		{ID: "2", Cells: []any{"E-2", "Nama*?", float64(300)}, Groups: map[string]string{"Pelanggan": "Nama*?"}},
		{ID: "3", Cells: []any{"E-3", "NamaXY", float64(999)}, Groups: map[string]string{"Pelanggan": "NamaXY"}},
	}}
	data.Total = len(data.Records)
	data.Chart = buildTableChart(data, "Pelanggan")
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	value, err := workbook.CalcCellValue("Diagram", "B3", excelize.Options{RawCellValue: true})
	if err != nil || value != "500" {
		t.Fatalf("SUMIF must treat wildcard characters as literal customer text: %s %v", value, err)
	}
}

func TestChartRemainderPreservesTotals(t *testing.T) {
	data := &tableData{Title: "Catatan", AmountCol: -1, Records: []tableRow{}}
	for _, label := range strings.Split("a b c d e f g h i j k l m n o", " ") {
		data.Records = append(data.Records, tableRow{Groups: map[string]string{"Pelanggan": label}})
	}
	chart := buildTableChart(data, "Pelanggan")
	var total float64
	for _, point := range chart.Points {
		total += point.Value
	}
	if len(chart.Points) != 13 || !chart.Points[12].Remainder || total != 15 {
		t.Fatal("top groups must retain all remaining rows in the final group")
	}
}

func TestExcelPreservesSourceCategoryCaseAndSpacing(t *testing.T) {
	data := &tableData{Title: "Kategori sumber", DateLabel: "Tanggal bayar", Columns: []tableColumn{{"No. Order", "text"}, {"Pelanggan", "text"}, {"Nilai Tagihan", "currency"}}, AmountCol: 2, DateCol: -1}
	for i, label := range []string{"Kalibrator", "kalibrator", "Kalibrator ", ">Nama*?"} {
		data.Records = append(data.Records, tableRow{ID: strconv.Itoa(i), Cells: []any{strconv.Itoa(i), label, float64((i + 1) * 100)}, Groups: map[string]string{"Pelanggan": label}})
	}
	data.Total = len(data.Records)
	data.Chart = buildTableChart(data, "Pelanggan")
	if len(data.Chart.Points) != 4 {
		t.Fatal("source category spelling must remain separate")
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	for i, point := range data.Chart.Points {
		cell := "B" + strconv.Itoa(i+2)
		value, err := workbook.CalcCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != strconv.FormatFloat(point.Value, 'f', -1, 64) {
			t.Fatalf("category %q: got %s %v, want %v", point.Label, value, err, point.Value)
		}
	}
	if err := workbook.SetCellValue("Data", "B2", "kalibrator"); err != nil {
		t.Fatal(err)
	}
	for i, point := range data.Chart.Points {
		if point.Label == "kalibrator" {
			value, err := workbook.CalcCellValue("Diagram", "B"+strconv.Itoa(i+2), excelize.Options{RawCellValue: true})
			if err != nil || value != "300" {
				t.Fatalf("editing source case must recalculate: %s %v", value, err)
			}
		}
	}
}

func workbookExportParts(t *testing.T, workbook *excelize.File) map[string][]byte {
	t.Helper()
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string][]byte{}
	for _, part := range archive.File {
		reader, err := part.Open()
		if err != nil {
			t.Fatal(err)
		}
		parts[part.Name], err = io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	return parts
}

func TestExcelUsesPlainBorderedCells(t *testing.T) {
	workbook, err := excelTableWorkbook(testTableData(t))
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	if header, err := workbook.GetCellValue("Data", "A1"); err != nil || header != "No. Sertifikat" {
		t.Fatalf("first row must be the column header: %q %v", header, err)
	}
	if first, err := workbook.GetCellValue("Data", "A2"); err != nil || first != "S.26-001" {
		t.Fatalf("data must start on row 2: %q %v", first, err)
	}
	for _, cell := range []string{"A1", "A2", "F2"} {
		id, err := workbook.GetCellStyle("Data", cell)
		if err != nil {
			t.Fatal(err)
		}
		style, err := workbook.GetStyle(id)
		if err != nil {
			t.Fatal(err)
		}
		if style.Font == nil || style.Font.Color != "000000" || style.Font.Bold != (cell == "A1") || style.Fill.Pattern != 0 || style.Alignment != nil && style.Alignment.WrapText {
			t.Fatalf("%s must use plain black text without fill or wrapping: %+v", cell, style)
		}
		borders := 0
		for _, border := range style.Border {
			if border.Style > 0 {
				borders++
				if border.Color != "000000" || border.Style != 1 {
					t.Fatalf("unexpected border: %+v", border)
				}
			}
		}
		if borders != 4 {
			t.Fatalf("%s must have four thin borders", cell)
		}
	}
	parts := workbookExportParts(t, workbook)
	for _, name := range []string{"xl/worksheets/sheet1.xml", "xl/worksheets/sheet2.xml"} {
		for _, unwanted := range []string{"<pane", "<autoFilter", "<tableParts", "<mergeCell"} {
			if bytes.Contains(parts[name], []byte(unwanted)) {
				t.Fatalf("%s must not contain %s", name, unwanted)
			}
		}
	}
}

func TestExcelSavedChartHasNumericResultsAndInitialPoints(t *testing.T) {
	for _, kind := range []string{"bar", "column", "doughnut", "map"} {
		t.Run(kind, func(t *testing.T) {
			data := testTableData(t)
			data.Records[0].Cells[2] = "Massa & <ukur>"
			data.Records[0].Groups["Bidang"] = "Massa & <ukur>"
			data.Chart = buildTableChart(data, "Bidang")
			data.Chart.Type = kind
			workbook, err := excelTableWorkbook(data)
			if err != nil {
				t.Fatal(err)
			}
			defer workbook.Close()
			parts := workbookExportParts(t, workbook)
			var sheet struct {
				Cells []struct {
					Address string `xml:"r,attr"`
					Type    string `xml:"t,attr"`
					Formula string `xml:"f"`
					Value   string `xml:"v"`
				} `xml:"sheetData>row>c"`
			}
			if err := xml.Unmarshal(parts["xl/worksheets/sheet2.xml"], &sheet); err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, cell := range sheet.Cells {
				if cell.Formula == "" {
					continue
				}
				index, err := strconv.Atoi(strings.TrimPrefix(cell.Address, "B"))
				if err != nil || cell.Type != "n" || cell.Value != strconv.FormatFloat(data.Chart.Points[index-2].Value, 'f', -1, 64) {
					t.Fatalf("saved formula result must be numeric: %+v", cell)
				}
				found++
			}
			if found != len(data.Chart.Points) {
				t.Fatal("missing saved diagram results")
			}
			decoder := xml.NewDecoder(bytes.NewReader(parts["xl/charts/chart1.xml"]))
			caches := 0
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				start, ok := token.(xml.StartElement)
				if !ok || start.Name.Local != "numCache" && start.Name.Local != "strCache" {
					continue
				}
				var cache struct {
					Count struct {
						Value int `xml:"val,attr"`
					} `xml:"ptCount"`
					Points []struct {
						Index int    `xml:"idx,attr"`
						Value string `xml:"v"`
					} `xml:"pt"`
				}
				if err := decoder.DecodeElement(&cache, &start); err != nil {
					t.Fatal(err)
				}
				if cache.Count.Value != len(data.Chart.Points) || len(cache.Points) != len(data.Chart.Points) {
					t.Fatalf("initial chart cache must contain every point: %+v", cache)
				}
				for index, point := range cache.Points {
					expected := data.Chart.Points[index].Label
					if start.Name.Local == "numCache" {
						expected = strconv.FormatFloat(data.Chart.Points[index].Value, 'f', -1, 64)
					}
					if point.Index != index || point.Value != expected {
						t.Fatalf("initial chart point: %+v, want %q", point, expected)
					}
				}
				caches++
			}
			if caches != 2 {
				t.Fatal("saved native chart must have numeric and category caches")
			}
		})
	}
}
