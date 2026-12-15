package portal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// The public, data-free layout is authored separately. Runtime values always
// come from database records, never from an uploaded reference workbook.
type mrbReport struct {
	w          *excelize.File
	source     mrbBook
	read       *reportEvaluator
	values     map[string]map[string]*reportCell
	next       map[string]int
	widths     map[string][]float64
	streamed   map[string]bool
	err        error
	styles     map[string]int
	missing    map[string]string
	chartsByID map[string]excelize.Chart
	drawings   []mrbReportChart
}

func (b *mrbReport) check(err error) {
	if b.err == nil && err != nil {
		b.err = err
	}
}
func (b *mrbReport) cell(sheet, cell string, value any) {
	if b.values[sheet] == nil {
		b.values[sheet] = map[string]*reportCell{}
	}
	if s, ok := value.(string); ok {
		s = strings.TrimSpace(strings.NewReplacer("_x000B_", "\n", "\v", "\n", "\r\n", "\n").Replace(s))
		value = s
		if s == "" {
			value = nil
		}
	}
	b.values[sheet][cell] = &reportCell{Cell: cell, Value: value}
	b.check(b.w.SetCellValue(sheet, cell, value))
}
func (b *mrbReport) formula(sheet, cell, formula string) {
	b.cell(sheet, cell, nil)
	b.values[sheet][cell].Formula = formula
	b.check(b.w.SetCellFormula(sheet, cell, formula))
}
func (b *mrbReport) value(sheet, col string, row int) any {
	cell := fmt.Sprintf("%s%d", col, row)
	v, err := b.read.cell(sheet, cell)
	if err != nil {
		b.missing[sheet+"!"+cell] = "Rumus sumber tidak valid; hasil dibiarkan kosong."
		return nil
	}
	if v.kind == 'n' {
		return v.number
	}
	if v.kind == 's' {
		return v.text
	}
	return nil
}
func (b *mrbReport) text(sheet, col string, row int) string {
	return strings.TrimSpace(textValue(b.value(sheet, col, row)))
}
func mrbRows(source mrbBook, sheet string) []int {
	rows := make([]int, 0, len(source[sheet]))
	for r := range source[sheet] {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	return rows
}
func (b *mrbReport) style(sheet string, row, first, last int, name string) {
	if sheet == "Rekap PNBP" && (name == "body" || name == "number" || name == "decimal" || name == "money" || name == "percent") {
		if value := b.values[sheet][fmt.Sprintf("B%d", row)]; value != nil {
			if year, ok := value.Value.(float64); ok && year >= 2027 {
				name += "-future"
			}
		}
	}
	b.check(b.w.SetCellStyle(sheet, fmt.Sprintf("%s%d", mrbColName(first), row), fmt.Sprintf("%s%d", mrbColName(last), row), b.styleID(sheet, name)))
}
func (b *mrbReport) styleID(sheet, name string) int {
	prefix := ""
	switch sheet {
	case "Ringkasan", "SDM", "Rekap PNBP", "PNBP Per Lab", "Sertifikat", "Rekap Rincian Sertifikat", "Data Grafik", "Layanan SPARTA", "Sertifikat SPARTA", "Pelanggan SPARTA", "Aktivitas Layanan":
		prefix = "monthly-"
	}
	if id, ok := b.styles[prefix+name]; ok {
		return id
	}
	return b.styles[name]
}
func (b *mrbReport) row(sheet string, row int, values []any, style string, widths []float64) {
	for i, v := range values {
		b.cell(sheet, fmt.Sprintf("%s%d", mrbColName(i+2), row), v)
	}
	b.style(sheet, row, 2, len(values)+1, style)
	b.check(b.w.SetRowHeight(sheet, row, mrbRowHeight(values, widths)))
}

func mrbRowHeight(values []any, widths []float64) float64 {
	height := 21.0
	for i, v := range values {
		if i >= len(widths) {
			continue
		}
		// Numeric display formats determine their width. Raw percentage precision
		// must not create wrapped, multi-line rows in a compact report.
		if _, ok := v.(string); !ok {
			continue
		}
		lines := 0
		for _, line := range strings.Split(textValue(v), "\n") {
			lines += max(1, int(math.Ceil(float64(utf8.RuneCountInString(line))/max(5, widths[i]-3))))
		}
		height = max(height, float64(lines)*15+5)
	}
	return min(409, height)
}

func mrbNumberStyle(header string, value any) string {
	var number float64
	switch n := value.(type) {
	case float64:
		number = n
	case int:
		number = float64(n)
	default:
		return ""
	}
	header = strings.ToLower(strings.TrimSpace(header))
	if strings.Contains(header, "tahun") {
		return "year"
	}
	if strings.TrimSuffix(header, ".") == "no" {
		return "ordinal"
	}
	if number != math.Trunc(number) {
		return "decimal"
	}
	return "number"
}

func (b *mrbReport) table(sheet, title string, headers []string, widths []float64, rows [][]any) (int, int) {
	widths = append([]float64(nil), widths...)
	for i, width := range widths {
		widths[i] = min(width, 80)
		if i >= len(headers) {
			continue
		}
		switch headers[i] {
		case "Lab", "Laboratorium", "Lab / lokasi":
			widths[i] = min(widths[i], 22)
		case "Tahun":
			// Ringkasan reuses this column for its sheet-name links below the charts.
			if sheet != "Ringkasan" {
				widths[i] = min(widths[i], 10)
			}
		case "Tim / jabatan", "Jabatan / catatan sumber":
			widths[i] = min(widths[i], 42)
		}
	}
	r := b.next[sheet]
	if r == 0 {
		r = 5
	}
	current := b.widths[sheet]
	for len(current) < len(widths) {
		current = append(current, 0)
	}
	for i, width := range widths {
		current[i] = max(current[i], width)
	}
	b.widths[sheet] = current
	end := mrbColName(len(headers) + 1)
	b.cell(sheet, fmt.Sprintf("B%d", r), title)
	b.check(b.w.MergeCell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("%s%d", end, r)))
	b.style(sheet, r, 2, len(headers)+1, "section")
	b.check(b.w.SetRowHeight(sheet, r, 23))
	h := make([]any, len(headers))
	for i, s := range headers {
		h[i] = s
	}
	b.row(sheet, r+1, h, "header", widths)
	if b.styleID(sheet, "header") == b.styles["monthly-header"] {
		b.style(sheet, r+1, 2, 2, "label-header")
	}
	for i, data := range rows {
		b.row(sheet, r+2+i, data, "body", widths)
		if b.styleID(sheet, "body") == b.styles["monthly-body"] {
			b.style(sheet, r+2+i, 2, 2, "label")
		}
		for c, value := range data {
			if name := mrbNumberStyle(headers[c], value); name != "" {
				b.style(sheet, r+2+i, c+2, c+2, name)
			}
		}
	}
	b.next[sheet] = r + len(rows) + 4
	return r + 2, r + len(rows) + 1
}
func (b *mrbReport) money(sheet string, start, end int, cols ...int) {
	for _, col := range cols {
		for row := start; row <= end; row++ {
			b.style(sheet, row, col, col, "money")
		}
	}
}

// Reserve space now, but add drawings after every table has supplied its final
// column widths. Later sections can otherwise stretch an earlier chart.
func (b *mrbReport) chart(sheet, anchor string, row int, chart *excelize.Chart) {
	for r := row; r < row+mrbChartRows(chart); r++ {
		b.check(b.w.SetRowHeight(sheet, r, 20))
	}
	b.drawings = append(b.drawings, mrbReportChart{sheet: sheet, anchor: anchor, chart: *chart})
}
func (b *mrbReport) total(sheet, label string, start, end, first, last int) int {
	r := end + 1
	b.cell(sheet, fmt.Sprintf("B%d", r), label)
	for c := first; c <= last; c++ {
		col := mrbColName(c)
		// An entirely unfilled period stays blank, not a false reported zero.
		b.formula(sheet, fmt.Sprintf("%s%d", col, r), fmt.Sprintf(`IF(COUNT(%s%d:%s%d)=0,"",SUM(%s%d:%s%d))`, col, start, col, end, col, start, col, end))
	}
	b.style(sheet, r, 2, last, "total")
	b.check(b.w.SetRowHeight(sheet, r, 27))
	return r
}
func (b *mrbReport) sourceTable(sheet, title, source string, first, last int, cols, headers []string, widths []float64, required string) {
	rows := [][]any{}
	for _, r := range mrbRows(b.source, source) {
		if r < first || r > last || required != "" && b.text(source, required, r) == "" {
			continue
		}
		v := []any{}
		for _, col := range cols {
			v = append(v, b.value(source, col, r))
		}
		rows = append(rows, v)
	}
	b.table(sheet, title, headers, widths, rows)
}

