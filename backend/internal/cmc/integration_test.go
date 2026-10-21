package cmc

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

func newTestID() string {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[:4], value[4:6], value[6:8], value[8:10], value[10:])
}

type testSession struct {
	id          string
	cookie      *http.Cookie
	origin      string
	application string
}

func testUser(t *testing.T, db *pgxpool.Pool, application, role, lab string, expired bool) testSession {
	t.Helper()
	ctx := context.Background()
	user := testSession{application: application}
	user.id = newTestID()
	_, err := db.Exec(ctx, `INSERT INTO pengguna(id,nama_pengguna,nama_tampilan,status_akun) VALUES($1::uuid,$2,'P03 isolated fixture','ACTIVE')`, user.id, "p03_"+strings.ReplaceAll(user.id, "-", ""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id,aktif,berlaku_mulai) SELECT $1::uuid,a.id,p.id,true,now()-interval '1 day' FROM aplikasi a,peran p WHERE a.kode=$2 AND p.kode=$3`, user.id, application, role)
	if err != nil {
		t.Fatal(err)
	}
	if lab != "" {
		_, err = db.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id,berakhir_pada) VALUES($1::uuid,$2::uuid,CASE WHEN $3 THEN current_date-1 ELSE NULL END)`, user.id, lab, expired)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err = db.QueryRow(ctx, `SELECT url_dasar FROM aplikasi WHERE kode=$1`, application).Scan(&user.origin); err != nil {
		t.Fatal(err)
	}
	token := make([]byte, 32)
	if _, err = rand.Read(token); err != nil {
		t.Fatal(err)
	}
	value := base64.RawURLEncoding.EncodeToString(token)
	hash := sha256.Sum256([]byte(value))
	_, err = db.Exec(ctx, `INSERT INTO sesi_pengguna(pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada) SELECT $1::uuid,id,$3,now()+interval '1 hour' FROM aplikasi WHERE kode=$2`, user.id, application, hex.EncodeToString(hash[:]))
	if err != nil {
		t.Fatal(err)
	}
	name := "satusnsu_main_session"
	user.cookie = &http.Cookie{Name: name, Value: value}
	return user
}
func testCall(handler http.Handler, session testSession, method, path string, input any) *httptest.ResponseRecorder {
	var body []byte
	if input != nil {
		body, _ = json.Marshal(input)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	if session.cookie != nil {
		r.AddCookie(session.cookie)
	}
	if method == "POST" {
		r.Header.Set("Origin", session.origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-SatuSNSU-Request", "cmc")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}
func expectCode(t *testing.T, response *httptest.ResponseRecorder, code int) {
	t.Helper()
	if response.Code != code {
		t.Fatalf("HTTP %d, want %d: %s", response.Code, code, response.Body.String())
	}
}
func testInput(lab, identifier, reference string) Input {
	return Input{LaboratoryID: lab, Title: "Isolated CMC fixture", Identifier: identifier, LocalReference: reference, SubmissionKind: "NEW", SubmissionYear: 2025, Status: "RMO_SUBMITTED", StatusText: "RMO submitted", SetsCurrent: true, RequestID: newTestID(), SourceReference: "P03 isolated test document"}
}

func TestIsolatedCMCJourneys(t *testing.T) {
	url := os.Getenv("CMC_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var database string
	if err = db.QueryRow(ctx, "SELECT current_database()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(database, "p03_test") {
		t.Fatal("Refusing mutation tests outside explicitly isolated p03_test database")
	}
	mass := "10000000-0000-4000-8000-000000000002"
	akustik := "10000000-0000-4000-8000-000000000003"
	director := testUser(t, db, "main-portal", "snsu_mrb_director", "", false)
	tk := testUser(t, db, "main-portal", "snsu_tk_director", "", false)
	deputy := testUser(t, db, "main-portal", "snsu_deputy", "", false)
	staff := testUser(t, db, "main-portal", "lab_staff", mass, false)
	expired := testUser(t, db, "main-portal", "lab_staff", mass, true)
	wrongMembership := testUser(t, db, "main-portal", "lab_staff", "", false)
	portal := http.NewServeMux()
	Register(portal, db, "main-portal")
	lab := portal
	var seed result
	var akustikID string
	t.Run("source coverage preserves stock and unknown dates", func(t *testing.T) {
		response := testCall(portal, director, "GET", "/api/cmc", nil)
		expectCode(t, response, 200)
		if err := json.Unmarshal(response.Body.Bytes(), &seed); err != nil {
			t.Fatal(err)
		}
		if seed.Total != 8 || seed.Counts["PUBLISHED"] != 3 || seed.Counts["UNDER_REVIEW"] != 3 || seed.Verified != 3 || seed.WithIdentifier != 3 || len(seed.Incomplete) != 5 {
			t.Fatalf("source counts mismatch: %s", response.Body.String())
		}
		if len(seed.Inventory) != 75 || len(seed.Stock) != 8 || seed.InventoryAsOf == nil {
			t.Fatalf("full KCDB stock/source coverage missing: inventory=%d stock=%d", len(seed.Inventory), len(seed.Stock))
		}
		var total2025, total2026 float64
		for _, row := range seed.Stock {
			if row.Value != nil {
				if row.Year == 2025 {
					total2025 += *row.Value
				}
				if row.Year == 2026 {
					total2026 += *row.Value
				}
			}
		}
		if total2025 != 76 || total2026 != 75 {
			t.Fatal("stock was replaced with submission totals")
		}
		seen := map[string]bool{}
		for _, item := range seed.Inventory {
			if seen[item.Identifier] || item.Status != "PUBLISHED" || item.LaboratoryID == "" || item.Checksum == "" {
				t.Fatal("inventory source/identity invalid")
			}
			seen[item.Identifier] = true
		}
		for _, record := range seed.Records {
			if record.LaboratoryID == akustik {
				akustikID = record.ID
			}
			if record.SubmissionYear != nil && *record.SubmissionYear == 2025 && record.SubmittedAt != nil {
				t.Fatal("year-only source fabricated a date")
			}
			if record.Identifier != nil && len(record.Events) != 3 {
				t.Fatal("official/workbook/report evidence missing")
			}
		}
		response = testCall(portal, director, "GET", "/api/cmc?year=2026", nil)
		var year result
		_ = json.Unmarshal(response.Body.Bytes(), &year)
		if year.Total != 1 || len(year.Incomplete) != 5 {
			t.Fatal("incomplete placeholders counted as submissions")
		}
		if len(year.Inventory) != 75 || len(year.Stock) != 4 {
			t.Fatal("submission year filtered current published inventory or lost stock grain")
		}
		response = testCall(portal, director, "GET", "/api/cmc/insights?lab=massa", nil)
		var ownMass result
		_ = json.Unmarshal(response.Body.Bytes(), &ownMass)
		if len(ownMass.Inventory) != 40 || len(ownMass.Stock) != 2 || ownMass.Total != 7 {
			t.Fatal("mass insight scope mismatch")
		}
	})
	t.Run("read and write grants stay within lab and directorate", func(t *testing.T) {
		expectCode(t, testCall(portal, testSession{}, "GET", "/api/cmc", nil), 401)
		expectCode(t, testCall(portal, testSession{}, "GET", "/api/cmc/export", nil), 401)
		expectCode(t, testCall(portal, testSession{}, "GET", "/api/cmc/insights", nil), 401)
		expectCode(t, testCall(portal, director, "POST", "/api/cmc", testInput(mass, "", "read-only")), 403)
		expectCode(t, testCall(portal, tk, "GET", "/api/cmc?lab=massa", nil), 403)
		expectCode(t, testCall(portal, tk, "GET", "/api/cmc/"+seed.Records[0].ID, nil), 404)
		response := testCall(portal, deputy, "GET", "/api/cmc?directorate=mrb", nil)
		expectCode(t, response, 200)
		response = testCall(lab, staff, "GET", "/api/cmc", nil)
		var own result
		_ = json.Unmarshal(response.Body.Bytes(), &own)
		if own.Total != 7 || len(own.Laboratories) != 1 || !own.Laboratories[0].CanEdit || len(own.Inventory) != 40 {
			t.Fatal("lab grant widened or denied")
		}
		expectCode(t, testCall(lab, staff, "GET", "/api/cmc/"+akustikID, nil), 404)
		expectCode(t, testCall(lab, staff, "GET", "/api/cmc?lab=akustik", nil), 403)
		expectCode(t, testCall(lab, expired, "GET", "/api/cmc", nil), 403)
		expectCode(t, testCall(lab, wrongMembership, "GET", "/api/cmc", nil), 403)
		expectCode(t, testCall(lab, staff, "POST", "/api/cmc", testInput(akustik, "", "other-lab")), 403)
	})
	var created mutation
	input := testInput(mass, "APMP-M-ID-0000TST1-1", "")
	t.Run("create retry and year rollover do not duplicate identity", func(t *testing.T) {
		response := testCall(lab, staff, "POST", "/api/cmc", input)
		expectCode(t, response, 201)
		_ = json.Unmarshal(response.Body.Bytes(), &created)
		response = testCall(lab, staff, "POST", "/api/cmc", input)
		expectCode(t, response, 200)
		var replay mutation
		_ = json.Unmarshal(response.Body.Bytes(), &replay)
		if !replay.Replayed || replay.ID != created.ID {
			t.Fatal("retry created another record")
		}
		changed := input
		changed.Title = "Different payload"
		expectCode(t, testCall(lab, staff, "POST", "/api/cmc", changed), 409)
		changed = input
		changed.RequestID = newTestID()
		changed.SubmissionYear = 2026
		response = testCall(lab, staff, "POST", "/api/cmc", changed)
		expectCode(t, response, 409)
		var conflict map[string]string
		_ = json.Unmarshal(response.Body.Bytes(), &conflict)
		if conflict["existingId"] != created.ID {
			t.Fatal("existing identity was not offered")
		}
	})
	t.Run("concurrent updates preserve actor and optimistic revision", func(t *testing.T) {
		update := Input{ExpectedRevision: 1, RequestID: newTestID(), Status: "UNDER_REVIEW", StatusText: "Under Review", SetsCurrent: true, SourceReference: "P03 test status"}
		other := update
		other.RequestID = newTestID()
		responses := make([]*httptest.ResponseRecorder, 2)
		var wait sync.WaitGroup
		wait.Add(2)
		go func() {
			defer wait.Done()
			responses[0] = testCall(lab, staff, "POST", "/api/cmc/"+created.ID+"/events", update)
		}()
		go func() {
			defer wait.Done()
			responses[1] = testCall(lab, staff, "POST", "/api/cmc/"+created.ID+"/events", other)
		}()
		wait.Wait()
		if !(responses[0].Code == 201 && responses[1].Code == 409 || responses[1].Code == 201 && responses[0].Code == 409) {
			t.Fatalf("concurrency %d/%d", responses[0].Code, responses[1].Code)
		}
		var count int
		var actor string
		if err := db.QueryRow(ctx, `SELECT count(*)::int,min(aktor_id::text) FROM riwayat_status_cmc WHERE kemampuan_cmc_id=$1::uuid`, created.ID).Scan(&count, &actor); err != nil {
			t.Fatal(err)
		}
		if count != 2 || actor != staff.id {
			t.Fatal("history or authenticated actor lost")
		}
		historical := Input{ExpectedRevision: 2, RequestID: newTestID(), Status: "RMO_SUBMITTED", StatusText: "Earlier evidence", SetsCurrent: false, ObservedAsOf: "2025-01-01", SourceReference: "Archived source"}
		expectCode(t, testCall(lab, staff, "POST", "/api/cmc/"+created.ID+"/events", historical), 201)
		response := testCall(lab, staff, "GET", "/api/cmc/"+created.ID, nil)
		var detail struct {
			Record Record `json:"record"`
		}
		_ = json.Unmarshal(response.Body.Bytes(), &detail)
		if detail.Record.current().Status != "UNDER_REVIEW" || detail.Record.Revision != 3 || detail.Record.SubmissionYear == nil || *detail.Record.SubmissionYear != 2025 {
			t.Fatal("history changed year/current status")
		}
		expectCode(t, testCall(lab, staff, "POST", "/api/cmc/"+created.ID+"/events", historical), 200)
	})
	t.Run("different versions remain separate and duplicates race safely", func(t *testing.T) {
		version := input
		version.Identifier = "APMP-M-ID-0000TST1-2"
		version.SubmissionKind = "REVISION"
		version.SubmissionYear = 2026
		version.RequestID = newTestID()
		expectCode(t, testCall(lab, staff, "POST", "/api/cmc", version), 201)
		a := testInput(mass, "APMP-M-ID-0000TST3-1", "")
		b := a
		b.RequestID = newTestID()
		var responses [2]*httptest.ResponseRecorder
		var wait sync.WaitGroup
		wait.Add(2)
		go func() { defer wait.Done(); responses[0] = testCall(lab, staff, "POST", "/api/cmc", a) }()
		go func() { defer wait.Done(); responses[1] = testCall(lab, staff, "POST", "/api/cmc", b) }()
		wait.Wait()
		if !(responses[0].Code == 201 && responses[1].Code == 409 || responses[1].Code == 201 && responses[0].Code == 409) {
			t.Fatal("concurrent duplicate identity accepted")
		}
	})
	t.Run("unknown ID can be linked without changing stable identity", func(t *testing.T) {
		unknown := testInput(mass, "", "local-identity-stable")
		response := testCall(lab, staff, "POST", "/api/cmc", unknown)
		expectCode(t, response, 201)
		var local mutation
		_ = json.Unmarshal(response.Body.Bytes(), &local)
		repeated := unknown
		repeated.RequestID = newTestID()
		repeated.SubmissionYear = 2026
		expectCode(t, testCall(lab, staff, "POST", "/api/cmc", repeated), 409)
		attach := Input{ExpectedRevision: 1, RequestID: newTestID(), Identifier: "APMP-M-ID-0000TST2-1", Status: "RMO_SUBMITTED", StatusText: "ID added from source", SetsCurrent: true, SourceReference: "Official ID evidence"}
		response = testCall(lab, staff, "POST", "/api/cmc/"+local.ID+"/events", attach)
		expectCode(t, response, 201)
		var linked mutation
		_ = json.Unmarshal(response.Body.Bytes(), &linked)
		if linked.ID != local.ID {
			t.Fatal("link created a new identity")
		}
	})
	t.Run("history cannot be rewritten and exports retain blanks", func(t *testing.T) {
		if _, err := db.Exec(ctx, `UPDATE riwayat_status_cmc SET catatan='forbidden' WHERE kemampuan_cmc_id=$1::uuid`, created.ID); err == nil {
			t.Fatal("history update accepted")
		}
		if _, err := db.Exec(ctx, `DELETE FROM riwayat_status_cmc WHERE kemampuan_cmc_id=$1::uuid`, created.ID); err == nil {
			t.Fatal("history deletion accepted")
		}
		response := testCall(portal, director, "GET", "/api/cmc/export?year=2026", nil)
		expectCode(t, response, 200)
		book, err := excelize.OpenReader(bytes.NewReader(response.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer book.Close()
		rows, err := book.GetRows("Pengajuan")
		if err != nil || len(rows) < 2 {
			t.Fatal("export missing")
		}
		if len(book.GetSheetList()) != 5 {
			t.Fatal("history and incomplete source sheets missing")
		}
		response = testCall(portal, director, "GET", "/api/cmc/export?year=2025&q=00000LU4", nil)
		book2, err := excelize.OpenReader(bytes.NewReader(response.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer book2.Close()
		value, _ := book2.GetCellValue("Pengajuan", "H2")
		if value != "" {
			t.Fatal("unknown exact submission date exported as fact")
		}
	})
}
