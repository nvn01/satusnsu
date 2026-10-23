package adminops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const jobColumns = `id::text,filename,size_bytes,source_sha256,state,phase,attempt,progress_completed,progress_total,progress_unit,created_at,updated_at,finished_at,error_code,error_message,inspection`

func scanJob(row interface{ Scan(...any) error }) (Job, error) {
	var j Job
	var report []byte
	err := row.Scan(&j.ID, &j.FileName, &j.FileSize, &j.Checksum, &j.Status, &j.Stage, &j.Attempt, &j.ProgressCompleted, &j.ProgressTotal, &j.ProgressUnit, &j.CreatedAt, &j.UpdatedAt, &j.FinishedAt, &j.ErrorCode, &j.ErrorMessage, &report)
	j.Status = strings.ToLower(j.Status)
	if len(report) > 2 && string(report) != "null" {
		var v Report
		if json.Unmarshal(report, &v) == nil {
			j.Report = &v
		}
	}
	return j, err
}
func (h *Handler) getJob(ctx context.Context, id string) (Job, error) {
	j, err := scanJob(h.db.QueryRow(ctx, `SELECT `+jobColumns+` FROM operasi_data_pekerjaan WHERE id=$1::uuid`, id))
	if err != nil {
		return j, err
	}
	var known KnownBatch
	err = h.db.QueryRow(ctx, `SELECT id::text,status::text,diterapkan_pada FROM batch_impor WHERE lower(checksum_berkas)=$1 AND sistem_sumber ILIKE '%sparta%' ORDER BY diterapkan_pada DESC NULLS LAST,id LIMIT 1`, j.Checksum).Scan(&known.ID, &known.Status, &known.AppliedAt)
	if err == nil {
		j.KnownBatch = &known
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return j, err
	}
	return j, nil
}
func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request, _ Actor) {
	p, n := pagination(r)
	items, total, err := h.jobs(r.Context(), p, n)
	if err != nil {
		fail(w, 503, "JOBS_UNAVAILABLE", "Riwayat pembaruan belum tersedia")
		return
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "page": p, "pageSize": n})
}
func (h *Handler) jobs(ctx context.Context, p, n int) ([]Job, int, error) {
	items := []Job{}
	var total int
	err := h.db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_pekerjaan`).Scan(&total)
	if err != nil {
		return items, 0, err
	}
	rows, err := h.db.Query(ctx, `SELECT `+jobColumns+` FROM operasi_data_pekerjaan ORDER BY created_at DESC,id DESC LIMIT $1 OFFSET $2`, n, (p-1)*n)
	if err != nil {
		return items, total, err
	}
	defer rows.Close()
	for rows.Next() {
		j, e := scanJob(rows)
		if e != nil {
			return items, total, e
		}
		items = append(items, j)
	}
	return items, total, rows.Err()
}
func (h *Handler) jobDetail(w http.ResponseWriter, r *http.Request, _ Actor) {
	id := r.PathValue("id")
	if !validID(id) {
		fail(w, 404, "JOB_NOT_FOUND", "Pekerjaan tidak ditemukan")
		return
	}
	j, err := h.getJob(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "JOB_NOT_FOUND", "Pekerjaan tidak ditemukan")
		return
	}
	if err != nil {
		fail(w, 503, "JOBS_UNAVAILABLE", "Pekerjaan belum dapat dibaca")
		return
	}
	events, err := h.readEvents(r.Context(), time.Now().Add(-3650*24*time.Hour), id, "", 1, 100)
	if err != nil {
		fail(w, 503, "EVENTS_UNAVAILABLE", "Riwayat pekerjaan belum dapat dibaca")
		return
	}
	var candidate *Candidate
	current, ce := scanCandidate(h.db.QueryRow(r.Context(), `SELECT `+candidateColumns+` FROM sparta_calon WHERE upload_id=$1::uuid ORDER BY created_at DESC,id DESC LIMIT 1`, id))
	if ce == nil {
		current, ce = h.readCandidate(r.Context(), current.ID)
		if ce == nil {
			candidate = &current
		}
	}
	if ce != nil && !errors.Is(ce, pgx.ErrNoRows) {
		fail(w, 503, "PREVIEW_UNAVAILABLE", "Pratinjau belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"job": j, "events": events, "candidate": candidate})
}
func (h *Handler) cancelJob(w http.ResponseWriter, r *http.Request, a Actor) {
	h.transition(w, r, a, false)
}
func (h *Handler) retryJob(w http.ResponseWriter, r *http.Request, a Actor) {
	h.transition(w, r, a, true)
}
func (h *Handler) transition(w http.ResponseWriter, r *http.Request, a Actor, retry bool) {
	id := r.PathValue("id")
	if !validID(id) {
		fail(w, 404, "JOB_NOT_FOUND", "Pekerjaan tidak ditemukan")
		return
	}
	tx, err := h.db.Begin(r.Context())
	if err != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Riwayat belum tersedia")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Sesi atau akses Admin Data sudah tidak berlaku; tindakan belum dijalankan")
		return
	}
	var state, key string
	err = tx.QueryRow(r.Context(), `SELECT state,storage_key FROM operasi_data_pekerjaan WHERE id=$1::uuid FOR UPDATE`, id).Scan(&state, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "JOB_NOT_FOUND", "Pekerjaan tidak ditemukan")
		return
	}
	if err != nil {
		fail(w, 503, "JOB_UNAVAILABLE", "Pekerjaan belum tersedia")
		return
	}
	kind, message, phase := "admin_data.cancel", "Pembatalan pemeriksaan diminta", "cancel_requested"
	if retry {
		if state != "FAILED" && state != "CANCELLED" {
			fail(w, 409, "RETRY_NOT_ALLOWED", "Hanya pemeriksaan gagal atau dibatalkan yang dapat diulang")
			return
		}
		path, pathErr := h.privatePath(key)
		if pathErr != nil {
			fail(w, 409, "FILE_UNAVAILABLE", "File sumber tidak tersedia; unggah ulang file")
			return
		}
		if _, err = os.Stat(path); err != nil {
			fail(w, 409, "FILE_UNAVAILABLE", "File sumber tidak tersedia; unggah ulang file")
			return
		}
		_, err = tx.Exec(r.Context(), `UPDATE operasi_data_pekerjaan SET state='QUEUED',phase='uploaded',execution_actor_id=$2::uuid,cancel_requested=false,error_code=NULL,error_message=NULL,finished_at=NULL,lease_owner=NULL,lease_until=NULL,progress_completed=0,updated_at=now() WHERE id=$1::uuid`, id, a.ID)
		kind, message, phase = "admin_data.retry", "Pemeriksaan dijadwalkan ulang", "uploaded"
		state = "QUEUED"
	} else {
		if state != "QUEUED" && state != "RUNNING" {
			fail(w, 409, "CANCEL_NOT_ALLOWED", "Pekerjaan sudah selesai atau dibatalkan")
			return
		}
		if state == "QUEUED" {
			state = "CANCELLED"
			phase = "cancelled"
			_, err = tx.Exec(r.Context(), `UPDATE operasi_data_pekerjaan SET state='CANCELLED',phase='cancelled',cancel_requested=true,finished_at=now(),updated_at=now() WHERE id=$1::uuid`, id)
		} else {
			_, err = tx.Exec(r.Context(), `UPDATE operasi_data_pekerjaan SET cancel_requested=true,updated_at=now() WHERE id=$1::uuid`, id)
		}
	}
	if err == nil {
		err = audit(r.Context(), tx, a.ID, kind, id, map[string]string{"state": state})
	}
	if err == nil {
		err = addEvent(r.Context(), tx, id, a.ID, kind, state, phase, message, map[string]any{})
	}
	if err != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Tindakan belum tersimpan; status tidak diubah")
		return
	}
	j, err := h.getJob(r.Context(), id)
	if err != nil {
		fail(w, 503, "JOB_READ_FAILED", "Tindakan tersimpan. Muat ulang riwayat.")
		return
	}
	h.signal()
	respond(w, 200, map[string]any{"job": j})
}
func (h *Handler) Start(ctx context.Context) {
	h.startOnce.Do(func() { h.startReadPool(ctx); h.started.Store(true); go h.worker(ctx); go h.flushTelemetry(ctx) })
}
func (h *Handler) worker(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	owner := newID()
	h.signal()
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.wake:
		case <-ticker.C:
		}
		h.workerBeat.Store(time.Now().Unix())
		if err := h.recoverLeases(ctx); err != nil {
			continue
		}
		for ctx.Err() == nil {
			id, key, err := h.claim(ctx, owner)
			if errors.Is(err, pgx.ErrNoRows) {
				action, ae := h.claimSourceAction(ctx, owner)
				if ae == nil && action != "" {
					h.runSourceAction(ctx, action, owner)
					continue
				}
				candidate, ce := h.claimCandidate(ctx, owner)
				if ce == nil && candidate != "" {
					h.buildCandidate(ctx, candidate, owner)
					continue
				}
				break
			}
			if err != nil {
				break
			}
			h.inspectJob(ctx, id, key, owner)
		}
	}
}
func (h *Handler) recoverLeases(ctx context.Context) error {
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `UPDATE operasi_data_pekerjaan SET state='QUEUED',phase='uploaded',lease_owner=NULL,lease_until=NULL,updated_at=now() WHERE state='RUNNING' AND lease_until<now() RETURNING id::text`)
	if err != nil {
		return err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if err = addEvent(ctx, tx, id, "", "admin_data.recovered", "QUEUED", "uploaded", "Pemeriksaan dilanjutkan setelah lease worker berakhir", map[string]any{}); err != nil {
			return err
		}
		if err = audit(ctx, tx, "", "admin_data.recovered", id, map[string]any{}); err != nil {
			return err
		}
	}
	stale, e := tx.Query(ctx, `UPDATE sparta_calon SET state='QUEUED',phase='extracting',lease_owner=NULL,lease_until=NULL,updated_at=now() WHERE state='RUNNING' AND lease_until<now() RETURNING id::text,upload_id::text`)
	if e != nil {
		return e
	}
	type recovered struct{ id, upload string }
	resumed := []recovered{}
	for stale.Next() {
		var v recovered
		if e = stale.Scan(&v.id, &v.upload); e != nil {
			stale.Close()
			return e
		}
		resumed = append(resumed, v)
	}
	stale.Close()
	if e = stale.Err(); e != nil {
		return e
	}
	for _, v := range resumed {
		if e = addEvent(ctx, tx, v.upload, "", "admin_data.preview_recovered", "QUEUED", "extracting", "Pratinjau dilanjutkan setelah lease worker berakhir", map[string]string{"candidateId": v.id}); e != nil {
			return e
		}
		if e = audit(ctx, tx, "", "admin_data.preview_recovered", v.upload, map[string]string{"candidateId": v.id}); e != nil {
			return e
		}
	}
	actionRows, e := tx.Query(ctx, `UPDATE sparta_tindakan SET state='QUEUED',phase='waiting',lease_owner=NULL,lease_until=NULL,updated_at=now() WHERE state='RUNNING' AND lease_until<now() RETURNING id::text`)
	if e != nil {
		return e
	}
	actions := []string{}
	for actionRows.Next() {
		var id string
		if e = actionRows.Scan(&id); e != nil {
			actionRows.Close()
			return e
		}
		actions = append(actions, id)
	}
	actionRows.Close()
	if e = actionRows.Err(); e != nil {
		return e
	}
	for _, id := range actions {
		if e = audit(ctx, tx, "", "admin_data.source_action_recovered", id, map[string]string{"state": "QUEUED"}); e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
func (h *Handler) claim(ctx context.Context, owner string) (string, string, error) {
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	var id, key, creator string
	var locked bool
	if err = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(42190622)`).Scan(&locked); err != nil || !locked {
		return "", "", pgx.ErrNoRows
	}
	var active bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM operasi_data_pekerjaan WHERE state='RUNNING' AND lease_until>now()) OR EXISTS(SELECT 1 FROM sparta_calon WHERE state='RUNNING' AND lease_until>now()) OR EXISTS(SELECT 1 FROM sparta_tindakan WHERE state='RUNNING' AND lease_until>now())`).Scan(&active); err != nil {
		return "", "", err
	}
	if active {
		return "", "", pgx.ErrNoRows
	}
	err = tx.QueryRow(ctx, `WITH candidate AS (SELECT id FROM operasi_data_pekerjaan WHERE state='QUEUED' ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1)
