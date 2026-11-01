package portal

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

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
		       count(*) FILTER (WHERE `+certificateDirectorateSQL("f")+`='SNSU_MRB')::int,
		       count(*) FILTER (WHERE `+certificateDirectorateSQL("f")+`='SNSU_TK')::int,
		       count(*) FILTER (WHERE bidang_pengukuran='massa')::int,
		       count(*) FILTER (WHERE kode_relasi_pelanggan='E')::int,
		       count(*) FILTER (WHERE kode_relasi_pelanggan='IL')::int,
		       count(*) FILTER (WHERE kode_relasi_pelanggan='AL')::int
		FROM fakta_sertifikat f
		WHERE ($1='' OR bidang_pengukuran=$1)
		  AND `+certificateScopeSQL("f", 2)+`
		GROUP BY 1 ORDER BY 1`, api.reportField(r), directorateScope(r.Context()))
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
	Certificate string `json:"certificate"`
	Order       string `json:"order"`
	Field       string `json:"field"`
	Directorate string `json:"directorate"`
	Relation    string `json:"relation"`
	Owner       string `json:"owner"`
	Authorized  string `json:"authorized"`
}

func (api *spartaAPI) certificateRecords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	year, yearErr := strconv.Atoi(r.URL.Query().Get("year"))
	page, pageErr := strconv.Atoi(r.URL.Query().Get("page"))
	if yearErr != nil || (year != 0 && (year < 2000 || year > 2100)) || pageErr != nil || page < 1 || page > 100000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tahun atau halaman tidak valid"})
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	pageSize := recordPageSize(r)
	if len(search) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pencarian terlalu panjang"})
		return
	}
	resolver, resolveErr := api.serviceSubscopeResolver(r, api.reportField(r))
	if resolveErr != nil {
		status := http.StatusServiceUnavailable
		message := "Pemetaan sublingkup sertifikat belum dapat dimuat"
		if errors.Is(resolveErr, subscope.ErrInvalidSelection) {
			status = http.StatusBadRequest
			message = resolveErr.Error()
		}
		writeJSON(w, status, map[string]string{"error": message})
		return
	}
	var selectedCertificates []string
	if resolver != nil {
		selectedCertificates = resolver.ServiceCertificates()
	}
	var total int
	err := api.db.QueryRow(r.Context(), `
		SELECT count(*)::int FROM fakta_sertifikat f
		WHERE ($1=0 OR (tanggal_pengesahan >= make_date(NULLIF($1,0),1,1) AND tanggal_pengesahan < make_date(NULLIF($1,0)+1,1,1)))
		  AND ($2='' OR bidang_pengukuran=$2)
		  AND ($3='' OR nomor_sertifikat ILIKE '%'||$3||'%' OR nomor_pesanan ILIKE '%'||$3||'%'
		       OR COALESCE(nama_pemilik,'') ILIKE '%'||$3||'%')
		  AND ($5::text[] IS NULL OR f.nomor_sertifikat=ANY($5::text[]))
		  AND `+certificateScopeSQL("f", 4), year, api.reportField(r), search, directorateScope(r.Context()), selectedCertificates).Scan(&total)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT nomor_sertifikat, nomor_pesanan, bidang_pengukuran,
		       COALESCE(`+certificateDirectorateSQL("f")+`,''), COALESCE(kode_relasi_pelanggan,''),
		       COALESCE(nama_pemilik,''), tanggal_pengesahan::text
		FROM fakta_sertifikat f
		WHERE ($1=0 OR (tanggal_pengesahan >= make_date(NULLIF($1,0),1,1) AND tanggal_pengesahan < make_date(NULLIF($1,0)+1,1,1)))
		  AND ($2='' OR bidang_pengukuran=$2)
		  AND ($3='' OR nomor_sertifikat ILIKE '%'||$3||'%' OR nomor_pesanan ILIKE '%'||$3||'%'
		       OR COALESCE(nama_pemilik,'') ILIKE '%'||$3||'%')
		  AND ($5::text[] IS NULL OR f.nomor_sertifikat=ANY($5::text[]))
		  AND `+certificateScopeSQL("f", 4)+`
		ORDER BY tanggal_pengesahan DESC, nomor_sertifikat DESC LIMIT $6 OFFSET $7`,
		year, api.reportField(r), search, directorateScope(r.Context()), selectedCertificates, pageSize, (page-1)*pageSize)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	defer rows.Close()
	records := []certificateRecord{}
	for rows.Next() {
		var record certificateRecord
		if err := rows.Scan(&record.Certificate, &record.Order, &record.Field,
			&record.Directorate, &record.Relation, &record.Owner, &record.Authorized); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
			return
		}
		records = append(records, record)
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": total, "page": page, "pageSize": pageSize, "records": records})
}
