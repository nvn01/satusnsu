package portal

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Reflow the reference's audited calculations into topic sheets. Runtime data
// still comes only from the database, never from the user's reference file.
type executiveReport struct {
	*mrbReport
	data executiveData
	labs []executiveReportRow
}

type executiveReportRow struct {
	row          int
	label, scope string
}

var executiveReportSheets = []string{
	"Ringkasan", executiveCompactSheet, "Layanan per Lab", "Perbandingan Periode", "Rincian Bulanan", "Layanan Internal",
	"Instansi Pemerintah", "Frekuensi Pelanggan", "Kontribusi Pelanggan", "Rentang Tagihan", "Jenis Pelanggan",
	"Pelanggan Sertifikat", "Pelanggan Tagihan", "Sebaran Wilayah", "Alur Layanan", "Catatan",
}

func executiveWorkbookBytes(items []reportCertificate, requests []explorationRequest, data executiveData) ([]byte, error) {
	_, book, _, err := loadReportFormat("certificates")
	if err != nil {
		return nil, err
	}
	populateReportCertificates(book, items)
	correctExecutiveSectorFormulas(book, max(2, len(items)+1))
	w := excelize.NewFile()
	defer w.Close()
	b := &mrbReport{w: w, read: newReportEvaluator(book), values: map[string]map[string]*reportCell{}, next: map[string]int{}, widths: map[string][]float64{}, styles: map[string]int{}, missing: map[string]string{}, streamed: map[string]bool{}}
	x := &executiveReport{mrbReport: b, data: data}
	b.makeStyles()
	// Use the existing Calibri/green/peach/black-border theme consistently,
	// without changing the shared MRB style selection.
	for name, id := range b.styles {
		if base, ok := strings.CutPrefix(name, "monthly-"); ok {
			b.styles[base] = id
		}
	}
	b.check(w.SetSheetName("Sheet1", executiveReportSheets[0]))
	for _, name := range executiveReportSheets[1:] {
		_, err := w.NewSheet(name)
		b.check(err)
	}
	for _, name := range executiveReportSheets {
		b.cell(name, "B2", strings.ToUpper(name)+" · "+data.Scope)
		b.cell(name, "B3", "Sumber: database saat unduh · acuan susunan: laporan Pak Kris · lihat Catatan untuk basis perhitungan.")
	}
	for _, lab := range []executiveReportRow{
		{5, "SNSU · total", ""}, {11, "MRB · total", "MRB"}, {6, "Massa", "MRB"}, {7, "Panjang", "MRB"}, {8, "Akustik dan Vibrasi", "MRB"}, {9, "Radiasi Pengion", "MRB"}, {10, "Biologi", "MRB"},
		{17, "TK · total", "TK"}, {12, "Fotometri dan Radiometri", "TK"}, {13, "Kelistrikan", "TK"}, {14, "Waktu dan Frekuensi", "TK"}, {15, "Suhu", "TK"}, {16, "Kimia", "TK"},
	} {
		if x.include(lab.scope) {
			x.labs = append(x.labs, lab)
		}
	}
	x.summary(len(items))
	x.labTables()
	x.periodTables()
	x.customerDistributions()
	x.sectors()
	x.customers(book)
	x.regions()
	x.requests(requests)
	x.notes(len(items), len(requests))
	x.sources(book, items, requests)
	if len(b.missing) != 0 {
		return nil, fmt.Errorf("executive report: %d reference calculations failed", len(b.missing))
	}
	b.finish()
	for _, name := range executiveReportSheets {
		b.check(w.SetHeaderFooter(name, &excelize.HeaderFooterOptions{OddHeader: "&LRekap " + data.Scope + "&REdisi database", OddFooter: "&L&A&RHalaman &P / &N"}))
		b.check(w.SetRowHeight(name, 3, 32))
		b.check(w.SetPanes(name, &excelize.Panes{Freeze: true, YSplit: 6, TopLeftCell: "B7", ActivePane: "bottomLeft"}))
		b.check(w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: "'" + name + "'!$2:$3", Scope: name}))
		if name != "Ringkasan" {
			b.cell(name, "B1", "‹ Ringkasan / daftar isi")
			b.check(w.SetCellHyperLink(name, "B1", "'Ringkasan'!B2", "Location"))
		}
	}
	x.compactRekap()
	if b.err != nil {
		return nil, b.err
	}
	return b.cacheWorkbook()
}

func (x *executiveReport) include(scope string) bool {
	if x.data.Scope == "SNSU TK" {
		return scope == "TK"
	}
	if x.data.Scope == "SNSU MRB" {
		return scope == "MRB"
	}
	return true
}

