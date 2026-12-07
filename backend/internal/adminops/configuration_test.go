package adminops

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestIsolatedSettingsMappingAndTechnicalCleanup(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	t.Cleanup(func() {
		_, e := db.Exec(context.Background(), `DELETE FROM operasi_konfigurasi_tindakan WHERE actor_id=$1::uuid; DELETE FROM operasi_pengaturan_versi WHERE actor_id=$1::uuid; DELETE FROM sparta_mapping WHERE actor_id=$1::uuid; DELETE FROM sparta_mapping_versi WHERE actor_id=$1::uuid`, pgx.QueryExecModeSimpleProtocol, actor.ID)
		if e != nil {
			t.Error(e)
		}
	})
	settings, e := h.settings(ctx, db)
	if e != nil {
		t.Fatal(e)
	}
	body := settingsInput{RequestID: newID(), ExpectedRevision: settings.Revision, Reason: "Pengaturan batas fixture terisolasi", Values: settings}
	body.Values.RetentionDays = 7
	if rec := candidateRequest(t, h, "/api/admin-data/settings", body); rec.Code != 403 {
		t.Fatal("manager implicitly received maintenance", rec.Code)
	}
	_, e = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a CROSS JOIN peran p WHERE a.kode='main-portal' AND p.kode='admin_data_maintenance'`, actor.ID)
	if e != nil {
		t.Fatal(e)
	}
	if rec := candidateRequest(t, h, "/api/admin-data/settings/preview", body); rec.Code != 200 {
		t.Fatal("settings preview", rec.Code, rec.Body.String())
	}
	after, _ := h.settings(ctx, db)
	if after.Revision != settings.Revision {
		t.Fatal("preview changed settings")
	}
	for i := 0; i < 2; i++ {
		if rec := candidateRequest(t, h, "/api/admin-data/settings", body); rec.Code != 200 {
			t.Fatal("settings/idempotency", rec.Code, rec.Body.String())
		}
	}
	stale := body
	stale.RequestID = newID()
	if rec := candidateRequest(t, h, "/api/admin-data/settings", stale); rec.Code != 409 {
		t.Fatal("stale settings accepted")
	}
	var revision int
	var lab string
	_ = db.QueryRow(ctx, `SELECT admin_sparta_mapping_revision()`).Scan(&revision)
	if e = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE aktif ORDER BY id LIMIT 1`).Scan(&lab); e != nil {
		t.Fatal(e)
	}
	mapping := map[string]any{"requestId": newID(), "expectedRevision": revision, "reason": "Mapping alias fixture terisolasi", "entries": []MappingEntry{{Alias: "qa-alias", LaboratoryID: lab}}}
	for i := 0; i < 2; i++ {
		rec := candidateRequest(t, h, "/api/admin-data/mapping", mapping)
		if rec.Code != 200 {
			t.Fatal("mapping", rec.Code, rec.Body.String())
		}
	}
	var resolved string
	if e = db.QueryRow(ctx, `SELECT admin_sparta_lab('qa-alias',admin_sparta_mapping_revision())::text`).Scan(&resolved); e != nil || resolved != lab {
		t.Fatal("mapping lookup", e)
	}
	var accepted struct {
		Job Job `json:"job"`
	}
	rec := uploadRequest(t, h, "qa-retention.sql", "-- "+newID()+"\nCREATE TABLE qa (id int); INSERT INTO qa VALUES(1);")
	if rec.Code != 202 || json.Unmarshal(rec.Body.Bytes(), &accepted) != nil {
		t.Fatal("cleanup fixture upload")
	}
	if _, e = db.Exec(ctx, `UPDATE operasi_data_pekerjaan SET state='CANCELLED',phase='cancelled' WHERE id=$1::uuid`, accepted.Job.ID); e != nil {
		t.Fatal(e)
	}
	path, _ := h.privatePath(accepted.Job.ID + ".sql")
	old := time.Now().Add(-8 * 24 * time.Hour)
	if e = os.Chtimes(path, old, old); e != nil {
		t.Fatal(e)
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	current, e := h.settings(ctx, tx)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := h.cleanupPlan(ctx, tx, current)
	_ = tx.Rollback(ctx)
	if e != nil || len(plan.Files) != 1 {
		t.Fatalf("cleanup preview files=%d err=%v", len(plan.Files), e)
	}
	clean := map[string]string{"requestId": newID(), "reason": "Bersihkan file teknis fixture saja", "token": plan.Token}
	for i := 0; i < 2; i++ {
		rec = candidateRequest(t, h, "/api/admin-data/cleanup", clean)
		if rec.Code != 200 {
			t.Fatal("cleanup/idempotency", rec.Code, rec.Body.String())
		}
	}
	if _, e = os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("eligible file retained")
	}
	var auditCount int
	if e = db.QueryRow(ctx, `SELECT count(*) FROM peristiwa_audit WHERE entitas_id=$1`, accepted.Job.ID).Scan(&auditCount); e != nil || auditCount < 2 {
		t.Fatal("audit missing after cleanup", e)
	}
}

