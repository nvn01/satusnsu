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

func (api *spartaAPI) feedbackAppend(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, err := api.feedbackAuthorize(r)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	if !a.editable {
		feedbackRespondError(w, feedbackFail(403, "Hanya Tim Layanan yang dapat memperbarui tindak lanjut"))
		return
	}
	key := r.PathValue("key")
	if !feedbackKeyPattern.MatchString(key) {
		feedbackRespondError(w, feedbackFail(400, "Identitas masukan tidak valid"))
		return
	}
	var origin string
	if err = api.db.QueryRow(r.Context(), `SELECT COALESCE(url_dasar,'') FROM aplikasi WHERE kode=$1 AND aktif`, api.application).Scan(&origin); err != nil {
		feedbackRespondError(w, err)
		return
	}
	if origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "feedback-followup" || strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		feedbackRespondError(w, feedbackFail(403, "Asal permintaan tidak sesuai aplikasi"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 70000)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input feedbackInput
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		feedbackRespondError(w, feedbackFail(400, "Isian tindak lanjut tidak valid"))
		return
	}
	if err = input.validate(); err != nil {
		feedbackRespondError(w, err)
		return
	}
	tx, err := api.db.Begin(r.Context())
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	// Recheck and lock the authenticated session/grant within the write transaction.
	cookie, _ := r.Cookie(api.cookieName)
	digest := sha256.Sum256([]byte(cookie.Value))
	var actor string
	err = tx.QueryRow(r.Context(), `SELECT u.id::text FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id
 JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.aplikasi_id=a.id AND g.pengguna_id=u.id
 JOIN peran p ON p.id=g.peran_id WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now()
 AND u.id=$2::uuid AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif
 AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
 AND p.kode='service_followup_mrb' FOR SHARE OF s,u,a,g`, hex.EncodeToString(digest[:]), a.user.ID).Scan(&actor)
	if errors.Is(err, pgx.ErrNoRows) {
		feedbackRespondError(w, feedbackFail(403, "Akses Tim Layanan telah berubah. Muat ulang halaman."))
		return
	}
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, input.RequestID)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	hash := feedbackRequestHash(key, input)
	var previousKey, previousActor, previousHash string
	var previousRevision int
	err = tx.QueryRow(r.Context(), `SELECT c.kunci_awal,e.aktor_id::text,e.hash_permintaan,e.revisi FROM riwayat_tindak_lanjut_masukan e
 JOIN tindak_lanjut_masukan c ON c.id=e.tindak_lanjut_id WHERE e.id_permintaan=$1::uuid`, input.RequestID).Scan(&previousKey, &previousActor, &previousHash, &previousRevision)
	if err == nil {
		if previousKey != key || previousActor != actor || previousHash != hash {
			feedbackRespondError(w, feedbackFail(409, "Identitas permintaan sudah digunakan untuk isian lain"))
			return
		}
		writeJSON(w, 200, map[string]any{"key": key, "revision": previousRevision, "replayed": true})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		feedbackRespondError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,1))`, key)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	items, err := loadFeedbackItems(r.Context(), tx, a)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	item, err := feedbackFind(items, key)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	if item.Revision != input.Revision {
		feedbackRespondError(w, feedbackFail(409, "Catatan sudah diperbarui. Muat ulang rincian sebelum menyimpan."))
		return
	}
	// A named PIC must still have the same narrowly scoped service grant.
	var assigned string
	err = tx.QueryRow(r.Context(), `SELECT u.id::text FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id JOIN peran p ON p.id=g.peran_id JOIN aplikasi a ON a.id=g.aplikasi_id
 WHERE u.id=$1::uuid AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND p.kode='service_followup_mrb'
 AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) FOR SHARE OF u,g`, input.AssigneeID).Scan(&assigned)
	if errors.Is(err, pgx.ErrNoRows) {
		feedbackRespondError(w, feedbackFail(400, "PIC harus akun Tim Layanan MRB yang aktif"))
		return
	}
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	if item.CaseID == "" {
		err = tx.QueryRow(r.Context(), `INSERT INTO tindak_lanjut_masukan(kunci_awal,laboratorium_id) VALUES($1,$2::uuid) RETURNING id::text`, item.Key, item.LabID).Scan(&item.CaseID)
		if err != nil {
			feedbackWriteError(w, err)
			return
		}
	}
	// Link every original row in the logical feedback group, retaining its native ID.
	for _, source := range item.Sources {
		var owner string
		err = tx.QueryRow(r.Context(), `INSERT INTO sumber_tindak_lanjut_masukan(id_umpanbalik,tindak_lanjut_id,baris_impor_awal_id)
  VALUES($1,$2::uuid,$3::bigint) ON CONFLICT(id_umpanbalik) DO NOTHING RETURNING tindak_lanjut_id::text`, source.ID, item.CaseID, source.RowID).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(r.Context(), `SELECT tindak_lanjut_id::text FROM sumber_tindak_lanjut_masukan WHERE id_umpanbalik=$1`, source.ID).Scan(&owner)
		}
		if err != nil {
			feedbackWriteError(w, err)
			return
		}
		if owner != item.CaseID {
			feedbackRespondError(w, feedbackFail(409, "Hubungan sumber telah berubah. Muat ulang masukan."))
			return
		}
	}
	var revision int
	err = tx.QueryRow(r.Context(), `UPDATE tindak_lanjut_masukan SET revisi=revisi+1 WHERE id=$1::uuid AND revisi=$2 RETURNING revisi`, item.CaseID, input.Revision).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		feedbackRespondError(w, feedbackFail(409, "Catatan diperbarui oleh sesi lain. Muat ulang rincian."))
		return
	}
	if err != nil {
		feedbackWriteError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_tindak_lanjut_masukan(tindak_lanjut_id,revisi,kode_status,tanggapan,tindakan,referensi_bukti,catatan,tanggal_kejadian,aktor_id,penanggung_jawab_id,id_permintaan,hash_permintaan)
 VALUES($1::uuid,$2,$3,$4,$5,$6,$7,NULLIF($8,'')::date,$9::uuid,$10::uuid,$11::uuid,$12)`, item.CaseID, revision, input.Status, input.Response, input.Action, input.Evidence, input.Notes, input.OccurredOn, actor, assigned, input.RequestID, hash)
	if err != nil {
		feedbackWriteError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		feedbackWriteError(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"key": item.Key, "revision": revision, "replayed": false})
}
func feedbackWriteError(w http.ResponseWriter, err error) {
	var p *pgconn.PgError
	if errors.As(err, &p) && p.Code == "23505" {
		feedbackRespondError(w, feedbackFail(409, "Masukan baru saja diperbarui. Muat ulang rincian."))
		return
	}
	feedbackRespondError(w, err)
}