// Each metric gets a narrow year-comparison table. Unique customers are
// evaluated from the source rather than summed across labs/directorates.
func (x *executiveReport) years(sheet, title, source, first string, count, year int, rows []executiveReportRow, format string) (int, int) {
	headers, widths := []string{"Unit / laboratorium"}, []float64{38}
	switch sheet {
	case "Instansi Pemerintah":
		headers[0] = "Instansi pemerintah"
	case "Frekuensi Pelanggan", "Kontribusi Pelanggan", "Rentang Tagihan":
		headers[0] = "Rentang"
	case "Jenis Pelanggan":
		headers[0] = "Jenis pelanggan"
	case "Pelanggan Sertifikat", "Pelanggan Tagihan":
		headers[0], widths[0] = "Nama pelanggan", 52
	}
	col, _ := excelize.ColumnNameToNumber(first)
	for y := 0; y < count; y++ {
		headers = append(headers, strconv.Itoa(year+y))
		width := 15.0
		if format == "money" {
			width = 23
		}
		widths = append(widths, width)
	}
	values := [][]any{}
	for _, r := range rows {
		v := []any{r.label}
		for c := 0; c < count; c++ {
			v = append(v, x.value(source, mrbColName(col+c), r.row))
		}
		values = append(values, v)
	}
	start, end := x.table(sheet, title, headers, widths, values)
	for r := start; r <= end; r++ {
		x.style(sheet, r, 3, count+2, format)
		label := strings.ToLower(rows[r-start].label)
		if label == "total" || strings.HasSuffix(label, " · total") {
			// Keep total rows visually distinct without introducing a new theme.
			for _, f := range []string{"label", format} {
				key := "executive-total-" + f
				if _, ok := x.styles[key]; !ok {
					style, err := x.w.GetStyle(x.styles[f])
					x.check(err)
					if err == nil {
						style.Font.Bold = true
						id, err := x.w.NewStyle(style)
						x.check(err)
						x.styles[key] = id
					}
				}
			}
			x.style(sheet, r, 2, 2, "executive-total-label")
			x.style(sheet, r, 3, count+2, "executive-total-"+format)
		}
	}
	return start, end
}

func (x *executiveReport) labTables() {
	for _, metric := range []struct{ col, title, format string }{
		{"F", "Pelanggan eksternal unik", "number"}, {"K", "Sertifikat eksternal", "number"}, {"P", "Tagihan sertifikat eksternal (Rp)", "money"}, {"U", "Rata-rata tagihan per sertifikat eksternal (Rp)", "money"},
		{"Z", "Pelanggan laboratorium kalibrasi (LK)", "number"}, {"AE", "Sertifikat pelanggan LK", "number"}, {"AJ", "Tagihan pelanggan LK (Rp)", "money"}, {"AO", "Sertifikat internal · AL", "number"}, {"AT", "Sertifikat internal · IL", "number"},
	} {
		x.years("Layanan per Lab", metric.title, "Rekap1", metric.col, 5, 2022, x.labs, metric.format)
	}
	x.cell("Layanan per Lab", "B3", "Perbandingan 2022–2026 berdasarkan tahun nomor sertifikat · 2026 belum satu tahun penuh · total pelanggan unik tidak dijumlahkan antar-lab.")
	rows := [][]any{}
	codes := []string{"M", "L", "AV", "IR", "B", "PR", "E", "TF", "T", "C"}
	headers := append([]string{"Pemberi layanan / penerima →"}, codes...)
	widths := []float64{38, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10}
	for i, code := range codes {
		scope := "MRB"
		if i >= 5 {
			scope = "TK"
		}
		if !x.include(scope) {
			continue
		}
		v := []any{code}
		for c := 55; c <= 64; c++ {
			v = append(v, x.value("Rekap1", mrbColName(c), i+7))
		}
		rows = append(rows, v)
	}
	x.table("Layanan Internal", "Matriks lintas laboratorium · "+x.text("Rekap1", "BC", 3), headers, widths, rows)
	first, last := x.table("Layanan Internal", "Kode laboratorium", []string{"Kode", "Laboratorium"}, []float64{38, 10}, [][]any{{"M", "Massa"}, {"L", "Panjang"}, {"AV", "Akustik dan Vibrasi"}, {"IR", "Radiasi Pengion"}, {"B", "Biologi"}, {"PR", "Fotometri dan Radiometri"}, {"E", "Kelistrikan"}, {"TF", "Waktu dan Frekuensi"}, {"T", "Suhu"}, {"C", "Kimia"}})
	// The legend shares the matrix grid: merge its text instead of widening
	// the first numeric column and distorting an otherwise balanced matrix.
	for r := first - 1; r <= last; r++ {
		x.check(x.w.MergeCell("Layanan Internal", fmt.Sprintf("C%d", r), fmt.Sprintf("L%d", r)))
		x.check(x.w.SetRowHeight("Layanan Internal", r, 23))
		style := "label"
		if r == first-1 {
			style = "header"
		}
		x.style("Layanan Internal", r, 3, 12, style)
	}
	x.cell("Layanan Internal", "B3", "Definisi matriks mengikuti acuan. Nol berarti tidak ada pasangan yang cocok pada sumber; kode dan relasi asli tersedia di Data Sertifikat.")
}

