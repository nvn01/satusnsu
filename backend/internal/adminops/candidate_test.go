package adminops

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func candidateRequest(t *testing.T, h *Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, e := json.Marshal(body)
	if e != nil {
		t.Fatal(e)
	}
	req := httptest.NewRequest("POST", path, strings.NewReader(string(raw)))
	req.Header.Set("Origin", "https://data.satusnsu.site")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux := http.NewServeMux()
	h.Register(mux)
	mux.ServeHTTP(rec, req)
	return rec
}
func TestIsolatedCandidatePreviewAndIdempotency(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	h.cfg.AdmitHeavy = func(context.Context, int64) (func(), error) { return func() {}, nil }
	source := extractionFixture(t, "INSERT INTO acoustic (id_akustik,attr_name,attr_introduction,attr_link,attr_metode,attr_alat) VALUES (1,'private name','','','','');") + "\n-- " + newID()
	rec := uploadRequest(t, h, "qa-complete.sql", source)
	if rec.Code != 202 {
		t.Fatalf("upload %d", rec.Code)
	}
	var accepted struct {
		Job Job `json:"job"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &accepted) != nil {
		t.Fatal("upload DTO")
	}
	owner := newID()
	claimed, key, e := h.claim(ctx, owner)
	if e != nil || claimed != accepted.Job.ID {
		t.Fatalf("inspection claim %v", e)
	}
	h.inspectJob(ctx, claimed, key, owner)
	request := newID()
	rec = candidateRequest(t, h, "/api/admin-data/imports/"+claimed+"/preview", map[string]string{"requestId": request})
	if rec.Code != 202 {
		t.Fatalf("preview %d %s", rec.Code, rec.Body.String())
	}
	var initial struct {
		Candidate Candidate `json:"candidate"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &initial) != nil || initial.Candidate.ID == "" {
		t.Fatal("candidate DTO")
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `UPDATE sparta_calon SET state='CANCELLED',lease_owner=NULL,lease_until=NULL,cancel_requested=true WHERE creator_id=$1::uuid AND state IN('QUEUED','RUNNING')`, actor.ID)
	})
	rec = candidateRequest(t, h, "/api/admin-data/imports/"+claimed+"/preview", map[string]string{"requestId": request})
	if rec.Code != 200 {
		t.Fatalf("idempotent preview %d", rec.Code)
	}
	cid, e := h.claimCandidate(ctx, owner)
	if e != nil || cid != initial.Candidate.ID {
		t.Fatalf("candidate claim %v", e)
	}
	h.buildCandidate(ctx, cid, owner)
	c, e := h.readCandidate(ctx, cid)
	if e != nil || c.State != "READY" || c.Processed != 1 {
		t.Fatalf("candidate result state=%s processed=%d err=%v message=%v", c.State, c.Processed, e, c.ErrorMessage)
	}
	var rawCount int
	if e = db.QueryRow(ctx, `SELECT count(*) FROM sparta_baris_calon WHERE candidate_id=$1::uuid`, cid).Scan(&rawCount); e != nil || rawCount != 1 {
		t.Fatal("candidate row mismatch", e)
	}
	var active *string
	if e = db.QueryRow(ctx, `SELECT admin_sparta_active_batch()::text`).Scan(&active); e != nil || active != nil {
		t.Fatal("preview changed active source", e)
	}
	mux := http.NewServeMux()
	h.Register(mux)
	read := httptest.NewRecorder()
	mux.ServeHTTP(read, httptest.NewRequest("GET", "/api/admin-data/candidates/"+cid+"/diff?table=acoustic", nil))
	if read.Code != 200 || strings.Contains(read.Body.String(), "private name") {
		t.Fatal("personal data escaped preview")
	}
	if !strings.Contains(read.Body.String(), `"redacted":true`) {
		t.Fatal("missing redaction evidence")
	}
	rec = candidateRequest(t, h, "/api/admin-data/imports/"+claimed+"/preview", map[string]string{"requestId": newID()})
	if rec.Code != 200 {
		t.Fatalf("candidate reuse %d", rec.Code)
	}
	var count int
	_ = db.QueryRow(ctx, `SELECT count(*) FROM sparta_calon WHERE upload_id=$1::uuid`, claimed).Scan(&count)
	if count != 1 {
		t.Fatal("candidate duplicated")
	}
}
