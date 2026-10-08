package portal

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Preserve the supplied report's sheets, blocks, formulas, widths and charts.
// Numeric blocks share the MRB green/peach theme; source notes use warm neutrals.
func themeCertificateReport(w *excelize.File, book map[string]map[string]*reportCell, last int) error {
	b := &mrbReport{w: w, styles: map[string]int{}}
	b.makeStyles()
	if b.err != nil {
		return b.err
	}
	check := func(err error) error { return err }
	for _, sheet := range []string{"Rekap1", "Rekap2", "Rekap3", "Rekap4", "Rekap7", "Catatan", "LK KAN"} {
		styles := map[string]int{}
		narrative := sheet == "Catatan" || sheet == "LK KAN"
		for cell, c := range book[sheet] {
			old, err := w.GetStyle(c.Style)
			if err != nil {
				return err
			}
			raw, err := w.GetCellValue(sheet, cell, excelize.Options{RawCellValue: true})
			if err != nil {
				return err
			}
			n, numericErr := strconv.ParseFloat(raw, 64)
			name := "body"
			if !narrative {
				name = "monthly-label"
			}
			if old.Font != nil && old.Font.Bold {
				name = "header"
				if !narrative {
					name = "monthly-header"
				}
			}
			if numericErr == nil {
				name = "monthly-number"
				if narrative {
					name = "number"
				}
				if n != math.Trunc(n) {
					name = "monthly-decimal"
					if narrative {
						name = "decimal"
					}
				}
				if c.Formula == "" && n >= 2000 && n <= 2100 {
					name = "monthly-year"
					if narrative {
						name = "year"
					}
				}
				if old.NumFmt == 9 || old.NumFmt == 10 || old.CustomNumFmt != nil && strings.Contains(*old.CustomNumFmt, "%") {
					name = "monthly-percent"
					if narrative {
						name = "percent"
					}
				}
				if old.CustomNumFmt != nil && strings.Contains(*old.CustomNumFmt, "Rp") {
					name = "monthly-money"
					if narrative {
						name = "money"
					}
				}
			}
			key := fmt.Sprintf("%d:%s", c.Style, name)
			id, ok := styles[key]
			if !ok {
				themed, err := w.GetStyle(b.styles[name])
				if err != nil {
					return err
				}
				// Retain intentional vertical/horizontal merges and outline structure.
				themed.Border = old.Border
				for i := range themed.Border {
					themed.Border[i].Color = "000000"
					themed.Border[i].Style = 1
				}
				if len(old.Border) == 0 && raw != "" && !narrative {
					themed.Border = []excelize.Border{{Type: "bottom", Color: "000000", Style: 1}, {Type: "top", Color: "000000", Style: 1}, {Type: "left", Color: "000000", Style: 1}, {Type: "right", Color: "000000", Style: 1}}
				}
				if old.Alignment != nil {
					themed.Alignment = old.Alignment
				}
				if numericErr == nil {
					themed.Alignment = &excelize.Alignment{Horizontal: "right", Vertical: "center"}
				}
				id, err = w.NewStyle(themed)
				if err != nil {
					return err
				}
				styles[key] = id
			}
			if err := w.SetCellStyle(sheet, cell, cell, id); err != nil {
				return err
			}
		}
		merges, err := w.GetMergeCells(sheet)
		if err != nil {
			return err
		}
		for _, merged := range merges {
			firstCol, firstRow, _ := excelize.CellNameToCoordinates(merged.GetStartAxis())
			lastCol, lastRow, _ := excelize.CellNameToCoordinates(merged.GetEndAxis())
			if firstRow == lastRow && firstRow <= 4 && lastCol > firstCol {
				name := "monthly-section"
				if narrative {
					name = "section"
				}
				if err := w.SetCellStyle(sheet, merged.GetStartAxis(), merged.GetEndAxis(), b.styles[name]); err != nil {
					return err
				}
			}
		}
	}
	if err := check(w.SetCellStyle("Olahan", "A1", "W1", b.styles["header"])); err != nil {
		return err
	}
	for _, s := range []struct{ first, last, style string }{{"I", "J", "body"}, {"L", "P", "money"}, {"U", "U", "ordinal"}} {
		id := b.styles[s.style]
		if s.first == "I" {
			format := "dd mmm yyyy"
			var err error
			id, err = w.NewStyle(&excelize.Style{CustomNumFmt: &format})
			if err != nil {
				return err
			}
		}
		if err := w.SetCellStyle("Olahan", s.first+"2", s.last+strconv.Itoa(last), id); err != nil {
			return err
		}
	}
	if err := w.SetCellValue("LK KAN", "B2", "Referensi LK KAN belum diimpor; informasi akreditasi tidak diisi dari asumsi."); err != nil {
		return err
	}
	if err := w.MergeCell("LK KAN", "B2", "K3"); err != nil {
		return err
	}
	return w.SetCellStyle("LK KAN", "B2", "K3", b.styles["note"])
}

