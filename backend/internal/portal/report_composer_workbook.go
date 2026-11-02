package portal

import (
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// The selected report is a value snapshot, not another institutional source.
// It retains every forming row and its source IDs. Chart cells are copied from
// the same scoped adapter; unavailable values stay blank, including quiet
// quarters without sufficient source coverage.
func reportComposerWorkbook(choice reportComposerSelection, parts []reportComposerPart, generated time.Time) (*excelize.File, error) {
	w := excelize.NewFile()
	var first error
	check := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	check(w.SetSheetName("Sheet1", "Daftar laporan"))
	border := []excelize.Border{{Type: "bottom", Color: "D5DEE5", Style: 1}}
	base, err := w.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11}, Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}, Border: border})
	check(err)
	header, err := w.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11, Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"21465D"}}, Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}, Border: border})
	check(err)
	styles := map[string]int{"text": base}
	for kind, format := range map[string]string{"number": "#,##0.########", "currency": `"Rp" #,##0.##`, "date": "dd mmm yyyy"} {
		style, err := w.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11}, Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}, Border: border, CustomNumFmt: &format})
		check(err)
		styles[kind] = style
	}
	setRow := func(sheet string, row int, values []any) {
		cell, _ := excelize.CoordinatesToCellName(1, row)
		check(w.SetSheetRow(sheet, cell, &values))
	}
	check(w.SetCellValue("Daftar laporan", "A1", "Laporan terpilih Satu SNSU"))
	year := choice.Year
	if year == "0" {
		year = "Semua tahun sumber"
	}
	scope := map[string]string{"": "Seluruh SNSU sesuai akses", "SNSU_MRB": "SNSU MRB", "SNSU_TK": "SNSU TK"}[choice.Scope]
	metadata := [][]any{{"Tahun pilihan", year}, {"Cakupan", scope}, {"Laboratorium", choice.Field}, {"Sublingkup / detail", strings.TrimSpace(choice.Subscope + " / " + choice.Measurement)}, {"Dibuat", generated.In(time.FixedZone("WIB", 7*60*60)).Format("02 Jan 2006 15:04 WIB")}, {"Cara membaca", "Setiap bagian memiliki kohort dan dasar tanggal sendiri. Jangan menjumlahkan jumlah baris antarbagian sebagai satu total layanan."}, {"Batas data", "Berkas ini adalah snapshot hasil pilihan. Sumber, cutoff, nilai kosong, dan cakupan parsial dipertahankan per bagian; tahun pilihan bukan jaminan satu tahun lengkap."}}
	for i, row := range metadata {
		setRow("Daftar laporan", i+3, row)
	}
	headers := []any{"Submenu", "Isi / diagram", "Lembar data", "Lembar diagram", "Baris pembentuk", "Sumber", "Dasar dan cakupan", "Cutoff resmi / sumber", "Tanggal pertama teramati", "Tanggal terakhir teramati", "Catatan makna / batas data"}
	setRow("Daftar laporan", 12, headers)
	check(w.SetCellStyle("Daftar laporan", "A12", "K12", header))
	check(w.SetColWidth("Daftar laporan", "A", "B", 34))
	check(w.SetColWidth("Daftar laporan", "C", "E", 22))
	check(w.SetColWidth("Daftar laporan", "F", "G", 45))
	check(w.SetColWidth("Daftar laporan", "H", "J", 24))
	check(w.SetColWidth("Daftar laporan", "K", "K", 80))
	for index, part := range parts {
		data := part.Data
		prefix := fmt.Sprintf("%02d", index+1)
		dataSheet, chartSheet := prefix+" Data", prefix+" Diagram"
		_, err := w.NewSheet(dataSheet)
		check(err)
		_, err = w.NewSheet(chartSheet)
		check(err)
		columns, rows := tableExportRows(data)
		labels := make([]any, len(columns))
		for i, column := range columns {
			labels[i] = column.Label
		}
		setRow(dataSheet, 1, labels)
		lastLetter, err := excelize.ColumnNumberToName(len(columns))
		check(err)
		check(w.SetCellStyle(dataSheet, "A1", lastLetter+"1", header))
		for ri, row := range rows {
			for ci, value := range row {
				cell, err := excelize.CoordinatesToCellName(ci+1, ri+2)
				check(err)
				kind := columns[ci].Type
				if kind == "number" || kind == "currency" {
					if number, known := parseTableNumber(value); known {
						value = number
					} else {
						value = nil
					}
				}
				if kind == "date" {
					if date, err := time.Parse("2006-01-02", tableDay(textValue(value))); err == nil {
						value = date
					}
				}
				// SetCellValue writes strings as strings; source text beginning
				// '=' is never promoted to an executable workbook formula.
				check(w.SetCellValue(dataSheet, cell, value))
			}
		}
		for ci, column := range columns {
			letter, _ := excelize.ColumnNumberToName(ci + 1)
			style := styles[column.Type]
			if style == 0 {
				style = base
			}
			if len(rows) > 0 {
				check(w.SetCellStyle(dataSheet, letter+"2", fmt.Sprintf("%s%d", letter, len(rows)+1), style))
			}
			width := 24.0
			if column.Type == "text" {
				width = 34
			}
			check(w.SetColWidth(dataSheet, letter, letter, width))
		}
		check(w.SetPanes(dataSheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}))
		check(reportComposerDiagram(w, chartSheet, data, header, base))
		basis, cutoff, firstDate, lastDate := "", "Belum tercatat", "", ""
		if data.Period != nil {
			basis = data.Period.Label + " · " + data.Period.Basis
			firstDate = data.Period.FirstDate
			lastDate = data.Period.LastDate
			if data.Period.Cutoff != "" {
				cutoff = data.Period.Cutoff
			}
		}
		setRow("Daftar laporan", index+13, []any{part.Section.Title, data.Chart.Title, dataSheet, chartSheet, len(rows), data.SourceLabel, basis, cutoff, firstDate, lastDate, data.GrainNote})
		check(w.SetCellStyle("Daftar laporan", fmt.Sprintf("A%d", index+13), fmt.Sprintf("K%d", index+13), base))
		check(w.SetCellHyperLink("Daftar laporan", fmt.Sprintf("C%d", index+13), "'"+dataSheet+"'!A1", "Location"))
		check(w.SetCellHyperLink("Daftar laporan", fmt.Sprintf("D%d", index+13), "'"+chartSheet+"'!A1", "Location"))
		if len(data.QuarterCoverage) > 0 {
			check(reportComposerCoverage(w, prefix+" Cakupan", data, header, base))
		}
	}
	check(w.SetCellStyle("Daftar laporan", "A3", "A9", header))
	check(w.SetCellStyle("Daftar laporan", "B3", "B9", base))
	check(w.SetPanes("Daftar laporan", &excelize.Panes{Freeze: true, YSplit: 12, TopLeftCell: "A13", ActivePane: "bottomLeft"}))
	if first != nil {
		_ = w.Close()
		return nil, first
	}
	return w, nil
}

