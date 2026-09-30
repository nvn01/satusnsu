package portal

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func tableExportRows(data *tableData) ([]tableColumn, [][]any) {
	columns := append([]tableColumn{}, data.Columns...)
	known := map[string]bool{}
	for _, column := range columns {
		known[column.Label] = true
	}
	for _, row := range data.Records {
		for _, field := range row.Details {
			if !known[field.Label] {
				columns = append(columns, tableColumn{field.Label, tableColumnType(field.Label)})
				known[field.Label] = true
			}
		}
	}
	columns = append(columns, tableColumn{"Tabel Sumber", "text"}, tableColumn{"ID / Baris Sumber", "text"})
	rows := make([][]any, 0, len(data.Records))
	for _, row := range data.Records {
		values := append([]any{}, row.Cells...)
		details := map[string]string{}
		for _, field := range row.Details {
			details[field.Label] = field.Value
		}
		for _, column := range columns[len(data.Columns) : len(columns)-2] {
			values = append(values, details[column.Label])
		}
		values = append(values, row.SourceTable, row.SourceID)
		rows = append(rows, values)
	}
	return columns, rows
}

func tableCSV(data *tableData) ([]byte, error) {
	columns, rows := tableExportRows(data)
	var output bytes.Buffer
	output.WriteString("\xef\xbb\xbf")
	writer := csv.NewWriter(&output)
	header := make([]string, len(columns))
	for i, column := range columns {
		header[i] = column.Label
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}
	for _, row := range rows {
		values := make([]string, len(row))
		for i, value := range row {
			values[i] = textValue(value)
			if columns[i].Type == "text" {
				trimmed := strings.TrimLeft(values[i], " \t\r\n")
				if strings.HasPrefix(trimmed, "=") || strings.HasPrefix(trimmed, "+") || strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "@") {
					values[i] = "'" + values[i]
				}
			}
		}
		if err := writer.Write(values); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return output.Bytes(), writer.Error()
}

