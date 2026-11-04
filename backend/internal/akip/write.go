package akip

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

func replay(ctx context.Context, tx pgx.Tx, requestID, actorID, kind, hash string) (json.RawMessage, bool, error) {
	if !uuidPattern.MatchString(requestID) {
		return nil, false, fail(400, "Identitas permintaan harus UUID")
	}
	if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,73028))`, requestID); e != nil {
		return nil, false, e
	}
	var actor0, kind0, hash0 string
	var result json.RawMessage
	e := tx.QueryRow(ctx, `SELECT aktor_id::text,jenis,hash_permintaan,hasil FROM akip_tindakan WHERE id_permintaan=$1::uuid`, requestID).Scan(&actor0, &kind0, &hash0, &result)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if e != nil {
		return nil, false, e
	}
	if actor0 != actorID || kind0 != kind || hash0 != hash {
		return nil, false, fail(409, "Identitas permintaan telah dipakai untuk tindakan lain")
	}
	var body map[string]any
	_ = json.Unmarshal(result, &body)
	body["replayed"] = true
	result, _ = json.Marshal(body)
	return result, true, nil
}
func remember(ctx context.Context, tx pgx.Tx, requestID, actorID, kind, hash, recordID, versionID, batchID string, result any) error {
	_, e := tx.Exec(ctx, `INSERT INTO akip_tindakan(id_permintaan,aktor_id,jenis,hash_permintaan,rekaman_id,versi_id,batch_id,hasil)VALUES($1::uuid,$2::uuid,$3,$4,NULLIF($5,'')::uuid,NULLIF($6,'')::uuid,NULLIF($7,'')::uuid,$8::jsonb)`, requestID, actorID, kind, hash, recordID, versionID, batchID, result)
	return e
}
func appendVersion(ctx context.Context, tx pgx.Tx, a actor, id string, in Input, sourceRow *int64) (string, string, int, error) {
	if e := validateAttachments(ctx, tx, in.Scope, in.Data.Evidence); e != nil {
		return "", "", 0, e
	}
	if id == "" {
		key := in.SourceKey
		if key == "" {
			key = businessKey(in.Kind, in.Scope, in.Year, in.Period, in.Data)
		}
		if in.Kind == "INDICATOR" && key != businessKey(in.Kind, in.Scope, in.Year, in.Period, in.Data) {
			return "", "", 0, fail(400, "Kunci indikator harus mengikuti kode dan periode yang sama")
		}
		e := tx.QueryRow(ctx, `INSERT INTO akip_rekaman(jenis,cakupan,tahun,periode,kunci_sumber)VALUES($1,$2,$3,$4,$5)RETURNING id::text`, in.Kind, in.Scope, in.Year, in.Period, key).Scan(&id)
		if e != nil {
			return "", "", 0, e
		}
	} else {
		var kind, scope, period, key string
		var year, revision int
		e := tx.QueryRow(ctx, `SELECT jenis,cakupan,tahun,periode,kunci_sumber,revisi FROM akip_rekaman WHERE id=$1::uuid FOR UPDATE`, id).Scan(&kind, &scope, &year, &period, &key, &revision)
		if errors.Is(e, pgx.ErrNoRows) {
			return "", "", 0, fail(404, "Rekaman tidak ditemukan")
		}
		if e != nil {
			return "", "", 0, e
		}
		if !a.allows(scope) {
			return "", "", 0, fail(403, "Rekaman di luar akses akun")
		}
		if revision != in.Revision {
			return "", "", 0, fail(409, "Rekaman sudah berubah. Muat ulang sebelum menyimpan")
		}
		if kind != in.Kind || scope != in.Scope || year != in.Year || period != in.Period || in.SourceKey != "" && key != in.SourceKey {
			return "", "", 0, fail(400, "Jenis, cakupan, periode dan kunci sumber tidak dapat diganti")
		}
		if kind == "INDICATOR" && key != businessKey(kind, scope, year, period, in.Data) {
			return "", "", 0, fail(400, "Kode indikator tidak dapat diganti pada identitas yang sama")
		}
	}
	var seq int
	var versionID string
	e := tx.QueryRow(ctx, `UPDATE akip_rekaman SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid RETURNING revisi`, id).Scan(&seq)
	if e != nil {
		return "", "", 0, e
	}
	e = tx.QueryRow(ctx, `INSERT INTO akip_versi_rekaman(rekaman_id,urutan,data,sidik_data,referensi_sumber,baris_impor_id,aktor_id)VALUES($1::uuid,$2,$3::jsonb,$4,$5,$6,$7::uuid)RETURNING id::text`, id, seq, in.Data, fingerprint(in.Data), in.Data.SourceReference, sourceRow, a.ID).Scan(&versionID)
	return id, versionID, seq, e
}
func (api *API) save(w http.ResponseWriter, r *http.Request) {
	var in Input
	if e := decode(w, r, &in); e != nil {
		respondError(w, e)
		return
	}
	if e := in.validate(); e != nil {
		respondError(w, e)
		return
	}
	id := r.PathValue("id")
	if id != "" && !uuidPattern.MatchString(id) || id == "" && in.Revision != 0 {
		respondError(w, fail(400, "Identitas atau revisi rekaman tidak valid"))
		return
	}
	tx, a, e := api.transaction(r, false, false)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	if !a.allows(in.Scope) {
		respondError(w, fail(403, "Cakupan di luar akses akun"))
		return
	}
	hash := digest([]any{id, in})
	old, found, e := replay(r.Context(), tx, in.RequestID, a.ID, "SAVE", hash)
	if e != nil {
		respondError(w, e)
		return
	}
	if found {
		respond(w, 200, old)
		return
	}
	id, versionID, revision, e := appendVersion(r.Context(), tx, a, id, in, nil)
	if e != nil {
		respondError(w, e)
		return
	}
	result := map[string]any{"id": id, "versionId": versionID, "revision": revision, "replayed": false}
	if e = remember(r.Context(), tx, in.RequestID, a.ID, "SAVE", hash, id, versionID, "", result); e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}

type reviewInput struct {
	RequestID string `json:"requestId"`
	Revision  int    `json:"revision"`
	Decision  string `json:"decision,omitempty"`
	Note      string `json:"note"`
}

func (api *API) review(w http.ResponseWriter, r *http.Request)  { api.decide(w, r, false) }
func (api *API) publish(w http.ResponseWriter, r *http.Request) { api.decide(w, r, true) }
func (api *API) decide(w http.ResponseWriter, r *http.Request, publish bool) {
	var in reviewInput
	if e := decode(w, r, &in); e != nil {
		respondError(w, e)
		return
	}
	vid := r.PathValue("id")
	if !uuidPattern.MatchString(vid) || !uuidPattern.MatchString(in.RequestID) || in.Revision < 1 || strings.TrimSpace(in.Note) == "" || len(in.Note) > 6000 || strings.ContainsRune(in.Note, 0) || !publish && in.Decision != "VERIFIED" && in.Decision != "REJECTED" {
		respondError(w, fail(400, "Isi keputusan, revisi dan catatan review yang valid"))
		return
	}
	tx, a, e := api.transaction(r, true, false)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	action := "REVIEW"
	if publish {
		action = "PUBLISH"
	}
	hash := digest([]any{vid, in, action})
	old, found, e := replay(r.Context(), tx, in.RequestID, a.ID, action, hash)
	if e != nil {
		respondError(w, e)
		return
	}
	if found {
		respond(w, 200, old)
		return
	}
	var recordID, scope, kind string
	var seq, current int
	var data Data
	e = tx.QueryRow(r.Context(), `SELECT r.id::text,r.cakupan,r.jenis,r.revisi,v.urutan,v.data FROM akip_versi_rekaman v JOIN akip_rekaman r ON r.id=v.rekaman_id WHERE v.id=$1::uuid FOR UPDATE OF r`, vid).Scan(&recordID, &scope, &kind, &current, &seq, &data)
	if errors.Is(e, pgx.ErrNoRows) {
		respondError(w, fail(404, "Versi tidak ditemukan"))
		return
	}
	if e != nil {
		respondError(w, e)
		return
	}
	if !a.allows(scope) {
		respondError(w, fail(403, "Cakupan di luar akses akun"))
		return
	}
	if in.Revision != current || seq != current {
		respondError(w, fail(409, "Review hanya untuk versi terkini. Muat ulang rekaman"))
		return
	}
	var already bool
	e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM akip_publikasi WHERE versi_id=$1::uuid)`, vid).Scan(&already)
	if e != nil {
		respondError(w, e)
		return
	}
	if already {
		respondError(w, fail(409, "Versi sudah diterbitkan; koreksi melalui versi baru"))
		return
	}
	result := map[string]any{"id": recordID, "versionId": vid, "revision": current, "replayed": false, "note": in.Note}
	if publish {
		if e = data.validate(kind, true); e != nil {
			respondError(w, e)
			return
		}
		var reviewID, state string
		e = tx.QueryRow(r.Context(), `SELECT id::text,keputusan FROM akip_review WHERE versi_id=$1::uuid ORDER BY dicatat_pada DESC,id DESC LIMIT 1`, vid).Scan(&reviewID, &state)
		if errors.Is(e, pgx.ErrNoRows) || e == nil && state != "VERIFIED" {
			respondError(w, fail(409, "Versi memerlukan review terverifikasi sebelum publikasi"))
			return
		}
		if e != nil {
			respondError(w, e)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO akip_publikasi(rekaman_id,versi_id,review_id,catatan,aktor_id)VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5::uuid)`, recordID, vid, reviewID, in.Note, a.ID)
		result["published"] = true
	} else {
		if in.Decision == "VERIFIED" {
			if e = data.validate(kind, true); e != nil {
				respondError(w, e)
				return
			}
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO akip_review(versi_id,keputusan,catatan,aktor_id)VALUES($1::uuid,$2,$3,$4::uuid)`, vid, in.Decision, in.Note, a.ID)
		result["reviewState"] = in.Decision
	}
	if e == nil {
		e = remember(r.Context(), tx, in.RequestID, a.ID, action, hash, recordID, vid, "", result)
	}
	if e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}
