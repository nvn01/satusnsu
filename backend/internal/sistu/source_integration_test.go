package sistu

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestIsolatedDocumentSourceJourneys(t *testing.T) {
	url := os.Getenv("SISTU_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("SISTU_TEST_DATABASE_URL is required")
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil || !strings.HasPrefix(config.ConnConfig.Database, "p02_test") {
		t.Fatal("refusing non-isolated database")
	}
	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var lab, other string
	if err = db.QueryRow(context.Background(), `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(context.Background(), `SELECT id::text FROM laboratorium WHERE id<>$1::uuid LIMIT 1`, lab).Scan(&other); err != nil {
		t.Fatal(err)
	}
	staff := fixture(t, db, "lab_staff", lab, false)
	director := fixture(t, db, "snsu_mrb_director", "", false)
	outsider := fixture(t, db, "lab_staff", other, false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	code(t, call(mux, director, "GET", "/api/sistu/document-sources?lab="+lab, nil), 403)
	code(t, call(mux, outsider, "GET", "/api/sistu/document-sources?lab="+lab, nil), 403)
	created := call(mux, staff, "POST", "/api/sistu/document-sources", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": 0, "name": "Isolated manual source", "provider": "MANUAL", "rootId": "", "active": true})
	code(t, created, 200)
	var source DocumentSource
	if err = json.Unmarshal(created.Body.Bytes(), &source); err != nil || source.ID == "" {
		t.Fatal(created.Body.String())
	}
	// A director grant must not let the same account relabel another lab's
	// source using an owned-lab mutation body.
	multi := fixture(t, db, "lab_staff", lab, false)
	digest := sha256.Sum256([]byte(multi.cookie.Value))
	_, err = db.Exec(context.Background(), `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT s.pengguna_id,a.id,p.id FROM sesi_pengguna s JOIN aplikasi a ON a.id=s.aplikasi_id JOIN peran p ON p.kode='snsu_deputy' WHERE s.hash_token=$1`, hex.EncodeToString(digest[:]))
	if err != nil {
		t.Fatal(err)
	}
	otherCreated := call(mux, outsider, "POST", "/api/sistu/document-sources", map[string]any{"laboratoryId": other, "requestId": testID(), "revision": 0, "name": "Other lab source", "provider": "MANUAL", "rootId": "", "active": true})
	code(t, otherCreated, 200)
	var otherSource DocumentSource
	if err = json.Unmarshal(otherCreated.Body.Bytes(), &otherSource); err != nil {
		t.Fatal(err)
	}
	code(t, call(mux, multi, "PUT", "/api/sistu/document-sources/"+otherSource.ID, map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": otherSource.Revision, "name": "Unauthorized edit", "provider": "MANUAL", "rootId": "", "active": false}), 403)
	var intact string
	if err = db.QueryRow(context.Background(), `SELECT nama FROM sumber_dokumen_sistu WHERE id=$1::uuid`, otherSource.ID).Scan(&intact); err != nil || intact != "Other lab source" {
		t.Fatalf("other lab source changed: %s %v", intact, err)
	}
	book := excelize.NewFile()
	_ = book.SetSheetRow("Sheet1", "A1", &[]string{"Nama Alat", "Nomor Seri", "Merek", "Jadwal Rekalibrasi"})
	serial := testID()
	_ = book.SetSheetRow("Sheet1", "A2", &[]string{"Isolated source device", serial, "Test manufacturer", "2029"})
	buf, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	_ = book.Close()
	uploaded := call(mux, staff, "POST", "/api/sistu/document-sources/"+source.ID+"/upload", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": source.Revision, "fileName": "inventory.xlsx", "content": buf.Bytes()})
	code(t, uploaded, 200)
	listed := call(mux, staff, "GET", "/api/sistu/document-sources/"+source.ID+"/files?lab="+lab, nil)
	code(t, listed, 200)
	var files struct {
		Items  []SourceFile
		Source DocumentSource
	}
	if err = json.Unmarshal(listed.Body.Bytes(), &files); err != nil || len(files.Items) != 1 {
		t.Fatal(listed.Body.String())
	}
	source = files.Source
	captured := call(mux, staff, "POST", "/api/sistu/document-sources/"+source.ID+"/files/"+files.Items[0].ID+"/capture", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": source.Revision, "documentId": ""})
	code(t, captured, 200)
	var capture struct {
		DocumentID string
		VersionID  string
	}
	if err = json.Unmarshal(captured.Body.Bytes(), &capture); err != nil || capture.VersionID == "" {
		t.Fatal(captured.Body.String())
	}
	code(t, call(mux, director, "GET", "/api/sistu/documents/"+capture.DocumentID+"/versions/"+capture.VersionID+"/file", nil), 403)
	previewResponse := call(mux, staff, "POST", "/api/sistu/document-ingestion/preview", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": 0, "versionId": capture.VersionID, "kind": "INVENTORY", "sheet": "Sheet1", "headerRow": 1})
	code(t, previewResponse, 200)
	var preview IngestionPreview
	if err = json.Unmarshal(previewResponse.Body.Bytes(), &preview); err != nil || len(preview.Items) != 1 || preview.Items[0].DueYear != 2029 {
		t.Fatal(previewResponse.Body.String())
	}
	request := testID()
	decision := map[string]any{"laboratoryId": lab, "requestId": request, "revision": 0, "decision": "APPLY", "selectedRows": []int{2}, "allowUpdates": false, "reason": "Reviewed source identity and year-only schedule"}
	applied := call(mux, staff, "POST", "/api/sistu/document-ingestion/"+preview.ID+"/review", decision)
	code(t, applied, 200)
	code(t, call(mux, staff, "POST", "/api/sistu/document-ingestion/"+preview.ID+"/review", decision), 200)
	decision["reason"] = "Different payload on the same key"
	code(t, call(mux, staff, "POST", "/api/sistu/document-ingestion/"+preview.ID+"/review", decision), 409)
	var n int
	if err = db.QueryRow(context.Background(), `SELECT count(*) FROM alat_laboratorium WHERE laboratorium_id=$1::uuid AND nomor_seri=$2`, lab, serial).Scan(&n); err != nil || n != 1 {
		t.Fatalf("idempotency: n=%d err=%v", n, err)
	}
	var dueYear int
	var hasDate bool
	if err = db.QueryRow(context.Background(), `SELECT c.tahun_jatuh_tempo,c.jatuh_tempo_berikutnya IS NOT NULL FROM kalibrasi_alat c JOIN alat_laboratorium a ON a.id=c.alat_laboratorium_id WHERE a.nomor_seri=$1`, serial).Scan(&dueYear, &hasDate); err != nil || dueYear != 2029 || hasDate {
		t.Fatalf("schedule precision: year=%d hasDate=%v err=%v", dueYear, hasDate, err)
	}
}
