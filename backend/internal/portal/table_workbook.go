package portal

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// A workbook owns its column positions, styles and cached formula values.
// The first Excel error is propagated even if a later sheet succeeds.
type tableWorkbook struct {
	workbook      *excelize.File
	data          *tableData
	firstError    error
	formulaCaches map[string]map[string]tableFormulaCache

	columns                                           []tableColumn
	rows                                              [][]any
	feedbackWeightCol                                 int
	originalGroupCol                                  int
	originalSeriesCol                                 int
	comparisonYearCol                                 int
	comparisonMonthCol                                int
	comparisonYearSources                             []int
	groupCol, codeCol, seriesCodeCol, tagStart        int
	groupLetter, codeLetter, seriesLetter, lastLetter string
	pointStart                                        int
	valueLetter                                       string

	headerStyle    int
	base           excelize.Style
	styleIDs       map[string]int
	currencyFormat string
}

func excelTableWorkbook(data *tableData, chartImages ...[]byte) (*excelize.File, error) {
	x := &tableWorkbook{
		workbook: excelize.NewFile(), data: data,
		formulaCaches: map[string]map[string]tableFormulaCache{"xl/worksheets/sheet1.xml": {}, "xl/worksheets/sheet2.xml": {}},
	}
	x.check(x.workbook.SetSheetName("Sheet1", "Data"))
	_, err := x.workbook.NewSheet("Diagram")
	x.check(err)
	x.prepareColumns()
	if x.firstError == nil {
		x.prepareStyles()
		x.writeData()
		x.writeDiagram()
		x.addChart(chartImages)
		x.writeNotes()
	}
	if x.firstError != nil {
		_ = x.workbook.Close()
		return nil, x.firstError
	}
	return cacheTableWorkbook(x.workbook, x.formulaCaches, data.Chart)
}

func (x *tableWorkbook) check(err error) {
	if err != nil && x.firstError == nil {
		x.firstError = err
	}
}

func (x *tableWorkbook) setFormula(sheet, cell, formula, value string, numeric bool) {
	x.check(x.workbook.SetCellFormula(sheet, cell, formula))
	path := "xl/worksheets/sheet1.xml"
	if sheet == "Diagram" {
		path = "xl/worksheets/sheet2.xml"
	}
	x.formulaCaches[path][cell] = tableFormulaCache{Value: value, Numeric: numeric}
}

