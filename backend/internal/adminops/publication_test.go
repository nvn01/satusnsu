package adminops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func sourceTestInsert(t *testing.T, table string, key int, override map[string]string) string {
	t.Helper()
	catalog, e := sourceCatalog()
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range catalog {
		if c.Table != table {
			continue
		}
		cols := []string{}
		values := []string{}
		for _, col := range c.Columns {
			cols = append(cols, "`"+col.Name+"`")
			value := "NULL"
			if !col.Nullable {
				if strings.Contains(col.Type, "int") {
					value = "0"
				} else {
					value = "''"
				}
			}
			if c.IdentityColumn != nil && col.Name == *c.IdentityColumn {
				value = strconv.Itoa(key)
			}
			if v, ok := override[col.Name]; ok {
				value = "'" + strings.ReplaceAll(strings.ReplaceAll(v, "\\", "\\\\"), "'", "''") + "'"
			}
			values = append(values, value)
		}
		return "INSERT INTO `" + table + "` (" + strings.Join(cols, ",") + ") VALUES (" + strings.Join(values, ",") + ");"
	}
	t.Fatal("source test table missing")
	return ""
}
func preparedTestCandidate(t *testing.T, h *Handler, source string) Candidate {
	h.cfg.AdmitHeavy = func(context.Context, int64) (func(), error) { return func() {}, nil }
	t.Helper()
	ctx := context.Background()
	rec := uploadRequest(t, h, "qa-source-"+newID()+".sql", source+"\n-- "+newID())
	if rec.Code != 202 {
		t.Fatalf("source upload %d", rec.Code)
	}
	var accepted struct {
		Job Job `json:"job"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &accepted) != nil {
		t.Fatal("upload result")
	}
	owner := newID()
	id, key, e := h.claim(ctx, owner)
	if e != nil || id != accepted.Job.ID {
		t.Fatal("source inspection claim", e)
	}
	h.inspectJob(ctx, id, key, owner)
	rec = candidateRequest(t, h, "/api/admin-data/imports/"+id+"/preview", map[string]any{"requestId": newID(), "revalidate": true})
	if rec.Code != 202 {
		t.Fatalf("prepare %d %s", rec.Code, rec.Body.String())
	}
	var result struct {
		Candidate Candidate `json:"candidate"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &result)
	cid, e := h.claimCandidate(ctx, owner)
	if e != nil || cid != result.Candidate.ID {
		t.Fatal("source candidate claim", e)
	}
	h.buildCandidate(ctx, cid, owner)
	c, e := h.readCandidate(ctx, cid)
	if e != nil || c.State != "READY" {
		t.Fatalf("source candidate state=%s error=%v message=%v", c.State, e, c.ErrorMessage)
	}
	return c
}
func TestIsolatedPublicationRollbackAndFailureAtomicity(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	var initial *string
	if e := db.QueryRow(ctx, `SELECT admin_sparta_active_batch()::text`).Scan(&initial); e != nil || initial != nil {
		t.Fatal("publication fixture requires no active source", e)
	}
	failPost := atomic.Bool{}
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }, VerifyPublication: func(context.Context, pgx.Tx) error {
		if failPost.Load() {
			return fmt.Errorf("synthetic postcheck failure")
		}
		return nil
	}})
	t.Cleanup(func() {
		cleanup := context.Background()
		tx, e := db.Begin(cleanup)
		if e != nil {
			t.Error(e)
			return
		}
		defer tx.Rollback(cleanup)
		_, e = tx.Exec(cleanup, `CREATE TEMP TABLE cleanup_batches ON COMMIT DROP AS SELECT DISTINCT batch_id FROM sparta_publikasi WHERE actor_id=$1::uuid; DELETE FROM sparta_tindakan WHERE actor_id=$1::uuid; DELETE FROM sparta_aktif WHERE publication_id IN(SELECT id FROM sparta_publikasi WHERE actor_id=$1::uuid); DELETE FROM sparta_versi_proyeksi WHERE publication_id IN(SELECT id FROM sparta_publikasi WHERE actor_id=$1::uuid); DELETE FROM sparta_publikasi WHERE actor_id=$1::uuid; DELETE FROM sparta_calon WHERE creator_id=$1::uuid;`, pgx.QueryExecModeSimpleProtocol, actor.ID)
		if e == nil {
			for _, table := range []string{"rincian_layanan", "pihak_layanan", "aktivitas_layanan", "permohonan_layanan", "katalog_layanan"} {
				_, e = tx.Exec(cleanup, `DELETE FROM `+pgx.Identifier{table}.Sanitize()+` WHERE batch_impor_id IN(SELECT batch_id FROM cleanup_batches)`)
				if e != nil {
					break
				}
			}
		}
		if e == nil {
			_, e = tx.Exec(cleanup, `DELETE FROM cakupan_impor WHERE batch_impor_id IN(SELECT batch_id FROM cleanup_batches); DELETE FROM baris_impor WHERE batch_impor_id IN(SELECT batch_id FROM cleanup_batches); DELETE FROM batch_impor WHERE id IN(SELECT batch_id FROM cleanup_batches); DELETE FROM catatan_portal WHERE pengguna_pemilik_id=$1::uuid`, pgx.QueryExecModeSimpleProtocol, actor.ID)
		}
		if e == nil {
			e = tx.Commit(cleanup)
		}
		if e != nil {
			t.Error("isolated publication fixture cleanup", e)
		}
	})
	row := map[string]string{"attr_tipe_lab": "massa", "attr_urut": "999001", "attr_noorder": "E-26-10-99001", "attr_tanggal_daftar": "2026-10-01", "attr_status": "Diproses"}
	c1 := preparedTestCandidate(t, h, extractionFixture(t, sourceTestInsert(t, "tb_pendaftarankalibrasi", 1999001, row)))
	body := map[string]any{"requestId": newID(), "candidateId": c1.ID, "expectedRevision": 0, "reason": "Penerapan sumber fixture pertama", "acknowledgeUnknownCutoff": true}
	denied := candidateRequest(t, h, "/api/admin-data/source/publish", body)
	if denied.Code != 403 {
		t.Fatal("manager implicitly received publish grant")
	}
	_, e := db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a CROSS JOIN peran p WHERE a.kode='main-portal' AND p.kode IN('admin_sparta_publish','admin_sparta_rollback')`, actor.ID)
	if e != nil {
		t.Fatal(e)
	}
	apply := func(action string, body map[string]any) SourceAction {
		t.Helper()
		rec := candidateRequest(t, h, "/api/admin-data/source/"+action, body)
		if rec.Code != 202 {
			t.Fatalf("source action %d %s", rec.Code, rec.Body.String())
		}
		var result struct {
			Action SourceAction `json:"action"`
		}
		if json.Unmarshal(rec.Body.Bytes(), &result) != nil {
			t.Fatal("action result")
		}
		var contender string
		if action == "publish" && body["expectedRevision"] == 0 {
			second := map[string]any{}
			for k, v := range body {
				second[k] = v
			}
			second["requestId"] = newID()
			other := candidateRequest(t, h, "/api/admin-data/source/publish", second)
			if other.Code != 202 {
				t.Fatal("concurrent submission rejected too early", other.Code)
			}
			var queued struct {
				Action SourceAction `json:"action"`
			}
			_ = json.Unmarshal(other.Body.Bytes(), &queued)
			contender = queued.Action.ID
			repeated := candidateRequest(t, h, "/api/admin-data/source/publish", body)
			if repeated.Code != 200 {
				t.Fatal("source action idempotency failed")
			}
			changed := map[string]any{}
			for k, v := range body {
				changed[k] = v
			}
			changed["declaredSourceDate"] = "2026-09-23"
			if r := candidateRequest(t, h, "/api/admin-data/source/publish", changed); r.Code != 409 {
				t.Fatal("same nonce accepted changed date")
			}
		}
		owner := newID()
		id, e := h.claimSourceAction(ctx, owner)
		if e != nil || id != result.Action.ID {
			t.Fatal("action claim", e)
		}
		if e = h.applySourceAction(ctx, id, owner); e != nil {
			t.Fatal("apply source", e)
		}
		saved, e := scanAction(db.QueryRow(ctx, `SELECT `+actionColumns+` FROM sparta_tindakan WHERE id=$1::uuid`, id))
		if e != nil || saved.State != "APPLIED" {
			t.Fatal("action not verified", e)
		}
		if contender != "" {
			secondOwner := newID()
			next, e := h.claimSourceAction(ctx, secondOwner)
			if e != nil || next != contender {
				t.Fatal("concurrent action claim", e)
			}
			e = h.applySourceAction(ctx, next, secondOwner)
			var domain pipelineError
			if !errorsAsPipeline(e, &domain) || domain.code != "PREVIEW_STALE" {
				t.Fatal("second activation escaped revision check", e)
			}
			_, e = db.Exec(ctx, `UPDATE sparta_tindakan SET state='FAILED',lease_owner=NULL,lease_until=NULL WHERE id=$1::uuid`, next)
			if e != nil {
				t.Fatal(e)
			}
		}
		return saved
	}
	a1 := apply("publish", body)
	if a1.ResultPublicationID == nil {
		t.Fatal("missing publication receipt")
	}
	var canonical string
	if e = db.QueryRow(ctx, `SELECT id::text FROM permohonan_layanan WHERE id_sumber='1999001' AND sumber='SPARTA'`).Scan(&canonical); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, `INSERT INTO catatan_portal(pengguna_pemilik_id,bagian,kategori,judul) VALUES($1::uuid,'QMS','COMPLIANCE','Local work after initial publication')`, actor.ID); e != nil {
		t.Fatal(e)
	}
	row["attr_status"] = "Selesai"
	c2 := preparedTestCandidate(t, h, extractionFixture(t, sourceTestInsert(t, "tb_pendaftarankalibrasi", 1999001, row)))
	a2 := apply("publish", map[string]any{"requestId": newID(), "candidateId": c2.ID, "expectedRevision": 1, "reason": "Penerapan sumber fixture kedua", "acknowledgeUnknownCutoff": true})
	var afterID, status string
	if e = db.QueryRow(ctx, `SELECT id::text,status_sumber FROM permohonan_layanan WHERE id_sumber='1999001' AND sumber='SPARTA'`).Scan(&afterID, &status); e != nil || canonical != afterID || status != "Selesai" {
		t.Fatal("canonical identity/value changed unexpectedly", e)
	}
	apply("rollback", map[string]any{"requestId": newID(), "targetPublicationId": *a1.ResultPublicationID, "expectedRevision": 2, "reason": "Pemulihan ke sumber fixture pertama"})
	if e = db.QueryRow(ctx, `SELECT id::text,status_sumber FROM permohonan_layanan WHERE id_sumber='1999001' AND sumber='SPARTA'`).Scan(&afterID, &status); e != nil || afterID != canonical || status != "Diproses" {
		t.Fatal("rollback did not restore source values", e)
	}
	var local int
	_ = db.QueryRow(ctx, `SELECT count(*) FROM catatan_portal WHERE pengguna_pemilik_id=$1::uuid`, actor.ID).Scan(&local)
	if local != 1 {
		t.Fatal("local work lost during rollback")
	}
	stale := candidateRequest(t, h, "/api/admin-data/source/publish", map[string]any{"requestId": newID(), "candidateId": c2.ID, "expectedRevision": 1, "reason": "Stale preview must be rejected", "acknowledgeUnknownCutoff": true})
	if stale.Code != 409 {
		t.Fatal("stale source activation accepted")
	}
	failPost.Store(true)
	request := newID()
	rec := candidateRequest(t, h, "/api/admin-data/source/rollback", map[string]any{"requestId": request, "targetPublicationId": *a2.ResultPublicationID, "expectedRevision": 3, "reason": "Synthetic postcheck must roll back"})
	if rec.Code != 202 {
		t.Fatalf("postcheck submission %d", rec.Code)
	}
	var accepted struct {
		Action SourceAction `json:"action"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &accepted)
	owner := newID()
	aid, e := h.claimSourceAction(ctx, owner)
	if e != nil {
		t.Fatal(e)
	}
	e = h.applySourceAction(ctx, aid, owner)
	var domain pipelineError
	if !errorsAsPipeline(e, &domain) || domain.code != "POSTCHECK_FAILED" {
		t.Fatalf("postcheck error %v", e)
	}
	var rev int64
	_ = db.QueryRow(ctx, `SELECT revision FROM sparta_aktif`).Scan(&rev)
	if rev != 3 {
		t.Fatal("failed postcheck advanced source pointer")
	}
	_ = db.QueryRow(ctx, `SELECT status_sumber FROM permohonan_layanan WHERE id=$1::uuid`, canonical).Scan(&status)
	if status != "Diproses" {
		t.Fatal("failed postcheck left changed source values")
	}
	// Claim was intentionally run without finish wrapper, so close this fixture lease.
	_, _ = db.Exec(ctx, `UPDATE sparta_tindakan SET state='FAILED',lease_owner=NULL,lease_until=NULL WHERE id=$1::uuid`, accepted.Action.ID)
}
func errorsAsPipeline(err error, target *pipelineError) bool {
	if value, ok := err.(pipelineError); ok {
		*target = value
		return true
	}
	return false
}

