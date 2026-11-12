package adminops

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"math"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

const runtimeErrorSamplesPerFlush = 20
const runtimeEventLimit = 100000

type requestObservation struct {
	Kind, UIEvent, Code      string
	At                       time.Time
	Method, Route, RequestID string
	Status                   int
	DurationMS               float64
}
type observedWriter struct {
	http.ResponseWriter
	status int
}

func (w *observedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *observedWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *observedWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}
func (w *observedWriter) Flush() {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}
func (w *observedWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(w.ResponseWriter).Hijack()
}
func normalizedRoute(pattern string) string {
	if pattern == "" || len(pattern) > 160 {
		return "unmatched"
	}
	for _, c := range pattern {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune(" /-_.{}", c)) {
			return "unmatched"
		}
	}
	return pattern
}
func normalizedMethod(method string) string {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		return method
	}
	return "OTHER"
}
func (h *Handler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := newID()
		w.Header().Set("X-Request-ID", id)
		recorder := &observedWriter{ResponseWriter: w}
		defer func() {
			if recover() != nil {
				if recorder.status == 0 {
					respond(recorder, 500, map[string]string{"error": "Permintaan gagal. Sampaikan referensi ini kepada admin.", "code": "INTERNAL_ERROR", "requestId": id})
				} else {
					recorder.status = 500
				}
			}
			status := recorder.status
			if status == 0 {
				status = 200
			}
			route := normalizedRoute(r.Pattern)
			if strings.Contains(route, "/healthz") || strings.Contains(route, "/readyz") || strings.Contains(route, "/api/telemetry/frontend") {
				return
			}
			observation := requestObservation{At: start.UTC(), Method: normalizedMethod(r.Method), Route: route, RequestID: id, Status: status, DurationMS: float64(time.Since(start)) / float64(time.Millisecond)}
			select {
			case h.telemetry <- observation:
			default:
				h.dropped.Add(1)
			}
		}()
		next.ServeHTTP(recorder, r)
	})
}

var histogramBounds = []float64{5, 20, 50, 100, 250, 500, 1000, 3000, 10000}
var histogramKeys = []string{"5", "20", "50", "100", "250", "500", "1000", "3000", "10000", "overflow"}

func durationBucket(ms float64) string {
	for i, v := range histogramBounds {
		if ms <= v {
			return histogramKeys[i]
		}
	}
	return "overflow"
}

type telemetryKey struct {
	minute        time.Time
	method, route string
	class         int
}
type telemetryBucket struct {
	requests, errors int64
	duration         float64
	histogram        map[string]int64
}

