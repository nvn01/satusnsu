package adminops

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func protectedDigests(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}) (map[string]string, error) {
	rows, e := q.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname='public' ORDER BY tablename`)
	if e != nil {
		return nil, e
	}
	names := []string{}
	for rows.Next() {
		var name string
		if e = rows.Scan(&name); e != nil {
			break
		}
		if name == "batch_impor" || name == "baris_impor" || name == "cakupan_impor" || name == "peristiwa_audit" || name == "_prisma_migrations" || strings.HasPrefix(name, "operasi_") || strings.HasPrefix(name, "sparta_") {
			continue
		}
		skip := false
		for _, v := range projectionTables {
			if name == v {
				skip = true
			}
		}
		if !skip {
			names = append(names, name)
		}
	}
	rows.Close()
	if e != nil {
		return nil, e
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	result := map[string]string{}
	for _, name := range names {
		var digest string
		e = q.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(d,'|' ORDER BY d),'')) FROM(SELECT to_jsonb(t)::text d FROM `+pgx.Identifier{name}.Sanitize()+` t) rows`).Scan(&digest)
		if e != nil {
			return nil, e
		}
		result[name] = digest
	}
	return result, nil
}
func TestIsolatedFullSpartaPublicationProfile(t *testing.T) {
	if os.Getenv("ADMINOPS_FULL_PIPELINE") != "1" {
		t.Skip("explicit full-volume QA profile only")
	}
	sourcePath := os.Getenv("SPARTA_SQL_INSPECTION_FIXTURE")
	if !strings.HasPrefix(sourcePath, "/qa/") {
		t.Fatal("isolated fixture path required")
	}
	source, e := os.ReadFile(sourcePath)
	if e != nil {
		t.Fatal(e)
	}
	ctx, db, actor := integrationDB(t)
	_, e = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a CROSS JOIN peran p WHERE a.kode='main-portal' AND p.kode IN('admin_sparta_publish','admin_sparta_rollback')`, actor.ID)
	if e != nil {
		t.Fatal(e)
	}
	before, e := protectedDigests(ctx, db)
	if e != nil {
		t.Fatal(e)
	}
	started := time.Now()
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: os.Getenv("ADMIN_DATA_STORAGE_DIR"), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }, VerifyPublication: func(ctx context.Context, tx pgx.Tx) error {
		after, e := protectedDigests(ctx, tx)
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(before, after) {
			return pipelineFail("LOCAL_DATA_CHANGED", "Local fixture digests changed")
		}
		return nil
	}})
	c := preparedTestCandidate(t, h, string(source))
	previewAt := time.Now()
	if c.Processed != 143159 {
		t.Fatalf("normalized rows=%d", c.Processed)
	}
	var revision int64
	if e = db.QueryRow(ctx, `SELECT COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0)`).Scan(&revision); e != nil {
		t.Fatal(e)
	}
	rec := candidateRequest(t, h, "/api/admin-data/source/publish", map[string]any{"requestId": newID(), "candidateId": c.ID, "expectedRevision": revision, "reason": "Full-volume isolated QA verification", "acknowledgeUnknownCutoff": true, "declaredSourceDate": "2026-09-23"})
	if rec.Code != 202 {
		t.Fatal("full publish submission", rec.Code, rec.Body.String())
	}
	var accepted struct {
		Action SourceAction `json:"action"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &accepted) != nil {
		t.Fatal("action result")
	}
	owner := newID()
	id, e := h.claimSourceAction(ctx, owner)
	if e != nil || id != accepted.Action.ID {
		t.Fatal("full action claim", e)
	}
	if e = h.applySourceAction(ctx, id, owner); e != nil {
		t.Fatal("full projection", e)
	}
	appliedAt := time.Now()
	var actorLabelsMatch bool
	e = db.QueryRow(ctx, `SELECT NOT EXISTS(SELECT 1 FROM aktivitas_layanan a JOIN baris_impor r ON r.batch_impor_id=a.batch_impor_id AND r.lembar_sumber='tb_customer' AND r.nomor_baris_sumber=CASE WHEN a.id_aktor_sumber~'^[0-9]{1,10}$' THEN a.id_aktor_sumber::bigint END WHERE a.sumber='SPARTA' AND a.batch_impor_id=admin_sparta_active_batch() AND a.jenis IN('pelaksana','penyelia') AND a.nama_aktor IS DISTINCT FROM NULLIF(btrim(r.data_mentah->>'attr_name'),''))`).Scan(&actorLabelsMatch)
	if e != nil || !actorLabelsMatch {
		t.Fatal("full actor-label reconciliation", e)
	}
	counts := map[string]int{}
	for _, name := range projectionTables {
		var count int
		if e = db.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{name}.Sanitize()+` WHERE sumber='SPARTA' AND ada_di_snapshot`).Scan(&count); e != nil {
			t.Fatal(e)
		}
		counts[name] = count
	}
	var rawCount, dbBytes, stageBytes, versionBytes int64
	e = db.QueryRow(ctx, `SELECT (SELECT count(*) FROM baris_impor WHERE batch_impor_id=admin_sparta_active_batch()),pg_database_size(current_database()),pg_total_relation_size('sparta_baris_calon'),pg_total_relation_size('sparta_versi_proyeksi')`).Scan(&rawCount, &dbBytes, &stageBytes, &versionBytes)
	if e != nil || rawCount != 143159 || counts["permohonan_layanan"] == 0 {
		t.Fatal("full source reconciliation", e)
	}
	after, e := protectedDigests(ctx, db)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("protected tables changed", e)
	}
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	result := map[string]any{"scope": "isolated QA only", "candidateId": c.ID, "sourceRows": 143159, "protectedTables": len(before), "protectedDigestsUnchanged": true, "projectionCounts": counts, "previewSeconds": previewAt.Sub(started).Seconds(), "activationSeconds": appliedAt.Sub(previewAt).Seconds(), "databaseBytesAfter": dbBytes, "stageBytesAfter": stageBytes, "projectionVersionBytesAfter": versionBytes, "goMemorySysAfter": memory.Sys, "goHeapAfter": memory.Alloc, "containsSourceValues": false}
	path := os.Getenv("ADMINOPS_PROFILE_RECEIPT")
	if !strings.HasPrefix(path, "/qa/") {
		t.Fatal("isolated receipt path required")
	}
	raw, _ := json.MarshalIndent(result, "", "  ")
	if e = os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	t.Logf("Full-volume publication verified: %d rows, %d protected tables unchanged", rawCount, len(before))
}