func reportComposerDiagram(w *excelize.File, sheet string, data *tableData, header, base int) error {
	var first error
	check := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	chart := data.Chart
	labels := []any{chart.GroupLabel}
	if labels[0] == "" {
		labels[0] = chart.Group
	}
	if len(chart.Series) > 0 {
		for _, series := range chart.Series {
			labels = append(labels, series.Label)
		}
	} else {
		labels = append(labels, chart.ValueLabel)
	}
	check(w.SetSheetRow(sheet, "A1", &labels))
	lastCol, _ := excelize.ColumnNumberToName(len(labels))
	check(w.SetCellStyle(sheet, "A1", lastCol+"1", header))
	for i, point := range chart.Points {
		values := []any{point.Label}
		if len(chart.Series) > 0 {
			for _, series := range chart.Series {
				var value any
				if i < len(series.Values) && !(i < len(series.Missing) && series.Missing[i]) {
					value = series.Values[i]
				}
				values = append(values, value)
			}
		} else {
			var value any
			if !point.Missing {
				value = point.Value
			}
			values = append(values, value)
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		check(w.SetSheetRow(sheet, cell, &values))
	}
	check(w.SetColWidth(sheet, "A", "A", 48))
	if len(labels) > 1 {
		check(w.SetColWidth(sheet, "B", lastCol, 24))
	}
	if len(chart.Points) > 0 {
		check(w.SetCellStyle(sheet, "A2", fmt.Sprintf("%s%d", lastCol, len(chart.Points)+1), base))
	}
	notesRow := len(chart.Points) + 4
	for i, note := range []string{chart.Title, data.SourceLabel, data.GrainNote, "Nilai kosong berarti belum tersedia, bukan nol. Data mentah dan identitas sumber ada pada lembar Data dengan nomor bagian yang sama."} {
		cell := fmt.Sprintf("A%d", notesRow+i)
		check(w.SetCellValue(sheet, cell, note))
		check(w.MergeCell(sheet, cell, fmt.Sprintf("F%d", notesRow+i)))
		check(w.SetCellStyle(sheet, cell, fmt.Sprintf("F%d", notesRow+i), base))
	}
	kind, supported := excelize.Col, true
	switch chart.Type {
	case "bar", "grouped-bar":
		kind = excelize.Bar
	case "column", "grouped-column":
		kind = excelize.Col
	case "line":
		kind = excelize.Line
	case "pie":
		kind = excelize.Pie
	case "doughnut":
		kind = excelize.Doughnut
	case "stacked-column":
		kind = excelize.ColStacked
	case "stacked-bar":
		kind = excelize.BarStacked
	default:
		supported = false
	}
	if len(chart.Points) == 0 || !supported {
		message := "Tidak ada angka diagram untuk pilihan ini."
		if len(chart.Points) > 0 {
			message = "Bentuk diagram khusus ditampilkan sebagai tabel angka di sini; bentuk lengkap tersedia pada portal."
		}
		check(w.SetCellValue(sheet, fmt.Sprintf("A%d", notesRow+5), message))
		return first
	}
	series := []excelize.ChartSeries{}
	end := len(chart.Points) + 1
	category := fmt.Sprintf("'%s'!$A$2:$A$%d", sheet, end)
	if len(chart.Series) > 0 {
		for i, item := range chart.Series {
			letter, _ := excelize.ColumnNumberToName(i + 2)
			color := strings.TrimPrefix(item.Color, "#")
			if len(color) != 6 {
				color = mrbPalette[i%len(mrbPalette)]
			}
			series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'%s'!$%s$1", sheet, letter), Categories: category, Values: fmt.Sprintf("'%s'!$%s$2:$%s$%d", sheet, letter, letter, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
		}
	} else {
		series = []excelize.ChartSeries{{Name: fmt.Sprintf("'%s'!$B$1", sheet), Categories: category, Values: fmt.Sprintf("'%s'!$B$2:$B$%d", sheet, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"056992"}}}}
	}
	zero := 0.0
	check(w.AddChart(sheet, "H2", &excelize.Chart{Type: kind, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: chart.Title}}}, Dimension: excelize.ChartDimension{Width: 840, Height: 440}, Legend: excelize.ChartLegend{Position: "bottom"}, YAxis: excelize.ChartAxis{Minimum: &zero}, ShowBlanksAs: "gap"}))
	return first
}

func reportComposerCoverage(w *excelize.File, sheet string, data *tableData, header, base int) error {
	if _, err := w.NewSheet(sheet); err != nil {
		return err
	}
	labels := []any{"Triwulan", "Tahun", "Nilai diketahui", "Status cakupan", "Sel terisi", "Sel dalam cakupan", "Cutoff laporan / snapshot", "Pengesahan terakhir teramati"}
	if err := w.SetSheetRow(sheet, "A1", &labels); err != nil {
		return err
	}
	if err := w.SetCellStyle(sheet, "A1", "H1", header); err != nil {
		return err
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
		state := map[string]string{"reported": "Terisi dalam cakupan", "partial": "Parsial", "missing": "Belum tersedia"}[item.Status]
		row := []any{item.Label, item.Year, value, state, known, total, item.Cutoff, item.ObservedThrough}
		cell := fmt.Sprintf("A%d", i+2)
		if err := w.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}
	if err := w.SetColWidth(sheet, "A", "H", 24); err != nil {
		return err
	}
	if len(data.QuarterCoverage) > 0 {
		return w.SetCellStyle(sheet, "A2", fmt.Sprintf("H%d", len(data.QuarterCoverage)+1), base)
	}
	return nil
}