func (h *Handler) flushTelemetry(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	retentionTicker := time.NewTicker(time.Hour)
	defer retentionTicker.Stop()
	lastDropped := uint64(0)
	for {
		select {
		case <-ctx.Done():
			flushCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			h.flushObservations(flushCtx, &lastDropped)
			cancel()
			return
		case <-ticker.C:
			h.flushObservations(ctx, &lastDropped)
		case <-retentionTicker.C:
			h.cleanup(ctx)
		}
	}
}
func (h *Handler) flushObservations(ctx context.Context, lastDropped *uint64) {
	if !h.collectorReady.Load() && !h.recordCollectorStart(ctx) {
		return
	}
	items := make([]requestObservation, 0, len(h.telemetry))
	for i := 0; i < h.cfg.TelemetryBuffer; i++ {
		select {
		case o := <-h.telemetry:
			items = append(items, o)
		default:
			i = h.cfg.TelemetryBuffer
		}
	}
	if len(items) == 0 && h.dropped.Load() == *lastDropped {
		return
	}
	writeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	tx, err := h.db.Begin(writeCtx)
	if err != nil {
		h.dropped.Add(uint64(len(items)))
		return
	}
	defer tx.Rollback(writeCtx)
	if _, err = tx.Exec(writeCtx, `SELECT pg_advisory_xact_lock(42190624)`); err != nil {
		h.dropped.Add(uint64(len(items)))
		return
	}
	buckets := map[telemetryKey]*telemetryBucket{}
	var recordedErrors int
	var sampledErrors uint64
	for _, o := range items {
		if o.Kind == "frontend" {
			_, err = tx.Exec(writeCtx, `INSERT INTO operasi_ui_telemetri(bucket_minute,page,event,event_count) VALUES($1,$2,$3,1) ON CONFLICT(bucket_minute,page,event) DO UPDATE SET event_count=operasi_ui_telemetri.event_count+1`, o.At.Truncate(time.Minute), o.Route, o.UIEvent)
			if err != nil {
				break
			}
			if o.UIEvent == "frontend_error" {
				if recordedErrors < runtimeErrorSamplesPerFlush {
					err = addEvent(writeCtx, tx, "", "", "frontend.error", "FAILED", "frontend", "Kegagalan tampilan dilaporkan browser", map[string]string{"route": o.Route, "code": o.Code, "requestId": o.RequestID, "version": os.Getenv("APP_VERSION")})
					if err != nil {
						break
					}
					recordedErrors++
				} else {
					sampledErrors++
				}
			}
			continue
		}
		k := telemetryKey{o.At.Truncate(time.Minute), o.Method, o.Route, o.Status / 100}
		if k.class < 1 || k.class > 5 {
			k.class = 5
		}
		b := buckets[k]
		if b == nil {
			b = &telemetryBucket{histogram: map[string]int64{}}
			buckets[k] = b
		}
		b.requests++
		b.duration += o.DurationMS
		b.histogram[durationBucket(o.DurationMS)]++
		if o.Status >= 500 {
			b.errors++
			if recordedErrors < runtimeErrorSamplesPerFlush {
				err = addEvent(writeCtx, tx, "", "", "request.error", "FAILED", "request", "Permintaan aplikasi gagal", map[string]any{"requestId": o.RequestID, "route": o.Route, "method": o.Method, "status": o.Status, "code": "HTTP_5XX"})
				if err != nil {
					break
				}
				recordedErrors++
			} else {
				sampledErrors++
			}
		}
	}
	if sampledErrors > 0 {
		h.dropped.Add(sampledErrors)
	}
	if err == nil {
		for k, b := range buckets {
			hist, _ := json.Marshal(b.histogram)
			_, err = tx.Exec(writeCtx, `INSERT INTO operasi_data_telemetri (bucket_minute,method,route,status_class,request_count,error_count,duration_sum_ms,duration_histogram)
VALUES($1,$2,$3,$4,$5,$6,$7,'{}'::jsonb)
ON CONFLICT(bucket_minute,method,route,status_class) DO UPDATE SET request_count=operasi_data_telemetri.request_count+EXCLUDED.request_count,error_count=operasi_data_telemetri.error_count+EXCLUDED.error_count,duration_sum_ms=operasi_data_telemetri.duration_sum_ms+EXCLUDED.duration_sum_ms,updated_at=now()`, k.minute, k.method, k.route, k.class, b.requests, b.errors, b.duration)
			// Merge the fixed histogram counters explicitly: JSON object concatenation
			// would overwrite existing bucket counts instead of adding them.
			if err == nil {
				_, err = tx.Exec(writeCtx, `UPDATE operasi_data_telemetri SET duration_histogram=(SELECT jsonb_object_agg(k,COALESCE((duration_histogram->>k)::bigint,0)+COALESCE(($5::jsonb->>k)::bigint,0)) FROM unnest($6::text[]) k) WHERE bucket_minute=$1 AND method=$2 AND route=$3 AND status_class=$4`, k.minute, k.method, k.route, k.class, hist, histogramKeys)
			}
			if err != nil {
				break
			}
		}
	}
	dropped := h.dropped.Load()
	if err == nil && dropped > *lastDropped {
		err = addEvent(writeCtx, tx, "", "", "telemetry.gap", "WARNING", "collector", "Sebagian telemetry tidak terkumpul atau log error disampel; jumlah request/error agregat yang berhasil dikumpulkan tetap dipertahankan", map[string]any{"dropped": dropped - *lastDropped, "sampledErrors": sampledErrors, "code": "TELEMETRY_PARTIAL"})
	}
	if err == nil && (recordedErrors > 0 || dropped > *lastDropped) {
		err = h.trimRuntimeEvents(writeCtx, tx, runtimeEventLimit)
	}
	if err != nil || tx.Commit(writeCtx) != nil {
		h.dropped.Add(uint64(len(items)))
		return
	}
	*lastDropped = dropped
	h.lastFlush.Store(time.Now().Unix())
}
func (h *Handler) recordCollectorStart(ctx context.Context) bool {
	// A restart is an explicit unknown-continuity boundary. This ledger write
	// is background work; it never delays a business request.
	writeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	tx, err := h.db.Begin(writeCtx)
	if err != nil {
		return false
	}
	defer tx.Rollback(writeCtx)
	if _, err = tx.Exec(writeCtx, `SELECT pg_advisory_xact_lock(42190624)`); err != nil {
		return false
	}
	var exists bool
	err = tx.QueryRow(writeCtx, `SELECT EXISTS(SELECT 1 FROM operasi_data_peristiwa WHERE event_type='telemetry.started' AND metadata->>'collectorId'=$1)`, h.collectorID).Scan(&exists)
	if err != nil {
		return false
	}
	if !exists {
		err = addEvent(writeCtx, tx, "", "", "telemetry.started", "WARNING", "collector", "Pengumpulan telemetry dimulai; kontinuitas sebelum proses ini belum dibuktikan", map[string]any{"collectorId": h.collectorID})
	}
	if err == nil {
		err = h.trimRuntimeEvents(writeCtx, tx, runtimeEventLimit)
	}
	if err != nil || tx.Commit(writeCtx) != nil {
		return false
	}
	h.collectorReady.Store(true)
	return true
}

