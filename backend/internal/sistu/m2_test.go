package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestEnvironmentTimestampPrecision(t *testing.T) {
	value := 20.0
	v := EnvironmentInput{Common: Common{LaboratoryID: testID(), RequestID: testID()}, Room: "Fixture", Parameter: "TEMPERATURE", Unit: "°C", Year: 2026, TimePrecision: "DATETIME", Source: "Fixture", State: "DRAFT", Points: []Observation{{At: "2026-10-01T09:00:00.123456+07:00", Value: &value, Label: "microseconds", Cell: "CSV!B2"}}}
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
	if v.Points[0].At != "2026-10-01T02:00:00.123456Z" {
		t.Fatal("timestamp precision lost")
	}
	v.Points[0].At = "2026-10-01T09:00:00.123456789+07:00"
	if v.validate() == nil {
		t.Fatal("sub-microsecond input silently rounded")
	}
}

func TestIsolatedM2PersonnelEnvironment(t *testing.T) {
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
	tk := fixture(t, db, "snsu_tk_director", "", false)
	service := fixture(t, db, "service_followup_mrb", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	p := PersonnelInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Name: "M2 private fixture", State: "DRAFT", Source: "Isolated source"}
	w := call(mux, pic, "POST", "/api/sistu/personnel", p)
	code(t, w, 201)
	id := mutationID(t, w)
	path := "/api/sistu/personnel/" + id
	t.Run("private records stay with current lab managers", func(t *testing.T) {
		for _, route := range []string{"/api/sistu/personnel", path, "/api/sistu/personnel/export", "/api/sistu/environment", "/api/sistu/assets", "/api/sistu/documents"} {
			code(t, call(mux, director, "GET", route, nil), 403)
			code(t, call(mux, session{}, "GET", route, nil), 401)
		}
		code(t, call(mux, foreign, "GET", path, nil), 404)
		code(t, call(mux, service, "GET", "/api/sistu/summary", nil), 403)
		code(t, call(mux, tk, "GET", "/api/sistu/summary?lab="+lab, nil), 403)
		w := call(mux, director, "GET", "/api/sistu/summary?year=2026", nil)
		code(t, w, 200)
		// Only subscopes.notes is a public list of metric definitions. Strip
		// that exact, typed field before retaining the legacy forbidden-key
		// assertion; private fixture values are still checked on the full body.
		var aggregate map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &aggregate); err != nil {
			t.Fatal(err)
		}
		classification, ok := aggregate["subscopes"].(map[string]any)
		if !ok {
			t.Fatal("missing aggregate classification projection")
		}
		definitions, ok := classification["notes"].([]any)
		if !ok || len(definitions) == 0 {
			t.Fatal("public definitions must be a nonempty string list")
		}
		for _, definition := range definitions {
			if s, ok := definition.(string); !ok || strings.TrimSpace(s) == "" {
				t.Fatal("public definition is not text")
			}
		}
		delete(classification, "notes")
		withoutDefinitions, err := json.Marshal(aggregate)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{p.Name, p.Source, "documentId", "sourceUrl", "notes", "personel_id"} {
			body := w.Body.String()
			if secret == "notes" {
				body = string(withoutDefinitions)
			}
			if strings.Contains(body, secret) {
				t.Fatalf("aggregate leaked %q", secret)
			}
		}
	})
	t.Run("personnel history, retry and concurrent edit boundary", func(t *testing.T) {
		code(t, call(mux, pic, "POST", "/api/sistu/personnel", p), 200)
		changed := p
		changed.Name = "M2 updated"
		changed.Revision = 1
		changed.RequestID = testID()
		code(t, call(mux, pic, "PUT", path, changed), 200)
		changed.RequestID = testID()
		code(t, call(mux, pic, "PUT", path, changed), 409)
		c := CompetenceInput{Common: Common{LaboratoryID: lab, Revision: 2, RequestID: testID()}, Kind: "EVALUATION", Title: "Recorded evaluation", Field: "Massa", Year: 2025, State: "DRAFT", Source: "Isolated evidence", Result: "Source result only"}
		code(t, call(mux, pic, "POST", path+"/competence", c), 201)
		code(t, call(mux, pic, "POST", path+"/competence", c), 200)
		w := call(mux, pic, "GET", path, nil)
		code(t, w, 200)
		var detail struct {
			Item       Personnel
			Competence []json.RawMessage
			History    []Event
		}
		if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
		if len(detail.Competence) != 1 || len(detail.History) != 3 || detail.Item.Revision != 3 {
			t.Fatal("history or retry duplicated")
		}
		if _, err := db.Exec(ctx, `UPDATE kompetensi_personel SET judul='bad' WHERE personel_id=$1::uuid`, id); err == nil {
			t.Fatal("competence evidence became mutable")
		}
	})
	value := 20.0
	upper := 21.0
	lower := 19.0
	v := EnvironmentInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Room: "M2 isolated room " + testID(), Parameter: "TEMPERATURE", Unit: "°C", Year: 2026, Month: 10, TimePrecision: "DATETIME", Lower: &lower, Upper: &upper, Criteria: "Isolated source bounds", Source: "Isolated series", State: "DRAFT", Points: []Observation{{At: "2026-10-01T09:00:00+07:00", Label: "first", Value: &value, Cell: "Sheet!D6"}, {At: "2026-10-01T11:00:00+07:00", Label: "missing", Cell: "Sheet!D7"}}}
	t.Run("preview writes nothing", func(t *testing.T) {
		var before, after int
		_ = db.QueryRow(ctx, `SELECT count(*) FROM seri_lingkungan`).Scan(&before)
		code(t, call(mux, pic, "POST", "/api/sistu/environment/preview", v), 200)
		_ = db.QueryRow(ctx, `SELECT count(*) FROM seri_lingkungan`).Scan(&after)
		if before != after {
			t.Fatal("preview mutated database")
		}
	})
	w = call(mux, pic, "POST", "/api/sistu/environment", v)
	code(t, w, 201)
	seriesID := mutationID(t, w)
	seriesPath := "/api/sistu/environment/" + seriesID
	t.Run("missing values and original observations survive exports and retries", func(t *testing.T) {
		code(t, call(mux, pic, "POST", "/api/sistu/environment", v), 200)
		w := call(mux, pic, "GET", seriesPath, nil)
		code(t, w, 200)
		var detail struct {
			Item   EnvironmentSeries
			Points []Observation
		}
		if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
		if detail.Item.Valid != 1 || detail.Item.Count != 2 || detail.Points[1].Value != nil || detail.Points[0].At != "2026-10-01T02:00:00Z" {
			t.Fatalf("source semantics lost: %s", w.Body.String())
		}
		code(t, call(mux, pic, "GET", seriesPath+"/export", nil), 200)
		code(t, call(mux, director, "GET", seriesPath+"/export", nil), 403)
		code(t, call(mux, foreign, "GET", seriesPath, nil), 404)
		if _, err := db.Exec(ctx, `DELETE FROM pengamatan_lingkungan WHERE seri_id=$1::uuid`, seriesID); err == nil {
			t.Fatal("observation evidence became mutable")
		}
	})
	t.Run("content duplicates rejected despite changed labels and source cells", func(t *testing.T) {
		copy := v
		copy.RequestID = testID()
		copy.Points = append([]Observation{}, v.Points...)
		copy.Points[0].Label = "different CSV label"
		copy.Points[0].Cell = "CSV!B2"
		w := call(mux, pic, "POST", "/api/sistu/environment/preview", copy)
		code(t, w, 200)
		if !strings.Contains(w.Body.String(), seriesID) {
			t.Fatal("preview missed existing content")
		}
		code(t, call(mux, pic, "POST", "/api/sistu/environment", copy), 409)
	})
	t.Run("timezone, units, duplicate time and finite bounds validated", func(t *testing.T) {
		invalid := v
		invalid.RequestID = testID()
		invalid.Unit = "%"
		code(t, call(mux, pic, "POST", "/api/sistu/environment", invalid), 400)
		invalid = v
		invalid.RequestID = testID()
		invalid.Points = append([]Observation{}, v.Points...)
		invalid.Points[1].At = invalid.Points[0].At
		code(t, call(mux, pic, "POST", "/api/sistu/environment/preview", invalid), 400)
		invalid.Points[1].At = "2026-10-01T11:00:00"
		code(t, call(mux, pic, "POST", "/api/sistu/environment/preview", invalid), 400)
		invalid = v
		invalid.Common = Common{LaboratoryID: other, RequestID: testID()}
		code(t, call(mux, pic, "POST", "/api/sistu/environment/preview", invalid), 403)
	})
	t.Run("director gets scoped aggregates and historical years", func(t *testing.T) {
		for _, route := range []string{"/api/sistu/summary?year=2025", "/api/sistu/summary?year=2026", "/api/sistu/summary?lab=" + other} {
			code(t, call(mux, director, "GET", route, nil), 200)
		}
		code(t, call(mux, director, "GET", "/api/sistu/summary?year=bad", nil), 400)
	})
}