func cacheExecutiveFormulas(w *excelize.File, formulas map[string]map[string]tableFormulaCache) (*excelize.File, error) {
	defer w.Close()
	buffer, err := w.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	z, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for _, entry := range z.File {
		r, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, err
		}
		if cells, ok := formulas[entry.Name]; ok {
			content, err = cacheTableFormulaXML(content, cells)
			if err != nil {
				return nil, err
			}
		}
		part, err := writer.CreateHeader(&entry.FileHeader)
		if err != nil {
			return nil, err
		}
		if _, err = part.Write(content); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return excelize.OpenReader(bytes.NewReader(out.Bytes()))
}

func executiveWorkbook(items []reportCertificate, requests []explorationRequest, data executiveData) (*excelize.File, error) {
	w, err := formattedReport("certificates", nil, mrbPerformanceData{}, items)
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			w.Close()
		}
	}()
	_, book, _, err := loadReportFormat("certificates")
	if err != nil {
		return nil, err
	}
	populateReportCertificates(book, items)
	if err = themeCertificateReport(w, book, max(2, len(items)+1)); err != nil {
		return nil, err
	}
	b := &mrbReport{w: w, styles: map[string]int{}, values: map[string]map[string]*reportCell{}}
	b.makeStyles()
	formulas := map[string]map[string]tableFormulaCache{}
	sheetParts := map[string]string{}
	addSheet := func(name string) {
		_, e := w.NewSheet(name)
		b.check(e)
		// The source template retains non-consecutive worksheet IDs. A tab's
		// display index is not its OOXML part ID, even before reordering tabs.
		for id, sheet := range w.GetSheetMap() {
			if sheet == name {
				sheetParts[name] = fmt.Sprintf("xl/worksheets/sheet%d.xml", id)
				formulas[sheetParts[name]] = map[string]tableFormulaCache{}
			}
		}
	}
	addSheet("Ringkasan")
	addSheet("Alur Layanan")
	addSheet("Sumber Permohonan")
	set := func(sheet, cell string, value any) { b.check(w.SetCellValue(sheet, cell, value)) }
	formula := func(sheet, cell, expression string, value float64) {
		b.check(w.SetCellFormula(sheet, cell, expression))
		formulas[sheetParts[sheet]][cell] = tableFormulaCache{Value: strconv.FormatFloat(value, 'f', -1, 64), Numeric: true}
	}
	row := func(sheet string, r int, values []any, style string) {
		b.check(w.SetSheetRow(sheet, fmt.Sprintf("B%d", r), &values))
		b.check(w.SetCellStyle(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("%s%d", mrbColName(len(values)+1), r), b.styles[style]))
		b.check(w.SetRowHeight(sheet, r, 23))
	}
	set("Ringkasan", "B2", "REKAP SNSU · "+data.Scope)
	b.check(w.SetCellStyle("Ringkasan", "B2", "M2", b.styles["title"]))
	b.check(w.MergeCell("Ringkasan", "B2", "M2"))
	set("Ringkasan", "B3", fmt.Sprintf("Sertifikat s.d. %s · 2026 periode berjalan · tagihan bukan penerimaan PNBP", data.Cutoff))
	b.check(w.MergeCell("Ringkasan", "B3", "M3"))
	b.check(w.SetCellStyle("Ringkasan", "B3", "M3", b.styles["note"]))
	b.check(w.SetRowHeight("Ringkasan", 3, 25))
	section := func(r int, last, title string) {
		set("Ringkasan", fmt.Sprintf("B%d", r), title)
		b.check(w.MergeCell("Ringkasan", fmt.Sprintf("B%d", r), fmt.Sprintf("%s%d", last, r)))
		b.check(w.SetCellStyle("Ringkasan", fmt.Sprintf("B%d", r), fmt.Sprintf("%s%d", last, r), b.styles["monthly-section"]))
		b.check(w.SetRowHeight("Ringkasan", r, 25))
	}
	section(4, "F", "Perkembangan sertifikat SNSU")
	row("Ringkasan", 5, []any{"Tahun pengesahan", "MRB", "TK", "Belum terpetakan", "Total SNSU"}, "monthly-header")
	last := max(2, len(items)+1)
	dateRange := fmt.Sprintf("Olahan!$J$2:$J$%d", last)
	dirRange := fmt.Sprintf("Olahan!$W$2:$W$%d", last)
	for i, a := range data.Annual {
		r := i + 6
		row("Ringkasan", r, []any{a.Year, a.MRB, a.TK, a.Unmapped, a.Total}, "monthly-number")
		b.check(w.SetCellStyle("Ringkasan", fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), b.styles["monthly-year"]))
		for j, code := range []string{"MRB", "TK", ""} {
			cell := fmt.Sprintf("%s%d", mrbColName(j+3), r)
			criteria := fmt.Sprintf(`%s,">="&DATE(B%d,1,1),%s,"<"&DATE(B%d+1,1,1),%s,"%s"`, dateRange, r, dateRange, r, dirRange, code)
			value := []int{a.MRB, a.TK, a.Unmapped}[j]
			formula("Ringkasan", cell, "COUNTIFS("+criteria+")", float64(value))
		}
		formula("Ringkasan", fmt.Sprintf("F%d", r), fmt.Sprintf("SUM(C%d:E%d)", r, r), float64(a.Total))
	}
	section(14, "G", "Ringkasan direktorat · "+strconv.Itoa(data.Year))
	row("Ringkasan", 15, []any{"Direktorat", "Sertifikat " + strconv.Itoa(data.Year), "Pelanggan eksternal unik", "Tagihan sertifikat (Rp)", "Nilai tagihan kosong", "Permohonan " + strconv.Itoa(data.Year)}, "monthly-header")
	b.check(w.SetRowHeight("Ringkasan", 15, 37))
	for i, g := range data.Directorates {
		r := 16 + i
		var amount any = g.Amount
		if g.Certificates == g.MissingAmount {
			amount = nil
		}
		row("Ringkasan", r, []any{strings.ReplaceAll(g.Code, "SNSU_", "SNSU "), g.Certificates, g.Customers, amount, g.MissingAmount, g.Requests}, "monthly-number")
		b.check(w.SetCellStyle("Ringkasan", fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), b.styles["monthly-label"]))
		b.check(w.SetCellStyle("Ringkasan", fmt.Sprintf("E%d", r), fmt.Sprintf("E%d", r), b.styles["monthly-money"]))
	}
	set("Ringkasan", "B21", fmt.Sprintf("Pelanggan gabungan %d: %d nama eksternal unik, dideduplikasi lintas direktorat.", data.Year, data.Customers))
	b.check(w.MergeCell("Ringkasan", "B21", "M21"))
	b.check(w.SetCellStyle("Ringkasan", "B21", "M21", b.styles["note"]))
	section(23, "F", "Sertifikat per bulan · "+strconv.Itoa(data.Year))
	row("Ringkasan", 24, []any{"Bulan " + strconv.Itoa(data.Year), "MRB", "TK", "Belum terpetakan", "Total"}, "monthly-header")
	months := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	for i, a := range data.Monthly {
		r := i + 25
		row("Ringkasan", r, []any{months[i], a.MRB, a.TK, a.Unmapped, a.Total}, "monthly-number")
		b.check(w.SetCellStyle("Ringkasan", fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), b.styles["monthly-label"]))
		if data.Cutoff != "" && strconv.Itoa(data.Year) == data.Cutoff[:4] && fmt.Sprintf("%02d", i+1) > data.Cutoff[5:7] {
			for _, col := range []string{"C", "D", "E", "F"} {
				set("Ringkasan", col+strconv.Itoa(r), nil)
			}
			continue
		}
		for j, code := range []string{"MRB", "TK", ""} {
			expression := fmt.Sprintf(`COUNTIFS(%s,">="&DATE(%d,%d,1),%s,"<"&DATE(%d,%d,1),%s,"%s")`, dateRange, data.Year, i+1, dateRange, data.Year, i+2, dirRange, code)
			formula("Ringkasan", fmt.Sprintf("%s%d", mrbColName(j+3), r), expression, float64([]int{a.MRB, a.TK, a.Unmapped}[j]))
		}
		formula("Ringkasan", fmt.Sprintf("F%d", r), fmt.Sprintf("SUM(C%d:E%d)", r, r), float64(a.Total))
	}
	for _, col := range []string{"B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M"} {
		b.check(w.SetColWidth("Ringkasan", col, col, 18))
	}
	b.check(w.SetColWidth("Ringkasan", "B", "B", 24))
	b.check(w.SetColWidth("Ringkasan", "D", "D", 25))
	b.check(w.SetColWidth("Ringkasan", "E", "E", 28))
	chart := func(anchor, title, category string, first, last int) {
		series := []excelize.ChartSeries{}
		for i := range []string{"MRB", "TK", "Belum terpetakan"} {
			if data.Scope == "SNSU MRB" && i != 0 || data.Scope == "SNSU TK" && i != 1 {
				continue
			}
			col := mrbColName(i + 3)
			series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'Ringkasan'!$%s$%d", col, first-1), Categories: fmt.Sprintf("'Ringkasan'!$B$%d:$B$%d", first, last), Values: fmt.Sprintf("'Ringkasan'!$%s$%d:$%s$%d", col, first, col, last), Fill: excelize.Fill{Color: []string{[]string{"056992", "DC5B41", "8299A8"}[i]}}})
		}
		b.check(w.AddChart("Ringkasan", anchor, &excelize.Chart{Type: excelize.Col, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: title}}}, Dimension: excelize.ChartDimension{Width: 680, Height: 280}, Legend: excelize.ChartLegend{Position: "bottom"}, XAxis: excelize.ChartAxis{Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: category}}}}, YAxis: excelize.ChartAxis{NumFmt: excelize.ChartNumFmt{CustomNumFmt: "#,##0"}, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: "Sertifikat"}}}}}))
	}
	chart("H5", "Sertifikat disahkan menurut tahun", "Tahun pengesahan", 6, 5+len(data.Annual))
	chart("H24", "Sertifikat per bulan · "+strconv.Itoa(data.Year), "Bulan", 25, 36)
	set("Alur Layanan", "B2", "ALUR LAYANAN SPARTA · "+data.Scope)
	b.check(w.MergeCell("Alur Layanan", "B2", "G2"))
	b.check(w.SetCellStyle("Alur Layanan", "B2", "G2", b.styles["title"]))
	set("Alur Layanan", "B3", "Permohonan berdasarkan tahun daftar/tahun sumber · acuan umur: "+data.QueueReference)
	b.check(w.MergeCell("Alur Layanan", "B3", "G3"))
	b.check(w.SetCellStyle("Alur Layanan", "B3", "G3", b.styles["note"]))
	row("Alur Layanan", 5, []any{"Tahun sumber", "Direktorat", "Jenis layanan", "Status analitik", "Permohonan"}, "monthly-header")
	type group struct {
		year              int
		dir, kind, status string
	}
	groups := map[group]int{}
	for _, p := range requests {
		dir := p.Directorate
		if dir == "" {
			dir = "Belum terpetakan"
		}
		status := requestStatusNames[p.AnalyticalStatus]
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
	for i, k := range keys {
		r := 6 + i
		var y any = k.year
		if k.year == 0 {
			y = "Tidak tercatat"
		}
		row("Alur Layanan", r, []any{y, k.dir, k.kind, k.status, groups[k]}, "monthly-number")
		b.check(w.SetCellStyle("Alur Layanan", fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), b.styles["monthly-year"]))
		if k.year == 0 {
			b.check(w.SetCellStyle("Alur Layanan", fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), b.styles["monthly-label"]))
		}
		b.check(w.SetCellStyle("Alur Layanan", fmt.Sprintf("C%d", r), fmt.Sprintf("E%d", r), b.styles["monthly-label"]))
	}
	b.check(w.SetColWidth("Alur Layanan", "B", "B", 22))
	b.check(w.SetColWidth("Alur Layanan", "C", "C", 24))
	b.check(w.SetColWidth("Alur Layanan", "D", "D", 24))
	b.check(w.SetColWidth("Alur Layanan", "E", "E", 39))
	b.check(w.SetColWidth("Alur Layanan", "F", "F", 18))
	stream, err := w.NewStreamWriter("Sumber Permohonan")
	if err != nil {
		return nil, err
	}
	headers := []any{"ID database", "Tabel sumber", "ID sumber", "Direktorat", "Laboratorium", "Jenis layanan", "No. Order", "Tanggal daftar", "Tahun sumber", "Status analitik", "Tanggal mulai pengukuran", "Tanggal selesai pengukuran", "Tanggal verifikasi"}
	cells := []any{}
	for _, value := range headers {
		cells = append(cells, excelize.Cell{StyleID: b.styles["header"], Value: value})
	}
	if err = stream.SetRow("A1", cells); err != nil {
		return nil, err
	}
	for i, p := range requests {
		values := []any{p.ID, p.SourceTable, p.SourceID, p.Directorate, explorationLabName(p.Field), serviceKindNames[p.Kind], p.Order, p.Registered, p.Year, requestStatusNames[p.AnalyticalStatus], p.Started, p.Finished, p.Verified}
		if err = stream.SetRow(fmt.Sprintf("A%d", i+2), values); err != nil {
			return nil, err
		}
	}
	if err = stream.Flush(); err != nil {
		return nil, err
	}
	b.check(w.SetColWidth("Sumber Permohonan", "A", "M", 24))
	for i, note := range append(data.Notes, "Rekap5/6 tidak ada pada template sumber; tidak ditebak atau dibuat ulang. Ringkasan dan Alur Layanan adalah tambahan dari database.", "Sumber Permohonan menyimpan satu baris per permohonan dengan ID pembentuk. Baris terhapus pada sumber tidak ikut dihitung.") {
		r := 30 + i
		set("Catatan", fmt.Sprintf("B%d", r), note)
		b.check(w.SetCellStyle("Catatan", fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), b.styles["note"]))
		b.check(w.SetRowHeight("Catatan", r, 42))
	}
	b.check(w.SetColWidth("Catatan", "B", "B", 125))
	b.check(w.SetRowHeight("Ringkasan", 21, 30))
	if b.err != nil {
		return nil, b.err
	}
	cached, err := cacheExecutiveFormulas(w, formulas)
	if err != nil {
		return nil, err
	}
	w = cached
	if err = w.MoveSheet("Ringkasan", "Olahan"); err != nil {
		return nil, err
	}
	w.SetActiveSheet(0)
	final, err := cacheReportCharts(w)
	if err != nil {
		return nil, err
	}
	success = true
	return final, nil
}

