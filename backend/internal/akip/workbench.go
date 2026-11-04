package akip

import "net/http"

func validRecordState(s string) bool {
	return s == "" || s == "DRAFT" || s == "PENDING" || s == "REJECTED" || s == "VERIFIED" || s == "PUBLISHED"
}

func (api *API) workbench(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Antrean pekerjaan memerlukan hak pengelola AKIP"))
		return
	}
	year, period, scopes, e := filter(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	state := r.URL.Query().Get("state")
	if !validRecordState(state) {
		respondError(w, fail(400, "Status pekerjaan tidak valid"))
		return
	}
	where := ` WHERE r.tahun=$1 AND r.cakupan=ANY($2::text[])AND($3='' OR r.periode=$3 OR r.periode='')`
	rows, e := api.db.Query(r.Context(), `SELECT state,count(*) FROM(SELECT `+recordState+` AS state FROM akip_rekaman r JOIN akip_versi_rekaman v ON v.rekaman_id=r.id AND v.urutan=r.revisi`+where+`) states GROUP BY state`, year, scopes, period)
	if e != nil {
		respondError(w, e)
		return
	}
	counts := map[string]int{"DRAFT": 0, "PENDING": 0, "REJECTED": 0, "VERIFIED": 0, "PUBLISHED": 0}
	for rows.Next() {
		var state string
		var n int
		if e = rows.Scan(&state, &n); e != nil {
			break
		}
		counts[state] = n
	}
	if e == nil {
		e = rows.Err()
	}
	rows.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	items, e := queryRecords(r.Context(), api.db, currentSelect+where+` AND($4='' AND `+recordState+`<>'PUBLISHED' OR $4<>'' AND `+recordState+`=$4) ORDER BY CASE `+recordState+` WHEN 'REJECTED' THEN 0 WHEN 'PENDING' THEN 1 WHEN 'VERIFIED' THEN 2 ELSE 3 END,r.diperbarui_pada DESC,r.id LIMIT 8`, year, scopes, period, state)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"counts": counts, "rows": items})
}
