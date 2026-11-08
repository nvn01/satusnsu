package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type InsituContent struct {
	Destination   string `json:"destination"`
	Purpose       string `json:"purpose"`
	DepartureText string `json:"departureText"`
	ReturnDate    string `json:"returnDate"`
	ReturnText    string `json:"returnText"`
	Team          string `json:"team"`
	Approval      string `json:"approval"`
	MinutesNumber string `json:"minutesNumber"`
}
type QualityContent struct {
	Problem       string `json:"problem"`
	Objective     string `json:"objective"`
	Plan          string `json:"plan"`
	Resources     string `json:"resources"`
	Assignee      string `json:"assignee"`
	DueDate       string `json:"dueDate"`
	ScheduleText  string `json:"scheduleText"`
	Action        string `json:"action"`
	RootCause     string `json:"rootCause"`
	Effectiveness string `json:"effectiveness"`
}
type WorkContent struct {
	Title        string          `json:"title"`
	Fields       []string        `json:"fields"`
	State        string          `json:"state"`
	Phase        string          `json:"phase"`
	Date         string          `json:"date"`
	Year         int             `json:"year"`
	Source       string          `json:"source"`
	Notes        string          `json:"notes"`
	Verification string          `json:"verification"`
	VerifiedOn   string          `json:"verifiedOn"`
	Verifier     string          `json:"verifier"`
	Insitu       *InsituContent  `json:"insitu"`
	Quality      *QualityContent `json:"quality"`
}
type WorkEquipment struct {
	AssetID            string `json:"assetId"`
	Name               string `json:"name"`
	Identity           string `json:"identity"`
	Quantity           string `json:"quantity"`
	OutgoingCondition  string `json:"outgoingCondition"`
	OutgoingInspector  string `json:"outgoingInspector"`
	ReturningCondition string `json:"returningCondition"`
	ReturningInspector string `json:"returningInspector"`
	Source             string `json:"source"`
}
type WorkProof struct {
	DocumentVersionID string          `json:"documentVersionId"`
	Purpose           string          `json:"purpose"`
	Section           string          `json:"section"`
	Target            *EvidenceOption `json:"target,omitempty"`
}

// Targets are accepted by ID only. Titles, checksums and source snapshots are
// projected afresh by the server, never trusted from client-supplied JSON.
type WorkProofInput struct {
	DocumentVersionID string `json:"documentVersionId"`
	Purpose           string `json:"purpose"`
	Section           string `json:"section"`
}
type WorkInput struct {
	Common
	WorkContent
	Kind       string           `json:"kind"`
	Code       string           `json:"code"`
	OriginKind string           `json:"originKind"`
	OriginID   string           `json:"originId"`
	Equipment  []WorkEquipment  `json:"equipment"`
	RequestIDs []string         `json:"requestIds"`
	Proofs     []WorkProofInput `json:"proofs"`
}
type WorkVersion struct {
	WorkContent
	ID         string           `json:"id"`
	Sequence   int              `json:"sequence"`
	RecordedAt string           `json:"recordedAt"`
	Origin     *EvidenceOption  `json:"origin"`
	Equipment  []WorkEquipment  `json:"equipment"`
	Orders     []map[string]any `json:"orders"`
	Proofs     []WorkProof      `json:"proofs"`
}
type Work struct {
	ID           string       `json:"id"`
	LaboratoryID string       `json:"laboratoryId"`
	Kind         string       `json:"kind"`
	Code         string       `json:"code"`
	Revision     int          `json:"revision"`
	VersionCount int          `json:"versionCount"`
	Latest       *WorkVersion `json:"latest"`
}