func (x *executiveReport) plot(sheet, title string, first, last int, categories string, columns []int, money bool) {
	series := []excelize.ChartSeries{}
	for i, col := range columns {
		c := mrbColName(col)
		series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'%s'!$%s$%d", sheet, c, first-1), Categories: fmt.Sprintf("'%s'!$%s$%d:$%s$%d", sheet, categories, first, categories, last), Values: fmt.Sprintf("'%s'!$%s$%d:$%s$%d", sheet, c, first, c, last), Fill: excelize.Fill{Color: []string{[]string{"056992", "DC5B41", "8299A8"}[i%3]}}})
	}
	format := "#,##0"
	if money {
		format = `"Rp" #,##0`
	}
	zero := 0.0
	chart := &excelize.Chart{Type: excelize.Col, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: title}}}, Dimension: excelize.ChartDimension{Width: 800, Height: 285}, Legend: excelize.ChartLegend{Position: "bottom"}, YAxis: excelize.ChartAxis{Minimum: &zero, NumFmt: excelize.ChartNumFmt{CustomNumFmt: format}}}
	if sheet == "Ringkasan" && len(columns) == 1 {
		// A directorate report has only two table columns; use the adjacent
		// space for the chart instead of leaving most of each row empty.
		chart.Dimension = excelize.ChartDimension{Width: 660, Height: 260}
		row := first - 2
		for r := last + 1; r < row+14; r++ {
			x.check(x.w.SetRowHeight(sheet, r, 20))
		}
		x.drawings = append(x.drawings, mrbReportChart{sheet: sheet, anchor: fmt.Sprintf("D%d", row), chart: *chart})
		x.next[sheet] = max(x.next[sheet], row+15)
		return
	}
	row := x.next[sheet]
	// Reserve the chart before the next section; avoid both overlap and the
	// original wide blank blocks. Final column sizes are resolved in finish().
	reserved := (int(chart.Dimension.Height)+23)/24 + 2
	for r := row; r < row+reserved; r++ {
		x.check(x.w.SetRowHeight(sheet, r, 20))
	}
	x.drawings = append(x.drawings, mrbReportChart{sheet: sheet, anchor: fmt.Sprintf("B%d", row), chart: *chart})
	x.next[sheet] = row + reserved + 1
}

func (x *executiveReport) periodTables() {
	for _, period := range []struct{ count, amount, title string }{
		{"CS", "CX", "Bulan " + x.text("Rekap1", "CS", 1)}, {"DF", "DK", "Triwulan " + x.text("Rekap1", "DF", 1)}, {"DS", "DX", "Januari s.d. bulan " + x.text("Rekap1", "DS", 1)},
	} {
		for _, m := range []struct{ col, label, format string }{{period.count, "Sertifikat eksternal", "number"}, {period.amount, "Tagihan eksternal (Rp)", "money"}} {
			x.years("Perbandingan Periode", period.title+" · "+m.label, "Rekap1", m.col, 5, 2022, x.labs, m.format)
			headers, widths := []string{"Tahun"}, []float64{38}
			selected := []executiveReportRow{}
			for _, lab := range x.labs {
				if lab.row == 5 || lab.row == 11 || lab.row == 17 {
					selected = append(selected, lab)
					headers = append(headers, lab.label)
					widths = append(widths, 23)
				}
			}
			values := [][]any{}
			col, _ := excelize.ColumnNameToNumber(m.col)
			for y := 0; y < 5; y++ {
				v := []any{2022 + y}
				for _, lab := range selected {
					v = append(v, x.value("Rekap1", mrbColName(col+y), lab.row))
				}
				values = append(values, v)
			}
			start, end := x.table("Perbandingan Periode", "Ringkasan perbandingan · "+period.title, headers, widths, values)
			cols := []int{}
			for i := range selected {
				cols = append(cols, i+3)
			}
			for r := start; r <= end; r++ {
				x.style("Perbandingan Periode", r, 3, len(selected)+2, m.format)
			}
			x.plot("Perbandingan Periode", period.title+" · "+m.label, start, end, "B", cols, m.format == "money")
		}
	}
	x.cell("Perbandingan Periode", "B3", "Periode pembanding dari acuan: bulan 7, TW2, dan Januari–Juli · basis tahun nomor sertifikat · rincian bulanan ada pada sheet berikutnya.")
	rows := [][]any{}
	for month := 0; month < 12; month++ {
		for _, lab := range x.labs {
			rows = append(rows, []any{month + 1, lab.label, x.value("Rekap1", mrbColName(70+month), lab.row), x.value("Rekap1", mrbColName(82+month), lab.row)})
		}
	}
	start, end := x.table("Rincian Bulanan", "Sertifikat eksternal dan tagihan · tahun "+x.text("Rekap1", "BS", 1), []string{"Bulan", "Unit / laboratorium", "Sertifikat eksternal", "Tagihan (Rp)"}, []float64{12, 38, 23, 26}, rows)
	x.money("Rincian Bulanan", start, end, 5)
	x.check(x.w.AutoFilter("Rincian Bulanan", fmt.Sprintf("B%d:E%d", start-1, end), nil))
}

