package portal

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
 "time"
)

const recapJulyChecksum = "6e3bca9968d67c0fef1b10eead8212fad998fc8bf0f89454da21f9ab55519728"

type recapCertificate struct {
	ID, Certificate, Order, Owner, Field, Agency, Category, Date string
	Year                                                         int
	Amount                                                       *float64
}
type recapCustomer struct {
	ID, Owner, Field string
	Year, Count      int
	Amount           float64
	Certificates     []string
}
type recapBin struct {
	Label     string  `json:"label"`
	Count     int     `json:"count"`
	Amount    float64 `json:"amount"`
	Low, High float64 `json:"-"`
}
type recapAnnual struct {
	Year            int     `json:"year"`
	Certificates    int     `json:"certificates"`
	Customers       int     `json:"customers"`
	RepeatCustomers int     `json:"repeatCustomers"`
	Amount          float64 `json:"amount"`
}
type recapAgency struct {
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	Certificates int     `json:"certificates"`
	Customers    int     `json:"customers"`
	Amount       float64 `json:"amount"`
}
type explorationSource struct {
	Mode         string   `json:"mode"`
	Label        string   `json:"label"`
	Cutoff       string   `json:"cutoff"`
	SourceRows   int      `json:"sourceRows"`
	Unclassified int      `json:"unclassified"`
	Notes        []string `json:"notes"`
}

var explorationFields = []string{"massa", "panjang", "akustik", "radiasipengion", "pr", "kelistrikan", "waktu&frekuensi", "suhu", "metkim", "biologi"}
var explorationFieldNames = map[string]string{
	"massa": "Massa", "panjang": "Panjang", "akustik": "Akustik dan Vibrasi", "radiasipengion": "Radiasi Pengion",
	"pr": "Fotometri dan Radiometri", "kelistrikan": "Kelistrikan", "waktu&frekuensi": "Waktu dan Frekuensi",
	"suhu": "Suhu", "metkim": "Kimia", "biologi": "Biologi", "": "SNSU keseluruhan",
}

func explorationFilter(q url.Values, minYear int, allowAll bool) (int, string, error) {
	year := 2026
	if q.Get("year") != "" {
		var err error
		year, err = strconv.Atoi(q.Get("year"))
		if err != nil || (year != 0 || !allowAll) && (year < minYear || year > 2026) {
			return 0, "", errors.New("Tahun tidak valid")
		}
	}
	field := q.Get("field")
	if _, ok := explorationFieldNames[field]; !ok {
		return 0, "", errors.New("Bidang tidak valid")
	}
	return year, field, nil
}

func (api *spartaAPI) authorizeExploration(r *http.Request) (int, error) {
	if _, err := api.currentUser(r.Context(), r); err != nil {
		return 401, errors.New("Silakan masuk")
	}
	if api.application != "main-portal" {
		return 403, errors.New("Analisis lintas laboratorium memerlukan akses portal SNSU")
	}
	return 200, nil
}

// Read one named snapshot at a time. July row identities and names are never
// mixed with the subsequently corrected September certificate publication.
func (api *spartaAPI) fetchRecap(ctx context.Context, mode string) ([]recapCertificate, explorationSource, error) {
	if mode == "" {
		mode = "july"
	}
	type snapshot struct {
		items  []recapCertificate
		source explorationSource
	}
	result, err := cachedReportSource(ctx, "recap/"+mode, func() (snapshot, error) {
		items, source, err := api.fetchRecapUncached(ctx, mode)
		return snapshot{items, source}, err
	})
	return result.items, result.source, err
}