UPDATE operasi_data_pekerjaan j SET state='RUNNING',phase='inspecting',attempt=attempt+1,started_at=now(),heartbeat_at=now(),lease_owner=$1,lease_until=now()+interval '60 seconds',updated_at=now() FROM candidate c WHERE j.id=c.id RETURNING j.id::text,j.storage_key,COALESCE(j.execution_actor_id::text,'')`, owner).Scan(&id, &key, &creator)
	if err != nil {
		return "", "", err
	}
	if workerGrant(ctx, tx, creator) != nil {
		_, err = tx.Exec(ctx, `UPDATE operasi_data_pekerjaan SET state='FAILED',phase='failed',error_code='ACCESS_REVOKED',error_message='Akses pengunggah sudah tidak berlaku; pemeriksaan tidak dijalankan',lease_owner=NULL,lease_until=NULL,finished_at=now(),updated_at=now() WHERE id=$1::uuid`, id)
		if err == nil {
			err = addEvent(ctx, tx, id, "", "admin_data.finished", "FAILED", "failed", "Akses pengunggah sudah tidak berlaku; pemeriksaan tidak dijalankan", map[string]string{"code": "ACCESS_REVOKED"})
		}
		if err == nil {
			err = audit(ctx, tx, "", "admin_data.access_revoked", id, map[string]string{"state": "FAILED"})
		}
		if err != nil {
			return "", "", err
		}
		if err = tx.Commit(ctx); err != nil {
			return "", "", err
		}
		return "", "", pgx.ErrNoRows
	}
	if err = addEvent(ctx, tx, id, "", "admin_data.started", "RUNNING", "inspecting", "Pemeriksaan statis dimulai", map[string]any{}); err != nil {
		return "", "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", "", err
	}
	return id, key, nil
}
func (h *Handler) inspectJob(parent context.Context, id, key, owner string) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	var cancelled bool
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				var requestCancel bool
				err := h.db.QueryRow(ctx, `UPDATE operasi_data_pekerjaan SET heartbeat_at=now(),lease_until=now()+interval '60 seconds' WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2 RETURNING cancel_requested`, id, owner).Scan(&requestCancel)
				if err != nil || requestCancel {
					cancel()
					return
				}
				h.workerBeat.Store(time.Now().Unix())
			}
		}
	}()
	path, pathErr := h.privatePath(key)
	var result Inspection
	err := pathErr
	if err == nil {
		var file *os.File
		file, err = os.Open(path)
		if err == nil {
			last := time.Time{}
			result, err = InspectSQL(ctx, file, func(read int64) {
				if time.Since(last) > time.Second {
					last = time.Now()
					_, _ = h.db.Exec(ctx, `UPDATE operasi_data_pekerjaan SET progress_completed=LEAST($2,size_bytes),updated_at=now() WHERE id=$1::uuid AND lease_owner=$3 AND state='RUNNING'`, id, read, owner)
				}
			})
			_ = file.Close()
		}
	}
	// A shutdown leaves a lease to recover; it must not turn a good upload into
	// a terminal failure just because the API process was stopped.
	if parent.Err() != nil {
		return
	}
	finishCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	if h.db.QueryRow(finishCtx, `SELECT cancel_requested FROM operasi_data_pekerjaan WHERE id=$1::uuid`, id).Scan(&cancelled) != nil {
		return
	}
	state, phase, code, message := "INSPECTED", "complete", "", "Pemeriksaan statis selesai; data aplikasi belum diubah"
	if cancelled {
		state, phase, code, message = "CANCELLED", "cancelled", "INSPECTION_CANCELLED", "Pemeriksaan dibatalkan; data aplikasi tidak berubah"
	} else if err != nil {
		state, phase, code, message = "FAILED", "failed", "INSPECTION_FAILED", "Format file belum dapat diperiksa. Gunakan backup MariaDB/HeidiSQL yang didukung."
		if errors.Is(err, os.ErrNotExist) {
			code, message = "FILE_UNAVAILABLE", "File sumber tidak tersedia pada penyimpanan worker"
		}
		if errors.Is(err, context.DeadlineExceeded) {
			code, message = "INSPECTION_TIMEOUT", "Pemeriksaan mencapai batas waktu. Data aplikasi tidak berubah."
		}
	}
	report := Report{Format: result.Format, Classification: result.Coverage, Tables: result.TableCount, DataTables: result.DataTableCount, InsertStatements: result.InsertStatements, SchemaOnly: result.SchemaOnly, Warnings: result.Warnings, Findings: result.Tables}
	if report.Warnings == nil {
		report.Warnings = []string{}
	}
	if report.Findings == nil {
		report.Findings = []InspectedTable{}
	}
	b, marshalErr := json.Marshal(report)
	if marshalErr != nil || len(b) > 262144 {
		state, phase, code, message = "FAILED", "failed", "INSPECTION_LIMIT", "Hasil pemeriksaan melebihi batas yang didukung"
		b = []byte(`{}`)
	}
	tx, txErr := h.db.Begin(finishCtx)
	if txErr != nil {
		return
	}
	defer tx.Rollback(finishCtx)
	var currentCancel bool
	txErr = tx.QueryRow(finishCtx, `SELECT cancel_requested FROM operasi_data_pekerjaan WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2 FOR UPDATE`, id, owner).Scan(&currentCancel)
	if txErr != nil {
		return
	}
	if currentCancel {
		state, phase, code, message = "CANCELLED", "cancelled", "INSPECTION_CANCELLED", "Pemeriksaan dibatalkan; data aplikasi tidak berubah"
	}
	_, txErr = tx.Exec(finishCtx, `UPDATE operasi_data_pekerjaan SET state=$2::varchar,phase=$3::varchar,inspection=$4::jsonb,error_code=NULLIF($5,''),error_message=NULLIF($6,''),progress_completed=CASE WHEN $2::varchar='INSPECTED' THEN size_bytes ELSE progress_completed END,lease_owner=NULL,lease_until=NULL,finished_at=now(),updated_at=now() WHERE id=$1::uuid`, id, state, phase, b, code, func() string {
		if code == "" {
			return ""
		}
		return message
	}())
	if txErr == nil {
		txErr = addEvent(finishCtx, tx, id, "", "admin_data.finished", state, phase, message, map[string]any{"code": code, "tableCount": report.Tables})
	}
	if txErr == nil {
		txErr = audit(finishCtx, tx, "", "admin_data.finished", id, map[string]string{"state": state, "code": code})
	}
	if txErr == nil {
		_ = tx.Commit(finishCtx)
	}
}