func (x *executiveReport) summary(itemCount int) {
	sheet := "Ringkasan"
	x.cell(sheet, "B3", fmt.Sprintf("Sertifikat s.d. %s · tahun %d dapat berupa periode berjalan · tagihan bukan penerimaan PNBP.", x.data.Cutoff, x.data.Year))
	rows := [][]any{}
	for _, g := range x.data.Directorates {
		var amount any = g.Amount
		if g.Certificates == g.MissingAmount {
			amount = nil
		}
		rows = append(rows, []any{strings.ReplaceAll(g.Code, "SNSU_", "SNSU "), g.Certificates, g.Customers, amount, g.MissingAmount, g.Requests})
	}
	first, last := x.table(sheet, fmt.Sprintf("Capaian layanan · %d", x.data.Year), []string{"Direktorat", "Sertifikat disahkan", "Pelanggan eksternal unik", "Tagihan sertifikat (Rp)", "Tagihan belum tercatat", "Permohonan"}, []float64{32, 20, 22, 26, 22, 20}, rows)
	x.money(sheet, first, last, 5)
	// The scoped report has only its own series. Deputi includes the unknown
	// bucket, so unclassified rows remain visible rather than silently lost.
	codes, labels := []string{"MRB", "TK", ""}, []string{"MRB", "TK", "Belum terpetakan"}
	if x.data.Scope == "SNSU TK" {
		codes, labels = []string{"TK"}, []string{"TK"}
	}
	if x.data.Scope == "SNSU MRB" {
		codes, labels = []string{"MRB"}, []string{"MRB"}
	}
	headers, widths := []string{"Tahun pengesahan"}, []float64{32}
	for _, label := range labels {
		headers = append(headers, label)
		widths = append(widths, 20)
	}
	if len(codes) > 1 {
		headers = append(headers, "Total SNSU")
		widths = append(widths, 20)
	}
	values := func(a executiveAnnual) []any {
		v := []any{a.Year}
		for _, code := range codes {
			switch code {
			case "MRB":
				v = append(v, a.MRB)
			case "TK":
				v = append(v, a.TK)
			default:
				v = append(v, a.Unmapped)
			}
		}
		if len(codes) > 1 {
			v = append(v, a.Total)
		}
		return v
	}
	rows = nil
	for _, a := range x.data.Annual {
		rows = append(rows, values(a))
	}
	first, last = x.table(sheet, "Sertifikat menurut tahun pengesahan · semua relasi", headers, widths, rows)
	dates := fmt.Sprintf("'Data Sertifikat'!$J$2:$J$%d", max(2, itemCount+1))
	dirs := fmt.Sprintf("'Data Sertifikat'!$W$2:$W$%d", max(2, itemCount+1))
	cols := []int{}
	for i, code := range codes {
		cols = append(cols, i+3)
		for r := first; r <= last; r++ {
			year := x.data.Annual[r-first].Year
			x.formula(sheet, fmt.Sprintf("%s%d", mrbColName(i+3), r), fmt.Sprintf(`COUNTIFS(%s,">=%v",%s,"<%v",%s,"%s")`, dates, executiveReportDate(year, 1), dates, executiveReportDate(year+1, 1), dirs, code))
		}
	}
	if len(codes) > 1 {
		for r := first; r <= last; r++ {
			x.formula(sheet, fmt.Sprintf("F%d", r), fmt.Sprintf("SUM(C%d:E%d)", r, r))
		}
	}
	if last >= first {
		x.plot(sheet, "Sertifikat disahkan menurut tahun", first, last, "B", cols, false)
	}
	headers[0] = "Bulan · " + strconv.Itoa(x.data.Year)
	rows = nil
	months := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	for i, a := range x.data.Monthly {
		v := values(a)
		v[0] = months[i]
		if len(x.data.Cutoff) >= 7 && strconv.Itoa(x.data.Year) == x.data.Cutoff[:4] && fmt.Sprintf("%02d", i+1) > x.data.Cutoff[5:7] {
			for j := 1; j < len(v); j++ {
				v[j] = nil
			}
		}
		rows = append(rows, v)
	}
	first, last = x.table(sheet, "Sertifikat menurut bulan pengesahan", headers, widths, rows)
	for i, row := range rows {
		if row[1] == nil {
			continue
		}
		r := first + i
		for j, code := range codes {
			x.formula(sheet, fmt.Sprintf("%s%d", mrbColName(j+3), r), fmt.Sprintf(`COUNTIFS(%s,">=%v",%s,"<%v",%s,"%s")`, dates, executiveReportDate(x.data.Year, i+1), dates, executiveReportDate(x.data.Year, i+2), dirs, code))
		}
		if len(codes) > 1 {
			x.formula(sheet, fmt.Sprintf("F%d", r), fmt.Sprintf("SUM(C%d:E%d)", r, r))
		}
	}
	if last >= first {
		x.plot(sheet, fmt.Sprintf("Sertifikat per bulan · %d", x.data.Year), first, last, "B", cols, false)
	}
	contents := [][]any{}
	for _, name := range append(append([]string{}, executiveReportSheets[1:]...), "Data Sertifikat", "Sumber Database", "Sumber Permohonan") {
		contents = append(contents, []any{name})
	}
	first, _ = x.table(sheet, "Daftar isi · klik nama sheet", []string{"Sheet laporan"}, []float64{32}, contents)
	for i, row := range contents {
		r := first + i
		x.check(x.w.MergeCell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("G%d", r)))
		x.style(sheet, r, 2, 7, "label")
		x.check(x.w.SetCellHyperLink(sheet, fmt.Sprintf("B%d", r), "'"+row[0].(string)+"'!B2", "Location"))
	}
}