func excelTableWorkbook(data *tableData, chartImages ...[]byte) (*excelize.File, error) {
	workbook := excelize.NewFile()
	var firstError error
	check := func(err error) {
		if err != nil && firstError == nil {
			firstError = err
		}
	}
	check(workbook.SetSheetName("Sheet1", "Data"))
	_, err := workbook.NewSheet("Diagram")
	check(err)
	columns, rows := tableExportRows(data)
	originalGroupCol := -1
	for i, column := range columns {
		if column.Label == data.Chart.Group {
			originalGroupCol = i
		}
	}
	groupCol := len(columns)
	columns = append(columns, tableColumn{"Kelompok Diagram (" + data.Chart.Group + ")", "text"})
	codeCol := len(columns)
	columns = append(columns, tableColumn{"Kode Diagram", "number"})
	groupLetter, err := excelize.ColumnNumberToName(groupCol + 1)
	check(err)
	codeLetter, err := excelize.ColumnNumberToName(codeCol + 1)
	check(err)
	lastLetter, err := excelize.ColumnNumberToName(len(columns))
	check(err)
	dateFormat, currencyFormat, numberFormat := "dd mmm yyyy", `"Rp" #,##0`, "#,##0"
	borders := []excelize.Border{{Type: "top", Color: "D8E3ED", Style: 1}, {Type: "bottom", Color: "D8E3ED", Style: 1}, {Type: "left", Color: "D8E3ED", Style: 1}, {Type: "right", Color: "D8E3ED", Style: 1}}
	base := excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11, Color: "173D52"}, Border: borders, Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}}
	styleIDs := map[string]int{}
	for _, kind := range []string{"text", "date", "currency", "number"} {
		style := base
		switch kind {
		case "date":
			style.CustomNumFmt = &dateFormat
		case "currency":
			style.CustomNumFmt = &currencyFormat
		case "number":
			style.CustomNumFmt = &numberFormat
		}
		id, err := workbook.NewStyle(&style)
		check(err)
		styleIDs[kind] = id
	}
	headerStyle, err := workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF", Family: "Calibri", Size: 11}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"168BD2"}}, Border: borders, Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}})
	check(err)
	titleStyle, err := workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 18, Color: "173D52", Family: "Calibri"}})
	check(err)
	check(workbook.SetCellValue("Data", "A1", data.Title))
	check(workbook.MergeCell("Data", "A1", lastLetter+"1"))
	check(workbook.SetCellStyle("Data", "A1", lastLetter+"1", titleStyle))
	filterDescription := fmt.Sprintf("Sumber: data.satusnsu.site · %d baris sesuai filter · tanggal: %s", data.Total, data.DateLabel)
	if q := data.Query.Get("q"); q != "" {
		filterDescription += " · cari: " + q
	}
	if from := data.Query.Get("from"); from != "" {
		filterDescription += " · " + from + " s.d. " + data.Query.Get("to")
	}
	check(workbook.SetCellValue("Data", "A2", filterDescription))
	check(workbook.MergeCell("Data", "A2", lastLetter+"2"))
	check(workbook.SetRowHeight("Data", 1, 28))
	check(workbook.SetRowHeight("Data", 4, 34))
	widths := make([]int, len(columns))
	for i, column := range columns {
		cell, err := excelize.CoordinatesToCellName(i+1, 4)
		check(err)
		check(workbook.SetCellValue("Data", cell, column.Label))
		widths[i] = max(12, utf8.RuneCountInString(column.Label)+2)
	}
	check(workbook.SetCellStyle("Data", "A4", lastLetter+"4", headerStyle))
	for rowIndex, values := range rows {
		rowNumber := rowIndex + 5
		if len(values) < len(columns) {
			group := data.Records[rowIndex].Groups[data.Chart.Group]
			if strings.TrimSpace(group) == "" || group == "–" {
				group = "Tidak tercatat"
			}
			code := 0
			for i, point := range data.Chart.Points {
				if !point.Remainder && point.Label == group {
					code = i + 1
					break
				}
			}
			values = append(values, group, code)
		}
		for colIndex, column := range columns {
			cell, err := excelize.CoordinatesToCellName(colIndex+1, rowNumber)
			check(err)
			value := values[colIndex]
			if column.Type == "date" {
				if day := tableDay(textValue(value)); day != "" {
					value, _ = time.Parse("2006-01-02", day)
				} else {
					value = nil
				}
			}
			if (column.Type == "currency" || column.Type == "number") && value != nil && textValue(value) != "" {
				value = tableNumber(value)
			}
			check(workbook.SetCellValue("Data", cell, value))
			check(workbook.SetCellStyle("Data", cell, cell, styleIDs[column.Type]))
			widths[colIndex] = max(widths[colIndex], min(utf8.RuneCountInString(textValue(values[colIndex]))+2, 52))
		}
		// Month/quarter helper values recalculate when the source date is edited.
		groupCell := fmt.Sprintf("%s%d", groupLetter, rowNumber)
		if originalGroupCol >= 0 && data.Chart.Group != "Triwulan" {
			originalCell, err := excelize.CoordinatesToCellName(originalGroupCol+1, rowNumber)
			check(err)
			formula := fmt.Sprintf(`IF(OR(TRIM(%s)="",%s="–"),"Tidak tercatat",%s)`, originalCell, originalCell, originalCell)
			check(workbook.SetCellDefault("Data", groupCell, textValue(values[groupCol])))
			check(workbook.SetCellFormula("Data", groupCell, formula))
		}
		if (data.Chart.Group == "Bulan" || data.Chart.Group == "Triwulan") && data.DateCol >= 0 {
			dateCell, err := excelize.CoordinatesToCellName(data.DateCol+1, rowNumber)
			check(err)
			formula := fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy-mm"),"Tanpa tanggal")`, dateCell, dateCell)
			if data.Chart.Group == "Triwulan" {
				formula = fmt.Sprintf(`IF(ISNUMBER(%s),"TW "&ROUNDUP(MONTH(%s)/3,0),"Tanpa tanggal")`, dateCell, dateCell)
			}
			check(workbook.SetCellDefault("Data", groupCell, data.Records[rowIndex].Groups[data.Chart.Group]))
			check(workbook.SetCellFormula("Data", groupCell, formula))
		}
		if data.Chart.Group == "Rentang durasi" {
			for i, column := range columns {
				if column.Label == "Durasi (hari)" {
					cell, err := excelize.CoordinatesToCellName(i+1, rowNumber)
					check(err)
					formula := fmt.Sprintf(`IF(%s<=30,"0–30 hari",IF(%s<=60,"31–60 hari",IF(%s<=90,"61–90 hari",IF(%s<=180,"91–180 hari",">180 hari"))))`, cell, cell, cell, cell)
					check(workbook.SetCellDefault("Data", groupCell, textValue(values[groupCol])))
					check(workbook.SetCellFormula("Data", groupCell, formula))
				}
			}
		}
		if data.Chart.Group == "Target selesai" && data.DateCol >= 0 {
			for i, column := range columns {
				if column.Label == "Target Selesai" {
					targetCell, err := excelize.CoordinatesToCellName(i+1, rowNumber)
					check(err)
					dateCell, err := excelize.CoordinatesToCellName(data.DateCol+1, rowNumber)
					check(err)
					formula := fmt.Sprintf(`IF(ISNUMBER(%s),IF(%s<=%s,"Sesuai target","Melewati target"),"Tanpa target")`, targetCell, dateCell, targetCell)
					check(workbook.SetCellDefault("Data", groupCell, textValue(values[groupCol])))
					check(workbook.SetCellFormula("Data", groupCell, formula))
				}
			}
		}
		// EXACT keeps source spelling, case, spaces and wildcard characters literal.
		// A numeric key lets COUNTIF/SUMIF count the same categories as the portal.
		codeFormula := "0"
		for i := len(data.Chart.Points) - 1; i >= 0; i-- {
			if !data.Chart.Points[i].Remainder {
				codeFormula = fmt.Sprintf(`IF(EXACT(%s,'Diagram'!$A$%d),%d,%s)`, groupCell, i+5, i+1, codeFormula)
			}
		}
		codeCell := fmt.Sprintf("%s%d", codeLetter, rowNumber)
		check(workbook.SetCellDefault("Data", codeCell, textValue(values[codeCol])))
		check(workbook.SetCellFormula("Data", codeCell, codeFormula))
	}
	for i, width := range widths {
		letter, err := excelize.ColumnNumberToName(i + 1)
		check(err)
		check(workbook.SetColWidth("Data", letter, letter, float64(min(width, 52))))
	}
	check(workbook.SetColVisible("Data", codeLetter, false))
	endRow := max(5, len(rows)+4)
	check(workbook.AutoFilter("Data", fmt.Sprintf("A4:%s%d", lastLetter, endRow), nil))
	check(workbook.SetPanes("Data", &excelize.Panes{Freeze: true, YSplit: 4, TopLeftCell: "A5", ActivePane: "bottomLeft"}))
	check(workbook.SetCellValue("Diagram", "A1", data.Chart.Title))
	check(workbook.MergeCell("Diagram", "A1", "J1"))
	check(workbook.SetCellStyle("Diagram", "A1", "J1", titleStyle))
	check(workbook.SetCellValue("Diagram", "A2", "Grafik Excel menghitung data pada sheet Data. Ubah nilai atau kategori di Data untuk memperbarui grafik."))
	check(workbook.MergeCell("Diagram", "A2", "J2"))
	check(workbook.SetCellValue("Diagram", "A4", data.Chart.GroupLabel))
	check(workbook.SetCellValue("Diagram", "B4", data.Chart.ValueLabel))
	check(workbook.SetCellStyle("Diagram", "A4", "B4", headerStyle))
	check(workbook.SetColWidth("Diagram", "A", "A", 42))
	check(workbook.SetColWidth("Diagram", "B", "B", 23))
	check(workbook.SetColWidth("Diagram", "C", "C", 3))
	check(workbook.SetColWidth("Diagram", "D", "M", 12))
	groupRange := fmt.Sprintf("'Data'!$%s$5:$%s$%d", codeLetter, codeLetter, endRow)
	amountRange := ""
	if data.AmountCol >= 0 {
		letter, err := excelize.ColumnNumberToName(data.AmountCol + 1)
		check(err)
		amountRange = fmt.Sprintf("'Data'!$%s$5:$%s$%d", letter, letter, endRow)
	}
	for i, point := range data.Chart.Points {
		number := i + 5
		labelCell, valueCell := fmt.Sprintf("A%d", number), fmt.Sprintf("B%d", number)
		check(workbook.SetCellValue("Diagram", labelCell, point.Label))
		formula := fmt.Sprintf("COUNTIF(%s,%d)", groupRange, i+1)
		if data.Chart.Currency {
			formula = fmt.Sprintf("SUMIF(%s,%d,%s)", groupRange, i+1, amountRange)
		}
		if point.Remainder {
			formula = fmt.Sprintf("COUNTA('Data'!$A$5:$A$%d)-SUM(B5:B%d)", endRow, number-1)
			if data.Chart.Currency {
				formula = fmt.Sprintf("SUM(%s)-SUM(B5:B%d)", amountRange, number-1)
			}
		}
		check(workbook.SetCellDefault("Diagram", valueCell, strconv.FormatFloat(point.Value, 'f', -1, 64)))
		check(workbook.SetCellFormula("Diagram", valueCell, formula))
		check(workbook.SetCellStyle("Diagram", labelCell, labelCell, styleIDs["text"]))
		kind := "number"
		if data.Chart.Currency {
			kind = "currency"
		}
		check(workbook.SetCellStyle("Diagram", valueCell, valueCell, styleIDs[kind]))
	}
	if len(data.Chart.Points) > 0 {
		anchor := "D4"
		if data.Chart.Type == "map" && len(chartImages) > 0 && len(chartImages[0]) > 0 {
			config, _, err := image.DecodeConfig(bytes.NewReader(chartImages[0]))
			check(err)
			if err == nil {
				scale := 960.0 / float64(config.Width)
				check(workbook.AddPictureFromBytes("Diagram", "D4", &excelize.Picture{Extension: ".png", File: chartImages[0], Format: &excelize.GraphicOptions{ScaleX: scale, ScaleY: scale}}))
				anchor = "D" + strconv.Itoa(6+int(float64(config.Height)*scale/20))
				check(workbook.SetCellValue("Diagram", "A3", "Peta: snapshot PNG. Diagram batang provinsi di bawah tetap menghitung sheet Data."))
			}
		}
		chartType := excelize.Bar
		if data.Chart.Type == "column" {
			chartType = excelize.Col
		}
		if data.Chart.Type == "doughnut" {
			chartType = excelize.Doughnut
		}
		axisFormat, valueFormat := "#,##0", "#,##0"
		if data.Chart.Currency {
			axisFormat, valueFormat = `"Rp" 0,," jt"`, `"Rp" 0.0,," jt"`
		}
		zero := 0.0
		end := len(data.Chart.Points) + 4
		check(workbook.AddChart("Diagram", anchor, &excelize.Chart{
			Type:      chartType,
			Series:    []excelize.ChartSeries{{Name: "'Diagram'!$B$4", Categories: fmt.Sprintf("'Diagram'!$A$5:$A$%d", end), Values: fmt.Sprintf("'Diagram'!$B$5:$B$%d", end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"056992"}}}},
			Title:     excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: data.Chart.Title}}},
			Legend:    excelize.ChartLegend{Position: "none"},
			Dimension: excelize.ChartDimension{Width: 960, Height: uint(max(460, min(len(data.Chart.Points)*28, 1200)))},
			PlotArea:  excelize.ChartPlotArea{ShowVal: true, NumFmt: excelize.ChartNumFmt{CustomNumFmt: valueFormat}},
			XAxis:     excelize.ChartAxis{Font: excelize.Font{Size: 10}, ReverseOrder: chartType == excelize.Bar},
			YAxis:     excelize.ChartAxis{Font: excelize.Font{Size: 10}, Minimum: &zero, NumFmt: excelize.ChartNumFmt{CustomNumFmt: axisFormat}},
			HoleSize:  60,
		}))
	} else {
		check(workbook.SetCellValue("Diagram", "A5", "Tidak ada data sesuai filter."))
	}
	calcMode, enabled := "auto", true
	check(workbook.SetCalcProps(&excelize.CalcPropsOptions{CalcMode: &calcMode, FullCalcOnLoad: &enabled, ForceFullCalc: &enabled}))
	if firstError != nil {
		_ = workbook.Close()
		return nil, firstError
	}
	return workbook, nil
}