func (h *Handler) trimRuntimeEvents(ctx context.Context, tx pgx.Tx, limit int) error {
	if limit < 2 || limit > runtimeEventLimit {
		return errors.New("invalid runtime retention limit")
	}
	// Reserve one row for the truncation boundary. Dropping old boot/gap markers
	// must itself leave durable evidence that the log window is incomplete.
	removed, err := trimRuntimeEventsTo(ctx, tx, limit-1)
	if err != nil || removed == 0 {
		return err
	}
	return addEvent(ctx, tx, "", "", "telemetry.gap", "WARNING", "retention", "Batas retensi log runtime tercapai; daftar masalah hanya mencakup kejadian yang masih tercatat", map[string]any{"code": "RUNTIME_LOG_CAP", "pruned": removed})
}

func trimRuntimeEventsTo(ctx context.Context, tx pgx.Tx, limit int) (int64, error) {
	if limit < 1 || limit > runtimeEventLimit {
		return 0, errors.New("invalid runtime retention limit")
	}
	// Only sampled runtime logs are eligible. Job history, durable action audit
	// and business records are not part of this rolling cap. The delete is
	// bounded even if an externally populated test database already exceeds it.
	deleted, err := tx.Exec(ctx, `DELETE FROM operasi_data_peristiwa WHERE id IN (SELECT id FROM operasi_data_peristiwa WHERE job_id IS NULL AND(event_type LIKE 'request.%' OR event_type LIKE 'frontend.%' OR event_type LIKE 'telemetry.%') ORDER BY id DESC OFFSET $1 LIMIT 4096)`, limit)
	return deleted.RowsAffected(), err
}

