package adminops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const failurePredicate = `(event_type IN('request.error','frontend.error') OR(event_type IN('admin_data.finished','admin_data.preview_finished','admin_data.source_action_failed') AND state='FAILED'))`
const issueFingerprintSQL = `md5(event_type||'|'||COALESCE(metadata->>'route','Pembaruan Data')||'|'||COALESCE(metadata->>'code','INSPECTION_FAILED'))`
const issueStatusSQL = `CASE WHEN s.status='resolved' AND EXISTS(SELECT 1 FROM operasi_data_peristiwa newer WHERE newer.id>s.last_seen_event AND ` + failurePredicate + ` AND ` + issueFingerprintSQL + `=l.fingerprint) THEN 'new' ELSE COALESCE(s.status,'new') END`

func validFingerprint(v string) bool {
	if len(v) != 32 {
		return false
	}
	for _, c := range v {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func validIssueStatus(v string) bool {
	return containsWord(v, []string{"new", "in_progress", "waiting_source", "waiting_developer", "resolved"}) && strings.ToLower(v) == v
}
func (h *Handler) groupedIssues(ctx context.Context, since time.Time, q, status string, p, n int) ([]Issue, int, error) {
	items := []Issue{}
	var total int
	cte := `WITH filtered AS(SELECT id,job_id,event_type,message,occurred_at,metadata,` + issueFingerprintSQL + ` fingerprint FROM operasi_data_peristiwa WHERE occurred_at>=$1 AND ` + failurePredicate + ` AND($2='' OR metadata->>'code'=$2 OR metadata->>'requestId'=$2 OR job_id::text=$2 OR metadata->>'actionId'=$2 OR metadata->>'candidateId'=$2 OR job_id IN(SELECT id FROM operasi_data_pekerjaan WHERE filename ILIKE '%'||$2||'%') OR metadata->>'route' ILIKE '%'||$2||'%')), grouped AS(SELECT fingerprint,count(*) count FROM filtered GROUP BY fingerprint), latest AS(SELECT DISTINCT ON(fingerprint) * FROM filtered ORDER BY fingerprint,id DESC), resolved AS(SELECT l.*,g.count,COALESCE(s.revision,0) revision,` + issueStatusSQL + ` handling_status FROM latest l JOIN grouped g USING(fingerprint) LEFT JOIN operasi_masalah s USING(fingerprint)) `
	e := h.db.QueryRow(ctx, cte+`SELECT count(*) FROM resolved WHERE ($3='' OR handling_status=$3)`, since, q, status).Scan(&total)
	if e != nil {
		return items, 0, e
	}
	rows, e := h.db.Query(ctx, cte+`SELECT id::text,message,COALESCE(metadata->>'route','Pembaruan Data'),count,occurred_at,COALESCE(metadata->>'code','INSPECTION_FAILED'),metadata->>'requestId',job_id::text,fingerprint,revision,handling_status FROM resolved WHERE ($3='' OR handling_status=$3) ORDER BY occurred_at DESC,id DESC LIMIT $4 OFFSET $5`, since, q, status, n, (p-1)*n)
	if e != nil {
		return items, total, e
	}
	defer rows.Close()
	for rows.Next() {
		var v Issue
		if e = rows.Scan(&v.ID, &v.Title, &v.Feature, &v.Count, &v.LastAt, &v.Code, &v.RequestID, &v.JobID, &v.Fingerprint, &v.Revision, &v.Status); e != nil {
			return items, total, e
		}
		items = append(items, v)
	}
	return items, total, rows.Err()
}
func (h *Handler) issueStatus(w http.ResponseWriter, r *http.Request, a Actor) {
	fingerprint := r.PathValue("fingerprint")
	if !validFingerprint(fingerprint) {
		fail(w, 404, "ISSUE_NOT_FOUND", "Masalah tidak ditemukan")
		return
	}
	var in struct {
		RequestID     string `json:"requestId"`
		Revision      int    `json:"revision"`
		LastSeenEvent string `json:"lastSeenEvent"`
		Status        string `json:"status"`
		Note          string `json:"note"`
		Verification  string `json:"verification"`
	}
	if !decodeAction(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	in.Verification = strings.TrimSpace(in.Verification)
	seen, e := strconv.ParseInt(in.LastSeenEvent, 10, 64)
	if !validID(in.RequestID) || !validIssueStatus(in.Status) || len(in.Note) < 8 || len(in.Note) > 2000 || len(in.Verification) > 2000 || in.Revision < 0 || e != nil || seen <= 0 || (in.Status == "resolved" && len(in.Verification) < 10) {
		fail(w, 400, "INVALID_ISSUE_STATUS", "Isi status, catatan dan bukti pemeriksaan sebelum menyimpan penyelesaian.")
		return
	}
	raw, _ := json.Marshal(in)
	digest := sha256.Sum256(raw)
	hash := hex.EncodeToString(digest[:])
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Penanganan belum dapat dicatat")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Akses Admin Data sudah tidak berlaku")
		return
	}
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,20261023))`, fingerprint); e != nil {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Penanganan belum tersedia")
		return
	}
	var previousHash, previousActor string
	e = tx.QueryRow(r.Context(), `SELECT request_hash,COALESCE(actor_id::text,'') FROM operasi_masalah_riwayat WHERE request_id=$1::uuid`, in.RequestID).Scan(&previousHash, &previousActor)
	if e == nil {
		if previousHash != hash || previousActor != a.ID {
			fail(w, 409, "IDEMPOTENCY_CONFLICT", "Referensi tindakan sudah digunakan")
			return
		}
		respond(w, 200, map[string]bool{"saved": true})
		return
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Penanganan belum tersedia")
		return
	}
	var latest *int64
	e = tx.QueryRow(r.Context(), `SELECT max(id) FROM operasi_data_peristiwa WHERE `+failurePredicate+` AND `+issueFingerprintSQL+`=$1`, fingerprint).Scan(&latest)
	if e != nil || latest == nil {
		fail(w, 404, "ISSUE_NOT_FOUND", "Bukti masalah tidak lagi tersedia dalam retensi log")
		return
	}
	if seen != *latest {
		fail(w, 409, "ISSUE_CHANGED", "Ada kejadian baru. Muat ulang bukti sebelum menyelesaikan masalah.")
		return
	}
	var revision int
	e = tx.QueryRow(r.Context(), `SELECT revision FROM operasi_masalah WHERE fingerprint=$1 FOR UPDATE`, fingerprint).Scan(&revision)
	if errors.Is(e, pgx.ErrNoRows) {
		revision = 0
	} else if e != nil {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Penanganan belum tersedia")
		return
	}
	if revision != in.Revision {
		fail(w, 409, "ISSUE_CHANGED", "Penanganan sudah diperbarui oleh admin lain. Muat ulang rincian.")
		return
	}
	_, e = tx.Exec(r.Context(), `INSERT INTO operasi_masalah(fingerprint,status,revision,last_seen_event,note,verification,actor_id) VALUES($1,$2,$3,$4,$5,$6,$7::uuid) ON CONFLICT(fingerprint) DO UPDATE SET status=EXCLUDED.status,revision=EXCLUDED.revision,last_seen_event=EXCLUDED.last_seen_event,note=EXCLUDED.note,verification=EXCLUDED.verification,actor_id=EXCLUDED.actor_id,updated_at=now()`, fingerprint, in.Status, revision+1, seen, in.Note, in.Verification, a.ID)
	if e == nil {
		_, e = tx.Exec(r.Context(), `INSERT INTO operasi_masalah_riwayat(request_id,fingerprint,request_hash,revision,status,note,verification,last_seen_event,actor_id) VALUES($1::uuid,$2,$3,$4,$5,$6,$7,$8,$9::uuid)`, in.RequestID, fingerprint, hash, revision+1, in.Status, in.Note, in.Verification, seen, a.ID)
	}
	if e == nil {
		e = audit(r.Context(), tx, a.ID, "admin_data.issue_status", fingerprint, map[string]any{"status": in.Status, "revision": revision + 1, "verificationType": "operator_reported", "seenThrough": seen})
	}
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Penanganan belum dapat dipastikan tersimpan. Muat ulang rincian.")
		return
	}
	respond(w, 200, map[string]bool{"saved": true})
}
func (h *Handler) issueDetail(w http.ResponseWriter, r *http.Request, _ Actor) {
	fingerprint := r.PathValue("fingerprint")
	if !validFingerprint(fingerprint) {
		fail(w, 404, "ISSUE_NOT_FOUND", "Masalah tidak ditemukan")
		return
	}
	type Handling struct {
		Revision     int       `json:"revision"`
		Status       string    `json:"status"`
		Note         string    `json:"note"`
		Verification string    `json:"verification"`
		LastSeen     string    `json:"lastSeenEvent"`
		At           time.Time `json:"updatedAt"`
	}
	handling := Handling{Status: "new"}
	e := h.db.QueryRow(r.Context(), `SELECT revision,status,note,verification,last_seen_event::text,updated_at FROM operasi_masalah WHERE fingerprint=$1`, fingerprint).Scan(&handling.Revision, &handling.Status, &handling.Note, &handling.Verification, &handling.LastSeen, &handling.At)
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Penanganan belum dapat dibaca")
		return
	}
	events := []Event{}
	rows, e := h.db.Query(r.Context(), `SELECT id::text,job_id::text,event_type,COALESCE(state,''),COALESCE(phase,''),message,occurred_at,metadata FROM operasi_data_peristiwa WHERE `+failurePredicate+` AND `+issueFingerprintSQL+`=$1 ORDER BY id DESC LIMIT 30`, fingerprint)
	if e != nil {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Bukti belum tersedia")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var v Event
		if e = rows.Scan(&v.ID, &v.JobID, &v.EventType, &v.Status, &v.Stage, &v.Message, &v.OccurredAt, &v.Metadata); e != nil {
			fail(w, 503, "ISSUE_UNAVAILABLE", "Bukti belum dapat dibaca")
			return
		}
		v.Metadata = safeDiagnosticMetadata(v.Metadata)
		events = append(events, v)
	}
	if rows.Err() != nil {
		fail(w, 503, "ISSUE_UNAVAILABLE", "Bukti belum dapat dibaca")
		return
	}
	if len(events) > 0 && handling.Status == "resolved" && handling.LastSeen != events[0].ID {
		handling.Status = "new"
	}
	type History struct {
		Revision     int       `json:"revision"`
		Status       string    `json:"status"`
		Note         string    `json:"note"`
		Verification string    `json:"verification"`
		At           time.Time `json:"at"`
	}
	history := []History{}
	rows.Close()
	rows, e = h.db.Query(r.Context(), `SELECT revision,status,note,verification,created_at FROM operasi_masalah_riwayat WHERE fingerprint=$1 ORDER BY revision DESC LIMIT 50`, fingerprint)
	if e != nil {
		fail(w, 503, "ISSUE_HISTORY_UNAVAILABLE", "Riwayat penanganan belum tersedia")
		return
	}
	for rows.Next() {
		var item History
		if e = rows.Scan(&item.Revision, &item.Status, &item.Note, &item.Verification, &item.At); e != nil {
			break
		}
		history = append(history, item)
	}
	rows.Close()
	if e != nil || rows.Err() != nil {
		fail(w, 503, "ISSUE_HISTORY_UNAVAILABLE", "Riwayat penanganan belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"handling": handling, "events": events, "history": history, "verificationType": "operator_reported"})
}

var diagnosticCode = regexp.MustCompile(`^[A-Z0-9_]{1,64}$`)
var diagnosticVersion = regexp.MustCompile(`^[A-Za-z0-9._-]{1,96}$`)

func safeDiagnosticMetadata(raw json.RawMessage) json.RawMessage {
	var data map[string]any
	_ = json.Unmarshal(raw, &data)
	filtered := map[string]any{}
	for k, v := range data {
		switch k {
		case "requestId", "candidateId", "publicationId", "actionId":
			if value, ok := v.(string); ok && validID(value) {
				filtered[k] = value
			}
		case "code", "state":
			if value, ok := v.(string); ok && diagnosticCode.MatchString(value) {
				filtered[k] = value
			}
		case "route":
			if value, ok := v.(string); ok && normalizedRoute(value) == value {
				filtered[k] = value
			}
		case "method":
			if value, ok := v.(string); ok && normalizedMethod(value) == value {
				filtered[k] = value
			}
		case "version":
			if value, ok := v.(string); ok && diagnosticVersion.MatchString(value) {
				filtered[k] = value
			}
		case "status", "tableCount", "blockingRules", "rows", "revision":
			if value, ok := v.(float64); ok && value >= 0 && value <= 1e9 && value == float64(int64(value)) {
				filtered[k] = value
			}
		}
	}
	out, _ := json.Marshal(filtered)
	return out
}
func (h *Handler) publicationReceipt(w http.ResponseWriter, r *http.Request, a Actor) {
	id := r.PathValue("publication")
	if !validID(id) {
		fail(w, 404, "RECEIPT_NOT_FOUND", "Receipt tidak ditemukan")
		return
	}
	var manifest json.RawMessage
	var action, checksum, filename, at string
	var revision int64
	e := h.db.QueryRow(r.Context(), `SELECT p.manifest,p.action,b.checksum_berkas,COALESCE(b.nama_berkas_asli,''),p.created_at::text,p.revision FROM sparta_publikasi p JOIN batch_impor b ON b.id=p.batch_id WHERE p.id=$1::uuid`, id).Scan(&manifest, &action, &checksum, &filename, &at, &revision)
	if e != nil {
		fail(w, 404, "RECEIPT_NOT_FOUND", "Receipt belum tersedia")
		return
	}
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Receipt belum dapat diunduh")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Akses sudah tidak berlaku")
		return
	}
	e = audit(r.Context(), tx, a.ID, "admin_data.receipt_download", id, map[string]any{"publicationId": id})
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Unduhan belum dapat dicatat")
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="sparta-receipt-`+id+`.json"`)
	respond(w, 200, map[string]any{"schema": "satusnsu-source-receipt-v1", "publicationId": id, "action": action, "revision": revision, "fileName": filename, "sha256": checksum, "appliedAt": at, "manifest": manifest, "containsSourceValues": false})
}
func (h *Handler) diagnosticBundle(w http.ResponseWriter, r *http.Request, a Actor) {
	ref := r.URL.Query().Get("reference")
	if !(validID(ref) || validFingerprint(ref)) {
		fail(w, 400, "INVALID_REFERENCE", "Pilih ID pekerjaan, request, tindakan atau kelompok masalah")
		return
	}
	events := []Event{}
	rows, e := h.db.Query(r.Context(), `SELECT id::text,job_id::text,event_type,COALESCE(state,''),COALESCE(phase,''),message,occurred_at,metadata FROM operasi_data_peristiwa WHERE job_id::text=$1 OR metadata->>'requestId'=$1 OR metadata->>'actionId'=$1 OR metadata->>'candidateId'=$1 OR (`+failurePredicate+` AND `+issueFingerprintSQL+`=$1) ORDER BY id DESC LIMIT 100`, ref)
	if e != nil {
		fail(w, 503, "DIAGNOSIS_UNAVAILABLE", "Diagnosis belum tersedia")
		return
	}
	for rows.Next() {
		var event Event
		if e = rows.Scan(&event.ID, &event.JobID, &event.EventType, &event.Status, &event.Stage, &event.Message, &event.OccurredAt, &event.Metadata); e != nil {
			rows.Close()
			fail(w, 503, "DIAGNOSIS_UNAVAILABLE", "Diagnosis belum dapat dibaca")
			return
		}
		event.Metadata = safeDiagnosticMetadata(event.Metadata)
		events = append(events, event)
	}
	rows.Close()
	if rows.Err() != nil {
		fail(w, 503, "DIAGNOSIS_UNAVAILABLE", "Diagnosis belum dapat dibaca")
		return
	}
	if len(events) == 0 {
		fail(w, 404, "DIAGNOSIS_NOT_FOUND", "Belum ada bukti tercatat untuk referensi ini")
		return
	}
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Diagnosis belum dapat diunduh")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Akses sudah tidak berlaku")
		return
	}
	e = audit(r.Context(), tx, a.ID, "admin_data.diagnosis_download", ref, map[string]int{"events": len(events)})
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Unduhan diagnosis belum dapat dicatat")
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="satusnsu-diagnosis-`+ref+`.json"`)
	respond(w, 200, map[string]any{"schema": "satusnsu-diagnosis-v1", "generatedAt": time.Now().UTC(), "reference": ref, "events": events, "checks": h.checks(r.Context()), "coverage": "Kejadian yang masih tercatat, maksimum 100. Isi sumber, credential, form dan pesan pribadi tidak disertakan.", "containsSourceValues": false})
}
