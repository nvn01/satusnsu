package massa

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (api *spartaAPI) certificateSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	year := 2026
	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 2000 || parsed > 2100 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tahun tidak valid"})
			return
		}
		year = parsed
	}
	through := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	if raw := r.URL.Query().Get("through"); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil || parsed.Year() != year {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tanggal tidak valid"})
			return
		}
		through = parsed
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT EXTRACT(MONTH FROM tanggal_pengesahan)::int, count(*)::int
		FROM fakta_sertifikat
		WHERE tanggal_pengesahan >= make_date($1,1,1) AND tanggal_pengesahan <= $2::date
		  AND ($3='' OR bidang_pengukuran=$3)
		GROUP BY 1 ORDER BY 1`, year, through.Format("2006-01-02"), api.division)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Ringkasan belum tersedia"})
		return
	}
	defer rows.Close()
	monthly := make([]int, 12)
	for rows.Next() {
		var month, count int
		if err := rows.Scan(&month, &count); err != nil || month < 1 || month > 12 {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Ringkasan belum tersedia"})
			return
		}
		monthly[month-1] = count
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Ringkasan belum tersedia"})
		return
	}
	total := 0
	for _, count := range monthly {
		total += count
	}
	writeJSON(w, http.StatusOK, map[string]any{"year": year, "through": through.Format("2006-01-02"), "total": total, "monthly": monthly})
}

type certificateYear struct {
	Year     int `json:"year"`
	Total    int `json:"total"`
	MRB      int `json:"mrb"`
	TK       int `json:"tk"`
	Massa    int `json:"massa"`
	External int `json:"external"`
	Internal int `json:"internal"`
	Interlab int `json:"interlab"`
}

func (api *spartaAPI) certificateHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT EXTRACT(YEAR FROM tanggal_pengesahan)::int, count(*)::int,
		       count(*) FILTER (WHERE kode_direktorat='SNSU_MRB')::int,
		       count(*) FILTER (WHERE kode_direktorat='SNSU_TK')::int,
		       count(*) FILTER (WHERE bidang_pengukuran='massa')::int,
		       count(*) FILTER (WHERE kode_relasi_pelanggan='E')::int,
		       count(*) FILTER (WHERE kode_relasi_pelanggan='IL')::int,
		       count(*) FILTER (WHERE kode_relasi_pelanggan='AL')::int
		FROM fakta_sertifikat
		WHERE ($1='' OR bidang_pengukuran=$1)
		GROUP BY 1 ORDER BY 1`, api.division)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Riwayat belum tersedia"})
		return
	}
	defer rows.Close()
	years := []certificateYear{}
	for rows.Next() {
		var year certificateYear
		if err := rows.Scan(&year.Year, &year.Total, &year.MRB, &year.TK,
			&year.Massa, &year.External, &year.Internal, &year.Interlab); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Riwayat belum tersedia"})
			return
		}
		years = append(years, year)
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Riwayat belum tersedia"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"years": years})
}

type certificateRecord struct {
	Certificate    string `json:"certificate"`
	Order          string `json:"order"`
	Field          string `json:"field"`
	Directorate    string `json:"directorate"`
	Relation       string `json:"relation"`
	Owner          string `json:"owner"`
	Registration   string `json:"registration"`
	OwnerCity      string `json:"ownerCity"`
	RequestingLab  string `json:"requestingLab"`
	CalibrationLab string `json:"calibrationLab"`
	ReceivedUpk    string `json:"receivedUpk"`
	Source         string `json:"source"`
	Authorized     string `json:"authorized"`
}

func (api *spartaAPI) certificateRecords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	year, yearErr := strconv.Atoi(r.URL.Query().Get("year"))
	page, pageErr := strconv.Atoi(r.URL.Query().Get("page"))
	if yearErr != nil || year < 2000 || year > 2100 || pageErr != nil || page < 1 || page > 100000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tahun atau halaman tidak valid"})
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pencarian terlalu panjang"})
		return
	}
	var total int
	err := api.db.QueryRow(r.Context(), `
		SELECT count(*)::int FROM fakta_sertifikat
		WHERE tanggal_pengesahan >= make_date($1,1,1) AND tanggal_pengesahan < make_date($1+1,1,1)
		  AND ($2='' OR bidang_pengukuran=$2)
		  AND ($3='' OR nomor_sertifikat ILIKE '%'||$3||'%' OR nomor_pesanan ILIKE '%'||$3||'%'
		       OR COALESCE(nama_pemilik,'') ILIKE '%'||$3||'%')`, year, api.division, search).Scan(&total)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT f.nomor_sertifikat, f.nomor_pesanan, f.bidang_pengukuran,
		       COALESCE(f.kode_direktorat::text,''), COALESCE(f.kode_relasi_pelanggan,''),
		       COALESCE(f.nama_pemilik,''), COALESCE(f.nomor_registrasi,''),
		       COALESCE(f.kota_pemilik,''), COALESCE(f.nama_lab_pemohon,''),
		       COALESCE(f.kode_lab_kalibrasi,''), COALESCE(f.tanggal_terima_upk::text,''),
		       COALESCE(b.sistem_sumber,''), f.tanggal_pengesahan::text
		FROM fakta_sertifikat f JOIN batch_impor b ON b.id=f.batch_impor_id
		WHERE f.tanggal_pengesahan >= make_date($1,1,1) AND f.tanggal_pengesahan < make_date($1+1,1,1)
		  AND ($2='' OR f.bidang_pengukuran=$2)
		  AND ($3='' OR f.nomor_sertifikat ILIKE '%'||$3||'%' OR f.nomor_pesanan ILIKE '%'||$3||'%'
		       OR COALESCE(f.nama_pemilik,'') ILIKE '%'||$3||'%')
		ORDER BY f.tanggal_pengesahan DESC, f.nomor_sertifikat DESC LIMIT 25 OFFSET $4`,
		year, api.division, search, (page-1)*25)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	defer rows.Close()
	records := []certificateRecord{}
	for rows.Next() {
		var record certificateRecord
		if err := rows.Scan(&record.Certificate, &record.Order, &record.Field,
			&record.Directorate, &record.Relation, &record.Owner, &record.Registration,
			&record.OwnerCity, &record.RequestingLab, &record.CalibrationLab,
			&record.ReceivedUpk, &record.Source, &record.Authorized); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
			return
		}
		records = append(records, record)
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": total, "page": page, "pageSize": 25, "records": records})
}