func standardMRBReport(source mrbBook, data mrbPerformanceData, items []reportCertificate, analytics ...[]mrbAnalyticsTable) (*excelize.File, error) {
	content, err := standardMRBReportBytes(source, data, items, analytics...)
	if err != nil {
		return nil, err
	}
	return excelize.OpenReader(bytes.NewReader(content))
}

func standardMRBReportBytes(source mrbBook, data mrbPerformanceData, items []reportCertificate, analytics ...[]mrbAnalyticsTable) ([]byte, error) {
	_, book, _, err := loadReportFormat("mrb")
	if err != nil {
		return nil, err
	}
	// Resolve known source formula faults, but do not replace the official
	// reporting certificate table with a different snapshot or counting grain.
	populateReportMRB(book, source, mrbPerformanceData{})
	template, err := reportFormats.ReadFile("templates/mrb-standard.xlsx")
	if err != nil {
		return nil, err
	}
	w, err := excelize.OpenReader(bytes.NewReader(template))
	if err != nil {
		return nil, err
	}
	// StreamWriter serializes the sheet view when it starts. Clear the template
	// panes before streaming the certificate appendix as well as normal sheets.
	for _, sheet := range w.GetSheetList() {
		if err := w.SetPanes(sheet, &excelize.Panes{}); err != nil {
			w.Close()
			return nil, err
		}
	}
	b := &mrbReport{w: w, source: source, read: newReportEvaluator(book), values: map[string]map[string]*reportCell{}, next: map[string]int{}, widths: map[string][]float64{}, styles: map[string]int{}, missing: map[string]string{}, chartsByID: map[string]excelize.Chart{}}
	b.makeStyles()
	b.finance()
	b.certificates(data)
	b.planning()
	b.staff()
	b.stakeholders()
	b.roadmap()
	b.activities()
	b.risk()
	b.regulations()
	b.cooperation()
	b.charts(data)
	if len(analytics) > 0 {
		b.analyticsExtras(analytics[0])
	}
	b.summary(data)
	filtered := []reportCertificate{}
	for _, item := range items {
		if reportCertificateDirectorate(item) == "SNSU_MRB" {
			filtered = append(filtered, item)
		}
	}
	b.certificateSources(filtered)
	for _, sheet := range w.GetSheetList() {
		if sheet == "Baris Rekap MRB" {
			b.check(w.DeleteSheet(sheet))
		}
	}
	b.notes(len(filtered))
	b.finish()
	if b.err != nil {
		w.Close()
		return nil, b.err
	}
	cached, err := b.cacheWorkbook()
	w.Close()
	if err != nil {
		return nil, err
	}
	return cached, nil
}

func (b *mrbReport) makeStyles() {
	// Numeric summaries follow the PNBP Per Lab reference: green section bars,
	// peach values and a thin black grid. Narrative registers use warm neutrals.
	// Titles remain plain and unfilled.
	for _, s := range []struct {
		name, fill, color, border, horizontal string
		size                                  float64
		bold                                  bool
		format                                string
	}{
		{"title", "", "000000", "", "left", 12, true, ""},
		{"note", "", "000000", "", "left", 11, false, ""},
		{"section", "DDD5C3", "000000", "", "center", 11, true, ""},
		{"header", "EAE4D7", "000000", "000000", "center", 11, true, ""},
		{"body", "FCFAF6", "000000", "000000", "", 11, false, ""},
		{"indicator", "FCFAF6", "000000", "000000", "left", 11, false, ""},
		{"center", "FCFAF6", "000000", "000000", "center", 11, false, ""},
		{"total", "EAE4D7", "000000", "000000", "", 11, true, "#,##0"},
		{"decimal-total", "EAE4D7", "000000", "000000", "", 11, true, "#,##0.00"},
		{"number", "FCFAF6", "000000", "000000", "right", 11, false, "#,##0"},
		{"decimal", "FCFAF6", "000000", "000000", "right", 11, false, "#,##0.00"},
		{"ordinal", "FCFAF6", "000000", "000000", "center", 11, false, "0"},
		{"year", "FCFAF6", "000000", "000000", "right", 11, false, "0"},
		{"money", "FCFAF6", "000000", "000000", "right", 11, false, `"Rp" #,##0;[Red]("Rp" #,##0);"Rp" 0`},
		{"money-total", "EAE4D7", "000000", "000000", "right", 11, true, `"Rp" #,##0;[Red]("Rp" #,##0);"Rp" 0`},
		{"percent", "FCFAF6", "000000", "000000", "right", 11, false, "0.0%"},
		{"monthly-section", "C6E0B4", "000000", "", "center", 11, true, ""},
		{"monthly-header", "FCE4D6", "000000", "000000", "center", 11, true, ""},
		{"monthly-label-header", "FFFFFF", "000000", "000000", "center", 11, true, ""},
		{"monthly-body", "FCE4D6", "000000", "000000", "", 11, false, ""},
		{"monthly-label", "FFFFFF", "000000", "000000", "left", 11, false, ""},
		{"monthly-total", "FCE4D6", "000000", "000000", "", 11, true, "#,##0"},
		{"monthly-number", "FCE4D6", "000000", "000000", "right", 11, false, "#,##0"},
		{"monthly-decimal", "FCE4D6", "000000", "000000", "right", 11, false, "#,##0.00"},
		{"monthly-ordinal", "FCE4D6", "000000", "000000", "center", 11, false, "0"},
		{"monthly-year", "FFFFFF", "000000", "000000", "right", 11, false, "0"},
		{"monthly-number-future", "FFFFFF", "000000", "000000", "right", 11, false, "#,##0"},
		{"monthly-decimal-future", "FFFFFF", "000000", "000000", "right", 11, false, "#,##0.00"},
		{"monthly-body-future", "FFFFFF", "000000", "000000", "", 11, false, ""},
		{"monthly-percent", "FCE4D6", "000000", "000000", "right", 11, false, "0.0%"},
		{"monthly-percent-future", "FFFFFF", "000000", "000000", "right", 11, false, "0.0%"},
		{"monthly-money", "FCE4D6", "000000", "000000", "right", 11, false, `"Rp" #,##0;[Red]("Rp" #,##0);"Rp" 0`},
		{"monthly-money-future", "FFFFFF", "000000", "000000", "right", 11, false, `"Rp" #,##0;[Red]("Rp" #,##0);"Rp" 0`},
		{"monthly-money-total", "FCE4D6", "000000", "000000", "right", 11, true, `"Rp" #,##0;[Red]("Rp" #,##0);"Rp" 0`},
	} {
		style := &excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: s.size, Bold: s.bold, Color: s.color}, Alignment: &excelize.Alignment{Horizontal: s.horizontal, Vertical: "top", WrapText: true}}
		if s.fill != "" {
			style.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{s.fill}}
		}
		if s.border != "" {
			for _, edge := range []string{"top", "bottom", "left", "right"} {
				style.Border = append(style.Border, excelize.Border{Type: edge, Color: s.border, Style: 1})
			}
		}
		if s.bold || s.name == "indicator" {
			style.Alignment.Vertical = "center"
		}
		if s.format != "" {
			style.CustomNumFmt = &s.format
			style.Alignment.WrapText = false
			style.Alignment.Vertical = "center"
		}
		id, err := b.w.NewStyle(style)
		b.check(err)
		b.styles[s.name] = id
	}
}

