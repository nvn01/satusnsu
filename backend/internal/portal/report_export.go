package portal

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Only scrubbed formatting, public report labels and trusted template formulas
// are embedded. No original records, images, pivot caches or result caches.
//
//go:embed templates/*.xlsx templates/*.json.gz
var reportFormats embed.FS

type reportSheet struct {
	Name  string       `json:"name"`
	Cells []reportCell `json:"cells"`
	Rows  int          `json:"rows"`
	Cols  int          `json:"cols"`
}
type reportFormat struct {
	Source string        `json:"source"`
	Sheets []reportSheet `json:"sheets"`
}
type reportCertificate struct {
	Fact        map[string]any `json:"fact"`
	Source      map[string]any `json:"source"`
	Directorate string         `json:"directorate,omitempty"`
}

func (api *spartaAPI) fetchReportCertificates(ctx context.Context) ([]reportCertificate, error) {
	rows, err := api.db.Query(ctx, `SELECT jsonb_build_object('fact',to_jsonb(f),'source',r.data_mentah,
		'directorate',`+certificateDirectorateSQL("f")+`)
		FROM fakta_sertifikat f JOIN baris_impor r ON r.id=f.baris_impor_id
		WHERE `+certificateScopeSQL("f", 1)+`
		ORDER BY f.nomor_sertifikat`, directorateScope(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []reportCertificate{}
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		var item reportCertificate
		if err = json.Unmarshal(raw, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func loadReportFormat(kind string) (reportFormat, map[string]map[string]*reportCell, []byte, error) {
	var format reportFormat
	zipped, err := reportFormats.ReadFile("templates/" + kind + ".json.gz")
	if err != nil {
		return format, nil, nil, err
	}
	g, err := gzip.NewReader(bytes.NewReader(zipped))
	if err != nil {
		return format, nil, nil, err
	}
	defer g.Close()
	if err = json.NewDecoder(g).Decode(&format); err != nil {
		return format, nil, nil, err
	}
	book := map[string]map[string]*reportCell{}
	for _, sheet := range format.Sheets {
		book[sheet.Name] = map[string]*reportCell{}
		for _, c := range sheet.Cells {
			cell := c
			book[sheet.Name][cell.Cell] = &cell
		}
	}
	data, err := reportFormats.ReadFile("templates/" + kind + ".xlsx")
	return format, book, data, err
}
func setReportCell(book map[string]map[string]*reportCell, sheet, cell string, value any, formula string) {
	if book[sheet] == nil {
		book[sheet] = map[string]*reportCell{}
	}
	c := book[sheet][cell]
	if c == nil {
		c = &reportCell{Cell: cell}
		book[sheet][cell] = c
		// Repeated table bodies retain the original first data row's typography,
		// borders and number format even when the database exceeds template length.
		if parts := mrbCellRE.FindStringSubmatch(cell); parts != nil {
			if style := book[sheet][parts[1]+"5"]; style != nil {
				c.Style = style.Style
			}
		}
	}
	c.Value, c.Formula = value, strings.TrimPrefix(formula, "=")
}
func reportDate(value any) any {
	s := textValue(value)
	if len(s) >= 10 {
		if date, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return float64(date.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
		}
	}
	return nil
}
func reportAmount(value any) any {
	if n := mrbNumeric(value); n != nil {
		return *n
	}
	return nil
}

func populateReportCertificates(book map[string]map[string]*reportCell, items []reportCertificate) {
	// Remove every old row style beyond the header; only the database supplies
	// the detail body. Keep first-body style ids before rebuilding it.
	styles := map[string]int{}
	for col := 1; col <= 49; col++ {
		name := mrbColName(col)
		if c := book["Olahan"][name+"2"]; c != nil {
			styles[name] = c.Style
		}
	}
	for cell := range book["Olahan"] {
		parts := mrbCellRE.FindStringSubmatch(cell)
		if parts[2] != "1" {
			delete(book["Olahan"], cell)
		}
	}
	codes := map[string]string{"massa": "M", "panjang": "L", "akustik": "AV", "radiasipengion": "IR", "biologi": "B", "pr": "PR", "kelistrikan": "E", "waktu&frekuensi": "TF", "suhu": "T", "metkim": "C"}
	for i, item := range items {
		f := item.Fact
		date := reportDate(f["tanggal_pengesahan"])
		month, quarter := any(nil), any(nil)
		if s := textValue(f["tanggal_pengesahan"]); len(s) >= 10 {
			if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
				month = int(t.Month())
				quarter = fmt.Sprintf("TW%d", (int(t.Month())-1)/3+1)
			}
		}
		director := strings.TrimPrefix(reportCertificateDirectorate(item), "SNSU_")
		amount := reportAmount(f["harga_tagihan_rupiah"])
		values := []any{codes[textValue(f["bidang_pengukuran"])], f["kode_relasi_pelanggan"], f["nomor_registrasi"], f["nomor_pesanan"], f["nama_pemilik"], f["alamat_pemilik"], f["kode_lab_kalibrasi"], f["bidang_pengukuran"], reportDate(f["tanggal_terima_upk"]), date, f["nomor_sertifikat"], reportAmount(f["harga_estimasi_rupiah"]), amount, amount, amount, amount, f["kode_kategori_pemilik"], f["nama_instansi_pemerintah"], f["singkatan_instansi_pemerintah"], f["kota_pemilik"], month, quarter, director}
		for j, value := range values {
			col := mrbColName(j + 1)
			cell := col + strconv.Itoa(i+2)
			setReportCell(book, "Olahan", cell, value, "")
			book["Olahan"][cell].Style = styles[col]
		}
	}
	last := max(2, len(items)+1)
	bound := regexp.MustCompile(`(Olahan!\$[A-Z]+\$2:\$[A-Z]+\$)[0-9]+`)
	for _, cells := range book {
		for _, c := range cells {
			if c.Formula == "" {
				continue
			}
			c.Formula = bound.ReplaceAllString(c.Formula, "${1}"+strconv.Itoa(last))
			// Correct the known Rekap2 boundary gap and source spelling for metkim.
			c.Formula = strings.ReplaceAll(c.Formula, ">5000001", ">5000000")
			c.Formula = strings.ReplaceAll(c.Formula, `"kimia"`, `"metkim"`)
			// A directorate-scoped report retains the original comparison blocks.
			// Ratios for an empty cohort have no denominator and stay blank.
			if strings.Contains(c.Formula, "/") && !strings.HasPrefix(c.Formula, "IFERROR(") {
				c.Formula = `IFERROR(` + c.Formula + `,"")`
			}
			// FILTER's old empty-string fallback counted an absent customer as one.
			// An empty filter now yields zero, both in the cache and on Excel recalculation.
			if strings.Contains(c.Formula, "FILTER(") {
				c.Formula = strings.ReplaceAll(c.Formula, `,"")))`, `)))`)
				c.Formula = strings.ReplaceAll(c.Formula, `,""))))`, `))))`)
				c.Formula = "IFERROR(" + c.Formula + ",0)"
			}
		}
	}
	populateReportCustomers(book, items, last)
	notes := []string{"Basis data: seluruh fakta_sertifikat pada saat unduh; tabel rekap E menghitung pelanggan eksternal, Olahan memuat semua jenis pelanggan.", fmt.Sprintf("%d sertifikat unik. Sel kosong tetap kosong; kategori pelanggan atau tagihan yang belum tercatat tidak ditebak.", len(items)), "Format mengikuti 2020_sd_2026_Analisis_rekap_Sertifikat_Jul31_min.xlsx. Angka dan nama pelanggan dihitung ulang dari database; bukan cutoff 31 Juli.", "PNBP pada judul acuan merupakan harga tagihan indikatif; bukan bukti penerimaan kas.", "LK KAN: daftar akreditasi dari acuan tidak tersimpan pada sumber database yang diaudit. Isi daftar dikosongkan; header/format dipertahankan.", "Rekap4 memuat semua nama pelanggan database; urutan dihitung ulang menurut tagihan 2026, lalu tahun sebelumnya. Data 2020 tetap tersedia di Olahan.", "Daftar pelanggan: E saja pada Rekap4 dan statistik eksternal; sertifikat IL, AL atau tanpa kategori tetap tersedia di Olahan dan Sumber Database.", "Diperbaiki: batas >5.000.001 menjadi >5.000.000, label kimia menjadi metkim, serta hitungan pelanggan kosong menjadi nol."}
	for i, note := range notes {
		setReportCell(book, "Catatan", "A"+strconv.Itoa(i+1), note, "")
	}
	setReportCell(book, "LK KAN", "A2", "Belum tersedia pada database yang diaudit", "")
}

func populateReportCustomers(book map[string]map[string]*reportCell, items []reportCertificate, last int) {
	// The original five side-by-side tables and the sorted comparison are kept.
	// Body names are generated afresh; there is no fixed 755-customer ceiling.
	style := map[int]int{}
	for c := 1; c <= 94; c++ {
		if v := book["Rekap4"][mrbColName(c)+"5"]; v != nil {
			style[c] = v.Style
		}
	}
	for cell := range book["Rekap4"] {
		p := mrbCellRE.FindStringSubmatch(cell)
		r, _ := strconv.Atoi(p[2])
		if r >= 5 {
			delete(book["Rekap4"], cell)
		}
	}
	type customer struct {
		name    string
		counts  [6]int
		amounts [6]float64
	}
	for _, block := range []struct {
		column          int
		field, director string
	}{{2, "", ""}, {18, "", "MRB"}, {34, "", "TK"}, {50, "suhu", ""}, {66, "", ""}} {
		groups := map[string]*customer{}
		for _, item := range items {
			f := item.Fact
			if textValue(f["kode_relasi_pelanggan"]) != "E" || block.field != "" && textValue(f["bidang_pengukuran"]) != block.field || block.director != "" && strings.TrimPrefix(reportCertificateDirectorate(item), "SNSU_") != block.director {
				continue
			}
			name := strings.TrimSpace(textValue(f["nama_pemilik"]))
			if name == "" {
				continue
			}
			key := strings.ToLower(name)
			g := groups[key]
			if g == nil {
				g = &customer{name: name}
				groups[key] = g
			}
			certificate := textValue(f["nomor_sertifikat"])
			year := 0
			if len(certificate) >= 4 {
				y, err := strconv.Atoi(certificate[2:4])
				if err == nil {
					year = 2000 + y
				}
			}
			if year >= 2021 && year <= 2026 {
				index := year - 2021
				g.counts[index]++
				if n := mrbNumeric(f["harga_tagihan_rupiah"]); n != nil {
					g.amounts[index] += *n
				}
			}
		}
		list := []*customer{}
		for _, g := range groups {
			list = append(list, g)
		}
		sort.Slice(list, func(i, j int) bool {
			for y := 5; y >= 0; y-- {
				if list[i].amounts[y] != list[j].amounts[y] {
					return list[i].amounts[y] > list[j].amounts[y]
				}
			}
			return strings.ToLower(list[i].name) < strings.ToLower(list[j].name)
		})
		for i, g := range list {
			row := i + 5
			col := block.column
			setReportCell(book, "Rekap4", mrbColName(col)+strconv.Itoa(row), i+1, "")
			setReportCell(book, "Rekap4", mrbColName(col+1)+strconv.Itoa(row), g.name, "")
			for y := 0; y < 6; y++ {
				criteria := fmt.Sprintf(`Olahan!$K$2:$K$%d,"S.%d*",Olahan!$B$2:$B$%d,"E",Olahan!$E$2:$E$%d,$%s%d`, last, y+21, last, last, mrbColName(col+1), row)
				if block.field != "" {
					criteria += fmt.Sprintf(`,Olahan!$H$2:$H$%d,"%s"`, last, block.field)
				}
				if block.director != "" {
					criteria += fmt.Sprintf(`,Olahan!$W$2:$W$%d,"%s"`, last, block.director)
				}
				setReportCell(book, "Rekap4", mrbColName(col+2+y)+strconv.Itoa(row), nil, "COUNTIFS("+criteria+")")
				setReportCell(book, "Rekap4", mrbColName(col+8+y)+strconv.Itoa(row), nil, fmt.Sprintf("SUMIFS(Olahan!$O$2:$O$%d,%s)", last, criteria))
			}
			for c := col; c < col+14; c++ {
				book["Rekap4"][mrbColName(c)+strconv.Itoa(row)].Style = style[c]
			}
			// Original SORT comparison: same complete SNSU list, ordered afresh.
			if block.column == 66 {
				setReportCell(book, "Rekap4", "CD"+strconv.Itoa(row), g.name, "")
				for y := 0; y < 6; y++ {
					setReportCell(book, "Rekap4", mrbColName(83+y)+strconv.Itoa(row), g.counts[y], "")
					setReportCell(book, "Rekap4", mrbColName(89+y)+strconv.Itoa(row), g.amounts[y], "")
				}
			}
		}
	}
}

func populateReportMRB(book map[string]map[string]*reportCell, source mrbBook, data mrbPerformanceData) {
	for sheet, rows := range source {
		for row, entry := range rows {
			for col, value := range entry.Cells {
				cell := col + strconv.Itoa(row)
				formula := ""
				if s, ok := value.(string); ok && strings.HasPrefix(s, "=") {
					formula = s
					value = nil
				}
				setReportCell(book, sheet, cell, value, formula)
			}
		}
	}
	// The detail rows, not the stale hand-entered summary, form education totals.
	for _, col := range []string{"D", "E", "F", "G"} {
		setReportCell(book, "SDM", col+"11", nil, "SUM("+col+"5:"+col+"10)")
		setReportCell(book, "SDM", col+"12", nil, col+"11/SUM($D$11:$G$11)")
	}
	// Averaging unlike IKU quantities is not a meaningful aggregate.
	setReportCell(book, mrbIKUSheet, "F65", nil, "")
	for _, plot := range data.Charts {
		if plot.ID == "certificates" {
			for j, s := range plot.Series {
				row := 5 + j
				for k, year := range plot.Categories {
					col := 5 + k
					setReportCell(book, "Sertifikat", mrbColName(col)+"4", year, "")
					var value any
					if k < len(s.Values) && s.Values[k] != nil {
						value = *s.Values[k]
					}
					setReportCell(book, "Sertifikat", mrbColName(col)+strconv.Itoa(row), value, "")
				}
			}
		}
	}
	// Empty/image-only source sheets stay explicit; no invented zero observations.
	for _, name := range []string{"QMS compliance", "Financial", "Peer Review", "List UP", "TAT", "Backlog rate", "SKM", "Cert accuracy", "Grand Design Pengadaan Alat"} {
		if len(source[name]) == 0 {
			setReportCell(book, name, "A1", "Belum tersedia pada database yang diaudit", "")
		}
	}
	setReportCell(book, "Regulasi", "A112", "Gambar dokumen acuan belum tersimpan di database; tidak disalin sebagai data terkini.", "")
	setReportCell(book, mrbIKUSheet, "A67", "Gambar Renstra/IKU acuan belum tersimpan di database. Tabel teks dan angka di atas berasal dari baris_impor.", "")
}

var reportSheetDataRE = regexp.MustCompile(`(?s)<sheetData(?:\s[^>]*)?>.*?</sheetData>|<sheetData\s*/>`)
var reportDimensionRE = regexp.MustCompile(`<dimension\b[^>]*/>`)
var reportRowRE = regexp.MustCompile(`<row\b([^>]*)>`)
var reportRowNumberRE = regexp.MustCompile(`\br="([0-9]+)"`)
var reportChartRefRE = regexp.MustCompile(`(?s)<c:(numRef|strRef|multiLvlStrRef)>(.*?)</c:(?:numRef|strRef|multiLvlStrRef)>`)
var reportChartFormulaRE = regexp.MustCompile(`(?s)<c:f>(.*?)</c:f>`)

func reportEscape(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func renderReportSheet(original []byte, sheet string, cells map[string]*reportCell, evaluator *reportEvaluator) ([]byte, error) {
	attributes := map[int]string{}
	for _, match := range reportRowRE.FindAllSubmatch(original, -1) {
		r := reportRowNumberRE.FindSubmatch(match[1])
		if r != nil {
			row, _ := strconv.Atoi(string(r[1]))
			attributes[row] = string(match[1])
		}
	}
	var out strings.Builder
	out.WriteString("<sheetData>")
	current := 0
	maxCol, maxRow := 1, 1
	for _, c := range reportSortedCells(cells) {
		if c.Value == nil && c.Formula == "" && c.Style == 0 {
			continue
		}
		parts := mrbCellRE.FindStringSubmatch(c.Cell)
		row, _ := strconv.Atoi(parts[2])
		col := mrbCol(parts[1])
		maxRow = max(maxRow, row)
		maxCol = max(maxCol, col)
		if row != current {
			if current != 0 {
				out.WriteString("</row>")
			}
			attrs := attributes[row]
			if attrs == "" {
				attrs = fmt.Sprintf(` r="%d"`, row)
			}
			out.WriteString("<row" + attrs + ">")
			current = row
		}
		v := reportScalar(c.Value)
		formula := c.Formula
		if c.Formula != "" {
			var err error
			v, err = evaluator.cell(sheet, c.Cell)
			if err != nil {
				if !evaluator.tolerateInvalid {
					return nil, err
				}
				evaluator.invalid[sheet+"!"+c.Cell] = err.Error()
				v = reportScalar(nil)
				formula = ""
			}
		}
		fmt.Fprintf(&out, `<c r="%s" s="%d"`, c.Cell, c.Style)
		if formula != "" {
			if v.kind == 's' {
				out.WriteString(` t="str"`)
			}
			out.WriteString("><f>" + reportEscape(formula) + "</f>")
			if v.kind != 'b' {
				out.WriteString("<v>" + reportEscape(v.str()) + "</v>")
			}
		}
		if formula == "" {
			switch v.kind {
			case 's':
				out.WriteString(` t="inlineStr"><is><t xml:space="preserve">` + reportEscape(v.text) + "</t></is>")
			case 'n':
				out.WriteString("><v>" + v.str() + "</v>")
			default:
				out.WriteByte('>')
			}
		}
		out.WriteString("</c>")
	}
	if current != 0 {
		out.WriteString("</row>")
	}
	out.WriteString("</sheetData>")
	result := reportSheetDataRE.ReplaceAllFunc(original, func([]byte) []byte { return []byte(out.String()) })
	result = reportDimensionRE.ReplaceAll(result, []byte(fmt.Sprintf(`<dimension ref="A1:%s%d"/>`, mrbColName(maxCol), maxRow)))
	return result, nil
}
func refreshReportChart(original []byte, evaluator *reportEvaluator) ([]byte, error) {
	var first error
	result := reportChartRefRE.ReplaceAllFunc(original, func(part []byte) []byte {
		match := reportChartRefRE.FindSubmatch(part)
		f := reportChartFormulaRE.FindSubmatch(match[2])
		if f == nil {
			return part
		}
		var ref struct {
			Text string `xml:",chardata"`
		}
		if err := xml.Unmarshal(f[0], &ref); err != nil {
			first = err
			return part
		}
		value, err := evaluator.rangeValue("", ref.Text)
		if err != nil {
			first = err
			return part
		}
		items := value.list()
		kind := string(match[1])
		if kind == "multiLvlStrRef" {
			kind = "strRef"
		}
		var out strings.Builder
		out.WriteString("<c:" + kind + "><c:f>" + reportEscape(ref.Text) + "</c:f>")
		cache := "strCache"
		if kind == "numRef" {
			cache = "numCache"
		}
		out.WriteString("<c:" + cache + ">")
		if kind == "numRef" {
			out.WriteString("<c:formatCode>General</c:formatCode>")
		}
		fmt.Fprintf(&out, `<c:ptCount val="%d"/>`, len(items))
		for i, v := range items {
			if v.kind == 'b' {
				continue
			}
			fmt.Fprintf(&out, `<c:pt idx="%d"><c:v>%s</c:v></c:pt>`, i, reportEscape(v.str()))
		}
		out.WriteString("</c:" + cache + "></c:" + kind + ">")
		return []byte(out.String())
	})
	return result, first
}
func formattedReport(kind string, source mrbBook, data mrbPerformanceData, items []reportCertificate) (*excelize.File, error) {
	if kind == "mrb" {
		return standardMRBReport(source, data, items)
	}
	format, book, template, err := loadReportFormat(kind)
	if err != nil {
		return nil, err
	}
	if kind == "certificates" {
		populateReportCertificates(book, items)
	} else {
		populateReportMRB(book, source, data)
	}
	evaluator := newReportEvaluator(book)
	evaluator.tolerateInvalid = kind == "mrb"
	z, err := zip.NewReader(bytes.NewReader(template), int64(len(template)))
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	paths := map[string]string{}
	for i, s := range format.Sheets {
		paths[fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1)] = s.Name
	}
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
		if name, ok := paths[entry.Name]; ok {
			content, err = renderReportSheet(content, name, book[name], evaluator)
		} else if regexp.MustCompile(`^xl/charts/chart[0-9]+\.xml$`).MatchString(entry.Name) {
			content, err = refreshReportChart(content, evaluator)
		}
		if err != nil {
			return nil, err
		}
		part, err := writer.Create(entry.Name)
		if err != nil {
			return nil, err
		}
		if _, err = part.Write(content); err != nil {
			return nil, err
		}
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	w, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
	if err != nil {
		return nil, err
	}
	// A full source-data tab retains additional database columns which do not
	// exist in the reference's Olahan layout, plus row identities for follow-up.
	if err = addReportDatabaseSheet(w, items); err != nil {
		w.Close()
		return nil, err
	}
	if kind == "mrb" {
		if err = addReportMRBDashboard(w, data); err != nil {
			w.Close()
			return nil, err
		}
		if err = addReportSourceRows(w, source, evaluator.invalid); err != nil {
			w.Close()
			return nil, err
		}
	}
	for _, sheet := range w.GetSheetList() {
		if err = w.SetPanes(sheet, &excelize.Panes{}); err != nil {
			w.Close()
			return nil, err
		}
	}
	return cacheReportCharts(w)
}

// Excelize adds fresh charts after the source tables are rendered. Cache every
// final chart, including those new charts, so viewers display database numbers
// immediately without depending on Excel recalculating the file.
func cacheReportCharts(w *excelize.File) (*excelize.File, error) {
	defer w.Close()
	buffer, err := w.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	cached, err := cacheReportArchive(buffer.Bytes(), nil, func(sheet, cell string) (string, error) {
		return w.GetCellValue(sheet, cell, excelize.Options{RawCellValue: true})
	})
	if err != nil {
		return nil, err
	}
	return excelize.OpenReader(bytes.NewReader(cached))
}

// Patch formula and chart caches in one pass. Source appendices are already
// compressed: copy those ZIP entries directly instead of expanding and
// recompressing every database row for each cache pass.
func cacheReportArchive(data []byte, formulas map[string]map[string]tableFormulaCache, value func(string, string) (string, error)) ([]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	refRE := regexp.MustCompile(`(?s)<(c:)?(numRef|strRef|multiLvlStrRef)>(.*?)</(?:c:)?(?:numRef|strRef|multiLvlStrRef)>`)
	fRE := regexp.MustCompile(`(?s)<(?:c:)?f>(.*?)</(?:c:)?f>`)
	chartRE := regexp.MustCompile(`^xl/charts/chart[0-9]+\.xml$`)
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, entry := range z.File {
		cells, formulaSheet := formulas[entry.Name]
		isChart := chartRE.MatchString(entry.Name)
		if !formulaSheet && !isChart {
			if err := writer.Copy(entry); err != nil {
				return nil, err
			}
			continue
		}
		r, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, err
		}
		if formulaSheet {
			content, err = cacheTableFormulaXML(content, cells)
			if err != nil {
				return nil, err
			}
		}
		if isChart {
			var failure error
			content = refRE.ReplaceAllFunc(content, func(part []byte) []byte {
				m := refRE.FindSubmatch(part)
				f := fRE.FindSubmatch(m[3])
				if f == nil {
					return part
				}
				var text struct {
					Text string `xml:",chardata"`
				}
				if err := xml.Unmarshal(f[0], &text); err != nil {
					failure = err
					return part
				}
				sheet, cells := reportReference("", text.Text)
				refs := strings.Split(cells, ":")
				a, b := mrbCellRE.FindStringSubmatch(refs[0]), mrbCellRE.FindStringSubmatch(refs[len(refs)-1])
				if a == nil || b == nil {
					failure = fmt.Errorf("invalid final chart reference")
					return part
				}
				r1, _ := strconv.Atoi(a[2])
				r2, _ := strconv.Atoi(b[2])
				c1, c2 := mrbCol(a[1]), mrbCol(b[1])
				if (r2-r1+1)*(c2-c1+1) > 200000 {
					failure = fmt.Errorf("chart range too large")
					return part
				}
				prefix, kind := string(m[1]), string(m[2])
				if kind == "multiLvlStrRef" {
					kind = "strRef"
				}
				cache := "strCache"
				if kind == "numRef" {
					cache = "numCache"
				}
				var out strings.Builder
				out.WriteString("<" + prefix + kind + "><" + prefix + "f>" + reportEscape(text.Text) + "</" + prefix + "f><" + prefix + cache + ">")
				if kind == "numRef" {
					out.WriteString("<" + prefix + "formatCode>General</" + prefix + "formatCode>")
				}
				fmt.Fprintf(&out, `<%sptCount val="%d"/>`, prefix, (r2-r1+1)*(c2-c1+1))
				i := 0
				for row := r1; row <= r2; row++ {
					for col := c1; col <= c2; col++ {
						point, err := value(sheet, mrbColName(col)+strconv.Itoa(row))
						if err != nil {
							failure = err
							return part
						}
						if point != "" {
							fmt.Fprintf(&out, `<%spt idx="%d"><%sv>%s</%sv></%spt>`, prefix, i, prefix, reportEscape(point), prefix, prefix)
						}
						i++
					}
				}
				out.WriteString("</" + prefix + cache + "></" + prefix + kind + ">")
				return []byte(out.String())
			})
			if failure != nil {
				return nil, failure
			}
		}
		header := entry.FileHeader
		part, err := writer.CreateHeader(&header)
		if err != nil {
			return nil, err
		}
		if _, err = part.Write(content); err != nil {
			return nil, err
		}
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func addReportDatabaseSheet(w *excelize.File, items []reportCertificate) error {
	name := "Sumber Database"
	if _, err := w.NewSheet(name); err != nil {
		return err
	}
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
	stream, err := w.NewStreamWriter(name)
	if err != nil {
		return err
	}
	headers := make([]any, len(columns))
	for i, k := range columns {
		headers[i] = k
	}
	if err = stream.SetRow("A1", headers); err != nil {
		return err
	}
	for row, item := range items {
		values := make([]any, len(columns))
		for i, col := range columns {
			if strings.HasPrefix(col, "DB · ") {
				values[i] = item.Fact[strings.TrimPrefix(col, "DB · ")]
			} else {
				values[i] = item.Source[strings.TrimPrefix(col, "Sumber · ")]
			}
			if values[i] != nil {
				switch values[i].(type) {
				case string, float64, int, bool:
				default:
					raw, _ := json.Marshal(values[i])
					values[i] = string(raw)
				}
			}
		}
		if err = stream.SetRow(fmt.Sprintf("A%d", row+2), values); err != nil {
			return err
		}
	}
	return stream.Flush()
}
func addReportMRBDashboard(w *excelize.File, data mrbPerformanceData) error {
	// Keep the reference's Dashboard shapes and section headers. Actual charts
	// replace its screenshots; remaining indicators live in a complete chart tab.
	if _, err := w.NewSheet("Grafik Database"); err != nil {
		return err
	}
	row := 1
	for i, p := range data.Charts {
		start := row + 2
		end := start + len(p.Categories) - 1
		if end < start {
			continue
		}
		if err := w.SetCellValue("Grafik Database", fmt.Sprintf("A%d", row), p.Title); err != nil {
			return err
		}
		for j, s := range p.Series {
			if err := w.SetCellValue("Grafik Database", fmt.Sprintf("%s%d", mrbColName(j+2), row+1), s.Label); err != nil {
				return err
			}
		}
		for j, cat := range p.Categories {
			if err := w.SetCellValue("Grafik Database", fmt.Sprintf("A%d", start+j), cat); err != nil {
				return err
			}
			for k, s := range p.Series {
				if s.Values[j] != nil {
					if err := w.SetCellValue("Grafik Database", fmt.Sprintf("%s%d", mrbColName(k+2), start+j), *s.Values[j]); err != nil {
						return err
					}
				}
			}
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
		series := []excelize.ChartSeries{}
		for j, s := range p.Series {
			col := mrbColName(j + 2)
			series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'Grafik Database'!$%s$%d", col, row+1), Categories: fmt.Sprintf("'Grafik Database'!$A$%d:$A$%d", start, end), Values: fmt.Sprintf("'Grafik Database'!$%s$%d:$%s$%d", col, start, col, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{s.Color}}})
		}
		if p.Type != "heatmap" {
			chart := excelize.Chart{Type: kind, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: p.Title}}}, Legend: excelize.ChartLegend{Position: "bottom"}, Dimension: excelize.ChartDimension{Width: 650, Height: 370}}
			if err := w.AddChart("Grafik Database", fmt.Sprintf("I%d", row), &chart); err != nil {
				return err
			}
			if i < 4 {
				chart.Dimension = excelize.ChartDimension{Width: 312, Height: 199}
				anchors := map[string]string{"personnel": "F7", "gender": "K7", "education": "P7", "positions": "U7"}
				offsets := map[string][2]int{"personnel": {17, 5}, "gender": {18, 4}, "education": {29, 6}, "positions": {7, 7}}
				chart.Format = excelize.GraphicOptions{OffsetX: offsets[p.ID][0], OffsetY: offsets[p.ID][1]}
				if anchor := anchors[p.ID]; anchor != "" {
					if err := w.AddChart("DASHBOARD N", anchor, &chart); err != nil {
						return err
					}
				}
			}
		}
		row = max(end+3, row+22)
	}
	if _, err := w.NewSheet("Catatan Database"); err != nil {
		return err
	}
	notes := []string{"Format: REKAP CAPAIAN SNSU MRB_awal.xlsx; semua tabel sumber yang tersedia di database dimuat.", "Sertifikat: M/L/AV/IR 2021–2025 dihitung dari snapshot SQL SPARTA, Biologi dari rekap tambahan yang tersimpan di database.", "SDM: total pendidikan dihitung ulang dari rincian D5:G10 (40); ringkasan manual lama (42) tidak dipakai.", "Gambar, dokumen tempelan dan daftar yang belum tersimpan di database tidak dimasukkan sebagai data terkini.", "Sumber Database: seluruh fakta sertifikat beserta asal baris; angka harga tagihan bukan bukti penerimaan kas."}
	for i, n := range notes {
		if err := w.SetCellValue("Catatan Database", fmt.Sprintf("A%d", i+1), n); err != nil {
			return err
		}
	}
	return w.SetColWidth("Catatan Database", "A", "A", 120)
}

func addReportSourceRows(w *excelize.File, source mrbBook, invalid map[string]string) error {
	if _, err := w.NewSheet("Baris Rekap MRB"); err != nil {
		return err
	}
	cols := []any{"Sheet", "Baris", "ID Database", "Kolom", "Isi Database"}
	if err := w.SetSheetRow("Baris Rekap MRB", "A1", &cols); err != nil {
		return err
	}
	names := []string{}
	for name := range source {
		names = append(names, name)
	}
	sort.Strings(names)
	row := 2
	for _, name := range names {
		numbers := []int{}
		for r := range source[name] {
			numbers = append(numbers, r)
		}
		sort.Ints(numbers)
		for _, r := range numbers {
			entry := source[name][r]
			columns := []string{}
			for col := range entry.Cells {
				columns = append(columns, col)
			}
			sort.Strings(columns)
			for _, col := range columns {
				values := []any{name, r, entry.ID, col, textValue(entry.Cells[col])}
				if err := w.SetSheetRow("Baris Rekap MRB", fmt.Sprintf("A%d", row), &values); err != nil {
					return err
				}
				row++
			}
		}
	}
	keys := []string{}
	for key := range invalid {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if err := w.SetCellValue("Catatan Database", "A8", "Ringkasan IKU F65 dikosongkan: rata-rata satuan indikator berbeda tidak bermakna."); err != nil {
		return err
	}
	for i, key := range keys {
		if err := w.SetCellValue("Catatan Database", fmt.Sprintf("A%d", i+9), "Rumus sumber tidak valid; hasil dikosongkan: "+key+". Rumus asli tetap tersedia pada Baris Rekap MRB."); err != nil {
			return err
		}
	}
	return w.SetColWidth("Baris Rekap MRB", "E", "E", 90)
}