func TestIsolatedPublicationReadLeaseBlocksActivation(t *testing.T) {
	ctx, db, _ := integrationDB(t)
	life, cancel := context.WithCancel(ctx)
	defer cancel()
	h := New(db, Config{})
	h.startReadPool(life)
	started, finish := make(chan struct{}), make(chan struct{})
	done := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/analytics/{id}", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-finish
		w.WriteHeader(200)
	})
	handler := h.Middleware(h.PublicationReads(mux))
	rec := httptest.NewRecorder()
	go func() {
		defer close(done)
		request := httptest.NewRequest("GET", "/api/analytics/test?private=value", nil)
		request.Pattern = "/main-portal/"
		handler.ServeHTTP(rec, request)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("read lease did not start")
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var lock bool
	e = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, publicationLock).Scan(&lock)
	_ = tx.Rollback(ctx)
	if e != nil || lock {
		t.Fatal("activation passed active export/read lease", e)
	}
	close(finish)
	<-done
	if rec.Code != 200 || rec.Header().Get("X-Sparta-Publication") == "" {
		t.Fatal("read response lacks source identity")
	}
	select {
	case observation := <-h.telemetry:
		if observation.Route != "GET /api/analytics/{id}" {
			t.Fatalf("expected matched route template, got %q", observation.Route)
		}
	default:
		t.Fatal("missing request observation")
	}
	rejected := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/analytics/test", nil)
	req.Header.Set("X-Sparta-Publication", newID())
	h.PublicationReads(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("stale source reached handler") })).ServeHTTP(rejected, req)
	if rejected.Code != 409 {
		t.Fatal("stale request accepted")
	}
}