func (b *mrbReport) finance() {
	rows := [][]any{}
	for r := 7; r <= 14; r++ {
		if b.text("Rekap PNBP", "B", r) == "" {
			continue
		}
		rows = append(rows, []any{b.value("Rekap PNBP", "B", r), b.value("Rekap PNBP", "C", r), b.value("Rekap PNBP", "D", r), b.value("Rekap PNBP", "E", r), b.value("Rekap PNBP", "F", r), nil})
	}
	start, end := b.table("Rekap PNBP", "Target, capaian dan penggunaan PNBP MRB", []string{"Tahun", "Target PNBP", "Capaian PNBP", "Pagu penggunaan", "Penggunaan PNBP", "% capaian"}, []float64{12, 25, 25, 25, 25, 16}, rows)
	b.money("Rekap PNBP", start, end, 3, 4, 5, 6)
	for r := start; r <= end; r++ {
		b.formula("Rekap PNBP", fmt.Sprintf("G%d", r), fmt.Sprintf(`IF(COUNT(C%d:D%d)=2,IF(C%d>0,D%d/C%d,""),"")`, r, r, r, r, r))
		b.style("Rekap PNBP", r, 7, 7, "percent")
	}
	rows = [][]any{}
	for r := 8; r <= 11; r++ {
		if b.text("Rekap PNBP", "L", r) != "" {
			rows = append(rows, []any{b.value("Rekap PNBP", "L", r), b.value("Rekap PNBP", "M", r), b.value("Rekap PNBP", "N", r)})
		}
	}
	b.table("Rekap PNBP", "Target dan capaian sertifikat MRB • rekap pelaporan", []string{"Tahun", "Target", "Capaian"}, []float64{12, 25, 25}, rows)
	for _, year := range []int{2025, 2026} {
		first := 6
		if year == 2026 {
			first = 28
		}
		rows = [][]any{}
		for r := first; r < first+12; r++ {
			v := []any{b.value("PNBP Per Lab", "B", r)}
			for _, col := range []string{"C", "D", "E", "F", "G"} {
				x := b.value("PNBP Per Lab", col, r)
				if n := mrbNumeric(x); n != nil {
					x = *n
				}
				v = append(v, x)
			}
			v = append(v, nil)
			rows = append(rows, v)
		}
		start, end = b.table("PNBP Per Lab", fmt.Sprintf("PNBP layanan per laboratorium MRB • %d", year), []string{"Bulan", "Akustik / Vibrasi", "Massa", "Panjang", "Biologi", "Radiasi Pengion", "Total MRB"}, []float64{18, 24, 24, 24, 24, 24, 25}, rows)
		for r := start; r <= end; r++ {
			b.formula("PNBP Per Lab", fmt.Sprintf("H%d", r), fmt.Sprintf(`IF(COUNT(C%d:G%d)=0,"",SUM(C%d:G%d))`, r, r, r, r))
		}
		total := b.total("PNBP Per Lab", "TOTAL MRB", start, end, 3, 8)
		b.money("PNBP Per Lab", start, end, 3, 4, 5, 6, 7, 8)
		b.style("PNBP Per Lab", total, 3, 8, "money-total")
	}
}

func (b *mrbReport) certificates(data mrbPerformanceData) {
	for _, external := range []bool{false, true} {
		rows := [][]any{}
		for r := 5; r <= 9; r++ {
			v := []any{b.value("Sertifikat", "C", r)}
			first := 5
			if external {
				first = 11
			}
			for c := first; c < first+5; c++ {
				v = append(v, b.value("Sertifikat", mrbColName(c), r))
			}
			if !external {
				v = append(v, b.value("Sertifikat", "J", r))
			}
			rows = append(rows, v)
		}
		headers := []string{"Laboratorium", "2021", "2022", "2023", "2024", "2025"}
		widths := []float64{27, 15, 15, 15, 15, 15}
		title := "Jumlah sertifikat MRB • rekap pelaporan (eksternal + internal)"
		if external {
			title = "Sertifikat eksternal MRB • rekap pelaporan"
		} else {
			headers = append(headers, "2026")
			widths = append(widths, 15)
		}
		start, end := b.table("Sertifikat", title, headers, widths, rows)
		b.total("Sertifikat", "TOTAL MRB", start, end, 3, len(headers)+1)
	}
	// These reporting figures intentionally remain separate from the SQL
	// calibration series below and the individual certificates in the appendix.
	_ = data
	const sheet = "Rekap Rincian Sertifikat"
	const source = "Rekap Rincian sertifikat "
	for _, block := range []struct{ year, start int }{{2024, 4}, {2025, 15}, {2026, 25}} {
		rows := [][]any{}
		for r := block.start; r < block.start+5; r++ {
			lab := b.text(source, "B", r)
			v := []any{lab}
			for c := 4; c <= 15; c++ {
				v = append(v, b.value(source, mrbColName(c), r))
			}
			v = append(v, b.value(source, "P", r))
			rows = append(rows, v)
		}
		headers := []string{"Laboratorium", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des", "Capaian"}
		widths := []float64{18}
		for i := 0; i < 12; i++ {
			widths = append(widths, 7.5)
		}
		widths = append(widths, 11)
		start, end := b.table(sheet, fmt.Sprintf("Sertifikat bulanan MRB • %d", block.year), headers, widths, rows)
		b.total(sheet, "TOTAL MRB", start, end, 3, 15)
		b.certificateIndicators(source, block.year, block.start)
	}
}

func (b *mrbReport) certificateIndicators(source string, year, first int) {
	const sheet = "Rekap Rincian Sertifikat"
	r := b.next[sheet]
	hasIndicators := false
	for row := first; row < first+5; row++ {
		for _, col := range []string{"C", "Q", "R", "S", "T"} {
			if b.value(source, col, row) != nil {
				hasIndicators = true
			}
		}
	}
	if !hasIndicators {
		// Capaian is already in the month table; an empty indicator grid adds
		// no data. Keep the source limitation visible in a single aligned row.
		b.cell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("Target dan ketepatan waktu %d belum diisi pada sumber.", year))
		b.check(b.w.MergeCell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("O%d", r)))
		b.style(sheet, r, 2, 15, "note")
		b.check(b.w.SetRowHeight(sheet, r, 22))
		b.next[sheet] = r + 3
		return
	}
	b.cell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("Target dan ketepatan waktu • %d", year))
	b.check(b.w.MergeCell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("O%d", r)))
	b.style(sheet, r, 2, 15, "section")
	b.check(b.w.SetRowHeight(sheet, r, 23))
	// Use the same lab rows and full width as the month grid. Each indicator
	// spans adjacent narrow month columns instead of changing their widths.
	columns := []struct {
		label, source string
		first, last   int
	}{
		{"Laboratorium", "B", 2, 2},
		{"Target", "C", 3, 4},
		{"Capaian", "P", 5, 6},
		{"% capaian", "Q", 7, 8},
		{"Tepat waktu", "R", 9, 10},
		{"Terlambat", "S", 11, 12},
		{"% tepat waktu", "T", 13, 15},
	}
	for row := r + 1; row <= r+6; row++ {
		for _, col := range columns {
			cell := fmt.Sprintf("%s%d", mrbColName(col.first), row)
			end := fmt.Sprintf("%s%d", mrbColName(col.last), row)
			var value any = col.label
			style := "header"
			if row > r+1 {
				value = b.value(source, col.source, first+row-r-2)
				style = "number"
				if col.source == "B" {
					style = "label"
				} else if col.source == "Q" || col.source == "T" {
					// Source stores percentage points (115 means 115%), not ratios.
					if n, ok := value.(float64); ok {
						value = n / 100
					}
					style = "percent"
				}
			} else if col.source == "B" {
				style = "label-header"
			}
			b.cell(sheet, cell, value)
			if col.first != col.last {
				b.check(b.w.MergeCell(sheet, cell, end))
			}
			b.style(sheet, row, col.first, col.last, style)
		}
		b.check(b.w.SetRowHeight(sheet, row, 21))
	}
	b.next[sheet] = r + 9
}

// Ordinals have their own column in the report. Remove only a matching source
// prefix; do not strip other leading numbers or change the imported label.
func mrbReportLabel(value any, ordinal int) any {
	text, ok := value.(string)
	if !ok {
		return value
	}
	text = strings.TrimSpace(text)
	for _, suffix := range []string{".", ")"} {
		prefix := strconv.Itoa(ordinal) + suffix
		if strings.HasPrefix(text, prefix) && len(text) > len(prefix) && (text[len(prefix)] == ' ' || text[len(prefix)] == '\t' || text[len(prefix)] == '\n') {
			return strings.TrimSpace(strings.TrimPrefix(text, prefix))
		}
	}
	return text
}