// Numeric Excel date boundaries are supported by both Excel and the report's
// restricted cache evaluator. time.Date normalizes December's upper boundary.
func executiveReportDate(year, month int) any {
	return reportDate(time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
}

func (x *executiveReport) customerDistributions() {
	inst := []executiveReportRow{}
	for r := 4; r <= 49; r++ {
		if name := x.text("Rekap2", "C", r); name != "" {
			inst = append(inst, executiveReportRow{row: r, label: name})
		}
	}
	x.years("Instansi Pemerintah", "Sertifikat eksternal · instansi dalam daftar acuan", "Rekap2", "E", 6, 2021, inst, "number")
	x.years("Instansi Pemerintah", "Tagihan eksternal (Rp) · instansi dalam daftar acuan", "Rekap2", "K", 6, 2021, inst, "money")
	// Retain the original unique-customer measure separately from annual counts.
	rows := [][]any{}
	for _, r := range inst {
		rows = append(rows, []any{r.label, x.value("Rekap2", "D", r.row)})
	}
	x.table("Instansi Pemerintah", "Pelanggan unik per instansi · cakupan acuan", []string{"Instansi pemerintah", "Pelanggan unik"}, []float64{38, 23}, rows)
	for _, group := range []struct {
		scope, label                   string
		frequency, contribution, price int
	}{
		{"", "Gabungan", 4, 4, 4}, {"MRB", "Massa", 17, 11, 10}, {"MRB", "Panjang", 22, 16, 16}, {"MRB", "Akustik dan Vibrasi", 27, 21, 22}, {"MRB", "Radiasi Pengion", 32, 26, 28},
		{"TK", "Fotometri dan Radiometri", 37, 31, 34}, {"TK", "Kelistrikan", 42, 36, 40}, {"TK", "Waktu dan Frekuensi", 47, 41, 46}, {"TK", "Suhu", 52, 46, 52}, {"TK", "Kimia", 57, 51, 58},
	} {
		// The combined source block is already scoped by database authorization.
		if group.scope != "" && !x.include(group.scope) {
			continue
		}
		label := group.label
		if group.scope == "" {
			label = x.data.Scope
		}
		makeRows := func(col string, first, count int) []executiveReportRow {
			rows := []executiveReportRow{}
			for r := first; r < first+count; r++ {
				rows = append(rows, executiveReportRow{row: r, label: x.text("Rekap2", col, r)})
			}
			return rows
		}
		count := 5
		if group.scope == "" {
			count = 6
		}
		x.years("Frekuensi Pelanggan", label+" · pelanggan menurut jumlah sertifikat", "Rekap2", "U", 6, 2021, makeRows("T", group.frequency, count), "number")
		if group.scope == "" {
			x.years("Frekuensi Pelanggan", label+" · rincian kelompok 1–5 sertifikat (bagian dari tabel di atas)", "Rekap2", "U", 6, 2021, makeRows("T", 11, 5), "number")
		}
		count = 5
		if group.scope == "" {
			count = 7
		}
		for _, m := range []struct{ col, title, format string }{{"AE", "jumlah pelanggan", "number"}, {"AK", "nilai tagihan (Rp)", "money"}} {
			x.years("Kontribusi Pelanggan", label+" · "+m.title, "Rekap2", m.col, 6, 2021, makeRows("AD", group.contribution, count), m.format)
		}
		for _, m := range []struct{ col, title, format string }{{"AU", "jumlah sertifikat", "number"}, {"BA", "nilai tagihan (Rp)", "money"}} {
			x.years("Rentang Tagihan", label+" · "+m.title, "Rekap2", m.col, 6, 2021, makeRows("AT", group.price, 6), m.format)
		}
	}
	x.cell("Kontribusi Pelanggan", "B3", "Pelanggan eksternal dikelompokkan menurut akumulasi tagihan; batas kelompok mengikuti perhitungan acuan, bukan penerimaan kas.")
	x.cell("Rentang Tagihan", "B3", "Rentang harga per sertifikat eksternal · nilai dan batas kelompok mengikuti acuan · tagihan yang belum tercatat tidak diperkirakan.")
}

func (x *executiveReport) sectors() {
	for _, g := range []struct {
		scope, label string
		row, compact int
	}{
		{"", "SNSU", 21, 11}, {"MRB", "MRB", 5, 5}, {"TK", "TK", 13, 8}, {"MRB", "Massa", 30, 15}, {"MRB", "Panjang", 38, 18}, {"MRB", "Akustik dan Vibrasi", 46, 21}, {"MRB", "Radiasi Pengion", 54, 0},
		{"TK", "Fotometri dan Radiometri", 62, 24}, {"TK", "Kelistrikan", 70, 27}, {"TK", "Waktu dan Frekuensi", 78, 30}, {"TK", "Suhu", 86, 33}, {"TK", "Kimia", 94, 36},
	} {
		if !x.include(g.scope) {
			continue
		}
		rows := []executiveReportRow{}
		for r := g.row; r < g.row+8; r++ {
			rows = append(rows, executiveReportRow{row: r, label: x.text("Rekap3", "E", r)})
		}
		for _, m := range []struct{ col, title, format string }{
			{"F", "Pelanggan eksternal unik", "number"}, {"K", "Sertifikat eksternal", "number"}, {"P", "Proporsi sertifikat", "percent"}, {"U", "Tagihan eksternal (Rp)", "money"}, {"Z", "Proporsi tagihan", "percent"}, {"AE", "Rata-rata tagihan (Rp)", "money"}, {"AJ", "Pelanggan LK", "number"}, {"AO", "Sertifikat LK", "number"}, {"AT", "Tagihan LK (Rp)", "money"},
		} {
			x.years("Jenis Pelanggan", g.label+" · "+m.title, "Rekap3", m.col, 5, 2022, rows, m.format)
		}
		if g.compact > 0 {
			rows = nil
			for r := g.compact; r < g.compact+3; r++ {
				rows = append(rows, executiveReportRow{row: r, label: x.text("Rekap3", "BB", r)})
			}
			for _, m := range []struct{ col, title, format string }{{"BC", "Pemerintah/nonpemerintah · sertifikat", "number"}, {"BH", "Pemerintah/nonpemerintah · proporsi sertifikat", "percent"}, {"BM", "Pemerintah/nonpemerintah · tagihan (Rp)", "money"}, {"BR", "Pemerintah/nonpemerintah · proporsi tagihan", "percent"}} {
				x.years("Jenis Pelanggan", g.label+" · "+m.title, "Rekap3", m.col, 5, 2022, rows, m.format)
			}
		}
	}
}

func (x *executiveReport) customers(book map[string]map[string]*reportCell) {
	for _, g := range []struct {
		scope, label string
		col          int
	}{{"", "SNSU", 2}, {"MRB", "MRB", 18}, {"TK", "TK", 34}, {"TK", "Suhu", 50}} {
		if !x.include(g.scope) {
			continue
		}
		rows := []executiveReportRow{}
		for r := 5; ; r++ {
			c := book["Rekap4"][fmt.Sprintf("%s%d", mrbColName(g.col+1), r)]
			if c == nil || textValue(c.Value) == "" {
				break
			}
			rows = append(rows, executiveReportRow{row: r, label: textValue(c.Value)})
		}
		x.years("Pelanggan Sertifikat", g.label+" · jumlah sertifikat eksternal", "Rekap4", mrbColName(g.col+2), 6, 2021, rows, "number")
		x.years("Pelanggan Tagihan", g.label+" · tagihan eksternal (Rp)", "Rekap4", mrbColName(g.col+8), 6, 2021, rows, "money")
	}
	for _, sheet := range []string{"Pelanggan Sertifikat", "Pelanggan Tagihan"} {
		x.cell(sheet, "B3", "Daftar lengkap pelanggan eksternal · urutan tagihan 2026, lalu tahun sebelumnya · salinan daftar SNSU yang sama pada acuan digabung.")
	}
}

func (x *executiveReport) regions() {
	sheet := "Sebaran Wilayah"
	rows := [][]any{}
	for r := 5; r <= 30; r++ {
		rows = append(rows, []any{x.value("Rekap7", "P", r), x.value("Rekap7", "Q", r), x.value("Rekap7", "R", r), x.value("Rekap7", "S", r)})
	}
	first, last := x.table(sheet, "Ringkasan wilayah · tahun "+x.text("Rekap7", "E", 1), []string{"Wilayah", "Pelanggan", "Sertifikat", "Tagihan (Rp)"}, []float64{32, 20, 20, 26}, rows)
	x.money(sheet, first, last, 5)
	for _, g := range []struct {
		scope, label string
		col          int
	}{{"", "SNSU", 5}, {"MRB", "MRB", 8}, {"TK", "TK", 11}} {
		if !x.include(g.scope) {
			continue
		}
		rows = nil
		for r := 5; r <= 99; r++ {
			rows = append(rows, []any{x.value("Rekap7", "B", r), x.value("Rekap7", "C", r), x.value("Rekap7", "D", r), x.value("Rekap7", mrbColName(g.col), r), x.value("Rekap7", mrbColName(g.col+1), r), x.value("Rekap7", mrbColName(g.col+2), r)})
		}
		first, last = x.table(sheet, g.label+" · rincian kota/kabupaten dalam daftar acuan", []string{"Pulau", "Wilayah", "Kota / kabupaten", "Pelanggan", "Sertifikat", "Tagihan (Rp)"}, []float64{32, 20, 28, 26, 18, 24}, rows)
		x.money(sheet, first, last, 7)
	}
	x.cell(sheet, "B3", "Cakupan wilayah mengikuti daftar acuan; bukan seluruh alamat yang ada di database. Nilai per kota ditampilkan pada selnya masing-masing, tanpa merge nilai numerik.")
}

func (x *executiveReport) requests(requests []explorationRequest) {
	type group struct {
		year              int
		dir, kind, status string
	}
	groups := map[group]int{}
	for _, p := range requests {
		dir, status := p.Directorate, requestStatusNames[p.AnalyticalStatus]
		if dir == "" {
			dir = "Belum terpetakan"
		}
		if status == "" {
			status = "Status analitik belum tersedia"
		}
		groups[group{p.Year, dir, serviceKindNames[p.Kind], status}]++
	}
	keys := []group{}
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.year != b.year {
			return a.year < b.year
		}
		return a.dir+a.kind+a.status < b.dir+b.kind+b.status
	})
	rows := [][]any{}
	for _, g := range keys {
		var year any = g.year
		if g.year == 0 {
			year = "Tidak tercatat"
		}
		rows = append(rows, []any{year, g.dir, g.kind, g.status, groups[g]})
	}
	first, last := x.table("Alur Layanan", "Permohonan menurut tahun, direktorat, jenis, dan status", []string{"Tahun sumber", "Direktorat", "Jenis layanan", "Status analitik", "Permohonan"}, []float64{18, 23, 24, 38, 20}, rows)
	x.check(x.w.AutoFilter("Alur Layanan", fmt.Sprintf("B%d:F%d", first-1, max(first, last)), nil))
	x.cell("Alur Layanan", "B3", "Tahun tanggal daftar / tahun sumber · acuan umur permohonan: "+x.data.QueueReference+" · antrean adalah snapshot, bukan status real-time.")
}