func (api *spartaAPI) fetchRecapUncached(ctx context.Context, mode string) ([]recapCertificate, explorationSource, error) {
	source := explorationSource{Mode: mode, Notes: []string{
		"Pelanggan eksternal (E); tahun mengikuti awalan nomor sertifikat S.21–S.26 seperti Rekap2.",
		"Nilai tagihan sertifikat, bukan bukti penerimaan PNBP. Nama pelanggan dibedakan tanpa menggabungkan unit kerja.",
		"Batas kelompok konsisten: > Rp5 juta, termasuk Rp5.000.001. Tiga sel Excel 2021 memakai > Rp5.000.001; label Kimia juga diselaraskan dengan rumusnya.",
	}}
	var sql string
	var args []any
	switch mode {
	case "july":
		source.Label, source.Cutoff = "Workbook Rekap2 · Juli 2026", "2026-07-31"
		sql = `SELECT r.id::text, COALESCE(d->>'No. Sertifikat',''), COALESCE(d->>'No. Order',''),
            COALESCE(d->>'Nama Pemilik',''), COALESCE(d->>'Bidang SNSU',''),
            COALESCE(d->>'Singkatan K/L/D',''), COALESCE(d->>'Status (huruf)',''),
            COALESCE(d->>'Tgl Pengesahan',''), (d->>'Harga (Angka)')::double precision
            FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
            CROSS JOIN LATERAL (SELECT r.data_mentah d) x
            WHERE b.checksum_berkas=$1 AND r.lembar_sumber='Olahan' AND d->>'Jenis Pelanggan'='E'
            AND ($2::text='' OR CASE lower(d->>'Bidang SNSU')
              WHEN 'massa' THEN 'SNSU_MRB' WHEN 'panjang' THEN 'SNSU_MRB' WHEN 'akustik' THEN 'SNSU_MRB'
              WHEN 'radiasipengion' THEN 'SNSU_MRB' WHEN 'biologi' THEN 'SNSU_MRB'
              WHEN 'pr' THEN 'SNSU_TK' WHEN 'kelistrikan' THEN 'SNSU_TK' WHEN 'waktu&frekuensi' THEN 'SNSU_TK'
              WHEN 'suhu' THEN 'SNSU_TK' WHEN 'metkim' THEN 'SNSU_TK' END=$2)
            ORDER BY r.id`
		args = []any{recapJulyChecksum, directorateScope(ctx)}
	case "latest":
		source.Label = "Sertifikat terpublikasi"
  var asOf *time.Time
  if err:=api.db.QueryRow(ctx,`SELECT max(tanggal_data_sumber) FROM fakta_sertifikat f WHERE `+certificateScopeSQL("f",1),directorateScope(ctx)).Scan(&asOf);err!=nil{return nil,source,err}
  if asOf!=nil{source.Cutoff=asOf.Format("2006-01-02")}
		source.Notes = append(source.Notes, "Publikasi terbaru memakai koreksi nama dan klasifikasi yang tersedia; sertifikat tanpa kode E tidak diasumsikan sebagai eksternal.")
		sql = `SELECT nomor_sertifikat,nomor_sertifikat,COALESCE(nomor_pesanan,''),COALESCE(nama_pemilik,''),
            bidang_pengukuran,COALESCE(singkatan_instansi_pemerintah,''),COALESCE(kode_kategori_pemilik,''),
            tanggal_pengesahan::text,harga_tagihan_rupiah::double precision
            FROM fakta_sertifikat f WHERE kode_relasi_pelanggan='E' AND ` + certificateScopeSQL("f", 1) + ` ORDER BY nomor_sertifikat`
		args = []any{directorateScope(ctx)}
		if err := api.db.QueryRow(ctx, `SELECT count(*) FROM fakta_sertifikat f WHERE kode_relasi_pelanggan IS NULL AND `+certificateScopeSQL("f", 1), directorateScope(ctx)).Scan(&source.Unclassified); err != nil {
			return nil, source, err
		}
	default:
		return nil, source, errors.New("Snapshot tidak valid")
	}
	rows, err := api.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, source, err
	}
	defer rows.Close()
	items := []recapCertificate{}
	for rows.Next() {
		var c recapCertificate
		if err := rows.Scan(&c.ID, &c.Certificate, &c.Order, &c.Owner, &c.Field, &c.Agency, &c.Category, &c.Date, &c.Amount); err != nil {
			return nil, source, err
		}
		if len(c.Certificate) >= 4 && strings.HasPrefix(strings.ToUpper(c.Certificate), "S.") {
			y, e := strconv.Atoi(c.Certificate[2:4])
			if e == nil {
				c.Year = 2000 + y
			}
		}
		items = append(items, c)
	}
	source.SourceRows = len(items)
	if source.Mode == "july" && len(items) == 0 {
		return nil, source, errors.New("Workbook Rekap2 belum tersedia")
	}
	return items, source, rows.Err()
}