func optionalID(s string) bool { return s == "" || uuidPattern.MatchString(s) }
func (v WorkInput) validate() error {
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !slices.Contains([]string{"INSITU", "IMPROVEMENT", "CORRECTION"}, v.Kind) || !text(v.Code, 128, true) || !text(v.Title, 500, true) || !text(v.Source, 4000, true) || !text(v.Notes, 10000, false) || !slices.Contains(states, v.State) || !slices.Contains([]string{"UNCONFIRMED", "RECORDED", "IN_PROGRESS", "WAITING", "VERIFIED", "CANCELLED"}, v.Phase) || !dateValid(v.Date, v.Year) || !fieldsValid(v.Fields) {
		return fail(400, "Identitas, tahap atau tanggal sumber tidak valid")
	}
	for _, f := range v.Fields {
		if !text(f, 120, true) {
			return fail(400, "Lingkup tidak valid")
		}
	}
	if v.Date != "" && !exactDate(v.Date) || v.VerifiedOn != "" && !exactDate(v.VerifiedOn) {
		return fail(400, "Tanggal lengkap tidak valid")
	}
	if !text(v.Verification, 6000, false) || !text(v.Verifier, 240, false) || !optionalID(v.OriginID) || (v.OriginKind == "") != (v.OriginID == "") {
		return fail(400, "Asal atau verifikasi tidak valid")
	}
	if v.OriginKind != "" && !slices.Contains([]string{"ASSET", "ENVIRONMENT", "METHOD", "ASSURANCE", "SCOPE", "FEEDBACK"}, v.OriginKind) {
		return fail(400, "Jenis asal belum didukung")
	}
	if len(v.Equipment) > 100 || len(v.RequestIDs) > 100 || len(v.Proofs) > 100 {
		return fail(400, "Maksimum 100 baris per bagian")
	}
	if (v.Kind == "INSITU") != (v.Insitu != nil) || (v.Kind != "INSITU") != (v.Quality != nil) {
		return fail(400, "Isi kegiatan tidak sesuai jenisnya")
	}
	if v.Insitu != nil {
		a := v.Insitu
		if !text(a.Destination, 600, true) || !text(a.Purpose, 2000, true) || !text(a.DepartureText, 300, false) || !text(a.ReturnText, 300, false) || !text(a.Team, 2000, false) || !text(a.Approval, 1000, false) || !text(a.MinutesNumber, 240, false) || a.ReturnDate != "" && !exactDate(a.ReturnDate) || v.Date != "" && a.ReturnDate != "" && a.ReturnDate < v.Date {
			return fail(400, "Tanggal kembali, tujuan atau keperluan tidak valid")
		}
	} else {
		q := v.Quality
		if len(v.Equipment) > 0 || !text(q.Problem, 6000, true) || !text(q.Objective, 4000, false) || !text(q.Plan, 6000, false) || !text(q.Resources, 3000, false) || !text(q.Assignee, 240, false) || !text(q.ScheduleText, 500, false) || !text(q.Action, 6000, false) || !text(q.RootCause, 4000, false) || !text(q.Effectiveness, 4000, false) || q.DueDate != "" && !exactDate(q.DueDate) {
			return fail(400, "Rencana atau realisasi tindakan tidak valid")
		}
		if slices.Contains([]string{"IN_PROGRESS", "WAITING", "VERIFIED"}, v.Phase) && !text(q.Assignee, 240, true) {
			return fail(400, "Cantumkan penanggung jawab tindakan")
		}
		if slices.Contains([]string{"WAITING", "VERIFIED"}, v.Phase) && !text(q.Action, 6000, true) {
			return fail(400, "Cantumkan tindakan aktual sebelum verifikasi")
		}
	}
	for _, a := range v.Equipment {
		if !optionalID(a.AssetID) || !text(a.Name, 500, true) || !text(a.Identity, 3000, false) || !text(a.Quantity, 200, false) || !text(a.OutgoingCondition, 500, false) || !text(a.OutgoingInspector, 240, false) || !text(a.ReturningCondition, 500, false) || !text(a.ReturningInspector, 240, false) || !text(a.Source, 4000, true) {
			return fail(400, "Baris alat tidak valid")
		}
	}
	seen := map[string]bool{}
	for _, id := range v.RequestIDs {
		if !uuidPattern.MatchString(id) || seen[id] {
			return fail(400, "Tautan entri order tidak valid atau berulang")
		}
		seen[id] = true
	}
	seen = map[string]bool{}
	verified := false
	for _, p := range v.Proofs {
		key := p.DocumentVersionID + ":" + p.Purpose
		if !uuidPattern.MatchString(p.DocumentVersionID) || !slices.Contains([]string{"SOURCE", "MOVEMENT", "MINUTES", "ACTION", "VERIFICATION"}, p.Purpose) || !text(p.Section, 3000, false) || seen[key] {
			return fail(400, "Versi bukti tidak valid atau berulang")
		}
		seen[key] = true
		verified = verified || p.Purpose == "VERIFICATION"
	}
	if v.Phase == "VERIFIED" && (!verified || !text(v.Verification, 6000, true) || !text(v.Verifier, 240, true) || !exactDate(v.VerifiedOn)) {
		return fail(400, "Selesai memerlukan hasil, tanggal, pemeriksa dan dokumen bukti verifikasi")
	}
	if (v.State == "ARCHIVED" || v.Phase == "CANCELLED") && !text(v.Notes, 10000, true) {
		return fail(400, "Cantumkan alasan arsip atau pembatalan")
	}
	return nil
}
func exactDate(s string) bool { return dateValid(s, 0) && s != "" }

