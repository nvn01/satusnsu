package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedCapturedDriveRevocation(t *testing.T) {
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
	var lab string
	if err = db.QueryRow(context.Background(), `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab); err != nil {
		t.Fatal(err)
	}
	drive := installSourceFakeDrive(t, lab)
	staff := fixture(t, db, "lab_staff", lab, false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	created := call(mux, staff, "POST", "/api/sistu/document-sources", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": 0, "name": "Isolated protected Drive", "provider": "DRIVE", "rootId": drive.rootID, "active": true})
	code(t, created, 200)
	var source DocumentSource
	if err = json.Unmarshal(created.Body.Bytes(), &source); err != nil {
		t.Fatal(err)
	}
	code(t, call(mux, staff, "POST", "/api/sistu/document-sources/"+source.ID+"/refresh", Common{LaboratoryID: lab, RequestID: testID(), Revision: source.Revision}), 200)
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
	download := "/api/sistu/documents/" + capture.DocumentID + "/versions/" + capture.VersionID + "/file"
	code(t, call(mux, staff, "GET", download, nil), 200)
	initialPreview := call(mux, staff, "POST", "/api/sistu/document-ingestion/preview", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": 0, "versionId": capture.VersionID, "kind": "METADATA"})
	code(t, initialPreview, 200)
	var preview IngestionPreview
	if err = json.Unmarshal(initialPreview.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	// Leave catalogue READY/AVAILABLE unchanged: live authorization must still
	// deny the cached body after the actual source moved or access was revoked.
	drive.outside = true
	code(t, call(mux, staff, "GET", download, nil), 403)
	code(t, call(mux, staff, "GET", "/api/sistu/document-ingestion/"+preview.ID, nil), 403)
	code(t, call(mux, staff, "POST", "/api/sistu/document-ingestion/preview", map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": 0, "versionId": capture.VersionID, "kind": "METADATA"}), 403)
	drive.outside = false
	drive.revoked = true
	code(t, call(mux, staff, "GET", download, nil), 403)
	drive.revoked = false
	drive.downloadDenied = true
	code(t, call(mux, staff, "GET", download, nil), 403)
	drive.downloadDenied = false
	drive.trashed = true
	code(t, call(mux, staff, "GET", download, nil), 403)
	drive.trashed = false
	drive.shortcut = true
	code(t, call(mux, staff, "GET", download, nil), 403)
	drive.shortcut = false
	code(t, call(mux, staff, "GET", download, nil), 200)
	code(t, call(mux, staff, "PUT", "/api/sistu/document-sources/"+source.ID, map[string]any{"laboratoryId": lab, "requestId": testID(), "revision": source.Revision, "name": source.Name, "provider": "DRIVE", "rootId": source.RootID, "active": false}), 200)
	code(t, call(mux, staff, "GET", download, nil), 403)
	var versions int
	if err = db.QueryRow(context.Background(), `SELECT count(*) FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid`, capture.DocumentID).Scan(&versions); err != nil || versions != 1 {
		t.Fatalf("source access change removed history: %d %v", versions, err)
	}
}
