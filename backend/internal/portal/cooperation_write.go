package portal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (api *spartaAPI) coopOrigin(r *http.Request) error {
	var origin string
	if e := api.db.QueryRow(r.Context(), `SELECT COALESCE(url_dasar,'') FROM aplikasi WHERE kode=$1 AND aktif`, api.application).Scan(&origin); e != nil {
		return e
	}
	if origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "cooperation" || strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		return coopProblem(403, "Asal permintaan tidak sesuai aplikasi")
	}
	return nil
}
func (api *spartaAPI) coopLockActor(r *http.Request, tx pgx.Tx, a coopAccess) error {
	cookie, e := r.Cookie(api.cookieName)
	if e != nil {
		return coopProblem(401, "Silakan masuk")
	}
	sum := sha256.Sum256([]byte(cookie.Value))
	var actor string
	e = tx.QueryRow(r.Context(), `SELECT u.id::text FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.pengguna_id=u.id AND g.aplikasi_id=a.id JOIN peran p ON p.id=g.peran_id WHERE s.hash_token=$1 AND u.id=$2::uuid AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode=$3 FOR SHARE OF s,u,a,g`, hex.EncodeToString(sum[:]), a.user.ID, a.user.Role).Scan(&actor)
	if errors.Is(e, pgx.ErrNoRows) {
		return coopProblem(403, "Akses pengelola telah berubah. Muat ulang halaman.")
	}
	return e
}
func (api *spartaAPI) cooperationSave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	if !a.editable {
		coopError(w, coopProblem(403, "Hanya pengelola kerja sama dapat memperbarui data"))
		return
	}
	if e = api.coopOrigin(r); e != nil {
		coopError(w, e)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 80000)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var input coopInput
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		coopError(w, coopProblem(400, "Isian kerja sama tidak valid"))
		return
	}
	id := r.PathValue("id")
	creating := id == ""
	if creating {
		id = input.RequestID
	} else if !coopID.MatchString(id) {
		coopError(w, coopProblem(400, "Identitas rekaman tidak valid"))
		return
	}
	if input.Kind == "REPRESENTATION" && input.Data.SubjectID == "" {
		input.Data.SubjectID = input.RequestID
	}
	if e = input.validate(); e != nil {
		coopError(w, e)
		return
	}
	if a.scope != "" && input.Scope != a.scope {
		coopError(w, coopProblem(403, "Cakupan di luar akses pengelola"))
		return
	}
	if creating && input.Revision != 0 {
		coopError(w, coopProblem(400, "Revisi awal harus nol"))
		return
	}
	hash := input.hash(id)
	tx, e := api.db.Begin(r.Context())
	if e != nil {
		coopError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	if e = api.coopLockActor(r, tx, a); e != nil {
		coopError(w, e)
		return
	}
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, input.RequestID); e != nil {
		coopError(w, e)
		return
	}
	var previousID, previousActor, previousHash string
	var revision int
	e = tx.QueryRow(r.Context(), `SELECT rekaman_id::text,COALESCE(aktor_id::text,''),hash_permintaan,urutan FROM versi_kerja_sama WHERE id_permintaan=$1::uuid`, input.RequestID).Scan(&previousID, &previousActor, &previousHash, &revision)
	if e == nil {
		if previousID != id || previousActor != a.user.ID || previousHash != hash {
			coopError(w, coopProblem(409, "Identitas permintaan telah dipakai untuk isian lain"))
			return
		}
		writeJSON(w, 200, map[string]any{"id": id, "revision": revision, "replayed": true})
		return
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		coopError(w, e)
		return
	}
	identity := input.identityKey(id)
	if creating {
		if input.Kind == "REPRESENTATION" && input.Data.SubjectID == input.RequestID {
			// Serialize a new-person decision as well as the request retry itself.
			if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,1))`, input.Scope+":"+coopNormalized(input.Data.Person)); e != nil {
				coopError(w, e)
				return
			}
			var exists bool
			e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM rekaman_kerja_sama r JOIN versi_kerja_sama v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.jenis='REPRESENTATION' AND r.cakupan=$1 AND lower(btrim(v.data->>'person'))=lower(btrim($2)))`, input.Scope, input.Data.Person).Scan(&exists)
			if e != nil {
				coopError(w, e)
				return
			}
			if exists {
				coopError(w, coopProblem(409, "Nama ini sudah tercatat. Pilih orang yang sama sebelum menambah keanggotaan."))
				return
			}
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO rekaman_kerja_sama(id,jenis,cakupan,kunci_identitas,kunci_sumber) VALUES($1::uuid,$2,$3,$4,NULLIF($5,''))`, id, input.Kind, input.Scope, identity, input.SourceKey)
	} else {
		var kind, scope, source string
		var current int
		e = tx.QueryRow(r.Context(), `SELECT jenis,cakupan,COALESCE(kunci_sumber,''),revisi FROM rekaman_kerja_sama WHERE id=$1::uuid FOR UPDATE`, id).Scan(&kind, &scope, &source, &current)
		if errors.Is(e, pgx.ErrNoRows) {
			coopError(w, coopProblem(404, "Rekaman tidak tersedia"))
			return
		}
		if e != nil {
			coopError(w, e)
			return
		}
		if a.scope != "" && scope != a.scope {
			coopError(w, coopProblem(403, "Rekaman di luar akses pengelola"))
			return
		}
		if kind != input.Kind || scope != input.Scope || source != input.SourceKey {
			coopError(w, coopProblem(400, "Jenis, cakupan dan identitas sumber tidak dapat diubah"))
			return
		}
		if current != input.Revision {
			coopError(w, coopProblem(409, "Rekaman sudah diperbarui. Muat ulang sebelum menyimpan."))
			return
		}
		_, e = tx.Exec(r.Context(), `UPDATE rekaman_kerja_sama SET kunci_identitas=$2 WHERE id=$1::uuid`, id, identity)
	}
	if e != nil {
		coopWriteError(w, e)
		return
	}
	if input.Kind == "REPRESENTATION" && input.Data.SubjectID != input.RequestID {
		var same string
		e = tx.QueryRow(r.Context(), `SELECT v.data->>'person' FROM rekaman_kerja_sama r JOIN versi_kerja_sama v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.cakupan=$1 AND r.jenis='REPRESENTATION' AND v.data->>'subjectId'=$2 LIMIT 1`, input.Scope, input.Data.SubjectID).Scan(&same)
		if errors.Is(e, pgx.ErrNoRows) || e == nil && same != input.Data.Person {
			coopError(w, coopProblem(400, "Identitas orang tidak cocok dengan rekaman yang tersedia"))
			return
		}
		if e != nil {
			coopError(w, e)
			return
		}
	}
	if input.ParentID != "" {
		var allowed bool
		e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM rekaman_kerja_sama r JOIN versi_kerja_sama v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.id=$1::uuid AND r.cakupan=$2 AND r.jenis IN ('AGREEMENT','REPRESENTATION') AND v.data->>'state'<>'ARCHIVED')`, input.ParentID, input.Scope).Scan(&allowed)
		if e != nil {
			coopError(w, e)
			return
		}
		if !allowed {
			coopError(w, coopProblem(400, "Induk kegiatan tidak tersedia dalam cakupan yang sama"))
			return
		}
	}
	raw, _ := json.Marshal(input.Data)
	var version string
	e = tx.QueryRow(r.Context(), `INSERT INTO versi_kerja_sama(rekaman_id,urutan,induk_id,data,alasan,aktor_id,id_permintaan,hash_permintaan) VALUES($1::uuid,$2,NULLIF($3,'')::uuid,$4::jsonb,$5,$6::uuid,$7::uuid,$8) RETURNING id::text`, id, input.Revision+1, input.ParentID, raw, input.Reason, a.user.ID, input.RequestID, hash).Scan(&version)
	if e != nil {
		coopError(w, e)
		return
	}
	for _, p := range input.Proofs {
		var exists bool
		e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM berkas_kerja_sama WHERE id=$1::uuid AND cakupan=$2)`, p.ID, input.Scope).Scan(&exists)
		if e != nil {
			coopError(w, e)
			return
		}
		if !exists {
			coopError(w, coopProblem(400, "Bukti tidak tersedia pada cakupan rekaman"))
			return
		}
		if _, e = tx.Exec(r.Context(), `INSERT INTO bukti_kerja_sama(versi_id,berkas_id,referensi) VALUES($1::uuid,$2::uuid,$3)`, version, p.ID, p.Reference); e != nil {
			coopError(w, e)
			return
		}
	}
	_, e = tx.Exec(r.Context(), `UPDATE rekaman_kerja_sama SET revisi=$2,diperbarui_pada=now() WHERE id=$1::uuid`, id, input.Revision+1)
	if e != nil {
		coopError(w, e)
		return
	}
	if e = tx.Commit(r.Context()); e != nil {
		coopWriteError(w, e)
		return
	}
	code := 200
	if creating {
		code = 201
	}
	writeJSON(w, code, map[string]any{"id": id, "revision": input.Revision + 1})
}
func coopWriteError(w http.ResponseWriter, e error) {
	var pg *pgconn.PgError
	if errors.As(e, &pg) && pg.Code == "23505" {
		coopError(w, coopProblem(409, "Identitas atau sumber sudah tercatat. Buka rekaman yang ada untuk memperbaruinya."))
		return
	}
	coopError(w, e)
}