func (x *tableWorkbook) prepareColumns() {
	x.columns, x.rows = tableExportRows(x.data)
	x.feedbackWeightCol = -1
	if x.data.Query.Get("view") == "survey" && (x.data.Query.Get("metric") == "comments" || x.data.Query.Get("metric") == "topics") {
		// Keep every forming source row, but make Excel count the same distinct
		// order/lab/year/comment identities as the portal after its filters.
		x.feedbackWeightCol = len(x.columns)
		x.columns = append(x.columns, tableColumn{"Bobot masukan pada kelompok diagram", "number"})
		seen := map[string]bool{}
		for i, record := range x.data.Records {
			key := record.Groups[x.data.Chart.Group] + "\x00" + record.Groups["ID Masukan"]
			weight := 0
			if !seen[key] {
				weight = 1
				seen[key] = true
			}
			x.rows[i] = append(x.rows[i], weight)
		}
	}
	x.pointStart, x.valueLetter = 2, "B"
	if x.data.Chart.Type == "summary-table" {
		x.pointStart, x.valueLetter = 6, "C"
	}
	x.originalGroupCol = -1
	x.originalSeriesCol = -1
	x.comparisonYearCol, x.comparisonMonthCol = -1, -1
	x.comparisonYearSources = []int{}
	for i, column := range x.columns {
		if column.Label == x.data.Chart.Group {
			x.originalGroupCol = i
		}
		if x.data.Chart.SeriesGroup != "" && column.Label == x.data.Chart.SeriesGroup {
			x.originalSeriesCol = i
		}
		if x.data.Query.Get("compareYears") == "1" {
			if column.Label == "Tahun perbandingan" {
				x.comparisonYearCol = i
			}
			if column.Label == "Bulan kalender" {
				x.comparisonMonthCol = i
			}
		}
	}
	if x.comparisonYearCol >= 0 {
		labels := []string{"Tahun Sumber", "Tahun", "Tahun Survei"}
		if x.data.Query.Get("view") == "recap" {
			labels = []string{"Tahun"}
		}
		for _, label := range labels {
			for i, column := range x.columns {
				if column.Label == label {
					x.comparisonYearSources = append(x.comparisonYearSources, i)
					break
				}
			}
		}
	}
	x.groupCol = len(x.columns)
	x.columns = append(x.columns, tableColumn{"Kelompok Diagram (" + x.data.Chart.Group + ")", "text"})
	x.codeCol = len(x.columns)
	x.columns = append(x.columns, tableColumn{"Kode Diagram", "number"})
	x.seriesCodeCol = len(x.columns)
	if len(x.data.Chart.Series) > 0 {
		if x.originalSeriesCol < 0 {
			x.check(fmt.Errorf("missing export series source column"))
			return
		}
		x.columns = append(x.columns, tableColumn{"Kode Seri Diagram", "number"})
	}
	x.tagStart = len(x.columns)
	if x.data.Chart.Overlapping {
		for _, point := range x.data.Chart.Points {
			x.columns = append(x.columns, tableColumn{"Keanggotaan · " + point.Label, "number"})
		}
	}
	var err error
	x.groupLetter, err = excelize.ColumnNumberToName(x.groupCol + 1)
	x.check(err)
	x.codeLetter, err = excelize.ColumnNumberToName(x.codeCol + 1)
	x.check(err)
	x.seriesLetter, err = excelize.ColumnNumberToName(x.seriesCodeCol + 1)
	x.check(err)
	x.lastLetter, err = excelize.ColumnNumberToName(len(x.columns))
	x.check(err)
}

func (x *tableWorkbook) prepareStyles() {
	dateFormat, numberFormat := "dd mmmm yyyy", "#,##0"
	x.currencyFormat = `"Rp" #,##0`
	borders := []excelize.Border{{Type: "top", Color: "000000", Style: 1}, {Type: "bottom", Color: "000000", Style: 1}, {Type: "left", Color: "000000", Style: 1}, {Type: "right", Color: "000000", Style: 1}}
	x.base = excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11, Color: "000000"}, Border: borders}
	x.styleIDs = map[string]int{}
	for _, kind := range []string{"text", "date", "currency", "number"} {
		style := x.base
		switch kind {
		case "date":
			style.CustomNumFmt = &dateFormat
		case "currency":
			style.CustomNumFmt = &x.currencyFormat
		case "number":
			style.CustomNumFmt = &numberFormat
		}
		id, err := x.workbook.NewStyle(&style)
		x.check(err)
		x.styleIDs[kind] = id
	}
	var err error
	x.headerStyle, err = x.workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "000000", Family: "Calibri", Size: 11}, Border: borders})
	x.check(err)
}