func (b *mrbReport) planning() {
	b.table("Renstra & IKU", "Sasaran strategis MRB", []string{"No.", "Sasaran"}, []float64{10, 110}, [][]any{{1, mrbReportLabel(b.value(mrbIKUSheet, "B", 59), 1)}, {2, mrbReportLabel(b.value(mrbIKUSheet, "B", 63), 2)}})
	rows := [][]any{}
	for r := 59; r <= 64; r++ {
		for _, y := range []int{2025, 2026} {
			cols := []string{"D", "E", "F"}
			if y == 2026 {
				cols = []string{"G", "H", "I"}
			}
			v := []any{r - 58, mrbReportLabel(b.value(mrbIKUSheet, "C", r), r-58), y}
			for _, c := range cols {
				x := b.value(mrbIKUSheet, c, r)
				if n, ok := x.(float64); ok && r >= 61 && r != 62 && (c == "D" || c == "E" || c == "G" || c == "H") {
					x = strconv.FormatFloat(n*100, 'f', 2, 64) + "%"
				}
				v = append(v, x)
			}
			rows = append(rows, v)
		}
	}
	sheet := "Renstra & IKU"
	start, _ := b.table(sheet, "IKU MRB • target, realisasi dan capaian per tahun", []string{"No.", "Indikator kinerja", "Tahun", "Target", "Realisasi", "% capaian"}, []float64{8, 95, 12, 22, 22, 18}, rows)
	for i := 0; i < len(rows); i += 2 {
		row := start + i
		for _, col := range []string{"B", "C"} {
			b.cell(sheet, fmt.Sprintf("%s%d", col, row+1), nil)
			b.check(b.w.MergeCell(sheet, fmt.Sprintf("%s%d", col, row), fmt.Sprintf("%s%d", col, row+1)))
		}
		b.check(b.w.SetCellStyle(sheet, fmt.Sprintf("C%d", row), fmt.Sprintf("C%d", row+1), b.styles["indicator"]))
		// The label now wraps across both year rows, so it needs space once.
		labelHeight := mrbRowHeight([]any{rows[i][1]}, []float64{b.widths[sheet][1]}) / 2
		for j := 0; j < 2; j++ {
			height := max(labelHeight, mrbRowHeight(rows[i+j][2:], b.widths[sheet][2:]))
			b.check(b.w.SetRowHeight(sheet, row+j, height))
		}
	}
	rows = [][]any{}
	group := ""
	for r := 5; r <= 40; r++ {
		if s := b.text("Dukungan SNI", "A", r); s != "" {
			group = s
		}
		if b.text("Dukungan SNI", "C", r) == "" && b.text("Dukungan SNI", "D", r) == "" {
			continue
		}
		rows = append(rows, []any{group, b.value("Dukungan SNI", "B", r), b.value("Dukungan SNI", "C", r), b.value("Dukungan SNI", "D", r), b.value("Dukungan SNI", "E", r)})
	}
	b.table("Dukungan SNI", "Dukungan laboratorium Biologi • daftar dan potensi dukungan", []string{"Bentuk dukungan", "No.", "Nomor SNI / regulasi", "Judul / produk", "Tahun penetapan"}, []float64{45, 8, 35, 100, 16}, rows)
}

func (b *mrbReport) staff() {
	rows := [][]any{}
	for r := 5; r <= 10; r++ {
		rows = append(rows, []any{b.value("SDM", "C", r), b.value("SDM", "D", r), b.value("SDM", "E", r), b.value("SDM", "F", r), b.value("SDM", "G", r), nil})
	}
	start, end := b.table("SDM", "Personel dan kualifikasi pendidikan per tim", []string{"Tim / jabatan", "< S1", "S1", "S2", "S3", "Jumlah orang"}, []float64{55, 16, 16, 16, 16, 20}, rows)
	for r := start; r <= end; r++ {
		b.formula("SDM", fmt.Sprintf("G%d", r), fmt.Sprintf("SUM(C%d:F%d)", r, r))
	}
	b.total("SDM", "TOTAL PERSONEL", start, end, 3, 7)
	rows = [][]any{}
	for r := 36; r <= 41; r++ {
		rows = append(rows, []any{b.value("SDM", "C", r), b.value("SDM", "D", r), b.value("SDM", "E", r), nil})
	}
	start, end = b.table("SDM", "Gender per tim", []string{"Tim / jabatan", "Laki-laki", "Perempuan", "Jumlah orang"}, []float64{55, 20, 20, 20}, rows)
	for r := start; r <= end; r++ {
		b.formula("SDM", fmt.Sprintf("E%d", r), fmt.Sprintf("SUM(C%d:D%d)", r, r))
	}
	b.total("SDM", "TOTAL PERSONEL", start, end, 3, 5)
	rows = [][]any{}
	for r := 48; r <= 54; r++ {
		title := b.text("SDM", "C", r)
		if note := b.text("SDM", "E", r); note != "" {
			title += "\nCatatan sumber: " + note
		}
		rows = append(rows, []any{title, b.value("SDM", "D", r)})
	}
	b.table("SDM", "Jabatan fungsional • cakupan sesuai rincian sumber", []string{"Jabatan / catatan sumber", "Jumlah orang"}, []float64{55, 20}, rows)
	rows = [][]any{}
	year := ""
	for r := 69; r <= 89; r++ {
		if y := b.text("SDM", "B", r); y == "2025" || y == "2026" {
			year = y
		}
		if b.text("SDM", "C", r) != "" {
			rows = append(rows, []any{year, b.value("SDM", "C", r), b.value("SDM", "D", r), b.value("SDM", "E", r), b.value("SDM", "F", r)})
		}
	}
	b.table("Kompetensi SDM", "Pengembangan kompetensi pegawai", []string{"Tahun", "Program / pelatihan", "Penyelenggara / waktu", "Pendanaan", "Pegawai"}, []float64{12, 75, 50, 40, 45}, rows)
}

func (b *mrbReport) stakeholders() {
	rows := [][]any{}
	scope := ""
	for r := 7; r <= 24; r++ {
		if s := b.text("Kebutuhan Stakeholder", "A", r); s != "" {
			scope = s
		}
		if scope == "Kelistrikan" || scope == "Suhu" {
			continue
		}
		if b.text("Kebutuhan Stakeholder", "B", r) == "" {
			continue
		}
		rows = append(rows, []any{scope, b.value("Kebutuhan Stakeholder", "B", r), b.value("Kebutuhan Stakeholder", "C", r), b.value("Kebutuhan Stakeholder", "D", r)})
	}
	b.table("Kebutuhan Stakeholder", "Survei ARISE+ 2024 • kebutuhan terkait MRB", []string{"Lingkup", "Peralatan", "Rentang", "Status"}, []float64{32, 64, 80, 52}, rows)
	rows = [][]any{}
	for _, r := range []int{31, 32, 36, 40} {
		col := "D"
		if r == 31 {
			col = "P"
		}
		rows = append(rows, []any{fmt.Sprintf("Baris %d", r), b.value("Kebutuhan Stakeholder", col, r), "Rincian kebutuhan hanya berbentuk gambar pada berkas acuan; belum tersedia sebagai tabel database."})
	}
	b.table("Kebutuhan Stakeholder", "Kebutuhan uji profisiensi 2024 • catatan yang tersedia", []string{"Rujukan sumber", "Status", "Kelengkapan"}, []float64{32, 64, 80}, rows)
	rows = [][]any{}
	person := ""
	for r := 51; r <= 72; r++ {
		if s := b.text("Kebutuhan Stakeholder", "A", r); s != "" {
			if strings.HasPrefix(s, "(") {
				person += " " + s
			} else {
				person = s
			}
		}
		if b.text("Kebutuhan Stakeholder", "B", r) == "" {
			if strings.HasPrefix(b.text("Kebutuhan Stakeholder", "A", r), "(") && len(rows) > 0 {
				rows[len(rows)-1][0] = person
			}
			continue
		}
		rows = append(rows, []any{person, b.value("Kebutuhan Stakeholder", "B", r), b.value("Kebutuhan Stakeholder", "C", r), b.value("Kebutuhan Stakeholder", "D", r)})
	}
	b.table("Kebutuhan Stakeholder", "Forum konsultasi publik 2025 • masukan dan tindak lanjut", []string{"Peserta / instansi", "Saran / kebutuhan", "Respon", "Status"}, []float64{32, 64, 80, 52}, rows)
}

func (b *mrbReport) roadmap() {
	rows, weights := [][]any{}, [][]any{}
	totalOffsets := []int{}
	lab, section, topic := "", "", ""
	for r := 6; r <= 117; r++ {
		if s := b.text("ROADMAP", "B", r); s != "" && s != "LAB" && !strings.HasPrefix(s, "*") {
			lab = s
		}
		if s := b.text("ROADMAP", "C", r); s != "" {
			topic = s
			if strings.ToUpper(s) == s && s != "TOPIK" && s != "UP" && s != "CRM" && s != "ILC" {
				section = s
			}
		}
		for c := 4; c <= 8; c++ {
			if text := b.text("ROADMAP", mrbColName(c), r); text != "" && text != "KEGIATAN PENGEMBANGAN" {
				label := topic
				if topic == "TOPIK" {
					label = "Pengembangan kemampuan"
				}
				if label == "" {
					label = section
				}
				if topic != "" && section != "" && topic != section {
					label = section + " · " + label
				}
				rows = append(rows, []any{lab, 2021 + c, label, b.value("ROADMAP", mrbColName(c), r)})
			}
		}
		if s := b.text("ROADMAP", "K", r); s != "" && s != "TOPIK" {
			totalOffsets = append(totalOffsets, len(weights))
			weights = append(weights, []any{lab, nil, "Total bobot", s})
			for i, parameter := range []string{"SDM", "Peralatan", "Kebutuhan", "Dampak", "Regulasi", "SNI"} {
				weights = append(weights, []any{lab, b.value("ROADMAP", mrbColName(12+i), r), parameter, s})
			}
		}
	}
	widths := []float64{22, 14, 40, 80}
	b.table("ROADMAP", "Rencana MRB 2025–2029 • per lab, tahun dan bidang kegiatan", []string{"Laboratorium", "Tahun", "Bidang kegiatan", "Rencana / kebutuhan"}, widths, rows)
	start, _ := b.table("ROADMAP", "Pembobotan topik pengembangan • rincian per parameter", []string{"Laboratorium", "Nilai", "Parameter", "Topik pengembangan"}, widths, weights)
	for _, offset := range totalOffsets {
		r := start + offset
		b.formula("ROADMAP", fmt.Sprintf("C%d", r), fmt.Sprintf(`IF(COUNT(C%d:C%d)=0,"",SUM(C%d:C%d))`, r+1, r+6, r+1, r+6))
		b.style("ROADMAP", r, 2, 5, "total")
	}
	rows = [][]any{}
	for r := 120; r <= 125; r++ {
		for c := 12; c <= 17; c++ {
			if b.text("ROADMAP", mrbColName(c), r) != "" {
				rows = append(rows, []any{b.value("ROADMAP", mrbColName(c), 119), b.value("ROADMAP", "K", r), "Skala pembobotan", b.value("ROADMAP", mrbColName(c), r)})
			}
		}
	}
	b.table("ROADMAP", "Keterangan skala pembobotan", []string{"Parameter", "Nilai", "Kelompok", "Keterangan"}, widths, rows)
}