func (x *executiveReport) notes(certificates, requests int) {
	rows := [][]any{
		{"Cakupan", fmt.Sprintf("%s. %d baris sertifikat dan %d baris permohonan dari database saat unduh. Data terhapus pada sumber tidak dihitung.", x.data.Scope, certificates, requests)},
		{"Ringkasan", "Tahun tanggal pengesahan; semua relasi pelanggan. Bulan setelah cutoff dibiarkan kosong. Tahun berjalan tidak dibandingkan sebagai satu tahun penuh."},
		{"Rekap acuan", "Layanan per Lab, distribusi, sektor, dan daftar pelanggan memakai tahun nomor sertifikat (2021–2026 / 2022–2026), bukan tahun pengesahan. Angka diperbarui dari database saat unduh."},
		{"Periode pembanding", "Rincian Bulanan mempertahankan tahun 2025 dari acuan. Perbandingan Periode mempertahankan bulan Juli, TW2, dan kumulatif Januari–Juli; periode tersebut ditulis pada setiap bagian."},
		{"Pelanggan unik", fmt.Sprintf("Gabungan %d: %d nama pelanggan eksternal unik. Total deduplikasi tidak boleh dijumlahkan dari laboratorium atau direktorat; pelanggan yang sama dapat dilayani beberapa lab.", x.data.Year, x.data.Customers)},
		{"Tagihan", "Judul PNBP pada acuan adalah nilai tagihan indikatif, bukan penerimaan kas yang telah direkonsiliasi. Nilai sumber kosong tetap kosong. Agregat SUMIFS pada tabel acuan dapat bernilai nol; periksa Sumber Database untuk kelengkapan nilai."},
		{"Data belum tersedia", "SDM, IKU, kegiatan ilmiah, dan anggaran MRB tidak dipakai sebagai indikator gabungan Deputi/TK. Daftar akreditasi LK KAN belum diimpor; tidak diisi dari asumsi."},
		{"Susunan", "Rekap1 dipisah menjadi Layanan per Lab, Perbandingan Periode, Rincian Bulanan, dan Layanan Internal. Rekap2 menjadi Instansi Pemerintah, Frekuensi Pelanggan, Kontribusi Pelanggan, dan Rentang Tagihan."},
		{"Susunan lanjutan", "Rekap Terpadu memuat matriks ringkas lintas tahun; Jenis Pelanggan mempertahankan rincian tiap metrik. Rekap4 menjadi Pelanggan Sertifikat dan Pelanggan Tagihan; salinan SNSU yang identik dihilangkan. Rekap7 menjadi Sebaran Wilayah."},
		{"Koreksi Rekap3", "Total TK mencakup Kimia pada seluruh metrik. Proporsi Radiasi dan Kimia memakai total laboratoriumnya masing-masing; tanpa denominator, proporsi tetap kosong. Koreksi perhitungan berlaku pada laporan aplikasi, tanpa mengubah file acuan asli."},
		{"Batas cakupan acuan", "Daftar instansi dan wilayah hanya memuat kategori/kota dalam acuan. Ringkasan dan lampiran database tetap mencakup seluruh baris yang diizinkan, termasuk kategori belum terpetakan."},
		{"Nilai dan rumus", "Tabel acuan merupakan nilai snapshot hasil perhitungan dari database. Rumus ringkasan tetap terhubung ke Data Sertifikat; grafik native Excel terhubung ke tabel masing-masing. Mengedit lampiran tidak memperbarui seluruh rekap snapshot; unduh ulang untuk sumber terbaru."},
	}
	x.table("Catatan", "Definisi, cakupan, dan petunjuk pembacaan", []string{"Bagian", "Keterangan"}, []float64{30, 100}, rows)
}

