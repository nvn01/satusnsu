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
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func coverageTestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
func TestIsolatedCustomerCMCCoverage(t *testing.T) {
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
	var name, mass, origin string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || !strings.HasPrefix(name, "p02_test") {
		t.Fatal("Refusing mutations outside p02_test database")
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&mass); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT url_dasar FROM aplikasi WHERE kode='main-portal'`).Scan(&origin); err != nil {
		t.Fatal(err)
	}
	newSession := func(role string) string {
		user := coverageTestID()
		_, e := db.Exec(ctx, `INSERT INTO pengguna(id,nama_pengguna,nama_tampilan,status_akun) VALUES($1::uuid,$2,'CMC isolated fixture','ACTIVE')`, user, "coverage_"+strings.ReplaceAll(user, "-", ""))
		if e != nil {
			t.Fatal(e)
		}
		_, e = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a,peran p WHERE a.kode='main-portal' AND p.kode=$2`, user, role)
		if e != nil {
			t.Fatal(e)
		}
		if role == "lab_staff" {
			_, e = db.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id) VALUES($1::uuid,$2::uuid)`, user, mass)
			if e != nil {
				t.Fatal(e)
			}
		}
		token := make([]byte, 32)
		_, _ = rand.Read(token)
		value := base64.RawURLEncoding.EncodeToString(token)
		sum := sha256.Sum256([]byte(value))
		_, e = db.Exec(ctx, `INSERT INTO sesi_pengguna(pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada) SELECT $1::uuid,id,$2,now()+interval '1 hour' FROM aplikasi WHERE kode='main-portal'`, user, hex.EncodeToString(sum[:]))
		if e != nil {
			t.Fatal(e)
		}
		return value
	}
	pic, director := newSession("lab_staff"), newSession("snsu_mrb_director")
	api := &spartaAPI{db: db, application: "main-portal", cookieName: "satusnsu_main_session"}
	mux := http.NewServeMux()
	api.registerCustomerCMCRoutes(mux)
	call := func(token, method, path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		r.AddCookie(&http.Cookie{Name: "satusnsu_main_session", Value: token})
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-SatuSNSU-Request", "customer-cmc")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	assertCode := func(w *httptest.ResponseRecorder, want int) {
		t.Helper()
		if w.Code != want {
			t.Fatalf("HTTP %d want %d: %s", w.Code, want, w.Body.String())
		}
	}
	assertCode(call(director, "GET", "/api/analytics/customer-cmc/records", nil), 403)
	assertCode(call(director, "GET", "/api/analytics/customer-cmc?year=2026", nil), 200)
	id := coverageTestID()
	label := "CMC-COVERAGE-" + id
	_, err = db.Exec(ctx, `INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,laboratorium_id,nomor_pesanan,nama_alat,parameter,tanggal_daftar,batch_impor_id) SELECT $1::uuid,'COVERAGE_TEST',$1,'kalibrasi',$2::uuid,$3,'Source instrument','Force',DATE '2026-05-01',id FROM batch_impor WHERE status='APPLIED' ORDER BY diterapkan_pada DESC NULLS LAST LIMIT 1`, id, mass, label)
	if err != nil {
		t.Fatal(err)
	}
	w := call(pic, "GET", "/api/analytics/customer-cmc/records?year=2026&q="+label, nil)
	assertCode(w, 200)
	var response struct {
		Items []customerCMCItem `json:"items"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || len(response.Items) != 1 {
		t.Fatal(w.Body.String(), err)
	}
	item := response.Items[0]
	if item.Category != "UNREVIEWED" || item.Candidate.Status == "" || len(item.Candidate.NeedsReview) < 5 {
		t.Fatal("candidate retrieval upgraded review or lost evidence gaps", item.Category, item.Candidate)
	}
	assertCode(call(pic, "GET", "/api/analytics/customer-cmc/records?lab=metkim&year=2026", nil), 403)
	assertCode(call(pic, "GET", "/api/analytics/customer-cmc/records?candidate=VERIFIED", nil), 400)
	w = call(pic, "GET", "/api/analytics/customer-cmc/records?year=2026&q="+label+"&candidate="+item.Candidate.Status, nil)
	assertCode(w, 200)
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || len(response.Items) != 1 || response.Items[0].Category != "UNREVIEWED" {
		t.Fatal("candidate filter changed technical category", w.Body.String(), err)
	}
	input := customerCMCReview{RequestID: coverageTestID(), ServiceID: id, Category: "INSUFFICIENT", ServiceHash: item.SourceHash, CatalogHash: item.CatalogHash, Source: "Isolated source, missing requested uncertainty", Reason: "Review complete; insufficient technical evidence"}
	assertCode(call(pic, "POST", "/api/analytics/customer-cmc/reviews", input), 200)
	assertCode(call(pic, "POST", "/api/analytics/customer-cmc/reviews", input), 200)
	var count int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM tinjauan_cakupan_cmc WHERE permohonan_id=$1::uuid`, id).Scan(&count); err != nil || count != 1 {
		t.Fatal("duplicate review", count, err)
	}
	input.RequestID = coverageTestID()
	assertCode(call(pic, "POST", "/api/analytics/customer-cmc/reviews", input), 409)
	_, err = db.Exec(ctx, `UPDATE permohonan_layanan SET parameter='Changed force parameter' WHERE id=$1::uuid`, id)
	if err != nil {
		t.Fatal(err)
	}
	w = call(pic, "GET", "/api/analytics/customer-cmc/records?year=2026&q="+label+"&status=STALE", nil)
	assertCode(w, 200)
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || len(response.Items) != 1 || response.Items[0].Category != "STALE" {
		t.Fatal("changed source remained verified", w.Body.String(), err)
	}
	if _, err = db.Exec(ctx, `UPDATE tinjauan_cakupan_cmc SET alasan='overwrite' WHERE permohonan_id=$1::uuid`, id); err == nil {
		t.Fatal("review history can be overwritten")
	}
	// A nonconsecutive selection uses the same union on the operational list,
	// aggregate and export paths; source lab aliases resolve inside authorization.
	prefix := "CMC-YEAR-" + coverageTestID()
	for _, year := range []int{2024, 2025, 2026} {
		record := coverageTestID()
		_, err = db.Exec(ctx, `INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,laboratorium_id,nomor_pesanan,nama_alat,tanggal_daftar,batch_impor_id) SELECT $1::uuid,'COVERAGE_TEST',$1,'kalibrasi',$2::uuid,$3,'Year fixture',make_date($4::int,5,1),id FROM batch_impor WHERE status='APPLIED' ORDER BY diterapkan_pada DESC NULLS LAST LIMIT 1`, record, mass, prefix+fmt.Sprint(year), year)
		if err != nil {
			t.Fatal(err)
		}
	}
	w = call(pic, "GET", "/api/analytics/customer-cmc/records?lab=massa&year=2024,2026&q="+prefix, nil)
	assertCode(w, 200)
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || len(response.Items) != 2 {
		t.Fatal("multi-year alias cohort incorrect", w.Body.String(), err)
	}
	for _, record := range response.Items {
		if strings.HasPrefix(record.Source.RegisteredAt, "2025") {
			t.Fatal("intervening year included", record)
		}
	}
	w = call(pic, "GET", "/api/analytics/customer-cmc/records?lab=massa&year=2024,2026", nil)
	assertCode(w, 200)
	var records struct {
		Total int `json:"total"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &records); err != nil {
		t.Fatal(err)
	}
	w = call(director, "GET", "/api/analytics/customer-cmc?lab=massa&year=2024,2026", nil)
	assertCode(w, 200)
	var summary struct {
		Total int `json:"total"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &summary); err != nil || summary.Total != records.Total {
		t.Fatal("aggregate/list cohorts differ", w.Body.String(), records.Total, err)
	}
	w = call(director, "GET", "/api/analytics/customer-cmc/export?lab=massa&year=2024,2026", nil)
	assertCode(w, 200)
	book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal("export is not a real workbook", err)
	}
	defer book.Close()
	exportTotal := 0
	for row := 2; row <= 7; row++ {
		value, e := book.GetCellValue("Ringkasan", fmt.Sprintf("B%d", row))
		if e != nil {
			t.Fatal(e)
		}
		n, e := strconv.Atoi(value)
		if e != nil {
			t.Fatal(e)
		}
		exportTotal += n
	}
	if exportTotal != summary.Total {
		t.Fatal("export and aggregate period differ", exportTotal, summary.Total)
	}
	candidateRows, err := book.GetRows("Pencocokan Awal")
	if err != nil || len(candidateRows) < 2 {
		t.Fatal("candidate insights missing from actual workbook", err)
	}
	candidateTotal := 0
	for _, row := range candidateRows[1:] {
		if len(row) < 3 {
			t.Fatal("candidate row lost denominator", row)
		}
		n, e := strconv.Atoi(row[2])
		if e != nil {
			t.Fatal(e)
		}
		candidateTotal += n
	}
	if candidateTotal != summary.Total {
		t.Fatal("candidate and technical result cohorts differ", candidateTotal, summary.Total)
	}
	assertCode(call(director, "GET", "/api/analytics/customer-cmc?lab=metkim&year=2024,2026", nil), 403)
	assertCode(call(director, "GET", "/api/analytics/customer-cmc?year=2026garbage", nil), 400)
}
