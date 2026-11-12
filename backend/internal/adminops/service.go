// Package adminops provides the bounded operational workspace. Uploaded source
// files are inspected as text; this package never executes source SQL.
package adminops

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const adapterVersion = "sparta-static-v1"
const defaultMaxUpload int64 = 128 << 20
const hardMaxUpload int64 = 512 << 20
const retentionDays = 30

type Actor struct {
	ID, Name    string
	SessionHash string `json:"-"`
}
type Config struct {
	Authorize         func(http.ResponseWriter, *http.Request) (Actor, bool)
	AuthorizeFrontend func(http.ResponseWriter, *http.Request) (Actor, bool)
	StorageDir        string
	MaxUploadBytes    int64
	UploadTimeout     time.Duration
	TelemetryBuffer   int
	PublicOrigin      string
	VerifyPublication func(context.Context, pgx.Tx) error
	HostReceiptPath   string
	BuildLockPath     string
	AdmitHeavy        func(context.Context, int64) (func(), error)
}
type Handler struct {
	db             *pgxpool.Pool
	cfg            Config
	wake           chan struct{}
	telemetry      chan requestObservation
	started        atomic.Bool
	collectorReady atomic.Bool
	collectorID    string
	dropped        atomic.Uint64
	lastFlush      atomic.Int64
	workerBeat     atomic.Int64
	startOnce      sync.Once
	uiMutex        sync.Mutex
	uiLimits       map[string]uiAllowance
	uploadSlots    chan struct{}
	readDB         *pgxpool.Pool
}
type Check struct {
	Key       string    `json:"key"`
	Label     string    `json:"label"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CheckedAt time.Time `json:"checkedAt"`
}
type KnownBatch struct {
	ID        string     `json:"id"`
	Status    string     `json:"status"`
	AppliedAt *time.Time `json:"appliedAt"`
}
type Report struct {
	Format           string           `json:"format"`
	Classification   string           `json:"classification"`
	Tables           int              `json:"tables"`
	DataTables       int              `json:"dataTables"`
	InsertStatements int              `json:"insertStatements"`
	SchemaOnly       bool             `json:"schemaOnly"`
	Warnings         []string         `json:"warnings"`
	Findings         []InspectedTable `json:"findings"`
}
type Job struct {
	ID                string      `json:"id"`
	FileName          string      `json:"fileName"`
	FileSize          int64       `json:"fileSize"`
	Checksum          string      `json:"checksum"`
	Status            string      `json:"status"`
	Stage             string      `json:"stage"`
	Attempt           int         `json:"attempt"`
	ProgressCompleted int64       `json:"progressCompleted"`
	ProgressTotal     *int64      `json:"progressTotal"`
	ProgressUnit      string      `json:"progressUnit"`
	CreatedAt         time.Time   `json:"createdAt"`
	UpdatedAt         time.Time   `json:"updatedAt"`
	FinishedAt        *time.Time  `json:"finishedAt"`
	ErrorCode         *string     `json:"errorCode"`
	ErrorMessage      *string     `json:"errorMessage"`
	Report            *Report     `json:"report"`
	KnownBatch        *KnownBatch `json:"knownBatch"`
}
type Event struct {
	ID         string          `json:"id"`
	JobID      *string         `json:"jobId"`
	EventType  string          `json:"eventType"`
	Status     string          `json:"status"`
	Stage      string          `json:"stage"`
	Message    string          `json:"message"`
	OccurredAt time.Time       `json:"occurredAt"`
	Metadata   json.RawMessage `json:"metadata"`
}

func New(db *pgxpool.Pool, cfg Config) *Handler {
	if cfg.StorageDir == "" {
		cfg.StorageDir = os.Getenv("ADMIN_DATA_STORAGE_DIR")
	}
	if cfg.StorageDir == "" {
		cfg.StorageDir = "/var/lib/satusnsu/admin-data"
	}
	if cfg.MaxUploadBytes <= 0 {
		cfg.MaxUploadBytes, _ = strconv.ParseInt(os.Getenv("ADMIN_DATA_MAX_UPLOAD_BYTES"), 10, 64)
	}
	if cfg.MaxUploadBytes <= 0 {
		cfg.MaxUploadBytes = defaultMaxUpload
	}
	if cfg.MaxUploadBytes > hardMaxUpload {
		cfg.MaxUploadBytes = hardMaxUpload
	}
	if cfg.UploadTimeout <= 0 || cfg.UploadTimeout > 15*time.Minute {
		cfg.UploadTimeout = 10 * time.Minute
	}
	if cfg.TelemetryBuffer <= 0 || cfg.TelemetryBuffer > 8192 {
		cfg.TelemetryBuffer = 2048
	}
	if cfg.PublicOrigin == "" {
		cfg.PublicOrigin = os.Getenv("ADMIN_DATA_PUBLIC_ORIGIN")
	}
	if cfg.PublicOrigin == "" {
		cfg.PublicOrigin = "https://data.satusnsu.site"
	}
	return &Handler{db: db, cfg: cfg, wake: make(chan struct{}, 1), telemetry: make(chan requestObservation, cfg.TelemetryBuffer), uploadSlots: make(chan struct{}, 1), collectorID: newID()}
}
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/telemetry/frontend", h.acceptFrontend)
	mux.HandleFunc("GET /api/admin-data/overview", h.guard(h.overview))
	mux.HandleFunc("GET /api/admin-data/imports", h.guard(h.listJobs))
	mux.HandleFunc("POST /api/admin-data/imports", h.guard(h.upload))
	mux.HandleFunc("GET /api/admin-data/imports/{id}", h.guard(h.jobDetail))
	mux.HandleFunc("POST /api/admin-data/imports/{id}/cancel", h.guard(h.cancelJob))
	mux.HandleFunc("POST /api/admin-data/imports/{id}/retry", h.guard(h.retryJob))
	mux.HandleFunc("POST /api/admin-data/imports/{id}/preview", h.guard(h.createCandidate))
	mux.HandleFunc("GET /api/admin-data/candidates/{candidate}", h.guard(h.candidateDetail))
	mux.HandleFunc("GET /api/admin-data/candidates/{candidate}/diff", h.guard(h.candidateDiff))
	mux.HandleFunc("GET /api/admin-data/candidates/{candidate}/reconciliation", h.guard(h.reconciliationRows))
	mux.HandleFunc("GET /api/admin-data/reconciliation/baselines", h.guard(h.reconciliationBaselines))
	mux.HandleFunc("POST /api/admin-data/candidates/{candidate}/cancel", h.guard(h.candidateCancel))
	mux.HandleFunc("POST /api/admin-data/source/{action}", h.guard(h.submitSourceAction))
	mux.HandleFunc("GET /api/admin-data/source-actions", h.guard(h.sourceActions))
	mux.HandleFunc("GET /api/admin-data/publications", h.guard(h.publications))
	mux.HandleFunc("GET /api/admin-data/issues", h.guard(h.issues))
	mux.HandleFunc("GET /api/admin-data/issues/{fingerprint}", h.guard(h.issueDetail))
	mux.HandleFunc("POST /api/admin-data/issues/{fingerprint}/status", h.guard(h.issueStatus))
	mux.HandleFunc("GET /api/admin-data/diagnosis", h.guard(h.diagnosticBundle))
	mux.HandleFunc("GET /api/admin-data/receipt/{publication}", h.guard(h.publicationReceipt))
	mux.HandleFunc("GET /api/admin-data/events", h.guard(h.events))
	mux.HandleFunc("GET /api/admin-data/system", h.guard(h.system))
	mux.HandleFunc("POST /api/admin-data/settings/preview", h.guard(h.previewSettings))
	mux.HandleFunc("POST /api/admin-data/settings", h.guard(h.saveSettings))
	mux.HandleFunc("GET /api/admin-data/mapping", h.guard(h.readMapping))
	mux.HandleFunc("POST /api/admin-data/mapping", h.guard(h.saveMapping))
	mux.HandleFunc("GET /api/admin-data/cleanup", h.guard(h.cleanupPreview))
	mux.HandleFunc("POST /api/admin-data/cleanup", h.guard(h.cleanupNow))
}
func (h *Handler) guard(next func(http.ResponseWriter, *http.Request, Actor)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if h.cfg.Authorize == nil {
			fail(w, 403, "ADMIN_ACCESS_REQUIRED", "Akses Admin Data diperlukan")
			return
		}
		a, ok := h.cfg.Authorize(w, r)
		if !ok {
			return
		}
		// SameSite cookies are supplemented by an explicit browser origin check.
		if r.Method != http.MethodGet && !sameOrigin(r, h.cfg.PublicOrigin) {
			fail(w, 403, "ORIGIN_REJECTED", "Asal permintaan tidak diizinkan")
			return
		}
		next(w, r, a)
	}
}
func sameOrigin(r *http.Request, expected string) bool {
	if s := r.Header.Get("Sec-Fetch-Site"); s == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	// Next's same-origin proxy changes the upstream host. Match the configured
	// public origin, never a caller-supplied forwarded host.
	return origin == expected
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code, message string) {
	respond(w, status, map[string]string{"error": message, "code": code})
}
func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("secure random unavailable")
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b)
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func validID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func (h *Handler) privatePath(key string) (string, error) {
	if !validID(strings.TrimSuffix(key, ".sql")) || !strings.HasSuffix(key, ".sql") {
		return "", errors.New("invalid storage key")
	}
	return filepath.Join(h.cfg.StorageDir, key), nil
}
func audit(ctx context.Context, tx pgx.Tx, actor, action, id string, metadata any) error {
	data, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO peristiwa_audit (pengguna_pelaku_id,tindakan,jenis_entitas,entitas_id,data_sesudah) VALUES(NULLIF($1,'')::uuid,$2,'admin_data_job',$3,$4::jsonb)`, actor, action, id, data)
	return err
}
func authorizeMutation(ctx context.Context, tx pgx.Tx, actor Actor) error {
	if !validID(actor.ID) || len(actor.SessionHash) != 64 {
		return errors.New("admin session unavailable")
	}
	var grant string
	return tx.QueryRow(ctx, `SELECT g.id::text FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.pengguna_id=u.id AND g.aplikasi_id=a.id JOIN peran p ON p.id=g.peran_id
WHERE s.hash_token=$1 AND u.id=$2::uuid AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND (u.terkunci_sampai IS NULL OR u.terkunci_sampai<=now()) AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode IN ('admin_data_manager','admin_data_technical') LIMIT 1 FOR SHARE OF s,u,a,g,p`, actor.SessionHash, actor.ID).Scan(&grant)
}
func workerGrant(ctx context.Context, tx pgx.Tx, creator string) error {
	if !validID(creator) {
		return errors.New("admin grant unavailable")
	}
	var grant string
	return tx.QueryRow(ctx, `SELECT g.id::text FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id JOIN aplikasi a ON a.id=g.aplikasi_id JOIN peran p ON p.id=g.peran_id WHERE u.id=$1::uuid AND u.status_akun='ACTIVE' AND (u.terkunci_sampai IS NULL OR u.terkunci_sampai<=now()) AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode IN ('admin_data_manager','admin_data_technical') LIMIT 1 FOR SHARE OF u,a,g,p`, creator).Scan(&grant)
}
func addEvent(ctx context.Context, tx pgx.Tx, id, actor, kind, state, phase, message string, metadata any) error {
	b, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO operasi_data_peristiwa (job_id,actor_id,event_type,state,phase,message,metadata) VALUES(NULLIF($1,'')::uuid,NULLIF($2,'')::uuid,$3,$4,$5,$6,$7::jsonb)`, id, actor, kind, state, phase, message, b)
	return err
}
func (h *Handler) signal() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}
func pagination(r *http.Request) (int, int) {
	p, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if p < 1 {
		p = 1
	}
	if p > 10000 {
		p = 10000
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if n < 1 || n > 100 {
		n = 20
	}
	return p, n
}
func rangeSince(r *http.Request) time.Time {
	d := 24 * time.Hour
	switch r.URL.Query().Get("range") {
	case "1h":
		d = time.Hour
	case "7d":
		d = 7 * 24 * time.Hour
	case "30d":
		d = 30 * 24 * time.Hour
	}
	return time.Now().UTC().Add(-d)
}
