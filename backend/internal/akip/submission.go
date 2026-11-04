package akip

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var workKeyPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9]{0,63}$`)

func (api *API) submit(w http.ResponseWriter, r *http.Request) {
	var in reviewInput
	if e := decode(w, r, &in); e != nil {
		respondError(w, e)
		return
	}
	vid := r.PathValue("id")
	if !uuidPattern.MatchString(vid) || !uuidPattern.MatchString(in.RequestID) || in.Revision < 1 || len(in.Note) > 6000 || strings.ContainsRune(in.Note, 0) || in.Decision != "" {
		respondError(w, fail(400, "Identitas atau catatan pengajuan tidak valid"))
		return
	}
	tx, a, e := api.transaction(r, false, false)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	hash := digest([]any{vid, in})
	old, found, e := replay(r.Context(), tx, in.RequestID, a.ID, "SUBMIT", hash)
	if e != nil {
		respondError(w, e)
		return
	}
	if found {
		respond(w, 200, old)
		return
	}
	var recordID, scope string
	var revision, sequence int
	var data Data
	e = tx.QueryRow(r.Context(), `SELECT r.id::text,r.cakupan,r.revisi,v.urutan,v.data FROM akip_rekaman r JOIN akip_versi_rekaman v ON v.rekaman_id=r.id WHERE v.id=$1::uuid FOR UPDATE OF r`, vid).Scan(&recordID, &scope, &revision, &sequence, &data)
	if errors.Is(e, pgx.ErrNoRows) {
		e = fail(404, "Versi tidak tersedia")
	}
	if e != nil {
		respondError(w, e)
		return
	}
	if !a.allows(scope) {
		respondError(w, fail(403, "Rekaman di luar cakupan akun"))
		return
	}
	if revision != in.Revision || sequence != revision {
		respondError(w, fail(409, "Rekaman berubah. Buka versi terbaru sebelum mengajukan"))
		return
	}
	var decided bool
	e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM akip_review WHERE versi_id=$1::uuid) OR EXISTS(SELECT 1 FROM akip_tindakan WHERE versi_id=$1::uuid AND jenis='SUBMIT') OR EXISTS(SELECT 1 FROM akip_publikasi WHERE versi_id=$1::uuid)`, vid).Scan(&decided)
	if e != nil {
		respondError(w, e)
		return
	}
	if decided {
		respondError(w, fail(409, "Versi sudah diajukan atau ditinjau. Koreksi melalui versi baru"))
		return
	}
	if strings.TrimSpace(data.SourceReference) == "" || data.SourceCutoff == "" || data.SourceCutoff > time.Now().UTC().Add(7*time.Hour).Format("2006-01-02") {
		respondError(w, fail(400, "Lengkapi referensi dan cakupan sumber sebelum mengajukan review"))
		return
	}
	result := map[string]any{"id": recordID, "versionId": vid, "revision": revision, "note": strings.TrimSpace(in.Note), "state": "PENDING", "replayed": false}
	if e = remember(r.Context(), tx, in.RequestID, a.ID, "SUBMIT", hash, recordID, vid, "", result); e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}
