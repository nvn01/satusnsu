package httpapi

import (
	"net/http"
	"strconv"
	"strings"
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
		SELECT EXTRACT(YEAR FROM authorized_on)::int, count(*)::int,
		       count(*) FILTER (WHERE directorate_code='SNSU_MRB')::int,
		       count(*) FILTER (WHERE directorate_code='SNSU_TK')::int,
		       count(*) FILTER (WHERE measurement_field='massa')::int,
		       count(*) FILTER (WHERE customer_relation_code='E')::int,
		       count(*) FILTER (WHERE customer_relation_code='IL')::int,
		       count(*) FILTER (WHERE customer_relation_code='AL')::int
		FROM certificate_facts
		WHERE ($1='' OR measurement_field=$1)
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
		SELECT count(*)::int FROM certificate_facts
		WHERE authorized_on >= make_date($1,1,1) AND authorized_on < make_date($1+1,1,1)
		  AND ($2='' OR measurement_field=$2)
		  AND ($3='' OR certificate_number ILIKE '%'||$3||'%' OR order_number ILIKE '%'||$3||'%'
		       OR COALESCE(customer_owner_name,'') ILIKE '%'||$3||'%')`, year, api.division, search).Scan(&total)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Daftar belum tersedia"})
		return
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT certificate_number, order_number, measurement_field,
		       COALESCE(directorate_code::text,''), COALESCE(customer_relation_code,''),
		       COALESCE(customer_owner_name,''), authorized_on::text
		FROM certificate_facts
		WHERE authorized_on >= make_date($1,1,1) AND authorized_on < make_date($1+1,1,1)
		  AND ($2='' OR measurement_field=$2)
		  AND ($3='' OR certificate_number ILIKE '%'||$3||'%' OR order_number ILIKE '%'||$3||'%'
		       OR COALESCE(customer_owner_name,'') ILIKE '%'||$3||'%')
		ORDER BY authorized_on DESC, certificate_number DESC LIMIT 25 OFFSET $4`,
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
	writeJSON(w, http.StatusOK, map[string]any{"total": total, "page": page, "pageSize": 25, "records": records})
}
