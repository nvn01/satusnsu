package portal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

const mrbSourceChecksum = "e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36"

// The original sheet name has a trailing space. Preserve that identity and
// source provenance; trimming it would silently discard all IKU observations.
const mrbIKUSheet = "Renstra & IKU "

var mrbPalette = []string{"056992", "DC5B41", "7DA0B6", "C89B25", "6A9560", "8668AB", "B45D89", "4F86A6", "56706B"}

type mrbObservation struct {
	ID       string       `json:"id"`
	Sheet    string       `json:"sheet"`
	Row      int          `json:"row"`
	Cell     string       `json:"cell"`
	Category string       `json:"category"`
	Series   string       `json:"series"`
	Year     string       `json:"year"`
	Lab      string       `json:"lab"`
	Value    *float64     `json:"value"`
	Unit     string       `json:"unit"`
	Status   string       `json:"status"`
	Subject  string       `json:"subject"`
	Source   mrbSourceRow `json:"-"`
}
type mrbSeries struct {
	Label  string     `json:"label"`
	Color  string     `json:"color"`
	Values []*float64 `json:"values"`
}
type mrbPlot struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	Type         string           `json:"type"`
	Note         string           `json:"note"`
	Unit         string           `json:"unit"`
	SourceLabel  string           `json:"sourceLabel"`
	GrainNote    string           `json:"grainNote"`
	Categories   []string         `json:"categories"`
	Series       []mrbSeries      `json:"series"`
	Observations []mrbObservation `json:"-"`
}
type mrbPerformanceData struct {
	Source      map[string]any `json:"source"`
	Charts      []mrbPlot      `json:"charts"`
	Unavailable []string       `json:"unavailable"`
	Checks      map[string]any `json:"checks"`
}

func (api *spartaAPI) fetchMrbBook(ctx context.Context) (mrbBook, int, error) {
	type source struct {
		book  mrbBook
		count int
	}
	result, err := cachedReportSource(ctx, "mrb-book", func() (source, error) {
		book, count, err := api.fetchMrbBookUncached(ctx)
		return source{book, count}, err
	})
	return result.book, result.count, err
}

// Read ordered rows per matching batch using the import index. Checksums
// can occur in multiple extraction profiles. Keep all applied matches so
// overlapping source coordinates still fail validation below.
const mrbBookQuery = `SELECT r.id::text,r.lembar_sumber,r.nomor_baris_sumber,r.data_mentah
	FROM batch_impor b
	CROSS JOIN LATERAL (
		SELECT id,lembar_sumber,nomor_baris_sumber,data_mentah
		FROM baris_impor
		WHERE batch_impor_id=b.id
		ORDER BY lembar_sumber,nomor_baris_sumber
	) r
	WHERE b.checksum_berkas=$1 AND b.status='APPLIED'
	ORDER BY r.lembar_sumber,r.nomor_baris_sumber,r.id`