func percentile(hist map[string]int64, total int64, q float64) *float64 {
	if total == 0 {
		return nil
	}
	target := int64(math.Ceil(float64(total) * q))
	if target < 1 {
		target = 1
	}
	var count int64
	for i, key := range histogramKeys {
		count += hist[key]
		if count >= target {
			if i >= len(histogramBounds) {
				return nil
			}
			value := histogramBounds[i]
			return &value
		}
	}
	return nil
}
func (h *Handler) readTelemetry(ctx context.Context, since time.Time) (any, error) {
	grain := time.Minute
	interval := "1 minute"
	if time.Since(since) > 2*time.Hour {
		grain = time.Hour
		interval = "1 hour"
	}
	if time.Since(since) > 7*24*time.Hour {
		grain = 2 * time.Hour
		interval = "2 hours"
	}
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := h.db.Query(readCtx, `WITH source AS MATERIALIZED (SELECT date_bin($2::interval,bucket_minute,'2000-01-01'::timestamptz) period,request_count,error_count,duration_histogram FROM operasi_data_telemetri WHERE bucket_minute>=$1), counts AS (SELECT period,sum(request_count)::bigint requests,sum(error_count)::bigint errors FROM source GROUP BY period), histogram AS (SELECT period,key,sum(value::bigint)::bigint value FROM source CROSS JOIN LATERAL jsonb_each_text(duration_histogram) GROUP BY period,key), merged AS (SELECT period,jsonb_object_agg(key,value) histogram FROM histogram GROUP BY period)
SELECT c.period,c.requests,c.errors,COALESCE(m.histogram,'{}'::jsonb) FROM counts c LEFT JOIN merged m USING(period) ORDER BY c.period`, since.Truncate(time.Minute), interval)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type point struct {
		At       time.Time `json:"at"`
		Requests int64     `json:"requests"`
		Errors   int64     `json:"errors"`
		P50      *float64  `json:"p50Ms"`
		P95      *float64  `json:"p95Ms"`
		hist     map[string]int64
	}
	points := map[time.Time]*point{}
	var requests, failures int64
	// At most 720 display points, while preserving full totals for the selected
	// period. Long periods use hourly buckets instead of minute arrays.
	for rows.Next() {
		var at time.Time
		var count, failed int64
		var b []byte
		if err = rows.Scan(&at, &count, &failed, &b); err != nil {
			return nil, err
		}
		var hist map[string]int64
		if err = json.Unmarshal(b, &hist); err != nil {
			return nil, err
		}
		key := at.Truncate(grain)
		p := points[key]
		if p == nil {
			p = &point{At: key, hist: map[string]int64{}}
			points[key] = p
		}
		p.Requests += count
		p.Errors += failed
		for k, v := range hist {
			p.hist[k] += v
		}
		requests += count
		failures += failed
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	series := []*point{}
	for _, p := range points {
		p.P50 = percentile(p.hist, p.Requests, .50)
		p.P95 = percentile(p.hist, p.Requests, .95)
		series = append(series, p)
	}
	sort.Slice(series, func(i, j int) bool { return series[i].At.Before(series[j].At) })
	var started *time.Time
	if err = h.db.QueryRow(ctx, `SELECT min(bucket_minute) FROM operasi_data_telemetri`).Scan(&started); err != nil {
		return nil, err
	}
	var gaps int64
	if err = h.db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE event_type IN ('telemetry.gap','telemetry.started') AND occurred_at>=$1`, since).Scan(&gaps); err != nil {
		return nil, err
	}
	complete := h.started.Load() && h.collectorReady.Load() && h.dropped.Load() == 0 && gaps == 0 && started != nil && !started.After(since.Add(time.Minute)) && time.Now().Unix()-h.lastFlush.Load() < 30
	var totalRequests, totalErrors any
	if started != nil {
		totalRequests = requests
		totalErrors = failures
	}
	return map[string]any{"startedAt": started, "complete": complete, "dropped": h.dropped.Load(), "requests": totalRequests, "errors": totalErrors, "series": series, "latencyApproximate": true, "latencyOverflowMs": 10000}, nil
}
func (h *Handler) cleanup(ctx context.Context) {
	cleanupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Retention removes only operational telemetry, never application audit or
	// business records. Uploaded source files are retained separately for 30 days.
	settings, settingsErr := h.settings(cleanupCtx, h.db)
	if settingsErr != nil {
		return
	}
	h.pruneTelemetry(cleanupCtx, settings.RetentionDays)
	entries, err := os.ReadDir(h.cfg.StorageDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return
		}
		h.cleanupFile(cleanupCtx, entry)
	}
}
func (h *Handler) cleanupFile(ctx context.Context, entry os.DirEntry) {
	if entry.IsDir() {
		return
	}
	name := entry.Name()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	// Share the upload lock even for orphan cleanup, then lock the job row used
	// by retry/rehydration. A freshly queued job cannot lose its input file.
	var locked bool
	if err = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(42190623)`).Scan(&locked); err != nil || !locked {
		return
	}
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared($1)`, publicationLock); err != nil {
		return
	}
	if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".sql.expired") {
		base := strings.TrimSuffix(name, ".part")
		if strings.HasSuffix(name, ".sql.expired") {
			base = strings.TrimSuffix(name, ".sql.expired")
		}
		if !validID(base) {
			return
		}
		path := h.cfg.StorageDir + string(os.PathSeparator) + name
		info, statErr := os.Stat(path)
		if statErr == nil && time.Since(info.ModTime()) > 24*time.Hour {
			if strings.HasSuffix(name, ".sql.expired") {
				var audited bool
				if tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM peristiwa_audit WHERE tindakan='admin_data.file_expired' AND entitas_id IN(SELECT id::text FROM operasi_data_pekerjaan WHERE storage_key=$1))`, base+".sql").Scan(&audited) != nil {
					return
				}
				if !audited {
					original := strings.TrimSuffix(path, ".expired")
					if _, err := os.Stat(original); os.IsNotExist(err) {
						_ = os.Rename(path, original)
					}
					return
				}
			}
			_ = os.Remove(path)
		}
		return
	}
	path, err := h.privatePath(name)
	if err != nil {
		return
	}
	var id, state string
	err = tx.QueryRow(ctx, `SELECT id::text,state FROM operasi_data_pekerjaan WHERE storage_key=$1 FOR UPDATE`, name).Scan(&id, &state)
	info, statErr := os.Stat(path)
	if statErr != nil {
		return
	}
	age := time.Since(info.ModTime())
	if err == pgx.ErrNoRows {
		if age > 24*time.Hour {
			_ = os.Remove(path)
		}
		return
	}
	if err != nil {
		return
	}
	var protected bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sparta_calon WHERE $1::uuid IN(upload_id,v1_upload_id) AND state IN('QUEUED','RUNNING')) OR EXISTS(SELECT 1 FROM batch_impor b JOIN operasi_data_pekerjaan j ON lower(b.checksum_berkas)=j.source_sha256 WHERE j.id=$1::uuid AND b.id=admin_sparta_active_batch())`, id).Scan(&protected); err != nil || protected {
		return
	}
	settings, settingsErr := h.settings(ctx, tx)
	if settingsErr != nil {
		return
	}
	if state == "QUEUED" || state == "RUNNING" || age <= time.Duration(settings.RetentionDays)*24*time.Hour {
		return
	}
	if err = audit(ctx, tx, "", "admin_data.file_expired", id, map[string]any{"retentionDays": settings.RetentionDays}); err != nil {
		return
	}
	if err = addEvent(ctx, tx, id, "", "admin_data.file_expired", state, "retention", "Retensi file pemeriksaan berakhir; hasil dan audit tetap tersedia", map[string]any{"retentionDays": settings.RetentionDays}); err != nil {
		return
	}
	expired := path + ".expired"
	if os.Rename(path, expired) != nil {
		return
	}
	if err = tx.Commit(ctx); err != nil {
		_ = os.Rename(expired, path)
		return
	}
	_ = os.Remove(expired)
}
