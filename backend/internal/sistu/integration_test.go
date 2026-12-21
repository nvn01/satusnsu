package sistu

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
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func testID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

type session struct {
	cookie *http.Cookie
	origin string
}

func fixture(t *testing.T, db *pgxpool.Pool, role, lab string, expired bool) session {
	t.Helper()
	ctx := context.Background()
	id := testID()
	_, err := db.Exec(ctx, `INSERT INTO pengguna(id,nama_pengguna,nama_tampilan,status_akun) VALUES($1::uuid,$2,'P02 isolated fixture','ACTIVE');`, id, "p02_"+strings.ReplaceAll(id, "-", ""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a,peran p WHERE a.kode='main-portal' AND p.kode=$2`, id, role)
	if err != nil {
		t.Fatal(err)
	}
	if lab != "" {
		_, err = db.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id,berakhir_pada) VALUES($1::uuid,$2::uuid,CASE WHEN $3 THEN current_date-1 ELSE NULL END)`, id, lab, expired)
		if err != nil {
			t.Fatal(err)
		}
	}
	token := make([]byte, 32)
	_, _ = rand.Read(token)
	value := base64.RawURLEncoding.EncodeToString(token)
	hash := sha256.Sum256([]byte(value))
	_, err = db.Exec(ctx, `INSERT INTO sesi_pengguna(pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada) SELECT $1::uuid,id,$2,now()+interval '1 hour' FROM aplikasi WHERE kode='main-portal'`, id, hex.EncodeToString(hash[:]))
	if err != nil {
		t.Fatal(err)
	}
	var origin string
	if err = db.QueryRow(ctx, `SELECT url_dasar FROM aplikasi WHERE kode='main-portal'`).Scan(&origin); err != nil {
		t.Fatal(err)
	}
	return session{cookie: &http.Cookie{Name: "satusnsu_main_session", Value: value}, origin: origin}
}
func call(handler http.Handler, s session, method, path string, input any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(input)
	r := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if s.cookie != nil {
		r.AddCookie(s.cookie)
	}
	if method == "POST" || method == "PUT" {
		r.Header.Set("Origin", s.origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-SatuSNSU-Request", "sistu")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}
func code(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("HTTP %d, want %d: %s", w.Code, want, w.Body.String())
	}
}
func mutationID(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var m Mutation
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || m.ID == "" {
		t.Fatal(w.Body.String())
	}
	return m.ID
}

func TestIsolatedSistuJourneys(t *testing.T) {
	url := os.Getenv("SISTU_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || !strings.HasPrefix(name, "p02_test") {
		t.Fatal("Refusing mutation tests outside p02_test database")
	}
	var mass, other string
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&mass); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	pic := fixture(t, db, "lab_staff", mass, false)
	foreign := fixture(t, db, "lab_staff", other, false)
	director := fixture(t, db, "snsu_mrb_director", "", false)
	expired := fixture(t, db, "lab_staff", mass, true)
	service := fixture(t, db, "service_followup_mrb", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	// CI creates laboratories after the data migrations. Seed the two options
	// this journey uses in the isolated database before comparing projections.
	if _, err := db.Exec(ctx, `INSERT INTO sub_lingkup_laboratorium(laboratorium_id,kode,nama,referensi_sumber)
 VALUES ($1::uuid,'massa','Massa','P02 isolated fixture'), ($1::uuid,'tekanan','Tekanan','P02 isolated fixture')
 ON CONFLICT (laboratorium_id,kode) DO NOTHING`, mass); err != nil {
		t.Fatal(err)
	}
	asset := AssetInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Name: "P02 isolated comparator", Serial: "P02-" + testID(), Manufacturer: "Isolated fixture", State: "DRAFT", Fields: []string{"Massa"}, Source: "P02 isolated source"}
	t.Run("authentication and read-only roles", func(t *testing.T) {
		for _, path := range []string{"/api/sistu", "/api/sistu/assets", "/api/sistu/documents", "/api/sistu/assets/export"} {
			code(t, call(mux, session{}, "GET", path, nil), 401)
		}
		code(t, call(mux, expired, "GET", "/api/sistu", nil), 403)
		code(t, call(mux, service, "GET", "/api/sistu", nil), 403)
		code(t, call(mux, director, "POST", "/api/sistu/assets", asset), 403)
		code(t, call(mux, pic, "GET", "/api/sistu?lab="+other, nil), 403)
		bad := pic
		bad.origin = "https://untrusted.invalid"
		code(t, call(mux, bad, "POST", "/api/sistu/assets", asset), 403)
	})
	w := call(mux, pic, "POST", "/api/sistu/assets", asset)
	code(t, w, 201)
	assetID := mutationID(t, w)
	path := "/api/sistu/assets/" + assetID
	revision := func() int {
		var v int
		if err := db.QueryRow(ctx, `SELECT revisi FROM alat_laboratorium WHERE id=$1::uuid`, assetID).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	t.Run("idempotency and duplicate identity", func(t *testing.T) {
		w = call(mux, pic, "POST", "/api/sistu/assets", asset)
		code(t, w, 200)
		if mutationID(t, w) != assetID || !strings.Contains(w.Body.String(), `"replayed":true`) {
			t.Fatal(w.Body.String())
		}
		changed := asset
		changed.Name = "Changed retry"
		code(t, call(mux, pic, "POST", "/api/sistu/assets", changed), 409)
		changed = asset
		changed.RequestID = testID()
		w = call(mux, pic, "POST", "/api/sistu/assets", changed)
		code(t, w, 409)
		if !strings.Contains(w.Body.String(), assetID) {
			t.Fatal("missing duplicate drill-down")
		}
	})
	t.Run("isolation and condition unknown", func(t *testing.T) {
		code(t, call(mux, foreign, "GET", path, nil), 404)
		code(t, call(mux, director, "GET", path, nil), 403)
		var state *string
		if err = db.QueryRow(ctx, `SELECT status::text FROM alat_laboratorium WHERE id=$1::uuid`, assetID).Scan(&state); err != nil || state != nil {
			t.Fatal("unknown condition became ACTIVE")
		}
		changed := asset
		changed.RequestID = testID()
		changed.Revision = 1
		code(t, call(mux, foreign, "PUT", path, changed), 403)
	})
	t.Run("year-only calibration and stale revision", func(t *testing.T) {
		c := CalibrationInput{Common: Common{LaboratoryID: mass, Revision: revision(), RequestID: testID()}, CalibratedYear: 2025, DueYear: 2027, Source: "P02 isolated year-only source", Certificate: "P02-CERT"}
		code(t, call(mux, pic, "POST", path+"/calibrations", c), 201)
		var date *string
		var year int
		if err = db.QueryRow(ctx, `SELECT jatuh_tempo_berikutnya::text,tahun_jatuh_tempo FROM kalibrasi_alat WHERE alat_laboratorium_id=$1::uuid ORDER BY dibuat_pada DESC LIMIT 1`, assetID).Scan(&date, &year); err != nil || date != nil || year != 2027 {
			t.Fatal("year-only date fabricated")
		}
		c.RequestID = testID()
		code(t, call(mux, pic, "POST", path+"/calibrations", c), 409)
		c.Revision = revision()
		c.DueAt = "2027-01-01"
		code(t, call(mux, pic, "POST", path+"/calibrations", c), 400)
	})
	t.Run("multifunction device retains independent schedules", func(t *testing.T) {
		for _, v := range []CalibrationInput{
			{Common: Common{LaboratoryID: mass, RequestID: testID()}, Function: "Thermohigrometer", CalibratedYear: 2026, DueAt: "2028-04-09", Certificate: "P02-RH", Source: "P02 isolated multifunction source"},
			{Common: Common{LaboratoryID: mass, RequestID: testID()}, Function: "Barometer", CalibratedYear: 2026, DueAt: "2028-01-15", Certificate: "P02-P", Source: "P02 isolated multifunction source"},
		} {
			v.Revision = revision()
			code(t, call(mux, pic, "POST", path+"/calibrations", v), 201)
		}
		w := call(mux, pic, "GET", path, nil)
		code(t, w, 200)
		var detail struct {
			Item Asset `json:"item"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
		if len(detail.Item.Schedules) != 3 {
			t.Fatalf("independent function schedules lost: %s", w.Body.String())
		}
		w = call(mux, pic, "GET", "/api/sistu/assets/export?q=P02%20isolated%20comparator", nil)
		code(t, w, 200)
		book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer book.Close()
		cell, _ := book.GetCellValue("Data", "M2")
		if !strings.Contains(cell, "Thermohigrometer: 2028-04-09") || !strings.Contains(cell, "Barometer: 2028-01-15") {
			t.Fatal("multifunction export flattened: " + cell)
		}
	})
	t.Run("concurrent edits retain one revision", func(t *testing.T) {
		left, right := asset, asset
		left.Common = Common{LaboratoryID: mass, Revision: revision(), RequestID: testID()}
		right.Common = Common{LaboratoryID: mass, Revision: left.Revision, RequestID: testID()}
		left.Notes = "left"
		right.Notes = "right"
		responses := make(chan int, 2)
		var wg sync.WaitGroup
		for _, v := range []AssetInput{left, right} {
			wg.Add(1)
			go func(input AssetInput) { defer wg.Done(); responses <- call(mux, pic, "PUT", path, input).Code }(v)
		}
		wg.Wait()
		close(responses)
		counts := map[int]int{}
		for status := range responses {
			counts[status]++
		}
		if counts[200] != 1 || counts[409] != 1 {
			t.Fatalf("concurrent edits: %v", counts)
		}
	})
	document := DocumentInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Title: "P02 isolated document", Kind: "RECORD", Fields: []string{"Tekanan"}, State: "DRAFT", Source: "P02 isolated file", FileName: "isolated.pdf", Content: []byte("%PDF-1.4\nP02 fixture\n"), IssuedYear: 2025, AssetID: assetID}
	w = call(mux, pic, "POST", "/api/sistu/documents", document)
	code(t, w, 201)
	documentID := mutationID(t, w)
	docPath := "/api/sistu/documents/" + documentID
	t.Run("filter options use the same grants without aggregate payloads", func(t *testing.T) {
		url := "/api/sistu/summary?projection=options&lab=" + mass
		code(t, call(mux, foreign, "GET", url, nil), 403)
		code(t, call(mux, pic, "GET", url+"&subscope=foreign", nil), 400)
		code(t, call(mux, pic, "GET", "/api/sistu/summary?projection=invalid", nil), 400)
		summary := call(mux, director, "GET", "/api/sistu/subscopes?lab="+mass+"&year=0", nil)
		code(t, summary, 200)
		var full struct{ Options json.RawMessage }
		if err := json.Unmarshal(summary.Body.Bytes(), &full); err != nil {
			t.Fatal(err)
		}
		for _, user := range []session{pic, director} {
			response := call(mux, user, "GET", url, nil)
			code(t, response, 200)
			var result struct {
				Laboratories []Lab
				Subscopes    map[string]json.RawMessage
			}
			err := json.Unmarshal(response.Body.Bytes(), &result)
			if err != nil || len(result.Laboratories) == 0 || len(result.Subscopes) != 1 ||
				len(full.Options) <= 2 || !bytes.Equal(full.Options, result.Subscopes["options"]) || strings.Contains(response.Body.String(), assetID) {
				t.Fatal("choice projection differs from authorized summary")
			}
		}
	})
	t.Run("catalog projections retain access checks and skip unrelated registers", func(t *testing.T) {
		for _, catalog := range []string{"", "access", "assets", "documents"} {
			url := "/api/sistu?lab=" + mass + "&catalog=" + catalog
			response := call(mux, pic, "GET", url, nil)
			code(t, response, 200)
			var result struct {
				Laboratories []Lab
				Assets       []Asset
				Documents    []Document
			}
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			wantAssets := catalog == "" || catalog == "assets"
			wantDocuments := catalog == "" || catalog == "documents"
			if len(result.Laboratories) == 0 || result.Assets == nil || result.Documents == nil ||
				(len(result.Assets) > 0) != wantAssets || (len(result.Documents) > 0) != wantDocuments {
				t.Fatalf("invalid register projection %q", catalog)
			}
			code(t, call(mux, foreign, "GET", url, nil), 403)
			code(t, call(mux, director, "GET", url, nil), 403)
		}
		code(t, call(mux, pic, "GET", "/api/sistu?catalog=invalid", nil), 400)
		code(t, call(mux, foreign, "GET", path, nil), 404)
		code(t, call(mux, foreign, "GET", docPath, nil), 404)
	})
	t.Run("register choices include only fields from the other authorized register", func(t *testing.T) {
		for _, tc := range []struct {
			catalog, scope, field string
			present               bool
		}{
			{"assets", "", "Tekanan", true}, {"documents", "", "Massa", true},
			{"assets", "massa", "Tekanan", false}, {"documents", "tekanan", "Massa", false},
		} {
			url := "/api/sistu?lab=" + mass + "&catalog=" + tc.catalog + "&includeRelatedFields=1&subscope=" + tc.scope
			response := call(mux, pic, "GET", url, nil)
			code(t, response, 200)
			var result struct{ RelatedFields []string }
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.RelatedFields == nil ||
				slices.Contains(result.RelatedFields, tc.field) != tc.present {
				t.Fatal("unexpected field choices", tc, result, err)
			}
			code(t, call(mux, foreign, "GET", url, nil), 403)
		}
	})
	t.Run("first register page preserves scoped totals and both field lists", func(t *testing.T) {
		for _, catalog := range []string{"assets", "documents"} {
			url := "/api/sistu?lab=" + mass + "&firstPage=1&catalog=" + catalog
			code(t, call(mux, foreign, "GET", url, nil), 403)
			code(t, call(mux, director, "GET", url, nil), 403)
			for _, scope := range []string{"", "massa", "tekanan"} {
				response := call(mux, pic, "GET", url+"&subscope="+scope, nil)
				code(t, response, 200)
				var page registerPage
				if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
					t.Fatal(err)
				}
				want := catalog == "assets" && scope != "tekanan" || catalog == "documents" && scope != "massa"
				if (page.Total > 0) != want || len(page.Assets)+len(page.Documents) != min(page.Total, 20) ||
					page.Assets == nil || page.Documents == nil ||
					slices.Contains(page.RelatedFields, "Massa") != (scope != "tekanan") ||
					slices.Contains(page.RelatedFields, "Tekanan") != (scope != "massa") {
					t.Fatalf("unexpected %s page for %q, total %d, fields %v", catalog, scope, page.Total, page.RelatedFields)
				}
			}
		}
		code(t, call(mux, pic, "GET", "/api/sistu?lab="+mass+"&firstPage=1&catalog=access", nil), 400)
		search := "/api/sistu?lab=" + mass + "&registerPage=1&catalog=assets&q=P02"
		code(t, call(mux, foreign, "GET", search, nil), 403)
		for _, scope := range []string{"massa", "tekanan"} {
			response := call(mux, pic, "GET", search+"&subscope="+scope, nil)
			code(t, response, 200)
			var result registerPage
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || (result.Total > 0) != (scope == "massa") {
				t.Fatal("asset search crossed a subscope", scope, err)
			}
		}
		for _, tc := range []struct {
			query string
			id    string
		}{
			{"assets&field=Massa&due=exact&q=SN+" + asset.Serial, assetID},
			{"documents&field=Tekanan&kind=RECORD&q=isolated.pdf", documentID},
			{"documents&q=P02+isolated+file", documentID},
		} {
			response := call(mux, pic, "GET", "/api/sistu?lab="+mass+"&registerPage=99&catalog="+tc.query, nil)
			code(t, response, 200)
			var result registerPage
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Total != 1 || result.Page != 1 {
				t.Fatal("scoped search did not match the schedule or document evidence", tc.query, result.Total, err)
			}
			if len(result.Assets) == 1 && result.Assets[0].ID == tc.id && len(result.Assets[0].Schedules) > 0 {
				continue
			}
			if len(result.Documents) != 1 || result.Documents[0].ID != tc.id || result.Documents[0].Latest == nil {
				t.Fatal("search did not return the complete visible record", tc.query)
			}
		}
		for _, catalog := range []string{"assets", "documents"} {
			url := "/api/sistu?lab=" + mass + "&catalog=" + catalog + "&registerPage=2"
			code(t, call(mux, foreign, "GET", url, nil), 403)
			code(t, call(mux, director, "GET", url, nil), 403)
			code(t, call(mux, pic, "GET", url+"&firstPage=1", nil), 400)
			code(t, call(mux, pic, "GET", url+"&registerPage=3", nil), 400)
			response := call(mux, pic, "GET", url, nil)
			code(t, response, 200)
			var result registerPage
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Page != 1 || result.Total != 1 {
				t.Fatal("expected a stale link to return the only available page", result.Page, result.Total, err)
			}
		}
	})
	t.Run("scoped register pages have stable ordering and no gaps", func(t *testing.T) {
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		var ids []string
		err = tx.QueryRow(ctx, `WITH docs AS (
			INSERT INTO dokumen_laboratorium(laboratorium_id,judul,jenis,status_rekaman,revisi,lingkup_penggunaan)
			SELECT $1::uuid, 'Repeated title', 'REFERENCE', 'DRAFT', 1, ARRAY['Tekanan']::text[]
			FROM generate_series(1,41) RETURNING id
		) SELECT array_agg(id::text ORDER BY id) FROM docs`, mass).Scan(&ids)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		request := httptest.NewRequest("GET", "/api/sistu", nil).WithContext(ctx)
		for i, requested := range []int{1, 2, 999} {
			page, err := loadRegisterPage(request, tx, "documents", requested, nil, []string{mass}, []string{}, ids)
			if err != nil || page.Total != 41 || page.Page != i+1 || len(page.Documents) != min(20, 41-i*20) {
				t.Fatal("wrong page", requested, page.Page, page.Total, len(page.Documents), err)
			}
			for _, doc := range page.Documents {
				got = append(got, doc.ID)
			}
		}
		if !slices.Equal(got, ids) {
			t.Fatal("paging lost, repeated or reordered records")
		}
		request.URL.RawQuery = "q=REPEATED&kind=REFERENCE"
		page, err := loadRegisterPage(request, tx, "documents", 3, nil, []string{mass}, []string{}, ids)
		if err != nil || page.Total != 41 || len(page.Documents) != 1 || page.Documents[0].ID != ids[40] {
			t.Fatal("filtered search did not return the final document", err)
		}
		request.URL.RawQuery = "q=REPEATED&kind=RECORD"
		page, err = loadRegisterPage(request, tx, "documents", 3, nil, []string{mass}, []string{}, ids)
		if err != nil || page.Total != 0 || page.Page != 1 || len(page.Documents) != 0 || !slices.Contains(page.RelatedFields, "Tekanan") {
			t.Fatal("empty search lost the available filters", err)
		}
	})
	t.Run("document choices preserve scope without file metadata", func(t *testing.T) {
		url := "/api/sistu?catalog=document-options&lab=" + mass
		code(t, call(mux, foreign, "GET", url, nil), 403)
		code(t, call(mux, director, "GET", url, nil), 403)
		for _, scope := range []string{"", "tekanan", "massa"} {
			response := call(mux, pic, "GET", url+"&subscope="+scope, nil)
			code(t, response, 200)
			body := response.Body.String()
			if strings.Contains(body, documentID) != (scope != "massa") ||
				strings.Contains(body, "checksum") || strings.Contains(body, "sourceUrl") || strings.Contains(body, "fileName") {
				t.Fatal("document option scope or projection changed", scope)
			}
		}
	})
	t.Run("one upload links to asset and file download", func(t *testing.T) {
		w = call(mux, pic, "GET", path, nil)
		code(t, w, 200)
		if !strings.Contains(w.Body.String(), documentID) {
			t.Fatal("asset link missing")
		}
		var version string
		if err = db.QueryRow(ctx, `SELECT id::text FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid`, documentID).Scan(&version); err != nil {
			t.Fatal(err)
		}
		file := docPath + "/versions/" + version + "/file"
		w = call(mux, pic, "GET", file, nil)
		code(t, w, 200)
		if !bytes.Equal(w.Body.Bytes(), document.Content) || !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
			t.Fatal("download differs from uploaded evidence")
		}
		code(t, call(mux, foreign, "GET", file, nil), 404)
		code(t, call(mux, director, "GET", file, nil), 403)
		var count int
		_ = db.QueryRow(ctx, `SELECT count(*) FROM riwayat_sistu WHERE alat_id=$1::uuid AND jenis='DOCUMENT_LINKED'`, assetID).Scan(&count)
		if count != 1 {
			t.Fatal("link history missing")
		}
	})
	t.Run("identical bytes are not uploaded again", func(t *testing.T) {
		copy := document
		copy.RequestID = testID()
		copy.AssetID = ""
		w = call(mux, pic, "POST", "/api/sistu/documents", copy)
		code(t, w, 409)
		if !strings.Contains(w.Body.String(), documentID) {
			t.Fatal("existing evidence not linked")
		}
		copy.LaboratoryID = other
		copy.RequestID = testID()
		code(t, call(mux, foreign, "POST", "/api/sistu/documents", copy), 201)
	})
	t.Run("new version retains original and becomes draft", func(t *testing.T) {
		next := document
		next.AssetID = ""
		next.Revision = 1
		next.RequestID = testID()
		next.Content = []byte("%PDF-1.4\nP02 replacement\n")
		next.VersionLabel = "Revisi 2"
		code(t, call(mux, pic, "POST", docPath+"/versions", next), 201)
		var count int
		_ = db.QueryRow(ctx, `SELECT count(*) FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid`, documentID).Scan(&count)
		if count != 2 {
			t.Fatal("version was overwritten")
		}
		if _, err = db.Exec(ctx, `UPDATE versi_dokumen_laboratorium SET label_versi='overwrite' WHERE dokumen_id=$1::uuid`, documentID); err == nil {
			t.Fatal("version update allowed")
		}
		if _, err = db.Exec(ctx, `DELETE FROM riwayat_sistu WHERE dokumen_id=$1::uuid`, documentID); err == nil {
			t.Fatal("event delete allowed")
		}
	})
	t.Run("cross-lab links rejected by API and database", func(t *testing.T) {
		otherDoc := DocumentInput{Common: Common{LaboratoryID: other, RequestID: testID()}, Title: "P02 foreign reference", Kind: "REFERENCE", State: "DRAFT", SourceURL: "https://example.org/reference", Source: "P02 isolated link"}
		w = call(mux, foreign, "POST", "/api/sistu/documents", otherDoc)
		code(t, w, 201)
		otherID := mutationID(t, w)
		link := LinkInput{Common: Common{LaboratoryID: mass, Revision: revision(), RequestID: testID()}, DocumentID: otherID}
		code(t, call(mux, pic, "POST", path+"/documents", link), 404)
		if _, err = db.Exec(ctx, `INSERT INTO dokumen_alat(alat_id,dokumen_id) VALUES($1::uuid,$2::uuid)`, assetID, otherID); err == nil {
			t.Fatal("database accepted cross-lab link")
		}
	})
	t.Run("reviewed mapping stays separate from a peer with identical labels", func(t *testing.T) {
		peer := asset
		peer.RequestID, peer.Name, peer.Serial = testID(), "P02 mapping peer", "P02-"+testID()
		created := call(mux, pic, "POST", "/api/sistu/assets", peer)
		code(t, created, 201)
		peerID := mutationID(t, created)
		t.Cleanup(func() {
			peer.RequestID, peer.Revision = testID(), 1
			peer.State, peer.Notes = "ARCHIVED", "P02 mapping fixture retired"
			code(t, call(mux, pic, "PUT", "/api/sistu/assets/"+peerID, peer), 200)
		})
		mapping := MappingInput{
			Common: Common{LaboratoryID: mass, RequestID: testID()},
			Kind:   "ASSET", State: "MAPPED", Subscopes: []string{"massa", "tekanan"},
			Basis: "Reviewed shared use", Source: "Isolated fixture",
		}
		code(t, call(mux, pic, "PUT", "/api/sistu/subscopes/mappings/"+peerID, mapping), 200)
		for _, scope := range []string{"massa", "tekanan"} {
			response := call(mux, pic, "GET", "/api/sistu?catalog=assets&lab="+mass+"&subscope="+scope, nil)
			code(t, response, 200)
			body := response.Body.String()
			if !strings.Contains(body, peerID) || strings.Contains(body, assetID) != (scope == "massa") {
				t.Fatal("operational mapping mismatch", scope)
			}
			var count int
			err := db.QueryRow(ctx, `SELECT count(DISTINCT f.id) FROM subscope_record_facts f
 JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id
 WHERE f.kind='ASSET' AND f.id IN ($1::uuid,$2::uuid) AND s.kode=$3`, assetID, peerID, scope).Scan(&count)
			if err != nil || scope == "massa" && count != 2 || scope == "tekanan" && count != 1 {
				t.Fatal("aggregate mapping mismatch", scope, count, err)
			}
		}
	})
	t.Run("archive retains history and export matches filter", func(t *testing.T) {
		archived := asset
		archived.Common = Common{LaboratoryID: mass, Revision: revision(), RequestID: testID()}
		archived.State = "ARCHIVED"
		archived.Notes = "P02 isolated retirement"
		code(t, call(mux, pic, "PUT", path, archived), 200)
		scoped := call(mux, pic, "GET", "/api/sistu/assets?lab="+mass+"&state=ARCHIVED&subscope=massa&q=P02%20isolated%20comparator", nil)
		code(t, scoped, 200)
		if !strings.Contains(scoped.Body.String(), assetID) {
			t.Fatal("archived record lost its operational label mapping")
		}
		w = call(mux, pic, "GET", "/api/sistu/assets?q=P02%20isolated%20comparator", nil)
		code(t, w, 200)
		if strings.Contains(w.Body.String(), assetID) {
			t.Fatal("archive not filtered")
		}
		w = call(mux, pic, "GET", "/api/sistu/assets/export?state=ARCHIVED&q=P02%20isolated%20comparator", nil)
		code(t, w, 200)
		book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer book.Close()
		rows, err := book.GetRows("Data")
		if err != nil || len(rows) != 2 || !strings.Contains(rows[1][12], "2027") {
			t.Fatal("export did not retain year-only due date")
		}
		code(t, call(mux, pic, "GET", docPath, nil), 200)
	})
}

func TestInputPrecisionAndEvidence(t *testing.T) {
	for _, v := range []struct {
		date string
		year int
		want bool
	}{{"", 2027, true}, {"2027-02-28", 0, true}, {"2027-02-29", 0, false}, {"2027-01-01", 2027, false}, {"", 0, true}} {
		if dateValid(v.date, v.year) != v.want {
			t.Fatalf("date precision %+v", v)
		}
	}
	for _, u := range []string{"javascript:alert(1)", "https://user:pass@example.org", "http://example.org"} {
		if sourceURLValid(u) {
			t.Fatal("invalid source URL accepted")
		}
	}
	if _, err := fileType("danger.html", []byte("<script>")); err == nil {
		t.Fatal("active format allowed")
	}
	if _, err := fileType("fake.pdf", []byte("not pdf")); err == nil {
		t.Fatal("extension-only file accepted")
	}
	if _, err := fileType("../evidence.pdf", []byte("%PDF-1.4")); err == nil {
		t.Fatal("path allowed in file name")
	}
}
