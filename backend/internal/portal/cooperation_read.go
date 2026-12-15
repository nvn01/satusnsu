package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

type coopAccess struct {
	user     signedInUser
	scope    string
	editable bool
}

func coopRoleScope(role string) (string, bool) {
	switch role {
	case "cooperation_mrb":
		return "SNSU_MRB", true
	case "cooperation_tk":
		return "SNSU_TK", true
	case "cooperation_snsu":
		return "", true
	}
	return "", false
}
func (api *spartaAPI) coopAuthorize(r *http.Request, private bool) (coopAccess, error) {
	a := coopAccess{}
	u, e := api.currentUser(r.Context(), r)
	if e != nil {
		status, message := sessionProblem(e)
		return a, coopProblem(status, message)
	}
	a.user = u
	if scope, ok := coopRoleScope(u.Role); ok {
		a.scope = scope
		a.editable = true
		requested := r.URL.Query().Get("directorate")
		if requested != "" {
			code := map[string]string{"mrb": "SNSU_MRB", "tk": "SNSU_TK", "snsu": "SNSU"}[requested]
			if code == "" {
				return a, coopProblem(400, "Cakupan direktorat tidak valid")
			}
			if scope != "" && scope != code {
				return a, coopProblem(403, "Cakupan di luar akses pengelola")
			}
			a.scope = code
		}
		return a, nil
	}
	if private {
		return a, coopProblem(403, "Rincian dan bukti kerja sama dikelola tim yang berwenang")
	}
	scope, status, e := resolvePortalScope(u.Profile, r.URL.Query())
	if e != nil {
		return a, coopProblem(status, e.Error())
	}
	a.scope = scope
	return a, nil
}
func coopReadRecords(ctx context.Context, tx pgx.Tx, scope string, shared bool) ([]coopRecord, error) {
	rows, e := tx.Query(ctx, `SELECT r.id::text,r.jenis,r.cakupan,COALESCE(r.kunci_sumber,''),r.revisi,v.id::text,v.urutan,COALESCE(v.induk_id::text,''),v.data,v.alasan,COALESCE(u.nama_tampilan,'Impor sumber'),v.dicatat_pada FROM rekaman_kerja_sama r JOIN versi_kerja_sama v ON v.rekaman_id=r.id AND v.urutan=r.revisi LEFT JOIN pengguna u ON u.id=v.aktor_id WHERE ($1='' OR r.cakupan=$1 OR ($2 AND r.cakupan='SNSU')) ORDER BY r.diperbarui_pada DESC,r.id`, scope, shared)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	items := []coopRecord{}
	for rows.Next() {
		v := coopRecord{}
		var raw []byte
		var at time.Time
		e = rows.Scan(&v.ID, &v.Kind, &v.Scope, &v.SourceKey, &v.Revision, &v.Current.ID, &v.Current.Sequence, &v.Current.ParentID, &raw, &v.Current.Reason, &v.Current.Actor, &at)
		if e != nil {
			return nil, e
		}
		if e = json.Unmarshal(raw, &v.Current.Data); e != nil {
			return nil, e
		}
		v.Current.RecordedAt = at.UTC().Format(time.RFC3339)
		v.Current.Proofs = []coopProof{}
		items = append(items, v)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	rows.Close()
	proofRows, e := tx.Query(ctx, `SELECT p.versi_id::text,f.id::text,f.nama_berkas,f.checksum_sha256,p.referensi FROM bukti_kerja_sama p JOIN berkas_kerja_sama f ON f.id=p.berkas_id JOIN versi_kerja_sama v ON v.id=p.versi_id JOIN rekaman_kerja_sama r ON r.id=v.rekaman_id AND r.revisi=v.urutan WHERE ($1='' OR r.cakupan=$1 OR ($2 AND r.cakupan='SNSU')) ORDER BY f.nama_berkas,f.id`, scope, shared)
	if e != nil {
		return nil, e
	}
	defer proofRows.Close()
	index := map[string]int{}
	for i, v := range items {
		index[v.Current.ID] = i
	}
	for proofRows.Next() {
		var id string
		var p coopProof
		if e = proofRows.Scan(&id, &p.ID, &p.Name, &p.Checksum, &p.Reference); e != nil {
			return nil, e
		}
		i, ok := index[id]
		if !ok {
			return nil, coopProblem(500, "Relasi bukti tidak lengkap")
		}
		items[i].Current.Proofs = append(items[i].Current.Proofs, p)
	}
	return items, proofRows.Err()
}
func coopFilter(items []coopRecord, r *http.Request) ([]coopRecord, error) {
	q := r.URL.Query()
	kind, area, state, search := q.Get("kind"), q.Get("area"), q.Get("state"), strings.ToLower(strings.TrimSpace(q.Get("q")))
	year := q.Get("year")
	if kind != "" && coopStatuses[kind] == nil || area != "" && !coopContains([]string{"NATIONAL", "INTERNATIONAL"}, area) || state != "" && !coopContains([]string{"DRAFT", "RECORDED", "ARCHIVED", "ALL"}, state) || len([]rune(search)) > 200 {
		return nil, coopProblem(400, "Filter kerja sama tidak valid")
	}
	selection, err := reportingperiod.Parse(year)
	if err != nil {
		return nil, coopProblem(400, "Tahun sumber tidak valid")
	}
	out := []coopRecord{}
	for _, v := range items {
		d := v.Current.Data
		if kind != "" && v.Kind != kind || area != "" && d.Area != area || state != "" && state != "ALL" && d.State != state || state == "" && d.State == "ARCHIVED" || !reportingperiod.Contains(selection, coopYear(v)) {
			continue
		}
		if search != "" && !strings.Contains(coopSearchText(d), search) {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}

func coopSearchText(d coopData) string {
	return strings.ToLower(strings.Join([]string{d.Title, d.Partner, d.Area, d.Number, d.PartnerNumber, d.Organization, d.Committee, d.Person, d.SubjectID, d.PIC, d.Status, d.State, d.StartsOn, d.EndsOn, d.ConfirmedOn, strconv.Itoa(d.TermMonths), strconv.Itoa(d.Year), d.Source, d.Result, d.Notes}, " "))
}
func (api *spartaAPI) cooperationList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		coopError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	items, e := coopReadRecords(r.Context(), tx, a.scope, false)
	if e != nil {
		coopError(w, e)
		return
	}
	filtered, e := coopFilter(items, r)
	if e != nil {
		coopError(w, e)
		return
	}
	writeJSON(w, 200, map[string]any{"items": filtered, "scope": a.scope, "editable": a.editable, "total": len(filtered)})
}
func (api *spartaAPI) cooperationDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	id := r.PathValue("id")
	if !coopID.MatchString(id) {
		coopError(w, coopProblem(400, "Identitas tidak valid"))
		return
	}
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		coopError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	items, e := coopReadRecords(r.Context(), tx, a.scope, false)
	if e != nil {
		coopError(w, e)
		return
	}
	var selected *coopRecord
	for i := range items {
		if items[i].ID == id {
			selected = &items[i]
		}
	}
	if selected == nil {
		coopError(w, coopProblem(404, "Rekaman tidak tersedia pada cakupan ini"))
		return
	}
	rows, e := tx.Query(r.Context(), `SELECT v.id::text,v.urutan,COALESCE(v.induk_id::text,''),v.data,v.alasan,COALESCE(u.nama_tampilan,'Impor sumber'),v.dicatat_pada FROM versi_kerja_sama v LEFT JOIN pengguna u ON u.id=v.aktor_id WHERE v.rekaman_id=$1::uuid ORDER BY v.urutan DESC`, id)
	if e != nil {
		coopError(w, e)
		return
	}
	history := []coopVersion{}
	for rows.Next() {
		v := coopVersion{Proofs: []coopProof{}}
		var raw []byte
		var at time.Time
		if e = rows.Scan(&v.ID, &v.Sequence, &v.ParentID, &raw, &v.Reason, &v.Actor, &at); e != nil {
			rows.Close()
			coopError(w, e)
			return
		}
		if e = json.Unmarshal(raw, &v.Data); e != nil {
			rows.Close()
			coopError(w, e)
			return
		}
		v.RecordedAt = at.UTC().Format(time.RFC3339)
		history = append(history, v)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		coopError(w, e)
		return
	}
	for i := range history {
		pRows, err := tx.Query(r.Context(), `SELECT f.id::text,f.nama_berkas,f.checksum_sha256,p.referensi FROM bukti_kerja_sama p JOIN berkas_kerja_sama f ON f.id=p.berkas_id WHERE p.versi_id=$1::uuid ORDER BY f.nama_berkas`, history[i].ID)
		if err != nil {
			coopError(w, err)
			return
		}
		for pRows.Next() {
			p := coopProof{}
			if err = pRows.Scan(&p.ID, &p.Name, &p.Checksum, &p.Reference); err != nil {
				pRows.Close()
				coopError(w, err)
				return
			}
			history[i].Proofs = append(history[i].Proofs, p)
		}
		err = pRows.Err()
		pRows.Close()
		if err != nil {
			coopError(w, err)
			return
		}
	}
	writeJSON(w, 200, map[string]any{"record": selected, "history": history})
}

type coopCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

func coopCounts(m map[string]int) []coopCount {
	out := []coopCount{}
	for s, n := range m {
		out = append(out, coopCount{s, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	return out
}
func (api *spartaAPI) cooperationSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, false)
	if e != nil {
		coopError(w, e)
		return
	}
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		coopError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	items, e := coopReadRecords(r.Context(), tx, a.scope, true)
	if e != nil {
		coopError(w, e)
		return
	}
	// Agreement stock spans all source years; year filters apply only to activity/roster source cohorts.
	probe, e := coopFilter([]coopRecord{}, r)
	_ = probe
	if e != nil {
		coopError(w, e)
		return
	}
	selection, _ := reportingperiod.Parse(r.URL.Query().Get("year"))
	year := 0
	if len(selection) == 1 {
		year = selection[0]
	}
	area := r.URL.Query().Get("area")
	agreements, statuses, committees, activity, coverage := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	subjects := map[string]bool{}
	years := map[int]bool{}
	rosterYears := map[int]bool{}
	terms := []map[string]any{}
	partners := []map[string]any{}
	drafts := 0
	unknownYear := 0
	unknownCurrent := 0
	shared := 0
	activeConfirmed := 0
	parentAreas := map[string]string{}
	for _, v := range items {
		if v.Kind == "AGREEMENT" {
			parentAreas[v.ID] = v.Current.Data.Area
		} else if v.Kind == "REPRESENTATION" {
			parentAreas[v.ID] = "INTERNATIONAL"
		}
	}
	for _, v := range items {
		d := v.Current.Data
		if d.State == "ARCHIVED" {
			continue
		}
		if y := coopYear(v); y != 0 {
			years[y] = true
			if v.Kind == "REPRESENTATION" {
				rosterYears[y] = true
			}
		} else {
			unknownYear++
		}
		if area != "" && (v.Kind == "AGREEMENT" && d.Area != area || v.Kind == "ACTIVITY" && parentAreas[v.Current.ParentID] != area) {
			continue
		}
		coverage[v.Kind]++
		if v.Scope == "SNSU" {
			shared++
		}
		if d.State == "DRAFT" {
			drafts++
		}
		switch v.Kind {
		case "AGREEMENT":
			agreements[d.Area]++
			statuses[d.Status]++
			partners = append(partners, map[string]any{"name": d.Partner, "status": d.Status, "scope": v.Scope, "documented": len(v.Current.Proofs) > 0})
			if d.StartsOn != "" {
				end := d.EndsOn
				derived := false
				if end == "" && d.TermMonths > 0 {
					start, _ := time.Parse("2006-01-02", d.StartsOn)
					end = start.AddDate(0, d.TermMonths, 0).Format("2006-01-02")
					derived = true
				}
				terms = append(terms, map[string]any{"partner": d.Partner, "start": d.StartsOn, "end": end, "derivedEnd": derived, "status": d.Status, "draft": d.State == "DRAFT"})
			}
		case "REPRESENTATION":
			if reportingperiod.Contains(selection, coopYear(v)) {
				committees[d.Committee]++
				subjects[d.SubjectID] = true
				if d.Status == "UNKNOWN" {
					unknownCurrent++
				}
				if d.Status == "ACTIVE" {
					activeConfirmed++
				}
			}
		case "ACTIVITY":
			if reportingperiod.Contains(selection, coopYear(v)) {
				activity[d.Status]++
			}
		}
	}
	ys, ry := []int{}, []int{}
	for y := range years {
		ys = append(ys, y)
	}
	for y := range rosterYears {
		ry = append(ry, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ys)))
	sort.Sort(sort.Reverse(sort.IntSlice(ry)))
	sort.Slice(terms, func(i, j int) bool { return terms[i]["partner"].(string) < terms[j]["partner"].(string) })
	writeJSON(w, 200, map[string]any{"scope": a.scope, "year": year, "years": ys, "representationYears": ry, "agreements": coopCounts(agreements), "agreementStages": coopCounts(statuses), "partners": partners, "terms": terms, "representation": map[string]any{"people": len(subjects), "memberships": coopCounts(committees), "unknownCurrent": unknownCurrent, "activeConfirmed": activeConfirmed}, "activities": coopCounts(activity), "coverage": coopCounts(coverage), "drafts": drafts, "unknownYear": unknownYear, "sharedRecords": shared, "asOf": time.Now().UTC().Add(7 * time.Hour).Format("2006-01-02")})
}
