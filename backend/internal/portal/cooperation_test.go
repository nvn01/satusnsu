package portal

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func coopCall(h http.Handler, s feedbackTestSession, method, path string, input any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(input)
	r := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if s.cookie != nil {
		r.AddCookie(s.cookie)
	}
	if method == "POST" {
		r.Header.Set("Origin", s.origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-SatuSNSU-Request", "cooperation")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func coopFixture(kind, scope string) coopInput {
	v := coopInput{RequestID: feedbackTestID(), Kind: kind, Scope: scope, Reason: "Isolated source fixture", Proofs: []coopProof{}, Data: coopData{Title: "Isolated item", Source: "Private source fixture", State: "DRAFT", Status: coopStatuses[kind][0], Year: 2025}}
	if kind == "AGREEMENT" {
		v.Data.Partner = "Fixture partner " + v.RequestID
		v.Data.Area = "NATIONAL"
	}
	if kind == "REPRESENTATION" {
		v.Data.Person = "Private source person " + v.RequestID
		v.Data.Organization = "APMP"
		v.Data.Committee = "TCM"
	}
	return v
}
func coopListFor(t *testing.T, h http.Handler, s feedbackTestSession, path string) []coopRecord {
	t.Helper()
	w := coopCall(h, s, "GET", path, nil)
	feedbackExpect(t, w, 200)
	var body struct{ Items []coopRecord }
	if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil {
		t.Fatal(e)
	}
	return body.Items
}

func TestCooperationFileValidation(t *testing.T) {
	if _, e := coopFileType("../file.pdf", []byte("%PDF-1.7")); e == nil {
		t.Fatal("unsafe filename accepted")
	}
	if _, e := coopFileType("file.xlsx", []byte("%PDF-1.7")); e == nil {
		t.Fatal("extension mismatch accepted")
	}
	for _, macro := range []bool{false, true} {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for _, name := range []string{"[Content_Types].xml", "xl/workbook.xml"} {
			w, _ := z.Create(name)
			_, _ = w.Write([]byte("<root/>"))
		}
		if macro {
			w, _ := z.Create("xl/vbaProject.bin")
			_, _ = w.Write([]byte("macro"))
		}
		_ = z.Close()
		_, e := coopFileType("file.xlsx", b.Bytes())
		if (e != nil) != macro {
			t.Fatalf("macro=%v error=%v", macro, e)
		}
	}
}
func TestCooperationRequiredEvidence(t *testing.T) {
	for _, kind := range []string{"AGREEMENT", "REPRESENTATION", "ACTIVITY"} {
		v := coopFixture(kind, "SNSU_MRB")
		v.Data.Status = map[string]string{"AGREEMENT": "SIGNED", "REPRESENTATION": "ACTIVE", "ACTIVITY": "COMPLETED"}[kind]
		if e := v.validate(); e == nil {
			t.Fatalf("%s accepted without evidence", kind)
		}
	}
	v := coopFixture("AGREEMENT", "SNSU_MRB")
	v.Data.StartsOn = "2025-02-30"
	if v.validate() == nil {
		t.Fatal("invalid calendar date accepted")
	}
}
func TestCooperationLiteralSearch(t *testing.T) {
	v := coopFixture("AGREEMENT", "SNSU_MRB")
	v.Data.Title = `Mitra <A> "B"`
	for _, q := range []string{`  <A> "B"  `, "partnerNumber"} {
		r := httptest.NewRequest("GET", "/api/cooperation/records", nil)
		query := r.URL.Query()
		query.Set("q", q)
		r.URL.RawQuery = query.Encode()
		items, e := coopFilter([]coopRecord{{Kind: v.Kind, Current: coopVersion{Data: v.Data}}}, r)
		if e != nil {
			t.Fatal(e)
		}
		want := 1
		if q == "partnerNumber" {
			want = 0
		}
		if len(items) != want {
			t.Fatalf("literal search %q returned %d", q, len(items))
		}
	}
}
func TestIsolatedCooperationJourneys(t *testing.T) {
	connection := os.Getenv("COOPERATION_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, connection)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var dbname string
	if e = db.QueryRow(ctx, "SELECT current_database()").Scan(&dbname); e != nil {
		t.Fatal(e)
	}
	if !strings.HasPrefix(dbname, "p02_test") {
		t.Fatal("Refusing fixtures outside isolated p02_test copy")
	}
	// A restored production copy may already contain the initial P06 import.
	// Only these four feature tables are reset, after the isolated-name guard.
	if _, e = db.Exec(ctx, `TRUNCATE bukti_kerja_sama,berkas_kerja_sama,versi_kerja_sama,rekaman_kerja_sama`); e != nil {
		t.Fatal(e)
	}
	var massa string
	if e = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&massa); e != nil {
		t.Fatal(e)
	}
	global := feedbackTestUser(t, db, "cooperation_snsu", "", false)
	mrb := feedbackTestUser(t, db, "cooperation_mrb", "", false)
	tk := feedbackTestUser(t, db, "cooperation_tk", "", false)
	director := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tkDirector := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	lab := feedbackTestUser(t, db, "lab_staff", massa, false)
	service := feedbackTestUser(t, db, "service_followup_mrb", "", false)
	h := New("main-portal", db)
	var oldDigest string
	const invariant = `SELECT md5(string_agg(row_hash,'' ORDER BY row_hash)) FROM (SELECT md5(row_to_json(t)::text) row_hash FROM permohonan_layanan t UNION ALL SELECT md5(row_to_json(t)::text) FROM rincian_layanan t UNION ALL SELECT md5(row_to_json(t)::text) FROM baris_impor t) hashes`
	if e = db.QueryRow(ctx, invariant).Scan(&oldDigest); e != nil {
		t.Fatal(e)
	}
	t.Run("role matrix and cross-module denial", func(t *testing.T) {
		feedbackExpect(t, coopCall(h, feedbackTestSession{}, "GET", "/api/cooperation/summary", nil), 401)
		for _, s := range []feedbackTestSession{director, tkDirector, deputy} {
			feedbackExpect(t, coopCall(h, s, "GET", "/api/cooperation/summary", nil), 200)
			for _, path := range []string{"/api/cooperation/records", "/api/cooperation/files", "/api/cooperation/export"} {
				feedbackExpect(t, coopCall(h, s, "GET", path, nil), 403)
			}
		}
		for _, s := range []feedbackTestSession{lab, service} {
			feedbackExpect(t, coopCall(h, s, "GET", "/api/cooperation/summary", nil), 403)
		}
		feedbackExpect(t, coopCall(h, director, "GET", "/api/cooperation/summary?directorate=tk", nil), 403)
		for _, path := range []string{"/api/analytics/mrb-performance", "/api/feedback-followup", "/api/sistu/workbench", "/api/cmc"} {
			feedbackExpect(t, coopCall(h, global, "GET", path, nil), 403)
		}
	})
	var file coopProof
	t.Run("upload dedup and private download", func(t *testing.T) {
		body := map[string]string{"scope": "SNSU_MRB", "name": "proof.pdf", "content": base64.StdEncoding.EncodeToString([]byte("%PDF-1.7\nIsolated private proof"))}
		w := coopCall(h, global, "POST", "/api/cooperation/files", body)
		feedbackExpect(t, w, 201)
		if e = json.Unmarshal(w.Body.Bytes(), &file); e != nil {
			t.Fatal(e)
		}
		file.Reference = "Page 1"
		replay := coopCall(h, global, "POST", "/api/cooperation/files", body)
		feedbackExpect(t, replay, 201)
		var got coopProof
		_ = json.Unmarshal(replay.Body.Bytes(), &got)
		if got.ID != file.ID {
			t.Fatal("same bytes duplicated")
		}
		feedbackExpect(t, coopCall(h, tk, "GET", "/api/cooperation/files/"+file.ID, nil), 404)
		feedbackExpect(t, coopCall(h, director, "GET", "/api/cooperation/files/"+file.ID, nil), 403)
		download := coopCall(h, mrb, "GET", "/api/cooperation/files/"+file.ID, nil)
		feedbackExpect(t, download, 200)
		if download.Body.String() != "%PDF-1.7\nIsolated private proof" {
			t.Fatal("source bytes changed")
		}
		body["scope"] = "SNSU_TK"
		feedbackExpect(t, coopCall(h, mrb, "POST", "/api/cooperation/files", body), 403)
	})
	agreement := coopFixture("AGREEMENT", "SNSU_MRB")
	agreement.Data.Status = "SIGNED"
	agreement.Data.StartsOn = "2025-12-08"
	agreement.Data.TermMonths = 60
	agreement.Data.Number = "TEST-2025-01"
	agreement.Data.PartnerNumber = "PARTNER-01"
	agreement.Proofs = []coopProof{file}
	agreement.SourceKey = "isolated:p06:one"
	t.Run("source identity replay CSRF and scope", func(t *testing.T) {
		feedbackExpect(t, feedbackTestCall(h, global, "POST", "/api/cooperation/records", agreement), 403)
		feedbackExpect(t, coopCall(h, tk, "POST", "/api/cooperation/records", agreement), 403)
		feedbackExpect(t, coopCall(h, director, "POST", "/api/cooperation/records", agreement), 403)
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", agreement), 201)
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", agreement), 200)
		changed := agreement
		changed.Data.Notes = "Changed retry"
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", changed), 409)
		changed = agreement
		changed.RequestID = feedbackTestID()
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", changed), 409)
		changed = coopFixture("ACTIVITY", "SNSU_TK")
		changed.ParentID = agreement.RequestID
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", changed), 400)
		changed = coopFixture("AGREEMENT", "SNSU_TK")
		changed.Proofs = []coopProof{file}
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", changed), 400)
	})
	t.Run("parallel edits preserve history and evidence", func(t *testing.T) {
		a := agreement
		a.RequestID = feedbackTestID()
		a.Revision = 1
		a.Data.Notes = "Updated evidence-backed record"
		b := a
		b.RequestID = feedbackTestID()
		b.Data.Notes = "Concurrent revision"
		var wg sync.WaitGroup
		results := make(chan int, 2)
		for _, v := range []coopInput{a, b} {
			wg.Add(1)
			go func(input coopInput) {
				defer wg.Done()
				results <- coopCall(h, global, "POST", "/api/cooperation/records/"+agreement.RequestID+"/versions", input).Code
			}(v)
		}
		wg.Wait()
		close(results)
		codes := map[int]int{}
		for c := range results {
			codes[c]++
		}
		if codes[200] != 1 || codes[409] != 1 {
			t.Fatalf("concurrent outcomes %v", codes)
		}
		w := coopCall(h, global, "GET", "/api/cooperation/records/"+agreement.RequestID, nil)
		feedbackExpect(t, w, 200)
		var got struct {
			Record  coopRecord
			History []coopVersion
		}
		_ = json.Unmarshal(w.Body.Bytes(), &got)
		if len(got.History) != 2 || got.Record.Revision != 2 || got.History[1].Data.Number != "TEST-2025-01" || got.History[1].Data.PartnerNumber != "PARTNER-01" || len(got.History[1].Proofs) != 1 {
			t.Fatal("version/evidence identity lost")
		}
		for _, sql := range []string{`UPDATE versi_kerja_sama SET alasan='x' WHERE rekaman_id=$1::uuid`, `DELETE FROM versi_kerja_sama WHERE rekaman_id=$1::uuid`, `UPDATE rekaman_kerja_sama SET cakupan='SNSU_TK' WHERE id=$1::uuid`} {
			if _, err := db.Exec(ctx, sql, agreement.RequestID); err == nil {
				t.Fatal("immutable history/scope changed")
			}
		}
	})
	rep := coopFixture("REPRESENTATION", "SNSU")
	rep.Data.SubjectID = rep.RequestID
	t.Run("one person multiple memberships and no director PII", func(t *testing.T) {
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", rep), 201)
		second := rep
		second.RequestID = feedbackTestID()
		second.Data.Committee = "TCQM"
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", second), 201)
		third := rep
		third.RequestID = feedbackTestID()
		third.Data.SubjectID = third.RequestID
		third.Data.Committee = "HOD"
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", third), 409)
		feedbackExpect(t, coopCall(h, mrb, "POST", "/api/cooperation/records", second), 403)
		if got := coopListFor(t, h, mrb, "/api/cooperation/records"); len(got) != 1 {
			t.Fatalf("MRB private scope=%d", len(got))
		}
		for _, s := range []feedbackTestSession{director, tkDirector, deputy} {
			w := coopCall(h, s, "GET", "/api/cooperation/summary?year=2025", nil)
			feedbackExpect(t, w, 200)
			var summary struct {
				Representation struct {
					People         int
					Memberships    []coopCount
					UnknownCurrent int
				}
				SharedRecords int
				Terms         []struct {
					End        string
					DerivedEnd bool
				}
			}
			_ = json.Unmarshal(w.Body.Bytes(), &summary)
			if summary.Representation.People != 1 || len(summary.Representation.Memberships) != 2 || summary.Representation.UnknownCurrent != 2 || summary.SharedRecords != 2 {
				t.Fatalf("invalid distinct/shared metrics: %s", w.Body.String())
			}
			if strings.Contains(w.Body.String(), rep.Data.Person) || strings.Contains(w.Body.String(), rep.Data.Source) || strings.Contains(w.Body.String(), file.Checksum) || strings.Contains(w.Body.String(), "subjectId") {
				t.Fatal("director summary leaked private record")
			}
			if s.id == director.id && (len(summary.Terms) != 1 || summary.Terms[0].End != "2030-12-08" || !summary.Terms[0].DerivedEnd) {
				t.Fatal("nominal end date not correctly labelled derived")
			}
		}
		w := coopCall(h, director, "GET", "/api/cooperation/summary?year=2026", nil)
		feedbackExpect(t, w, 200)
		var year struct{ Representation struct{ People int } }
		_ = json.Unmarshal(w.Body.Bytes(), &year)
		if year.Representation.People != 0 {
			t.Fatal("2025 snapshot silently became 2026 appointment")
		}
	})
	t.Run("activity evidence and archive restoration", func(t *testing.T) {
		v := coopFixture("ACTIVITY", "SNSU_MRB")
		v.ParentID = agreement.RequestID
		v.Data.Status = "COMPLETED"
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", v), 400)
		v.Data.PIC = "Private PIC"
		v.Data.Result = "Measured result"
		v.Data.EndsOn = "2026-01-02"
		v.Proofs = []coopProof{file}
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", v), 201)
		id := v.RequestID
		v.RequestID = feedbackTestID()
		v.Revision = 1
		v.Data.State = "ARCHIVED"
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records/"+id+"/versions", v), 200)
		if rows := coopListFor(t, h, global, "/api/cooperation/records?kind=ACTIVITY"); len(rows) != 0 {
			t.Fatal("archive in default list")
		}
		if rows := coopListFor(t, h, global, "/api/cooperation/records?kind=ACTIVITY&state=ALL"); len(rows) != 1 {
			t.Fatal("archive unavailable for restoration")
		}
		v.RequestID = feedbackTestID()
		v.Revision = 2
		v.Data.State = "RECORDED"
		v.Data.Title = "=SUM(1,2)"
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records/"+id+"/versions", v), 200)
		w := coopCall(h, global, "GET", "/api/cooperation/export?kind=ACTIVITY", nil)
		feedbackExpect(t, w, 200)
		f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		rows, _ := f.GetRows("Rekaman")
		history, _ := f.GetRows("Riwayat")
		proofs, _ := f.GetRows("Bukti")
		if len(rows) != 2 || len(history) != 4 || len(proofs) != 4 {
			t.Fatalf("export counts %d/%d/%d", len(rows), len(history), len(proofs))
		}
		for sheet, want := range map[string]string{"Rekaman": "A1:AD2", "Riwayat": "A1:AD4", "Bukti": "A1:G4", "Definisi": "A1:B9"} {
			bounds, err := f.GetSheetDimension(sheet)
			if err != nil || bounds != want {
				t.Fatalf("streaming-reader bounds for %s: %s, %v", sheet, bounds, err)
			}
		}
		formula, _ := f.GetCellFormula("Rekaman", "F2")
		literal, _ := f.GetCellValue("Rekaman", "F2")
		if formula != "" || literal != "=SUM(1,2)" {
			t.Fatal("export converted source text into formula")
		}
	})
	t.Run("representation-linked activity belongs to international context", func(t *testing.T) {
		v := coopFixture("ACTIVITY", "SNSU")
		v.ParentID = rep.RequestID
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", v), 201)
		w := coopCall(h, director, "GET", "/api/cooperation/summary?area=INTERNATIONAL", nil)
		feedbackExpect(t, w, 200)
		var summary struct{ Activities []coopCount }
		_ = json.Unmarshal(w.Body.Bytes(), &summary)
		if len(summary.Activities) != 1 || summary.Activities[0].Count != 1 {
			t.Fatal("representation activity missing from international projection")
		}
	})
	t.Run("revoked grant denies mutation", func(t *testing.T) {
		if _, e = db.Exec(ctx, `UPDATE hak_akses SET aktif=false WHERE pengguna_id=$1::uuid`, global.id); e != nil {
			t.Fatal(e)
		}
		feedbackExpect(t, coopCall(h, global, "POST", "/api/cooperation/records", coopFixture("AGREEMENT", "SNSU_MRB")), 401)
	})
	var after string
	if e = db.QueryRow(ctx, invariant).Scan(&after); e != nil {
		t.Fatal(e)
	}
	if after != oldDigest {
		t.Fatal("existing SPARTA/canonical data changed")
	}
}