const workVersionJSON = `v.rekaman || jsonb_build_object('id',v.id,'sequence',v.urutan,'recordedAt',v.dicatat_pada,
 'equipment',COALESCE((SELECT jsonb_agg(jsonb_build_object('assetId',COALESCE(e.alat_id::text,''),'name',e.nama,'identity',e.identitas_sumber,'quantity',e.jumlah_sumber,'outgoingCondition',e.kondisi_keluar,'outgoingInspector',e.pemeriksa_keluar,'returningCondition',e.kondisi_kembali,'returningInspector',e.pemeriksa_kembali,'source',e.referensi_sumber) ORDER BY e.urutan) FROM peralatan_pekerjaan_sistu e WHERE e.versi_id=v.id),'[]'::jsonb),
 'orders',COALESCE((SELECT jsonb_agg(o.cuplikan_sumber ORDER BY o.permohonan_id) FROM order_pekerjaan_sistu o WHERE o.versi_id=v.id),'[]'::jsonb),
 'proofs',COALESCE((SELECT jsonb_agg(jsonb_build_object('documentVersionId',b.versi_dokumen_id,'purpose',b.kegunaan,'section',b.referensi_bagian,'target',b.cuplikan_sumber) ORDER BY b.versi_dokumen_id,b.kegunaan) FROM bukti_pekerjaan_sistu b WHERE b.versi_id=v.id),'[]'::jsonb))`
const workJSON = `jsonb_build_object('id',w.id,'laboratoryId',w.laboratorium_id,'kind',w.jenis,'code',w.kode,'revision',w.revisi,'versionCount',(SELECT count(*) FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id),'latest',(` + `SELECT ` + workVersionJSON + ` FROM versi_pekerjaan_sistu v WHERE v.pekerjaan_id=w.id ORDER BY v.urutan DESC LIMIT 1))`

