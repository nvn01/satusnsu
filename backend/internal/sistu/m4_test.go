package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	neturl "net/url"
	"os"
	"strings"
	"testing"

	"bytes"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestWorkSourceAndClosureBoundaries(t *testing.T) {
	input := WorkInput{Common: Common{LaboratoryID: testID(), RequestID: testID()}, Kind: "CORRECTION", Code: "FIX", WorkContent: WorkContent{Title: "Perbaikan", State: "DRAFT", Phase: "RECORDED", Year: 2026, Source: "Sumber nyata", Quality: &QualityContent{Problem: "Masalah alat"}}}
	if e := input.validate(); e != nil {
		t.Fatal(e)
	}
	input.Phase = "VERIFIED"
	if input.validate() == nil {
		t.Fatal("closed without actual action, verification or proof")
	}
	input.Quality.Assignee = "PIC"
	input.Quality.Action = "Perbaikan dilaksanakan"
	input.Verification = "Hasil verifikasi sesuai kriteria"
	input.Verifier = "Pemeriksa"
	input.VerifiedOn = "2026-10-20"
	input.Proofs = []WorkProofInput{{DocumentVersionID: testID(), Purpose: "VERIFICATION"}}
	if e := input.validate(); e != nil {
		t.Fatal(e)
	}
	input.Date = "2026-01-01"
	if input.validate() == nil {
		t.Fatal("year silently turned into exact date")
	}
	input.Date = ""
	input.Proofs = append(input.Proofs, input.Proofs[0])
	if input.validate() == nil {
		t.Fatal("duplicate verification proof allowed")
	}
	input.Proofs = input.Proofs[:1]
	input.OriginKind = "DOCUMENT"
	input.OriginID = testID()
	if input.validate() == nil {
		t.Fatal("document accepted as business origin")
	}
}

func TestWorkSearchUsesStoredOrderAndMinutes(t *testing.T) {
	work := Work{Kind: "INSITU", Code: "INS-001", Latest: &WorkVersion{
		WorkContent: WorkContent{Title: "Kegiatan lab", State: "DRAFT", Insitu: &InsituContent{MinutesNumber: "BA-642"}},
		Orders:      []map[string]any{{"order": "ORD-542", "registration": "REG-761", "customer": "Customer 11"}},
	}}
	for _, search := range []string{"ins-001", "ord-542", "reg-761", "ba-642"} {
		if !workMatches(work, httptest.NewRequest(http.MethodGet, "/?kind=INSITU&q="+search, nil)) {
			t.Errorf("missing stored identity %q", search)
		}
	}
	if workMatches(work, httptest.NewRequest(http.MethodGet, "/?kind=QUALITY&q=ord-542", nil)) {
		t.Fatal("insitu found in quality register")
	}
	if workMatches(work, httptest.NewRequest(http.MethodGet, "/?kind=INSITU&q=Customer+11", nil)) {
		t.Fatal("order search included unrelated customer")
	}
}