// Streaming readers stop at the declared worksheet boundary. Include the
// hidden source and formula columns as well as all visible cells.
func (x *tableWorkbook) setBounds(sheet, lastColumn string, rows int) {
	x.check(x.workbook.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", lastColumn, rows)))
}

func (x *tableWorkbook) writeData() {
	x.setBounds("Data", x.lastLetter, len(x.rows)+1)
	widths := make([]int, len(x.columns))
	for i, column := range x.columns {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		x.check(err)
		x.check(x.workbook.SetCellValue("Data", cell, column.Label))
		widths[i] = max(12, utf8.RuneCountInString(column.Label)+2)
	}
	x.check(x.workbook.SetCellStyle("Data", "A1", x.lastLetter+"1", x.headerStyle))
	for rowIndex, values := range x.rows {
		rowNumber := rowIndex + 2
		values = x.chartValues(rowIndex, values)
		for colIndex, column := range x.columns {
			cell, err := excelize.CoordinatesToCellName(colIndex+1, rowNumber)
			x.check(err)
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
			x.check(x.workbook.SetCellValue("Data", cell, value))
			x.check(x.workbook.SetCellStyle("Data", cell, cell, x.styleIDs[column.Type]))
			widths[colIndex] = max(widths[colIndex], utf8.RuneCountInString(textValue(values[colIndex]))+2)
		}
		x.writeRowFormulas(rowIndex, rowNumber, values)
	}
	for i, width := range widths {
		letter, err := excelize.ColumnNumberToName(i + 1)
		x.check(err)
		x.check(x.workbook.SetColWidth("Data", letter, letter, float64(min(width, 255))))
	}
	x.check(x.workbook.SetColVisible("Data", x.groupLetter, false))
	x.check(x.workbook.SetColVisible("Data", x.codeLetter, false))
	if x.data.Chart.Overlapping && len(x.data.Chart.Points) > 0 {
		start, err := excelize.ColumnNumberToName(x.tagStart + 1)
		x.check(err)
		x.check(x.workbook.SetColVisible("Data", start+":"+x.lastLetter, false))
	}
	if x.feedbackWeightCol >= 0 {
		letter, err := excelize.ColumnNumberToName(x.feedbackWeightCol + 1)
		x.check(err)
		x.check(x.workbook.SetColVisible("Data", letter, false))
	}
	if len(x.data.Chart.Series) > 0 {
		x.check(x.workbook.SetColVisible("Data", x.seriesLetter, false))
	}
}

func (x *tableWorkbook) chartValues(rowIndex int, values []any) []any {
	if len(values) < len(x.columns) {
		group := x.data.Records[rowIndex].Groups[x.data.Chart.Group]
		if strings.TrimSpace(group) == "" || group == "–" {
			group = "Tidak tercatat"
		}
		code := 0
		for i, point := range x.data.Chart.Points {
			if !point.Remainder && point.Label == group {
				code = i + 1
				break
			}
		}
		values = append(values, group, code)
		if len(x.data.Chart.Series) > 0 {
			seriesCode := 0
			for i, series := range x.data.Chart.Series {
				if x.data.Records[rowIndex].Groups[x.data.Chart.SeriesGroup] == series.Label {
					seriesCode = i + 1
				}
			}
			values = append(values, seriesCode)
		}
		if x.data.Chart.Overlapping {
			for _, point := range x.data.Chart.Points {
				member := 0
				for _, tag := range tableFacetValues(x.data, x.data.Records[rowIndex], x.data.Chart.Group) {
					if tag == point.Label {
						member = 1
					}
				}
				values = append(values, member)
			}
		}
	}
	return values
}

func (x *tableWorkbook) writeRowFormulas(rowIndex, rowNumber int, values []any) {
	// Comparison aliases stay linked to editable source cells. Recorded
	// reporting years retain tableReportingYear's precedence over event dates.
	if x.comparisonYearCol >= 0 {
		formula := fmt.Sprintf(`"%s"`, tableUnknownYear)
		if day := tableDay(x.data.Records[rowIndex].Date); day != "" {
			formula = fmt.Sprintf(`"%s"`, day[:4])
		}
		if x.data.DateCol >= 0 {
			dateCell, err := excelize.CoordinatesToCellName(x.data.DateCol+1, rowNumber)
			x.check(err)
			formula = fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy"),"%s")`, dateCell, dateCell, tableUnknownYear)
		}
		for i := len(x.comparisonYearSources) - 1; i >= 0; i-- {
			sourceCell, err := excelize.CoordinatesToCellName(x.comparisonYearSources[i]+1, rowNumber)
			x.check(err)
			// A four-digit source year is literal. Scientific notation, spaces
			// and arbitrary numeric strings must not acquire an invented year.
			valid := fmt.Sprintf(`IFERROR(AND(LEN(%s)=4,EXACT(TEXT(VALUE(%s),"0000"),%s)),FALSE)`, sourceCell, sourceCell, sourceCell)
			formula = fmt.Sprintf(`IF(%s,IF(VALUE(%s)=0,"%s",TEXT(VALUE(%s),"0")),%s)`, valid, sourceCell, tableUnknownYear, sourceCell, formula)
		}
		cell, err := excelize.CoordinatesToCellName(x.comparisonYearCol+1, rowNumber)
		x.check(err)
		x.setFormula("Data", cell, formula, textValue(values[x.comparisonYearCol]), false)
	}
	if x.comparisonMonthCol >= 0 && x.data.DateCol >= 0 {
		dateCell, err := excelize.CoordinatesToCellName(x.data.DateCol+1, rowNumber)
		x.check(err)
		cell, err := excelize.CoordinatesToCellName(x.comparisonMonthCol+1, rowNumber)
		x.check(err)
		formula := fmt.Sprintf(`IF(ISNUMBER(%s),CHOOSE(MONTH(%s),"Jan","Feb","Mar","Apr","Mei","Jun","Jul","Agu","Sep","Okt","Nov","Des"),"%s")`, dateCell, dateCell, tableUnknownMonth)
		x.setFormula("Data", cell, formula, textValue(values[x.comparisonMonthCol]), false)
	}
	// Month/quarter helper values recalculate when the source date is edited.
	groupCell := fmt.Sprintf("%s%d", x.groupLetter, rowNumber)
	if x.originalGroupCol >= 0 && x.data.Chart.Group != "Triwulan" {
		originalCell, err := excelize.CoordinatesToCellName(x.originalGroupCol+1, rowNumber)
		x.check(err)
		formula := fmt.Sprintf(`IF(OR(TRIM(%s)="",%s="–"),"Tidak tercatat",%s)`, originalCell, originalCell, originalCell)
		x.setFormula("Data", groupCell, formula, textValue(values[x.groupCol]), false)
	}
	if (x.data.Chart.Group == "Bulan" || x.data.Chart.Group == "Triwulan" || x.data.Chart.Group == "Tahun") && x.data.DateCol >= 0 {
		dateCell, err := excelize.CoordinatesToCellName(x.data.DateCol+1, rowNumber)
		x.check(err)
		formula := fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy-mm"),"Tanpa tanggal")`, dateCell, dateCell)
		if x.data.Chart.Group == "Tahun" {
			formula = fmt.Sprintf(`IF(ISNUMBER(%s),TEXT(%s,"yyyy"),"Tanpa tanggal")`, dateCell, dateCell)
		}
		if x.data.Chart.MonthOfYear {
			formula = fmt.Sprintf(`IF(ISNUMBER(%s),CHOOSE(MONTH(%s),"Jan","Feb","Mar","Apr","Mei","Jun","Jul","Agu","Sep","Okt","Nov","Des"),"Tanpa tanggal")`, dateCell, dateCell)
		}
		if x.data.Chart.Group == "Triwulan" {
			formula = fmt.Sprintf(`IF(ISNUMBER(%s),"TW "&ROUNDUP(MONTH(%s)/3,0),"Tanpa tanggal")`, dateCell, dateCell)
		}
		x.setFormula("Data", groupCell, formula, textValue(values[x.groupCol]), false)
	}
	if x.data.Chart.Group == "Rentang durasi" {
		for i, column := range x.columns {
			if column.Label == "Durasi (hari)" {
				cell, err := excelize.CoordinatesToCellName(i+1, rowNumber)
				x.check(err)
				formula := fmt.Sprintf(`IF(%s<=30,"0–30 hari",IF(%s<=60,"31–60 hari",IF(%s<=90,"61–90 hari",IF(%s<=180,"91–180 hari",">180 hari"))))`, cell, cell, cell, cell)
				x.setFormula("Data", groupCell, formula, textValue(values[x.groupCol]), false)
			}
		}
	}
	if x.data.Chart.Group == "Target selesai" && x.data.DateCol >= 0 {
		for i, column := range x.columns {
			if column.Label == "Target Selesai" {
				targetCell, err := excelize.CoordinatesToCellName(i+1, rowNumber)
				x.check(err)
				dateCell, err := excelize.CoordinatesToCellName(x.data.DateCol+1, rowNumber)
				x.check(err)
				formula := fmt.Sprintf(`IF(ISNUMBER(%s),IF(%s<=%s,"Sesuai target","Melewati target"),"Tanpa target")`, targetCell, dateCell, targetCell)
				x.setFormula("Data", groupCell, formula, textValue(values[x.groupCol]), false)
			}
		}
	}
	// EXACT keeps source spelling, case, spaces and wildcard characters literal.
	// A numeric key lets COUNTIF/SUMIF count the same categories as the portal.
	codeFormula := "0"
	for i := len(x.data.Chart.Points) - 1; i >= 0; i-- {
		if !x.data.Chart.Points[i].Remainder {
			codeFormula = fmt.Sprintf(`IF(EXACT(%s,'Diagram'!$A$%d),%d,%s)`, groupCell, i+x.pointStart, i+1, codeFormula)
		}
	}
	codeCell := fmt.Sprintf("%s%d", x.codeLetter, rowNumber)
	x.setFormula("Data", codeCell, codeFormula, textValue(values[x.codeCol]), true)
	if x.data.Chart.Overlapping {
		// Literal, delimited membership keeps overlapping groups in separate
		// helper columns without duplicating a source registration. FIND is
		// case-sensitive and does not interpret wildcard characters.
		for i := range x.data.Chart.Points {
			cell, err := excelize.CoordinatesToCellName(x.tagStart+i+1, rowNumber)
			x.check(err)
			formula := fmt.Sprintf(`IF(ISNUMBER(FIND(";"&'Diagram'!$A$%d&";",";"&SUBSTITUTE(%s,"; ",";")&";")),1,0)`, i+x.pointStart, groupCell)
			x.setFormula("Data", cell, formula, textValue(values[x.tagStart+i]), true)
		}
	}
	if len(x.data.Chart.Series) > 0 {
		seriesCell, err := excelize.CoordinatesToCellName(x.originalSeriesCol+1, rowNumber)
		x.check(err)
		seriesFormula := "0"
		for i := len(x.data.Chart.Series) - 1; i >= 0; i-- {
			letter, err := excelize.ColumnNumberToName(i + 2)
			x.check(err)
			seriesFormula = fmt.Sprintf(`IF(EXACT(%s,'Diagram'!$%s$1),%d,%s)`, seriesCell, letter, i+1, seriesFormula)
		}
		x.setFormula("Data", fmt.Sprintf("%s%d", x.seriesLetter, rowNumber), seriesFormula, textValue(values[x.seriesCodeCol]), true)
	}
}

func (x *tableWorkbook) writeNotes() {
	if x.data.Chart.RequestOutcomes || x.data.Query.Get("view") == "deadlines" || x.data.Query.Get("view") == "delays" || x.data.ServiceBacklogReview != nil {
		_, err := x.workbook.NewSheet("Catatan data")
		x.check(err)
		notes := [][2]string{{"Sumber", x.data.SourceLabel}, {"Makna dan batas data", x.data.GrainNote}, {"Pendaftaran dalam ekspor", strconv.Itoa(len(x.data.Records))}, {"Pengelompokan diagram", x.data.Chart.GroupLabel}}
		if !x.data.Chart.RequestOutcomes {
			notes[2][0] = "Baris pembentuk dalam ekspor"
		}
		if x.data.PostponementReview != nil {
			notes = append(notes, [2]string{"Frekuensi hasil filter", "Mencakup semua hasil filter, termasuk halaman lain; bukan frekuensi seluruh riwayat"}, [2]string{"Alat pada permohonan dalam hasil", strconv.Itoa(x.data.PostponementReview.Instruments)}, [2]string{"Alat dengan pengunduran berulang dalam hasil", strconv.Itoa(x.data.PostponementReview.RepeatedInstruments)})
			notes = append(notes, [2]string{"Kejadian bersama", strconv.Itoa(x.data.PostponementReview.SharedEvents)}, [2]string{"Pasangan kejadian/pelaksana (tidak aditif)", strconv.Itoa(x.data.PostponementReview.PersonEventPairs)}, [2]string{"Indikasi tahap", "Interval ketat dua milestone bertetangga pada tanggal perubahan; tanggal sama/kosong/tidak urut dan rentang awal luas tetap belum pasti. Bukan SLA atau atribusi penyebab."})
		}
		lab := "Semua laboratorium sesuai akses"
		if field := x.data.Query.Get("field"); field != "" {
			lab = explorationLabName(field)
		}
		notes = append(notes, [2]string{"Laboratorium", lab})
		if x.data.OutcomeContext != nil {
			notes = append(notes, [2]string{"Pendaftaran aktif dalam cakupan tahun/lab", strconv.Itoa(x.data.OutcomeContext.Population)})
		}
		if x.data.Period != nil {
			notes = append(notes, [2]string{"Periode", x.data.Period.Label}, [2]string{"Dasar tanggal", x.data.Period.Basis})
		}
		if x.data.Chart.Overlapping && x.data.Chart.Group == postponementPersonGroup {
			notes = append(notes, [2]string{"Pelaksana individu", "Satu kejadian terkait beberapa orang dihitung sekali untuk tiap ID pelaksana. Jumlah antarbatang tidak sama dengan kejadian unik. Penugasan snapshot bukan bukti pengubah target/penyebab."})
		}
		for i, note := range notes {
			x.check(x.workbook.SetCellValue("Catatan data", fmt.Sprintf("A%d", i+1), note[0]))
			x.check(x.workbook.SetCellValue("Catatan data", fmt.Sprintf("B%d", i+1), note[1]))
			x.check(x.workbook.SetCellStyle("Catatan data", fmt.Sprintf("A%d", i+1), fmt.Sprintf("A%d", i+1), x.headerStyle))
		}
		wrap, err := x.workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})
		x.check(err)
		x.check(x.workbook.SetCellStyle("Catatan data", "B1", fmt.Sprintf("B%d", len(notes)), wrap))
		x.setBounds("Catatan data", "B", len(notes))
		x.check(x.workbook.SetColWidth("Catatan data", "A", "A", 30))
		x.check(x.workbook.SetColWidth("Catatan data", "B", "B", 105))
	}
	if len(x.data.QuarterCoverage) > 0 {
		const sheet = "Cakupan triwulan"
		_, err := x.workbook.NewSheet(sheet)
		x.check(err)
		for i, label := range []string{"Triwulan", "Tahun", "Nilai diketahui", "Status cakupan", "Sel terisi", "Sel dalam cakupan", "Batas laporan / snapshot", "Pengesahan terakhir teramati"} {
			cell, err := excelize.CoordinatesToCellName(i+1, 1)
			x.check(err)
			x.check(x.workbook.SetCellValue(sheet, cell, label))
		}
		for i, item := range x.data.QuarterCoverage {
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
				x.check(err)
				x.check(x.workbook.SetCellValue(sheet, cell, v))
			}
		}
		x.check(x.workbook.SetCellValue(sheet, fmt.Sprintf("A%d", len(x.data.QuarterCoverage)+4), x.data.SourceLabel))
		x.check(x.workbook.SetCellValue(sheet, fmt.Sprintf("A%d", len(x.data.QuarterCoverage)+5), x.data.GrainNote))
		x.check(x.workbook.SetCellStyle(sheet, "A1", "H1", x.headerStyle))
		x.setBounds(sheet, "H", len(x.data.QuarterCoverage)+5)
		x.check(x.workbook.SetColWidth(sheet, "A", "H", 24))
	}
	calcMode, enabled := "auto", true
	x.check(x.workbook.SetCalcProps(&excelize.CalcPropsOptions{CalcMode: &calcMode, FullCalcOnLoad: &enabled, ForceFullCalc: &enabled}))
}
