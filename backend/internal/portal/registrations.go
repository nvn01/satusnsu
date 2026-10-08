package portal

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Registration analytics uses the request grain, including work that has not
// produced a certificate. Source identifiers are provenance, not app domains.
func (api *spartaAPI) registrationScope(w http.ResponseWriter, r *http.Request) (int, string, bool) {
	year := 2026
	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 2020 || parsed > 2100 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tahun tidak valid"})
			return 0, "", false
		}
		year = parsed
	}
	field := api.division
	if field == "" {
		field = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("field")))
	}
	if len(field) > 64 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bidang tidak valid"})
		return 0, "", false
	}
	return year, field, true
}

func (api *spartaAPI) registrationSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	year, field, ok := api.registrationScope(w, r)
	if !ok {
		return
	}
	start, end := fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-01-01", year+1)
	rows, err := api.db.Query(r.Context(), `
		SELECT EXTRACT(MONTH FROM p.tanggal_daftar)::int,
		       COALESCE(p.bidang_sumber, 'tidak-terpetakan'),
		       COALESCE(p.status_analitik, 'unknown'), count(*)::int
		FROM permohonan_layanan p
		LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		WHERE p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
		  AND p.tanggal_daftar >= $1::date AND p.tanggal_daftar < $2::date
		  AND ($3='' OR p.bidang_sumber=$3)
		  AND ($4='' OR l.kode_direktorat::text=$4)
		GROUP BY 1,2,3 ORDER BY 1,2,3`, start, end, field, directorateScope(r.Context()))
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data permohonan belum tersedia"})
		return
	}
	defer rows.Close()
	monthly := make([]int, 12)
	byField, byStatus := map[string]int{}, map[string]int{}
	total := 0
	for rows.Next() {
		var month, count int
		var sourceField, status string
		if err := rows.Scan(&month, &sourceField, &status, &count); err != nil || month < 1 || month > 12 {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data permohonan belum tersedia"})
			return
		}
		monthly[month-1] += count
		byField[sourceField] += count
		byStatus[status] += count
		total += count
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data permohonan belum tersedia"})
		return
	}
	var checksum, fileName string
	_ = api.db.QueryRow(r.Context(), `
		SELECT COALESCE(checksum_berkas,''), COALESCE(nama_berkas_asli,'')
		FROM batch_impor WHERE sistem_sumber='SPARTA' AND nama_berkas_asli='db_sparta_230926.sql'
		ORDER BY diunggah_pada DESC LIMIT 1`).Scan(&checksum, &fileName)
	writeJSON(w, http.StatusOK, map[string]any{
		"year": year, "field": field, "total": total, "monthly": monthly,
		"byField": byField, "byStatus": byStatus,
		"source": map[string]any{"system": "SPARTA", "file": fileName, "sha256": checksum,
			"grain": "one source registration", "excluded": "source-deleted or undated rows"},
	})
}

func (api *spartaAPI) registrationRecords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	year, field, ok := api.registrationScope(w, r)
	if !ok {
		return
	}
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 10000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Halaman tidak valid"})
			return
		}
		page = parsed
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pencarian terlalu panjang"})
		return
	}
	start, end := fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-01-01", year+1)
	filter := ` FROM permohonan_layanan p LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		WHERE p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
		  AND p.tanggal_daftar >= $1::date AND p.tanggal_daftar < $2::date
		  AND ($3='' OR p.bidang_sumber=$3)
		  AND ($4='' OR p.nomor_pesanan ILIKE '%'||$4||'%' OR p.nomor_registrasi ILIKE '%'||$4||'%'
		       OR COALESCE(p.nama_pemilik,'') ILIKE '%'||$4||'%'
		       OR COALESCE(p.nama_alat,'') ILIKE '%'||$4||'%')`
	filter += ` AND ($5='' OR l.kode_direktorat::text=$5)`
	var total int
	if err := api.db.QueryRow(r.Context(), `SELECT count(*)::int`+filter, start, end, field, search, directorateScope(r.Context())).Scan(&total); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	rows, err := api.db.Query(r.Context(), `SELECT p.id_sumber, COALESCE(p.nomor_pesanan,''), COALESCE(p.nomor_registrasi,''),
		COALESCE(p.bidang_sumber,''), COALESCE(p.nama_pemilik,''), COALESCE(p.nama_alat,''),
		COALESCE(p.status_sumber,''), COALESCE(p.status_analitik,''), p.tanggal_daftar::text,
		COALESCE(p.nomor_sertifikat_sumber,''), COALESCE(p.tanggal_pengesahan_sumber::text,'')`+filter+`
		ORDER BY p.tanggal_daftar DESC, p.id_sumber DESC LIMIT 25 OFFSET $6`,
		start, end, field, search, directorateScope(r.Context()), (page-1)*25)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	defer rows.Close()
	type record struct {
		SourceID     string `json:"sourceId"`
		Order        string `json:"order"`
		Registration string `json:"registration"`
		Field        string `json:"field"`
		Owner        string `json:"owner"`
		Instrument   string `json:"instrument"`
		SourceStatus string `json:"sourceStatus"`
		Status       string `json:"status"`
		Registered   string `json:"registered"`
		Certificate  string `json:"certificate"`
		Authorized   string `json:"authorized"`
	}
	records := []record{}
	for rows.Next() {
		var item record
		if err := rows.Scan(&item.SourceID, &item.Order, &item.Registration, &item.Field,
			&item.Owner, &item.Instrument, &item.SourceStatus, &item.Status, &item.Registered,
			&item.Certificate, &item.Authorized); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
			return
		}
		records = append(records, item)
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"year": year, "field": field, "total": total,
		"page": page, "pageSize": 25, "records": records})
}
