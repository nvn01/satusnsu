package adminops

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type CleanupFile struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Bytes      int64     `json:"bytes"`
	ModifiedAt time.Time `json:"modifiedAt"`
}
type CleanupPlan struct {
	Token            string        `json:"token"`
	SettingsRevision int           `json:"settingsRevision"`
	Files            []CleanupFile `json:"files"`
	Bytes            int64         `json:"bytes"`
	CandidateIDs     []string      `json:"candidateIds"`
	Protected        string        `json:"protected"`
}

func (h *Handler) storageUsage() (int, int64, error) {
	entries, e := os.ReadDir(h.cfg.StorageDir)
	if os.IsNotExist(e) {
		return 0, 0, nil
	}
	if e != nil {
		return 0, 0, e
	}
	var count int
	var bytes int64
	for _, entry := range entries {
		info, e := entry.Info()
		if e != nil {
			return 0, 0, e
		}
		if !info.IsDir() {
			count++
			bytes += info.Size()
		}
	}
	return count, bytes, nil
}
func (h *Handler) cleanupPlan(ctx context.Context, tx pgx.Tx, settings OperationSettings) (CleanupPlan, error) {
	p := CleanupPlan{SettingsRevision: settings.Revision, Files: []CleanupFile{}, CandidateIDs: []string{}, Protected: "Audit, bukti, data bisnis, versi yang dipublikasikan dan pekerjaan aktif tidak dibersihkan."}
	entries, e := os.ReadDir(h.cfg.StorageDir)
	if e != nil && !os.IsNotExist(e) {
		return p, e
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") || !validID(strings.TrimSuffix(name, ".sql")) {
			continue
		}
		info, e := entry.Info()
		if e != nil {
			return p, e
		}
		if time.Since(info.ModTime()) <= time.Duration(settings.RetentionDays)*24*time.Hour {
			continue
		}
		var id string
		e = tx.QueryRow(ctx, `SELECT j.id::text FROM operasi_data_pekerjaan j WHERE storage_key=$1 AND state NOT IN('QUEUED','RUNNING') AND NOT EXISTS(SELECT 1 FROM sparta_calon c WHERE j.id IN(c.upload_id,c.v1_upload_id) AND c.state IN('QUEUED','RUNNING')) AND NOT EXISTS(SELECT 1 FROM sparta_tindakan a JOIN sparta_calon c ON c.id=a.candidate_id WHERE c.upload_id=j.id AND a.state IN('QUEUED','RUNNING')) AND NOT EXISTS(SELECT 1 FROM batch_impor b WHERE b.id=admin_sparta_active_batch() AND lower(b.checksum_berkas)=j.source_sha256) FOR UPDATE OF j`, name).Scan(&id)
		if e == pgx.ErrNoRows {
			continue
		}
		if e != nil {
			return p, e
		}
		p.Files = append(p.Files, CleanupFile{ID: id, Name: name, Bytes: info.Size(), ModifiedAt: info.ModTime().UTC()})
		p.Bytes += info.Size()
	}
	rows, e := tx.Query(ctx, `SELECT c.id::text FROM sparta_calon c WHERE c.state NOT IN('QUEUED','RUNNING') AND c.artifacts_expired_at IS NULL AND c.updated_at<now()-($1*interval '1 day') AND NOT EXISTS(SELECT 1 FROM sparta_publikasi p WHERE p.candidate_id=c.id) AND NOT EXISTS(SELECT 1 FROM sparta_tindakan a WHERE a.candidate_id=c.id AND a.state IN('QUEUED','RUNNING')) ORDER BY c.id FOR UPDATE OF c`, settings.RetentionDays)
	if e != nil {
		return p, e
	}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			break
		}
		p.CandidateIDs = append(p.CandidateIDs, id)
	}
	rows.Close()
	if e != nil {
		return p, e
	}
	if e = rows.Err(); e != nil {
		return p, e
	}
	sort.Slice(p.Files, func(i, j int) bool { return p.Files[i].Name < p.Files[j].Name })
	p.Token = actionHash(p)
	return p, nil
}
func (h *Handler) cleanupPreview(w http.ResponseWriter, r *http.Request, _ Actor) {
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "CLEANUP_UNAVAILABLE", "Pratinjau pembersihan belum tersedia")
		return
	}
	defer tx.Rollback(r.Context())
	settings, e := h.settings(r.Context(), tx)
	if e != nil {
		fail(w, 503, "SETTINGS_UNAVAILABLE", "Pengaturan belum tersedia")
		return
	}
	plan, e := h.cleanupPlan(r.Context(), tx, settings)
	if e != nil {
		fail(w, 503, "CLEANUP_UNAVAILABLE", "Artefak belum dapat diperiksa")
		return
	}
	respond(w, 200, plan)
}
func (h *Handler) cleanupNow(w http.ResponseWriter, r *http.Request, a Actor) {
	var in struct {
		RequestID string `json:"requestId"`
		Token     string `json:"token"`
		Reason    string `json:"reason"`
	}
	if !decodeAction(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if !validID(in.RequestID) || len(in.Token) != 64 || len(in.Reason) < 8 || len(in.Reason) > 1000 {
		fail(w, 400, "INVALID_CLEANUP", "Tinjau artefak dan isi alasan sebelum membersihkan")
		return
	}
	tx, ok := h.configurationTx(w, r, a)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	hash := actionHash(in)
	if result, replay, e := configurationReplay(r.Context(), tx, in.RequestID, "CLEANUP", hash, a.ID); e != nil {
		fail(w, 409, "IDEMPOTENCY_CONFLICT", "Referensi tindakan sudah digunakan")
		return
	} else if replay {
		respond(w, 200, result)
		return
	}
	// Same lock order as automatic cleanup/upload and then publication.
	if _, e := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(42190623); SELECT pg_advisory_xact_lock_shared(42190626)`); e != nil {
		fail(w, 503, "CLEANUP_UNAVAILABLE", "Penyimpanan sedang digunakan")
		return
	}
	settings, e := h.settings(r.Context(), tx)
	if e != nil {
		fail(w, 503, "SETTINGS_UNAVAILABLE", "Pengaturan belum tersedia")
		return
	}
	plan, e := h.cleanupPlan(r.Context(), tx, settings)
	if e != nil {
		fail(w, 503, "CLEANUP_UNAVAILABLE", "Artefak belum dapat diperiksa")
		return
	}
	if plan.Token != in.Token {
		fail(w, 409, "CLEANUP_CHANGED", "Daftar artefak berubah. Tinjau ulang sebelum membersihkan.")
		return
	}
	renamed := []string{}
	committed := false
	defer func() {
		if !committed {
			for _, path := range renamed {
				_ = os.Rename(path+".expired", path)
			}
		}
	}()
	for _, file := range plan.Files {
		path, e := h.privatePath(file.Name)
		if e != nil {
			fail(w, 503, "CLEANUP_FAILED", "Artefak belum dapat dibersihkan")
			return
		}
		if e = os.Rename(path, path+".expired"); e != nil {
			fail(w, 503, "CLEANUP_FAILED", "Pembersihan file terhenti; tindakan belum disimpan")
			return
		}
		renamed = append(renamed, path)
		if e = audit(r.Context(), tx, a.ID, "admin_data.file_expired", file.ID, map[string]any{"retentionDays": settings.RetentionDays, "requestId": in.RequestID}); e != nil {
			fail(w, 503, "AUDIT_UNAVAILABLE", "Pembersihan belum dapat dicatat")
			return
		}
	}
	for _, id := range plan.CandidateIDs {
		if _, e = tx.Exec(r.Context(), `DELETE FROM sparta_baris_calon WHERE candidate_id=$1::uuid`, id); e != nil {
			break
		}
		_, e = tx.Exec(r.Context(), `UPDATE sparta_calon SET artifacts_expired_at=now() WHERE id=$1::uuid`, id)
		if e != nil {
			break
		}
	}
	result := map[string]any{"filesRemoved": len(plan.Files), "bytesReleased": plan.Bytes, "candidateArtifactsRemoved": len(plan.CandidateIDs), "completedAt": time.Now().UTC()}
	if e == nil {
		e = recordConfiguration(r.Context(), tx, in.RequestID, "CLEANUP", hash, a.ID, result)
	}
	if e == nil {
		e = audit(r.Context(), tx, a.ID, "admin_data.cleanup", in.RequestID, map[string]any{"plan": plan, "reason": in.Reason, "result": result})
	}
	if e != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Pembersihan belum dapat dicatat; artefak dipertahankan")
		return
	}
	if e = tx.Commit(r.Context()); e != nil {
		// An uncertain COMMIT must not undo a possibly audited removal. Quarantined
		// files are reconciled by the existing orphan cleanup after its grace period.
		committed = true
		fail(w, 503, "CLEANUP_SAVE_UNCERTAIN", "Hasil belum dapat dipastikan. Periksa kembali dengan referensi tindakan yang sama.")
		return
	}
	committed = true
	var pending int
	for _, path := range renamed {
		if os.Remove(path+".expired") != nil {
			pending++
		}
	}
	result["pendingFileRemoval"] = pending
	respond(w, 200, result)
}

// Explicitly scoped helper for runtime retention. Business/audit tables are
// intentionally absent from this list.
func (h *Handler) pruneTelemetry(ctx context.Context, days int) {
	for _, table := range []string{"operasi_data_telemetri", "operasi_ui_telemetri"} {
		_, _ = h.db.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE bucket_minute<now()-($1*interval '1 day')`, pgx.Identifier{table}.Sanitize()), days)
	}
	_, _ = h.db.Exec(ctx, `DELETE FROM operasi_data_peristiwa WHERE job_id IS NULL AND(event_type LIKE 'request.%' OR event_type LIKE 'frontend.%' OR event_type LIKE 'telemetry.%') AND occurred_at<now()-($1*interval '1 day')`, days)
}
