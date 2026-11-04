package akip

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

type fixture struct {
	t      *testing.T
	db     *pgxpool.Pool
	mux    *http.ServeMux
	origin string
	tokens map[string]string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dsn := os.Getenv("AKIP_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AKIP_TEST_DATABASE_URL not configured; Oracle isolated database required")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal("invalid isolated database configuration")
	}
	name := cfg.ConnConfig.Database
	ciDatabase := os.Getenv("GITHUB_ACTIONS") == "true" && name == "satusnsu_ci" && (cfg.ConnConfig.Host == "localhost" || cfg.ConnConfig.Host == "127.0.0.1")
	if !ciDatabase && !strings.HasPrefix(name, "akip_test") && !strings.HasPrefix(name, "p02_test") {
		t.Fatal("refusing AKIP tests outside akip_test*/p02_test* database")
	}
	pool, e := pgxpool.NewWithConfig(context.Background(), cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(pool.Close)
	f := &fixture{t: t, db: pool, mux: http.NewServeMux(), tokens: map[string]string{}}
	var appID string
	e = pool.QueryRow(context.Background(), `SELECT id::text,url_dasar FROM aplikasi WHERE kode='main-portal' AND aktif`).Scan(&appID, &f.origin)
	if e != nil || f.origin == "" {
		t.Fatal("isolated database requires the existing main portal application")
	}
	for key, role := range map[string]string{"operator": "akip_operator", "reviewer": "akip_reviewer", "mrb": "snsu_mrb_director", "tk": "snsu_tk_director", "other": "lab_staff"} {
		var user string
		e = pool.QueryRow(context.Background(), `INSERT INTO pengguna(nama_pengguna,nama_tampilan,status_akun)VALUES($1,$2,'ACTIVE')RETURNING id::text`, fmt.Sprintf("akip_test_%s_%d", key, time.Now().UnixNano()), "Isolated AKIP "+key).Scan(&user)
		if e != nil {
			t.Fatal(e)
		}
		tag, e := pool.Exec(context.Background(), `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id)SELECT $1::uuid,$2::uuid,id FROM peran WHERE kode=$3`, user, appID, role)
		if e != nil || tag.RowsAffected() != 1 {
			t.Fatal("missing isolated fixture role", role, e)
		}
		raw := make([]byte, 32)
		if _, e = rand.Read(raw); e != nil {
			t.Fatal(e)
		}
		token := base64.RawURLEncoding.EncodeToString(raw)
		hash := sha256.Sum256([]byte(token))
		_, e = pool.Exec(context.Background(), `INSERT INTO sesi_pengguna(pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada)VALUES($1::uuid,$2::uuid,$3,now()+interval '1 hour')`, user, appID, hex.EncodeToString(hash[:]))
		if e != nil {
			t.Fatal(e)
		}
		f.tokens[key] = token
	}
	Register(f.mux, pool, "main-portal")
	return f
}
func (f *fixture) uuid() string {
	f.t.Helper()
	var id string
	if e := f.db.QueryRow(context.Background(), `SELECT gen_random_uuid()::text`).Scan(&id); e != nil {
		f.t.Fatal(e)
	}
	return id
}
func (f *fixture) callRaw(actor, method, path string, body []byte, contentType string) (int, []byte) {
	f.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.AddCookie(&http.Cookie{Name: "satusnsu_main_session", Value: f.tokens[actor]})
	req.Header.Set("Origin", f.origin)
	req.Header.Set("X-SatuSNSU-Request", "akip")
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}
func (f *fixture) call(actor, method, path string, input any) (int, map[string]any) {
	f.t.Helper()
	var body []byte
	if input != nil {
		body, _ = json.Marshal(input)
	}
	status, raw := f.callRaw(actor, method, path, body, "application/json")
	var result map[string]any
	if e := json.Unmarshal(raw, &result); e != nil {
		f.t.Fatalf("invalid JSON HTTP%d: %s", status, raw)
	}
	return status, result
}
func requireStatus(t *testing.T, status, want int, result any) {
	t.Helper()
	if status != want {
		t.Fatalf("HTTP%d want%d: %+v", status, want, result)
	}
}
func (f *fixture) upload(content []byte) (int, map[string]any) {
	f.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, e := writer.CreateFormFile("file", "akip-test.xlsx")
	if e != nil {
		f.t.Fatal(e)
	}
	part.Write(content)
	for k, v := range map[string]string{"year": "2026", "period": "2026-09", "scope": "MRB"} {
		writer.WriteField(k, v)
	}
	writer.Close()
	status, raw := f.callRaw("operator", "POST", "/api/akip/imports", body.Bytes(), writer.FormDataContentType())
	var result map[string]any
	json.Unmarshal(raw, &result)
	return status, result
}
func exchangeWorkbook(t *testing.T, code string, reported int) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "AKIP")
	header := []any{"kind", "scope", "year", "period", "code", "title", "unit", "target", "reportedValue", "sourceReference"}
	row := []any{"INDICATOR", "MRB", 2026, "2026-09", code, "Isolated imported indicator", "sertifikat", 5, reported, "test fixture cell"}
	f.SetSheetRow("AKIP", "A1", &header)
	f.SetSheetRow("AKIP", "A2", &row)
	buf, e := f.WriteToBuffer()
	if e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}

