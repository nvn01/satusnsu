package sistu

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

func subscopeError(err error) error {
	if errors.Is(err, subscope.ErrInvalidSelection) {
		return fail(400, err.Error())
	}
	return err
}

func (api *API) aggregateScope(r *http.Request) (access, []string, []string, error) {
	a, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		return a, nil, nil, err
	}
	// Invoice attribution uses every laboratory already granted to this
	// account, before either directorate or laboratory display narrowing.
	// This never broadens beyond authorization and never enters the payload.
	billingLabIDs := a.ids()
	if directorate := r.URL.Query().Get("directorate"); directorate != "" {
		if directorate != "mrb" && directorate != "tk" {
			return a, nil, nil, fail(400, "Direktorat tidak valid")
		}
		a.labs = slices.DeleteFunc(a.labs, func(l Lab) bool {
			return directorate == "mrb" && l.Directorate != "SNSU_MRB" || directorate == "tk" && l.Directorate != "SNSU_TK"
		})
	}
	ids, err := a.filter(r)
	return a, ids, billingLabIDs, err
}

func (api *API) subscopeSummary(w http.ResponseWriter, r *http.Request) {
	api.subscopeResponse(w, r, false)
}
func (api *API) subscopeExport(w http.ResponseWriter, r *http.Request) {
	api.subscopeResponse(w, r, true)
}
func (api *API) subscopeResponse(w http.ResponseWriter, r *http.Request, export bool) {
	_, ids, billingLabIDs, err := api.aggregateScope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	presentation := r.URL.Query().Get("presentation")
	if presentation != "" && presentation != "combined" && presentation != "management" && presentation != "services" {
		respondError(w, fail(400, "Penyajian sublingkup tidak valid"))
		return
	}
	years, err := reportingperiod.Parse(r.URL.Query().Get("year"))
	if err != nil {
		respondError(w, fail(400, "Tahun tidak valid"))
		return
	}
	tx, err := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	data, err := subscope.Load(r.Context(), tx, ids, years, r.URL.Query().Get("subscope"), r.URL.Query().Get("measurement"), billingLabIDs)
	if err != nil {
		respondError(w, subscopeError(err))
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	if !export {
		respond(w, 200, data)
		return
	}
	content, err := subscope.WorkbookPresentation(data, presentation)
	if err != nil {
		respondError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="rekap-sublingkup.xlsx"`)
	w.WriteHeader(200)
	_, _ = w.Write(content)
}

func (api *API) selectedSubscope(r *http.Request, ids []string) (*subscope.Resolver, error) {
	resolver, err := subscope.LoadResolver(r.Context(), api.db, ids, r.URL.Query().Get("subscope"), r.URL.Query().Get("measurement"))
	return resolver, subscopeError(err)
}

func filterSubscope[T any](items []T, resolver *subscope.Resolver, kind string, id func(T) string) []T {
	if resolver == nil || resolver.Selection.Subscope == "" && resolver.Selection.Measurement == "" {
		return items
	}
	out := make([]T, 0, len(items))
	for _, v := range items {
		if resolver.Match(kind, id(v)) {
			out = append(out, v)
		}
	}
	return out
}

func filterCanonical[T any](api *API, r *http.Request, ids []string, items []T, kind string, id func(T) string) ([]T, error) {
	resolver, err := api.selectedSubscope(r, ids)
	if err != nil {
		return nil, err
	}
	return filterSubscope(items, resolver, kind, id), nil
}

func canonicalArgs(allowed ...[]string) (bool, []string) {
	if len(allowed) == 0 {
		return false, []string{}
	}
	return true, allowed[0]
}

type MappingItem struct {
	ID           string   `json:"id"`
	LaboratoryID string   `json:"laboratoryId"`
	Kind         string   `json:"kind"`
	Title        string   `json:"title"`
	Fields       []string `json:"fields"`
	Revision     int      `json:"revision"`
	State        string   `json:"state"`
	Subscopes    []string `json:"subscopes"`
	Measurements []string `json:"measurements"`
	Basis        string   `json:"basis"`
	Source       string   `json:"source"`
}

var mappingKinds = []string{"CATALOG", "ASSET", "PERSONNEL", "DOCUMENT", "ENVIRONMENT", "CAPABILITY", "CMC", "WORK"}
var mappingStates = []string{"MAPPED", "UNMAPPED", "AMBIGUOUS", "EXCLUDED"}

const mappingSourcesCTE = `WITH sources AS (
 SELECT k.id,k.laboratorium_id lab,'CATALOG'::text kind,k.nama title,ARRAY[]::text[] fields,
 NULL::uuid source_version,concat_ws(' · ',k.sumber,k.tabel_sumber,k.id_sumber) source FROM katalog_layanan k WHERE k.ada_di_snapshot
 UNION ALL SELECT DISTINCT f.id,f.lab,CASE WHEN f.kind IN ('METHOD','ASSURANCE','SCOPE') THEN 'CAPABILITY' WHEN f.kind IN ('INSITU','IMPROVEMENT','CORRECTION') THEN 'WORK' ELSE f.kind END,f.title,f.fields,v.id,COALESCE(v.referensi_sumber,'')
 FROM subscope_record_facts f LEFT JOIN LATERAL(SELECT id,referensi_sumber FROM versi_kapabilitas WHERE rekaman_id=f.id ORDER BY urutan DESC LIMIT 1) v ON f.kind IN ('METHOD','ASSURANCE','SCOPE')
) `

func (api *API) subscopeMappings(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	kind, q, state := strings.ToUpper(r.URL.Query().Get("kind")), strings.TrimSpace(r.URL.Query().Get("q")), r.URL.Query().Get("state")
	if kind == "" {
		kind = "CATALOG"
	}
	if !slices.Contains(mappingKinds, kind) || len(q) > 200 || state != "" && !slices.Contains(mappingStates, state) {
		respondError(w, fail(400, "Filter pemetaan tidak valid"))
		return
	}
	tx, err := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	const projection = `SELECT jsonb_build_object('id',x.id,'laboratoryId',x.lab,'kind',x.kind,'title',x.title,'fields',COALESCE(x.fields,ARRAY[]::text[]),'revision',COALESCE(h.revisi,c.revisi,0),'state',a.state,'subscopes',a.subscopes,'measurements',a.measurements,
 'basis',CASE WHEN h.versi_sumber_id IS NOT NULL AND h.versi_sumber_id IS DISTINCT FROM x.source_version THEN a.basis||' · Versi sumber berubah; tinjau kembali pemetaan detail' ELSE COALESCE(h.dasar,c.dasar,a.basis,'') END,
 'source',CASE WHEN h.versi_sumber_id IS NOT NULL AND h.versi_sumber_id IS DISTINCT FROM x.source_version THEN x.source ELSE COALESCE(h.referensi_sumber,c.referensi_sumber,x.source,'') END)
 FROM sources x LEFT JOIN LATERAL(SELECT * FROM riwayat_pemetaan_sublingkup WHERE laboratorium_id=x.lab AND jenis_entitas=x.kind AND entitas_id=x.id ORDER BY revisi DESC LIMIT 1) h ON true
 LEFT JOIN pemetaan_katalog_sublingkup c ON c.katalog_id=x.id AND x.kind='CATALOG'
 CROSS JOIN LATERAL(SELECT COALESCE(min(f.mapping_state),'UNMAPPED') state,COALESCE(min(f.basis),'') basis,COALESCE(array_agg(DISTINCT s.kode) FILTER(WHERE s.id IS NOT NULL),ARRAY[]::text[]) subscopes,COALESCE(array_agg(DISTINCT d.kode) FILTER(WHERE d.id IS NOT NULL),ARRAY[]::text[]) measurements FROM subscope_assignments(x.lab,x.kind,x.id,COALESCE(x.fields,ARRAY[]::text[])) f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id) a
 WHERE x.lab=ANY($1::uuid[]) AND x.kind=$2 AND ($3='' OR x.title ILIKE '%'||$3||'%' OR x.id::text=$3) AND ($4='' OR a.state=$4)`
	items, err := loadRows[MappingItem](r.Context(), tx, mappingSourcesCTE+projection+` ORDER BY x.title,x.id LIMIT 100`, ids, kind, q, state)
	if err != nil {
		respondError(w, err)
		return
	}
	var total int
	err = tx.QueryRow(r.Context(), mappingSourcesCTE+`SELECT count(*) FROM (`+projection+`) z`, ids, kind, q, state).Scan(&total)
	if err != nil {
		respondError(w, err)
		return
	}
	options, err := subscope.Options(r.Context(), tx, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "options": options})
}

type MappingInput struct {
	Common
	Kind         string   `json:"kind"`
	Subscopes    []string `json:"subscopes"`
	Measurements []string `json:"measurements"`
	State        string   `json:"state"`
	Basis        string   `json:"basis"`
	Source       string   `json:"source"`
}

func (v *MappingInput) validate() error {
	v.Kind = strings.ToUpper(strings.TrimSpace(v.Kind))
	v.Basis = strings.TrimSpace(v.Basis)
	v.Source = strings.TrimSpace(v.Source)
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !slices.Contains(mappingKinds, v.Kind) || !slices.Contains(mappingStates, v.State) || !text(v.Basis, 2000, true) || !text(v.Source, 2000, true) || len(v.Subscopes) > 20 || len(v.Measurements) > 40 {
		return fail(400, "Lengkapi jenis, dasar dan sumber pemetaan")
	}
	if v.State == "MAPPED" && len(v.Subscopes) == 0 || v.State != "MAPPED" && (len(v.Subscopes) > 0 || len(v.Measurements) > 0) || v.Kind == "CATALOG" && (len(v.Subscopes) > 1 || len(v.Measurements) > 1) {
		return fail(400, "Pilih lingkup sesuai status; katalog menggunakan satu atribusi atau status ambigu")
	}
	for _, list := range [][]string{v.Subscopes, v.Measurements} {
		seen := map[string]bool{}
		for _, s := range list {
			if !text(s, 64, true) || seen[s] {
				return fail(400, "Kode lingkup kosong, berulang atau terlalu panjang")
			}
			seen[s] = true
		}
	}
	return nil
}

func (api *API) saveSubscopeMapping(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v MappingInput
	err := decode(w, r, &v)
	if err == nil {
		err = v.validate()
	}
	id := ""
	if err == nil {
		id, err = idValue(r)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, err := api.writeTransaction(r, v.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	_, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,42)),pg_advisory_xact_lock(hashtextextended($2,43))`, v.RequestID, v.LaboratoryID+":"+v.Kind+":"+id)
	if err != nil {
		respondError(w, err)
		return
	}
	var previousID, previousActor, previousHash, previousLab string
	var previousRevision int
	err = tx.QueryRow(r.Context(), `SELECT entitas_id::text,COALESCE(aktor_id::text,''),hash_permintaan,laboratorium_id::text,revisi FROM riwayat_pemetaan_sublingkup WHERE permintaan_id=$1::uuid`, v.RequestID).Scan(&previousID, &previousActor, &previousHash, &previousLab, &previousRevision)
	if err == nil {
		if previousID != id || previousActor != a.userID || previousHash != hash || previousLab != v.LaboratoryID {
			respondError(w, fail(409, "Kunci permintaan telah digunakan untuk perubahan lain"))
			return
		}
		respond(w, 200, Mutation{ID: id, Revision: previousRevision, Replayed: true})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		respondError(w, err)
		return
	}
	var found bool
	err = tx.QueryRow(r.Context(), mappingSourcesCTE+`SELECT EXISTS(SELECT 1 FROM sources WHERE id=$1::uuid AND lab=$2::uuid AND kind=$3)`, id, v.LaboratoryID, v.Kind).Scan(&found)
	if err != nil {
		respondError(w, err)
		return
	}
	if !found {
		respondError(w, fail(404, "Rekaman tidak ditemukan dalam laboratorium Anda"))
		return
	}
	var revision int
	err = tx.QueryRow(r.Context(), `SELECT GREATEST(COALESCE((SELECT max(revisi) FROM riwayat_pemetaan_sublingkup WHERE laboratorium_id=$1::uuid AND jenis_entitas=$2 AND entitas_id=$3::uuid),0),COALESCE((SELECT revisi FROM pemetaan_katalog_sublingkup WHERE katalog_id=$3::uuid AND $2='CATALOG'),0))`, v.LaboratoryID, v.Kind, id).Scan(&revision)
	if err != nil {
		respondError(w, err)
		return
	}
	if revision != v.Revision {
		respondError(w, fail(409, "Pemetaan sudah berubah. Muat ulang sebelum menyimpan."))
		return
	}
	groupIDs := []string{}
	detailIDs := []string{}
	if len(v.Subscopes) > 0 {
		err = tx.QueryRow(r.Context(), `SELECT COALESCE(array_agg(id::text ORDER BY kode),ARRAY[]::text[]) FROM sub_lingkup_laboratorium WHERE laboratorium_id=$1::uuid AND kode=ANY($2::text[]) AND aktif`, v.LaboratoryID, v.Subscopes).Scan(&groupIDs)
		if err != nil {
			respondError(w, err)
			return
		}
		if len(groupIDs) != len(v.Subscopes) {
			respondError(w, fail(400, "Sublingkup di luar laboratorium atau tidak aktif"))
			return
		}
	}
	if len(v.Measurements) > 0 {
		err = tx.QueryRow(r.Context(), `SELECT COALESCE(array_agg(d.id::text ORDER BY d.kode),ARRAY[]::text[]) FROM jenis_pengukuran_sublingkup d WHERE d.sub_lingkup_id=ANY($1::uuid[]) AND d.kode=ANY($2::text[])`, groupIDs, v.Measurements).Scan(&detailIDs)
		if err != nil {
			respondError(w, err)
			return
		}
		if len(detailIDs) != len(v.Measurements) {
			respondError(w, fail(400, "Jenis pengukuran tidak cocok dengan sublingkup"))
			return
		}
	}
	if v.Kind == "CATALOG" {
		var groupID, detailID any
		if len(groupIDs) > 0 {
			groupID = groupIDs[0]
		}
		if len(detailIDs) > 0 {
			detailID = detailIDs[0]
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber,versi_aturan,revisi,aktor_id) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7,'PIC_REVIEW',$8,$9::uuid) ON CONFLICT(katalog_id) DO UPDATE SET sub_lingkup_id=EXCLUDED.sub_lingkup_id,jenis_pengukuran_id=EXCLUDED.jenis_pengukuran_id,status=EXCLUDED.status,dasar=EXCLUDED.dasar,referensi_sumber=EXCLUDED.referensi_sumber,versi_aturan=EXCLUDED.versi_aturan,revisi=EXCLUDED.revisi,aktor_id=EXCLUDED.aktor_id,diperbarui_pada=now()`, id, v.LaboratoryID, groupID, detailID, v.State, v.Basis, v.Source, revision+1, a.userID)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_pemetaan_sublingkup(laboratorium_id,jenis_entitas,entitas_id,revisi,permintaan_id,hash_permintaan,sub_lingkup_ids,jenis_pengukuran_ids,status,dasar,referensi_sumber,aktor_id) VALUES($1::uuid,$2,$3::uuid,$4,$5::uuid,$6,$7::uuid[],$8::uuid[],$9,$10,$11,$12::uuid)`, v.LaboratoryID, v.Kind, id, revision+1, v.RequestID, hash, groupIDs, detailIDs, v.State, v.Basis, v.Source, a.userID)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, Mutation{ID: id, Revision: revision + 1})
}
