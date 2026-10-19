package cmc

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func decodeInput(w http.ResponseWriter, r *http.Request, create bool) (Input, error) {
	var input Input
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return input, fail(400, "Isian CMC tidak valid atau terlalu panjang")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return input, fail(400, "Gunakan satu isian JSON")
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Identifier = strings.TrimSpace(input.Identifier)
	input.LocalReference = strings.TrimSpace(input.LocalReference)
	input.SourceReference = strings.TrimSpace(input.SourceReference)
	input.StatusText = strings.TrimSpace(input.StatusText)
	if err := input.validate(create); err != nil {
		return input, fail(400, err.Error())
	}
	if create && !input.SetsCurrent {
		return input, fail(400, "Catatan awal harus memiliki status sumber")
	}
	return input, nil
}

type mutation struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
	Replayed bool   `json:"replayed"`
}

func replay(r *http.Request, tx pgx.Tx, authority access, input Input) (*mutation, error) {
	if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, input.RequestID); err != nil {
		return nil, err
	}
	var found mutation
	var actor, hash, lab string
	err := tx.QueryRow(r.Context(), `SELECT e.kemampuan_cmc_id::text,e.revisi,e.aktor_id::text,e.hash_permintaan,c.laboratorium_id::text
  FROM riwayat_status_cmc e JOIN kemampuan_cmc c ON c.id=e.kemampuan_cmc_id WHERE e.id_permintaan=$1::uuid`, input.RequestID).Scan(&found.ID, &found.Revision, &actor, &hash, &lab)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if actor != authority.userID || hash != requestHash(input) || !authority.editable(lab) {
		return nil, fail(409, "Kunci permintaan sudah dipakai untuk isian lain")
	}
	found.Replayed = true
	return &found, nil
}
func conflictFor(authority access, id, lab, message string) error {
	found := ""
	for _, allowed := range authority.labs {
		if allowed.ID == lab {
			found = id
		}
	}
	return apiError{status: 409, message: message, existingID: found}
}
func existingRecord(r *http.Request, tx pgx.Tx, input Input, authority access) error {
	var id, lab string
	err := tx.QueryRow(r.Context(), `SELECT id::text,laboratorium_id::text FROM kemampuan_cmc
  WHERE ($1<>'' AND kode_kemampuan=$1) OR ($2<>'' AND laboratorium_id=$3::uuid AND referensi_pengajuan_lokal=$2) LIMIT 1`, input.Identifier, input.LocalReference, input.LaboratoryID).Scan(&id, &lab)
	if err == nil {
		return conflictFor(authority, id, lab, "Identitas pengajuan sudah ada. Buka dan lanjutkan riwayatnya; tahun baru tidak memerlukan catatan baru.")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return nil
}
func insertEvent(r *http.Request, tx pgx.Tx, authority access, id string, revision int, input Input, before *string) error {
	after := nullable(input.Identifier)
	if after == nil {
		after = before
	}
	_, err := tx.Exec(r.Context(), `INSERT INTO riwayat_status_cmc(kemampuan_cmc_id,revisi,kode_status,teks_status,menjadi_status_terakhir,
  tanggal_kejadian,tanggal_observasi_sumber,aktor_id,jenis_sumber,referensi_sumber,catatan,identitas_sebelum,identitas_sesudah,id_permintaan,hash_permintaan)
  VALUES($1::uuid,$2,$3,$4,$5,$6::date,$7::date,$8::uuid,'USER',$9,$10,$11,$12,$13::uuid,$14)`, id, revision, input.Status, input.StatusText, input.SetsCurrent, nullable(input.OccurredAt), nullable(input.ObservedAsOf), authority.userID, input.SourceReference, nullable(input.Notes), before, after, input.RequestID, requestHash(input))
	return err
}
func (api *API) create(w http.ResponseWriter, r *http.Request) {
	authority, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = authority.writing(r); err != nil {
		respondError(w, err)
		return
	}
	input, err := decodeInput(w, r, true)
	if err != nil {
		respondError(w, err)
		return
	}
	tx, err := api.db.Begin(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	// Recheck inside the transaction; body fields cannot grant lab access.
	authority, err = api.authorize(r.Context(), r, tx)
	if err != nil {
		respondError(w, err)
		return
	}
	if !authority.editable(input.LaboratoryID) {
		respondError(w, fail(403, "PIC hanya dapat mencatat CMC laboratoriumnya"))
		return
	}
	previous, err := replay(r, tx, authority, input)
	if err != nil {
		respondError(w, err)
		return
	}
	if previous != nil {
		respond(w, 200, previous)
		return
	}
	if err = existingRecord(r, tx, input, authority); err != nil {
		respondError(w, err)
		return
	}
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO kemampuan_cmc(laboratorium_id,kode_kemampuan,judul,referensi_pengajuan_lokal,jenis_pengajuan,tahun_pengajuan,diajukan_pada,teks_tanggal_pengajuan,teks_status_eksternal,referensi_sumber,revisi_catatan)
  VALUES($1::uuid,$2,$3,$4,$5,$6,$7::date,$8,$9,$10,1) ON CONFLICT DO NOTHING RETURNING id::text`, input.LaboratoryID, nullable(input.Identifier), input.Title, nullable(input.LocalReference), input.SubmissionKind, input.SubmissionYear, nullable(input.SubmittedAt), submissionText(input), input.StatusText, input.SourceReference).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		if err = existingRecord(r, tx, input, authority); err == nil {
			err = fail(409, "Identitas telah dicatat oleh pembaruan lain. Muat ulang register.")
		}
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = insertEvent(r, tx, authority, id, 1, input, nil); err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 201, mutation{ID: id, Revision: 1})
}
func submissionText(input Input) string {
	if input.SubmittedAt != "" {
		return input.SubmittedAt
	}
	return jsonNumber(input.SubmissionYear)
}
func (api *API) append(w http.ResponseWriter, r *http.Request) {
	if !uuidPattern.MatchString(r.PathValue("id")) {
		respondError(w, fail(400, "Identitas catatan tidak valid"))
		return
	}
	authority, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = authority.writing(r); err != nil {
		respondError(w, err)
		return
	}
	input, err := decodeInput(w, r, false)
	if err != nil {
		respondError(w, err)
		return
	}
	tx, err := api.db.Begin(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	authority, err = api.authorize(r.Context(), r, tx)
	if err != nil {
		respondError(w, err)
		return
	}
	previous, err := replay(r, tx, authority, input)
	if err != nil {
		respondError(w, err)
		return
	}
	if previous != nil {
		if previous.ID != r.PathValue("id") {
			respondError(w, fail(409, "Kunci permintaan merujuk catatan lain"))
			return
		}
		respond(w, 200, previous)
		return
	}
	var lab string
	var revision int
	var identifier *string
	err = tx.QueryRow(r.Context(), `SELECT laboratorium_id::text,revisi_catatan,kode_kemampuan FROM kemampuan_cmc WHERE id=$1::uuid FOR UPDATE`, r.PathValue("id")).Scan(&lab, &revision, &identifier)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, fail(404, "Catatan CMC tidak ditemukan"))
		return
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if !authority.editable(lab) {
		respondError(w, fail(403, "PIC hanya dapat memperbarui CMC laboratoriumnya"))
		return
	}
	if revision != input.ExpectedRevision {
		respondError(w, conflictFor(authority, r.PathValue("id"), lab, "Catatan sudah berubah. Muat ulang riwayat sebelum menyimpan."))
		return
	}
	if identifier != nil && input.Identifier != "" && *identifier != input.Identifier {
		respondError(w, fail(409, "ID resmi tidak ditimpa. Untuk versi resmi berbeda, catat versi baru dengan bukti yang sesuai."))
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE kemampuan_cmc SET kode_kemampuan=COALESCE($2,kode_kemampuan),revisi_catatan=revisi_catatan+1,diperbarui_pada=now(),
  teks_status_eksternal=CASE WHEN $3 THEN $4 ELSE teks_status_eksternal END WHERE id=$1::uuid`, r.PathValue("id"), nullable(input.Identifier), input.SetsCurrent, input.StatusText)
	if err != nil {
		var pgError *pgconn.PgError
		if errors.As(err, &pgError) && pgError.Code == "23505" {
			err = fail(409, "ID resmi tersebut sudah terhubung pada catatan lain. Tidak ada riwayat yang digabung otomatis.")
		}
		respondError(w, err)
		return
	}
	if err = insertEvent(r, tx, authority, r.PathValue("id"), revision+1, input, identifier); err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 201, mutation{ID: r.PathValue("id"), Revision: revision + 1})
}