func (b *mrbReport) activities() {
	b.sourceTable("Pengembangan", "Pengembangan lingkup baru MRB", "Pengembangan", 6, 19, []string{"A", "B", "C", "D", "E", "F"}, []string{"No.", "Tahun", "Laboratorium", "Topik pengembangan", "PIC", "Status"}, []float64{8, 12, 28, 90, 35, 80}, "D")
	rows := [][]any{}
	section := ""
	for r := 4; r <= 32; r++ {
		if s := b.text("ILC", "A", r); s != "" && b.text("ILC", "B", r) == "" {
			section = s
		}
		if b.text("ILC", "B", r) == "" {
			continue
		}
		rows = append(rows, []any{section, b.value("ILC", "B", r), b.description("ILC", r, []string{"C", "D", "E"}, []string{"ILC", "Artefak", "Merk / model / seri"}), b.description("ILC", r, []string{"F", "G"}, []string{"Status", "Waktu"}), b.description("ILC", r, []string{"H", "I"}, []string{"Pilot lab", "Tipe"}), b.description("ILC", r, []string{"J", "K", "L"}, []string{"Impor dari", "Ekspor ke", "Ekspedisi"}), b.description("ILC", r, []string{"M", "N"}, []string{"Anggaran", "Realisasi"})})
	}
	b.table("ILC", "Partisipasi, hasil dan rencana ILC MRB", []string{"Kelompok", "Lab", "ILC / artefak", "Status / waktu", "Pilot / tipe", "Pengiriman", "Biaya (Rp)"}, []float64{24, 16, 64, 44, 28, 32, 28}, rows)
	rows = [][]any{}
	year := ""
	for r := 5; r <= 19; r++ {
		if y := b.text("CMC Submission", "A", r); y == "2025" || y == "2026" {
			year = y
			continue
		}
		if b.text("CMC Submission", "B", r) == "" {
			continue
		}
		v := []any{year}
		for c := 1; c <= 6; c++ {
			v = append(v, b.value("CMC Submission", mrbColName(c), r))
		}
		rows = append(rows, v)
	}
	b.table("CMC Submission", "Pengajuan CMC MRB • termasuk rencana yang belum memiliki judul", []string{"Tahun", "No.", "Lab", "CMC", "Tanggal submit", "Status", "CMC ID"}, []float64{12, 8, 20, 90, 25, 55, 40}, rows)
	rows = [][]any{}
	for _, r := range []int{5, 6, 7, 9} {
		rows = append(rows, []any{b.value("CMC Submission", "I", r), b.value("CMC Submission", "J", r), b.value("CMC Submission", "K", r)})
	}
	start, end := b.table("CMC Submission", "CMC terdaftar • laboratorium MRB", []string{"Lab", "2025", "2026"}, []float64{28, 22, 22}, rows)
	b.total("CMC Submission", "TOTAL MRB", start, end, 3, 4)
	rows = [][]any{}
	for r := 5; r <= 9; r++ {
		for c := 4; c <= 10; c++ {
			if b.text("Panduan SNSU", mrbColName(c), r) != "" {
				rows = append(rows, []any{b.value("Panduan SNSU", "B", r), 2016 + c, b.value("Panduan SNSU", mrbColName(c), r)})
			}
		}
	}
	b.table("Panduan SNSU", "Daftar panduan dan rencana reviu", []string{"Lab", "Tahun", "Panduan / rencana"}, []float64{35, 18, 130}, rows)
	b.sourceTable("Panduan SNSU", "Jumlah panduan diterbitkan menurut rekap", "Panduan SNSU", 5, 9, []string{"B", "C"}, []string{"Lab", "Jumlah panduan"}, []float64{35, 18}, "B")
	b.sourceTable("Panduan SNSU", "Kebutuhan panduan • FKP 2025", "Panduan SNSU", 4, 18, []string{"M", "O", "N", "Q"}, []string{"Lingkup", "Jumlah", "Panduan", "Catatan kebutuhan"}, []float64{35, 18, 130, 55}, "N")
	rows = [][]any{}
	year = ""
	for r := 6; r <= 29; r++ {
		if y := b.text("Rekal", "A", r); strings.HasPrefix(y, "TA ") {
			year = strings.TrimPrefix(y, "TA ")
			continue
		}
		if b.text("Rekal", "C", r) == "" {
			continue
		}
		rows = append(rows, []any{year, b.value("Rekal", "B", r), b.description("Rekal", r, []string{"C", "D", "E", "F"}, []string{"Standar", "Merk / model / seri", "Spesifikasi", "Tujuan"}), b.description("Rekal", r, []string{"G", "H"}, []string{"Jadwal", "Status"}), b.description("Rekal", r, []string{"I", "N"}, []string{"NMI", "Ekspedisi"}), b.description("Rekal", r, []string{"J", "K"}, []string{"Mata uang / kurs", "Biaya sumber"}), b.value("Rekal", "L", r), b.value("Rekal", "M", r)})
	}
	start, end = b.table("Rekal", "Pelaksanaan rekalibrasi • status dan biaya sumber", []string{"Tahun", "Lab", "Peralatan / tujuan", "Jadwal / status", "NMI / ekspedisi", "Biaya / kurs sumber", "Biaya kalibrasi (Rp)", "Pengiriman (Rp)"}, []float64{10, 16, 72, 44, 26, 32, 25, 25}, rows)
	b.money("Rekal", start, end, 8, 9)
	rows = [][]any{}
	lab := ""
	for r := 7; r <= 63; r++ {
		if s := b.text("Rekal", "Q", r); s != "" {
			lab = s
		}
		if b.text("Rekal", "R", r) == "" {
			continue
		}
		detail := b.description("Rekal", r, []string{"R", "S", "T", "U"}, []string{"Standar", "Spesifikasi", "Merk", "Nomor seri"})
		period := b.description("Rekal", r, []string{"V", "W"}, []string{"Periode (tahun)", "NMI"})
		available := false
		for c := 24; c <= 31; c++ {
			value := b.value("Rekal", mrbColName(c), r)
			if textValue(value) != "" {
				rows = append(rows, []any{1999 + c, lab, detail, period, value})
				available = true
			}
		}
		if !available {
			rows = append(rows, []any{nil, lab, detail, period, nil})
		}
	}
	b.table("Rekal", "Jadwal dan estimasi rekalibrasi 2023–2030 • per standar dan tahun terisi", []string{"Tahun", "Lab", "Standar / spesifikasi", "Periode / NMI", "Nilai / penanda sumber"}, []float64{10, 16, 72, 44, 26}, rows)
	rows = [][]any{}
	year = ""
	for r := 6; r <= 41; r++ {
		if y := b.text("Pemeliharaan SARPRAS", "B", r); y == "2025" || y == "2026" {
			year = y
			continue
		}
		if b.text("Pemeliharaan SARPRAS", "D", r) == "" {
			continue
		}
		rows = append(rows, []any{year, b.value("Pemeliharaan SARPRAS", "B", r), b.value("Pemeliharaan SARPRAS", "C", r), b.value("Pemeliharaan SARPRAS", "D", r), b.value("Pemeliharaan SARPRAS", "E", r), b.value("Pemeliharaan SARPRAS", "F", r), b.value("Pemeliharaan SARPRAS", "G", r)})
	}
	start, end = b.table("Pemeliharaan SARPRAS", "Pekerjaan pemeliharaan • status dan nilai pada catatan sumber", []string{"Tahun", "No.", "Lab / lokasi", "Pekerjaan", "Biaya / estimasi (Rp)", "Status", "Keterangan"}, []float64{12, 8, 32, 85, 25, 80, 55}, rows)
	b.money("Pemeliharaan SARPRAS", start, end, 6)
	rows = [][]any{}
	year = ""
	for r := 5; r <= 23; r++ {
		if y := b.text("KTI", "A", r); y == "2025" || y == "2026" {
			year = y
			continue
		}
		if b.text("KTI", "C", r) == "" {
			continue
		}
		rows = append(rows, []any{year, b.value("KTI", "A", r), b.value("KTI", "B", r), b.value("KTI", "C", r), b.value("KTI", "D", r), b.value("KTI", "E", r), b.value("KTI", "F", r)})
	}
	b.table("KTI", "Publikasi dan karya tulis ilmiah MRB", []string{"Tahun", "No.", "Lab", "Judul", "Jenis publikasi", "Penulis", "Status"}, []float64{10, 8, 20, 80, 40, 48, 34}, rows)
}