func TestIsolatedAKIPReviewPublicationAndRoleBoundaries(t *testing.T) {
	f := newFixture(t)
	code := "TEST-" + f.uuid()
	d := Data{Title: "Isolated metric", Code: code, Unit: "sertifikat", Target: ptr(5), ReportedValue: ptr(9), SourceReference: "isolated fixture", Notes: "PRIVATE NOTE not for director"}
	status, created := f.call("operator", "POST", "/api/akip/records", Input{RequestID: f.uuid(), Kind: "INDICATOR", Scope: "MRB", Year: 2026, Period: "2026-09", Data: d})
	requireStatus(t, status, 200, created)
	id := created["id"].(string)
	v1 := created["versionId"].(string)
	status, body := f.call("mrb", "GET", "/api/akip/records", nil)
	requireStatus(t, status, 403, body)
	status, body = f.call("other", "GET", "/api/akip/access", nil)
	requireStatus(t, status, 403, body)
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+v1+"/review", reviewInput{RequestID: f.uuid(), Revision: 1, Decision: "VERIFIED", Note: "Not enough definition"})
	requireStatus(t, status, 400, body)
	d.Value = ptr(0)
	d.DefinitionConfirmed = true
	d.Definition = "Explicit count of completed services"
	d.Basis = "SOURCE_CONFIRMED"
	d.SourceCutoff = "2026-09-30"
	status, updated := f.call("operator", "POST", "/api/akip/records/"+id+"/versions", Input{RequestID: f.uuid(), Revision: 1, Kind: "INDICATOR", Scope: "MRB", Year: 2026, Period: "2026-09", Data: d})
	requireStatus(t, status, 200, updated)
	v2 := updated["versionId"].(string)
	status, body = f.call("operator", "POST", "/api/akip/versions/"+v2+"/review", reviewInput{RequestID: f.uuid(), Revision: 2, Decision: "VERIFIED", Note: "Operator has no review role"})
	requireStatus(t, status, 403, body)
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+v2+"/publish", reviewInput{RequestID: f.uuid(), Revision: 2, Note: "Unreviewed"})
	requireStatus(t, status, 409, body)
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+v2+"/review", reviewInput{RequestID: f.uuid(), Revision: 2, Decision: "VERIFIED", Note: "Definition/source/cutoff checked in isolated fixture"})
	requireStatus(t, status, 200, body)
	publish := reviewInput{RequestID: f.uuid(), Revision: 2, Note: "Isolated publication"}
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+v2+"/publish", publish)
	requireStatus(t, status, 200, body)
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+v2+"/publish", publish)
	requireStatus(t, status, 200, body)
	if body["replayed"] != true {
		t.Fatal("publication retry was not idempotent")
	}
	status, body = f.call("mrb", "GET", "/api/akip/summary?year=2026&period=2026-09", nil)
	requireStatus(t, status, 200, body)
	encoded, _ := json.Marshal(body)
	if bytes.Contains(encoded, []byte("PRIVATE NOTE")) {
		t.Fatal("private draft note escaped director summary")
	}
	found := false
	for _, raw := range body["indicators"].([]any) {
		i := raw.(map[string]any)
		if i["code"] == code {
			found = true
			if i["value"] != float64(0) || i["achievement"] != float64(0) || i["reportedValue"] != nil {
				t.Fatal("published explicit zero or source privacy was lost", i)
			}
		}
	}
	if !found {
		t.Fatal("published metric missing")
	}
	status, body = f.call("tk", "GET", "/api/akip/summary?year=2026&period=2026-09", nil)
	requireStatus(t, status, 200, body)
	encoded, _ = json.Marshal(body)
	if bytes.Contains(encoded, []byte(code)) {
		t.Fatal("MRB metric leaked into TK summary")
	}
	d.Value = ptr(20)
	status, body = f.call("operator", "POST", "/api/akip/records/"+id+"/versions", Input{RequestID: f.uuid(), Revision: 2, Kind: "INDICATOR", Scope: "MRB", Year: 2026, Period: "2026-09", Data: d})
	requireStatus(t, status, 200, body)
	status, body = f.call("mrb", "GET", "/api/akip/summary?year=2026&period=2026-09", nil)
	requireStatus(t, status, 200, body)
	for _, raw := range body["indicators"].([]any) {
		i := raw.(map[string]any)
		if i["code"] == code && i["value"] != float64(0) {
			t.Fatal("unpublished correction replaced a pinned publication", i)
		}
	}
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+v1+"/review", reviewInput{RequestID: f.uuid(), Revision: 3, Decision: "REJECTED", Note: "Stale old version"})
	requireStatus(t, status, 409, body)
	if _, e := f.db.Exec(context.Background(), `UPDATE akip_versi_rekaman SET data='{}'::jsonb WHERE id=$1::uuid`, v2); e == nil {
		t.Fatal("immutable source version could be overwritten")
	}
}

