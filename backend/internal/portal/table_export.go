package portal

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"image"
	_ "image/png"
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
				kind := tableColumnType(field.Label)
				if strings.HasSuffix(field.Label, "(literal sumber)") {
					kind = "text"
				}
				columns = append(columns, tableColumn{field.Label, kind})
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
			if columns[i].Type == "currency" || columns[i].Type == "number" {
				values[i] = ""
				if number, available := parseTableNumber(value); available {
					values[i] = strconv.FormatFloat(number, 'f', -1, 64)
				}
			}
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
	feedbackWeightCol := -1
	if data.Query.Get("view") == "survey" && (data.Query.Get("metric") == "comments" || data.Query.Get("metric") == "topics") {
		// Keep every forming source row, but make Excel count the same distinct
		// order/lab/year/comment identities as the portal after its filters.
		feedbackWeightCol = len(columns)
		columns = append(columns, tableColumn{"Bobot masukan pada kelompok diagram", "number"})
		seen := map[string]bool{}
		for i, record := range data.Records {
			key := record.Groups[data.Chart.Group] + "\x00" + record.Groups["ID Masukan"]
			weight := 0
			if !seen[key] {
				weight = 1
				seen[key] = true
			}
			rows[i] = append(rows[i], weight)
		}
	}
	pointStart, valueLetter := 2, "B"
	if data.Chart.Type == "summary-table" {
		pointStart, valueLetter = 6, "C"
	}
	formulaCaches := map[string]map[string]tableFormulaCache{"xl/worksheets/sheet1.xml": {}, "xl/worksheets/sheet2.xml": {}}
	setFormula := func(sheet, cell, formula, value string, numeric bool) {
		check(workbook.SetCellFormula(sheet, cell, formula))
		path := "xl/worksheets/sheet1.xml"
		if sheet == "Diagram" {
			path = "xl/worksheets/sheet2.xml"
		}
		formulaCaches[path][cell] = tableFormulaCache{Value: value, Numeric: numeric}
	}
	originalGroupCol := -1
	originalSeriesCol := -1
	comparisonYearCol, comparisonMonthCol := -1, -1
	comparisonYearSources := []int{}
	for i, column := range columns {
		if column.Label == data.Chart.Group {
			originalGroupCol = i
		}
		if data.Chart.SeriesGroup != "" && column.Label == data.Chart.SeriesGroup {
			originalSeriesCol = i
		}
		if data.Query.Get("compareYears") == "1" {
			if column.Label == "Tahun perbandingan" {
				comparisonYearCol = i
			}
			if column.Label == "Bulan kalender" {
				comparisonMonthCol = i
			}
		}
	}
	if comparisonYearCol >= 0 {
		labels := []string{"Tahun Sumber", "Tahun", "Tahun Survei"}
		if data.Query.Get("view") == "recap" {
			labels = []string{"Tahun"}
		}
		for _, label := range labels {
			for i, column := range columns {
				if column.Label == label {
					comparisonYearSources = append(comparisonYearSources, i)
					break
				}
			}
		}
	}
	groupCol := len(columns)
	columns = append(columns, tableColumn{"Kelompok Diagram (" + data.Chart.Group + ")", "text"})
	codeCol := len(columns)
	columns = append(columns, tableColumn{"Kode Diagram", "number"})
	seriesCodeCol := len(columns)
	if len(data.Chart.Series) > 0 {
		if originalSeriesCol < 0 {
			_ = workbook.Close()
			return nil, fmt.Errorf("missing export series source column")
		}
		columns = append(columns, tableColumn{"Kode Seri Diagram", "number"})
	}
	tagStart := len(columns)
	if data.Chart.Overlapping {
		for _, point := range data.Chart.Points {
			columns = append(columns, tableColumn{"Keanggotaan · " + point.Label, "number"})
		}
	}
	groupLetter, err := excelize.ColumnNumberToName(groupCol + 1)
	check(err)
	codeLetter, err := excelize.ColumnNumberToName(codeCol + 1)
	check(err)
	seriesLetter, err := excelize.ColumnNumberToName(seriesCodeCol + 1)
	check(err)
	lastLetter, err := excelize.ColumnNumberToName(len(columns))
	check(err)
	dateFormat, currencyFormat, numberFormat := "dd mmmm yyyy", `"Rp" #,##0`, "#,##0"
	borders := []excelize.Border{{Type: "top", Color: "000000", Style: 1}, {Type: "bottom", Color: "000000", Style: 1}, {Type: "left", Color: "000000", Style: 1}, {Type: "right", Color: "000000", Style: 1}}
	base := excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11, Color: "000000"}, Border: borders}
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
	headerStyle, err := workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "000000", Family: "Calibri", Size: 11}, Border: borders})
	check(err)
	widths := make([]int, len(columns))
	for i, column := range columns {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		check(err)
		check(workbook.SetCellValue("Data", cell, column.Label))
		widths[i] = max(12, utf8.RuneCountInString(column.Label)+2)
	}
	check(workbook.SetCellStyle("Data", "A1", lastLetter+"1", headerStyle))
	for rowIndex, values := range rows {
		rowNumber := rowIndex + 2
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
			if len(data.Chart.Series) > 0 {
				seriesCode := 0
				for i, series := range data.Chart.Series {
					if data.Records[rowIndex].Groups[data.Chart.SeriesGroup] == series.Label {
						seriesCode = i + 1
					}
				}
				values = append(values, seriesCode)
			}
			if data.Chart.Overlapping {
				for _, point := range data.Chart.Points {
					member := 0
					for _, tag := range tableFacetValues(data, data.Records[rowIndex], data.Chart.Group) {
						if tag == point.Label {
							member = 1
						}
					}
					values = append(values, member)
				}
			}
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
				value = tableNumericValue(value)
			}
			check(workbook.SetCellValue("Data", cell, value))
			check(workbook.SetCellStyle("Data", cell, cell, styleIDs[column.Type]))
			widths[colIndex] = max(widths[colIndex], utf8.RuneCountInString(textValue(values[colIndex]))+2)
		}
		// Comparison aliases stay linked to editable source cells. Recorded
		// reporting years retain tableReportingYear's precedence over event dates.
		if comparisonYearCol >= 0 {
			formula := fmt.Sprintf(`"%s"`, tableUnknownYear)
			if day := tableDay(data.Records[rowIndex].Date); day != "" {
				formula = fmt.Sprintf(`"%s"`, day[:4])
			}
			if data.DateCol >= 0 {
				dateCell, err := excelize.CoordinatesToCellName(data.DateCol+1, rowNumber)
				check(err)
				formula = fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy"),"%s")`, dateCell, dateCell, tableUnknownYear)
			}
			for i := len(comparisonYearSources) - 1; i >= 0; i-- {
				sourceCell, err := excelize.CoordinatesToCellName(comparisonYearSources[i]+1, rowNumber)
				check(err)
				// A four-digit source year is literal. Scientific notation, spaces
				// and arbitrary numeric strings must not acquire an invented year.
				valid := fmt.Sprintf(`IFERROR(AND(LEN(%s)=4,EXACT(TEXT(VALUE(%s),"0000"),%s)),FALSE)`, sourceCell, sourceCell, sourceCell)
				formula = fmt.Sprintf(`IF(%s,IF(VALUE(%s)=0,"%s",TEXT(VALUE(%s),"0")),%s)`, valid, sourceCell, tableUnknownYear, sourceCell, formula)
			}
			cell, err := excelize.CoordinatesToCellName(comparisonYearCol+1, rowNumber)
			check(err)
			setFormula("Data", cell, formula, textValue(values[comparisonYearCol]), false)
		}
		if comparisonMonthCol >= 0 && data.DateCol >= 0 {
			dateCell, err := excelize.CoordinatesToCellName(data.DateCol+1, rowNumber)
			check(err)
			cell, err := excelize.CoordinatesToCellName(comparisonMonthCol+1, rowNumber)
			check(err)
			formula := fmt.Sprintf(`IF(ISNUMBER(%s),CHOOSE(MONTH(%s),"Jan","Feb","Mar","Apr","Mei","Jun","Jul","Agu","Sep","Okt","Nov","Des"),"%s")`, dateCell, dateCell, tableUnknownMonth)
			setFormula("Data", cell, formula, textValue(values[comparisonMonthCol]), false)
		}
		// Month/quarter helper values recalculate when the source date is edited.
		groupCell := fmt.Sprintf("%s%d", groupLetter, rowNumber)
		if originalGroupCol >= 0 && data.Chart.Group != "Triwulan" {
			originalCell, err := excelize.CoordinatesToCellName(originalGroupCol+1, rowNumber)
			check(err)
			formula := fmt.Sprintf(`IF(OR(TRIM(%s)="",%s="–"),"Tidak tercatat",%s)`, originalCell, originalCell, originalCell)
			setFormula("Data", groupCell, formula, textValue(values[groupCol]), false)
		}
		if (data.Chart.Group == "Bulan" || data.Chart.Group == "Triwulan" || data.Chart.Group == "Tahun") && data.DateCol >= 0 {
			dateCell, err := excelize.CoordinatesToCellName(data.DateCol+1, rowNumber)
			check(err)
			formula := fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy-mm"),"Tanpa tanggal")`, dateCell, dateCell)
			if data.Chart.Group == "Tahun" {
				formula = fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy"),"Tanpa tanggal")`, dateCell, dateCell)
			}
			if data.Chart.MonthOfYear {
				formula = fmt.Sprintf(`IF(ISNUMBER(%s),CHOOSE(MONTH(%s),"Jan","Feb","Mar","Apr","Mei","Jun","Jul","Agu","Sep","Okt","Nov","Des"),"Tanpa tanggal")`, dateCell, dateCell)
			}
			if data.Chart.Group == "Triwulan" {
				formula = fmt.Sprintf(`IF(ISNUMBER(%s),"TW "&ROUNDUP(MONTH(%s)/3,0),"Tanpa tanggal")`, dateCell, dateCell)
			}
			setFormula("Data", groupCell, formula, textValue(values[groupCol]), false)
		}
		if data.Chart.Group == "Rentang durasi" {
			for i, column := range columns {
				if column.Label == "Durasi (hari)" {
					cell, err := excelize.CoordinatesToCellName(i+1, rowNumber)
					check(err)
					formula := fmt.Sprintf(`IF(%s<=30,"0–30 hari",IF(%s<=60,"31–60 hari",IF(%s<=90,"61–90 hari",IF(%s<=180,"91–180 hari",">180 hari"))))`, cell, cell, cell, cell)
					setFormula("Data", groupCell, formula, textValue(values[groupCol]), false)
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
					setFormula("Data", groupCell, formula, textValue(values[groupCol]), false)
				}
			}
		}
		// EXACT keeps source spelling, case, spaces and wildcard characters literal.
		// A numeric key lets COUNTIF/SUMIF count the same categories as the portal.
		codeFormula := "0"
		for i := len(data.Chart.Points) - 1; i >= 0; i-- {
			if !data.Chart.Points[i].Remainder {
				codeFormula = fmt.Sprintf(`IF(EXACT(%s,'Diagram'!$A$%d),%d,%s)`, groupCell, i+pointStart, i+1, codeFormula)
			}
		}
		codeCell := fmt.Sprintf("%s%d", codeLetter, rowNumber)
		setFormula("Data", codeCell, codeFormula, textValue(values[codeCol]), true)
		if data.Chart.Overlapping {
			// Literal, delimited membership keeps overlapping groups in separate
			// helper columns without duplicating a source registration. FIND is
			// case-sensitive and does not interpret wildcard characters.
			for i := range data.Chart.Points {
				cell, err := excelize.CoordinatesToCellName(tagStart+i+1, rowNumber)
				check(err)
				formula := fmt.Sprintf(`IF(ISNUMBER(FIND(";"&'Diagram'!$A$%d&";",";"&SUBSTITUTE(%s,"; ",";")&";")),1,0)`, i+pointStart, groupCell)
				setFormula("Data", cell, formula, textValue(values[tagStart+i]), true)
			}
		}
		if len(data.Chart.Series) > 0 {
			seriesCell, err := excelize.CoordinatesToCellName(originalSeriesCol+1, rowNumber)
			check(err)
			seriesFormula := "0"
			for i := len(data.Chart.Series) - 1; i >= 0; i-- {
				letter, err := excelize.ColumnNumberToName(i + 2)
				check(err)
				seriesFormula = fmt.Sprintf(`IF(EXACT(%s,'Diagram'!$%s$1),%d,%s)`, seriesCell, letter, i+1, seriesFormula)
			}
			setFormula("Data", fmt.Sprintf("%s%d", seriesLetter, rowNumber), seriesFormula, textValue(values[seriesCodeCol]), true)
		}
	}
	for i, width := range widths {
		letter, err := excelize.ColumnNumberToName(i + 1)
		check(err)
		check(workbook.SetColWidth("Data", letter, letter, float64(min(width, 255))))
	}
	check(workbook.SetColVisible("Data", groupLetter, false))
	check(workbook.SetColVisible("Data", codeLetter, false))
	if data.Chart.Overlapping && len(data.Chart.Points) > 0 {
		start, err := excelize.ColumnNumberToName(tagStart + 1)
		check(err)
		check(workbook.SetColVisible("Data", start+":"+lastLetter, false))
	}
	if feedbackWeightCol >= 0 {
		letter, err := excelize.ColumnNumberToName(feedbackWeightCol + 1)
		check(err)
		check(workbook.SetColVisible("Data", letter, false))
	}
	if len(data.Chart.Series) > 0 {
		check(workbook.SetColVisible("Data", seriesLetter, false))
	}
	endRow := max(2, len(rows)+1)
	headerRow := strconv.Itoa(pointStart - 1)
	check(workbook.SetCellValue("Diagram", "A"+headerRow, data.Chart.GroupLabel))
	check(workbook.SetCellValue("Diagram", valueLetter+headerRow, data.Chart.ValueLabel))
	check(workbook.SetCellStyle("Diagram", "A"+headerRow, valueLetter+headerRow, headerStyle))
	groupWidth := max(12, utf8.RuneCountInString(data.Chart.GroupLabel)+2)
	for _, point := range data.Chart.Points {
		groupWidth = max(groupWidth, utf8.RuneCountInString(point.Label)+2)
	}
	check(workbook.SetColWidth("Diagram", "A", "A", float64(min(groupWidth, 255))))
	check(workbook.SetColWidth("Diagram", "B", "B", 23))
	check(workbook.SetColWidth("Diagram", "C", "C", 3))
	check(workbook.SetColWidth("Diagram", "D", "M", 12))
	if len(data.Chart.Series) > 0 {
		for index, series := range data.Chart.Series {
			letter, err := excelize.ColumnNumberToName(index + 2)
			check(err)
			check(workbook.SetCellValue("Diagram", letter+"1", series.Label))
			check(workbook.SetCellStyle("Diagram", letter+"1", letter+"1", headerStyle))
			check(workbook.SetColWidth("Diagram", letter, letter, float64(max(18, utf8.RuneCountInString(series.Label)+2))))
		}
		totalLetter, err := excelize.ColumnNumberToName(len(data.Chart.Series) + 2)
		check(err)
		check(workbook.SetCellValue("Diagram", totalLetter+"1", "Total"))
		check(workbook.SetCellStyle("Diagram", totalLetter+"1", totalLetter+"1", headerStyle))
		check(workbook.SetColWidth("Diagram", totalLetter, totalLetter, 12))
	}
	groupRange := fmt.Sprintf("'Data'!$%s$2:$%s$%d", codeLetter, codeLetter, endRow)
	amountRange := ""
	valueCol := data.AmountCol
	if data.WeightCol != nil {
		valueCol = *data.WeightCol
	}
	if feedbackWeightCol >= 0 {
		valueCol = feedbackWeightCol
	}
	if valueCol >= 0 {
		letter, err := excelize.ColumnNumberToName(valueCol + 1)
		check(err)
		amountRange = fmt.Sprintf("'Data'!$%s$2:$%s$%d", letter, letter, endRow)
	}
	if data.Chart.Type == "summary-table" {
		check(workbook.SetCellValue("Diagram", "A1", data.Chart.Title))
		titleStyle, err := workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 18, Bold: true, Color: "173D52"}})
		check(err)
		check(workbook.SetCellStyle("Diagram", "A1", "A1", titleStyle))
		check(workbook.SetCellValue("Diagram", "A2", fmt.Sprintf("Total tagihan bertanggal bayar (%d tagihan)", data.Total)))
		var total float64
		for _, point := range data.Chart.Points {
			total += point.Value
		}
		setFormula("Diagram", "A3", "SUM("+amountRange+")", strconv.FormatFloat(total, 'f', -1, 64), true)
		totalStyle, err := workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 28, Bold: true, Color: "173D52"}, CustomNumFmt: &currencyFormat})
		check(err)
		check(workbook.SetCellStyle("Diagram", "A3", "A3", totalStyle))
		check(workbook.MergeCell("Diagram", "A3", "C3"))
		check(workbook.SetRowHeight("Diagram", 3, 40))
		check(workbook.SetCellValue("Diagram", "B5", "Porsi"))
		check(workbook.SetCellValue("Diagram", "C5", "Nilai PNBP"))
		check(workbook.SetColWidth("Diagram", "B", "B", 12))
		check(workbook.SetColWidth("Diagram", "C", "C", 25))
	}
	for i, point := range data.Chart.Points {
		number := i + pointStart
		labelCell, valueCell := fmt.Sprintf("A%d", number), fmt.Sprintf("%s%d", valueLetter, number)
		check(workbook.SetCellValue("Diagram", labelCell, point.Label))
		check(workbook.SetCellStyle("Diagram", labelCell, labelCell, styleIDs["text"]))
		if len(data.Chart.Series) > 0 {
			seriesRange := fmt.Sprintf("'Data'!$%s$2:$%s$%d", seriesLetter, seriesLetter, endRow)
			groupCode := i + 1
			if point.Remainder {
				// The helper code is zero for every category outside the plotted top.
				groupCode = 0
			}
			for index, series := range data.Chart.Series {
				cell, err := excelize.CoordinatesToCellName(index+2, number)
				check(err)
				if len(series.Missing) > i && series.Missing[i] {
					continue
				}
				formula := fmt.Sprintf("COUNTIFS(%s,%d,%s,%d)", groupRange, groupCode, seriesRange, index+1)
				if data.Chart.Currency || data.WeightCol != nil || feedbackWeightCol >= 0 {
					formula = fmt.Sprintf("SUMIFS(%s,%s,%d,%s,%d)", amountRange, groupRange, groupCode, seriesRange, index+1)
				}
				setFormula("Diagram", cell, formula, strconv.FormatFloat(series.Values[i], 'f', -1, 64), true)
				check(workbook.SetCellStyle("Diagram", cell, cell, styleIDs["number"]))
			}
			totalLetter, err := excelize.ColumnNumberToName(len(data.Chart.Series) + 2)
			check(err)
			lastSeriesLetter, err := excelize.ColumnNumberToName(len(data.Chart.Series) + 1)
			check(err)
			totalCell := fmt.Sprintf("%s%d", totalLetter, number)
			if !point.Missing {
				setFormula("Diagram", totalCell, fmt.Sprintf("SUM(B%d:%s%d)", number, lastSeriesLetter, number), strconv.FormatFloat(point.Value, 'f', -1, 64), true)
			}
			check(workbook.SetCellStyle("Diagram", totalCell, totalCell, styleIDs["number"]))
			continue
		}
		formula := fmt.Sprintf("COUNTIF(%s,%d)", groupRange, i+1)
		if data.Chart.Overlapping {
			letter, err := excelize.ColumnNumberToName(tagStart + i + 1)
			check(err)
			formula = fmt.Sprintf("SUM('Data'!$%s$2:$%s$%d)", letter, letter, endRow)
		}
		if data.Chart.Type == "likert" {
			for index, column := range data.Columns {
				if column.Label == "Nilai Jawaban" {
					letter, err := excelize.ColumnNumberToName(index + 1)
					check(err)
					answers := fmt.Sprintf("'Data'!$%s$2:$%s$%d", letter, letter, endRow)
					counts := []string{}
					weighted := []string{}
					for score := 1; score <= 4; score++ {
						term := fmt.Sprintf("COUNTIFS(%s,%d,%s,%d)", groupRange, i+1, answers, score)
						counts = append(counts, term)
						weighted = append(weighted, fmt.Sprintf("%d*(%s)", score, term))
					}
					formula = "IFERROR((" + strings.Join(weighted, "+") + ")/(" + strings.Join(counts, "+") + "),\"\")"
				}
			}
		}
		if point.Missing {
			continue
		}
		if data.Chart.Currency || data.WeightCol != nil || feedbackWeightCol >= 0 {
			formula = fmt.Sprintf("SUMIF(%s,%d,%s)", groupRange, i+1, amountRange)
		}
		if point.Remainder {
			formula = fmt.Sprintf("COUNTA('Data'!$A$2:$A$%d)-SUM(%s%d:%s%d)", endRow, valueLetter, pointStart, valueLetter, number-1)
			if data.Chart.Currency {
				formula = fmt.Sprintf("SUM(%s)-SUM(%s%d:%s%d)", amountRange, valueLetter, pointStart, valueLetter, number-1)
			}
		}
		setFormula("Diagram", valueCell, formula, strconv.FormatFloat(point.Value, 'f', -1, 64), true)
		kind := "number"
		if data.Chart.Currency {
			kind = "currency"
		}
		check(workbook.SetCellStyle("Diagram", valueCell, valueCell, styleIDs[kind]))
		if data.Chart.Type == "likert" {
			style := base
			format := "0.00"
			style.CustomNumFmt = &format
			id, err := workbook.NewStyle(&style)
			check(err)
			check(workbook.SetCellStyle("Diagram", valueCell, valueCell, id))
		}
		if data.Chart.Type == "summary-table" {
			var total float64
			for _, item := range data.Chart.Points {
				total += item.Value
			}
			share := 0.0
			if total > 0 {
				share = point.Value / total
			}
			shareCell := fmt.Sprintf("B%d", number)
			setFormula("Diagram", shareCell, fmt.Sprintf("IFERROR(C%d/$A$3,0)", number), strconv.FormatFloat(share, 'f', -1, 64), true)
			percentageFormat := "0.0%"
			percentageStyle := base
			percentageStyle.CustomNumFmt = &percentageFormat
			style, err := workbook.NewStyle(&percentageStyle)
			check(err)
			check(workbook.SetCellStyle("Diagram", shareCell, shareCell, style))
		}
	}
	if data.Chart.Type == "summary-table" && len(data.Chart.Points) > 0 {
		end := len(data.Chart.Points) + pointStart - 1
		check(workbook.SetConditionalFormat("Diagram", fmt.Sprintf("B6:B%d", end), []excelize.ConditionalFormatOptions{{Type: "2_color_scale", Criteria: "=", MinType: "min", MaxType: "max", MinColor: "FFF8F0", MaxColor: "F2D5AF"}}))
		check(workbook.SetConditionalFormat("Diagram", fmt.Sprintf("C6:C%d", end), []excelize.ConditionalFormatOptions{{Type: "2_color_scale", Criteria: "=", MinType: "min", MaxType: "max", MinColor: "E8F5FB", MaxColor: "82CBE8"}}))
	}
	if len(data.Chart.Points) > 0 && data.Chart.Type != "summary-table" {
		anchor := "D1"
		if data.Chart.Type == "map" && len(chartImages) > 0 && len(chartImages[0]) > 0 {
			config, _, err := image.DecodeConfig(bytes.NewReader(chartImages[0]))
			check(err)
			if err == nil {
				scale := 960.0 / float64(config.Width)
				check(workbook.AddPictureFromBytes("Diagram", "D1", &excelize.Picture{Extension: ".png", File: chartImages[0], Format: &excelize.GraphicOptions{ScaleX: scale, ScaleY: scale}}))
				anchor = "D" + strconv.Itoa(3+int(float64(config.Height)*scale/20))
			}
		}
		chartType := excelize.Bar
		if data.Chart.Type == "column" {
			chartType = excelize.Col
		}
		if data.Chart.Type == "grouped-column" || data.Chart.Type == "heatmap" {
			chartType = excelize.Col
		}
		if data.Chart.Type == "line" {
			chartType = excelize.Line
		}
		if data.Chart.Type == "dot" || data.Chart.Type == "bullet" {
			chartType = excelize.Bar
		}
		if data.Chart.Type == "doughnut" {
			chartType = excelize.Doughnut
		}
		if data.Chart.Type == "pie" {
			chartType = excelize.Pie
		}
		if data.Chart.Type == "stacked-bar" {
			chartType, anchor = excelize.BarStacked, "G1"
		}
		if data.Chart.Type == "stacked-column" {
			chartType = excelize.ColStacked
		}
		if data.Chart.Type == "target" {
			chartType = excelize.BarPercentStacked
		}
		if data.Chart.Type == "progress" {
			chartType = excelize.BarStacked
		}
		if len(data.Chart.Series) > 0 {
			letter, err := excelize.ColumnNumberToName(len(data.Chart.Series) + 4)
			check(err)
			anchor = letter + "1"
		}
		axisFormat, valueFormat := "#,##0", "#,##0"
		if data.Chart.Currency {
			axisFormat, valueFormat = `"Rp" 0,," jt"`, `"Rp" 0.0,," jt"`
		}
		if data.Chart.Percentage {
			axisFormat = "0%"
		}
		zero := 0.0
		var maximum *float64
		if data.Chart.Type == "likert" {
			four := 4.0
			maximum = &four
			axisFormat, valueFormat = "0.0", "0.00"
		}
		end := len(data.Chart.Points) + 1
		font := excelize.Font{Family: "Calibri", Size: 11, Color: "173D52"}
		titleFont := font
		titleFont.Size, titleFont.Bold = 16, true
		legend := excelize.ChartLegend{Position: "none", Font: &font}
		plot := excelize.ChartPlotArea{ShowVal: true, NumFmt: excelize.ChartNumFmt{CustomNumFmt: valueFormat}}
		fillColor := "056992"
		if data.Chart.Points[0].Color != "" {
			fillColor = data.Chart.Points[0].Color
		}
		series := []excelize.ChartSeries{{Name: "'Diagram'!$B$1", Categories: fmt.Sprintf("'Diagram'!$A$2:$A$%d", end), Values: fmt.Sprintf("'Diagram'!$B$2:$B$%d", end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{fillColor}}, DataLabel: excelize.ChartDataLabel{Font: font}, DataLabelPosition: excelize.ChartDataLabelsPositionOutsideEnd}}
		varyColors := false
		if chartType == excelize.Doughnut || chartType == excelize.Pie {
			varyColors, legend.Position = true, "right"
			plot.ShowVal, plot.ShowPercent = false, true
			plot.NumFmt = excelize.ChartNumFmt{CustomNumFmt: "0.0%"}
			for index, point := range data.Chart.Points {
				color := point.Color
				if color == "" {
					color = tableDonutColors[index%len(tableDonutColors)]
				}
				series[0].DataPoint = append(series[0].DataPoint, excelize.ChartDataPoint{Index: index, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
			}
		}
		if len(data.Chart.Series) > 0 {
			plot.ShowVal, legend.Position = false, "bottom"
			series = []excelize.ChartSeries{}
			for index, item := range data.Chart.Series {
				letter, err := excelize.ColumnNumberToName(index + 2)
				check(err)
				series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'Diagram'!$%s$1", letter), Categories: fmt.Sprintf("'Diagram'!$A$2:$A$%d", end), Values: fmt.Sprintf("'Diagram'!$%s$2:$%s$%d", letter, letter, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{item.Color}}, DataLabel: excelize.ChartDataLabel{Font: font}})
			}
		}
		overlap := 100
		if data.Chart.Type == "grouped-bar" || data.Chart.Type == "grouped-column" || data.Chart.Type == "heatmap" {
			overlap = 0
		}
		check(workbook.AddChart("Diagram", anchor, &excelize.Chart{
			Type:       chartType,
			Series:     series,
			Title:      excelize.ChartTitle{Font: &titleFont, Paragraph: []excelize.RichTextRun{{Text: data.Chart.Title, Font: &titleFont}}},
			Legend:     legend,
			Dimension:  excelize.ChartDimension{Width: 960, Height: uint(max(460, min(len(data.Chart.Points)*28, 1200)))},
			PlotArea:   plot,
			XAxis:      excelize.ChartAxis{Font: font, ReverseOrder: chartType == excelize.Bar || chartType == excelize.BarStacked || chartType == excelize.BarPercentStacked},
			YAxis:      excelize.ChartAxis{Font: font, Minimum: &zero, Maximum: maximum, NumFmt: excelize.ChartNumFmt{CustomNumFmt: axisFormat}},
			HoleSize:   38,
			VaryColors: &varyColors,
			Overlap:    &overlap,
		}))
	} else if data.Chart.Type != "summary-table" {
		check(workbook.SetCellValue("Diagram", "A2", "Tidak ada data sesuai filter."))
	}
	if data.Chart.RequestOutcomes || data.Query.Get("view") == "deadlines" || data.Query.Get("view") == "delays" {
		_, err := workbook.NewSheet("Catatan data")
		check(err)
		notes := [][2]string{{"Sumber", data.SourceLabel}, {"Makna dan batas data", data.GrainNote}, {"Pendaftaran dalam ekspor", strconv.Itoa(len(data.Records))}, {"Pengelompokan diagram", data.Chart.GroupLabel}}
		if !data.Chart.RequestOutcomes {
			notes[2][0] = "Baris pembentuk dalam ekspor"
		}
		if data.PostponementReview != nil {
			notes = append(notes, [2]string{"Frekuensi hasil filter", "Mencakup semua hasil filter, termasuk halaman lain; bukan frekuensi seluruh riwayat"}, [2]string{"Alat pada permohonan dalam hasil", strconv.Itoa(data.PostponementReview.Instruments)}, [2]string{"Alat dengan pengunduran berulang dalam hasil", strconv.Itoa(data.PostponementReview.RepeatedInstruments)})
			notes = append(notes, [2]string{"Kejadian bersama", strconv.Itoa(data.PostponementReview.SharedEvents)}, [2]string{"Pasangan kejadian/pelaksana (tidak aditif)", strconv.Itoa(data.PostponementReview.PersonEventPairs)}, [2]string{"Indikasi tahap", "Interval ketat dua milestone bertetangga pada tanggal perubahan; tanggal sama/kosong/tidak urut dan rentang awal luas tetap belum pasti. Bukan SLA atau atribusi penyebab."})
		}
		lab := "Semua laboratorium sesuai akses"
		if field := data.Query.Get("field"); field != "" {
			lab = explorationLabName(field)
		}
		notes = append(notes, [2]string{"Laboratorium", lab})
		if data.OutcomeContext != nil {
			notes = append(notes, [2]string{"Pendaftaran aktif dalam cakupan tahun/lab", strconv.Itoa(data.OutcomeContext.Population)})
		}
		if data.Period != nil {
			notes = append(notes, [2]string{"Periode", data.Period.Label}, [2]string{"Dasar tanggal", data.Period.Basis})
		}
		if data.Chart.Overlapping && data.Chart.RequestOutcomes {
			notes = append(notes, [2]string{"Kelompok alasan sementara", "Satu ID dapat masuk beberapa kelompok; jangan menjumlahkan angka antarbatang sebagai total pendaftaran."})
		}
		if data.Chart.Overlapping && data.Chart.Group == postponementPersonGroup {
			notes = append(notes, [2]string{"Pelaksana individu", "Satu kejadian terkait beberapa orang dihitung sekali untuk tiap ID pelaksana. Jumlah antarbatang tidak sama dengan kejadian unik. Penugasan snapshot bukan bukti pengubah target/penyebab."})
		}
		for i, note := range notes {
			check(workbook.SetCellValue("Catatan data", fmt.Sprintf("A%d", i+1), note[0]))
			check(workbook.SetCellValue("Catatan data", fmt.Sprintf("B%d", i+1), note[1]))
			check(workbook.SetCellStyle("Catatan data", fmt.Sprintf("A%d", i+1), fmt.Sprintf("A%d", i+1), headerStyle))
		}
		wrap, err := workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})
		check(err)
		check(workbook.SetCellStyle("Catatan data", "B1", fmt.Sprintf("B%d", len(notes)), wrap))
		check(workbook.SetColWidth("Catatan data", "A", "A", 30))
		check(workbook.SetColWidth("Catatan data", "B", "B", 105))
	}
	if len(data.QuarterCoverage) > 0 {
		const sheet = "Cakupan triwulan"
		_, err := workbook.NewSheet(sheet)
		check(err)
		for i, label := range []string{"Triwulan", "Tahun", "Nilai diketahui", "Status cakupan", "Sel terisi", "Sel dalam cakupan", "Batas laporan / snapshot", "Pengesahan terakhir teramati"} {
			cell, err := excelize.CoordinatesToCellName(i+1, 1)
			check(err)
			check(workbook.SetCellValue(sheet, cell, label))
		}
		for i, item := range data.QuarterCoverage {
			var value, known, total any
			if item.Value != nil {
				value = *item.Value
			}
			if item.ReportedCells != nil {
				known = *item.ReportedCells
			}
			if item.TotalCells != nil {
				total = *item.TotalCells
			}
			status := map[string]string{"reported": "Terisi dalam cakupan", "partial": "Parsial", "missing": "Belum tersedia"}[item.Status]
			for col, v := range []any{item.Label, item.Year, value, status, known, total, item.Cutoff, item.ObservedThrough} {
				cell, err := excelize.CoordinatesToCellName(col+1, i+2)
				check(err)
				check(workbook.SetCellValue(sheet, cell, v))
			}
		}
		check(workbook.SetCellValue(sheet, fmt.Sprintf("A%d", len(data.QuarterCoverage)+4), data.SourceLabel))
		check(workbook.SetCellValue(sheet, fmt.Sprintf("A%d", len(data.QuarterCoverage)+5), data.GrainNote))
		check(workbook.SetCellStyle(sheet, "A1", "H1", headerStyle))
		check(workbook.SetColWidth(sheet, "A", "H", 24))
	}
	calcMode, enabled := "auto", true
	check(workbook.SetCalcProps(&excelize.CalcPropsOptions{CalcMode: &calcMode, FullCalcOnLoad: &enabled, ForceFullCalc: &enabled}))
	if firstError != nil {
		_ = workbook.Close()
		return nil, firstError
	}
	return cacheTableWorkbook(workbook, formulaCaches, data.Chart)
}

func (api *spartaAPI) tableExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	format := r.URL.Query().Get("format")
	if format != "csv" && format != "xlsx" {
		writeJSON(w, 400, map[string]string{"error": "Format ekspor tidak valid"})
		return
	}
	r, chartImage, err := prepareTableRequest(w, r, true)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	data, status, err := api.loadPresentedTable(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if len(chartImage) > 0 {
		if format != "xlsx" || data.Chart.Type != "map" {
			writeJSON(w, 400, map[string]string{"error": "Gambar ekspor tidak valid"})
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
	if scope := r.URL.Query().Get("exportScope"); scope != "" {
		w.Header().Set("X-Export-Scope", scope)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, tableExportFilename(data, format, time.Now())))
	w.Header().Set("X-Export-Rows", strconv.Itoa(data.Total))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(output)
}
