package sistu

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestCapabilityPrecisionAndMeaning(t *testing.T) {
	v := CapabilityInput{Common: Common{LaboratoryID: testID(), RequestID: testID()}, Kind: "ASSURANCE", Code: "CA", Title: "Cek antara", Fields: []string{"Tekanan"}, State: "DRAFT", Year: 2025, Source: "Source row 3", ResultKind: "INTERMEDIATE_SUMMARY", Outcome: "NOT_EVALUATED"}
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
	v.Outcome = "REPORTED_PASS"
	if v.validate() == nil {
		t.Fatal("pass without reported result/criteria accepted")
	}
	v.Result = "Pass as reported"
	v.Criteria = "OIML R.110"
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
	v.Date = "2025-01-01"
	if v.validate() == nil {
		t.Fatal("year-only silently became exact date")
	}
	v.Date = ""
	v.Kind = "SCOPE"
	v.Stage = "PROPOSAL"
	if v.validate() == nil {
		t.Fatal("quality result accepted in KAN payload")
	}
}
func TestAssuranceKindFilterUsesRecordedCategory(t *testing.T) {
	filter, err := parseCapabilityFilter(httptest.NewRequest(http.MethodGet, "/?kind=ASSURANCE&resultKind=VERIFICATION", nil))
	if err != nil {
		t.Fatal(err)
	}
	candidate := Capability{Kind: "ASSURANCE", Latest: &CapabilityVersion{Title: "Verifikasi lama", State: "DRAFT", ResultKind: "VALIDATION"}}
	if filter.matches(candidate) {
		t.Fatal("title overrode recorded assurance category")
	}
	candidate.Latest.ResultKind = "VERIFICATION"
	if !filter.matches(candidate) {
		t.Fatal("recorded assurance category was ignored")
	}
	if _, err := parseCapabilityFilter(httptest.NewRequest(http.MethodGet, "/?kind=METHOD&resultKind=VERIFICATION", nil)); err == nil {
		t.Fatal("assurance category applied to method")
	}
}