func (b *mrbReport) description(sheet string, row int, cols, labels []string) string {
	parts := []string{}
	for i, col := range cols {
		if s := b.text(sheet, col, row); s != "" {
			parts = append(parts, labels[i]+": "+s)
		}
	}
	return strings.Join(parts, "\n")
}

func (b *mrbReport) risk() {
	b.table("SPIP MR", "Konteks register risiko bersama SNSU", []string{"Keterangan", "Isi sumber"}, []float64{18, 65}, [][]any{{"Unit pemilik risiko", b.value("SPIP MR", "A", 6)}, {"Periode", b.value("SPIP MR", "A", 7)}, {"Dasar identifikasi", b.value("SPIP MR", "A", 8)}})
	rows := [][]any{}
	sasaran, indicator, activity := "", "", ""
	for r := 14; r <= 170; r++ {
		if s := b.text("SPIP MR", "B", r); s != "" {
			sasaran = s
		}
		if s := b.text("SPIP MR", "C", r); s != "" {
			indicator = s
		}
		if s := b.text("SPIP MR", "D", r); s != "" {
			activity = s
		}
		if b.text("SPIP MR", "F", r) == "" {
			continue
		}
		context := strings.Join([]string{"Sasaran: " + sasaran, "Indikator: " + indicator, "Kegiatan: " + activity}, "\n")
		identify := b.description("SPIP MR", r, []string{"E", "F", "G", "H", "I"}, []string{"No. sumber", "Risiko", "Jenis", "Penyebab", "Kategori"})
		control := b.description("SPIP MR", r, []string{"J", "K", "L", "M", "N", "U"}, []string{"Sasaran kendali", "Dampak", "Area dampak", "Sumber risiko", "Pengendalian", "Peluang peningkatan"})
		assessment := b.description("SPIP MR", r, []string{"O", "P", "Q", "R", "S", "T", "V", "W"}, []string{"Kemungkinan (level)", "Penjelasan kemungkinan", "Dampak (level)", "Penjelasan dampak", "Besaran", "Level risiko", "Penanganan", "Prioritas"})
		rows = append(rows, []any{fmt.Sprintf("SPIP-%d", r), context, identify, control, assessment})
	}
	b.table("SPIP MR", "Identifikasi, analisis dan evaluasi risiko • satu baris per risiko sumber", []string{"ID rujukan", "Sasaran / kegiatan", "Identifikasi risiko", "Dampak / pengendalian", "Analisis / evaluasi"}, []float64{15, 65, 80, 85, 60}, rows)
}

func (b *mrbReport) regulations() {
	rows := [][]any{}
	for i, r := range []int{4, 37, 110} {
		if s := b.text("Regulasi", "B", r); s != "" {
			rows = append(rows, []any{i + 1, s, "Judul tersedia di database; isi / cuplikan dokumen pada gambar belum tersedia sebagai teks database."})
		}
	}
	b.table("Regulasi", "Daftar regulasi yang disebut pada sumber", []string{"No.", "Judul regulasi", "Kelengkapan isi"}, []float64{8, 110, 65}, rows)
}

func (b *mrbReport) cooperation() {
	rows := [][]any{}
	for _, row := range mrbRows(b.source, "Cooperation") {
		if partner := b.text("Cooperation", "A", row); partner != "" {
			rows = append(rows, []any{len(rows) + 1, partner})
		}
	}
	if len(rows) == 0 {
		rows = append(rows, []any{nil, "Daftar mitra belum tersedia pada pilihan sumber."})
	}
	b.table("Cooperation", "Mitra yang disebut dalam rekap • rincian kegiatan belum tercatat", []string{"No.", "Mitra"}, []float64{10, 65}, rows)
}

func mrbScopedPlot(p mrbPlot) mrbPlot {
	if p.ID != "cmc-profile" && p.ID != "cmc-count" {
		return p
	}
	result := p
	result.Title = strings.ReplaceAll(result.Title, "lintas laboratorium", "laboratorium MRB")
	if p.ID == "cmc-count" {
		result.Title = "Jumlah CMC laboratorium MRB · 2026"
	}
	result.Categories = nil
	result.Series = make([]mrbSeries, len(p.Series))
	for i, s := range p.Series {
		result.Series[i] = s
		result.Series[i].Values = nil
	}
	for c, category := range p.Categories {
		if category != "MRQ" && category != "L" && category != "AUV" && category != "RI" {
			continue
		}
		result.Categories = append(result.Categories, category)
		for i, s := range p.Series {
			result.Series[i].Values = append(result.Series[i].Values, s.Values[c])
		}
	}
	return result
}

func (b *mrbReport) charts(data mrbPerformanceData) {
	targets := map[string]string{"personnel": "SDM", "gender": "SDM", "education": "SDM", "positions": "SDM", "pnbp": "Rekap PNBP", "pnbp-monthly": "PNBP Per Lab", "certificates": "Sertifikat", "iku": "Renstra & IKU", "cmc-profile": "CMC Submission", "cmc-count": "CMC Submission", "development": "Pengembangan", "papers": "KTI", "guidelines": "Panduan SNSU", "recalibration": "Rekal", "ilc": "ILC", "training": "Kompetensi SDM", "sni": "Dukungan SNI", "maintenance": "Pemeliharaan SARPRAS", "maintenance-estimates": "Pemeliharaan SARPRAS"}
	for _, plot := range data.Charts {
		p := mrbScopedPlot(plot)
		sheet := targets[p.ID]
		if sheet == "" {
			continue
		}
		headers := []string{"Kategori"}
		widths := []float64{65}
		for _, s := range p.Series {
			label := s.Label
			if p.ID == "iku" && mrbSeriesUnavailable(s, len(p.Categories)) {
				label += " (belum tersedia)"
			}
			headers = append(headers, label)
			widths = append(widths, 24)
		}
		if p.ID == "iku" {
			headers = append(headers, "Indikator lengkap")
			widths = append(widths, 100)
		}
		rows := [][]any{}
		for c, cat := range p.Categories {
			label := cat
			if p.ID == "iku" {
				label = fmt.Sprintf("IKU %d", c+1)
			} else if p.ID == "positions" {
				words, lines, line := strings.Fields(cat), []string{}, ""
				for _, word := range words {
					if line != "" && utf8.RuneCountInString(line+" "+word) > 26 {
						lines = append(lines, line)
						line = ""
					}
					line = strings.TrimSpace(line + " " + word)
				}
				label = strings.Join(append(lines, line), "\n")
			}
			v := []any{label}
			for _, s := range p.Series {
				var n any
				if c < len(s.Values) && s.Values[c] != nil {
					n = *s.Values[c]
				}
				v = append(v, n)
			}
			if p.ID == "iku" {
				v = append(v, cat)
			}
			rows = append(rows, v)
		}
		if len(rows) == 0 {
			continue
		}
		start, end := b.table("Data Grafik", "Data grafik • "+p.Title, headers, widths, rows)
		if p.Type == "heatmap" {
			continue
		}
		kind := excelize.Col
		switch p.Type {
		case "pie":
			kind = excelize.Pie
		case "line":
			kind = excelize.Line
		case "stacked-column":
			kind = excelize.ColStacked
		case "bullet", "dot":
			kind = excelize.Bar
		}
		if p.ID == "positions" {
			kind = excelize.Bar
		}
		series := []excelize.ChartSeries{}
		palette := []string{"4472C4", "ED7D31", "A5A5A5", "FFC000", "5B9BD5", "70AD47"}
		for i := range p.Series {
			col := mrbColName(i + 3)
			series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'Data Grafik'!$%s$%d", col, start-1), Categories: fmt.Sprintf("'Data Grafik'!$B$%d:$B$%d", start, end), Values: fmt.Sprintf("'Data Grafik'!$%s$%d:$%s$%d", col, start, col, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{palette[i%len(palette)]}}})
		}
		if kind == excelize.Pie && len(series) > 0 {
			for i := range p.Categories {
				series[0].DataPoint = append(series[0].DataPoint, excelize.ChartDataPoint{Index: i, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{palette[i%len(palette)]}}})
			}
		}
		anchor := b.next[sheet] + 1
		chart := excelize.Chart{Type: kind, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: p.Title, Font: &excelize.Font{Family: "Calibri", Size: 12, Bold: true, Color: "000000"}}}}, Legend: excelize.ChartLegend{Position: "bottom", Font: &excelize.Font{Family: "Calibri", Size: 10, Color: "000000"}}, Dimension: excelize.ChartDimension{Width: 880, Height: 360}, XAxis: excelize.ChartAxis{Font: excelize.Font{Family: "Calibri", Size: 10, Color: "000000"}}, YAxis: excelize.ChartAxis{Font: excelize.Font{Family: "Calibri", Size: 10, Color: "000000"}}}
		if p.ID == "iku" {
			configureMRBIKUChart(&chart, p)
			b.reportNote(sheet, mrbIKUCoverageNote(p))
		}
		if p.ID == "maintenance-estimates" {
			chart.Dimension = excelize.ChartDimension{Width: 1440, Height: uint(max(600, len(p.Categories)*32+120))}
			if len(series) == 1 {
				chart.Legend.Position = "none"
			}
			b.check(b.w.InsertPageBreak(sheet, fmt.Sprintf("B%d", anchor)))
		}
		b.chartsByID[p.ID] = chart
		b.chart(sheet, fmt.Sprintf("B%d", anchor), anchor, &chart)
		b.next[sheet] = anchor + mrbChartRows(&chart) + 1
	}
}

