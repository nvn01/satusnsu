package akip

import (
	"archive/zip"
	"bytes"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

var months = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
var yearToken = regexp.MustCompile(`\b(20[0-9]{2})\b`)

type Template struct {
	Sheet       string `json:"sheet"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
}

func templates() []Template {
	out := []Template{{"AKIP", "EXCHANGE", "Tabel pertukaran AKIP dengan header kind,scope,year,period,code,title,unit,target,reportedValue,value,definition,basis,sourceCutoff,sourceReference,notes,targetText,reportedTextValue,textValue"}, {"DAFTAR ISIAN", "REFERENCE", "Pemilik pengisian; bukan fakta capaian"}, {"PK", "INDICATOR", "Enam indikator direktorat, lima indikator deputi"}, {"RO_MRB", "RO_ACTIVITY", "Kegiatan RO MRB per lab/bulan"}, {"RO_TK", "RO_ACTIVITY", "Kegiatan RO TK per lab/bulan"}, {"Rekap Realisasi RO_TK", "RO_FINANCE", "Tahap anggaran RO TK"}, {"Rekap Realisasi RO_MRB", "RO_FINANCE", "Tahap anggaran RO MRB"}, {"Layanan Kalibrasi", "REFERENCE", "Kerangka rekap; sumber detail dari sheet bulanan"}, {"IKU 1", "NEW_SERVICE", "Ketersediaan layanan dan bukti"}, {"IKU 2", "CMC_REPORTED", "Pengajuan berbeda dari pengakuan CMC"}, {"IKU 3", "REFERENCE", "Rekap ketepatan waktu; rumus sumber ditinjau"}, {"IKU 4", "SERVICE_RECONCILIATION", "Rekonsiliasi layanan manual Kimia/Biologi"}, {"IKU 5", "RISK", "Tindakan penanganan risiko"}, {"IKU 6", "RO_FINANCE", "Perkembangan anggaran per bulan"}}
	for _, t := range []Template{{"Narsum _Capaian di Luar PK_MRB", "NARASUMBER", "Keterlibatan orang/peran/kegiatan"}, {"Narsum_Capaian di Luar PK_TK", "NARASUMBER", "Keterlibatan orang/peran/kegiatan"}, {"PNBP Kimia", "REVENUE", "Order/tagihan/pembayaran yang memerlukan rekonsiliasi"}, {"PNBP Biologi", "REVENUE", "Transaksi jika tersedia; header kosong bukan nol"}, {"Kegiatan MRB", "EVENT", "Agenda dan realisasi yang dilaporkan"}, {"Kegiatan TK", "EVENT", "Agenda dan realisasi yang dilaporkan"}, {"KIPP", "EVENT", "Arsip inovasi; tahun sumber dipertahankan"}} {
		out = append(out, t)
	}
	for _, entry := range []struct{ p, k string }{{"Kerja sama", "COOPERATION"}, {"ILC", "ILC"}, {"Rekal", "RECALIBRATION"}, {"KTI", "PUBLICATION"}, {"Panduan", "GUIDE"}, {"Pengembangan", "DEVELOPMENT"}, {"OI", "INTERNATIONAL"}, {"Peer Review", "PEER_REVIEW"}} {
		for _, scope := range []string{"MRB", "TK"} {
			out = append(out, Template{entry.p + "_" + scope, entry.k, "Rekaman terlapor, bukan pengesahan otomatis"})
		}
	}
	for _, m := range months {
		out = append(out, Template{m, "SERVICE_RECONCILIATION", "Detail layanan sumber; cocokkan ke fakta yang ada, jangan membuat ID SPARTA baru"})
	}
	return out
}
func num(s string) *float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || strings.EqualFold(s, "NA") || strings.ContainsAny(s, "<>=;") {
		return nil
	}
	s = strings.TrimSuffix(s, "%")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.TrimSpace(s)
	if strings.Contains(s, ",") && !strings.Contains(s, ".") {
		s = strings.ReplaceAll(s, ",", ".")
	}
	v, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}
func cell(f *excelize.File, s, ref string) string {
	v, _ := f.GetCellValue(s, ref, excelize.Options{RawCellValue: true})
	return strings.TrimSpace(v)
}
func at(f *excelize.File, s, col string, row int) string { return cell(f, s, col+strconv.Itoa(row)) }
func numberCell(f *excelize.File, s, ref, unit string) *float64 {
	n := num(cell(f, s, ref))
	if n == nil || unit != "%" {
		return n
	}
	id, e := f.GetCellStyle(s, ref)
	if e != nil {
		return n
	}
	style, e := f.GetStyle(id)
	if e != nil {
		return n
	}
	percent := style.NumFmt == 9 || style.NumFmt == 10
	if style.CustomNumFmt != nil {
		percent = percent || percentageFormat(*style.CustomNumFmt)
	}
	if percent {
		v := *n * 100
		return &v
	}
	return n
}
func percentageFormat(format string) bool {
	quoted, escaped := false, false
	for _, r := range format {
		if escaped {
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if r == '"' {
			quoted = !quoted
			continue
		}
		if r == '%' && !quoted {
			return true
		}
	}
	return false
}
func dateCell(f *excelize.File, s, ref string) string {
	raw := cell(f, s, ref)
	if raw == "" {
		return ""
	}
	if v, e := time.Parse("2006-01-02", raw); e == nil {
		return v.Format("2006-01-02")
	}
	if v, e := strconv.ParseFloat(raw, 64); e == nil && v >= 36526 && v < 73415 {
		if d, e := excelize.ExcelDateToTime(v, false); e == nil {
			return d.Format("2006-01-02")
		}
	}
	return ""
}
func scopeForLab(s string) string {
	n := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "lab.", ""))
	n = strings.TrimSpace(n)
	switch n {
	case "m", "p", "av", "b", "rp", "massa", "panjang", "akustik", "radiasipengion", "biologi", "massa dan turunannya", "akustik dan vibrasi", "radiasi pengion":
		return "MRB"
	case "e", "tf", "s", "pr", "k", "kelistrikan", "suhu", "metkim", "waktu&frekuensi", "kimia", "fotometri dan radiometri", "waktu dan frekuensi":
		return "TK"
	}
	return ""
}
func sheetScope(s string) string {
	if strings.Contains(s, "MRB") {
		return "MRB"
	}
	if strings.Contains(s, "TK") || strings.Contains(s, "Kimia") {
		return "TK"
	}
	if strings.Contains(s, "Biologi") {
		return "MRB"
	}
	return "SNSU"
}
func sourceFields(f *excelize.File, s string, row, maxCol int, header map[int]string) ([]Field, map[string]string) {
	fields := []Field{}
	raw := map[string]string{}
	for c := 1; c <= maxCol; c++ {
		ref, _ := excelize.CoordinatesToCellName(c, row)
		v := cell(f, s, ref)
		formula, _ := f.GetCellFormula(s, ref)
		if v == "" && formula == "" {
			continue
		}
		name, _ := excelize.ColumnNumberToName(c)
		if header[c] != "" {
			name = header[c]
		}
		fields = append(fields, Field{Name: name, Value: v, Cell: ref, Formula: formula})
		raw[ref] = v
		if formula != "" {
			raw[ref+":formula"] = formula
		}
	}
	return fields, raw
}
func candidate(f *excelize.File, s string, row int, kind, scope string, year int, period string, d Data, maxCol int, header map[int]string) ImportRow {
	fields, raw := sourceFields(f, s, row, maxCol, header)
	if d.Fields == nil {
		d.Fields = fields
	}
	d.SourceReference = s + "!" + strconv.Itoa(row)
	x := ImportRow{Sheet: s, Row: row, Kind: kind, Scope: scope, Year: year, Period: period, Title: d.Title, Status: "NEW", Errors: []string{}, Warnings: []string{}, After: &d, Raw: raw}
	x.Key = businessKey(kind, scope, year, period, d)
	if e := d.validate(kind, false); e != nil {
		x.Status = "INVALID"
		x.Errors = append(x.Errors, e.Error())
	}
	return x
}
func parseWorkbook(content []byte, year int, period, requestedScope string) ([]ImportRow, []string, error) {
	if len(content) == 0 || len(content) > 16<<20 {
		return nil, nil, fail(400, "Ukuran workbook harus 1 byte sampai 16 MiB")
	}
	zr, e := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if e != nil {
		return nil, nil, fail(400, "Berkas harus workbook XLSX yang valid")
	}
	var expanded uint64
	if len(zr.File) > 10000 {
		return nil, nil, fail(400, "Workbook mempunyai terlalu banyak bagian")
	}
	for _, z := range zr.File {
		if z.UncompressedSize64 > 128<<20 || expanded > (128<<20)-z.UncompressedSize64 || strings.Contains(strings.ToLower(z.Name), "vbaproject") {
			return nil, nil, fail(400, "Workbook terlalu besar setelah diekstrak atau memuat makro")
		}
		expanded += z.UncompressedSize64
	}
	f, e := excelize.OpenReader(bytes.NewReader(content), excelize.Options{UnzipSizeLimit: 128 << 20, UnzipXMLSizeLimit: 32 << 20})
	if e != nil {
		return nil, nil, fail(400, "Workbook tidak dapat dibaca atau terenkripsi")
	}
	defer f.Close()
	names := f.GetSheetList()
	known := map[string]bool{}
	for _, s := range names {
		known[s] = true
	}
	if len(names) > 64 {
		return nil, nil, fail(400, "Maksimal 64 sheet dalam satu impor")
	}
	totalCells, totalRows := 0, 0
	for _, s := range names {
		iterator, e := f.Rows(s)
		if e != nil {
			return nil, nil, fail(400, "Sheet sumber tidak dapat dibaca")
		}
		rowCount := 0
		limit := 10000
		if s == "AKIP" {
			limit = 20001
		}
		for iterator.Next() {
			rowCount++
			totalRows++
			if rowCount > limit || totalRows > 100000 {
				iterator.Close()
				return nil, nil, fail(400, "Terlalu banyak baris sumber; pecah workbook per periode")
			}
			values, e := iterator.Columns(excelize.Options{RawCellValue: true})
			if e != nil {
				iterator.Close()
				return nil, nil, fail(400, "Sel sumber tidak dapat dibaca")
			}
			if len(values) > 256 {
				iterator.Close()
				return nil, nil, fail(400, "Rentang kolom sumber terlalu lebar")
			}
			for _, v := range values {
				if v != "" {
					totalCells++
				}
			}
			if totalCells > 500000 {
				iterator.Close()
				return nil, nil, fail(400, "Jumlah sel terisi melebihi batas impor")
			}
		}
		if e = iterator.Close(); e != nil {
			return nil, nil, fail(400, "Sheet sumber tidak lengkap")
		}
	}
	if !known["AKIP"] && (!known["PK"] || !known["IKU 1"]) {
		return nil, nil, fail(400, "Template belum dikenali. Gunakan workbook Monitoring dan Evaluasi SNSU atau sheet pertukaran AKIP")
	}
	if !validPeriod(year, period) || !validScope(requestedScope) {
		return nil, nil, fail(400, "Tahun, periode atau cakupan impor tidak valid")
	}
	out := []ImportRow{}
	warnings := []string{"Hasil formula tersimpan merupakan nilai terlapor, bukan nilai terverifikasi. Impor tidak menjalankan makro atau menghitung ulang formula.", "Periode impor adalah periode pencatatan cuplikan PK, bukan cutoff seragam seluruh sheet. Rekaman kegiatan mengikuti tanggal sumber; rekaman tanpa bulan tetap tahunan."}
	if known["AKIP"] {
		rows, e := parseExchange(f, year, period, requestedScope)
		return rows, warnings, e
	}
	if normalized(cell(f, "PK", "B1")) != "INDIKATOR KINERJA" {
		return nil, nil, fail(400, "Header PK berubah; template perlu dipetakan ulang sebelum impor")
	}
	if sourceYear := yearToken.FindString(cell(f, "PK", "C1")); sourceYear != "" && sourceYear != strconv.Itoa(year) {
		return nil, nil, fail(400, "Tahun target pada workbook berbeda dari tahun impor")
	}
	out = append(out, parsePK(f, year, period)...)
	available := map[string]int{}
	for mi, name := range months {
		if !known[name] {
			continue
		}
		rows, e := f.GetRows(name, excelize.Options{RawCellValue: true})
		if e != nil {
			return nil, nil, e
		}
		if len(rows) > 10000 {
			return nil, nil, fail(400, "Terlalu banyak baris layanan dalam satu sheet")
		}
		n := 0
		for index := 4; index < len(rows); index++ {
			row := index + 1
			cert, order := at(f, name, "AJ", row), at(f, name, "G", row)
			if cert == "" || order == "" {
				continue
			}
			if num(at(f, name, "F", row)) == nil {
				continue
			}
			n++
			field := at(f, name, "P", row)
			scope := scopeForLab(field)
			if scope == "" {
				scope = "SNSU"
			}
			d := Data{Title: cert + " · " + order, Code: cert, Unit: "sertifikat", SourceReference: name + "!AJ" + strconv.Itoa(row), Status: "SOURCE_RECONCILIATION", StartDate: dateCell(f, name, "AI"+strconv.Itoa(row)), Laboratory: field, Notes: "Nomor registrasi sumber bukan ID teknis SPARTA. Kandidat ini hanya rekonsiliasi; refresh sumber layanan sebelum menerapkan perubahan fakta."}
			x := candidate(f, name, row, "SERVICE_RECONCILIATION", scope, year, fmt.Sprintf("%04d-%02d", year, mi+1), d, 40, nil)
			x.Status = "CONFLICT"
			x.Warnings = append(x.Warnings, "Perlu pencocokan sertifikat, order, tanggal, bidang dan nilai terhadap fakta layanan yang ada; tidak membuat permohonan baru.")
			out = append(out, x)
		}
		available[name] = n
		if n == 0 {
			warnings = append(warnings, name+": belum ada transaksi sumber; hasil formula nol tidak diimpor sebagai layanan.")
		}
	}
	for _, name := range names {
		switch name {
		case "PK", "AKIP":
			continue
		case "RO_MRB", "RO_TK":
			out = append(out, parseRO(f, name, year)...)
		case "Rekap Realisasi RO_MRB", "Rekap Realisasi RO_TK":
			out = append(out, parseROFinance(f, name, year)...)
		case "IKU 1", "IKU 2":
			out = append(out, parseCapabilityPlans(f, name, year, period)...)
		case "IKU 4":
			out = append(out, parseManualServices(f, name, year)...)
		case "IKU 5":
			out = append(out, parseRisks(f, name, year, period)...)
		case "IKU 6":
			out = append(out, parseBudgetProgress(f, name, year)...)
		case "DAFTAR ISIAN", "Layanan Kalibrasi", "IKU 3":
			warnings = append(warnings, name+": referensi/rekap disimpan dalam file sumber; tidak dibuat menjadi fakta tambahan.")
		default:
			if !contains(months, name) {
				if _, ok := supporting(name); !ok {
					warnings = append(warnings, name+": adapter belum tersedia; isi hanya disimpan dalam file sumber, tanpa membuat fakta.")
				} else {
					out = append(out, parseSupporting(f, name, year, period)...)
				}
			}
		}
	}
	warnings = append(warnings, "Cakupan sumber manual Kimia/Biologi dapat berbeda dari sheet bulanan. Rekonsiliasi penggantian sumber sebelum menghitung IKU 3/4.", "IKU 3 memuat bobot bulanan dan rasio layanan berbeda; formula September K49 perlu ditinjau.", "IKU 2 memuat submission; pengakuan published harus diverifikasi dari sumber CMC/KCDB. Baseline pertumbuhan tahun N-1 perlu dikonfirmasi.")
	result := []ImportRow{}
	seen := map[string]int{}
	for _, x := range out {
		if requestedScope != "SNSU" && x.Scope != requestedScope {
			continue
		}
		key := x.Kind + ":" + x.Scope + ":" + strconv.Itoa(x.Year) + ":" + x.Period + ":" + x.Key
		if before, ok := seen[key]; ok {
			x.Status = "CONFLICT"
			x.Errors = append(x.Errors, "Identitas muncul lebih dari sekali dalam sumber. Pilih master melalui review.")
			result[before].Status = "CONFLICT"
			result[before].Errors = append(result[before].Errors, "Identitas muncul lebih dari sekali dalam sumber.")
		} else {
			seen[key] = len(result)
		}
		result = append(result, x)
	}
	if len(result) > 20000 {
		return nil, nil, fail(400, "Jumlah kandidat melebihi 20.000; pecah sumber per periode")
	}
	return result, warnings, nil
}
func contains(values []string, s string) bool {
	for _, v := range values {
		if v == s {
			return true
		}
	}
	return false
}
func parsePK(f *excelize.File, year int, period string) []ImportRow {
	out := []ImportRow{}
	for _, scope := range []string{"TK", "MRB", "SNSU"} {
		start, end := 3, 8
		targetCol, valueCol := "C", "E"
		if scope == "MRB" {
			targetCol, valueCol = "D", "F"
		}
		if scope == "SNSU" {
			start, end = 13, 17
			targetCol, valueCol = "C", "H"
		}
		for row := start; row <= end; row++ {
			title := at(f, "PK", "B", row)
			if title == "" {
				continue
			}
			code := fmt.Sprintf("IKU-%d", row-start+1)
			unit := at(f, "PK", "G", row)
			definition := ""
			if scope == "SNSU" {
				unit = at(f, "PK", "E", row)
				definition = at(f, "PK", "F", row)
			}
			target, reported := at(f, "PK", targetCol, row), at(f, "PK", valueCol, row)
			d := Data{Title: title, Code: code, Unit: unit, Target: num(target), ReportedValue: num(reported), Definition: definition, Status: "REPORTED", Notes: "Definisi, satuan, baseline, rumus, periode serta bukti perlu dikonfirmasi pemilik data sebelum publikasi."}
			if d.Target == nil {
				d.TargetText = target
			}
			if d.ReportedValue == nil {
				d.ReportedTextValue = reported
			}
			if scope == "SNSU" && row <= 14 {
				d.Baseline = num(at(f, "PK", "G", row))
				y := 2024
				d.BaselineYear = &y
				d.Notes += " Baseline kolom PK adalah 2024; rumus IKU memakai baseline 2025. Tinjau denominator tahun N-1."
			}
			d.Target = numberCell(f, "PK", targetCol+strconv.Itoa(row), unit)
			d.ReportedValue = numberCell(f, "PK", valueCol+strconv.Itoa(row), unit)
			unitCol := "G"
			if scope == "SNSU" {
				unitCol = "E"
			}
			for _, column := range []string{"B", targetCol, valueCol, unitCol} {
				ref := column + strconv.Itoa(row)
				formula, _ := f.GetCellFormula("PK", ref)
				d.Fields = append(d.Fields, Field{Name: column, Value: cell(f, "PK", ref), Cell: ref, Formula: formula})
			}
			x := candidate(f, "PK", row, "INDICATOR", scope, year, period, d, 10, nil)
			x.Warnings = append(x.Warnings, "Nilai cache tidak dipakai otomatis sebagai realisasi terverifikasi.")
			out = append(out, x)
		}
	}
	return out
}
func parseRO(f *excelize.File, s string, year int) []ImportRow {
	rows, _ := f.GetRows(s, excelize.Options{RawCellValue: true})
	out := []ImportRow{}
	ro, component, month := "", "", 0
	removed := false
	for index := 5; index < len(rows); index++ {
		r := index + 1
		a, b, lab, title := at(f, s, "A", r), at(f, s, "B", r), at(f, s, "D", r), at(f, s, "E", r)
		if strings.HasPrefix(a, "6177.") {
			ro = a
			removed = false
		}
		if len(a) == 3 && num(a) != nil {
			component = a
			removed = false
		}
		if strings.Contains(strings.ToLower(a+" "+b+" "+at(f, s, "C", r)), "dihapus") {
			removed = true
		}
		for mi, m := range months {
			if strings.EqualFold(b, m) {
				month = mi + 1
			}
		}
		if title == "" || lab == "" || ro == "" || component == "" || month == 0 || strings.Contains(strings.ToLower(title), "jenis kegiatan") {
			continue
		}
		d := Data{Title: title, Code: ro + ":" + component + ":" + strconv.Itoa(month) + ":" + normalized(lab), Laboratory: lab, ROCode: ro, ComponentCode: component, ReportedValue: num(at(f, s, "G", r)), Unit: "progres sumber", Status: "REPORTED", Notes: "Status/progres sumber bukan realisasi output resmi sebelum review."}
		x := candidate(f, s, r, "RO_ACTIVITY", sheetScope(s), year, fmt.Sprintf("%04d-%02d", year, month), d, 8, nil)
		if l := scopeForLab(lab); l != "" && l != x.Scope {
			x.Status = "CONFLICT"
			x.Errors = append(x.Errors, "Label laboratorium tidak sesuai direktorat sheet; tinjau kemungkinan salinan template.")
		}
		if removed || strings.Contains(title, "??") || strings.Contains(strings.ToLower(title), "dihapus") {
			x.Status = "CONFLICT"
			x.Errors = append(x.Errors, "Bagian sumber memuat placeholder atau penandaan dihapus. Tinjau pemilik sumber; ini bukan perintah menghapus database.")
		}
		out = append(out, x)
	}
	return out
}
func parseROFinance(f *excelize.File, s string, year int) []ImportRow {
	rows, _ := f.GetRows(s, excelize.Options{RawCellValue: true})
	out := []ImportRow{}
	ro, title := "", ""
	for index := 6; index < len(rows); index++ {
		r := index + 1
		if a := at(f, s, "A", r); strings.HasPrefix(a, "6177.") {
			ro = a
			title = at(f, s, "B", r)
		}
		month := 0
		for mi, m := range months {
			if strings.EqualFold(at(f, s, "F", r), m) {
				month = mi + 1
			}
		}
		if ro == "" || month == 0 {
			continue
		}
		hasData := false
		for _, c := range []string{"C", "D", "G", "H", "I", "L"} {
			if at(f, s, c, r) != "" {
				hasData = true
			}
		}
		if !hasData {
			continue
		}
		d := Data{Title: title + " · " + months[month-1], Code: ro + ":" + strconv.Itoa(month), ROCode: ro, Unit: "IDR", Status: "FINANCE_STAGES", Notes: "RAB, blokir, pagu, pengajuan, realisasi Sipakar, SPP dan SP2D adalah tahap berbeda; tidak dijumlahkan bersama."}
		out = append(out, candidate(f, s, r, "RO_FINANCE", sheetScope(s), year, fmt.Sprintf("%04d-%02d", year, month), d, 14, nil))
	}
	return out
}
func parseCapabilityPlans(f *excelize.File, s string, year int, period string) []ImportRow {
	out := []ImportRow{}
	kind, prefix := "NEW_SERVICE", "Layanan tersedia"
	if s == "IKU 2" {
		kind, prefix = "CMC_REPORTED", "Pengajuan CMC"
	}
	for row := 9; row <= 18; row++ {
		lab := at(f, s, "B", row)
		plan, reported := at(f, s, "D", row), at(f, s, "I", row)
		if lab == "" || plan == "" && reported == "" {
			continue
		}
		scope := scopeForLab(lab)
		if scope == "" {
			scope = "SNSU"
		}
		d := Data{Title: prefix + " · " + lab, Code: kind + ":" + normalized(lab), Laboratory: lab, Unit: "CMC sumber", Target: num(at(f, s, "C", row)), ReportedValue: num(at(f, s, "H", row)), Status: "REPORTED", Notes: "Rencana dan realisasi terlapor memerlukan bukti. Pengajuan CMC tidak sama dengan pengakuan published."}
		out = append(out, candidate(f, s, row, kind, scope, year, period, d, 15, nil))
	}
	return out
}
func parseManualServices(f *excelize.File, s string, year int) []ImportRow {
	out := []ImportRow{}
	for _, t := range []struct {
		row        int
		scope, lab string
	}{{33, "MRB", "Biologi"}, {40, "TK", "Kimia"}} {
		for mi := 0; mi < 12; mi++ {
			col, _ := excelize.ColumnNumberToName(mi + 3)
			ref := col + strconv.Itoa(t.row)
			raw := cell(f, s, ref)
			if raw == "" {
				continue
			}
			n := num(raw)
			if n == nil {
				continue
			}
			d := Data{Title: "Layanan manual " + t.lab + " · " + months[mi], Code: "MANUAL:" + t.lab + ":" + strconv.Itoa(mi+1), Laboratory: t.lab, Unit: "layanan", ReportedValue: n, Status: "MANUAL_RECONCILIATION", Notes: "Rekonsiliasi terhadap transaksi sumber dan jenis layanan. Sumber manual bisa menggantikan cakupan yang sama; jangan dijumlahkan bebas.", Fields: []Field{{Name: "Jumlah layanan manual", Value: raw, Cell: ref}}}
			x := candidate(f, s, t.row, "SERVICE_RECONCILIATION", t.scope, year, fmt.Sprintf("%04d-%02d", year, mi+1), d, 15, nil)
			x.Key = businessKey(x.Kind, x.Scope, x.Year, x.Period, d)
			out = append(out, x)
		}
	}
	return out
}
func parseRisks(f *excelize.File, s string, year int, period string) []ImportRow {
	rows, _ := f.GetRows(s, excelize.Options{RawCellValue: true})
	out := []ImportRow{}
	group := ""
	for index := 16; index < len(rows); index++ {
		r := index + 1
		if a := at(f, s, "B", r); num(a) != nil {
			group = a
		}
		title, code := at(f, s, "G", r), at(f, s, "F", r)
		if title == "" || num(code) == nil || group == "" {
			continue
		}
		d := Data{Title: title, Code: "RISIKO:" + group + ":" + code, Status: "REPORTED", Notes: "Tindakan, jadwal dan level risiko mempertahankan sumber. Besaran risiko tidak diasumsikan sebagai perkalian kemungkinan dan dampak."}
		out = append(out, candidate(f, s, r, "RISK", "SNSU", year, period, d, 14, nil))
	}
	return out
}
func parseBudgetProgress(f *excelize.File, s string, year int) []ImportRow {
	out := []ImportRow{}
	for _, t := range []struct {
		row   int
		scope string
	}{{26, "SNSU"}, {27, "MRB"}, {28, "TK"}} {
		for mi := 0; mi < 12; mi++ {
			col, _ := excelize.ColumnNumberToName(mi + 3)
			n := num(at(f, s, col, t.row))
			if n == nil {
				continue
			}
			d := Data{Title: "Realisasi anggaran bulanan · " + t.scope + " · " + months[mi], Code: "BUDGET:" + t.scope + ":" + strconv.Itoa(mi+1), Unit: "%", ReportedValue: n, Status: "BUDGET_MONTHLY_REPORTED", Notes: "Persentase bulanan terlapor; belum menjadi persentase kumulatif atau bobot capaian resmi."}
			out = append(out, candidate(f, s, t.row, "RO_FINANCE", t.scope, year, fmt.Sprintf("%04d-%02d", year, mi+1), d, 15, nil))
		}
	}
	return out
}

type supportingSpec struct {
	kind, title, lab, status, date string
	maxCol                         int
}

func supporting(s string) (supportingSpec, bool) {
	switch {
	case strings.HasPrefix(s, "Narsum"):
		return supportingSpec{"NARASUMBER", "E", "C", "B", "G", 7}, true
	case strings.HasPrefix(s, "Kegiatan"):
		return supportingSpec{"EVENT", "F", "", "J", "C", 10}, true
	case strings.HasPrefix(s, "Kerja sama"):
		return supportingSpec{"COOPERATION", "C", "", "F", "", 7}, true
	case strings.HasPrefix(s, "ILC_"):
		return supportingSpec{"ILC", "C", "B", "F", "", 14}, true
	case strings.HasPrefix(s, "Rekal_"):
		return supportingSpec{"RECALIBRATION", "C", "B", "H", "", 15}, true
	case strings.HasPrefix(s, "KTI_"):
		return supportingSpec{"PUBLICATION", "C", "B", "F", "", 8}, true
	case strings.HasPrefix(s, "Panduan_"):
		return supportingSpec{"GUIDE", "C", "B", "", "", 10}, true
	case strings.HasPrefix(s, "Pengembangan_"):
		return supportingSpec{"DEVELOPMENT", "B", "", "", "", 10}, true
	case strings.HasPrefix(s, "OI_"):
		return supportingSpec{"INTERNATIONAL", "B", "", "", "", 9}, true
	case strings.HasPrefix(s, "Peer Review_"):
		return supportingSpec{"PEER_REVIEW", "C", "", "D", "", 7}, true
	case strings.HasPrefix(s, "PNBP "):
		return supportingSpec{"REVENUE", "E", "B", "F", "", 11}, true
	case s == "KIPP":
		return supportingSpec{"EVENT", "C", "", "D", "B", 4}, true
	}
	return supportingSpec{}, false
}
func headerLike(s string) bool {
	n := normalized(s)
	for _, bad := range []string{"NO", "NO.", "NO ORDER", "LAB", "LABORATORIUM", "ALAT", "NAMA ALAT", "REKALIBRASI PERALATAN STANDAR", "KEGIATAN", "JENIS KEGIATAN", "NAMA KEGIATAN", "NAMA", "TANGGAL", "JUDUL", "JUDUL KEGIATAN", "JUDUL PANDUAN", "JUMLAH PANDUAN", "ILC", "STANDARD", "JUDUL PUBLIKASI", "JUDUL/TEMA", "LAB-LINGKUP", "TEMA", "JENIS UP", "JENIS UP/CRM/NILAI ACUAN", "TINDAKLANJUT", "BACK TO MENU"} {
		if n == bad {
			return true
		}
	}
	return false
}

// The selected import month describes the PK snapshot, not the date of every
// historical/supporting activity. A literal range may identify a month while
// still being insufficient evidence for an exact day.
func supportingPeriod(raw string, year int) string {
	if yearToken.FindString(raw) != strconv.Itoa(year) {
		return ""
	}
	month := 0
	for i, name := range months {
		if strings.Contains(strings.ToLower(raw), strings.ToLower(name)) {
			if month != 0 {
				return ""
			}
			month = i + 1
		}
	}
	if month == 0 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d", year, month)
}

func supportingIdentity(x ImportRow, parts ...string) string {
	values := []string{x.Key}
	for _, part := range parts {
		values = append(values, normalized(part))
	}
	return digest(values)
}

func parseSupporting(f *excelize.File, s string, year int, period string) []ImportRow {
	spec, ok := supporting(s)
	if !ok {
		return nil
	}
	rows, _ := f.GetRows(s, excelize.Options{RawCellValue: true})
	out := []ImportRow{}
	activeYear := year
	header := map[int]string{}
	publishedGuide := false
	block := ""
	for index := 3; index < len(rows); index++ {
		row := index + 1
		if a := at(f, s, "A", row); a != "" && num(a) == nil && !headerLike(a) && at(f, s, "C", row) == "" {
			block = normalized(a)
		}
		for _, c := range []string{"A", "B"} {
			v := at(f, s, c, row)
			n := normalized(v)
			heading := len(v) < 100 && (n == yearToken.FindString(v) || strings.HasPrefix(n, "TA ") || strings.HasPrefix(n, "T.A.") || strings.HasPrefix(n, "TAHUN ") || strings.HasPrefix(n, "KTI ") || strings.HasPrefix(n, "PERENCANAAN REKAL ") || strings.HasPrefix(n, "PENYUSUNAN PANDUAN") || strings.HasPrefix(n, "KEGIATAN PENGEMBANGAN"))
			if heading {
				if m := yearToken.FindString(v); m != "" {
					if y, e := strconv.Atoi(m); e == nil {
						activeYear = y
					}
				}
			}
		}
		if spec.kind == "INTERNATIONAL" {
			if headerLike(at(f, s, "C", row)) && strings.Contains(normalized(at(f, s, "C", row)), "KEGIATAN") {
				spec.title = "C"
				spec.date = "B"
			}
			if s == "OI_TK" {
				spec.title = "C"
				spec.date = "B"
			}
		}
		if spec.kind == "GUIDE" && normalized(at(f, s, "B", row)) == "JUDUL PANDUAN" {
			publishedGuide = true
			spec.title = "B"
			spec.lab = "G"
		}
		if spec.kind == "COOPERATION" && headerLike(at(f, s, "C", row)) {
			if normalized(at(f, s, "B", row)) == "TANGGAL" {
				spec.date = "B"
			} else {
				spec.date = ""
			}
		}
		title := at(f, s, spec.title, row)
		if title == "" {
			continue
		}
		if headerLike(title) {
			for ci := 1; ci <= spec.maxCol; ci++ {
				c, _ := excelize.ColumnNumberToName(ci)
				header[ci] = at(f, s, c, row)
			}
			continue
		}
		if strings.Contains(strings.ToLower(title), "keterangan") || strings.Contains(strings.ToLower(title), "rencana waktu pelaksanaan") {
			continue
		}
		lab := ""
		if spec.lab != "" {
			lab = at(f, s, spec.lab, row)
		}
		status := ""
		if spec.status != "" {
			status = at(f, s, spec.status, row)
		}
		rowYear := activeYear
		date := ""
		dateText := ""
		if spec.date != "" {
			dateText = at(f, s, spec.date, row)
			date = dateCell(f, s, spec.date+strconv.Itoa(row))
			if date != "" {
				rowYear, _ = strconv.Atoi(date[:4])
			} else if y := yearToken.FindString(dateText); y != "" {
				rowYear, _ = strconv.Atoi(y)
			}
		}
		if spec.kind == "RECALIBRATION" || spec.kind == "PEER_REVIEW" {
			schedule := at(f, s, "G", row)
			if d := dateCell(f, s, "G"+strconv.Itoa(row)); d != "" {
				rowYear, _ = strconv.Atoi(d[:4])
			} else if y := yearToken.FindString(schedule); y != "" {
				rowYear, _ = strconv.Atoi(y)
			}
		}
		if publishedGuide {
			if y := num(at(f, s, "F", row)); y != nil && *y >= 2000 && *y <= 2100 {
				rowYear = int(*y)
			}
			status = "PUBLISHED_REPORTED"
		}
		p := supportingPeriod(dateText, rowYear)
		if date != "" {
			p = date[:7]
		}
		if spec.kind == "NARASUMBER" {
			person := at(f, s, "D", row)
			if person == "" || headerLike(person) {
				continue
			}
			title = title + " · " + person + " · " + at(f, s, "B", row)
		}
		if spec.kind == "RECALIBRATION" && (lab == "" || strings.EqualFold(title, "Calibration Specification")) {
			continue
		}
		if spec.kind == "GUIDE" && num(title) != nil {
			continue
		}
		if spec.kind == "REVENUE" {
			order := at(f, s, "D", row)
			if order == "" || headerLike(order) {
				continue
			}
			title = title + " · " + order
		}
		// OI membership and participation have distinct blocks. Rows without a
		// source number/date/participant are headings rather than records.
		if spec.kind == "INTERNATIONAL" && num(at(f, s, "A", row)) == nil && at(f, s, "C", row) == "" {
			continue
		}
		if spec.kind == "EVENT" && s != "KIPP" && at(f, s, "C", row) == "" && at(f, s, "H", row) == "" {
			continue
		}
		d := Data{Title: title, Laboratory: lab, Status: status, StartDate: date, Notes: "Rekaman terlapor dari blok sumber. Tahun historis/rencana dipertahankan; status bukan otomatis realisasi atau pengesahan."}
		if d.Status == "" {
			d.Status = "REPORTED"
		}
		x := candidate(f, s, row, spec.kind, sheetScope(s), rowYear, p, d, spec.maxCol, header)
		switch spec.kind {
		case "NARASUMBER":
			x.Key = supportingIdentity(x, at(f, s, "G", row), at(f, s, "F", row))
		case "EVENT":
			if s != "KIPP" {
				x.Key = supportingIdentity(x, at(f, s, "B", row), at(f, s, "C", row), at(f, s, "G", row))
			}
		case "COOPERATION":
			if spec.date == "" {
				x.Key = supportingIdentity(x, block, at(f, s, "D", row))
			} else {
				x.Key = supportingIdentity(x, block, dateText)
			}
		case "INTERNATIONAL":
			x.Key = supportingIdentity(x, block, dateText)
		}
		if d.Code == "" {
			x.Warnings = append(x.Warnings, "Sumber belum memiliki kode tetap. Identitas memakai judul/lab/tanggal; tinjau perubahan judul agar tidak membuat rekaman ganda.")
		}
		if spec.kind == "COOPERATION" || spec.kind == "RECALIBRATION" || spec.kind == "INTERNATIONAL" {
			x.Warnings = append(x.Warnings, "Referensikan identitas modul yang sudah ada setelah pencocokan. Impor ini tidak membuat perjanjian, aset atau keanggotaan resmi kedua.")
		}
		out = append(out, x)
	}
	return out
}
func parseExchange(f *excelize.File, year int, period, requestedScope string) ([]ImportRow, error) {
	rows, e := f.GetRows("AKIP", excelize.Options{RawCellValue: true})
	if e != nil || len(rows) < 1 {
		return nil, fail(400, "Sheet AKIP kosong")
	}
	if len(rows) > 20001 || len(rows[0]) > 100 {
		return nil, fail(400, "Maksimal 20.000 baris dan 100 kolom pertukaran")
	}
	headers := map[string]int{}
	for c, h := range rows[0] {
		if headers[h] != 0 && h != "" {
			return nil, fail(400, "Header template AKIP berulang")
		}
		headers[h] = c + 1
	}
	for _, h := range []string{"kind", "scope", "year", "code", "title", "sourceReference"} {
		if headers[h] == 0 {
			return nil, fail(400, "Header template AKIP tidak sesuai: "+h)
		}
	}
	get := func(r int, h string) string {
		if headers[h] == 0 {
			return ""
		}
		c, _ := excelize.ColumnNumberToName(headers[h])
		return at(f, "AKIP", c, r)
	}
	out := []ImportRow{}
	for index := 1; index < len(rows); index++ {
		r := index + 1
		title := get(r, "title")
		if title == "" {
			continue
		}
		scope := get(r, "scope")
		if validScope(scope) && requestedScope != "SNSU" && scope != requestedScope {
			continue
		}
		y := year
		badYear := false
		if rawYear := get(r, "year"); rawYear != "" {
			n, e := strconv.Atoi(rawYear)
			if e != nil {
				badYear = true
			} else {
				y = n
			}
		}
		p := get(r, "period")
		if p == "" && y == year {
			p = period
		}
		kind := get(r, "kind")
		d := Data{Title: title, Code: get(r, "code"), Unit: get(r, "unit"), Target: num(get(r, "target")), ReportedValue: num(get(r, "reportedValue")), Value: num(get(r, "value")), Definition: get(r, "definition"), Basis: get(r, "basis"), SourceCutoff: get(r, "sourceCutoff"), SourceReference: get(r, "sourceReference"), Notes: get(r, "notes"), TargetText: get(r, "targetText"), ReportedTextValue: get(r, "reportedTextValue"), TextValue: get(r, "textValue"), Status: "REPORTED"}
		source := d.SourceReference
		x := candidate(f, "AKIP", r, kind, scope, y, p, d, len(rows[0]), nil)
		x.After.SourceReference = source
		if !validKind(kind) || !validScope(scope) || !validPeriod(y, p) || badYear {
			x.Status = "INVALID"
			x.Errors = append(x.Errors, "Jenis, cakupan atau periode tidak valid")
			// Keep invalid values in raw fields while the ledger's filter columns stay
			// within their constraints. Invalid candidates can never be applied.
			if !validKind(kind) {
				x.Kind = "UNRECOGNIZED"
			}
			if !validScope(scope) {
				x.Scope = requestedScope
			}
			if !validPeriod(y, p) || badYear {
				x.Year = year
				x.Period = period
			}
		}
		out = append(out, x)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Row < out[j].Row })
	return out, nil
}
