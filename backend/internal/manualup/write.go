package manualup

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (api *API) begin(r *http.Request) (pgx.Tx, actor, error) {
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.Serializable})
	if e != nil {
		return nil, actor{}, e
	}
	a, e := api.authorize(r.Context(), r, tx, true)
	if e != nil {
		_ = tx.Rollback(r.Context())
		return nil, a, e
	}
	return tx, a, nil
}
func lockLab(r *http.Request, tx pgx.Tx, a actor, lab Laboratory) error {
	// Lock current membership as well as the role grant for lab-bound writers.
	var id string
	if e := tx.QueryRow(r.Context(), `SELECT id::text FROM laboratorium WHERE id=$1::uuid AND aktif AND kode IN('SNSU-KIMIA','SNSU-BIOLOGI') FOR SHARE`, lab.ID).Scan(&id); e != nil {
		return fail(403, "Laboratorium tidak aktif")
	}
	var global bool
	if e := tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM hak_akses g JOIN aplikasi p ON p.id=g.aplikasi_id JOIN peran role ON role.id=g.peran_id WHERE g.pengguna_id=$1::uuid AND p.kode='main-portal' AND p.aktif AND g.aktif AND g.berlaku_mulai<=now()AND(g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())AND role.kode IN('akip_operator','akip_reviewer'))`, a.ID).Scan(&global); e != nil {
		return e
	}
	if !global {
		if e := tx.QueryRow(r.Context(), `SELECT m.laboratorium_id::text FROM keanggotaan_laboratorium m WHERE m.pengguna_id=$1::uuid AND m.laboratorium_id=$2::uuid AND(m.mulai_pada IS NULL OR m.mulai_pada<=current_date)AND(m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) FOR SHARE`, a.ID, lab.ID).Scan(&id); e != nil {
			return fail(403, "Keanggotaan laboratorium tidak aktif")
		}
	}
	return nil
}
func replay(r *http.Request, tx pgx.Tx, a actor, requestID, fingerprint string) (map[string]any, bool, error) {
	var user, saved string
	var raw []byte
	e := tx.QueryRow(r.Context(), `SELECT aktor_id::text,hash_permintaan,hasil FROM manual_up_tindakan WHERE id_permintaan=$1::uuid`, requestID).Scan(&user, &saved, &raw)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if e != nil {
		return nil, false, e
	}
	if user != a.ID || saved != fingerprint {
		return nil, false, fail(409, "Identitas permintaan telah dipakai untuk perubahan lain")
	}
	result := map[string]any{}
	if e = json.Unmarshal(raw, &result); e != nil {
		return nil, false, e
	}
	result["replayed"] = true
	return result, true, nil
}
func saveAction(r *http.Request, tx pgx.Tx, a actor, requestID, fingerprint, id, version string, result map[string]any) error {
	raw, _ := json.Marshal(result)
	_, e := tx.Exec(r.Context(), `INSERT INTO manual_up_tindakan(id_permintaan,aktor_id,hash_permintaan,rekaman_id,versi_id,hasil)VALUES($1::uuid,$2::uuid,$3,$4::uuid,$5::uuid,$6::jsonb)`, requestID, a.ID, fingerprint, id, version, raw)
	return e
}
func (api *API) save(w http.ResponseWriter, r *http.Request) {
	var in Input
	if e := decode(w, r, &in); e != nil {
		respondError(w, e)
		return
	}
	if e := validate(&in); e != nil {
		respondError(w, e)
		return
	}
	id := r.PathValue("id")
	if id != "" && !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas rekaman tidak valid"))
		return
	}
	tx, a, e := api.begin(r)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	if e = a.writing(r, in.LaboratoryID, false); e != nil {
		respondError(w, e)
		return
	}
	lab, _ := a.lab(in.LaboratoryID)
	if e = lockLab(r, tx, a, lab); e != nil {
		respondError(w, e)
		return
	}
	fingerprint := hash([]any{"SAVE", id, in})
	if result, found, e := replay(r, tx, a, in.RequestID, fingerprint); e != nil {
		respondError(w, e)
		return
	} else if found {
		respond(w, 200, result)
		return
	}
	if id == "" {
		if in.Revision != 0 {
			respondError(w, fail(409, "Revisi rekaman baru harus nol"))
			return
		}
		e = tx.QueryRow(r.Context(), `INSERT INTO manual_up_rekaman(laboratorium_id,kunci_sumber)VALUES($1::uuid,$2)RETURNING id::text`, in.LaboratoryID, in.SourceKey).Scan(&id)
	} else {
		var labID, key string
		var revision int
		e = tx.QueryRow(r.Context(), `SELECT laboratorium_id::text,kunci_sumber,revisi FROM manual_up_rekaman WHERE id=$1::uuid FOR UPDATE`, id).Scan(&labID, &key, &revision)
		if errors.Is(e, pgx.ErrNoRows) {
			e = fail(404, "Rekaman tidak ditemukan")
		}
		if e == nil && (labID != in.LaboratoryID || key != in.SourceKey) {
			e = fail(409, "Laboratorium dan identitas sumber rekaman tidak dapat diganti")
		}
		if e == nil && revision != in.Revision {
			e = fail(409, "Rekaman telah berubah; muat ulang sebelum mengoreksi")
		}
	}
	if e != nil {
		respondError(w, e)
		return
	}
	var seq int
	if e = tx.QueryRow(r.Context(), `UPDATE manual_up_rekaman SET revisi=revisi+1,diperbarui_pada=now()WHERE id=$1::uuid RETURNING revisi`, id).Scan(&seq); e != nil {
		respondError(w, e)
		return
	}
	raw, _ := json.Marshal(in.Data)
	var version string
	e = tx.QueryRow(r.Context(), `INSERT INTO manual_up_versi(rekaman_id,urutan,data,sidik_data,aktor_id)VALUES($1::uuid,$2,$3::jsonb,$4,$5::uuid)RETURNING id::text`, id, seq, raw, hash(in.Data), a.ID).Scan(&version)
	if e != nil {
		respondError(w, e)
		return
	}
	result := map[string]any{"id": id, "versionId": version, "revision": seq, "state": "DRAFT"}
	if e = saveAction(r, tx, a, in.RequestID, fingerprint, id, version, result); e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}
func (api *API) review(w http.ResponseWriter, r *http.Request) {
	var in ReviewInput
	if e := decode(w, r, &in); e != nil {
		respondError(w, e)
		return
	}
	vid := r.PathValue("id")
	in.Note = strings.TrimSpace(in.Note)
	if !uuidPattern.MatchString(vid) || !uuidPattern.MatchString(in.RequestID) || in.Revision < 1 || (in.Decision != "VERIFIED" && in.Decision != "REJECTED") || in.Note == "" || len(in.Note) > 2000 {
		respondError(w, fail(400, "Lengkapi keputusan, alasan tinjauan dan revisi yang benar"))
		return
	}
	tx, a, e := api.begin(r)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	var id, labID string
	var revision, sequence int
	var raw []byte
	e = tx.QueryRow(r.Context(), `SELECT r.id::text,r.laboratorium_id::text,r.revisi,v.urutan,v.data FROM manual_up_rekaman r JOIN manual_up_versi v ON v.rekaman_id=r.id WHERE v.id=$1::uuid FOR UPDATE OF r`, vid).Scan(&id, &labID, &revision, &sequence, &raw)
	if e != nil {
		respondError(w, fail(404, "Versi rekaman tidak ditemukan"))
		return
	}
	if e = a.writing(r, labID, true); e != nil {
		respondError(w, e)
		return
	}
	lab, _ := a.lab(labID)
	if e = lockLab(r, tx, a, lab); e != nil {
		respondError(w, e)
		return
	}
	fingerprint := hash([]any{"REVIEW", vid, in})
	if result, found, e := replay(r, tx, a, in.RequestID, fingerprint); e != nil {
		respondError(w, e)
		return
	} else if found {
		respond(w, 200, result)
		return
	}
	if revision != in.Revision || sequence != revision {
		respondError(w, fail(409, "Hanya versi terbaru dapat ditinjau. Muat ulang rekaman."))
		return
	}
	// Serialize manual approvals per laboratory. A later SPARTA import is still
	// handled dynamically by the separate contribution view.
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended('manual-up:'||$1,0))`, labID); e != nil {
		respondError(w, e)
		return
	}
	var data Data
	if e = json.Unmarshal(raw, &data); e != nil {
		respondError(w, e)
		return
	}
	conflicts, e := api.conflicts(r, tx, labID, data, id)
	if e != nil {
		respondError(w, e)
		return
	}
	if in.Decision == "VERIFIED" && !data.Withdrawn && len(conflicts) > 0 {
		respondError(w, fail(409, "Nomor order/sertifikat perlu direkonsiliasi dengan sumber yang sudah ada. Jangan menghitungnya dua kali."))
		return
	}
	_, e = tx.Exec(r.Context(), `INSERT INTO manual_up_tinjauan(versi_id,keputusan,catatan,aktor_id)VALUES($1::uuid,$2,$3,$4::uuid)`, vid, in.Decision, in.Note, a.ID)
	if e == nil && in.Decision == "VERIFIED" {
		_, e = tx.Exec(r.Context(), `UPDATE manual_up_rekaman SET versi_ditinjau_id=$2::uuid,diperbarui_pada=now()WHERE id=$1::uuid`, id, vid)
	}
	if e != nil {
		respondError(w, e)
		return
	}
	result := map[string]any{"id": id, "versionId": vid, "revision": revision, "state": in.Decision}
	if e = saveAction(r, tx, a, in.RequestID, fingerprint, id, vid, result); e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}