func TestHostObservationAndBuildAdmission(t *testing.T) {
	dir := t.TempDir()
	h := New(nil, Config{HostReceiptPath: filepath.Join(dir, "host.json"), BuildLockPath: filepath.Join(dir, "release.lock")})
	if _, e := h.hostReceipt(); e == nil {
		t.Fatal("missing host proof accepted")
	}
	write := func(at time.Time) {
		raw, _ := json.Marshal(HostReceipt{Schema: "satusnsu-host-v1", ObservedAt: at, FreeDiskBytes: 8 << 30, AvailableMemoryBytes: 2 << 30})
		if e := os.WriteFile(h.cfg.HostReceiptPath, raw, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(time.Now().Add(-10 * time.Minute))
	if _, e := h.hostReceipt(); e == nil {
		t.Fatal("stale host proof accepted")
	}
	write(time.Now())
	if _, e := h.hostReceipt(); e != nil {
		t.Fatal(e)
	}
	if e := h.requireBackupProof(); e == nil {
		t.Fatal("activation accepted without verified backup proof")
	}
	backup, _ := json.Marshal(map[string]any{"schema": "satusnsu-host-v1", "observedAt": time.Now(), "freeDiskBytes": int64(8 << 30), "availableMemoryBytes": int64(2 << 30), "backup": map[string]any{"status": "verified", "verifiedAt": time.Now()}})
	if e := os.WriteFile(h.cfg.HostReceiptPath, backup, 0600); e != nil {
		t.Fatal(e)
	}
	if e := h.requireBackupProof(); e != nil {
		t.Fatal(e)
	}
	file, e := os.Create(h.cfg.BuildLockPath)
	if e != nil {
		t.Fatal(e)
	}
	_ = file.Close()
	release, e := acquireBuildLease(h.cfg.BuildLockPath)
	if runtime.GOOS != "linux" {
		if e == nil || release != nil {
			t.Fatal("non-Linux runtime admitted coordinated heavy processing")
		}
		return
	}
	if e != nil {
		t.Fatal(e)
	}
	release()
}

func TestFrontendTelemetryIsAuthenticatedBoundedAndAggregateOnly(t *testing.T) {
	h := New(nil, Config{AuthorizeFrontend: func(w http.ResponseWriter, r *http.Request) (Actor, bool) { return Actor{ID: "qa"}, true }, PublicOrigin: "https://data.satusnsu.site", TelemetryBuffer: 2})
	mux := http.NewServeMux()
	h.Register(mux)
	call := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/telemetry/frontend", strings.NewReader(body))
		r.Header.Set("Origin", "https://data.satusnsu.site")
		mux.ServeHTTP(rec, r)
		return rec
	}
	if rec := call(`{"page":"/services/turnaround-time?private=secret","event":"page_view"}`); rec.Code != 400 {
		t.Fatal("raw query accepted")
	}
	if rec := call(`{"page":"/services/turnaround-time","event":"page_view","message":"private"}`); rec.Code != 400 {
		t.Fatal("free text accepted")
	}
	if rec := call(`{"page":"/services/turnaround-time","event":"page_view"}`); rec.Code != 202 {
		t.Fatal("page event", rec.Code)
	}
	event := <-h.telemetry
	if event.Kind != "frontend" || event.UIEvent != "page_view" || event.RequestID != "" {
		t.Fatal("frontend event contract")
	}
}
