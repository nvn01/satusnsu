package sistu

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestIsolatedM5SharedEvidenceAndSummary(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var name, lab, other string
	_ = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name)
	if !strings.HasPrefix(name, "p02_test") {
		t.Fatal("isolated database required")
	}
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab)
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other)
	pic, foreign, director := fixture(t, db, "lab_staff", lab, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	var cmcBefore, p04Before string
	if e = db.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(to_jsonb(c)::text,'' ORDER BY id),'')) FROM kemampuan_cmc c`).Scan(&cmcBefore); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(to_jsonb(c)::text,'' ORDER BY id),'')) FROM tindak_lanjut_masukan c`).Scan(&p04Before); e != nil {
		t.Fatal(e)
	}
	doc := DocumentInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Title: "M5 private shared evidence", Kind: "RECORD", State: "DRAFT", VersionLabel: "A", Source: "M5 fixture source", SourceURL: "https://drive.google.com/file/d/m5-fixture/view", FileName: "m5.pdf", Content: []byte("%PDF-1.4\nM5 fixture A\n")}
	w := call(mux, pic, "POST", "/api/sistu/documents", doc)
	code(t, w, 201)
	docID := mutationID(t, w)
	var oldVersion, oldSHA string
	_ = db.QueryRow(ctx, `SELECT id::text,checksum_sha256 FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid`, docID).Scan(&oldVersion, &oldSHA)
	asset := AssetInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Name: "M5 private reference", State: "DRAFT", Source: "M5 fixture"}
	w = call(mux, pic, "POST", "/api/sistu/assets", asset)
	code(t, w, 201)
	assetID := mutationID(t, w)
	method := CapabilityInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "METHOD", Code: "M5-" + testID(), Title: "M5 private method", State: "DRAFT", Source: "M5 fixture", MethodSource: "PRIMARY"}
	w = call(mux, pic, "POST", "/api/sistu/capabilities", method)
	code(t, w, 201)
	methodID := mutationID(t, w)
	var methodVersion string
	_ = db.QueryRow(ctx, `SELECT id::text FROM versi_kapabilitas WHERE rekaman_id=$1::uuid`, methodID).Scan(&methodVersion)
	evidence := EvidenceInput{Common: Common{LaboratoryID: lab, Revision: 1, RequestID: testID()}, OwnerVersionID: methodVersion, TargetKind: "DOCUMENT", TargetID: oldVersion, Purpose: "Shared evidence"}
	code(t, call(mux, pic, "POST", "/api/sistu/capabilities/"+methodID+"/evidence", evidence), 201)
	work := WorkInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "CORRECTION", Code: "M5-" + testID(), OriginKind: "ASSET", OriginID: assetID, WorkContent: WorkContent{Title: "M5 private correction", State: "RECORDED", Phase: "WAITING", Year: 2025, Source: "M5 fixture", Quality: &QualityContent{Problem: "Reported issue", Assignee: "Lab PIC", Action: "Actual correction recorded"}}, Proofs: []WorkProofInput{{DocumentVersionID: oldVersion, Purpose: "ACTION"}}}
	w = call(mux, pic, "POST", "/api/sistu/works", work)
	code(t, w, 201)
	workID := mutationID(t, w)
	bench := func() struct {
		Review      []overviewObject
		ReviewTotal int
		Recent      []map[string]any
	} {
		t.Helper()
		w := call(mux, pic, "GET", "/api/sistu/workbench?lab="+lab, nil)
		code(t, w, 200)
		var v struct {
			Review      []overviewObject
			ReviewTotal int
			Recent      []map[string]any
		}
		if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	b := bench()
	if len(b.Review) > 5 || len(b.Review) == 0 || b.Review[0].ID != workID || !strings.Contains(b.Review[0].Href, "work="+workID) {
		t.Fatal("waiting verification not actionable", b)
	}
	if len(b.Recent) == 0 || b.Recent[0]["objectId"] != workID {
		t.Fatal("recent change lost", b.Recent)
	}
	// A catalogue correction never repoints either business record's proof.
	doc.RequestID = testID()
	doc.Revision = 1
	doc.VersionLabel = "B"
	doc.Content = []byte("%PDF-1.4\nM5 fixture B\n")
	code(t, call(mux, pic, "POST", "/api/sistu/documents/"+docID+"/versions", doc), 201)
	work.RequestID = testID()
	work.Revision = 1
	work.Phase = "VERIFIED"
	work.Verification = "Evidence checked"
	work.Verifier = "Lab PIC"
	work.VerifiedOn = "2026-10-20"
	work.Proofs = append(work.Proofs, WorkProofInput{DocumentVersionID: oldVersion, Purpose: "VERIFICATION"})
	code(t, call(mux, pic, "PUT", "/api/sistu/works/"+workID, work), 200)
	after := bench()
	for _, r := range after.Review {
		if r.ID == workID {
			t.Fatal("verified work remains in queue")
		}
	}
	if after.ReviewTotal != b.ReviewTotal-1 {
		t.Fatal("review counted versions", b.ReviewTotal, after.ReviewTotal)
	}
	summary := call(mux, director, "GET", "/api/sistu/summary?lab="+lab+"&year=2025", nil)
	code(t, summary, 200)
	if !strings.Contains(summary.Body.String(), `"phase":"VERIFIED"`) {
		t.Fatal("summary missed current phase")
	}
	for _, secret := range []string{assetID, methodID, workID, docID, "M5 private", "M5 fixture", oldVersion} {
		if strings.Contains(summary.Body.String(), secret) {
			t.Fatal("aggregate leaked operational data", secret)
		}
	}
	// Read-only evidence index: shared proof appears as relationships, not new
	// identities. Both document versions and the old checksum remain available.
	w = call(mux, pic, "GET", "/api/sistu/report?lab="+lab, nil)
	code(t, w, 200)
	book, e := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if e != nil {
		t.Fatal(e)
	}
	defer book.Close()
	objects, e := book.GetRows("Data")
	if e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, row := range objects[1:] {
		if len(row) < 3 || seen[row[2]] {
			t.Fatal("duplicate object identity", row)
		}
		seen[row[2]] = true
	}
	for _, id := range []string{assetID, methodID, workID} {
		if !seen[id] {
			t.Fatal("missing object", id)
		}
	}
	versions, _ := book.GetRows("Versi dokumen")
	n := 0
	for _, row := range versions[1:] {
		if row[1] == docID {
			n++
		}
	}
	if n != 2 {
		t.Fatal("document history lost", n)
	}
	relations, _ := book.GetRows("Relasi bukti")
	pinned := 0
	for _, row := range relations[1:] {
		if len(row) > 9 && row[6] == oldVersion {
			pinned++
			if row[9] != oldSHA || len(oldSHA) != 64 {
				t.Fatal("proof repointed", row)
			}
		}
	}
	if pinned != 4 {
		t.Fatal("all historical pinned links not retained", pinned)
	}
	for _, route := range []string{"/api/sistu/workbench?lab=" + lab, "/api/sistu/report?lab=" + lab} {
		code(t, call(mux, director, "GET", route, nil), 403)
		code(t, call(mux, foreign, "GET", route, nil), 403)
		code(t, call(mux, session{}, "GET", route, nil), 401)
	}
	foreignIndex := call(mux, foreign, "GET", "/api/sistu/report?lab="+other, nil)
	code(t, foreignIndex, 200)
	foreignBook, e := excelize.OpenReader(bytes.NewReader(foreignIndex.Body.Bytes()))
	if e != nil {
		t.Fatal(e)
	}
	defer foreignBook.Close()
	for _, sheet := range foreignBook.GetSheetList() {
		rows, _ := foreignBook.GetRows(sheet)
		for _, row := range rows {
			for _, cell := range row {
				if strings.Contains(cell, docID) || strings.Contains(cell, "M5 private") {
					t.Fatal("index crossed laboratory")
				}
			}
		}
	}
	code(t, call(mux, pic, "GET", "/api/sistu/report?lab="+lab+"&year=2025", nil), 400)
	code(t, call(mux, director, "GET", "/api/sistu/summary?lab="+lab+"&year=bad", nil), 400)
	var cmcAfter, p04After string
	_ = db.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(to_jsonb(c)::text,'' ORDER BY id),'')) FROM kemampuan_cmc c`).Scan(&cmcAfter)
	_ = db.QueryRow(ctx, `SELECT md5(COALESCE(string_agg(to_jsonb(c)::text,'' ORDER BY id),'')) FROM tindak_lanjut_masukan c`).Scan(&p04After)
	if cmcBefore != cmcAfter || p04Before != p04After {
		t.Fatal("CMC or P04 changed")
	}
}
