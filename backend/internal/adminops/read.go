package adminops

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

func (h *Handler) checks(ctx context.Context) []Check {
	now := time.Now().UTC()
	items := []Check{{Key: "api", Label: "API", Status: "ok", Message: "Permintaan Admin Data berhasil dilayani", CheckedAt: now}}
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	dbStatus, dbMessage := "ok", "Koneksi database berhasil diperiksa"
	if h.db.Ping(pctx) != nil {
		dbStatus, dbMessage = "unavailable", "Koneksi database belum tersedia"
	}
	items = append(items, Check{Key: "database", Label: "Database", Status: dbStatus, Message: dbMessage, CheckedAt: now})
	workerStatus, workerMessage := "unknown", "Worker belum dimulai pada proses ini"
	if h.started.Load() {
		workerStatus, workerMessage = "ok", "Worker pemeriksaan aktif"
		if time.Now().Unix()-h.workerBeat.Load() > 15 {
			workerStatus, workerMessage = "warning", "Heartbeat worker belum diperbarui"
		}
	}
	items = append(items, Check{Key: "worker", Label: "Worker", Status: workerStatus, Message: workerMessage, CheckedAt: now})
	storageStatus, storageMessage := "unknown", "Penyimpanan belum digunakan"
	if info, err := os.Stat(h.cfg.StorageDir); err == nil && info.IsDir() {
		storageStatus, storageMessage = "ok", "Penyimpanan privat tersedia"
	} else if !os.IsNotExist(err) {
		storageStatus, storageMessage = "unavailable", "Penyimpanan privat belum dapat dibaca"
	}
	items = append(items, Check{Key: "storage", Label: "Penyimpanan", Status: storageStatus, Message: storageMessage, CheckedAt: now})
	return items
}
func (h *Handler) activeSource(ctx context.Context) any {
	var filename, checksum string
	var applied, source *time.Time
	err := h.db.QueryRow(ctx, `SELECT COALESCE(nama_berkas_asli,''),COALESCE(checksum_berkas,''),diterapkan_pada,tanggal_data_sumber FROM batch_impor WHERE id=admin_sparta_active_batch()`).Scan(&filename, &checksum, &applied, &source)
	if err != nil {
		return nil
	}
	return map[string]any{"fileName": filename, "checksum": checksum, "appliedAt": applied, "sourceAsOf": source, "known": true}
}
func (h *Handler) overview(w http.ResponseWriter, r *http.Request, _ Actor) {
	checks := h.checks(r.Context())
	jobs, _, err := h.jobs(r.Context(), 1, 5)
	if err != nil {
		fail(w, 503, "OPERATIONS_UNAVAILABLE", "Penyimpanan operasi belum tersedia")
		return
	}
	issues, _, err := h.readIssues(r.Context(), rangeSince(r), "", 1, 5)
	if err != nil {
		fail(w, 503, "ISSUES_UNAVAILABLE", "Daftar masalah belum tersedia")
		return
	}
	telemetry, err := h.readTelemetry(r.Context(), rangeSince(r))
	if err != nil {
		telemetry = map[string]any{"startedAt": nil, "complete": false, "dropped": h.dropped.Load(), "requests": nil, "errors": nil, "series": []any{}, "message": "Telemetry belum dapat dibaca"}
	}
	respond(w, 200, map[string]any{"checks": checks, "activeSource": h.activeSource(r.Context()), "recentJobs": jobs, "issues": issues, "telemetry": telemetry, "usage": h.usage(r.Context(), rangeSince(r)), "mode": "source_operations"})
}
func (h *Handler) system(w http.ResponseWriter, r *http.Request, actor Actor) {
	capabilities := []map[string]string{
		{"key": "inspect", "label": "Pemeriksaan backup SQL", "status": "ok", "message": "Hanya membaca struktur dan penanda data; tidak mengeksekusi SQL"},
		{"key": "activation", "label": "Penerapan data SPARTA", "status": "ok", "message": "Pratinjau, validasi, hak khusus dan pemeriksaan hasil dalam satu transaksi"},
		{"key": "recovery", "label": "Pemulihan versi sumber", "status": "ok", "message": "Versi sebelumnya dapat dipulihkan jika relasi lokal tetap cocok; bukan restore seluruh database"},
		{"key": "backup", "label": "Verifikasi backup aplikasi", "status": "unknown", "message": "Belum ada sumber receipt backup terhubung"},
		{"key": "host_capacity", "label": "Kapasitas host Oracle", "status": "unknown", "message": "Belum ada collector host. Angka kapasitas container tidak dianggap kapasitas host."},
	}
	version := os.Getenv("APP_VERSION")
	if version == "" {
		version = "belum tersedia"
	}
	settings, e := h.settings(r.Context(), h.db)
	if e != nil {
		fail(w, 503, "SETTINGS_UNAVAILABLE", "Batas operasi belum tersedia")
		return
	}
	var host any
	receipt, hostErr := h.hostReceipt()
	if hostErr == nil {
		host = receipt
		capabilities[4]["status"] = "ok"
		capabilities[4]["message"] = "Receipt host mutakhir; kapasitas diverifikasi lagi sebelum pekerjaan berat"
		if len(receipt.Backup) > 0 && string(receipt.Backup) != "null" {
			capabilities[3]["status"] = "info"
			capabilities[3]["message"] = "Receipt tersedia; periksa status dan waktu verifikasi backup"
		}
	}
	files, bytes, storageErr := h.storageUsage()
	var usage any
	if storageErr == nil {
		usage = map[string]any{"files": files, "bytes": bytes}
	}
	respond(w, 200, map[string]any{"checks": h.checks(r.Context()), "capabilities": capabilities, "limits": settings, "serverUploadCeiling": h.cfg.MaxUploadBytes, "storageUsage": usage, "host": host, "hostObservationAvailable": hostErr == nil, "permissions": h.permissions(r.Context(), actor.ID), "version": version, "mode": "source_operations"})
}
func eventQuery(q string) string {
	q = strings.TrimSpace(q)
	if len(q) > 128 {
		q = q[:128]
	}
	return q
}
func (h *Handler) readEvents(ctx context.Context, since time.Time, jobID, q string, p, n int) ([]Event, error) {
	items := []Event{}
	rows, err := h.db.Query(ctx, `SELECT id::text,job_id::text,event_type,COALESCE(state,''),COALESCE(phase,''),message,occurred_at,metadata FROM operasi_data_peristiwa WHERE occurred_at>=$1 AND ($2='' OR job_id::text=$2) AND ($3='' OR event_type ILIKE '%'||$3||'%' OR job_id::text=$3 OR metadata->>'requestId'=$3 OR metadata->>'code'=$3 OR metadata->>'actionId'=$3 OR metadata->>'candidateId'=$3 OR job_id IN(SELECT id FROM operasi_data_pekerjaan WHERE filename ILIKE '%'||$3||'%')) ORDER BY occurred_at DESC,id DESC LIMIT $4 OFFSET $5`, since, jobID, q, n, (p-1)*n)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var e Event
		if err = rows.Scan(&e.ID, &e.JobID, &e.EventType, &e.Status, &e.Stage, &e.Message, &e.OccurredAt, &e.Metadata); err != nil {
			return items, err
		}
		e.Status = strings.ToLower(e.Status)
		if len(e.Metadata) == 0 {
			e.Metadata = json.RawMessage(`{}`)
		}
		items = append(items, e)
	}
	return items, rows.Err()
}
func (h *Handler) events(w http.ResponseWriter, r *http.Request, _ Actor) {
	p, n := pagination(r)
	q := eventQuery(r.URL.Query().Get("q"))
	since := rangeSince(r)
	items, err := h.readEvents(r.Context(), since, "", q, p, n)
	if err != nil {
		fail(w, 503, "EVENTS_UNAVAILABLE", "Log operasi belum tersedia")
		return
	}
	var total int
	err = h.db.QueryRow(r.Context(), `SELECT count(*) FROM operasi_data_peristiwa WHERE occurred_at>=$1 AND ($2='' OR event_type ILIKE '%'||$2||'%' OR job_id::text=$2 OR metadata->>'requestId'=$2 OR metadata->>'code'=$2 OR metadata->>'actionId'=$2 OR metadata->>'candidateId'=$2 OR job_id IN(SELECT id FROM operasi_data_pekerjaan WHERE filename ILIKE '%'||$2||'%'))`, since, q).Scan(&total)
	if err != nil {
		fail(w, 503, "EVENTS_UNAVAILABLE", "Log operasi belum tersedia")
		return
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "page": p, "pageSize": n})
}

type Issue struct {
	Fingerprint string    `json:"fingerprint"`
	Revision    int       `json:"revision"`
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Feature     string    `json:"feature"`
	Count       int64     `json:"count"`
	LastAt      time.Time `json:"lastAt"`
	Status      string    `json:"status"`
	Code        string    `json:"code"`
	RequestID   *string   `json:"requestId"`
	JobID       *string   `json:"jobId"`
}

func (h *Handler) readIssues(ctx context.Context, since time.Time, q string, p, n int) ([]Issue, int, error) {
	return h.groupedIssues(ctx, since, q, "", p, n)
}
func (h *Handler) issues(w http.ResponseWriter, r *http.Request, _ Actor) {
	p, n := pagination(r)
	status := r.URL.Query().Get("status")
	if status != "" && !validIssueStatus(status) {
		fail(w, 400, "INVALID_STATUS", "Status penanganan tidak valid")
		return
	}
	items, total, err := h.groupedIssues(r.Context(), rangeSince(r), eventQuery(r.URL.Query().Get("q")), status, p, n)
	if err != nil {
		fail(w, 503, "ISSUES_UNAVAILABLE", "Masalah belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "page": p, "pageSize": n})
}
