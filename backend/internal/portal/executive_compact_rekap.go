package portal

import (
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"
)

type executiveCompactGroup struct {
	scope, label string
	row, compact int
}

var executiveCompactGroups = []executiveCompactGroup{
	{"MRB", "MRB", 5, 5}, {"TK", "TK", 13, 8}, {"", "SNSU", 21, 11},
	{"MRB", "Massa", 30, 15}, {"MRB", "Panjang", 38, 18}, {"MRB", "Akustik dan Vibrasi", 46, 21},
	{"MRB", "Radiasi Pengion", 54, 0}, {"TK", "Fotometri dan Radiometri", 62, 24},
	{"TK", "Kelistrikan", 70, 27}, {"TK", "Waktu dan Frekuensi", 78, 30},
	{"TK", "Suhu", 86, 33}, {"TK", "Kimia", 94, 36},
}

// A reader-facing matrix retains Rekap3's side-by-side metric/year layout.
// Values reuse the report's corrected calculation copy, not the source file's
// cached numbers or a second independent calculation of the same measures.
// Call after the report's generic finish/header loop to retain these panes.
func (x *executiveReport) compactRekap() {
	const sheet = "Rekap3"
	exists := false
	for _, name := range x.w.GetSheetList() {
		exists = exists || name == sheet
	}
	if !exists {
		_, err := x.w.NewSheet(sheet)
		x.check(err)
	}
	styles := map[string]int{}
	style := func(base string, bold bool) int {
		key := fmt.Sprintf("%s:%t", base, bold)
		if id, ok := styles[key]; ok {
			return id
		}
		s, err := x.w.GetStyle(x.styles[base])
		x.check(err)
		if err != nil {
			return 0
		}
		s.Font.Size, s.Font.Bold = 10, bold
		if base == "number" {
			format := "#,##0"
			s.CustomNumFmt = &format
		}
		id, err := x.w.NewStyle(s)
		x.check(err)
		styles[key] = id
		return id
	}
	cell := func(column, row int, value any, base string, bold bool) {
		address := fmt.Sprintf("%s%d", mrbColName(column), row)
		x.cell(sheet, address, value)
		x.check(x.w.SetCellStyle(sheet, address, address, style(base, bold)))
	}
	merge := func(first, last string) { x.check(x.w.MergeCell(sheet, first, last)) }
	column := func(first, last int, width float64) {
		x.check(x.w.SetColWidth(sheet, mrbColName(first), mrbColName(last), width))
	}
	yearStyles := map[bool]int{}
	header := func(first int, label string, width float64) {
		cell(first, 5, label, "section", true)
		merge(fmt.Sprintf("%s5", mrbColName(first)), fmt.Sprintf("%s5", mrbColName(first+4)))
		column(first, first+4, width)
		for year := 0; year < 5; year++ {
			cell(first+year, 6, 2022+year, "header", year == 4)
			address := fmt.Sprintf("%s6", mrbColName(first+year))
			bold := year == 4
			styleID, exists := yearStyles[bold]
			if !exists {
				id, err := x.w.GetStyle(style("header", bold))
				x.check(err)
				if err != nil {
					continue
				}
				format := "0"
				id.CustomNumFmt = &format
				styleID, err = x.w.NewStyle(id)
				x.check(err)
				yearStyles[bold] = styleID
			}
			x.check(x.w.SetCellStyle(sheet, address, address, styleID))
		}
	}
	for _, labels := range []struct {
		first int
		unit  string
	}{{2, "Unit / laboratorium"}, {50, "Unit / laboratorium"}} {
		cell(labels.first, 5, labels.unit, "header", true)
		merge(fmt.Sprintf("%s5", mrbColName(labels.first)), fmt.Sprintf("%s6", mrbColName(labels.first)))
		cell(labels.first+1, 5, "Jenis pelanggan", "header", true)
		merge(fmt.Sprintf("%s5", mrbColName(labels.first+1)), fmt.Sprintf("%s6", mrbColName(labels.first+1)))
		column(labels.first, labels.first, 21)
		column(labels.first+1, labels.first+1, 21)
	}
	metrics := []struct {
		col, title, format string
		width              float64
	}{
		{"F", "Pelanggan eksternal", "number", 8.5}, {"K", "Sertifikat eksternal", "number", 8.5},
		{"P", "Proporsi sertifikat", "percent", 8.5}, {"U", "Tagihan eksternal (Rp)", "number", 16.5},
		{"Z", "Proporsi tagihan", "percent", 8.5}, {"AE", "Rata-rata / sertifikat (Rp)", "number", 14},
		{"AJ", "Pelanggan LK", "number", 8.5}, {"AO", "Sertifikat LK", "number", 8.5},
		{"AT", "Tagihan LK (Rp)", "number", 16.5},
	}
	for i, metric := range metrics {
		header(4+i*5, metric.title, metric.width)
	}
	compact := []struct {
		col, title, format string
		width              float64
	}{
		{"BC", "Sertifikat eksternal", "number", 8.5}, {"BH", "Proporsi sertifikat", "percent", 8.5},
		{"BM", "Tagihan eksternal (Rp)", "number", 16.5}, {"BR", "Proporsi tagihan", "percent", 8.5},
	}
	for i, metric := range compact {
		header(52+i*5, metric.title, metric.width)
	}
	mainRow, compactRow := 7, 7
	for _, group := range executiveCompactGroups {
		if !x.include(group.scope) {
			continue
		}
		if group.row == 30 && mainRow > 7 {
			// The secondary table shares worksheet row heights with this gap.
			x.check(x.w.SetRowHeight(sheet, mainRow, 17))
			mainRow++
		}
		cell(2, mainRow, group.label, "label", true)
		merge(fmt.Sprintf("B%d", mainRow), fmt.Sprintf("B%d", mainRow+7))
		for offset := 0; offset < 8; offset++ {
			row, sourceRow := mainRow+offset, group.row+offset
			total := offset == 7
			cell(3, row, x.text("Rekap3", "E", sourceRow), "label", total)
			for i, metric := range metrics {
				first, err := excelize.ColumnNameToNumber(metric.col)
				x.check(err)
				for year := 0; year < 5; year++ {
					cell(4+i*5+year, row, x.value("Rekap3", mrbColName(first+year), sourceRow), metric.format, total || year == 4)
				}
			}
			x.check(x.w.SetRowHeight(sheet, row, 17))
		}
		mainRow += 8
		if group.compact == 0 {
			continue
		}
		cell(50, compactRow, group.label, "label", true)
		merge(fmt.Sprintf("AX%d", compactRow), fmt.Sprintf("AX%d", compactRow+2))
		for offset := 0; offset < 3; offset++ {
			row, sourceRow := compactRow+offset, group.compact+offset
			cell(51, row, x.text("Rekap3", "BB", sourceRow), "label", offset == 2)
			for i, metric := range compact {
				first, err := excelize.ColumnNameToNumber(metric.col)
				x.check(err)
				for year := 0; year < 5; year++ {
					cell(52+i*5+year, row, x.value("Rekap3", mrbColName(first+year), sourceRow), metric.format, offset == 2 || year == 4)
				}
			}
		}
		compactRow += 3
	}
	cell(2, 2, "REKAP3 · "+x.data.Scope, "title", true)
	merge("B2", "AV2")
	cell(2, 3, "2022–2026 · eksternal · tahun nomor sertifikat · tagihan bukan penerimaan kas · 2026 belum satu tahun penuh", "note", false)
	merge("B3", "AV3")
	cell(50, 2, "PEMERINTAH / NONPEMERINTAH", "title", true)
	merge("AX2", "BS2")
	cell(50, 3, "Kelompok mengikuti acuan Rekap3 · data dan perhitungan sama dengan sheet Jenis Pelanggan", "note", false)
	merge("AX3", "BS3")
	column(1, 1, 2)
	column(49, 49, 3)
	x.check(x.w.SetRowHeight(sheet, 2, 22))
	x.check(x.w.SetRowHeight(sheet, 3, 20))
	x.check(x.w.SetRowHeight(sheet, 4, 7))
	x.check(x.w.SetRowHeight(sheet, 5, 32))
	x.check(x.w.SetRowHeight(sheet, 6, 19))
	grid, zoom := false, 90.0
	x.check(x.w.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: &grid, ZoomScale: &zoom}))
	index, err := x.w.GetSheetIndex(sheet)
	x.check(err)
	if err == nil {
		x.w.SetActiveSheet(index)
	}
	x.check(x.w.SetPanes(sheet, &excelize.Panes{Freeze: true, XSplit: 3, YSplit: 6, TopLeftCell: "D7", ActivePane: "bottomRight"}))
	orientation, size, width, height, scale, fit := "landscape", 8, 0, 0, uint(100), false
	x.check(x.w.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orientation, Size: &size, FitToWidth: &width, FitToHeight: &height, AdjustTo: &scale}))
	x.check(x.w.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}))
	definitions := []excelize.DefinedName{
		{Name: "_xlnm.Print_Area", RefersTo: "'Rekap3'!$B$2:$BS$" + strconv.Itoa(mainRow-1), Scope: sheet},
		{Name: "_xlnm.Print_Titles", RefersTo: "'Rekap3'!$5:$6,'Rekap3'!$B:$C", Scope: sheet},
	}
	for _, definition := range definitions {
		for _, old := range x.w.GetDefinedName() {
			if old.Name == definition.Name && old.Scope == sheet {
				x.check(x.w.DeleteDefinedName(&old))
			}
		}
		x.check(x.w.SetDefinedName(&definition))
	}
}