func selectRecap(items []recapCertificate, year int, field string) []recapCertificate {
	selected := []recapCertificate{}
	for _, c := range items {
		if (year == 0 && c.Year >= 2021 && c.Year <= 2026 || c.Year == year) && (field == "" || c.Field == field) {
			selected = append(selected, c)
		}
	}
	return selected
}

func recapCustomers(items []recapCertificate, field string) []recapCustomer {
	groups := map[string]*recapCustomer{}
	for _, c := range items {
		if c.Owner == "" {
			continue
		}
		key := fmt.Sprintf("%d\x00%s", c.Year, strings.ToLower(c.Owner))
		g := groups[key]
		if g == nil {
			sum := sha256.Sum256([]byte(field + "\x00" + key))
			g = &recapCustomer{ID: fmt.Sprintf("customer:%x", sum), Owner: c.Owner, Field: field, Year: c.Year, Certificates: []string{}}
			groups[key] = g
		}
		g.Count++
		if c.Amount != nil {
			g.Amount += *c.Amount
		}
		g.Certificates = append(g.Certificates, c.Certificate)
	}
	result := []recapCustomer{}
	for _, g := range groups {
		sort.Strings(g.Certificates)
		result = append(result, *g)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Year != result[j].Year {
			return result[i].Year < result[j].Year
		}
		return strings.ToLower(result[i].Owner) < strings.ToLower(result[j].Owner)
	})
	return result
}