func (x *executiveReport) sources(book map[string]map[string]*reportCell, items []reportCertificate, requests []explorationRequest) {
	name := "Data Sertifikat"
	x.values[name] = book["Olahan"]
	headers := make([]string, 23)
	for c := 1; c <= 23; c++ {
		if v := book["Olahan"][mrbColName(c)+"1"]; v != nil {
			headers[c-1] = textValue(v.Value)
		}
	}
	dateFormat := "dd mmm yyyy"
	dateStyle, err := x.w.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11}, CustomNumFmt: &dateFormat})
	x.check(err)
	x.sourceStream(name, headers, len(items), func(i int) []any {
		values := make([]any, 23)
		for c := 1; c <= 23; c++ {
			var value any
			if cell := book["Olahan"][fmt.Sprintf("%s%d", mrbColName(c), i+2)]; cell != nil {
				value = cell.Value
			}
			style := x.styles["note"]
			if c == 9 || c == 10 {
				style = dateStyle
			} else if c >= 12 && c <= 16 {
				style = x.styles["money"]
			}
			values[c-1] = excelize.Cell{StyleID: style, Value: value}
		}
		return values
	})
	keys := map[string]bool{}
	for _, item := range items {
		for k := range item.Fact {
			keys["DB · "+k] = true
		}
		for k := range item.Source {
			keys["Sumber · "+k] = true
		}
	}
	headers = nil
	for k := range keys {
		headers = append(headers, k)
	}
	sort.Strings(headers)
	if len(headers) == 0 {
		headers = []string{"Data sumber belum tersedia"}
	}
	x.sourceStream("Sumber Database", headers, len(items), func(i int) []any {
		values := make([]any, len(headers))
		for j, col := range headers {
			if key, ok := strings.CutPrefix(col, "DB · "); ok {
				values[j] = items[i].Fact[key]
			} else {
				values[j] = items[i].Source[strings.TrimPrefix(col, "Sumber · ")]
			}
			if values[j] != nil {
				switch values[j].(type) {
				case string, float64, int, bool:
				default:
					raw, _ := json.Marshal(values[j])
					values[j] = string(raw)
				}
			}
		}
		return values
	})
	headers = []string{"ID database", "Tabel sumber", "ID sumber", "Direktorat", "Laboratorium", "Jenis layanan", "No. Order", "Tanggal daftar", "Tahun sumber", "Status analitik", "Tanggal mulai pengukuran", "Tanggal selesai pengukuran", "Tanggal verifikasi"}
	x.sourceStream("Sumber Permohonan", headers, len(requests), func(i int) []any {
		p := requests[i]
		return []any{p.ID, p.SourceTable, p.SourceID, p.Directorate, explorationLabName(p.Field), serviceKindNames[p.Kind], p.Order, p.Registered, p.Year, requestStatusNames[p.AnalyticalStatus], p.Started, p.Finished, p.Verified}
	})
}

