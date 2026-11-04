package akip

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

const versionState = `COALESCE((SELECT keputusan FROM akip_review x WHERE x.versi_id=v.id ORDER BY x.dicatat_pada DESC,x.id DESC LIMIT 1),CASE WHEN EXISTS(SELECT 1 FROM akip_tindakan t WHERE t.versi_id=v.id AND t.jenis='SUBMIT')THEN 'PENDING' ELSE 'DRAFT' END)`
const recordState = `CASE WHEN EXISTS(SELECT 1 FROM akip_publikasi p WHERE p.versi_id=v.id)THEN 'PUBLISHED' ELSE ` + versionState + ` END`
const currentSelect = `SELECT r.id::text,r.jenis,r.cakupan,r.tahun,r.periode,r.kunci_sumber,r.revisi,v.id::text,v.data->>'title',` + recordState + `,v.data,v.referensi_sumber,to_char(r.diperbarui_pada,'YYYY-MM-DD"T"HH24:MI:SSOF') FROM akip_rekaman r JOIN akip_versi_rekaman v ON v.rekaman_id=r.id AND v.urutan=r.revisi `
const publishedSelect = `SELECT DISTINCT ON(r.id)r.id::text,r.jenis,r.cakupan,r.tahun,r.periode,r.kunci_sumber,r.revisi,v.id::text,v.data->>'title','PUBLISHED',v.data,v.referensi_sumber,to_char(p.diterbitkan_pada,'YYYY-MM-DD"T"HH24:MI:SSOF') FROM akip_rekaman r JOIN akip_publikasi p ON p.rekaman_id=r.id JOIN akip_versi_rekaman v ON v.id=p.versi_id `