func (b *mrbReport) summary(data mrbPerformanceData) {
	metrics := [][]any{}
	for y := 2021; y <= 2026; y++ {
		var target, amount any
		if y >= 2022 {
			target = b.value("Rekap PNBP", "C", y-2015)
			amount = b.value("Rekap PNBP", "D", y-2015)
		}
		metrics = append(metrics, []any{y, target, amount, nil, nil})
	}
	start, end := b.table("Ringkasan", "Ringkasan tahunan • angka pelaporan MRB", []string{"Tahun", "Target PNBP (Rp)", "Capaian PNBP (Rp)", "Rekap sertifikat total", "Rekap sertifikat eksternal"}, []float64{30, 35, 30, 35, 30}, metrics)
	for r := start; r <= end; r++ {
		col := mrbColName(r - start + 3)
		b.formula("Ringkasan", fmt.Sprintf("E%d", r), fmt.Sprintf(`IF(COUNT('Sertifikat'!%s12)=0,"",'Sertifikat'!%s12)`, col, col))
		if r < end {
			b.formula("Ringkasan", fmt.Sprintf("F%d", r), fmt.Sprintf(`IF(COUNT('Sertifikat'!%s21)=0,"",'Sertifikat'!%s21)`, col, col))
		}
	}
	b.money("Ringkasan", start, end, 3, 4)
	for i, id := range []string{"personnel", "gender", "education", "positions", "pnbp", "certificates"} {
		if chart, ok := b.chartsByID[id]; ok {
			row := 16 + (i/2)*21
			col := "B"
			if i%2 == 1 {
				col = "D"
			}
			chart.Dimension = excelize.ChartDimension{Width: 450, Height: 330}
			if id == "pnbp" {
				chart.Title.Paragraph = []excelize.RichTextRun{{Text: "Target dan capaian PNBP (Rp miliar)", Font: &excelize.Font{Family: "Calibri", Size: 12, Bold: true, Color: "000000"}}}
				chart.YAxis.NumFmt = excelize.ChartNumFmt{CustomNumFmt: `"Rp "0.0,,," M"`}
			}
			b.chart("Ringkasan", fmt.Sprintf("%s%d", col, row), row, &chart)
		}
	}
	b.next["Ringkasan"] = 80
	rows := [][]any{}
	for _, sheet := range b.w.GetSheetList() {
		if sheet == "Ringkasan" || sheet == "Catatan & Sumber" || sheet == "Sumber Sertifikat" || sheet == "Baris Rekap MRB" {
			continue
		}
		rows = append(rows, []any{sheet, "Buka tabel dan rincian"})
	}
	start, _ = b.table("Ringkasan", "Isi workbook • klik nama sheet untuk membuka", []string{"Sheet laporan", "Isi"}, []float64{30, 35}, rows)
	for i, row := range rows {
		name := row[0].(string)
		b.check(b.w.SetCellHyperLink("Ringkasan", fmt.Sprintf("B%d", start+i), "#'"+name+"'!B2", "Location"))
	}
	b.cell("Ringkasan", "B3", "Laporan MRB • data database • acuan susunan Bu Dyah • periode mengikuti masing-masing indikator")
	_ = data
}

// Retain every available column on the individual MRB certificate records.
// This appendix is deliberately a filterable data table rather than a print
// summary with hundreds of tiny columns squeezed onto one page.
func (b *mrbReport) certificateSources(items []reportCertificate) {
	sheet := "Sumber Sertifikat"
	keys := map[string]bool{}
	for _, item := range items {
		for k := range item.Fact {
			keys["DB · "+k] = true
		}
		for k := range item.Source {
			keys["Sumber · "+k] = true
		}
	}
	columns := []string{}
	for k := range keys {
		columns = append(columns, k)
	}
	sort.Strings(columns)
	if len(columns) == 0 {
		b.table(sheet, "Sertifikat individual MRB", []string{"Status", "Keterangan"}, []float64{25, 110}, [][]any{{"Belum tersedia", "Tidak ada fakta sertifikat MRB pada pilihan sumber."}})
		return
	}
	b.widths[sheet] = make([]float64, len(columns))
	for i, column := range columns {
		b.widths[sheet][i] = mrbCertificateSourceWidth(column)
	}
	end := mrbColName(len(columns) + 1)
	b.sourcePageLayout(sheet, end, len(items)+5, 5)
	// AutoFilter and page metadata must precede Flush; later worksheet edits
	// do not update the XML already emitted by the stream writer.
	b.check(b.w.AutoFilter(sheet, fmt.Sprintf("B5:%s%d", end, len(items)+5), nil))
	stream, err := b.w.NewStreamWriter(sheet)
	b.check(err)
	if err != nil {
		return
	}
	b.check(stream.SetColWidth(1, 1, 3))
	for i, width := range b.widths[sheet] {
		b.check(stream.SetColWidth(i+2, i+2, width))
	}
	b.check(stream.MergeCell("B2", end+"2"))
	b.check(stream.MergeCell("B3", end+"3"))
	if b.streamed == nil {
		b.streamed = map[string]bool{}
	}
	b.streamed[sheet] = true
	row := func(address string, values []any, style int, height float64) {
		cells := make([]any, len(values))
		for i, v := range values {
			cells[i] = excelize.Cell{StyleID: style, Value: v}
		}
		b.check(stream.SetRow(address, cells, excelize.RowOpts{Height: height}))
	}
	row("B2", []any{"SUMBER SERTIFIKAT INDIVIDUAL MRB"}, b.styles["title"], 23)
	row("B3", []any{"Seluruh kolom fakta dan asal baris dari database • khusus SNSU_MRB"}, b.styles["note"], 26)
	headers := make([]any, len(columns))
	for i, k := range columns {
		headers[i] = k
	}
	row("B5", headers, b.styles["header"], max(45, mrbRowHeight(headers, b.widths[sheet])))
	for r, item := range items {
		values := make([]any, len(columns))
		for i, k := range columns {
			if strings.HasPrefix(k, "DB · ") {
				values[i] = item.Fact[strings.TrimPrefix(k, "DB · ")]
			} else {
				values[i] = item.Source[strings.TrimPrefix(k, "Sumber · ")]
			}
			switch values[i].(type) {
			case nil, string, float64, int, bool:
			default:
				raw, _ := json.Marshal(values[i])
				values[i] = string(raw)
			}
		}
		row(fmt.Sprintf("B%d", r+6), values, b.styles["body"], max(30, mrbRowHeight(values, b.widths[sheet])))
	}
	b.check(stream.Flush())
	b.next[sheet] = len(items) + 7
}