func (api *spartaAPI) tableExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	format := r.URL.Query().Get("format")
	if format != "csv" && format != "xlsx" {
		writeJSON(w, 400, map[string]string{"error": "Format ekspor tidak valid"})
		return
	}
	data, status, err := api.loadTable(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	var chartImage []byte
	if r.Method == http.MethodPost {
		if format != "xlsx" || data.Chart.Type != "map" || r.Header.Get("Content-Type") != "image/png" {
			writeJSON(w, 400, map[string]string{"error": "Gambar ekspor tidak valid"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
		chartImage, err = io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "Gambar ekspor terlalu besar"})
			return
		}
		config, kind, err := image.DecodeConfig(bytes.NewReader(chartImage))
		if err != nil || kind != "png" || config.Width <= 0 || config.Height <= 0 || config.Width > 8192 || config.Height > 8192 || int64(config.Width)*int64(config.Height) > 16000000 {
			writeJSON(w, 400, map[string]string{"error": "Gambar ekspor tidak valid"})
			return
		}
	}
	var output []byte
	if format == "csv" {
		output, err = tableCSV(data)
	} else {
		var workbook *excelize.File
		workbook, err = excelTableWorkbook(data, chartImage)
		if err == nil {
			defer workbook.Close()
			var buffer *bytes.Buffer
			buffer, err = workbook.WriteToBuffer()
			if err == nil {
				output = buffer.Bytes()
			}
		}
	}
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Ekspor belum berhasil. Coba ulangi atau persempit filter."})
		return
	}
	contentType := "text/csv; charset=utf-8"
	if format == "xlsx" {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="satusnsu-%s-%s.%s"`, r.URL.Query().Get("view"), time.Now().Format("20060102"), format))
	w.Header().Set("X-Export-Rows", strconv.Itoa(data.Total))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(output)
}