func scanRecord(row pgx.Row) (Record, error) {
	var x Record
	e := row.Scan(&x.ID, &x.Kind, &x.Scope, &x.Year, &x.Period, &x.SourceKey, &x.Revision, &x.VersionID, &x.Title, &x.State, &x.Data, &x.Source, &x.UpdatedAt)
	return x, e
}
func queryRecords(ctx context.Context, q queryer, sql string, args ...any) ([]Record, error) {
	rows, e := q.Query(ctx, sql, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Record{}
	for rows.Next() {
		x, e := scanRecord(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (api *API) access(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	sql := `SELECT DISTINCT r.tahun FROM akip_rekaman r WHERE r.cakupan=ANY($1::text[])`
	if a.AggregateOnly {
		sql += ` AND EXISTS(SELECT 1 FROM akip_publikasi p WHERE p.rekaman_id=r.id)`
	}
	sql += ` ORDER BY r.tahun DESC`
	rows, e := api.db.Query(r.Context(), sql, a.Scopes)
	if e != nil {
		respondError(w, e)
		return
	}
	years := []int{}
	for rows.Next() {
		var y int
		if e = rows.Scan(&y); e != nil {
			break
		}
		years = append(years, y)
	}
	if e == nil {
		e = rows.Err()
	}
	rows.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	if len(years) == 0 {
		years = []int{2026}
	}
	respond(w, 200, map[string]any{"access": a.Access, "years": years, "kinds": Kinds, "templates": templates()})
}
func (api *API) summary(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	year, period, scopes, e := filter(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	where := ` WHERE r.tahun=$1 AND r.cakupan=ANY($2::text[])AND($3='' OR r.periode=$3 OR r.periode='')`
	published, e := queryRecords(r.Context(), tx, publishedSelect+where+` ORDER BY r.id,p.diterbitkan_pada DESC,p.id DESC`, year, scopes, period)
	if e != nil {
		respondError(w, e)
		return
	}
	current := published
	if !a.AggregateOnly {
		current, e = queryRecords(r.Context(), tx, currentSelect+where+` ORDER BY r.cakupan,r.jenis,v.data->>'code',r.id LIMIT 10000`, year, scopes, period)
		if e != nil {
			respondError(w, e)
			return
		}
	}
	pubs := map[string]Record{}
	for _, p := range published {
		pubs[p.ID] = p
	}
	indicators := []Indicator{}
	references := []string{}
	seenSources := map[string]bool{}
	reviewRequired := 0
	coverage := map[string]int{}
	for _, x := range current {
		coverage[x.Scope+":"+x.Kind]++
		if x.State != "PUBLISHED" {
			reviewRequired++
		}
		if x.Kind != "INDICATOR" {
			continue
		}
		chosen := x
		pub, has := pubs[x.ID]
		if has {
			chosen = pub
		}
		d := chosen.Data
		i := Indicator{ID: x.ID, Revision: x.Revision, VersionID: x.VersionID, Code: d.Code, Title: d.Title, Scope: x.Scope, Year: x.Year, Period: x.Period, Unit: d.Unit, Target: d.Target, TargetText: d.TargetText, ValidationState: x.State, Source: chosen.Source}
		if has {
			i.Value = d.Value
			i.TextValue = d.TextValue
			i.Achievement = achievement(d)
		}
		if d.SourceCutoff != "" {
			s := d.SourceCutoff
			i.SourceCutoff = &s
		}
		if !a.AggregateOnly {
			i.ReportedValue = x.Data.ReportedValue
			i.ReportedTextValue = x.Data.ReportedTextValue
			i.Notes = x.Data.Notes
			if has && pub.VersionID != x.VersionID {
				i.Notes = strings.TrimSpace(i.Notes + " Nilai terbit berasal dari versi sebelumnya; versi terkini masih ditinjau.")
			}
		}
		indicators = append(indicators, i)
		if chosen.Source != "" && !seenSources[chosen.Source] {
			references = append(references, chosen.Source)
			seenSources[chosen.Source] = true
		}
	}
	cov := []map[string]any{}
	for _, s := range []string{"MRB", "TK", "SNSU"} {
		for _, k := range Kinds {
			if n := coverage[s+":"+k.Code]; n > 0 {
				cov = append(cov, map[string]any{"scope": s, "kind": k.Code, "count": n})
			}
		}
	}
	imports := 0
	if !a.AggregateOnly {
		e = tx.QueryRow(r.Context(), `SELECT count(*) FROM akip_impor WHERE tahun=$1 AND cakupan=ANY($2::text[])`, year, scopes).Scan(&imports)
		if e != nil {
			respondError(w, e)
			return
		}
	}
	notices := []string{"Indikator direktorat memiliki enam definisi; deputi memiliki lima definisi berbeda.", "Nilai belum tersedia tidak dianggap nol. Tagihan bukan otomatis penerimaan PNBP; submission CMC bukan pengakuan published."}
	if !a.AggregateOnly {
		notices = append(notices, "Nilai terlapor dari workbook merupakan draf. Verifikasi definisi, cakupan, bukti dan cutoff sebelum menerbitkan.")
	}
	if len(indicators) == 0 {
		notices = append(notices, "Belum ada indikator pada cakupan/periode ini. Rekaman yang belum diterbitkan tidak ditampilkan sebagai capaian resmi.")
	}
	respond(w, 200, map[string]any{"access": a.Access, "year": year, "period": period, "scope": r.URL.Query().Get("scope"), "indicators": indicators, "roSummary": publishedRO(published), "counts": map[string]int{"records": len(current), "published": len(published), "reviewRequired": reviewRequired, "imports": imports}, "coverage": cov, "notices": notices, "sourceReferences": references})
}

// Published RO amounts are grouped by explicit period, unit and stage. Unknown
// values remain absent, and percentages are not summed across activities.
func publishedRO(records []Record) []map[string]any {
	out := []map[string]any{}
	positions := map[string]int{}
	for _, r := range records {
		if r.Kind != "RO_ACTIVITY" && r.Kind != "RO_FINANCE" {
			continue
		}
		d := r.Data
		key := strings.Join([]string{r.Scope, r.Period, r.Kind, d.ROCode, d.ComponentCode, d.Unit, d.Status}, "|")
		pos, exists := positions[key]
		if !exists {
			pos = len(out)
			positions[key] = pos
			out = append(out, map[string]any{"scope": r.Scope, "period": r.Period, "kind": r.Kind, "roCode": d.ROCode, "componentCode": d.ComponentCode, "unit": d.Unit, "stage": d.Status, "planned": nil, "realized": nil, "records": 0})
		}
		row := out[pos]
		row["records"] = row["records"].(int) + 1
		if d.Unit == "%" || strings.Contains(strings.ToLower(d.Unit), "progres") {
			continue
		}
		for field, n := range map[string]*float64{"planned": d.Planned, "realized": d.Realized} {
			if n != nil {
				if old, ok := row[field].(float64); ok {
					row[field] = old + *n
				} else {
					row[field] = *n
				}
			}
		}
	}
	return out
}
func (api *API) records(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Rincian operasional AKIP memerlukan hak pengelola"))
		return
	}
	year, period, scopes, e := filter(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	page, size, e := pagination(r)
	if e != nil {
		respondError(w, e)
		return
	}
	kind, q, state := r.URL.Query().Get("kind"), strings.TrimSpace(r.URL.Query().Get("q")), r.URL.Query().Get("state")
	if kind != "" && !validKind(kind) || len(q) > 200 || !validRecordState(state) {
		respondError(w, fail(400, "Filter rekaman tidak valid"))
		return
	}
	where := ` WHERE r.tahun=$1 AND r.cakupan=ANY($2::text[])AND($3='' OR r.periode=$3 OR r.periode='')AND($4='' OR r.jenis=$4)AND($5='' OR strpos(lower(concat_ws(' ',v.data->>'title',v.data->>'code',v.data->>'sourceReference',v.data->>'laboratory',v.data->'work')),lower($5))>0)AND($6='' OR ` + recordState + `=$6)`
	args := []any{year, scopes, period, kind, q, state}
	var total int
	e = api.db.QueryRow(r.Context(), `SELECT count(*) FROM akip_rekaman r JOIN akip_versi_rekaman v ON v.rekaman_id=r.id AND v.urutan=r.revisi`+where, args...).Scan(&total)
	if e != nil {
		respondError(w, e)
		return
	}
	args = append(args, size, (page-1)*size)
	records, e := queryRecords(r.Context(), api.db, currentSelect+where+` ORDER BY r.diperbarui_pada DESC,r.id LIMIT $7 OFFSET $8`, args...)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"access": a.Access, "rows": records, "total": total, "page": page, "pageSize": size, "kinds": Kinds})
}
func (api *API) detail(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Rincian dan bukti operasional AKIP memerlukan hak pengelola"))
		return
	}
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas rekaman tidak valid"))
		return
	}
	record, e := scanRecord(api.db.QueryRow(r.Context(), currentSelect+` WHERE r.id=$1::uuid AND r.cakupan=ANY($2::text[])`, id, a.Scopes))
	if errors.Is(e, pgx.ErrNoRows) {
		respondError(w, fail(404, "Rekaman tidak tersedia"))
		return
	}
	if e != nil {
		respondError(w, e)
		return
	}
	rows, e := api.db.Query(r.Context(), `SELECT v.id::text,v.urutan,v.data,v.referensi_sumber,to_char(v.dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF'),`+versionState+`,EXISTS(SELECT 1 FROM akip_publikasi p WHERE p.versi_id=v.id),u.nama_tampilan,COALESCE(x.batch_impor_id::text,''),COALESCE(b.checksum_berkas,'') FROM akip_versi_rekaman v JOIN pengguna u ON u.id=v.aktor_id LEFT JOIN baris_impor x ON x.id=v.baris_impor_id LEFT JOIN batch_impor b ON b.id=x.batch_impor_id WHERE v.rekaman_id=$1::uuid ORDER BY v.urutan DESC`, id)
	if e != nil {
		respondError(w, e)
		return
	}
	versions := []Version{}
	for rows.Next() {
		var v Version
		var batchID string
		if e = rows.Scan(&v.ID, &v.Sequence, &v.Data, &v.Source, &v.RecordedAt, &v.ReviewState, &v.Published, &v.SubmittedBy, &batchID, &v.SourceChecksum); e != nil {
			break
		}
		if batchID != "" {
			v.SourceFileURL = "/api/akip/imports/" + batchID + "/file"
		}
		v.Reviewable = a.CanReview && !v.Published && v.Sequence == record.Revision
		versions = append(versions, v)
	}
	if e == nil {
		e = rows.Err()
	}
	rows.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	rows, e = api.db.Query(r.Context(), `SELECT id,action,note,recorded,actor FROM(SELECT x.id_permintaan::text id,x.jenis action,COALESCE(x.hasil->>'note','')note,to_char(x.dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF')recorded,u.nama_tampilan actor,x.dicatat_pada ts FROM akip_tindakan x JOIN pengguna u ON u.id=x.aktor_id WHERE x.rekaman_id=$1::uuid UNION ALL SELECT x.id::text,x.keputusan,x.catatan,to_char(x.dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF'),u.nama_tampilan,x.dicatat_pada FROM akip_review x JOIN akip_versi_rekaman v ON v.id=x.versi_id JOIN pengguna u ON u.id=x.aktor_id WHERE v.rekaman_id=$1::uuid UNION ALL SELECT p.id::text,'PUBLISHED',p.catatan,to_char(p.diterbitkan_pada,'YYYY-MM-DD"T"HH24:MI:SSOF'),u.nama_tampilan,p.diterbitkan_pada FROM akip_publikasi p JOIN pengguna u ON u.id=p.aktor_id WHERE p.rekaman_id=$1::uuid)h ORDER BY ts DESC,id LIMIT 250`, id)
	if e != nil {
		respondError(w, e)
		return
	}
	history := []Event{}
	for rows.Next() {
		var h Event
		if e = rows.Scan(&h.ID, &h.Action, &h.Note, &h.RecordedAt, &h.Actor); e != nil {
			break
		}
		history = append(history, h)
	}
	if e == nil {
		e = rows.Err()
	}
	rows.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"access": a.Access, "record": record, "versions": versions, "history": history})
}

func numericString(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
func intString(v int) string { return strconv.Itoa(v) }