func (api *spartaAPI) executiveExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	year, err := executiveYear(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "Tahun tidak valid"})
		return
	}
	select {
	case reportExportLimit <- struct{}{}:
		defer func() { <-reportExportLimit }()
	default:
		w.Header().Set("Retry-After", "5")
		writeJSON(w, 429, map[string]string{"error": "Ekspor sedang disiapkan. Coba lagi sesaat."})
		return
	}
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(90 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeJSON(w, 503, map[string]string{"error": "Ekspor belum dapat disiapkan"})
		return
	}
	items, err := api.fetchReportCertificates(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber sertifikat belum tersedia"})
		return
	}
	requests, reference, err := api.fetchServiceRequests(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber permohonan belum tersedia"})
		return
	}
	data := aggregateExecutive(items, requests, year, directorateScope(r.Context()), reference)
	file, err := executiveWorkbook(items, requests, data)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Rekap belum dapat disiapkan"})
		return
	}
	buffer, err := file.WriteToBuffer()
	file.Close()
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Rekap belum dapat disiapkan"})
		return
	}
	scope := strings.TrimPrefix(directorateScope(r.Context()), "SNSU_")
	if scope == "" {
		scope = "Deputi-SNSU"
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="Rekap-%s-%d.xlsx"`, scope, year))
	w.Header().Set("X-Export-Rows", strconv.Itoa(len(items)))
	w.Write(buffer.Bytes())
}