func TestIsolatedM3CapabilitiesEvidence(t *testing.T) {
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
	var name, lab, other string
	_ = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name)
	if !strings.HasPrefix(name, "p02_test") {
		t.Fatal("isolated database required")
	}
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab)
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other)
	pic := fixture(t, db, "lab_staff", lab, false)
	foreign := fixture(t, db, "lab_staff", other, false)
	director := fixture(t, db, "snsu_mrb_director", "", false)
	service := fixture(t, db, "service_followup_mrb", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	method := CapabilityInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "METHOD", Code: "FIX-" + testID(), Title: "M3 private method fixture", Fields: []string{"Massa"}, Label: "Edition A", State: "DRAFT", Source: "M3 private source", Range: "0–10", Unit: "mg", MethodSource: "PRIMARY"}
	w := call(mux, pic, "POST", "/api/sistu/capabilities", method)
	code(t, w, 201)
	id := mutationID(t, w)
	path := "/api/sistu/capabilities/" + id
	get := func(record string) struct {
		Item     Capability
		Versions []CapabilityVersion
		Evidence []CapabilityEvidence
		History  []Event
	} {
		t.Helper()
		w := call(mux, pic, "GET", "/api/sistu/capabilities/"+record, nil)
		code(t, w, 200)
		var d struct {
			Item     Capability
			Versions []CapabilityVersion
			Evidence []CapabilityEvidence
			History  []Event
		}
		if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil {
			t.Fatal(e)
		}
		return d
	}
	first := get(id)
	oldVersion := first.Item.Latest.ID
	t.Run("private rows and options require a current manager", func(t *testing.T) {
		for _, route := range []string{"/api/sistu/capabilities?kind=METHOD", path, "/api/sistu/evidence/options?kind=DOCUMENT", "/api/sistu/capabilities/export?kind=METHOD"} {
			code(t, call(mux, director, "GET", route, nil), 403)
			code(t, call(mux, service, "GET", route, nil), 403)
			code(t, call(mux, session{}, "GET", route, nil), 401)
		}
		code(t, call(mux, foreign, "GET", path, nil), 404)
		code(t, call(mux, pic, "POST", "/api/sistu/capabilities", method), 200)
		changed := method
		changed.Title = "Different retry"
		code(t, call(mux, pic, "POST", "/api/sistu/capabilities", changed), 409)
		code(t, call(mux, pic, "GET", "/api/sistu/capabilities?kind=not-a-kind", nil), 400)
		code(t, call(mux, pic, "GET", "/api/sistu/evidence/options?kind=not-a-table", nil), 400)
	})
	var docVersion string
	_ = db.QueryRow(ctx, `SELECT v.id::text FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE d.laboratorium_id=$1::uuid ORDER BY v.id LIMIT 1`, lab).Scan(&docVersion)
	link := EvidenceInput{Common: Common{LaboratoryID: lab, Revision: 1, RequestID: testID()}, OwnerVersionID: oldVersion, TargetKind: "DOCUMENT", TargetID: docVersion, Purpose: "Evidence fixture", Section: "Page 1"}
	t.Run("pinned evidence, retry, duplicate and revision boundaries", func(t *testing.T) {
		code(t, call(mux, pic, "POST", path+"/evidence", link), 201)
		code(t, call(mux, pic, "POST", path+"/evidence", link), 200)
		duplicate := link
		duplicate.RequestID = testID()
		duplicate.Revision = 2
		code(t, call(mux, pic, "POST", path+"/evidence", duplicate), 409)
		method.Revision = 2
		method.RequestID = testID()
		method.Label = "Edition B"
		method.Title = "M3 revised title"
		code(t, call(mux, pic, "PUT", path, method), 200)
		stale := method
		stale.RequestID = testID()
		code(t, call(mux, pic, "PUT", path, stale), 409)
		d := get(id)
		if len(d.Versions) != 2 || d.Item.Revision != 3 || len(d.Evidence) != 1 || d.Evidence[0].OwnerVersionID != oldVersion || d.Item.EvidenceCount != 0 {
			t.Fatal("version or pinned evidence lost", d.Item)
		}
		bad := link
		bad.Revision = 3
		bad.RequestID = testID()
		bad.OwnerVersionID = testID()
		code(t, call(mux, pic, "POST", path+"/evidence", bad), 400)
		bad.OwnerVersionID = d.Item.Latest.ID
		bad.TargetID = testID()
		bad.RequestID = testID()
		code(t, call(mux, pic, "POST", path+"/evidence", bad), 400)
	})
	target := method
	target.Common = Common{LaboratoryID: lab, RequestID: testID()}
	target.Code = "TARGET-" + testID()
	target.Title = "M3 old target title"
	w = call(mux, pic, "POST", "/api/sistu/capabilities", target)
	code(t, w, 201)
	targetID := mutationID(t, w)
	targetVersion := get(targetID).Item.Latest.ID
	t.Run("typed links keep the selected target version", func(t *testing.T) {
		d := get(id)
		v := EvidenceInput{Common: Common{LaboratoryID: lab, Revision: d.Item.Revision, RequestID: testID()}, OwnerVersionID: d.Item.Latest.ID, TargetKind: "METHOD", TargetID: targetVersion, Purpose: "Method reference"}
		code(t, call(mux, pic, "POST", path+"/evidence", v), 201)
		target.Revision = 1
		target.RequestID = testID()
		target.Title = "M3 new target title"
		code(t, call(mux, pic, "PUT", "/api/sistu/capabilities/"+targetID, target), 200)
		d = get(id)
		if d.Item.EvidenceCount != 1 || len(d.Evidence) != 2 {
			t.Fatal("incorrect evidence count")
		}
		found := false
		for _, e := range d.Evidence {
			if e.Target.Kind == "METHOD" {
				found = true
				if e.Target.ID != targetVersion || !strings.Contains(e.Target.Title, "M3 old target title") {
					t.Fatal("target followed latest version")
				}
			}
		}
		if !found {
			t.Fatal("typed link absent")
		}
		v.TargetID = d.Item.Latest.ID
		v.Revision = d.Item.Revision
		v.RequestID = testID()
		code(t, call(mux, pic, "POST", path+"/evidence", v), 400)
		foreignMethod := target
		foreignMethod.Common = Common{LaboratoryID: other, RequestID: testID()}
		foreignMethod.Code = "OTHER-" + testID()
		fw := call(mux, foreign, "POST", "/api/sistu/capabilities", foreignMethod)
		code(t, fw, 201)
		foreignID := mutationID(t, fw)
		var foreignVersion string
		_ = db.QueryRow(ctx, `SELECT id::text FROM versi_kapabilitas WHERE rekaman_id=$1::uuid`, foreignID).Scan(&foreignVersion)
		v.TargetID = foreignVersion
		v.RequestID = testID()
		code(t, call(mux, pic, "POST", path+"/evidence", v), 400)
		_, e := db.Exec(ctx, `INSERT INTO bukti_kapabilitas(rekaman_id,versi_pemilik_id,versi_kapabilitas_id,tujuan) VALUES($1::uuid,$2::uuid,$3::uuid,'Foreign fixture')`, id, d.Item.Latest.ID, foreignVersion)
		if e == nil {
			t.Fatal("database accepted cross-lab evidence")
		}
	})
	t.Run("corrections retract links without deleting proof", func(t *testing.T) {
		d := get(id)
		e := d.Evidence[0]
		input := map[string]any{"laboratoryId": lab, "revision": d.Item.Revision, "requestId": testID(), "reason": ""}
		endpoint := path + "/evidence/" + e.ID + "/cancel"
		code(t, call(mux, pic, "POST", endpoint, input), 400)
		input["reason"] = "Selected wrong evidence"
		input["requestId"] = testID()
		code(t, call(mux, pic, "POST", endpoint, input), 200)
		code(t, call(mux, pic, "POST", endpoint, input), 200)
		d = get(id)
		cancelled := 0
		for _, b := range d.Evidence {
			if b.CancelledAt != "" && b.Reason == "Selected wrong evidence" {
				cancelled++
			}
		}
		if len(d.Evidence) != 2 || cancelled != 1 {
			t.Fatal("retraction erased original evidence")
		}
		for _, sql := range []string{`UPDATE versi_kapabilitas SET judul='overwrite' WHERE rekaman_id=$1::uuid`, `DELETE FROM bukti_kapabilitas WHERE rekaman_id=$1::uuid`} {
			if _, err := db.Exec(ctx, sql, id); err == nil {
				t.Fatal("immutable evidence was altered")
			}
		}
		method.Revision = d.Item.Revision
		method.RequestID = testID()
		method.State = "ARCHIVED"
		method.Notes = "Archived fixture"
		code(t, call(mux, pic, "PUT", path, method), 200)
		d = get(id)
		v := link
		v.Revision = d.Item.Revision
		v.RequestID = testID()
		v.OwnerVersionID = d.Item.Latest.ID
		code(t, call(mux, pic, "POST", path+"/evidence", v), 409)
	})
	t.Run("existing KAN identity is extended without setting accreditation", func(t *testing.T) {
		scopeID := testID()
		scopeCode := "EXISTING-" + testID()
		_, e := db.Exec(ctx, `INSERT INTO lingkup_layanan(id,laboratorium_id,kode_lingkup,nama,status_akreditasi) VALUES($1::uuid,$2::uuid,$3,'Existing scope','PROPOSED')`, scopeID, lab, scopeCode)
		if e != nil {
			t.Fatal(e)
		}
		v := CapabilityInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "SCOPE", Code: scopeCode, ScopeID: scopeID, Title: "Scope proposal fixture", Fields: []string{"Massa"}, State: "DRAFT", Year: 2026, Stage: "PROPOSAL", Uncertainty: "0.5 µg", Range: "0.001–0.01 g", Source: "Scope!D11:L11"}
		sw := call(mux, pic, "POST", "/api/sistu/capabilities", v)
		code(t, sw, 201)
		sid := mutationID(t, sw)
		v.Revision = 1
		v.RequestID = testID()
		v.Stage = "ASSESSOR"
		v.Source = "Assessment source"
		code(t, call(mux, pic, "PUT", "/api/sistu/capabilities/"+sid, v), 200)
		var state string
		var count int
		_ = db.QueryRow(ctx, `SELECT status_akreditasi::text FROM lingkup_layanan WHERE id=$1::uuid`, scopeID).Scan(&state)
		_ = db.QueryRow(ctx, `SELECT count(*) FROM lingkup_layanan WHERE laboratorium_id=$1::uuid AND kode_lingkup=$2`, lab, scopeCode).Scan(&count)
		if state != "PROPOSED" || count != 1 || len(get(sid).Versions) != 2 {
			t.Fatal("KAN extension changed identity or accreditation")
		}
	})
	t.Run("CMC evidence has a separate revision from international status", func(t *testing.T) {
		var cmcID, before, after string
		_ = db.QueryRow(ctx, `SELECT id::text FROM kemampuan_cmc WHERE laboratorium_id=$1::uuid ORDER BY id LIMIT 1`, lab).Scan(&cmcID)
		hash := `SELECT md5((SELECT string_agg(to_jsonb(c)::text,'' ORDER BY id) FROM kemampuan_cmc c)||(SELECT string_agg(to_jsonb(e)::text,'' ORDER BY id) FROM riwayat_status_cmc e))`
		_ = db.QueryRow(ctx, hash).Scan(&before)
		endpoint := "/api/sistu/cmc/" + cmcID + "/evidence"
		code(t, call(mux, pic, "GET", endpoint, nil), 200)
		code(t, call(mux, director, "GET", endpoint, nil), 403)
		code(t, call(mux, foreign, "GET", endpoint, nil), 404)
		input := EvidenceInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, TargetKind: "METHOD", TargetID: targetVersion, Purpose: "CMC method evidence"}
		w := call(mux, pic, "POST", endpoint, input)
		code(t, w, 201)
		wrapper := mutationID(t, w)
		code(t, call(mux, pic, "POST", endpoint, input), 200)
		d := get(wrapper)
		if d.Item.CmcID != cmcID || d.Item.Revision != 1 || len(d.Evidence) != 1 {
			t.Fatal("CMC package not bound to existing entity")
		}
		for _, typed := range []struct{ kind, sql string }{
			{"ASSET", `SELECT id::text FROM alat_laboratorium WHERE laboratorium_id=$1::uuid ORDER BY id LIMIT 1`},
			{"CALIBRATION", `SELECT c.id::text FROM kalibrasi_alat c JOIN alat_laboratorium a ON a.id=c.alat_laboratorium_id WHERE a.laboratorium_id=$1::uuid ORDER BY c.id LIMIT 1`},
			{"COMPETENCE", `SELECT c.id::text FROM kompetensi_personel c JOIN personel_laboratorium p ON p.id=c.personel_id WHERE p.laboratorium_id=$1::uuid ORDER BY c.id LIMIT 1`},
			{"ENVIRONMENT", `SELECT id::text FROM seri_lingkungan WHERE laboratorium_id=$1::uuid AND tahun=2025 ORDER BY id LIMIT 1`},
		} {
			var target string
			if err := db.QueryRow(ctx, typed.sql, lab).Scan(&target); err != nil {
				t.Fatal(err)
			}
			input.Common = Common{LaboratoryID: lab, Revision: d.Item.Revision, RequestID: testID()}
			input.TargetKind = typed.kind
			input.TargetID = target
			code(t, call(mux, pic, "POST", endpoint, input), 201)
			d = get(wrapper)
			if typed.kind == "ENVIRONMENT" {
				found := false
				for _, b := range d.Evidence {
					if b.Target.Kind == "ENVIRONMENT" {
						found = true
						if b.Target.Year != 2025 || b.Target.Parameter == "" || b.Target.Room == "" {
							t.Fatal("environment context was lost")
						}
					}
				}
				if !found {
					t.Fatal("environment evidence absent")
				}
			}
		}
		if d.Item.Revision != 5 || len(d.Evidence) != 5 {
			t.Fatal("typed package links lost")
		}
		_ = db.QueryRow(ctx, hash).Scan(&after)
		if before != after {
			t.Fatal("evidence changed international CMC data")
		}
	})
	t.Run("all typed sources, aggregate privacy and exports remain usable", func(t *testing.T) {
		for _, kind := range []string{"DOCUMENT", "METHOD", "ASSURANCE", "SCOPE", "ASSET", "CALIBRATION", "COMPETENCE", "ENVIRONMENT"} {
			code(t, call(mux, pic, "GET", "/api/sistu/evidence/options?lab="+lab+"&kind="+kind+"&q=", nil), 200)
		}
		for _, year := range []string{"2022", "2025", "2026"} {
			w := call(mux, director, "GET", "/api/sistu/summary?year="+year, nil)
			code(t, w, 200)
			for _, secret := range []string{"M3 private", method.Source, "ownerVersionId", "documentId", "sourceUrl", "Scope!D11"} {
				if strings.Contains(w.Body.String(), secret) {
					t.Fatal("aggregate leaked private detail", secret)
				}
			}
		}
		for _, kind := range []string{"METHOD", "ASSURANCE", "SCOPE"} {
			w := call(mux, pic, "GET", "/api/sistu/capabilities/export?lab="+lab+"&kind="+kind, nil)
			code(t, w, 200)
			if !strings.HasPrefix(w.Body.String(), "PK") {
				t.Fatal("export is not XLSX")
			}
		}
		w := call(mux, pic, "GET", "/api/sistu/capabilities/export?lab="+lab+"&kind=METHOD&state=ARCHIVED&q="+method.Code, nil)
		code(t, w, 200)
		book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		defer book.Close()
		dataRows, _ := book.GetRows("Data")
		proofRows, _ := book.GetRows("Bukti")
		if len(dataRows) != 4 || len(proofRows) != 3 {
			t.Fatal("export omitted earlier versions or evidence", len(dataRows), len(proofRows))
		}
		text := ""
		for _, row := range proofRows {
			text += strings.Join(row, "|")
		}
		if !strings.Contains(text, "Selected wrong evidence") || !strings.Contains(text, oldVersion) || !strings.Contains(text, "M3 old target title") {
			t.Fatal("export lost pinned/cancelled evidence")
		}
	})
}
