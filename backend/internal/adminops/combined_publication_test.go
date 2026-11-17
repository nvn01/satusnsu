package adminops

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestCISpartaCombinedPublication(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	var cleanBaseline bool
	if err := db.QueryRow(ctx, `SELECT admin_sparta_active_batch() IS NULL AND NOT EXISTS(SELECT 1 FROM sparta_publikasi)`).Scan(&cleanBaseline); err != nil || !cleanBaseline {
		t.Fatal("combined publication fixture requires a newly migrated database", err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a CROSS JOIN peran p WHERE a.kode='main-portal' AND p.kode IN('admin_sparta_publish','admin_sparta_rollback')`, actor.ID); err != nil {
		t.Fatal(err)
	}
	verifiedAt := time.Now().UTC().Format(time.RFC3339Nano)
	receipt := filepath.Join(t.TempDir(), "host.json")
	if err := os.WriteFile(receipt, []byte(fmt.Sprintf(`{"schema":"satusnsu-host-v1","observedAt":%q,"backup":{"status":"verified","verifiedAt":%q}}`, verifiedAt, verifiedAt)), 0600); err != nil {
		t.Fatal(err)
	}
	failPostcheck := false
	h := New(db, Config{
		PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), HostReceiptPath: receipt,
		Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true },
		VerifyPublication: func(context.Context, pgx.Tx) error {
			if failPostcheck {
				return fmt.Errorf("fixture postcheck failure")
			}
			return nil
		},
	})
	apply := func(action string, body map[string]any, expectedError string) SourceAction {
		t.Helper()
		body["requestId"], body["reason"] = newID(), "Verifikasi publikasi gabungan dengan data uji"
		path := "/api/admin-data/source/" + action
		response := candidateRequest(t, h, path, body)
		var accepted struct{ Action SourceAction }
		if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &accepted) != nil || accepted.Action.ID == "" {
			t.Fatalf("source action %d %s", response.Code, response.Body.String())
		}
		if replay := candidateRequest(t, h, path, body); replay.Code != 200 {
			t.Fatalf("action replay: %d", replay.Code)
		}
		owner := newID()
		id, err := h.claimSourceAction(ctx, owner)
		if err != nil || id != accepted.Action.ID {
			t.Fatal("action claim", err)
		}
		h.runSourceAction(ctx, id, owner)
		saved, err := scanAction(db.QueryRow(ctx, `SELECT `+actionColumns+` FROM sparta_tindakan WHERE id=$1::uuid`, id))
		if err != nil || (expectedError == "" && (saved.State != "APPLIED" || saved.ResultPublicationID == nil)) || (expectedError != "" && (saved.State != "FAILED" || stringOrEmpty(saved.ErrorCode) != expectedError)) {
			t.Fatalf("source action state=%s error=%s read=%v", saved.State, stringOrEmpty(saved.ErrorCode), err)
		}
		return saved
	}
	publish := func(c Candidate, revision int64, failure string) SourceAction {
		return apply("publish", map[string]any{"candidateId": c.ID, "expectedRevision": revision, "acknowledgeUnknownCutoff": true}, failure)
	}
	rollback := func(publication string, revision int64) SourceAction {
		return apply("rollback", map[string]any{"targetPublicationId": publication, "expectedRevision": revision}, "")
	}

	baselineDump := extractionFixture(t,
		sourceTestInsert(t, v1RequestTable, 23, map[string]string{"attr_tipe_lab": "massa", "attr_noorder": "E-OLD", "attr_urut": "REG-OLD", "attr_status_detail": "Pendaftaran diterima"})+"\n"+
			sourceTestInsert(t, v1RequestTable, 34, map[string]string{"attr_tipe_lab": "massa", "attr_noorder": "E-MATCH", "attr_nosertifikat": "TEST-CERT-PAIR"})+"\n"+
			sourceTestInsert(t, v1CommunicationTable, 88, nil))
	baseline := publish(preparedTestCandidate(t, h, baselineDump), 0, "")
	var retainedID, pairedID, baselineBatch string
	if err := db.QueryRow(ctx, `SELECT (SELECT id::text FROM permohonan_layanan WHERE sumber='SPARTA' AND id_sumber='23'),(SELECT id::text FROM permohonan_layanan WHERE sumber='SPARTA' AND id_sumber='34'),admin_sparta_active_batch()::text`).Scan(&retainedID, &pairedID, &baselineBatch); err != nil {
		t.Fatal(err)
	}
	if tag, err := db.Exec(ctx, `WITH record AS (INSERT INTO akip_rekaman(jenis,cakupan,tahun,kunci_sumber,revisi) VALUES('SERVICE_RECONCILIATION','MRB',2026,'combined-fixture',1) RETURNING id)
 INSERT INTO akip_versi_rekaman(rekaman_id,urutan,data,sidik_data,referensi_sumber,baris_impor_id,aktor_id)
 SELECT record.id,1,'{}',repeat('a',64),'Bukti fixture V1',r.id,$2::uuid FROM record,baris_impor r WHERE r.batch_impor_id=$1::uuid AND r.lembar_sumber=$3 AND r.nomor_baris_sumber=88`, baselineBatch, actor.ID, v1CommunicationTable); err != nil || tag.RowsAffected() != 1 {
		t.Fatal("failed to link fixture AKIP source", err)
	}
	if _, err := db.Exec(ctx, `WITH wb AS (INSERT INTO batch_impor(sistem_sumber) VALUES('QA_WORKBOOK') RETURNING id),
 row AS (INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi) SELECT id,'Sertifikat',1,'{}','VALID' FROM wb RETURNING id,batch_impor_id)
 INSERT INTO fakta_sertifikat(nomor_sertifikat,batch_impor_id,baris_impor_id,nomor_pesanan,bidang_pengukuran,tanggal_pengesahan,tanggal_data_sumber,permohonan_id)
 SELECT 'TEST-CERT-PAIR',batch_impor_id,id,'E-MATCH','Massa','2026-09-23',now(),$1::uuid FROM row`, pairedID); err != nil {
		t.Fatal(err)
	}
	protectedBefore, err := protectedDigests(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	_, v2 := previewFixturePair(t)
	v2 = strings.Replace(v2, "'E-NEW'", "NULL", 1)
	v1Catalog, err := expandedV1Catalog(96)
	if err != nil {
		t.Fatal(err)
	}
	v1 := reconciliationFixture(v1Catalog, map[string][]map[string]string{
		v1RequestTable: {
			{"id_pendaftarankalibrasi": "23", "attr_noorder": "'E-OLD'", "attr_urut": "'REG-OLD'", "attr_nosertifikat": "'TEST-CERT-OLD'", "attr_pengesahan": "'2026-10-10'", "attr_tipe_lab": "'massa'", "attr_status_detail": "'Sertifikat disahkan'", "attr_target": "'2026-10-23'", "attr_mulai_pengukuran": "'2026-09-25'", "attr_selesai_pengukuran": "'2026-09-27'"},
			{"id_pendaftarankalibrasi": "34", "attr_noorder": "'E-MATCH'", "attr_nosertifikat": "'TEST-CERT-PAIR'", "attr_tanggal_daftar": "'2026-10-04'", "attr_tipe_lab": "'massa'"},
		},
		v1ExtraCertificateTable: {{"id": "1", "id_pendaftarankalibrasi": "23", "attr_nosertifikat": "'TEST-CERT-OLD'"}},
	})
	owner := newID()
	inspect := func(name, input string) string {
		t.Helper()
		response := uploadRequest(t, h, name, input)
		var result struct{ Job Job }
		if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.Job.ID == "" {
			t.Fatalf("upload %s: %d", name, response.Code)
		}
		id, key, err := h.claim(ctx, owner)
		if err != nil || id != result.Job.ID {
			t.Fatal("claim inspection", err)
		}
		h.inspectJob(ctx, id, key, owner)
		return id
	}
	left, right := inspect("combined-v1.sql", v1), inspect("combined-v2.sql", v2)
	withoutBaseline := candidateRequest(t, h, "/api/admin-data/imports/"+right+"/preview", map[string]any{"requestId": newID(), "usePublishedBaseline": true})
	if withoutBaseline.Code != 409 {
		t.Fatal("V2-only update was allowed without a published foundation", withoutBaseline.Code)
	}
	prepare := func() Candidate {
		t.Helper()
		path := "/api/admin-data/imports/" + right + "/preview"
		body := map[string]any{"requestId": newID(), "v1UploadId": left, "revalidate": true, "preparePublication": true}
		response := candidateRequest(t, h, path, body)
		var accepted struct{ Candidate Candidate }
		if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &accepted) != nil || accepted.Candidate.Adapter != combinedSourceVersion {
			t.Fatalf("prepare publication %d %s", response.Code, response.Body.String())
		}
		id, err := h.claimCandidate(ctx, owner)
		if err != nil || id != accepted.Candidate.ID {
			t.Fatal("claim combined preview", err)
		}
		h.buildCandidate(ctx, id, owner)
		candidate, err := h.readCandidate(ctx, id)
		if err != nil || candidate.State != "READY" {
			var blocks string
			_ = db.QueryRow(ctx, `SELECT COALESCE(string_agg(rule||' ('||affected||')',', ' ORDER BY rule),'') FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid AND severity='BLOCK'`, id).Scan(&blocks)
			t.Fatalf("combined preview state=%s error=%s blocks=%s read=%v", candidate.State, stringOrEmpty(candidate.ErrorMessage), blocks, err)
		}
		return candidate
	}
	ready := prepare()
	var retainedWarnings int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid AND rule='COMMUNICATION_HISTORY_RETAINED' AND affected=1`, ready.ID).Scan(&retainedWarnings); err != nil || retainedWarnings != 1 {
		t.Fatal("missing retained-history review notice", err)
	}
	failPostcheck = true
	publish(ready, 1, "POSTCHECK_FAILED")
	var active, persisted int
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM sparta_monitoring_aktif),(SELECT count(*) FROM sparta_observasi_monitoring)`).Scan(&active, &persisted); err != nil || active != 0 || persisted != 0 {
		t.Fatal("failed publication left monitoring evidence", err)
	}
	failPostcheck = false
	combined := publish(ready, 1, "")
	var versioned, wide, paired, zero, retained, approved int
	if err := db.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM sparta_identitas_aktif),
 (SELECT count(*) FROM sparta_identitas_aktif WHERE schema_version='V2' AND source_key=$1 AND resolution='V2_ONLY' AND permohonan_id IS NULL),
 (SELECT count(*) FROM sparta_identitas_aktif WHERE schema_version='V2' AND source_key='34' AND resolution='LINKED' AND permohonan_id=$2::uuid),
 (SELECT count(*) FROM sparta_monitoring_aktif WHERE order_source_key='34' AND source_key='1' AND realization=0 AND target=2 AND source_status='Lebih Cepat'),
 (SELECT count(*) FROM sparta_permohonan_aktif WHERE id=$3::uuid AND nomor_sertifikat_sumber='TEST-CERT-OLD' AND tanggal_pengesahan_sumber='2026-10-10'),
 (SELECT count(*) FROM sparta_publikasi WHERE id=$4::uuid AND v2_batch_id IS NOT NULL AND actor_id=$5::uuid AND manifest->>'canonicalPolicy'='unified_massa_orders')`, previewWideKey, pairedID, retainedID, *combined.ResultPublicationID, actor.ID).Scan(&versioned, &wide, &paired, &zero, &retained, &approved); err != nil || versioned != 5 || wide != 1 || paired != 1 || zero != 1 || retained != 1 || approved != 1 {
		t.Fatalf("combined readback identities=%d wide=%d paired=%d zero=%d retained=%d approved=%d err=%v", versioned, wide, paired, zero, retained, approved, err)
	}
	var newRequest string
	if err := db.QueryRow(ctx, `SELECT p.id::text FROM sparta_proyeksi_order b JOIN sparta_permohonan_aktif p ON p.id=b.permohonan_id
 WHERE b.publication_id=$1::uuid AND b.source_key=$2 AND p.nomor_pesanan IS NULL AND p.kode_status_sumber='3'`, *combined.ResultPublicationID, previewWideKey).Scan(&newRequest); err != nil {
		t.Fatal("new unnumbered order did not get a common business identity", err)
	}
	var replayed int
	if err := db.QueryRow(ctx, `SELECT sparta_project_massa($1::uuid)`, *combined.ResultPublicationID).Scan(&replayed); err != nil || replayed != 2 {
		t.Fatal("replaying a projection must retain exactly two covered identities", replayed, err)
	}
	var common, sameNew int
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM sparta_permohonan_aktif),(SELECT count(*) FROM sparta_proyeksi_order WHERE publication_id=$1::uuid AND source_key=$2 AND permohonan_id=$3::uuid)`, *combined.ResultPublicationID, previewWideKey, newRequest).Scan(&common, &sameNew); err != nil || common != 3 || sameNew != 1 {
		t.Fatal("replay duplicated or lost a matched/new/historical request", common, sameNew, err)
	}
	// A missing latest date must clear the common date, even when an older
	// request/workbook has a date. This fixture transaction is rolled back.
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE baris_impor SET data_mentah=jsonb_set(data_mentah,'{tgl_pengesahan}','null') WHERE batch_impor_id=(SELECT v2_batch_id FROM sparta_publikasi WHERE id=$1::uuid) AND lembar_sumber='kalibrasi_pelaksanaan' AND id_sumber_teks='34'`, *combined.ResultPublicationID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `SELECT sparta_project_massa($1::uuid)`, *combined.ResultPublicationID); err != nil {
		t.Fatal(err)
	}
	var nullDate bool
	if err = tx.QueryRow(ctx, `SELECT tanggal_pengesahan_sumber IS NULL FROM permohonan_layanan WHERE id=$1::uuid`, pairedID).Scan(&nullDate); err != nil || !nullDate {
		t.Fatal("a blank latest date was replaced with history", err)
	}
	if err = tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	archived, err := h.readCandidate(ctx, ready.ID)
	if err != nil || !archived.Published || !archived.Stale {
		t.Fatal("reviewed candidate did not preserve publication lineage", err)
	}
	var rawStatus, rawStart, rawEnd, target, registered, v2Target string
	if err := db.QueryRow(ctx, `SELECT r.data_mentah->>'attr_status_detail',r.data_mentah->>'attr_mulai_pengukuran',r.data_mentah->>'attr_selesai_pengukuran',p.target_selesai::text,
 (SELECT tanggal_daftar::text FROM sparta_permohonan_aktif WHERE id=$2::uuid),
 (SELECT b.data_mentah->>'tgl_baru' FROM sparta_publikasi v JOIN baris_impor b ON b.batch_impor_id=v.v2_batch_id WHERE v.id=$3::uuid AND b.lembar_sumber='kalibrasi_riwayat_ubah_target' AND b.id_sumber_teks='90')
 FROM sparta_permohonan_aktif p JOIN baris_impor r ON r.batch_impor_id=admin_sparta_active_batch() AND r.lembar_sumber=p.tabel_sumber AND r.nomor_baris_sumber::text=p.id_sumber WHERE p.id=$1::uuid`, retainedID, pairedID, *combined.ResultPublicationID).Scan(&rawStatus, &rawStart, &rawEnd, &target, &registered, &v2Target); err != nil || rawStatus != "Sertifikat disahkan" || rawStart != "2026-09-25" || rawEnd != "2026-09-27" || target != "2026-10-23" || registered != "2026-10-05" || v2Target != "2026-10-09" {
		t.Fatal("status, interval, target or source precedence differs from the fixture", err)
	}
	export := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/admin-data/candidates/"+ready.ID+"/reconciliation?view=monitoring&format=csv", nil)
	mux := http.NewServeMux()
	h.Register(mux)
	mux.ServeHTTP(export, request)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(export.Body.String(), "\ufeff"))).ReadAll()
	if export.Code != 200 || err != nil || len(rows) != 3 || rows[1][15] != "0" || rows[2][0] != previewWideKey || rows[2][15] != "" {
		t.Fatalf("published preview export status=%d rows=%d err=%v", export.Code, len(rows), err)
	}
	publish(prepare(), 2, "ALREADY_ACTIVE")
	rollback(*baseline.ResultPublicationID, 2)
	if err := db.QueryRow(ctx, `SELECT count(*) FROM sparta_permohonan_aktif WHERE id=$1::uuid`, newRequest).Scan(&common); err != nil || common != 0 {
		t.Fatal("rollback left the new identity active", err)
	}
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM sparta_monitoring_aktif),(SELECT count(*) FROM sparta_observasi_monitoring)`).Scan(&active, &persisted); err != nil || active != 0 || persisted != 4 {
		t.Fatal("restoring V1 did not restore the evidence view", err)
	}
	rollback(*combined.ResultPublicationID, 3)
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM sparta_monitoring_aktif),(SELECT count(*) FROM sparta_observasi_monitoring)`).Scan(&active, &persisted); err != nil || active != 4 || persisted != 4 {
		t.Fatal("restoring combined source duplicated or lost evidence", err)
	}
	// Future updates upload V2 only, even after the original V1 file expires.
	var oldV1Key string
	if err := db.QueryRow(ctx, `SELECT storage_key FROM operasi_data_pekerjaan WHERE id=$1::uuid`, left).Scan(&oldV1Key); err != nil {
		t.Fatal(err)
	}
	oldV1Path, err := h.privatePath(oldV1Key)
	if err != nil || os.Remove(oldV1Path) != nil {
		t.Fatal("could not expire the fixture's original V1 file", err)
	}
	coreDigests := func() map[string]string {
		t.Helper()
		result := map[string]string{}
		for _, table := range projectionTables {
			var digest string
			if err := db.QueryRow(ctx, `SELECT md5(COALESCE(jsonb_agg(to_jsonb(t) ORDER BY id)::text,'')) FROM `+pgx.Identifier{table}.Sanitize()+` t`).Scan(&digest); err != nil {
				t.Fatal(err)
			}
			result[table] = digest
		}
		return result
	}
	coreBefore := coreDigests()
	updatedDump := strings.ReplaceAll(strings.Replace(v2, "'2026-10-09'", "'2026-10-05'", 1), "'2026-10-06'", "'2026-10-02'")
	updatedUpload := inspect("v2-only-update.sql", updatedDump)
	prepareV2 := func(upload string, states ...string) Candidate {
		t.Helper()
		path := "/api/admin-data/imports/" + upload + "/preview"
		body := map[string]any{"requestId": newID(), "usePublishedBaseline": true, "revalidate": true}
		response := candidateRequest(t, h, path, body)
		var accepted struct{ Candidate Candidate }
		if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &accepted) != nil || accepted.Candidate.Adapter != v2UpdateVersion || accepted.Candidate.V1UploadID != nil {
			t.Fatalf("V2-only preview: %d %s", response.Code, response.Body.String())
		}
		if replay := candidateRequest(t, h, path, body); replay.Code != 200 {
			t.Fatal("V2-only preview replay was not idempotent", replay.Code)
		}
		body["usePublishedBaseline"] = false
		if conflict := candidateRequest(t, h, path, body); conflict.Code != 409 {
			t.Fatal("changing the source policy reused a preview request key", conflict.Code)
		}
		id, err := h.claimCandidate(ctx, owner)
		if err != nil || id != accepted.Candidate.ID {
			t.Fatal("claim V2-only preview", err)
		}
		h.buildCandidate(ctx, id, owner)
		candidate, err := h.readCandidate(ctx, id)
		expected := "READY"
		if len(states) > 0 {
			expected = states[0]
		}
		if err != nil || candidate.State != expected {
			t.Fatalf("V2-only preview state=%s error=%s read=%v", candidate.State, stringOrEmpty(candidate.ErrorMessage), err)
		}
		return candidate
	}
	updateReady := prepareV2(updatedUpload)
	// The preview must compare literal V2 values using the nested source payload,
	// not candidate storage ordinals, and must retain wide source IDs as text.
	diff := httptest.NewRecorder()
	mux.ServeHTTP(diff, httptest.NewRequest(http.MethodGet, "/api/admin-data/candidates/"+updateReady.ID+"/diff?table=kalibrasi_riwayat_ubah_target", nil))
	if diff.Code != 200 || !strings.Contains(diff.Body.String(), "2026-10-09") || !strings.Contains(diff.Body.String(), "2026-10-05") {
		t.Fatal("V2 preview did not show the source date change", diff.Code, diff.Body.String())
	}
	failPostcheck = true
	publish(updateReady, 4, "POSTCHECK_FAILED")
	if !reflect.DeepEqual(coreBefore, coreDigests()) {
		t.Fatal("a failed postcheck changed common service data")
	}
	failPostcheck = false
	updated := publish(updateReady, 4, "")
	coreAfter := coreDigests()
	for table, before := range coreBefore {
		changed := before != coreAfter[table]
		if changed != (table == "permohonan_layanan") {
			t.Fatal("only common requests should change during the snapshot update", table)
		}
	}
	if err := db.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM sparta_identitas_aktif WHERE schema_version='V2' AND source_key='34' AND permohonan_id=$1::uuid AND resolution='LINKED'),
 (SELECT count(*) FROM sparta_identitas_aktif WHERE schema_version='V2' AND source_key=$2 AND resolution='V2_ONLY'),
 (SELECT count(*) FROM sparta_permohonan_aktif WHERE id=$3::uuid),
 (SELECT b.data_mentah->>'tgl_baru' FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id JOIN baris_impor b ON b.batch_impor_id=p.v2_batch_id AND b.lembar_sumber='kalibrasi_riwayat_ubah_target' AND b.id_sumber_teks='90')`, pairedID, previewWideKey, retainedID).Scan(&paired, &wide, &retained, &v2Target); err != nil || paired != 1 || wide != 1 || retained != 1 || v2Target != "2026-10-05" {
		t.Fatal("V2 refresh lost a historical/core identity or silently repaired a source date", err)
	}
	publish(prepareV2(updatedUpload), 5, "ALREADY_ACTIVE")
	stale := candidateRequest(t, h, "/api/admin-data/source/publish", map[string]any{"candidateId": updateReady.ID, "requestId": newID(), "expectedRevision": 4, "reason": "Stale V2 update must be rejected", "acknowledgeUnknownCutoff": true})
	if stale.Code != 409 {
		t.Fatal("stale V2 preview was accepted", stale.Code)
	}
	rollback(*combined.ResultPublicationID, 5)
	rollback(*updated.ResultPublicationID, 6)
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM sparta_monitoring_aktif),(SELECT count(*) FROM sparta_observasi_monitoring)`).Scan(&active, &persisted); err != nil || active != 4 || persisted != 8 {
		t.Fatal("V2 update rollback duplicated or lost versioned evidence", err)
	}
	completeLines := []string{}
	for _, line := range strings.Split(updatedDump, "\n") {
		if !strings.HasPrefix(line, "INSERT INTO `kalibrasi_riwayat_ubah_target`") {
			completeLines = append(completeLines, line)
		}
	}
	incomplete := prepareV2(inspect("v2-incomplete.sql", strings.Join(completeLines, "\n")), "BLOCKED")
	var missing int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid AND rule='V2_SOURCE_ROWS_MISSING' AND severity='BLOCK' AND source_table='kalibrasi_riwayat_ubah_target' AND affected=1`, incomplete.ID).Scan(&missing); err != nil || missing != 1 {
		t.Fatal("partial V2 backup was not held for review", err)
	}
	protectedAfter, err := protectedDigests(ctx, db)
	if err != nil || !reflect.DeepEqual(protectedBefore, protectedAfter) {
		t.Fatal("protected application records changed", err)
	}
	// Exercise the shipped data migration against an existing publication too;
	// fresh migration checks alone only cover its empty-database path.
	var oldPublication, snapshotDigest string
	if err := db.QueryRow(ctx, `SELECT a.publication_id::text,md5(jsonb_agg(to_jsonb(v) ORDER BY entity,canonical_id)::text) FROM sparta_aktif a JOIN sparta_versi_proyeksi v ON v.publication_id=a.publication_id GROUP BY a.publication_id`).Scan(&oldPublication, &snapshotDigest); err != nil {
		t.Fatal(err)
	}
	upgradeSQL, err := os.ReadFile("../../../database/migrations/202611170002_project_published_massa/migration.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, string(upgradeSQL)); err != nil {
		t.Fatal("published-source data migration", err)
	}
	var unchanged, sameIdentities bool
	if err = db.QueryRow(ctx, `SELECT
 (SELECT md5(jsonb_agg(to_jsonb(v) ORDER BY entity,canonical_id)::text)=$2 FROM sparta_versi_proyeksi v WHERE publication_id=$1::uuid),
 (SELECT a.publication_id<>$1::uuid AND count(*) FILTER(WHERE b.permohonan_id IN($3::uuid,$4::uuid))=2 FROM sparta_aktif a JOIN sparta_proyeksi_order b ON b.publication_id=a.publication_id GROUP BY a.publication_id)`, oldPublication, snapshotDigest, pairedID, newRequest).Scan(&unchanged, &sameIdentities); err != nil || !unchanged || !sameIdentities {
		t.Fatal("upgrade changed old snapshots or business UUIDs", err)
	}
	protectedAfter, err = protectedDigests(ctx, db)
	if err != nil || !reflect.DeepEqual(protectedBefore, protectedAfter) {
		t.Fatal("source upgrade changed protected application records", err)
	}
	// Verify the actual release guard against the migrated disposable database:
	// a pending projection adds exactly one missing UUID, then becomes a no-op.
	deployScript, err := os.ReadFile("../../../scripts/deploy-oracle.sh")
	if err != nil {
		t.Fatal(err)
	}
	_, guardSQL, found := strings.Cut(string(deployScript), "request_delta_sql=$(cat <<'SQL'\n")
	if !found {
		t.Fatal("release delta guard missing")
	}
	guardSQL, _, found = strings.Cut(guardSQL, "\nSQL\n)")
	if !found {
		t.Fatal("release delta guard boundary missing")
	}
	guardTx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer guardTx.Rollback(ctx)
	var delta, countBefore, countAfter int
	if err = guardTx.QueryRow(ctx, guardSQL).Scan(&delta); err != nil || delta != 0 {
		t.Fatal("already applied migration must not allow a delta", delta, err)
	}
	if _, err = guardTx.Exec(ctx, `DELETE FROM _prisma_migrations WHERE migration_name='202611170002_project_published_massa'`); err != nil {
		t.Fatal(err)
	}
	if err = guardTx.QueryRow(ctx, guardSQL).Scan(&delta); err != nil || delta != 0 {
		t.Fatal("existing common UUID was counted again", delta, err)
	}
	if err = guardTx.QueryRow(ctx, `SELECT count(*) FROM permohonan_layanan`).Scan(&countBefore); err != nil {
		t.Fatal(err)
	}
	if _, err = guardTx.Exec(ctx, `WITH fixture AS (
 INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi)
 SELECT p.v2_batch_id,'kalibrasi',999999,'9000000000000000000',
 jsonb_build_object('id','9000000000000000000','no_order',NULL,'tgl_pendaftaran','2026-11-06','status_tracking_id',3),'VALID'
 FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id RETURNING id)
 INSERT INTO sparta_identitas_versi(publication_id,schema_version,source_table,source_key,source_row_id,laboratorium_id,resolution)
 SELECT a.publication_id,'V2','kalibrasi','9000000000000000000',f.id,l.id,'V2_ONLY'
 FROM fixture f CROSS JOIN sparta_aktif a CROSS JOIN laboratorium l WHERE a.singleton AND l.slug='lab-massa'`); err != nil {
		t.Fatal(err)
	}
	if err = guardTx.QueryRow(ctx, guardSQL).Scan(&delta); err != nil || delta != 1 {
		t.Fatal("missing common request must declare exactly one addition", delta, err)
	}
	if _, err = guardTx.Exec(ctx, `SELECT sparta_project_massa(publication_id) FROM sparta_aktif WHERE singleton`); err != nil {
		t.Fatal(err)
	}
	if err = guardTx.QueryRow(ctx, `SELECT count(*) FROM permohonan_layanan`).Scan(&countAfter); err != nil || countAfter != countBefore+delta {
		t.Fatal("release delta differs from actual projection", err)
	}
	if err = guardTx.QueryRow(ctx, guardSQL).Scan(&delta); err != nil || delta != 0 {
		t.Fatal("replayed projection declared an extra request", delta, err)
	}
}
