package manualup

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// Draft visibility is decided per laboratory, not by an account-wide edit flag.
// A multirole director who edits Kimia must not gain Biologi draft access.
const recordFrom = ` FROM manual_up_rekaman r JOIN laboratorium l ON l.id=r.laboratorium_id JOIN manual_up_versi v ON v.rekaman_id=r.id AND((r.laboratorium_id=ANY($2::uuid[]) AND v.urutan=r.revisi) OR(NOT(r.laboratorium_id=ANY($2::uuid[])) AND v.id=r.versi_ditinjau_id)) LEFT JOIN manual_up_tinjauan x ON x.versi_id=v.id WHERE r.laboratorium_id=ANY($1::uuid[]) AND($3::int=0 OR(v.data->>'sourceYear')::int=$3) AND($4='' OR COALESCE(x.keputusan,'DRAFT')=$4) AND($5='' OR concat_ws(' ',r.kunci_sumber,v.data->>'orderNumber',v.data->>'certificateNumber',v.data->>'scheme',v.data->>'customer') ILIKE '%'||$5||'%')`
const recordColumns = `SELECT r.id::text,r.laboratorium_id::text,l.nama,r.kunci_sumber,r.revisi,v.id::text,COALESCE(r.versi_ditinjau_id::text,''),COALESCE(x.keputusan,'DRAFT'),v.data,(SELECT count(*) FROM manual_up_conflicts(r.laboratorium_id,v.data,r.id)),EXISTS(SELECT 1 FROM manual_up_service_facts f WHERE f.id=r.id::text),to_char(r.diperbarui_pada,'YYYY-MM-DD"T"HH24:MI:SSOF')`