func (x *executiveReport) sourceStream(sheet string, headers []string, count int, values func(int) []any) {
	_, err := x.w.NewSheet(sheet)
	x.check(err)
	x.streamed[sheet] = true
	end := mrbColName(len(headers))
	// Streaming serializes worksheet properties before its first row. Set
	// widths, panes and print metadata first, and row styles through the stream.
	x.check(x.w.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", end, count+1)))
	x.check(x.w.SetColWidth(sheet, "A", end, 24))
	x.check(x.w.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}))
	x.check(x.w.AutoFilter(sheet, fmt.Sprintf("A1:%s%d", end, max(2, count+1)), nil))
	orientation, size, width, height, scale, fit := "landscape", 8, 0, 0, uint(100), false
	x.check(x.w.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orientation, Size: &size, FitToWidth: &width, FitToHeight: &height, AdjustTo: &scale}))
	x.check(x.w.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}))
	x.check(x.w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$A$1:$%s$%d", sheet, end, max(2, count+1)), Scope: sheet}))
	x.check(x.w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: "'" + sheet + "'!$1:$1", Scope: sheet}))
	x.check(x.w.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{OddHeader: "&LRekap " + x.data.Scope + " · lampiran sumber", OddFooter: "&L&A&RHalaman &P / &N"}))
	stream, err := x.w.NewStreamWriter(sheet)
	x.check(err)
	if err != nil {
		return
	}
	h := make([]any, len(headers))
	for i, label := range headers {
		h[i] = excelize.Cell{StyleID: x.styles["header"], Value: label}
	}
	x.check(stream.SetRow("A1", h, excelize.RowOpts{Height: 46}))
	for i := 0; i < count; i++ {
		x.check(stream.SetRow(fmt.Sprintf("A%d", i+2), values(i)))
	}
	x.check(stream.Flush())
}