func (b *mrbReport) notes(count int) {
	rows := [][]any{
		{"Cakupan", "MRB; SPIP MR dan Regulasi tetap mencakup register bersama SNSU sesuai permintaan."},
		{"Acuan susunan", "yang dari bu dyah.xlsx (sebelumnya REKAP CAPAIAN SNSU MRB_awal.xlsx). Acuan dipakai untuk topik dan tata letak; angka dibaca dari database."},
		{"Sertifikat individual", fmt.Sprintf("%d fakta sertifikat MRB, seluruh kolom database dan asal baris tersedia pada Sumber Sertifikat.", count)},
		{"Cakupan sertifikat", "Direktorat pada fakta yang sudah terisi tetap diikuti. Jika kosong, cakupan memakai relasi langsung ke permohonan SPARTA aktif dengan bidang yang sama dan laboratorium yang diketahui. Kolom direktorat asli tetap dipertahankan; nomor order saja tidak dipakai untuk menentukan cakupan."},
		{"PNBP", "PNBP pelaporan bukan tagihan indikatif SPARTA. Rekap 2026 mengikuti cutoff sumber per 6 Agustus; jangan dianggap tahun penuh."},
		{"Sertifikat / Biologi", "Grafik M/L/AV/IR mengikuti SQL SPARTA menurut pengesahan; Biologi mengikuti rekap tambahan. Nomor sertifikat individual Biologi belum terverifikasi."},
		{"SDM", "Jumlah pendidikan dihitung dari rincian (40), menggantikan total manual lama (42). Jabatan berjumlah 37 dengan cakupan berbeda. Tanggal snapshot belum tercatat."},
		{"IKU", "Rata-rata gabungan indikator berbeda satuan tidak ditampilkan. Isian yang belum ada tetap kosong."},
		{"ROADMAP", "Pembobotan dihitung dari komponen sumber. ROADMAP!K120 mengandung rumus tidak valid; nilai skala pada baris itu tetap kosong."},
		{"Rekal", "Jadwal dan biaya rencana bukan realisasi pembayaran. Estimasi yang digabung pada beberapa standar di acuan tidak digandakan ke setiap standar."},
		{"Gambar sumber", "Renstra, kebutuhan UP dan Regulasi mengandung gambar; hanya teks yang benar-benar tersimpan di database disertakan. Isi gambar belum dikonversi menjadi data."},
		{"Nilai kosong", "Kosong berarti belum tersedia. Nol hanya ditampilkan jika tertulis / terhitung dari data sumber; tanda '-' tetap mengikuti catatan sumber."},
		{"Analisis menu SPARTA", "Sheet tambahan berisi layanan, sertifikat, pelanggan, aktivitas dan perubahan tenggat. Rincian aktivitas bertanggal dan riwayat ekspor sumber berada pada bagian terpisah dalam Sumber Aktivitas. Ekspor khusus MRQ Massa tersedia pada halaman lab."},
		{"CRM MRB", "Certified Reference Material. Konfirmasi mentor: MRB, termasuk Biologi, belum menjalankan CRM; layanan yang ada di TK/Kimia. Data MRB tetap kosong."},
		{"Perubahan tenggat", "Rincian menunjukkan tanggal target sebelum dan sesudah diubah, alasan petugas dan selisih harinya. Satu order bisa berisi beberapa alat, dan target setiap alat bisa berubah beberapa kali. Bagian alat terlambat menghitung alat yang sertifikatnya melewati target selesai terakhir; jumlahnya berbeda dari jumlah perubahan target."},
		{"Survei SPARTA", "Isian survei dicocokkan lewat nomor registrasi dan nomor order. Sebaran jawaban dipisahkan menjadi pola P1–P10, P1–P9 dan P1–P19 berdasarkan kolom yang terisi. Sumber Survei mempertahankan seluruh nilai P1–P19. Pola kolom bukan identitas versi formulir resmi; definisi angka belum lengkap, sehingga label puas/tidak puas dan IKM resmi tidak diasumsikan."},
		{"Rekap 2026 SPARTA", "Rekap permohonan, sertifikat, survei, pengunduran target, alat terlambat dan UP selama 2026 memakai tanggal serta cara hitung masing-masing. Tanggal terakhir pada setiap kelompok data ditulis di bawah tabel. Data yang diimpor belum mewakili pembaruan langsung atau hasil satu tahun penuh."},
	}
	b.table("Catatan & Sumber", "Panduan pembacaan dan batas data", []string{"Bagian", "Catatan"}, []float64{32, 130}, rows)
	rows = [][]any{}
	for _, name := range []string{"QMS compliance", "Financial (gambar keuangan)", "Peer Review", "Definisi dan target SLA resmi", "Denominator backlog rate resmi", "IKM resmi MRB / label kategori kepuasan", "Persentase akurasi sertifikat resmi", "CRM MRB", "Grand Design Pengadaan Alat", "PROSES BISNIS"} {
		rows = append(rows, []any{name, "Tabel rekap belum tersedia dalam sumber database MRB; tidak dibuat sebagai sheet kosong."})
	}
	b.table("Catatan & Sumber", "Topik acuan yang belum memiliki tabel data", []string{"Topik", "Status"}, []float64{32, 130}, rows)
	rows = [][]any{}
	keys := []string{}
	for k := range b.missing {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		rows = append(rows, []any{k, b.missing[k]})
	}
	if len(rows) > 0 {
		b.table("Catatan & Sumber", "Rumus sumber yang membutuhkan konfirmasi", []string{"Sel sumber", "Status"}, []float64{32, 130}, rows)
	}
}

func (b *mrbReport) finish() {
	for _, sheet := range b.w.GetSheetList() {
		if b.streamed[sheet] {
			continue
		}
		widths := b.widths[sheet]
		if len(widths) == 0 {
			continue
		}
		end := mrbColName(len(widths) + 1)
		row := max(6, b.next[sheet])
		b.check(b.w.SetColWidth(sheet, "A", "A", 3))
		for i, width := range widths {
			col := mrbColName(i + 2)
			b.check(b.w.SetColWidth(sheet, col, col, width))
		}
		chartEnd := b.placeCharts(sheet)
		// Every report starts at B2; the title has no banner or body-cell border.
		if len(widths) < 15 {
			b.check(b.w.SetCellStyle(sheet, mrbColName(len(widths)+2)+"2", "P3", 0))
		}
		b.check(b.w.MergeCell(sheet, "B2", end+"2"))
		b.style(sheet, 2, 2, len(widths)+1, "title")
		b.check(b.w.MergeCell(sheet, "B3", end+"3"))
		b.style(sheet, 3, 2, len(widths)+1, "note")
		b.check(b.w.SetRowHeight(sheet, 2, 23))
		b.check(b.w.SetRowHeight(sheet, 3, 22))
		grid := true
		zoom := 90.0
		b.check(b.w.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: &grid, ZoomScale: &zoom}))
		orientation := "landscape"
		size, width, height := 8, 1, 0
		fit := true
		b.check(b.w.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orientation, Size: &size, FitToWidth: &width, FitToHeight: &height}))
		b.check(b.w.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}))
		printEnd := mrbColName(max(len(widths)+1, chartEnd))
		b.check(b.w.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", printEnd, row)))
		b.check(b.w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$B$2:$%s$%d", sheet, printEnd, row), Scope: sheet}))
		b.check(b.w.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{OddHeader: "&LRekap Capaian SNSU MRB&REdisi database", OddFooter: "&L&A&RHalaman &P / &N"}))
	}
	b.w.SetActiveSheet(0)
}

func (b *mrbReport) cacheWorkbook() ([]byte, error) {
	evaluator := newReportEvaluator(b.values)
	formulas := map[string]map[string]tableFormulaCache{}
	for i, sheet := range b.w.GetSheetList() {
		cells := map[string]tableFormulaCache{}
		for cell, c := range b.values[sheet] {
			if c.Formula == "" {
				continue
			}
			v, err := evaluator.cell(sheet, cell)
			if err != nil {
				return nil, err
			}
			if v.kind == 'n' && v.number != math.Trunc(v.number) {
				id, err := b.w.GetCellStyle(sheet, cell)
				if err != nil {
					return nil, err
				}
				if id == b.styles["total"] {
					if err = b.w.SetCellStyle(sheet, cell, cell, b.styles["decimal-total"]); err != nil {
						return nil, err
					}
				}
			}
			cells[cell] = tableFormulaCache{Value: v.str(), Numeric: v.kind == 'n'}
		}
		if len(cells) > 0 {
			formulas[fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1)] = cells
		}
	}
	buffer, err := b.w.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return cacheReportArchive(buffer.Bytes(), formulas, func(sheet, cell string) (string, error) {
		v, err := evaluator.cell(sheet, cell)
		return v.str(), err
	})
}