func frequencyBins(field string) []recapBin {
	if field == "" {
		return []recapBin{{Label: ">40", Low: 40}, {Label: "31–40", Low: 30, High: 40}, {Label: "21–30", Low: 20, High: 30}, {Label: "11–20", Low: 10, High: 20}, {Label: "6–10", Low: 5, High: 10}, {Label: "1–5", Low: 0, High: 5}}
	}
	return []recapBin{{Label: ">20", Low: 20}, {Label: "11–20", Low: 10, High: 20}, {Label: "6–10", Low: 5, High: 10}, {Label: "3–5", Low: 2, High: 5}, {Label: "1–2", Low: 0, High: 2}}
}
func contributionBins(field string) []recapBin {
	if field == "" {
		return []recapBin{{Label: ">Rp50 juta", Low: 50e6}, {Label: ">Rp40–50 juta", Low: 40e6, High: 50e6}, {Label: ">Rp30–40 juta", Low: 30e6, High: 40e6}, {Label: ">Rp20–30 juta", Low: 20e6, High: 30e6}, {Label: ">Rp10–20 juta", Low: 10e6, High: 20e6}, {Label: ">Rp5–10 juta", Low: 5e6, High: 10e6}, {Label: "Rp0–5 juta (>0)", High: 5e6}}
	}
	return []recapBin{{Label: ">Rp30 juta", Low: 30e6}, {Label: ">Rp20–30 juta", Low: 20e6, High: 30e6}, {Label: ">Rp10–20 juta", Low: 10e6, High: 20e6}, {Label: ">Rp5–10 juta", Low: 5e6, High: 10e6}, {Label: "Rp0–5 juta (>0)", High: 5e6}}
}
func certificatePriceBins() []recapBin {
	return []recapBin{{Label: ">Rp5 juta", Low: 5e6}, {Label: ">Rp4–5 juta", Low: 4e6, High: 5e6}, {Label: ">Rp3–4 juta", Low: 3e6, High: 4e6}, {Label: ">Rp2–3 juta", Low: 2e6, High: 3e6}, {Label: ">Rp1–2 juta", Low: 1e6, High: 2e6}, {Label: "Rp0–1 juta", Low: -1, High: 1e6}}
}
func recapBinIndex(bins []recapBin, value float64) int {
	for i, b := range bins {
		if value > b.Low && (b.High == 0 || value <= b.High) {
			return i
		}
	}
	return -1
}
func populateRecapBins(items []recapCertificate, field, metric string) []recapBin {
	if metric == "price" {
		bins := certificatePriceBins()
		for _, c := range items {
			if c.Amount != nil {
				if i := recapBinIndex(bins, *c.Amount); i >= 0 {
					bins[i].Count++
					bins[i].Amount += *c.Amount
				}
			}
		}
		return bins
	}
	bins := frequencyBins(field)
	if metric == "contribution" {
		bins = contributionBins(field)
	}
	for _, g := range recapCustomers(items, field) {
		v := float64(g.Count)
		if metric == "contribution" {
			v = g.Amount
		}
		if i := recapBinIndex(bins, v); i >= 0 {
			bins[i].Count++
			bins[i].Amount += g.Amount
		}
	}
	return bins
}
func summarizeRecap(items []recapCertificate, year int, field string) recapAnnual {
	a := recapAnnual{Year: year, Certificates: len(items)}
	customers := recapCustomers(items, field)
	a.Customers = len(customers)
	for _, g := range customers {
		if g.Count >= 2 {
			a.RepeatCustomers++
		}
	}
	for _, c := range items {
		if c.Amount != nil {
			a.Amount += *c.Amount
		}
	}
	return a
}
func governmentRecap(items []recapCertificate) []recapAgency {
	groups := map[string]*recapAgency{}
	owners := map[string]map[string]bool{}
	for _, c := range items {
		if !isRecapGovernment(c) {
			continue
		}
		name := c.Agency
		if name == "" {
			name = "Instansi belum diisi"
		}
		g := groups[name]
		if g == nil {
			g = &recapAgency{Name: name, Category: c.Category}
			groups[name] = g
			owners[name] = map[string]bool{}
		}
		g.Certificates++
		if c.Amount != nil {
			g.Amount += *c.Amount
		}
		owners[name][strings.ToLower(c.Owner)] = true
	}
	result := []recapAgency{}
	for name, g := range groups {
		g.Customers = len(owners[name])
		result = append(result, *g)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Certificates == result[j].Certificates {
			return result[i].Name < result[j].Name
		}
		return result[i].Certificates > result[j].Certificates
	})
	return result
}
func isRecapGovernment(c recapCertificate) bool {
	if c.Category == "PP" || c.Category == "PD" || c.Category == "TN" {
		return true
	}
	for _, name := range recapAgencyRows {
		if strings.EqualFold(c.Agency, name) {
			return true
		}
	}
	return false
}

func (api *spartaAPI) certificateRecap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	year, field, err := explorationFilter(r.URL.Query(), 2021, false)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	mode := r.URL.Query().Get("snapshot")
	if mode != "" && mode != "july" && mode != "latest" {
		writeJSON(w, 400, map[string]string{"error": "Snapshot tidak valid"})
		return
	}
	items, source, err := api.fetchRecap(r.Context(), mode)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber rekap belum dapat dimuat"})
		return
	}
	selected := selectRecap(items, year, field)
	annual := []recapAnnual{}
	for y := 2021; y <= 2026; y++ {
		annual = append(annual, summarizeRecap(selectRecap(items, y, field), y, field))
	}
	customers := recapCustomers(selected, field)
	sort.Slice(customers, func(i, j int) bool {
		if customers[i].Amount == customers[j].Amount {
			return customers[i].ID < customers[j].ID
		}
		return customers[i].Amount > customers[j].Amount
	})
	top := []map[string]any{}
	topAmount := 0.0
	for i, g := range customers {
		if i >= 10 {
			break
		}
		topAmount += g.Amount
		top = append(top, map[string]any{"label": g.Owner, "count": g.Count, "amount": g.Amount})
	}
	writeJSON(w, 200, map[string]any{"source": source, "summary": summarizeRecap(selected, year, field), "annual": annual,
		"frequency": populateRecapBins(selected, field, "frequency"), "contribution": populateRecapBins(selected, field, "contribution"),
		"prices": populateRecapBins(selected, field, "price"), "government": governmentRecap(selected), "topCustomers": top, "topTenAmount": topAmount})
}
