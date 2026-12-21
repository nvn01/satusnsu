package portal

import (
	"bytes"
	"fmt"
	"image"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func (x *tableWorkbook) writeDiagram() {
	endRow := max(2, len(x.rows)+1)
	headerRow := strconv.Itoa(x.pointStart - 1)
	x.check(x.workbook.SetCellValue("Diagram", "A"+headerRow, x.data.Chart.GroupLabel))
	x.check(x.workbook.SetCellValue("Diagram", x.valueLetter+headerRow, x.data.Chart.ValueLabel))
	x.check(x.workbook.SetCellStyle("Diagram", "A"+headerRow, x.valueLetter+headerRow, x.headerStyle))
	groupWidth := max(12, utf8.RuneCountInString(x.data.Chart.GroupLabel)+2)
	for _, point := range x.data.Chart.Points {
		groupWidth = max(groupWidth, utf8.RuneCountInString(point.Label)+2)
	}
	x.check(x.workbook.SetColWidth("Diagram", "A", "A", float64(min(groupWidth, 255))))
	x.check(x.workbook.SetColWidth("Diagram", "B", "B", 23))
	x.check(x.workbook.SetColWidth("Diagram", "C", "C", 3))
	x.check(x.workbook.SetColWidth("Diagram", "D", "M", 12))
	lastColumn := x.valueLetter
	if len(x.data.Chart.Series) > 0 {
		for index, series := range x.data.Chart.Series {
			letter, err := excelize.ColumnNumberToName(index + 2)
			x.check(err)
			x.check(x.workbook.SetCellValue("Diagram", letter+"1", series.Label))
			x.check(x.workbook.SetCellStyle("Diagram", letter+"1", letter+"1", x.headerStyle))
			x.check(x.workbook.SetColWidth("Diagram", letter, letter, float64(max(18, utf8.RuneCountInString(series.Label)+2))))
		}
		totalLetter, err := excelize.ColumnNumberToName(len(x.data.Chart.Series) + 2)
		x.check(err)
		lastColumn = totalLetter
		x.check(x.workbook.SetCellValue("Diagram", totalLetter+"1", "Total"))
		x.check(x.workbook.SetCellStyle("Diagram", totalLetter+"1", totalLetter+"1", x.headerStyle))
		x.check(x.workbook.SetColWidth("Diagram", totalLetter, totalLetter, 12))
	}
	// A chart with no observations still writes its empty-state message in A2.
	x.setBounds("Diagram", lastColumn, max(2, x.pointStart+len(x.data.Chart.Points)-1))
	groupRange := fmt.Sprintf("'Data'!$%s$2:$%s$%d", x.codeLetter, x.codeLetter, endRow)
	amountRange := ""
	valueCol := x.data.AmountCol
	if x.data.WeightCol != nil {
		valueCol = *x.data.WeightCol
	}
	if x.feedbackWeightCol >= 0 {
		valueCol = x.feedbackWeightCol
	}
	if valueCol >= 0 {
		letter, err := excelize.ColumnNumberToName(valueCol + 1)
		x.check(err)
		amountRange = fmt.Sprintf("'Data'!$%s$2:$%s$%d", letter, letter, endRow)
	}
	x.writeSummary(amountRange)
	x.writePoints(groupRange, amountRange, endRow)
	if x.data.Chart.Type == "summary-table" && len(x.data.Chart.Points) > 0 {
		end := len(x.data.Chart.Points) + x.pointStart - 1
		x.check(x.workbook.SetConditionalFormat("Diagram", fmt.Sprintf("B6:B%d", end), []excelize.ConditionalFormatOptions{{Type: "2_color_scale", Criteria: "=", MinType: "min", MaxType: "max", MinColor: "FFF8F0", MaxColor: "F2D5AF"}}))
		x.check(x.workbook.SetConditionalFormat("Diagram", fmt.Sprintf("C6:C%d", end), []excelize.ConditionalFormatOptions{{Type: "2_color_scale", Criteria: "=", MinType: "min", MaxType: "max", MinColor: "E8F5FB", MaxColor: "82CBE8"}}))
	}
}

func (x *tableWorkbook) writeSummary(amountRange string) {
	if x.data.Chart.Type == "summary-table" {
		x.check(x.workbook.SetCellValue("Diagram", "A1", x.data.Chart.Title))
		titleStyle, err := x.workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 18, Bold: true, Color: "173D52"}})
		x.check(err)
		x.check(x.workbook.SetCellStyle("Diagram", "A1", "A1", titleStyle))
		x.check(x.workbook.SetCellValue("Diagram", "A2", fmt.Sprintf("Total tagihan bertanggal bayar (%d tagihan)", x.data.Total)))
		var total float64
		for _, point := range x.data.Chart.Points {
			total += point.Value
		}
		x.setFormula("Diagram", "A3", "SUM("+amountRange+")", strconv.FormatFloat(total, 'f', -1, 64), true)
		totalStyle, err := x.workbook.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 28, Bold: true, Color: "173D52"}, CustomNumFmt: &x.currencyFormat})
		x.check(err)
		x.check(x.workbook.SetCellStyle("Diagram", "A3", "A3", totalStyle))
		x.check(x.workbook.MergeCell("Diagram", "A3", "C3"))
		x.check(x.workbook.SetRowHeight("Diagram", 3, 40))
		x.check(x.workbook.SetCellValue("Diagram", "B5", "Porsi"))
		x.check(x.workbook.SetCellValue("Diagram", "C5", "Nilai PNBP"))
		x.check(x.workbook.SetColWidth("Diagram", "B", "B", 12))
		x.check(x.workbook.SetColWidth("Diagram", "C", "C", 25))
	}
}