func (api *spartaAPI) fetchMrbBookUncached(ctx context.Context) (mrbBook, int, error) {
	rows, err := api.db.Query(ctx, mrbBookQuery, mrbSourceChecksum)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	book := mrbBook{}
	count := 0
	for rows.Next() {
		var x mrbSourceRow
		var raw []byte
		if err = rows.Scan(&x.ID, &x.Sheet, &x.Row, &raw); err != nil {
			return nil, 0, err
		}
		if err = json.Unmarshal(raw, &x.Cells); err != nil {
			return nil, 0, err
		}
		if book[x.Sheet] == nil {
			book[x.Sheet] = map[int]mrbSourceRow{}
		}
		if _, exists := book[x.Sheet][x.Row]; exists {
			return nil, 0, errors.New("Baris sumber ganda")
		}
		book[x.Sheet][x.Row] = x
		count++
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	if count == 0 {
		return nil, 0, errors.New("Rekap MRB belum diimpor")
	}
	return book, count, nil
}
func mrbString(row mrbSourceRow, col string) string {
	return strings.TrimSpace(textValue(row.Cells[col]))
}
func mrbLab(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "M", "MRQ", "MASSA", "MASSA DAN TURUNANNYA":
		return "Massa"
	case "P", "L", "PANJANG":
		return "Panjang"
	case "AV", "AUV", "AKUSTIK", "AKUSTIK DAN VIBRASI":
		return "Akustik dan Vibrasi"
	case "B", "BIOLOGI":
		return "Biologi"
	case "IR", "RI", "RP", "RADIASI", "RADIASI PENGION":
		return "Radiasi Pengion"
	case "PR":
		return "Fotometri dan Radiometri"
	case "EM", "E", "KELISTRIKAN":
		return "Kelistrikan"
	case "TF", "WAKTU":
		return "Waktu dan Frekuensi"
	case "T", "SUHU":
		return "Suhu"
	case "QM", "K", "KIMIA":
		return "Kimia"
	}
	return strings.TrimSpace(code)
}
func (p *mrbPlot) add(book mrbBook, sheet string, row int, col, category, series, year, lab, unit string, value *float64, status, subject string) {
	x, ok := book[sheet][row]
	if !ok {
		return
	}
	cell := col + strconv.Itoa(row)
	if parts := strings.Split(col, ":"); len(parts) == 2 {
		cell = parts[0] + strconv.Itoa(row) + ":" + parts[1] + strconv.Itoa(row)
	}
	p.Observations = append(p.Observations, mrbObservation{ID: x.ID + ":" + p.ID + ":" + col, Sheet: sheet, Row: row, Cell: cell, Category: category, Series: series, Year: year, Lab: lab, Unit: unit, Value: value, Status: status, Subject: subject, Source: x})
}
func mrbPointer(n float64) *float64 { return &n }
func mrbNewPlot(id, title, kind, note, unit string) mrbPlot {
	grain := "Baris merupakan catatan pembentuk dari rekap pelaporan."
	if unit == "orang" {
		grain = "Baris merupakan rekap jumlah orang, bukan daftar pegawai. Nama pegawai dan jabatan fungsional individual belum tersedia pada sumber SPARTA yang diaudit."
	}
	return mrbPlot{ID: id, Title: title, Type: kind, Note: note, Unit: unit, SourceLabel: "Rekap Excel pelaporan MRB · tersimpan di database cloud", GrainNote: grain, Observations: []mrbObservation{}}
}
func mrbFinishPlot(p *mrbPlot) {
	p.Categories = []string{}
	p.Series = []mrbSeries{}
	categories, series := map[string]int{}, map[string]int{}
	for _, o := range p.Observations {
		if _, found := categories[o.Category]; !found {
			categories[o.Category] = len(p.Categories)
			p.Categories = append(p.Categories, o.Category)
		}
		if _, found := series[o.Series]; !found {
			series[o.Series] = len(p.Series)
			p.Series = append(p.Series, mrbSeries{Label: o.Series, Color: mrbPalette[len(p.Series)%len(mrbPalette)]})
		}
	}
	for i := range p.Series {
		p.Series[i].Values = make([]*float64, len(p.Categories))
	}
	for _, o := range p.Observations {
		if o.Value == nil {
			continue
		}
		values, index := p.Series[series[o.Series]].Values, categories[o.Category]
		if values[index] == nil {
			values[index] = mrbPointer(0)
		}
		*values[index] += *o.Value
	}
}
func buildMrbPerformance(book mrbBook, count int) mrbPerformanceData {
	data := mrbPerformanceData{Charts: []mrbPlot{}, Source: map[string]any{"label": "SQL SPARTA untuk sertifikat kalibrasi; rekap Excel untuk indikator pelaporan tambahan", "table": "baris_impor", "sourceRows": count, "sheets": len(book), "checksum": mrbSourceChecksum, "cutoff": "Periode mengikuti masing-masing catatan. PNBP 2026: per 6 Agustus; SDM tanpa tanggal snapshot."}, Unavailable: []string{"Daftar pegawai menurut jabatan fungsional: SPARTA hanya menyediakan peran akun dan profil lab, belum roster SDM", "QMS compliance: lembar sumber kosong", "Peer Review: lembar sumber kosong", "SKM dan Certificate accuracy: belum ada hasil penilaian pada rekap", "TAT dan Backlog rate pada rekap MRB: lembar kosong; analisis alur SPARTA tersedia di bawah", "Financial, Grant, dan Grand Design Pengadaan Alat: belum ada realisasi pada rekap"}, Checks: map[string]any{}}
	push := func(p mrbPlot) { mrbFinishPlot(&p); data.Charts = append(data.Charts, p) }
	teams := []string{"Direktur MRB", "Akustik dan Vibrasi", "Massa", "Panjang", "Biologi", "Radiasi Pengion"}
	staff := mrbNewPlot("personnel", "Jumlah personel per tim", "column", "Rincian enam tim, bukan daftar pegawai individual. Tanggal snapshot SDM belum tercatat.", "orang")
	edu := mrbNewPlot("education", "Kualifikasi pendidikan", "pie", "Dihitung dari rincian tim D5:G10. Ringkasan manual D11:G11 berbeda; grafik tidak menggunakan total manual tersebut.", "orang")
	for i, team := range teams {
		r := i + 5
		lab := team
		if i == 0 {
			lab = "Direktur MRB"
		}
		staff.add(book, "SDM", r, "H", team, "Personel", "Tidak tercatat", lab, "orang", book.number("SDM", fmt.Sprintf("H%d", r)), "", "Jumlah personel")
		for j, label := range []string{"< S1", "S1", "S2", "S3"} {
			col := mrbColName(j + 4)
			edu.add(book, "SDM", r, col, label, "Pendidikan", "Tidak tercatat", lab, "orang", book.number("SDM", fmt.Sprintf("%s%d", col, r)), "", team)
		}
	}
	var staffTotal, eduManual float64
	for _, o := range staff.Observations {
		if o.Value != nil {
			staffTotal += *o.Value
		}
	}
	for _, col := range []string{"D", "E", "F", "G"} {
		if n := book.number("SDM", col+"11"); n != nil {
			eduManual += *n
		}
	}
	data.Checks["personnelDetail"] = staffTotal
	data.Checks["educationManualSummary"] = eduManual
	push(staff)
	push(edu)
	gender := mrbNewPlot("gender", "Gender per tim", "grouped-column", "Dua seri sesuai rekap SDM; rincian gender mencakup enam tim yang sama.", "orang")
	for i, team := range teams {
		for j, label := range []string{"Laki-laki", "Perempuan"} {
			col := mrbColName(j + 4)
			r := i + 36
			gender.add(book, "SDM", r, col, team, label, "Tidak tercatat", team, "orang", book.number("SDM", fmt.Sprintf("%s%d", col, r)), "", team)
		}
	}
	push(gender)
	positions := mrbNewPlot("positions", "Jabatan fungsional", "column", "Jumlah pada rincian jabatan mempunyai cakupan berbeda dari total personel; selisih tidak diasumsikan sebagai pegawai tanpa jabatan.", "orang")
	var functional float64
	for r := 48; r <= 54; r++ {
		row := book["SDM"][r]
		label := mrbString(row, "C")
		if label == "" {
			continue
		}
		n := book.number("SDM", fmt.Sprintf("D%d", r))
		positions.add(book, "SDM", r, "D", label, "Jabatan", "Tidak tercatat", "MRB", "orang", n, "", label)
		if n != nil {
			functional += *n
		}
	}
	data.Checks["functionalDetail"] = functional
	push(positions)
	cmc := mrbNewPlot("cmc-profile", "Profil CMC lintas laboratorium · 2025–2026", "grouped-column", "Seluruh SNSU, termasuk laboratorium TK. Jumlah CMC dibandingkan per kategori laboratorium dengan tahun dipisahkan per seri. Sumber internal CMC Submission J5:K13; cache pivot 2026 dan tautan eksternal tidak digunakan.", "CMC")
	cmcBar := mrbNewPlot("cmc-count", "Jumlah CMC per laboratorium · 2026", "column", "Stok CMC yang dilaporkan, bukan jumlah pengajuan baru. Lingkup seluruh SNSU.", "CMC")
	for r := 5; r <= 13; r++ {
		row := book["CMC Submission"][r]
		code := mrbString(row, "I")
		for j, col := range []string{"J", "K"} {
			year := strconv.Itoa(2025 + j)
			n := book.number("CMC Submission", fmt.Sprintf("%s%d", col, r))
			cmc.add(book, "CMC Submission", r, col, code, year, year, mrbLab(code), "CMC", n, "", code)
			if col == "K" {
				cmcBar.add(book, "CMC Submission", r, col, code, "2026", year, mrbLab(code), "CMC", n, "", code)
			}
		}
	}
	push(cmcBar)
	push(cmc)
	certs := mrbNewPlot("certificates", "Sertifikat yang dilaporkan MRB · 2021–2025", "grouped-column", "M, L, AV, IR, dan Biologi mengikuti rekap pelaporan. Biologi mencakup rekap layanan yang belum diterbitkan sebagai fakta sertifikat di portal. Tabel menampilkan agregat pembentuk, bukan nomor sertifikat individual.", "sertifikat")
	for j, col := range []string{"E", "F", "G", "H", "I"} {
		year := strconv.Itoa(2021 + j)
		for i, code := range []string{"M", "L", "AV", "IR", "Biologi"} {
			r := i + 5
			certs.add(book, "Sertifikat", r, col, year, code, year, mrbLab(code), "sertifikat", book.number("Sertifikat", fmt.Sprintf("%s%d", col, r)), "", code)
		}
	}
	push(certs)
	finance := mrbNewPlot("pnbp", "PNBP dilaporkan · target dan capaian", "grouped-column", "MRB, 2022–2026. Angka pelaporan ini berbeda dari tagihan indikatif SPARTA. Capaian 2026 parsial per 6 Agustus; target 2023/2026 dihitung ulang dari rumus database.", "IDR")
	for r := 7; r <= 11; r++ {
		year := mrbString(book["Rekap PNBP"][r], "B")
		for j, col := range []string{"C", "D"} {
			finance.add(book, "Rekap PNBP", r, col, year, []string{"Target", "Capaian"}[j], year, "MRB", "IDR", book.number("Rekap PNBP", fmt.Sprintf("%s%d", col, r)), "", "PNBP dilaporkan")
		}
	}
	push(finance)
	monthly := mrbNewPlot("pnbp-monthly", "PNBP MRB per bulan · 2025–2026", "line", "Dua tahun dibandingkan pada bulan yang sama. Bulan tanpa nilai masukan tetap kosong; rumus SUM pada bulan mendatang tidak dianggap sebagai realisasi nol. 2026 parsial per 6 Agustus.", "IDR")
	for m := 0; m < 12; m++ {
		for j, start := range []int{6, 28} {
			r := start + m
			row := book["PNBP Per Lab"][r]
			var total *float64
			valid := false
			sum := 0.0
			for _, col := range []string{"C", "D", "E", "F", "G"} {
				if n := book.number("PNBP Per Lab", fmt.Sprintf("%s%d", col, r)); n != nil {
					valid = true
					sum += *n
				}
			}
			if valid {
				total = mrbPointer(sum)
			}
			year := strconv.Itoa(2025 + j)
			monthly.add(book, "PNBP Per Lab", r, "C:G", mrbString(row, "B"), year, year, "MRB", "IDR", total, "", "PNBP bulanan dilaporkan")
		}
	}
	push(monthly)
	data.Charts = append(data.Charts, buildMrbPNBPQuarterly(book))
	iku := mrbNewPlot("iku", "Capaian IKU terhadap target", "bullet", "Tiap indikator dibandingkan dengan targetnya sendiri (garis 100%). Tahun 2026 belum mempunyai realisasi; ditampilkan kosong. Tidak merata-ratakan indikator dengan satuan berbeda.", "% target")
	for r := 59; r <= 64; r++ {
		row := book[mrbIKUSheet][r]
		title := mrbString(row, "C")
		for j, cols := range [][2]string{{"D", "E"}, {"G", "H"}} {
			target := mrbIndicatorNumber(row.Cells[cols[0]])
			actual := mrbIndicatorNumber(row.Cells[cols[1]])
			var n *float64
			if target != nil && actual != nil && *target > 0 {
				n = mrbPointer(*actual / *target * 100)
			}
			year := strconv.Itoa(2025 + j)
			status := fmt.Sprintf("Target: %s; realisasi: %s", mrbString(row, cols[0]), mrbString(row, cols[1]))
			iku.add(book, mrbIKUSheet, r, cols[0]+":"+cols[1], title, year, year, "MRB", "% target", n, status, title)
		}
	}
	push(iku)
	kti := mrbNewPlot("papers", "Catatan karya ilmiah per lab dan tahun", "heatmap", "Jumlah judul yang tercatat; bukan seluruhnya publikasi terbit. Status asli terbit, dipresentasikan, atau kosong dapat diperiksa di tabel.", "judul")
	development := mrbNewPlot("development", "Pengembangan kemampuan · status catatan", "stacked-column", "Menghitung topik pengembangan. Status selesai mengacu pada kata eksplisit di sumber dan tidak membuktikan layanan sudah diluncurkan.", "topik")
	recal := mrbNewPlot("recalibration", "Rekalibrasi · tahap pelaksanaan", "stacked-column", "Menghitung catatan alat pada tabel kegiatan 2025/2026, tanpa menggandakan daftar rencana multi-tahun di sisi kanan sheet. Alat diterima dibedakan dari kalibrasi selesai.", "catatan alat")
	for _, spec := range []struct {
		sheet                                string
		plot                                 *mrbPlot
		start, end                           int
		year                                 int
		yearCol, labCol, titleCol, statusCol string
	}{{"KTI", &kti, 5, 23, 0, "A", "B", "C", "F"}, {"Pengembangan", &development, 6, 19, 0, "B", "C", "D", "F"}, {"Rekal", &recal, 6, 29, 0, "A", "B", "C", "H"}} {
		year := spec.year
		for r := spec.start; r <= spec.end; r++ {
			row := book[spec.sheet][r]
			y := mrbString(row, spec.yearCol)
			if y == "2025" || y == "TA 2025" {
				year = 2025
			}
			if y == "2026" || y == "TA 2026" {
				year = 2026
			}
			title := mrbString(row, spec.titleCol)
			lab := mrbLab(mrbString(row, spec.labCol))
			if year == 0 || title == "" || title == "-" || lab == "" {
				continue
			}
			status := mrbString(row, spec.statusCol)
			if spec.sheet == "KTI" && status == "" {
				status = mrbString(row, "D")
			}
			category, series := strconv.Itoa(year), "Catatan lainnya"
			if spec.sheet == "KTI" {
				category, series = lab, strconv.Itoa(year)
			} else {
				series = mrbStage(status, spec.sheet)
			}
			spec.plot.add(book, spec.sheet, r, spec.titleCol, category, series, strconv.Itoa(year), lab, spec.plot.Unit, mrbPointer(1), status, title)
		}
	}
	push(kti)
	push(development)
	push(recal)
	guides := mrbNewPlot("guidelines", "Panduan SNSU yang telah diterbitkan", "column", "Stok panduan dilaporkan pada C5:C9. Rencana review 2026 tidak dihitung sebagai panduan baru.", "panduan")
	for r := 5; r <= 9; r++ {
		row := book["Panduan SNSU"][r]
		lab := mrbLab(mrbString(row, "B"))
		guides.add(book, "Panduan SNSU", r, "C", lab, "Diterbitkan", "Stok tanpa tanggal", lab, "panduan", book.number("Panduan SNSU", fmt.Sprintf("C%d", r)), mrbString(row, "J"), lab)
	}
	push(guides)
	ilc := mrbNewPlot("ilc", "Partisipasi ILC menurut jenis perbandingan", "column", "Catatan ILC yang memiliki lab dan nama perbandingan atau artefak. Tahun tidak disimpulkan dari teks; status asli dan periode rencana tersedia di tabel. Pengukuran selesai tidak otomatis berarti hasil akhir diterbitkan.", "kegiatan")
	for r := 5; r <= 23; r++ {
		row := book["ILC"][r]
		lab := mrbLab(mrbString(row, "B"))
		title := mrbString(row, "C")
		if title == "" || title == "-" {
			title = mrbString(row, "D")
		}
		if lab == "" || title == "" || title == "-" {
			continue
		}
		kind := mrbString(row, "I")
		if kind == "" {
			kind = "Jenis belum tercatat"
		}
		ilc.add(book, "ILC", r, "C:D", kind, "Partisipasi", "Lintas periode", lab, "kegiatan", mrbPointer(1), mrbString(row, "F"), title)
	}
	push(ilc)
	training := mrbNewPlot("training", "Program pengembangan kompetensi SDM", "column", "Menghitung judul program, bukan jumlah peserta atau orang unik. Baris yang hanya berisi nomor/lanjutan nama tidak dihitung sebagai program baru.", "program")
	year := 0
	for r := 69; r <= 89; r++ {
		row := book["SDM"][r]
		if y := mrbString(row, "B"); y == "2025" || y == "2026" {
			year, _ = strconv.Atoi(y)
		}
		title := mrbString(row, "C")
		if year > 0 && title != "" {
			training.add(book, "SDM", r, "C", strconv.Itoa(year), "Program", strconv.Itoa(year), "MRB", "program", mrbPointer(1), mrbString(row, "E"), title)
		}
	}
	push(training)
	sni := mrbNewPlot("sni", "Dukungan SNI Biologi menurut tahun penetapan", "column", "Nomor SNI dalam daftar keterlibatan penyusunan, dikelompokkan menurut tahun penetapan yang tertulis. Daftar potensi dukungan tanpa tahun tidak dimasukkan.", "entri SNI")
	for r := 5; r <= 31; r++ {
		row := book["Dukungan SNI"][r]
		y := mrbString(row, "E")
		title := mrbString(row, "C")
		if y != "" && title != "" {
			sni.add(book, "Dukungan SNI", r, "C", y, "Keterlibatan", y, "Biologi", "entri SNI", mrbPointer(1), mrbString(row, "A"), title)
		}
	}
	push(sni)
	maintenance := mrbNewPlot("maintenance", "Pemeliharaan sarpras · status catatan", "stacked-column", "Catatan pemeliharaan 2025/2026. Selesai adalah status pekerjaan, bukan bukti pembayaran; penerimaan sebagian unit tetap mengikuti keterangan asli.", "kegiatan")
	estimates := mrbNewPlot("maintenance-estimates", "Estimasi biaya pemeliharaan", "bar", "Estimasi tahunan 2025–2026 pada sumber, bukan realisasi pengeluaran. Rincian bulanan dan cutoff resmi belum tersedia. Angka nol dan tanda '-' tidak membuktikan kebutuhan tanpa biaya; nilai yang belum diisi tetap kosong. Nama lengkap pekerjaan dan status tersedia di tabel.", "IDR")
	year = 0
	for r := 6; r <= 41; r++ {
		row := book["Pemeliharaan SARPRAS"][r]
		if y := mrbString(row, "B"); y == "2025" || y == "2026" {
			year, _ = strconv.Atoi(y)
		}
		title := mrbString(row, "D")
		lab := mrbString(row, "C")
		if title == "" || lab == "" || year == 0 {
			continue
		}
		status := mrbString(row, "F")
		maintenance.add(book, "Pemeliharaan SARPRAS", r, "D", strconv.Itoa(year), mrbStage(status, "Pemeliharaan"), strconv.Itoa(year), lab, "kegiatan", mrbPointer(1), status, title)
		n := book.number("Pemeliharaan SARPRAS", fmt.Sprintf("E%d", r))
		if mrbString(row, "E") == "-" {
			n = nil
		}
		estimates.add(book, "Pemeliharaan SARPRAS", r, "E", fmt.Sprintf("%d · %s · %s", year, mrbString(row, "B"), title), "Estimasi", strconv.Itoa(year), lab, "IDR", n, status, title)
	}
	push(maintenance)
	push(estimates)
	return data
}
func mrbIndicatorNumber(v any) *float64 {
	s := strings.TrimSpace(textValue(v))
	if s == "" || s == "-" {
		return nil
	}
	parts := strings.Fields(s)
	if len(parts) == 0 {
		return nil
	}
	return mrbNumeric(parts[0])
}
func mrbStage(s, sheet string) string {
	s = strings.ToLower(s)
	switch {
	case s == "":
		return "Status belum diisi"
	case strings.Contains(s, "selesai") && !strings.Contains(s, "belum selesai") && !strings.Contains(s, "tidak selesai"):
		return "Selesai tercatat"
	case sheet == "Rekal" && strings.Contains(s, "diterima"):
		return "Alat diterima"
	case sheet == "Rekal" && strings.Contains(s, "dikirim"):
		return "Pengiriman"
	default:
		return "Proses / rencana lainnya"
	}
}
func (api *spartaAPI) mrbPerformance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	data, err := api.fetchMrbOverview(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber rekap MRB belum dapat dimuat"})
		return
	}
	if directorateScope(r.Context()) == "SNSU_MRB" {
		data = scopeMrbPerformance(data)
	}
	writeJSON(w, 200, data)
}
func (api *spartaAPI) loadMrbTable(r *http.Request) (*tableData, int, error) {
	if status, err := api.authorizeExploration(r); err != nil {
		return nil, status, err
	}
	q := r.URL.Query()
	if year := q.Get("year"); year != "" && year != "0" {
		n, err := strconv.Atoi(year)
		if err != nil || n < 2020 || n > 2029 {
			return nil, 400, errors.New("Tahun rekap MRB tidak valid")
		}
	}
	var all mrbPerformanceData
	var err error
	pnbpScope := directorateScope(r.Context())
	switch q.Get("metric") {
	case "pnbp", "pnbp-monthly", "pnbp-quarterly":
		// These plots are reported workbook cells. Loading the full historical
		// certificate population for each chart/year request is unrelated to
		// their values and can exhaust the HTTP write deadline in parallel.
		var book mrbBook
		book, _, err = api.fetchMrbBook(r.Context())
		if err == nil {
			all.Charts = []mrbPlot{buildScopedPNBPPlot(book, q.Get("metric"), pnbpScope)}
		}
	default:
		all, err = api.fetchMrbPerformance(r.Context())
	}
	if err != nil {
		return nil, 503, errors.New("Sumber rekap MRB belum dapat dimuat")
	}
	if directorateScope(r.Context()) == "SNSU_MRB" {
		all = scopeMrbPerformance(all)
	}
	var plot *mrbPlot
	for i := range all.Charts {
		if all.Charts[i].ID == q.Get("metric") {
			plot = &all.Charts[i]
			break
		}
	}
	if q.Get("metric") == "budget" {
		book, _, fetchErr := api.fetchMrbBook(r.Context())
		if fetchErr != nil {
			return nil, 503, errors.New("Sumber anggaran belum dapat dimuat")
		}
		budget := buildMrbBudget(book)
		plot = &budget
	}
	if plot == nil {
		return nil, 400, errors.New("Indikator MRB tidak valid")
	}
	data := newExplorationTable(plot.Title, "Periode sumber (bukan tanggal kejadian)", []tableColumn{{"Kategori", "text"}, {"Seri", "text"}, {"Tahun Sumber", "text"}, {"Laboratorium", "text"}, {"Nilai", "number"}, {"Satuan", "text"}, {"Status / Keterangan", "text"}, {"Judul / Subjek", "text"}}, []string{"Kategori", "Seri", "Tahun Sumber", "Laboratorium", "Status / Keterangan"})
	if plot.ID == "certificates" {
		data.Title = "Sertifikat yang dilaporkan MRB"
	}
	if plot.ID == "pnbp-monthly" {
		data.Title = "PNBP pelaporan " + pnbpReportingLabel(pnbpScope) + " per bulan"
	}
	if plot.ID == "pnbp-quarterly" {
		data.Title = "PNBP pelaporan " + pnbpReportingLabel(pnbpScope) + " per triwulan"
	}
	if isPNBPMetric(plot.ID) {
		data.ReportingDirectorate = pnbpReportingCode(pnbpScope)
	}
	data.SourceLabel, data.GrainNote = plot.SourceLabel, plot.GrainNote
	if plot.ID == "certificates" {
		data.DateLabel = "Tanggal pengesahan (rekap Biologi tanpa tanggal)"
	}
	weight := 4
	data.WeightCol = &weight
	if plot.Unit == "IDR" {
		data.AmountCol = 4
		data.Columns[4].Type = "currency"
	}
	for _, o := range plot.Observations {
		if field := q.Get("field"); field != "" && o.Lab != explorationLabName(field) {
			continue
		}
		if year := q.Get("year"); year != "" && year != "0" && o.Year != year {
			continue
		}
		var value any
		if o.Value != nil {
			value = *o.Value
		}
		extra := map[string]string{"Lembar sumber": o.Sheet, "Baris sumber": strconv.Itoa(o.Row), "Sel sumber": o.Cell, "Catatan indikator": plot.Note, "Asal data": "Rekap Excel pelaporan MRB"}
		cells := o.Source.Cells
		if isPNBPMetric(plot.ID) {
			cells = pnbpSourceCells(o.Source, pnbpScope)
			extra["Asal data"] = "Rekap Excel pelaporan " + pnbpReportingLabel(pnbpScope)
		}
		if plot.ID == "maintenance-estimates" {
			extra[maintenanceStatusGroup] = mrbStage(o.Status, "Pemeliharaan")
			extra[maintenanceEstimateGroup] = maintenanceEstimateState(value)
		}
		day := ""
		if o.Sheet == "tb_pendaftarankalibrasi" {
			extra["Asal data"] = "SQL SPARTA · versi sumber aktif pada respons"
			day = tableDay(textValue(o.Source.Cells["attr_pengesahan"]))
		}
		keys := []string{}
		for k := range cells {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			extra[mrbSourceCellLabel(o, k)] = textValue(cells[k])
		}
		addExplorationRow(data, o.ID, "baris_impor · "+o.Sheet, o.Source.ID, day, []any{o.Category, o.Series, o.Year, o.Lab, value, o.Unit, o.Status, o.Subject}, extra)
	}
	data.SourceTotal = len(data.Records)
	configureTablePeriod(data, q)
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if q.Get("category") != "" {
		return nil, 400, errors.New("Gunakan filter kolom untuk rekap MRB")
	}
	if err = filterTableFacets(data, q); err != nil {
		return nil, 400, err
	}
	filterTable(data, q.Get("q"), q.Get("from"), q.Get("to"))
	if err = selectTableRows(data, r); err != nil {
		return nil, 400, err
	}
	group := q.Get("group")
	if group == "" {
		group = "Kategori"
	}
	valid := false
	for _, g := range data.Groups {
		if g == group {
			valid = true
		}
	}
	if !valid {
		return nil, 400, errors.New("Kelompok diagram tidak valid")
	}
	data.Chart = buildTableChart(data, group)
	data.Chart.Title = data.Title
	data.Chart.ValueLabel = plot.Unit
	if err = configureTableChart(data, q); err != nil {
		return nil, 400, err
	}
	// The drill-down sums numeric observations, never counts aggregate rows as people.
	if group == "Kategori" {
		data.Chart.Points = []tablePoint{}
		data.Chart.Series = []tableSeries{}
		data.Chart.SeriesGroup = "Seri"
		categories := []string{}
		for _, cat := range plot.Categories {
			point := tablePoint{Label: cat, Missing: true}
			found := false
			for _, row := range data.Records {
				if row.Groups["Kategori"] == cat {
					found = true
					if row.Cells[4] != nil {
						point.Missing = false
						point.Value += tableNumber(row.Cells[4])
					}
				}
			}
			if found {
				categories = append(categories, cat)
				data.Chart.Points = append(data.Chart.Points, point)
			}
		}
		if len(plot.Series) > 1 {
			for _, s := range plot.Series {
				series := tableSeries{Label: s.Label, Color: s.Color, Values: make([]float64, len(categories)), Missing: make([]bool, len(categories))}
				for i, cat := range categories {
					series.Missing[i] = true
					for _, row := range data.Records {
						if row.Groups["Kategori"] == cat && row.Groups["Seri"] == s.Label && row.Cells[4] != nil {
							series.Missing[i] = false
							series.Values[i] += tableNumber(row.Cells[4])
						}
					}
				}
				data.Chart.Series = append(data.Chart.Series, series)
			}
		}
	}
	if plot.ID == "ilc" {
		configureILCComparison(data)
	}
	data.Metrics = mrbInsightMetrics(data, plot)
	if plot.ID == "maintenance-estimates" {
		data.MaintenanceReview = summarizeMaintenance(data)
	}
	if plot.ID == "budget" {
		data.BudgetReview = summarizeBudget(data)
	}
	if plot.ID == "pnbp-quarterly" && group == "Kategori" {
		configurePNBPQuarterChart(data, q, pnbpQuarterLabCount(q, data.ReportingDirectorate))
	}
	data.Query = q
	return data, 200, nil
}

func buildMrbBudget(book mrbBook) mrbPlot {
	plot := mrbNewPlot("budget", "Anggaran PNBP MRB · pagu dan penggunaan", "grouped-column", "Pagu dan penggunaan dana PNBP dilaporkan; bukan seluruh pagu direktorat. Nilai yang belum diisi tetap kosong.", "IDR")
	for row := 7; row <= 11; row++ {
		year := mrbString(book["Rekap PNBP"][row], "B")
		for index, column := range []string{"E", "F"} {
			plot.add(book, "Rekap PNBP", row, column, year, []string{"Pagu", "Penggunaan"}[index], year, "MRB", "IDR", book.number("Rekap PNBP", fmt.Sprintf("%s%d", column, row)), "", "Anggaran bersumber PNBP")
		}
	}
	mrbFinishPlot(&plot)
	return plot
}