func TestIsolatedAKIPImportIdempotencyAndStalePreview(t *testing.T) {
	f := newFixture(t)
	code := "IMPORT-" + f.uuid()
	content := exchangeWorkbook(t, code, 0)
	status, result := f.upload(content)
	requireStatus(t, status, 201, result)
	batch := result["batch"].(map[string]any)
	id := batch["id"].(string)
	status, result = f.upload(content)
	requireStatus(t, status, 200, result)
	if result["replayed"] != true || result["batch"].(map[string]any)["id"] != id {
		t.Fatal("identical upload created a second batch")
	}
	fileStatus, fileBytes := f.callRaw("operator", "GET", "/api/akip/imports/"+id+"/file", nil, "application/json")
	if fileStatus != 200 || !bytes.Equal(content, fileBytes) {
		t.Fatal("pinned source download differs from uploaded workbook")
	}
	status, result = f.call("mrb", "GET", "/api/akip/imports/"+id+"/file", nil)
	requireStatus(t, status, 403, result)
	status, preview := f.call("operator", "GET", "/api/akip/imports/"+id, nil)
	requireStatus(t, status, 200, preview)
	rows := preview["rows"].([]any)
	if len(rows) != 1 {
		t.Fatal("unexpected candidate count", len(rows))
	}
	row := rows[0].(map[string]any)
	if row["status"] != "NEW" {
		t.Fatal(row)
	}
	apply := applyInput{RequestID: f.uuid(), Revision: 1, SelectedRows: []string{row["id"].(string)}}
	status, result = f.call("operator", "POST", "/api/akip/imports/"+id+"/apply", apply)
	requireStatus(t, status, 200, result)
	status, result = f.call("operator", "POST", "/api/akip/imports/"+id+"/apply", apply)
	requireStatus(t, status, 200, result)
	if result["replayed"] != true {
		t.Fatal("apply retry was not replayed")
	}
	status, result = f.call("operator", "GET", "/api/akip/records?year=2026&scope=MRB&q=Isolated%20imported", nil)
	requireStatus(t, status, 200, result)
	var record map[string]any
	for _, v := range result["rows"].([]any) {
		r := v.(map[string]any)
		if r["data"].(map[string]any)["code"] == code {
			record = r
		}
	}
	if record == nil {
		t.Fatal("applied draft not found")
	}
	if record["state"] != "DRAFT" || record["data"].(map[string]any)["value"] != nil || record["data"].(map[string]any)["reportedValue"] != float64(0) {
		t.Fatal("source zero became official or missing", record)
	}
	status, result = f.upload(exchangeWorkbook(t, code, 1))
	requireStatus(t, status, 201, result)
	changedID := result["batch"].(map[string]any)["id"].(string)
	status, preview = f.call("operator", "GET", "/api/akip/imports/"+changedID, nil)
	requireStatus(t, status, 200, preview)
	changed := preview["rows"].([]any)[0].(map[string]any)
	if changed["status"] != "CHANGED" {
		t.Fatal(changed)
	}
	dataJSON, _ := json.Marshal(record["data"])
	var data Data
	json.Unmarshal(dataJSON, &data)
	data.Notes = "Concurrent edit after import preview"
	status, result = f.call("operator", "POST", "/api/akip/records/"+record["id"].(string)+"/versions", Input{RequestID: f.uuid(), Revision: 1, Kind: "INDICATOR", Scope: "MRB", Year: 2026, Period: "2026-09", Data: data})
	requireStatus(t, status, 200, result)
	status, result = f.call("operator", "POST", "/api/akip/imports/"+changedID+"/apply", applyInput{RequestID: f.uuid(), Revision: 1, SelectedRows: []string{changed["id"].(string)}})
	requireStatus(t, status, 409, result)
	var applied int
	e := f.db.QueryRow(context.Background(), `SELECT count(*)FROM akip_impor_diterapkan d JOIN akip_kandidat_impor k ON k.id=d.kandidat_id JOIN baris_impor x ON x.id=k.baris_id WHERE x.batch_impor_id=$1::uuid`, changedID).Scan(&applied)
	if e != nil || applied != 0 {
		t.Fatal("stale preview partly applied", applied, e)
	}
	status, result = f.call("mrb", "GET", "/api/akip/imports/"+id, nil)
	requireStatus(t, status, 403, result)
}

func TestSuppliedAKIPWorkbookSourceCoverage(t *testing.T) {
	name := os.Getenv("AKIP_TEST_SOURCE_WORKBOOK")
	if name == "" {
		t.Skip("AKIP_TEST_SOURCE_WORKBOOK not configured")
	}
	content, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	rows, _, e := parseWorkbook(content, 2026, "2026-09", "SNSU")
	if e != nil {
		t.Fatal(e)
	}
	monthly, indicators, recalibrations := 0, 0, 0
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Kind == "RECALIBRATION" {
			recalibrations++
		}
		if r.Kind == "INDICATOR" {
			indicators++
		}
		if r.Kind == "SERVICE_RECONCILIATION" && contains(months, r.Sheet) {
			monthly++
			if seen[r.After.Code] {
				t.Fatal("duplicate certificate source key", r.After.Code)
			}
			seen[r.After.Code] = true
			if r.Status != "CONFLICT" {
				t.Fatal("unreconciled monthly source could be applied")
			}
		}
	}
	if monthly != 1930 || indicators != 17 || recalibrations != 32 {
		t.Fatalf("source grain mismatch: %d service rows, %d indicators, %d recalibration instruments", monthly, indicators, recalibrations)
	}
}