func (x *tableWorkbook) writePoints(groupRange, amountRange string, endRow int) {
	for i, point := range x.data.Chart.Points {
		number := i + x.pointStart
		labelCell, valueCell := fmt.Sprintf("A%d", number), fmt.Sprintf("%s%d", x.valueLetter, number)
		x.check(x.workbook.SetCellValue("Diagram", labelCell, point.Label))
		x.check(x.workbook.SetCellStyle("Diagram", labelCell, labelCell, x.styleIDs["text"]))
		if len(x.data.Chart.Series) > 0 {
			seriesRange := fmt.Sprintf("'Data'!$%s$2:$%s$%d", x.seriesLetter, x.seriesLetter, endRow)
			groupCode := i + 1
			if point.Remainder {
				// The helper code is zero for every category outside the plotted top.
				groupCode = 0
			}
			for index, series := range x.data.Chart.Series {
				cell, err := excelize.CoordinatesToCellName(index+2, number)
				x.check(err)
				if len(series.Missing) > i && series.Missing[i] {
					continue
				}
				formula := fmt.Sprintf("COUNTIFS(%s,%d,%s,%d)", groupRange, groupCode, seriesRange, index+1)
				if x.data.Chart.Currency || x.data.WeightCol != nil || x.feedbackWeightCol >= 0 {
					formula = fmt.Sprintf("SUMIFS(%s,%s,%d,%s,%d)", amountRange, groupRange, groupCode, seriesRange, index+1)
				}
				x.setFormula("Diagram", cell, formula, strconv.FormatFloat(series.Values[i], 'f', -1, 64), true)
				x.check(x.workbook.SetCellStyle("Diagram", cell, cell, x.styleIDs["number"]))
			}
			totalLetter, err := excelize.ColumnNumberToName(len(x.data.Chart.Series) + 2)
			x.check(err)
			lastSeriesLetter, err := excelize.ColumnNumberToName(len(x.data.Chart.Series) + 1)
			x.check(err)
			totalCell := fmt.Sprintf("%s%d", totalLetter, number)
			if !point.Missing {
				x.setFormula("Diagram", totalCell, fmt.Sprintf("SUM(B%d:%s%d)", number, lastSeriesLetter, number), strconv.FormatFloat(point.Value, 'f', -1, 64), true)
			}
			x.check(x.workbook.SetCellStyle("Diagram", totalCell, totalCell, x.styleIDs["number"]))
			continue
		}
		formula := fmt.Sprintf("COUNTIF(%s,%d)", groupRange, i+1)
		if x.data.Chart.Overlapping {
			letter, err := excelize.ColumnNumberToName(x.tagStart + i + 1)
			x.check(err)
			formula = fmt.Sprintf("SUM('Data'!$%s$2:$%s$%d)", letter, letter, endRow)
		}
		if x.data.Chart.Type == "likert" {
			for index, column := range x.data.Columns {
				if column.Label == "Nilai Jawaban" {
					letter, err := excelize.ColumnNumberToName(index + 1)
					x.check(err)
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
		if x.data.Chart.Currency || x.data.WeightCol != nil || x.feedbackWeightCol >= 0 {
			formula = fmt.Sprintf("SUMIF(%s,%d,%s)", groupRange, i+1, amountRange)
		}
		if point.Remainder {
			formula = fmt.Sprintf("COUNTA('Data'!$A$2:$A$%d)-SUM(%s%d:%s%d)", endRow, x.valueLetter, x.pointStart, x.valueLetter, number-1)
			if x.data.Chart.Currency {
				formula = fmt.Sprintf("SUM(%s)-SUM(%s%d:%s%d)", amountRange, x.valueLetter, x.pointStart, x.valueLetter, number-1)
			}
		}
		x.setFormula("Diagram", valueCell, formula, strconv.FormatFloat(point.Value, 'f', -1, 64), true)
		kind := "number"
		if x.data.Chart.Currency {
			kind = "currency"
		}
		x.check(x.workbook.SetCellStyle("Diagram", valueCell, valueCell, x.styleIDs[kind]))
		if x.data.Chart.Type == "likert" {
			style := x.base
			format := "0.00"
			style.CustomNumFmt = &format
			id, err := x.workbook.NewStyle(&style)
			x.check(err)
			x.check(x.workbook.SetCellStyle("Diagram", valueCell, valueCell, id))
		}
		if x.data.Chart.Type == "summary-table" {
			var total float64
			for _, item := range x.data.Chart.Points {
				total += item.Value
			}
			share := 0.0
			if total > 0 {
				share = point.Value / total
			}
			shareCell := fmt.Sprintf("B%d", number)
			x.setFormula("Diagram", shareCell, fmt.Sprintf("IFERROR(C%d/$A$3,0)", number), strconv.FormatFloat(share, 'f', -1, 64), true)
			percentageFormat := "0.0%"
			percentageStyle := x.base
			percentageStyle.CustomNumFmt = &percentageFormat
			style, err := x.workbook.NewStyle(&percentageStyle)
			x.check(err)
			x.check(x.workbook.SetCellStyle("Diagram", shareCell, shareCell, style))
		}
	}
}

func (x *tableWorkbook) addChart(chartImages [][]byte) {
	if len(x.data.Chart.Points) > 0 && x.data.Chart.Type != "summary-table" {
		anchor := "D1"
		if x.data.Chart.Type == "map" && len(chartImages) > 0 && len(chartImages[0]) > 0 {
			config, _, err := image.DecodeConfig(bytes.NewReader(chartImages[0]))
			x.check(err)
			if err == nil {
				scale := 960.0 / float64(config.Width)
				x.check(x.workbook.AddPictureFromBytes("Diagram", "D1", &excelize.Picture{Extension: ".png", File: chartImages[0], Format: &excelize.GraphicOptions{ScaleX: scale, ScaleY: scale}}))
				anchor = "D" + strconv.Itoa(3+int(float64(config.Height)*scale/20))
			}
		}
		chartType := excelize.Bar
		if x.data.Chart.Type == "column" {
			chartType = excelize.Col
		}
		if x.data.Chart.Type == "grouped-column" || x.data.Chart.Type == "heatmap" {
			chartType = excelize.Col
		}
		if x.data.Chart.Type == "line" {
			chartType = excelize.Line
		}
		if x.data.Chart.Type == "dot" || x.data.Chart.Type == "bullet" {
			chartType = excelize.Bar
		}
		if x.data.Chart.Type == "doughnut" {
			chartType = excelize.Doughnut
		}
		if x.data.Chart.Type == "pie" {
			chartType = excelize.Pie
		}
		if x.data.Chart.Type == "stacked-bar" {
			chartType, anchor = excelize.BarStacked, "G1"
		}
		if x.data.Chart.Type == "stacked-column" {
			chartType = excelize.ColStacked
		}
		if x.data.Chart.Type == "target" {
			chartType = excelize.BarPercentStacked
		}
		if x.data.Chart.Type == "progress" {
			chartType = excelize.BarStacked
		}
		if len(x.data.Chart.Series) > 0 {
			letter, err := excelize.ColumnNumberToName(len(x.data.Chart.Series) + 4)
			x.check(err)
			anchor = letter + "1"
		}
		axisFormat, valueFormat := "#,##0", "#,##0"
		if x.data.Chart.Currency {
			axisFormat, valueFormat = `"Rp" 0,," jt"`, `"Rp" 0.0,," jt"`
		}
		if x.data.Chart.Percentage {
			axisFormat = "0%"
		}
		zero := 0.0
		var maximum *float64
		if x.data.Chart.Type == "likert" {
			four := 4.0
			maximum = &four
			axisFormat, valueFormat = "0.0", "0.00"
		}
		end := len(x.data.Chart.Points) + 1
		font := excelize.Font{Family: "Calibri", Size: 11, Color: "173D52"}
		titleFont := font
		titleFont.Size, titleFont.Bold = 16, true
		legend := excelize.ChartLegend{Position: "none", Font: &font}
		plot := excelize.ChartPlotArea{ShowVal: true, NumFmt: excelize.ChartNumFmt{CustomNumFmt: valueFormat}}
		fillColor := "056992"
		if x.data.Chart.Points[0].Color != "" {
			fillColor = x.data.Chart.Points[0].Color
		}
		series := []excelize.ChartSeries{{Name: "'Diagram'!$B$1", Categories: fmt.Sprintf("'Diagram'!$A$2:$A$%d", end), Values: fmt.Sprintf("'Diagram'!$B$2:$B$%d", end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{fillColor}}, DataLabel: excelize.ChartDataLabel{Font: font}, DataLabelPosition: excelize.ChartDataLabelsPositionOutsideEnd}}
		varyColors := false
		if chartType == excelize.Doughnut || chartType == excelize.Pie {
			varyColors, legend.Position = true, "right"
			plot.ShowVal, plot.ShowPercent = false, true
			plot.NumFmt = excelize.ChartNumFmt{CustomNumFmt: "0.0%"}
			for index, point := range x.data.Chart.Points {
				color := point.Color
				if color == "" {
					color = tableDonutColors[index%len(tableDonutColors)]
				}
				series[0].DataPoint = append(series[0].DataPoint, excelize.ChartDataPoint{Index: index, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
			}
		}
		if len(x.data.Chart.Series) > 0 {
			plot.ShowVal, legend.Position = false, "bottom"
			series = []excelize.ChartSeries{}
			for index, item := range x.data.Chart.Series {
				letter, err := excelize.ColumnNumberToName(index + 2)
				x.check(err)
				series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'Diagram'!$%s$1", letter), Categories: fmt.Sprintf("'Diagram'!$A$2:$A$%d", end), Values: fmt.Sprintf("'Diagram'!$%s$2:$%s$%d", letter, letter, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{item.Color}}, DataLabel: excelize.ChartDataLabel{Font: font}})
			}
		}
		overlap := 100
		if x.data.Chart.Type == "grouped-bar" || x.data.Chart.Type == "grouped-column" || x.data.Chart.Type == "heatmap" {
			overlap = 0
		}
		x.check(x.workbook.AddChart("Diagram", anchor, &excelize.Chart{
			Type:       chartType,
			Series:     series,
			Title:      excelize.ChartTitle{Font: &titleFont, Paragraph: []excelize.RichTextRun{{Text: x.data.Chart.Title, Font: &titleFont}}},
			Legend:     legend,
			Dimension:  excelize.ChartDimension{Width: 960, Height: uint(max(460, min(len(x.data.Chart.Points)*28, 1200)))},
			PlotArea:   plot,
			XAxis:      excelize.ChartAxis{Font: font, ReverseOrder: chartType == excelize.Bar || chartType == excelize.BarStacked || chartType == excelize.BarPercentStacked},
			YAxis:      excelize.ChartAxis{Font: font, Minimum: &zero, Maximum: maximum, NumFmt: excelize.ChartNumFmt{CustomNumFmt: axisFormat}},
			HoleSize:   38,
			VaryColors: &varyColors,
			Overlap:    &overlap,
		}))
	} else if x.data.Chart.Type != "summary-table" {
		x.check(x.workbook.SetCellValue("Diagram", "A2", "Tidak ada data sesuai filter."))
	}
}