func TestIsolatedM4InsituQuality(t *testing.T) {
	url := os.Getenv("SISTU_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var name, lab, other, batch string
	_ = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name)
	if !strings.HasPrefix(name, "p02_test") {
		t.Fatal("isolated database required")
	}
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab)
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other)
	_ = db.QueryRow(ctx, `SELECT id::text FROM batch_impor LIMIT 1`).Scan(&batch)
	pic, foreign, director := fixture(t, db, "lab_staff", lab, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	document := DocumentInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Title: "M4 pinned verification evidence", Kind: "RECORD", State: "DRAFT", VersionLabel: "Edition A", Source: "M4 fixture source", SourceURL: "https://drive.google.com/file/d/m4fixture/view"}
	w := call(mux, pic, "POST", "/api/sistu/documents", document)
	code(t, w, 201)
	docID := mutationID(t, w)
	var versionID string
	_ = db.QueryRow(ctx, `SELECT id::text FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid`, docID).Scan(&versionID)
	asset := AssetInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Name: "M4 fixture reference asset", State: "DRAFT", Source: "M4 fixture"}
	w = call(mux, pic, "POST", "/api/sistu/assets", asset)
	code(t, w, 201)
	assetID := mutationID(t, w)
	requestID, foreignRequestID := testID(), testID()
	for i, id := range []string{requestID, foreignRequestID} {
		scope := lab
		if i == 1 {
			scope = other
		}
		_, e = db.Exec(ctx, `INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,laboratorium_id,nomor_pesanan,nama_alat,insitu,batch_impor_id) VALUES($1::uuid,'M4_FIXTURE',$1,'kalibrasi',$2::uuid,'M4-SAME-ORDER','Customer instrument',true,$3::uuid)`, id, scope, batch)
		if e != nil {
			t.Fatal(e)
		}
	}
	input := WorkInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "INSITU", Code: "M4-" + testID(), WorkContent: WorkContent{Title: "M4 private visit", Fields: []string{"Massa"}, State: "DRAFT", Phase: "RECORDED", Date: "2026-01-12", Source: "M4 private source", Insitu: &InsituContent{Destination: "Fixture customer", Purpose: "Insitu calibration", DepartureText: "12 Januari 2026", ReturnText: "Tanggal belum diketahui"}}, Equipment: []WorkEquipment{{AssetID: assetID, Name: "Reference", Quantity: "0 sumber eksplisit", OutgoingCondition: "Baik", OutgoingInspector: "PIC", Source: "Fixture row 1"}}, RequestIDs: []string{requestID}, Proofs: []WorkProofInput{{DocumentVersionID: versionID, Purpose: "MOVEMENT", Section: "Table 1"}}}
	w = call(mux, pic, "POST", "/api/sistu/works", input)
	code(t, w, 201)
	id := mutationID(t, w)
	path := "/api/sistu/works/" + id
	get := func() struct {
		Item     Work
		Versions []WorkVersion
		History  []Event
	} {
		t.Helper()
		w := call(mux, pic, "GET", path, nil)
		code(t, w, 200)
		var d struct {
			Item     Work
			Versions []WorkVersion
			History  []Event
		}
		if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil {
			t.Fatal(e)
		}
		return d
	}
	t.Run("private access and source options", func(t *testing.T) {
		code(t, call(mux, director, "GET", "/api/sistu/works?lab="+lab, nil), 403)
		code(t, call(mux, director, "GET", path, nil), 403)
		code(t, call(mux, foreign, "GET", path, nil), 404)
		code(t, call(mux, director, "GET", "/api/sistu/works/options?lab="+lab+"&kind=ORDER&q=M4", nil), 403)
		code(t, call(mux, director, "GET", "/api/sistu/works/export?lab="+lab, nil), 403)
		w := call(mux, pic, "GET", "/api/sistu/works/options?lab="+lab+"&kind=ORDER&q=M4-SAME-ORDER", nil)
		code(t, w, 200)
		if !strings.Contains(w.Body.String(), requestID) || strings.Contains(w.Body.String(), foreignRequestID) {
			t.Fatal("source order laboratory isolation failed")
		}
	})
	t.Run("retry, pinned snapshots and unknown return", func(t *testing.T) {
		code(t, call(mux, pic, "POST", "/api/sistu/works", input), 200)
		d := get()
		if len(d.Versions) != 1 || len(d.History) != 1 || d.Versions[0].Equipment[0].ReturningCondition != "" || d.Versions[0].Equipment[0].Quantity != "0 sumber eksplisit" {
			t.Fatal("retry or blank/zero semantics changed")
		}
		if d.Versions[0].Proofs[0].Target.ID != versionID || d.Versions[0].Proofs[0].Target.Label != "Edition A · urutan 1" || d.Versions[0].Orders[0]["id"] != requestID {
			t.Fatal("source evidence not pinned")
		}
	})
	t.Run("foreign links and optimistic conflicts fail atomically", func(t *testing.T) {
		bad := input
		bad.RequestID = testID()
		bad.Revision = 1
		bad.RequestIDs = []string{foreignRequestID}
		code(t, call(mux, pic, "PUT", path, bad), 400)
		if len(get().Versions) != 1 {
			t.Fatal("failed transaction wrote a version")
		}
		bad = input
		bad.RequestID = testID()
		code(t, call(mux, pic, "PUT", path, bad), 409)
		bad = input
		bad.RequestID = testID()
		bad.Revision = 1
		bad.Code = "other code"
		code(t, call(mux, pic, "PUT", path, bad), 409)
	})
	t.Run("correction retains old equipment and proof version", func(t *testing.T) {
		input.RequestID = testID()
		input.Revision = 1
		input.Equipment[0].ReturningCondition = "Baik"
		input.Equipment[0].ReturningInspector = "Pemeriksa"
		input.Notes = "Koreksi berdasarkan bukti kembali"
		input.Insitu.ReturnDate = "2026-01-13"
		input.Insitu.ReturnText = "13 Januari 2026"
		code(t, call(mux, pic, "PUT", path, input), 200)
		d := get()
		if len(d.Versions) != 2 || d.Versions[1].Equipment[0].ReturningCondition != "" || d.Versions[0].Equipment[0].ReturningCondition != "Baik" {
			t.Fatal("correction overwrote the old movement")
		}
		input.Revision = 2
		input.RequestID = testID()
		input.Proofs = nil
		code(t, call(mux, pic, "PUT", path, input), 200)
		d = get()
		if len(d.Versions[0].Proofs) != 0 || len(d.Versions[1].Proofs) != 1 {
			t.Fatal("replacing links erased old proof")
		}
	})
	t.Run("PIC closure requires action and verification proof", func(t *testing.T) {
		q := WorkInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "CORRECTION", Code: "M4-Q-" + testID(), WorkContent: WorkContent{Title: "M4 private action", State: "DRAFT", Phase: "WAITING", Year: 2026, Source: "M4 fixture", Quality: &QualityContent{Problem: "Issue", Assignee: "PIC", Action: "Implemented"}}, OriginKind: "ASSET", OriginID: assetID}
		w := call(mux, pic, "POST", "/api/sistu/works", q)
		code(t, w, 201)
		qid := mutationID(t, w)
		qpath := "/api/sistu/works/" + qid
		q.Revision = 1
		q.RequestID = testID()
		q.Phase = "VERIFIED"
		code(t, call(mux, pic, "PUT", qpath, q), 400)
		q.Verification = "Compared result against documented criterion"
		q.VerifiedOn = "2026-10-20"
		q.Verifier = "PIC with verification evidence"
		q.Proofs = []WorkProofInput{{DocumentVersionID: versionID, Purpose: "VERIFICATION"}}
		code(t, call(mux, pic, "PUT", qpath, q), 200)
		var count int
		_ = db.QueryRow(ctx, `SELECT count(*) FROM riwayat_sistu WHERE pekerjaan_id=$1::uuid`, qid).Scan(&count)
		if count != 2 {
			t.Fatal("closure history missing")
		}
	})
	t.Run("director projection is aggregate only and xlsx preserves all versions", func(t *testing.T) {
		w := call(mux, director, "GET", "/api/sistu/summary?lab="+lab+"&year=2026", nil)
		code(t, w, 200)
		if !strings.Contains(w.Body.String(), "returnCoverage") || strings.Contains(w.Body.String(), "M4 private") || strings.Contains(w.Body.String(), "Fixture customer") || strings.Contains(w.Body.String(), "m4fixture") {
			t.Fatal("director projection contains operational rows")
		}
		w = call(mux, pic, "GET", "/api/sistu/works/export?lab="+lab+"&q="+neturl.QueryEscape("M4 private visit"), nil)
		code(t, w, 200)
		book, e := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if e != nil {
			t.Fatal(e)
		}
		defer book.Close()
		for _, sheet := range []string{"Data", "Keterangan", "Peralatan", "Order", "Bukti"} {
			if i, e := book.GetSheetIndex(sheet); e != nil || i < 0 {
				t.Fatal("export missing " + sheet)
			}
		}
		rows, _ := book.GetRows("Data")
		if len(rows) != 4 {
			t.Fatalf("expected 3 versions, got %d rows", len(rows))
		}
		proof, _ := book.GetRows("Bukti")
		if len(proof) != 3 {
			t.Fatalf("historical proof dropped: %d", len(proof))
		}
	})
}
