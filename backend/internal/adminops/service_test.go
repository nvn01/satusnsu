package adminops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestOriginRequiresExactConfiguredOrigin(t *testing.T) {
	for _, tc := range []struct {
		origin, fetch string
		ok            bool
	}{{"https://data.satusnsu.site", "same-origin", true}, {"https://data.satusnsu.site.attacker.test", "same-origin", false}, {"https://data.satusnsu.site", "cross-site", false}, {"", "", false}} {
		r := httptest.NewRequest("POST", "http://backend.internal/api/admin-data/imports", nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Sec-Fetch-Site", tc.fetch)
		if sameOrigin(r, "https://data.satusnsu.site") != tc.ok {
			t.Fatalf("origin validation mismatch: %q", tc.origin)
		}
	}
}
func TestPrivatePathRejectsTraversal(t *testing.T) {
	h := New(nil, Config{StorageDir: t.TempDir()})
	for _, key := range []string{"../secret.sql", "/etc/passwd", "test.sql", "00000000-0000-0000-0000-000000000000.sql/../secret"} {
		if _, err := h.privatePath(key); err == nil {
			t.Fatalf("unsafe key accepted: %q", key)
		}
	}
	if _, err := h.privatePath("00000000-0000-0000-0000-000000000000.sql"); err != nil {
		t.Fatal(err)
	}
}
func TestOperationalGuardDeniesWithoutGrant(t *testing.T) {
	h := New(nil, Config{})
	mux := http.NewServeMux()
	h.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/admin-data/system", nil))
	if rec.Code != 403 {
		t.Fatalf("got %d", rec.Code)
	}
}
func TestTelemetryDoesNotRetainRawPathQueryHeadersOrPanic(t *testing.T) {
	h := New(nil, Config{TelemetryBuffer: 2})
	secret := "private-user-data"
	rec := httptest.NewRecorder()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items/{id}", func(http.ResponseWriter, *http.Request) { panic(secret) })
	handler := h.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		servePublicationRead(r.Context(), mux, w, r)
	}))
	r := httptest.NewRequest("GET", "/api/items/"+secret+"?token="+secret, nil)
	r.Pattern = "/main-portal/"
	r.Header.Set("Authorization", secret)
	handler.ServeHTTP(rec, r)
	if rec.Code != 500 {
		t.Fatalf("got %d", rec.Code)
	}
	observation := <-h.telemetry
	if observation.Route != "GET /api/items/{id}" {
		t.Fatalf("lost matched pattern after panic: %q", observation.Route)
	}
	b, _ := json.Marshal(observation)
	if bytes.Contains(b, []byte(secret)) || strings.Contains(rec.Body.String(), secret) {
		t.Fatal("private request material escaped sanitization")
	}
	if observation.RequestID == "" || rec.Header().Get("X-Request-ID") != observation.RequestID {
		t.Fatal("missing correlation ID")
	}
}
func TestTelemetryBackpressureDoesNotBlockRequest(t *testing.T) {
	h := New(nil, Config{TelemetryBuffer: 1})
	handler := h.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { r.Pattern = "GET /api/example"; w.WriteHeader(200) }))
	for i := 0; i < 10; i++ {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/example", nil))
	}
	if h.dropped.Load() != 9 {
		t.Fatalf("got dropped=%d", h.dropped.Load())
	}
}
func TestHistogramPercentilesUseBoundedUpperEdges(t *testing.T) {
	hist := map[string]int64{"5": 1, "100": 8, "overflow": 1}
	p := percentile(hist, 10, .5)
	if p == nil || *p != 100 {
		t.Fatal("median bucket mismatch")
	}
	if percentile(hist, 10, .95) != nil {
		t.Fatal("overflow must not invent a finite duration")
	}
}
func testMultipart(t *testing.T, name, text string) *bytes.Buffer {
	t.Helper()
	b := &bytes.Buffer{}
	m := multipart.NewWriter(b)
	part, err := m.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(part, text)
	_ = m.Close()
	wrapped := &bytes.Buffer{}
	wrapped.WriteString(m.FormDataContentType() + "\n")
	wrapped.Write(b.Bytes())
	return wrapped
}
func integrationDB(t *testing.T) (context.Context, *pgxpool.Pool, Actor) {
	t.Helper()
	url := os.Getenv("ADMINOPS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ADMINOPS_TEST_DATABASE_URL is required for isolated database tests")
	}
	if !strings.Contains(url, "admin_data_test") {
		t.Fatal("integration database must be explicitly isolated as admin_data_test")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	id := newID()
	_, err = db.Exec(ctx, `INSERT INTO pengguna(id,nama_pengguna,nama_tampilan,status_akun) VALUES($1::uuid,$2,'Admin Data test','ACTIVE')`, id, "admin-test-"+id[:8])
	if err != nil {
		t.Fatal(err)
	}
	var appID string
	err = db.QueryRow(ctx, `INSERT INTO aplikasi(kode,nama,jenis_aplikasi) VALUES('main-portal','Test portal','PORTAL') ON CONFLICT(kode) DO UPDATE SET aktif=true RETURNING id::text`).Scan(&appID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,$2::uuid,id FROM peran WHERE kode='admin_data_manager'`, id, appID)
	if err != nil {
		t.Fatal(err)
	}
	hash := strings.ReplaceAll(id, "-", "") + strings.ReplaceAll(id, "-", "")
	_, err = db.Exec(ctx, `INSERT INTO sesi_pengguna(pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada) VALUES($1::uuid,$2::uuid,$3,now()+interval '1 hour')`, id, appID, hash)
	if err != nil {
		t.Fatal(err)
	}
	// A failed worker assertion must not leave a live global lease that makes
	// later tests fail for another test's job. This DB and actor are test-only.
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, cleanupErr := db.Exec(cleanupCtx, `UPDATE operasi_data_pekerjaan SET state='CANCELLED',phase='cancelled',cancel_requested=true,lease_owner=NULL,lease_until=NULL,finished_at=now(),updated_at=now() WHERE creator_id=$1::uuid AND state IN ('QUEUED','RUNNING')`, id)
		if cleanupErr != nil {
			t.Error("isolated fixture job cleanup failed")
		}
	})
	return ctx, db, Actor{ID: id, SessionHash: hash}
}
func uploadRequest(t *testing.T, h *Handler, name, text string) *httptest.ResponseRecorder {
	t.Helper()
	body := testMultipart(t, name, text)
	contentType, _ := body.ReadString('\n')
	r := httptest.NewRequest("POST", "/api/admin-data/imports", body)
	r.Header.Set("Content-Type", strings.TrimSpace(contentType))
	r.Header.Set("Origin", "https://data.satusnsu.site")
	rec := httptest.NewRecorder()
	mux := http.NewServeMux()
	h.Register(mux)
	mux.ServeHTTP(rec, r)
	return rec
}
func TestIsolatedUploadDedupWorkerAndSourceInvariants(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	var before int64
	if err := db.QueryRow(ctx, `SELECT count(*) FROM batch_impor`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	source := "-- MariaDB HeidiSQL\n-- " + newID() + "\nCREATE TABLE `tb_item` (`id` int); INSERT INTO `tb_item` VALUES (1);"
	rec := uploadRequest(t, h, "db_sparta_230926.sql", source)
	if rec.Code != 202 {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	var first struct {
		Job       Job  `json:"job"`
		Duplicate bool `json:"duplicate"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &first) != nil || first.Job.ID == "" || first.Duplicate {
		t.Fatal("upload DTO mismatch")
	}
	rec = uploadRequest(t, h, "renamed.sql", source)
	var duplicate struct {
		Job       Job  `json:"job"`
		Duplicate bool `json:"duplicate"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &duplicate)
	if rec.Code != 202 || !duplicate.Duplicate || duplicate.Job.ID != first.Job.ID {
		t.Fatalf("dedup: %d %s", rec.Code, rec.Body.String())
	}
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	h.Start(workerCtx)
	deadline := time.Now().Add(8 * time.Second)
	var job Job
	for time.Now().Before(deadline) {
		var err error
		job, err = h.getJob(ctx, first.Job.ID)
		if err != nil {
			t.Fatal(err)
		}
		if job.Status == "inspected" || job.Status == "failed" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if job.Status != "inspected" || job.Report == nil || job.Report.Tables != 1 || job.Report.DataTables != 1 {
		t.Fatalf("inspection mismatch: %+v", job)
	}
	var after int64
	if err := db.QueryRow(ctx, `SELECT count(*) FROM batch_impor`).Scan(&after); err != nil || before != after {
		t.Fatalf("source batch changed before=%d after=%d err=%v", before, after, err)
	}
	var auditCount int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM peristiwa_audit WHERE jenis_entitas='admin_data_job' AND entitas_id=$1`, job.ID).Scan(&auditCount); err != nil || auditCount < 3 {
		t.Fatal("missing durable upload/dedup/finish audit", err, auditCount)
	}
}
func TestIsolatedUploadCapLeavesNoJobOrPartialFile(t *testing.T) {
	_, db, actor := integrationDB(t)
	dir := t.TempDir()
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: dir, MaxUploadBytes: 16, Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	rec := uploadRequest(t, h, "oversize.sql", strings.Repeat("x", 17))
	if rec.Code != 413 {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("partial upload was retained", err)
	}
}
func TestIsolatedTelemetryMergeAndLatestReference(t *testing.T) {
	ctx, db, _ := integrationDB(t)
	h := New(db, Config{})
	route := "GET /api/test-" + newID()
	at := time.Now().UTC().Truncate(time.Minute).Add(10 * time.Second)
	lastDropped := uint64(0)
	h.telemetry <- requestObservation{At: at, Method: "GET", Route: route, RequestID: "z-old-reference", Status: 500, DurationMS: 10}
	h.flushObservations(ctx, &lastDropped)
	h.telemetry <- requestObservation{At: at.Add(time.Second), Method: "GET", Route: route, RequestID: "a-new-reference", Status: 500, DurationMS: 100}
	h.flushObservations(ctx, &lastDropped)
	var requests, failures int64
	var hist []byte
	if err := db.QueryRow(ctx, `SELECT request_count,error_count,duration_histogram FROM operasi_data_telemetri WHERE bucket_minute=$1 AND route=$2`, at.Truncate(time.Minute), route).Scan(&requests, &failures, &hist); err != nil {
		t.Fatal(err)
	}
	var histogram map[string]int64
	_ = json.Unmarshal(hist, &histogram)
	if requests != 2 || failures != 2 || histogram["20"] != 1 || histogram["100"] != 1 {
		t.Fatalf("histogram merge mismatch %d %d %s", requests, failures, hist)
	}
	issues, _, err := h.readIssues(ctx, at.Add(-time.Minute), route, 1, 20)
	if err != nil || len(issues) != 1 || issues[0].RequestID == nil || *issues[0].RequestID != "a-new-reference" || issues[0].Count != 2 {
		t.Fatalf("latest issue reference mismatch %+v %v", issues, err)
	}
	telemetry, err := h.readTelemetry(ctx, time.Now().Add(-time.Hour))
	if err != nil || telemetry == nil {
		t.Fatal("cannot read bounded telemetry", err)
	}
}
func TestIsolatedReuploadRehydratesAndRetryUsesCurrentAdmin(t *testing.T) {
	ctx, db, firstActor := integrationDB(t)
	dir := t.TempDir()
	actor := firstActor
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: dir, Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	source := "-- MariaDB HeidiSQL " + newID() + "\nCREATE TABLE `tb_test` (`id` int); INSERT INTO `tb_test` VALUES(1);"
	rec := uploadRequest(t, h, "db_sparta.sql", source)
	var upload struct {
		Job Job `json:"job"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &upload)
	if rec.Code != 202 || upload.Job.ID == "" {
		t.Fatalf("upload failed %d %s", rec.Code, rec.Body.String())
	}
	var key string
	if err := db.QueryRow(ctx, `SELECT storage_key FROM operasi_data_pekerjaan WHERE id=$1::uuid`, upload.Job.ID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	path, _ := h.privatePath(key)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(ctx, `UPDATE operasi_data_pekerjaan SET state='FAILED',phase='failed',finished_at=now() WHERE id=$1::uuid`, upload.Job.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, _, secondActor := integrationDB(t)
	actor = secondActor
	if _, err = db.Exec(ctx, `UPDATE hak_akses SET aktif=false WHERE pengguna_id=$1::uuid`, firstActor.ID); err != nil {
		t.Fatal(err)
	}
	rec = uploadRequest(t, h, "new_name.sql", source)
	if rec.Code != 202 {
		t.Fatalf("rehydrate failed %d %s", rec.Code, rec.Body.String())
	}
	if info, err := os.Stat(path); err != nil || info.Size() != int64(len(source)) {
		t.Fatal("original immutable file was not restored", err)
	}
	mux := http.NewServeMux()
	h.Register(mux)
	request := httptest.NewRequest("POST", "/api/admin-data/imports/"+upload.Job.ID+"/retry", nil)
	request.Header.Set("Origin", "https://data.satusnsu.site")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, request)
	if rec.Code != 200 {
		t.Fatalf("retry failed %d %s", rec.Code, rec.Body.String())
	}
	var creator, executor string
	if err = db.QueryRow(ctx, `SELECT creator_id::text,execution_actor_id::text FROM operasi_data_pekerjaan WHERE id=$1::uuid`, upload.Job.ID).Scan(&creator, &executor); err != nil || creator != firstActor.ID || executor != secondActor.ID {
		t.Fatalf("actor provenance mismatch %s %s %v", creator, executor, err)
	}
	owner := newID()
	id, storageKey, err := h.claim(ctx, owner)
	if err != nil || id != upload.Job.ID {
		t.Fatalf("replacement admin could not claim retry %s %v", id, err)
	}
	h.inspectJob(ctx, id, storageKey, owner)
}
func TestIsolatedRevokedSessionAndAuditFailureLeaveNoUpload(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	dir := t.TempDir()
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: dir, Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	if _, err := db.Exec(ctx, `UPDATE sesi_pengguna SET dicabut_pada=now() WHERE hash_token=$1`, actor.SessionHash); err != nil {
		t.Fatal(err)
	}
	source := "-- MariaDB HeidiSQL " + newID() + "\nCREATE TABLE `tb_test` (`id` int);"
	rec := uploadRequest(t, h, "db_sparta.sql", source)
	if rec.Code != 403 {
		t.Fatalf("stale auth accepted: %d %s", rec.Code, rec.Body.String())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatal("revoked upload left file artifacts")
	}
	if _, err := db.Exec(ctx, `UPDATE sesi_pengguna SET dicabut_pada=NULL WHERE hash_token=$1`, actor.SessionHash); err != nil {
		t.Fatal(err)
	}
	name := "admin_test_audit_" + strings.ReplaceAll(newID(), "-", "")
	_, err := db.Exec(ctx, `CREATE FUNCTION `+name+`() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.pengguna_pelaku_id='`+actor.ID+`'::uuid THEN RAISE EXCEPTION 'isolated audit failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER `+name+` BEFORE INSERT ON peristiwa_audit FOR EACH ROW EXECUTE FUNCTION `+name+`()`)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec(ctx, `DROP TRIGGER `+name+` ON peristiwa_audit; DROP FUNCTION `+name+`()`) // Test-only actor-filtered injection in the isolated DB.
	rec = uploadRequest(t, h, "db_sparta.sql", source)
	if rec.Code != 503 {
		t.Fatalf("unaudited upload accepted: %d %s", rec.Code, rec.Body.String())
	}
	entries, _ = os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatal("audit failure left file artifacts")
	}
	var jobs int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_pekerjaan WHERE creator_id=$1::uuid`, actor.ID).Scan(&jobs); err != nil || jobs != 0 {
		t.Fatalf("audit failure left job rows %d %v", jobs, err)
	}
}
func TestIsolatedCancelRetryAndExpiredLeaseRecovery(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	source := "-- MariaDB HeidiSQL " + newID() + "\nCREATE TABLE `tb_test` (`id` int); INSERT INTO `tb_test` VALUES(1);"
	rec := uploadRequest(t, h, "db_sparta.sql", source)
	var uploaded struct {
		Job Job `json:"job"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &uploaded)
	if rec.Code != 202 {
		t.Fatalf("upload %d %s", rec.Code, rec.Body.String())
	}
	mux := http.NewServeMux()
	h.Register(mux)
	action := func(verb string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/admin-data/imports/"+uploaded.Job.ID+"/"+verb, nil)
		req.Header.Set("Origin", "https://data.satusnsu.site")
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	if res := action("cancel"); res.Code != 200 {
		t.Fatalf("cancel %d %s", res.Code, res.Body.String())
	}
	job, err := h.getJob(ctx, uploaded.Job.ID)
	if err != nil || job.Status != "cancelled" {
		t.Fatal("queued cancel not durable", err, job.Status)
	}
	if res := action("retry"); res.Code != 200 {
		t.Fatalf("retry %d %s", res.Code, res.Body.String())
	}
	owner := newID()
	id, _, err := h.claim(ctx, owner)
	if err != nil || id != uploaded.Job.ID {
		t.Fatal("claim", id, err)
	}
	if _, err = db.Exec(ctx, `UPDATE operasi_data_pekerjaan SET lease_until=now()-interval '1 second' WHERE id=$1::uuid`, id); err != nil {
		t.Fatal(err)
	}
	if err = h.recoverLeases(ctx); err != nil {
		t.Fatal(err)
	}
	job, err = h.getJob(ctx, id)
	if err != nil || job.Status != "queued" {
		t.Fatal("expired lease not recovered", err, job.Status)
	}
	owner = newID()
	id, key, err := h.claim(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if res := action("cancel"); res.Code != 200 {
		t.Fatalf("running cancel %d %s", res.Code, res.Body.String())
	}
	h.inspectJob(ctx, id, key, owner)
	job, err = h.getJob(ctx, id)
	if err != nil || job.Status != "cancelled" || job.Attempt != 2 {
		t.Fatalf("running cancel/recovery not durable %+v %v", job, err)
	}
}
func TestIsolatedKnownUppercaseSourceChecksumIsReadOnly(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	source := "-- MariaDB HeidiSQL " + newID() + "\nCREATE TABLE `tb_test` (`id` int);"
	hash := sha256.Sum256([]byte(source))
	checksum := strings.ToUpper(hex.EncodeToString(hash[:]))
	batchID := newID()
	_, err := db.Exec(ctx, `INSERT INTO batch_impor(id,sistem_sumber,nama_berkas_asli,checksum_berkas,status,total_baris,baris_diterima) VALUES($1::uuid,'SPARTA','historical-original.sql',$2,'APPLIED',19,19)`, batchID, checksum)
	if err != nil {
		t.Fatal(err)
	}
	rec := uploadRequest(t, h, "renamed.sql", source)
	var result struct {
		Job Job `json:"job"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &result)
	if rec.Code != 202 || result.Job.KnownBatch == nil || result.Job.KnownBatch.ID != batchID {
		t.Fatalf("historical uppercase batch not recognized: %d %s", rec.Code, rec.Body.String())
	}
	var name, storedChecksum, status string
	var accepted int
	if err = db.QueryRow(ctx, `SELECT nama_berkas_asli,checksum_berkas,status::text,baris_diterima FROM batch_impor WHERE id=$1::uuid`, batchID).Scan(&name, &storedChecksum, &status, &accepted); err != nil || name != "historical-original.sql" || storedChecksum != checksum || status != "APPLIED" || accepted != 19 {
		t.Fatalf("known source batch mutated: %s %s %s %d %v", name, storedChecksum, status, accepted, err)
	}
	// Leave no queued fixture job that could interfere with another test worker.
	mux := http.NewServeMux()
	h.Register(mux)
	request := httptest.NewRequest("POST", "/api/admin-data/imports/"+result.Job.ID+"/cancel", nil)
	request.Header.Set("Origin", "https://data.satusnsu.site")
	mux.ServeHTTP(httptest.NewRecorder(), request)
}

func TestIsolatedCollectorRestartKeepsCoverageIncomplete(t *testing.T) {
	ctx, db, _ := integrationDB(t)
	first := New(db, Config{})
	first.started.Store(true)
	if !first.recordCollectorStart(ctx) || !first.recordCollectorStart(ctx) {
		t.Fatal("collector start could not be durably acknowledged")
	}
	var markers int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE event_type='telemetry.started' AND metadata->>'collectorId'=$1`, first.collectorID).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("collector retry duplicated its marker: %d %v", markers, err)
	}
	// Historical observations exist, but a new process cannot infer collection
	// continuity from old counters and a recent successful flush alone.
	_, err := db.Exec(ctx, `INSERT INTO operasi_data_telemetri(bucket_minute,method,route,status_class,request_count,error_count,duration_histogram) VALUES(date_trunc('minute',now()-interval '2 hours'),'GET',$1,2,1,0,'{"5":1}')`, "GET /api/restart-test-"+newID())
	if err != nil {
		t.Fatal(err)
	}
	restarted := New(db, Config{})
	restarted.started.Store(true)
	restarted.lastFlush.Store(time.Now().Unix())
	if restarted.collectorReady.Load() {
		t.Fatal("new collector was prematurely ready")
	}
	before, err := restarted.readTelemetry(ctx, time.Now().Add(-time.Hour))
	if err != nil || before.(map[string]any)["complete"] != false {
		t.Fatalf("unacknowledged restart claimed complete coverage: %v %v", before, err)
	}
	if !restarted.recordCollectorStart(ctx) {
		t.Fatal("restart marker not persisted")
	}
	after, err := restarted.readTelemetry(ctx, time.Now().Add(-time.Hour))
	if err != nil || after.(map[string]any)["complete"] != false {
		t.Fatalf("window spanning restart claimed complete coverage: %v %v", after, err)
	}
	if err = db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE event_type='telemetry.started' AND metadata->>'collectorId'=$1`, restarted.collectorID).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("missing persisted restart boundary: %d %v", markers, err)
	}
	failed := New(db, Config{})
	failedCtx, cancel := context.WithCancel(ctx)
	cancel()
	if failed.recordCollectorStart(failedCtx) || failed.collectorReady.Load() {
		t.Fatal("failed marker persistence incorrectly acknowledged coverage")
	}
}

func TestIsolatedErrorStormSamplesLogsButPreservesAggregates(t *testing.T) {
	ctx, db, _ := integrationDB(t)
	h := New(db, Config{})
	route := "GET /api/error-storm-" + newID()
	at := time.Now().UTC()
	for i := 0; i < 30; i++ {
		h.telemetry <- requestObservation{At: at, Method: "GET", Route: route, RequestID: newID(), Status: 500, DurationMS: 25}
	}
	lastDropped := uint64(0)
	h.flushObservations(ctx, &lastDropped)
	var requests, failures, recorded int64
	if err := db.QueryRow(ctx, `SELECT request_count,error_count FROM operasi_data_telemetri WHERE route=$1`, route).Scan(&requests, &failures); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE event_type='request.error' AND metadata->>'route'=$1`, route).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if requests != 30 || failures != 30 || recorded != runtimeErrorSamplesPerFlush || h.dropped.Load() != 10 {
		t.Fatalf("sampling changed aggregates or failed to mark partial coverage: requests=%d errors=%d recorded=%d dropped=%d", requests, failures, recorded, h.dropped.Load())
	}
	var partialMarkers int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE event_type='telemetry.gap' AND metadata->>'code'='TELEMETRY_PARTIAL' AND metadata->>'sampledErrors'='10'`).Scan(&partialMarkers); err != nil || partialMarkers < 1 {
		t.Fatalf("missing persisted sampling coverage marker: %d %v", partialMarkers, err)
	}
}

func TestIsolatedRuntimeRetentionPreservesJobHistoryAndAudit(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	source := "-- MariaDB HeidiSQL " + newID() + "\nCREATE TABLE `tb_test` (`id` int);"
	rec := uploadRequest(t, h, "db_sparta.sql", source)
	var upload struct {
		Job Job `json:"job"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &upload)
	if rec.Code != 202 {
		t.Fatalf("upload %d %s", rec.Code, rec.Body.String())
	}
	mux := http.NewServeMux()
	h.Register(mux)
	request := httptest.NewRequest("POST", "/api/admin-data/imports/"+upload.Job.ID+"/cancel", nil)
	request.Header.Set("Origin", "https://data.satusnsu.site")
	mux.ServeHTTP(httptest.NewRecorder(), request)
	var beforeJob, beforeAudit int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE job_id=$1::uuid`, upload.Job.ID).Scan(&beforeJob); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM peristiwa_audit WHERE entitas_id=$1`, upload.Job.ID).Scan(&beforeAudit); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(ctx, `INSERT INTO operasi_data_peristiwa(event_type,message,metadata) SELECT 'request.error','Permintaan aplikasi gagal','{"code":"HTTP_5XX"}'::jsonb FROM generate_series(1,25)`)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(42190624)`); err != nil {
		t.Fatal(err)
	}
	if err = h.trimRuntimeEvents(ctx, tx, 20); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var runtime, afterJob, afterAudit int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE job_id IS NULL AND (event_type LIKE 'request.%' OR event_type LIKE 'frontend.%' OR event_type LIKE 'telemetry.%')`).Scan(&runtime); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE job_id=$1::uuid`, upload.Job.ID).Scan(&afterJob); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT count(*) FROM peristiwa_audit WHERE entitas_id=$1`, upload.Job.ID).Scan(&afterAudit); err != nil {
		t.Fatal(err)
	}
	if runtime > 20 || afterJob != beforeJob || afterAudit != beforeAudit || beforeJob < 2 || beforeAudit < 2 {
		t.Fatalf("retention scope mismatch: runtime=%d job=%d/%d audit=%d/%d", runtime, beforeJob, afterJob, beforeAudit, afterAudit)
	}
	var boundaries int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE job_id IS NULL AND event_type='telemetry.gap' AND metadata->>'code'='RUNTIME_LOG_CAP'`).Scan(&boundaries); err != nil || boundaries < 1 {
		t.Fatalf("runtime truncation lost its coverage boundary: %d %v", boundaries, err)
	}
}
