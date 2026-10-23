package adminops

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIsolatedIssueHandlingReopensAndDiagnosisIsSanitized(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	code := "TEST_" + strings.ToUpper(strings.ReplaceAll(newID(), "-", ""))
	route := "GET /api/fixture/{id}"
	digest := md5.Sum([]byte("request.error|" + route + "|" + code))
	fingerprint := hex.EncodeToString(digest[:])
	ref := newID()
	secret := "private_sql_or_password_should_not_escape"
	insert := func() string {
		t.Helper()
		tx, e := db.Begin(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback(ctx)
		if e = addEvent(ctx, tx, "", "", "request.error", "FAILED", "request", "Permintaan aplikasi gagal", map[string]any{"code": code, "route": route, "requestId": ref, "password": secret, "sql": secret, "query": secret}); e != nil {
			t.Fatal(e)
		}
		if e = tx.Commit(ctx); e != nil {
			t.Fatal(e)
		}
		var id string
		if e = db.QueryRow(ctx, `SELECT max(id)::text FROM operasi_data_peristiwa WHERE metadata->>'requestId'=$1`, ref).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	first := insert()
	payload := map[string]any{"requestId": newID(), "revision": 0, "lastSeenEvent": first, "status": "resolved", "note": "Synthetic issue was checked", "verification": "Verified fixture request and result"}
	rec := candidateRequest(t, h, "/api/admin-data/issues/"+fingerprint+"/status", payload)
	if rec.Code != 200 {
		t.Fatalf("issue save %d %s", rec.Code, rec.Body.String())
	}
	rec = candidateRequest(t, h, "/api/admin-data/issues/"+fingerprint+"/status", payload)
	if rec.Code != 200 {
		t.Fatal("issue retry was not idempotent")
	}
	items, _, e := h.readIssues(ctx, time.Now().Add(-time.Hour), code, 1, 20)
	if e != nil || len(items) != 1 || items[0].Status != "resolved" {
		t.Fatal("resolved status not read", e)
	}
	insert()
	items, _, e = h.readIssues(ctx, time.Now().Add(-time.Hour), code, 1, 20)
	if e != nil || len(items) != 1 || items[0].Status != "new" || items[0].Count != 2 {
		t.Fatal("new occurrence did not reopen issue", e)
	}
	payload["requestId"] = newID()
	payload["revision"] = 1
	rec = candidateRequest(t, h, "/api/admin-data/issues/"+fingerprint+"/status", payload)
	if rec.Code != 409 {
		t.Fatal("stale evidence was allowed to resolve new failure")
	}
	mux := http.NewServeMux()
	h.Register(mux)
	bundle := httptest.NewRecorder()
	mux.ServeHTTP(bundle, httptest.NewRequest("GET", "/api/admin-data/diagnosis?reference="+fingerprint, nil))
	if bundle.Code != 200 || !strings.Contains(bundle.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal("diagnosis download failed")
	}
	if strings.Contains(bundle.Body.String(), secret) || strings.Contains(bundle.Body.String(), `"password"`) || strings.Contains(bundle.Body.String(), `"sql"`) {
		t.Fatal("sensitive material escaped diagnosis")
	}
	var doc map[string]any
	if json.Unmarshal(bundle.Body.Bytes(), &doc) != nil || doc["containsSourceValues"] != false {
		t.Fatal("diagnosis contract mismatch")
	}
}
func TestDiagnosticMetadataRejectsUnboundedValues(t *testing.T) {
	raw := json.RawMessage(`{"route":"GET /api/item?token=secret","code":"private token","password":"secret","rows":-1,"requestId":"not-a-uuid"}`)
	if got := string(safeDiagnosticMetadata(raw)); got != "{}" {
		t.Fatalf("unsafe metadata retained: %s", got)
	}
}