func (api *API) readRecords(r *http.Request, a actor, limit int) ([]Record, int, error) {
	ids, drafts, year, page, state, search, e := filter(r, a)
	if e != nil {
		return nil, 0, e
	}
	args := []any{ids, drafts, year, state, search}
	var total int
	if e = api.db.QueryRow(r.Context(), `SELECT count(*)`+recordFrom, args...).Scan(&total); e != nil {
		return nil, 0, e
	}
	if limit > 0 && total > limit {
		return nil, 0, fail(422, "Terlalu banyak rekaman untuk ekspor. Pilih laboratorium atau tahun yang lebih sempit.")
	}
	if limit <= 0 {
		limit = 50
	} else {
		page = 1
	}
	args = append(args, limit, (page-1)*50)
	rows, e := api.db.Query(r.Context(), recordColumns+recordFrom+` ORDER BY r.diperbarui_pada DESC,r.id LIMIT $6 OFFSET $7`, args...)
	if e != nil {
		return nil, 0, e
	}
	defer rows.Close()
	items := []Record{}
	for rows.Next() {
		var item Record
		var data []byte
		if e = rows.Scan(&item.ID, &item.LaboratoryID, &item.Laboratory, &item.SourceKey, &item.Revision, &item.VersionID, &item.ReviewedVersionID, &item.State, &data, &item.Conflicts, &item.Included, &item.UpdatedAt); e != nil {
			return nil, 0, e
		}
		if e = json.Unmarshal(data, &item.Data); e != nil {
			return nil, 0, e
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}
func (api *API) records(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	items, total, e := api.readRecords(r, a, 0)
	if e != nil {
		respondError(w, e)
		return
	}
	_, _, _, page, _, _, _ := filter(r, a)
	respond(w, 200, map[string]any{"rows": items, "total": total, "page": page, "pageSize": 50, "laboratories": a.Laboratories})
}
func (api *API) detail(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas rekaman tidak valid"))
		return
	}
	ids, drafts := a.ids()
	var item Record
	var raw []byte
	e = api.db.QueryRow(r.Context(), recordColumns+recordFrom+` AND r.id=$6::uuid`, ids, drafts, 0, "", "", id).Scan(&item.ID, &item.LaboratoryID, &item.Laboratory, &item.SourceKey, &item.Revision, &item.VersionID, &item.ReviewedVersionID, &item.State, &raw, &item.Conflicts, &item.Included, &item.UpdatedAt)
	if e != nil {
		respondError(w, fail(404, "Rekaman tidak ditemukan pada akses akun"))
		return
	}
	if e = json.Unmarshal(raw, &item.Data); e != nil {
		respondError(w, e)
		return
	}
	lab, _ := a.lab(item.LaboratoryID)
	rows, e := api.db.Query(r.Context(), `SELECT v.id::text,v.urutan,v.data,COALESCE(x.keputusan,'DRAFT'),COALESCE(x.catatan,''),to_char(v.dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF'),COALESCE(to_char(x.dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF'),''),v.aktor_id::text FROM manual_up_versi v LEFT JOIN manual_up_tinjauan x ON x.versi_id=v.id WHERE v.rekaman_id=$1::uuid AND($2::bool OR v.id=$3::uuid) ORDER BY v.urutan DESC`, id, lab.CanEdit || lab.CanReview, nullableUUID(item.ReviewedVersionID))
	if e != nil {
		respondError(w, e)
		return
	}
	versions := []Version{}
	canReview := false
	for rows.Next() {
		var v Version
		var data []byte
		var author string
		if e = rows.Scan(&v.ID, &v.Sequence, &data, &v.State, &v.Note, &v.RecordedAt, &v.ReviewedAt, &author); e != nil {
			rows.Close()
			respondError(w, e)
			return
		}
		if e = json.Unmarshal(data, &v.Data); e != nil {
			rows.Close()
			respondError(w, e)
			return
		}
		versions = append(versions, v)
		if v.ID == item.VersionID {
			canReview = lab.CanReview && v.State == "DRAFT" && isIndependentReview(a.ID, author)
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	conflicts, e := api.conflicts(r, api.db, item.LaboratoryID, item.Data, id)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"record": item, "laboratory": lab, "versions": versions, "canReview": canReview, "conflicts": conflicts, "notices": notices})
}
func nullableUUID(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func (api *API) conflicts(r *http.Request, q queryer, lab string, data Data, id string) ([]Conflict, error) {
	raw, _ := json.Marshal(data)
	rows, e := q.Query(r.Context(), `SELECT source_kind,source_id,reason FROM manual_up_conflicts($1::uuid,$2::jsonb,$3::uuid) ORDER BY source_kind,source_id LIMIT 101`, lab, raw, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Conflict{}
	for rows.Next() {
		var c Conflict
		if e = rows.Scan(&c.Source, &c.ID, &c.Reason); e != nil {
			return nil, e
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type Quarter struct {
	Year         int `json:"year"`
	Quarter      int `json:"quarter"`
	Requests     int `json:"requests"`
	Certificates int `json:"certificates"`
}
type Fact struct {
	Data
	ID string
}
type Summary struct {
	ReviewedRecords          int       `json:"reviewedRecords"`
	RegisteredRecords        int       `json:"registeredRecords"`
	Certificates             int       `json:"certificates"`
	UnknownRegistrationDates int       `json:"unknownRegistrationDates"`
	UnknownApprovalDates     int       `json:"unknownApprovalDates"`
	Quarters                 []Quarter `json:"quarters"`
	Notices                  []string  `json:"notices"`
}

func summarize(facts []Fact) Summary {
	s := Summary{ReviewedRecords: len(facts), Quarters: []Quarter{}, Notices: notices}
	quarters := map[string]*Quarter{}
	certs := map[string]bool{}
	qcerts := map[string]map[string]bool{}
	add := func(date string) *Quarter {
		t, e := time.Parse("2006-01-02", date)
		if e != nil {
			return nil
		}
		quarter := (int(t.Month())-1)/3 + 1
		key := strconv.Itoa(t.Year()) + "-" + strconv.Itoa(quarter)
		if quarters[key] == nil {
			quarters[key] = &Quarter{Year: t.Year(), Quarter: quarter}
		}
		return quarters[key]
	}
	for _, fact := range facts {
		if q := add(fact.RegisteredAt); q != nil {
			q.Requests++
			s.RegisteredRecords++
		} else {
			s.UnknownRegistrationDates++
		}
		if fact.CertificateNumber != "" && fact.AuthorizedAt != "" {
			if q := add(fact.AuthorizedAt); q != nil {
				key := strconv.Itoa(q.Year) + "-" + strconv.Itoa(q.Quarter)
				if qcerts[key] == nil {
					qcerts[key] = map[string]bool{}
				}
				number := normalizedKey(fact.CertificateNumber)
				qcerts[key][number] = true
				certs[number] = true
			}
		}
		if fact.CertificateNumber != "" && fact.AuthorizedAt == "" {
			s.UnknownApprovalDates++
		}
	}
	s.Certificates = len(certs)
	for key, q := range quarters {
		q.Certificates = len(qcerts[key])
		s.Quarters = append(s.Quarters, *q)
	}
	sort.Slice(s.Quarters, func(i, j int) bool {
		if s.Quarters[i].Year != s.Quarters[j].Year {
			return s.Quarters[i].Year < s.Quarters[j].Year
		}
		return s.Quarters[i].Quarter < s.Quarters[j].Quarter
	})
	return s
}
func (api *API) readSummary(r *http.Request, a actor) (Summary, error) {
	ids, _, year, _, _, _, e := filter(r, a)
	if e != nil {
		return Summary{}, e
	}
	rows, e := api.db.Query(r.Context(), `SELECT r.id::text,v.data FROM manual_up_service_facts f JOIN manual_up_rekaman r ON r.id::text=f.id JOIN manual_up_versi v ON v.id=f.version_id WHERE f.lab=ANY($1::uuid[]) AND($2::int=0 OR f.source_year=$2) ORDER BY r.id LIMIT 5001`, ids, year)
	if e != nil {
		return Summary{}, e
	}
	defer rows.Close()
	facts := []Fact{}
	for rows.Next() {
		var f Fact
		var raw []byte
		if e = rows.Scan(&f.ID, &raw); e != nil {
			return Summary{}, e
		}
		if e = json.Unmarshal(raw, &f.Data); e != nil {
			return Summary{}, e
		}
		facts = append(facts, f)
	}
	if e = rows.Err(); e != nil {
		return Summary{}, e
	}
	if len(facts) > 5000 {
		return Summary{}, fail(422, "Pilih tahun atau laboratorium yang lebih sempit untuk ringkasan")
	}
	return summarize(facts), nil
}
func (api *API) summary(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	s, e := api.readSummary(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, s)
}
