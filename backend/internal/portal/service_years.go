package portal

import (
	"net/http"
	"net/url"
	"sort"
)

// The director's year selector uses the entire authorized directorate. It
// never accepts a record selection, a laboratory or a drill-down filter.
// Refuse extra input instead of silently widening a filtered request.
func validServiceYearRequest(r *http.Request, q url.Values) bool {
	if r.Method != http.MethodGet || q.Get("view") != "services" || q.Get("year") != "0" {
		return false
	}
	for key, values := range q {
		if len(values) != 1 {
			return false
		}
		switch key {
		case "view", "metric", "projection", "directorate", "year", "phase", "timing", "pageSize", "group", "chartType":
		default:
			return false
		}
	}
	switch q.Get("metric") {
	case "service-stages":
		_, ok := servicePhase(q.Get("phase"))
		return ok && q.Get("timing") == ""
	case serviceTimingMetric:
		_, err := serviceTimingMode(q)
		return err == nil && q.Get("phase") == ""
	}
	return false
}

// Stage coverage uses the request registration date. The legacy stage
// evidence is a left join and supplies only the interval endpoints.
const stageYearDatesSQL = `SELECT DISTINCT p.tanggal_daftar::text
 FROM sparta_permohonan_aktif p JOIN laboratorium l ON l.id=p.laboratorium_id
 WHERE NOT p.dihapus_di_sumber AND p.jenis_layanan='kalibrasi'
 AND ($1='' OR l.kode_direktorat::text=$1) AND p.tanggal_daftar IS NOT NULL`

// Reuse the exact source precedence of the detail table, including missing
// active literals. Collapse by canonical request before extracting years.
const timingRegistrationDatesSQL = `SELECT DISTINCT ON (request_id) registered FROM (` + serviceTimingSQL + `) dates ORDER BY request_id`
const timingAuthorizationDatesSQL = `SELECT DISTINCT ON (request_id) authorized FROM (` + serviceTimingSQL + `) dates ORDER BY request_id`

func (api *spartaAPI) serviceYears(w http.ResponseWriter, r *http.Request) {
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	q := r.URL.Query()
	if !validServiceYearRequest(r, q) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Permintaan tahun layanan tidak valid"})
		return
	}
	query, day := stageYearDatesSQL, tableDay
	args := []any{directorateScope(r.Context())}
	if isServiceTiming(q) {
		query, day = timingAuthorizationDatesSQL, sourcePhaseDay
		if q.Get("timing") == "measurement" {
			query = timingRegistrationDatesSQL
		}
		args = append(args, "")
	}
	rows, err := api.db.Query(r.Context(), query, args...)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Tahun layanan belum dapat dimuat"})
		return
	}
	defer rows.Close()
	seen := make(map[string]bool)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Tanggal layanan belum dapat dibaca"})
			return
		}
		if date := day(raw); date != "" {
			seen[date[:4]] = true
		}
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Tahun layanan belum dapat dibaca"})
		return
	}
	years := make([]string, 0, len(seen))
	for year := range seen {
		years = append(years, year)
	}
	sort.Strings(years)
	writeJSON(w, http.StatusOK, map[string][]string{"years": years})
}
