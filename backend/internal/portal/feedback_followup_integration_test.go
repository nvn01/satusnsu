package portal

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func feedbackTestID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

type feedbackTestSession struct {
	id, origin string
	cookie     *http.Cookie
}

func feedbackTestUser(t *testing.T, db *pgxpool.Pool, role, lab string, expired bool) feedbackTestSession {
	t.Helper()
	ctx := context.Background()
	v := feedbackTestSession{id: feedbackTestID()}
	_, e := db.Exec(ctx, `INSERT INTO pengguna(id,nama_pengguna,nama_tampilan,status_akun) VALUES($1::uuid,$2,'P04 isolated fixture','ACTIVE')`, v.id, "p04_"+strings.ReplaceAll(v.id, "-", ""))
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a,peran p WHERE a.kode='main-portal' AND p.kode=$2`, v.id, role)
	if e != nil {
		t.Fatal(e)
	}
	if lab != "" {
		_, e = db.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id,berakhir_pada) VALUES($1::uuid,$2::uuid,CASE WHEN $3 THEN current_date-1 ELSE NULL END)`, v.id, lab, expired)
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = db.QueryRow(ctx, `SELECT url_dasar FROM aplikasi WHERE kode='main-portal'`).Scan(&v.origin); e != nil {
		t.Fatal(e)
	}
	token := make([]byte, 32)
	if _, e = rand.Read(token); e != nil {
		t.Fatal(e)
	}
	value := base64.RawURLEncoding.EncodeToString(token)
	sum := sha256.Sum256([]byte(value))
	_, e = db.Exec(ctx, `INSERT INTO sesi_pengguna(pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada) SELECT $1::uuid,id,$2,now()+interval '1 hour' FROM aplikasi WHERE kode='main-portal'`, v.id, hex.EncodeToString(sum[:]))
	if e != nil {
		t.Fatal(e)
	}
	v.cookie = &http.Cookie{Name: "satusnsu_main_session", Value: value}
	return v
}
func feedbackTestCall(h http.Handler, s feedbackTestSession, method, path string, input any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(input)
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	if s.cookie != nil {
		r.AddCookie(s.cookie)
	}
	if method == "POST" {
		r.Header.Set("Origin", s.origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-SatuSNSU-Request", "feedback-followup")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func feedbackExpect(t *testing.T, w *httptest.ResponseRecorder, code int) {
	t.Helper()
	if w.Code != code {
		t.Fatalf("HTTP %d, expected %d: %.200s", w.Code, code, w.Body.String())
	}
}

type feedbackTestList struct {
	Items    []feedbackItem   `json:"items"`
	Cohort   int              `json:"cohortTotal"`
	Total    int              `json:"total"`
	CanEdit  bool             `json:"canEdit"`
	Statuses []feedbackStatus `json:"statuses"`
}

func feedbackReadList(t *testing.T, h http.Handler, s feedbackTestSession, path string) feedbackTestList {
	t.Helper()
	w := feedbackTestCall(h, s, "GET", path, nil)
	feedbackExpect(t, w, 200)
	var v feedbackTestList
	if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	return v
}
func feedbackReadDetail(t *testing.T, h http.Handler, s feedbackTestSession, key string) struct {
	Item    feedbackItem
	History []feedbackEvent
} {
	t.Helper()
	w := feedbackTestCall(h, s, "GET", "/api/feedback-followup/"+key, nil)
	feedbackExpect(t, w, 200)
	var d struct {
		Item    feedbackItem
		History []feedbackEvent
	}
	if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil {
		t.Fatal(e)
	}
	return d
}

func TestIsolatedFeedbackFollowupJourneys(t *testing.T) {
	connection := os.Getenv("FEEDBACK_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, connection)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var name string
	if e = db.QueryRow(ctx, "SELECT current_database()").Scan(&name); e != nil {
		t.Fatal(e)
	}
	if !strings.HasPrefix(name, "p03_test") {
		t.Fatal("Refusing feedback fixtures outside isolated p03_test copy")
	}
	var massa, suhu string
	if e = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&massa); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-SUHU'`).Scan(&suhu); e != nil {
		t.Fatal(e)
	}
	service := feedbackTestUser(t, db, "service_followup_mrb", "", false)
	director := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	lab := feedbackTestUser(t, db, "lab_staff", massa, false)
	expired := feedbackTestUser(t, db, "lab_staff", massa, true)
	otherLab := feedbackTestUser(t, db, "lab_staff", suhu, false)
	h := New("main-portal", db)
	t.Run("source cohorts and least privilege", func(t *testing.T) {
		feedbackExpect(t, feedbackTestCall(h, feedbackTestSession{}, "GET", "/api/feedback-followup", nil), 401)
		for _, v := range []struct {
			s     feedbackTestSession
			count int
			edit  bool
		}{{service, 57, true}, {director, 57, false}, {tk, 39, false}, {deputy, 96, false}, {lab, 14, false}, {otherLab, 6, false}} {
			got := feedbackReadList(t, h, v.s, "/api/feedback-followup?year=2026")
			if got.Cohort != v.count || got.Total != v.count || got.CanEdit != v.edit || got.Statuses[0].Count != v.count {
				t.Fatalf("source/access cohort = %d/%d edit=%v", got.Cohort, got.Total, got.CanEdit)
			}
		}
		feedbackExpect(t, feedbackTestCall(h, expired, "GET", "/api/feedback-followup", nil), 401)
		for _, path := range []string{"/api/feedback-followup?directorate=tk", "/api/feedback-followup?field=suhu", "/api/feedback-followup/export?field=suhu", "/api/table-view?view=services"} {
			feedbackExpect(t, feedbackTestCall(h, service, "GET", path, nil), 403)
		}
		feedbackExpect(t, feedbackTestCall(h, lab, "GET", "/api/feedback-followup?field=panjang", nil), 403)
		empty := feedbackReadList(t, h, director, "/api/feedback-followup?year=2025")
		if empty.Total != 0 {
			t.Fatal("missing feedback year invented")
		}
	})
	source := feedbackReadList(t, h, service, "/api/feedback-followup?field=massa").Items[0]
	key := source.Key
	path := "/api/feedback-followup/" + key + "/events"
	input := feedbackInput{Status: "OPEN", Notes: "Isolated review", AssigneeID: service.id, RequestID: feedbackTestID()}
	t.Run("server controls actor grant origin and closure", func(t *testing.T) {
		feedbackExpect(t, feedbackTestCall(h, director, "POST", path, input), 403)
		feedbackExpect(t, feedbackTestCall(h, lab, "POST", path, input), 403)
		invalid := service
		invalid.origin = "https://outside.invalid"
		feedbackExpect(t, feedbackTestCall(h, invalid, "POST", path, input), 403)
		bad := input
		bad.Status = "DONE"
		bad.Action = "Completed"
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, bad), 400)
		bad = input
		bad.AssigneeID = lab.id
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, bad), 400)
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, map[string]any{"actorId": lab.id, "requestId": feedbackTestID()}), 400)
		detail := feedbackReadDetail(t, h, service, key)
		if detail.Item.Status != "UNTRACKED" || len(detail.History) != 0 {
			t.Fatal("invalid writes created source history")
		}
		feedbackExpect(t, feedbackTestCall(h, otherLab, "GET", "/api/feedback-followup/"+key, nil), 404)
	})
	t.Run("append only reply action close reopen and retry", func(t *testing.T) {
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 201)
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 200)
		altered := input
		altered.Notes = "Changed payload"
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, altered), 409)
		d := feedbackReadDetail(t, h, director, key)
		if d.Item.Revision != 1 || len(d.History) != 1 || d.History[0].Actor.ID != service.id || d.History[0].OccurredOn != "" {
			t.Fatal("actor/date/history semantics failed")
		}
		input.Revision = 1
		input.RequestID = feedbackTestID()
		input.Status = "RESPONDED"
		input.Response = "Reply recorded"
		input.Notes = ""
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 201)
		if feedbackReadDetail(t, h, lab, key).Item.Status != "RESPONDED" {
			t.Fatal("reply not visible to owning laboratory")
		}
		counts := feedbackReadList(t, h, director, "/api/feedback-followup?status=RESPONDED")
		if counts.Total != 1 || counts.Cohort != 57 {
			t.Fatal("status filter changed source denominator")
		}
		var wg sync.WaitGroup
		codes := make(chan int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			v := input
			v.Revision = 2
			v.RequestID = feedbackTestID()
			v.Status = "IN_PROGRESS"
			v.Action = "Isolated action"
			go func() { defer wg.Done(); codes <- feedbackTestCall(h, service, "POST", path, v).Code }()
		}
		wg.Wait()
		close(codes)
		seen := map[int]int{}
		for code := range codes {
			seen[code]++
		}
		if seen[201] != 1 || seen[409] != 1 {
			t.Fatalf("concurrent write protection: %v", seen)
		}
		input.Revision = 3
		input.RequestID = feedbackTestID()
		input.Status = "DONE"
		input.Action = "Completed isolated action"
		input.Evidence = "Private test evidence"
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 201)
		input.Revision = 4
		input.RequestID = feedbackTestID()
		input.Status = "OPEN"
		input.Notes = "Reopened for correction"
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 201)
		d = feedbackReadDetail(t, h, service, key)
		if d.Item.Status != "OPEN" || len(d.History) != 5 || d.History[1].Status != "DONE" {
			t.Fatal("reopen lost earlier closure")
		}
		if _, err := db.Exec(ctx, `UPDATE riwayat_tindak_lanjut_masukan SET catatan='overwrite' WHERE tindak_lanjut_id=(SELECT id FROM tindak_lanjut_masukan WHERE kunci_awal=$1)`, key); err == nil {
			t.Fatal("history overwritable")
		}
		if _, err := db.Exec(ctx, `DELETE FROM sumber_tindak_lanjut_masukan WHERE tindak_lanjut_id=(SELECT id FROM tindak_lanjut_masukan WHERE kunci_awal=$1)`, key); err == nil {
			t.Fatal("source links deletable")
		}
	})
	t.Run("logical duplicates share followup and native identity survives source correction", func(t *testing.T) {
		native := "p04-fixture-" + feedbackTestID()
		_, err := db.Exec(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi)
 SELECT batch_impor_id,lembar_sumber,(SELECT max(x.nomor_baris_sumber)+1 FROM baris_impor x WHERE x.batch_impor_id=r.batch_impor_id AND x.lembar_sumber=r.lembar_sumber),
 jsonb_set(data_mentah,'{id_umpanbalik}',to_jsonb($2::text)),status_validasi FROM baris_impor r WHERE id=$1::bigint`, source.Sources[0].RowID, native)
		if err != nil {
			t.Fatal(err)
		}
		d := feedbackReadDetail(t, h, service, key)
		if len(d.Item.Sources) != 2 || d.Item.Revision != 5 {
			t.Fatal("duplicate source produced a second logical case")
		}
		input.Revision = 5
		input.Status = "NO_ACTION"
		input.Notes = "Isolated no-action reason"
		input.RequestID = feedbackTestID()
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 201)
		_, err = db.Exec(ctx, `UPDATE baris_impor SET data_mentah=jsonb_set(data_mentah,'{attr_kritiksaran}',to_jsonb('=2+3'::text)) WHERE lembar_sumber='tb_umpanbalik' AND data_mentah->>'id_umpanbalik'=ANY($1::text[])`, []string{source.Sources[0].ID, native})
		if err != nil {
			t.Fatal(err)
		}
		d = feedbackReadDetail(t, h, service, key)
		if d.Item.Key != key || d.Item.Comment != "=2+3" || len(d.History) != 6 {
			t.Fatal("source correction detached history")
		}
		got := feedbackReadList(t, h, service, "/api/feedback-followup")
		if got.Total != 57 {
			t.Fatal("logical duplicates inflated cohort")
		}
		_, err = db.Exec(ctx, `UPDATE baris_impor SET data_mentah=jsonb_set(data_mentah,'{attr_kritiksaran}',to_jsonb('Different corrected comment'::text)) WHERE lembar_sumber='tb_umpanbalik' AND data_mentah->>'id_umpanbalik'=$1`, native)
		if err != nil {
			t.Fatal(err)
		}
		feedbackExpect(t, feedbackTestCall(h, service, "GET", "/api/feedback-followup/"+key, nil), 503)
		_, err = db.Exec(ctx, `UPDATE baris_impor SET data_mentah=jsonb_set(data_mentah,'{attr_kritiksaran}',to_jsonb('=2+3'::text)) WHERE lembar_sumber='tb_umpanbalik' AND data_mentah->>'id_umpanbalik'=$1`, native)
		if err != nil {
			t.Fatal(err)
		}
	})
	t.Run("real XLSX contains selected source text and immutable history as plain strings", func(t *testing.T) {
		w := feedbackTestCall(h, lab, "GET", "/api/feedback-followup/export?year=2026&field=massa&q=%3D2%2B3", nil)
		feedbackExpect(t, w, 200)
		f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		rows, err := f.GetRows("Masukan")
		if err != nil || len(rows) != 2 || rows[1][6] != "=2+3" || rows[1][7] != feedbackStatusLabel("NO_ACTION") {
			t.Fatal("filtered workbook disagrees with source/status")
		}
		formula, _ := f.GetCellFormula("Masukan", "G2")
		if formula != "" {
			t.Fatal("source text became executable formula")
		}
		history, err := f.GetRows("Riwayat")
		if err != nil || len(history) != 7 {
			t.Fatal("export omitted event history")
		}
		origins, err := f.GetRows("Sumber")
		if err != nil || len(origins) != 3 {
			t.Fatal("export omitted original source links")
		}
		if value, _ := f.GetCellValue("Masukan", "N2"); value != "" {
			t.Fatal("unknown event date invented in workbook")
		}
	})
	t.Run("live revocation blocks further writes", func(t *testing.T) {
		if _, err := db.Exec(ctx, `UPDATE hak_akses SET aktif=false WHERE pengguna_id=$1::uuid`, service.id); err != nil {
			t.Fatal(err)
		}
		input.RequestID = feedbackTestID()
		input.Revision = 6
		feedbackExpect(t, feedbackTestCall(h, service, "POST", path, input), 401)
	})
}