func readWorks(ctx context.Context, db querier, ids []string) ([]Work, error) {
	return loadRows[Work](ctx, db, `SELECT `+workJSON+` FROM pekerjaan_sistu w WHERE w.laboratorium_id=ANY($1::uuid[]) ORDER BY w.diperbarui_pada DESC,w.kode,w.id`, ids)
}
func workMatches(w Work, r *http.Request) bool {
	v := w.Latest
	if v == nil {
		return false
	}
	q := r.URL.Query()
	group := q.Get("kind")
	if group == "QUALITY" && w.Kind == "INSITU" || group != "" && group != "QUALITY" && w.Kind != group {
		return false
	}
	if state := q.Get("state"); state != "" {
		if v.State != state {
			return false
		}
	} else if v.State == "ARCHIVED" {
		return false
	}
	if phase := q.Get("phase"); phase != "" && v.Phase != phase {
		return false
	}
	if f := q.Get("field"); f != "" && !slices.Contains(v.Fields, f) {
		return false
	}
	if y := q.Get("year"); y != "" {
		year := v.Year
		if v.Date != "" {
			year, _ = strconv.Atoi(v.Date[:4])
		}
		if strconv.Itoa(year) != y {
			return false
		}
	}
	search := strings.ToLower(strings.TrimSpace(q.Get("q")))
	if search == "" {
		return true
	}
	if search == "mig-id-" && group == "QUALITY" {
		return w.Kind == "IMPROVEMENT" && strings.HasPrefix(w.Code, "MIG-ID-")
	}
	values := []string{w.Code, v.Title, v.Source, v.Notes}
	if v.Insitu != nil {
		values = append(values, v.Insitu.Destination, v.Insitu.Purpose, v.Insitu.MinutesNumber)
		for _, order := range v.Orders {
			number, _ := order["order"].(string)
			registration, _ := order["registration"].(string)
			values = append(values, number, registration)
		}
	} else if v.Quality != nil {
		values = append(values, v.Quality.Problem, v.Quality.Assignee)
	}
	return strings.Contains(strings.ToLower(strings.Join(values, " ")), search)
}
func (api *API) works(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	if !text(r.URL.Query().Get("q"), 200, false) {
		respondError(w, fail(400, "Pencarian terlalu panjang"))
		return
	}
	items, err := readWorks(r.Context(), api.db, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "WORK", func(s Work) string { return s.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	filtered := []Work{}
	fields := []string{}
	years := []int{}
	for _, item := range items {
		if item.Latest != nil {
			fields = append(fields, item.Latest.Fields...)
			y := item.Latest.Year
			if item.Latest.Date != "" {
				y, _ = strconv.Atoi(item.Latest.Date[:4])
			}
			if y != 0 {
				years = append(years, y)
			}
		}
		if workMatches(item, r) {
			filtered = append(filtered, item)
		}
	}
	slices.Sort(fields)
	fields = slices.Compact(fields)
	slices.Sort(years)
	years = slices.Compact(years)
	slices.Reverse(years)
	total := len(filtered)
	pages := (total + 19) / 20
	if pages < 1 {
		pages = 1
	}
	page := pageNumber(r)
	if page > pages {
		page = pages
	}
	start := (page - 1) * 20
	end := min(start+20, total)
	respond(w, 200, map[string]any{"items": filtered[start:end], "total": total, "page": page, "pages": pages, "fields": fields, "years": years})
}
func (api *API) workDetail(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Work](r.Context(), api.db, `SELECT `+workJSON+` FROM pekerjaan_sistu w WHERE w.id=$1::uuid AND w.laboratorium_id=ANY($2::uuid[])`, id, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	if len(items) != 1 {
		respondError(w, fail(404, "Rekaman tidak ditemukan dalam lab Anda"))
		return
	}
	versions, err := loadRows[WorkVersion](r.Context(), api.db, `SELECT `+workVersionJSON+` FROM versi_pekerjaan_sistu v WHERE pekerjaan_id=$1::uuid ORDER BY urutan DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	history, err := loadRows[Event](r.Context(), api.db, `SELECT jsonb_build_object('id',e.id,'revision',e.revisi,'kind',e.jenis,'actor',COALESCE(u.nama_tampilan,'Impor sumber'),'recordedAt',e.dicatat_pada,'snapshot',e.rekaman) FROM riwayat_sistu e LEFT JOIN pengguna u ON u.id=e.aktor_id WHERE pekerjaan_id=$1::uuid ORDER BY revisi DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"item": items[0], "versions": versions, "history": history})
}
func (api *API) saveWork(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v WorkInput
	err := decode(w, r, &v)
	if err == nil {
		err = v.validate()
	}
	id := ""
	if err == nil && r.Method == "PUT" {
		id, err = idValue(r)
	}
	if err == nil && id == "" && v.Revision != 0 {
		err = fail(409, "Revisi awal harus nol")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if id != "" {
		var revision int
		var kind, code string
		err = tx.QueryRow(r.Context(), `SELECT revisi,jenis,kode FROM pekerjaan_sistu WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, id, v.LaboratoryID).Scan(&revision, &kind, &code)
		if errors.Is(err, pgx.ErrNoRows) {
			err = fail(404, "Rekaman tidak ditemukan dalam lab Anda")
		}
		if err == nil && (revision != v.Revision || kind != v.Kind || code != v.Code) {
			err = fail(409, "Rekaman atau identitas berubah. Muat ulang sebelum menyimpan.")
		}
	}
	if err == nil && id == "" {
		err = tx.QueryRow(r.Context(), `INSERT INTO pekerjaan_sistu(laboratorium_id,jenis,kode) VALUES($1::uuid,$2,$3) RETURNING id::text`, v.LaboratoryID, v.Kind, v.Code).Scan(&id)
	}
	var origin *EvidenceOption
	var originAsset, originEnvironment, originCapability, originFeedback any
	if err == nil && v.OriginID != "" {
		origin, err = readWorkOrigin(r.Context(), tx, v.LaboratoryID, v.OriginKind, v.OriginID)
		switch v.OriginKind {
		case "ASSET":
			originAsset = v.OriginID
		case "ENVIRONMENT":
			originEnvironment = v.OriginID
		case "METHOD", "ASSURANCE", "SCOPE":
			originCapability = v.OriginID
		case "FEEDBACK":
			originFeedback = v.OriginID
		}
	}
	var versionID string
	if err == nil {
		raw, _ := json.Marshal(struct {
			WorkContent
			Origin *EvidenceOption `json:"origin"`
		}{v.WorkContent, origin})
		err = tx.QueryRow(r.Context(), `INSERT INTO versi_pekerjaan_sistu(pekerjaan_id,urutan,rekaman,asal_alat_id,asal_lingkungan_id,asal_versi_kapabilitas_id,asal_masukan_id) SELECT $1::uuid,COALESCE(max(urutan),0)+1,$2::jsonb,$3::uuid,$4::uuid,$5::uuid,$6::uuid FROM versi_pekerjaan_sistu WHERE pekerjaan_id=$1::uuid RETURNING id::text`, id, raw, originAsset, originEnvironment, originCapability, originFeedback).Scan(&versionID)
	}
	for i, e := range v.Equipment {
		if err != nil {
			break
		}
		if e.AssetID != "" {
			_, err = readWorkOrigin(r.Context(), tx, v.LaboratoryID, "ASSET", e.AssetID)
		}
		if err == nil {
			_, err = tx.Exec(r.Context(), `INSERT INTO peralatan_pekerjaan_sistu(versi_id,urutan,alat_id,nama,identitas_sumber,jumlah_sumber,kondisi_keluar,pemeriksa_keluar,kondisi_kembali,pemeriksa_kembali,referensi_sumber) VALUES($1::uuid,$2,$3::uuid,$4,$5,$6,$7,$8,$9,$10,$11)`, versionID, i+1, nullable(e.AssetID), e.Name, e.Identity, e.Quantity, e.OutgoingCondition, e.OutgoingInspector, e.ReturningCondition, e.ReturningInspector, e.Source)
		}
	}
	for _, request := range v.RequestIDs {
		if err != nil {
			break
		}
		var raw []byte
		err = tx.QueryRow(r.Context(), orderProjection+` WHERE p.id=$1::uuid AND p.laboratorium_id=$2::uuid`, request, v.LaboratoryID).Scan(&raw)
		if errors.Is(err, pgx.ErrNoRows) {
			err = fail(400, "Order tidak ditemukan dalam lab yang sama")
		}
		if err == nil {
			_, err = tx.Exec(r.Context(), `INSERT INTO order_pekerjaan_sistu(versi_id,permohonan_id,cuplikan_sumber) VALUES($1::uuid,$2::uuid,$3::jsonb)`, versionID, request, raw)
		}
	}
	for _, proof := range v.Proofs {
		if err != nil {
			break
		}
		target, e := readWorkOrigin(r.Context(), tx, v.LaboratoryID, "DOCUMENT", proof.DocumentVersionID)
		err = e
		if err == nil {
			raw, _ := json.Marshal(target)
			_, err = tx.Exec(r.Context(), `INSERT INTO bukti_pekerjaan_sistu(versi_id,versi_dokumen_id,kegunaan,referensi_bagian,cuplikan_sumber) VALUES($1::uuid,$2::uuid,$3,$4,$5::jsonb)`, versionID, proof.DocumentVersionID, proof.Purpose, proof.Section, raw)
		}
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE pekerjaan_sistu SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		raw, _ := json.Marshal(map[string]any{"versionId": versionID, "kind": v.Kind, "code": v.Code, "title": v.Title, "phase": v.Phase, "state": v.State, "notes": v.Notes})
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sistu(laboratorium_id,pekerjaan_id,revisi,jenis,aktor_id,id_permintaan,hash_permintaan,rekaman) VALUES($1::uuid,$2::uuid,$3,'WORK_VERSION_RECORDED',$4::uuid,$5::uuid,$6,$7::jsonb)`, v.LaboratoryID, id, v.Revision+1, a.userID, v.RequestID, hash, raw)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	status := 200
	if r.Method == "POST" {
		status = 201
	}
	complete(w, r, tx, id, v.Revision+1, status)
}
