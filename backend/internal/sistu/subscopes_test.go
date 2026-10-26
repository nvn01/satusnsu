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
	"github.com/nvn01/satusnsu/backend/internal/cmc"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
	"github.com/xuri/excelize/v2"
)

func TestMappingInputNeedsProvenanceAndExclusiveCatalogAttribution(t *testing.T) {
	base := MappingInput{Common: Common{LaboratoryID: testID(), RequestID: testID()}, Kind: "CATALOG", State: "MAPPED", Subscopes: []string{"massa"}, Basis: "Reviewed source ID", Source: "fixture source"}
	if err := base.validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*MappingInput){func(v *MappingInput) { v.Source = "" }, func(v *MappingInput) { v.Subscopes = []string{"massa", "tekanan"} }, func(v *MappingInput) { v.Measurements = []string{"massa", "massa"} }, func(v *MappingInput) { v.State = "APPROVED" }, func(v *MappingInput) { v.State = "AMBIGUOUS" }} {
		v := base
		change(&v)
		if v.validate() == nil {
			t.Fatal("accepted unsupported or ambiguous mapping", v)
		}
	}
	v := base
	v.State = "AMBIGUOUS"
	v.Subscopes = []string{}
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestIsolatedSubscopeSummaryAndMappingBoundaries(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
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
	pic, foreign, director := fixture(t, db, "lab_staff", lab, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	cmc.Register(mux, db, "main-portal")
	asset := AssetInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Name: "Subscope private shared reference", State: "DRAFT", Fields: []string{"Massa"}, Source: "Private mapping fixture"}
	w := call(mux, pic, "POST", "/api/sistu/assets", asset)
	code(t, w, 201)
	assetID := mutationID(t, w)
	summary := call(mux, director, "GET", "/api/sistu/subscopes?lab="+lab+"&year=0", nil)
	code(t, summary, 200)
	for _, private := range []string{assetID, asset.Name, asset.Source} {
		if strings.Contains(summary.Body.String(), private) {
			t.Fatal("aggregate leaked operational record", private)
		}
	}
	code(t, call(mux, director, "GET", "/api/sistu/subscopes/mappings?lab="+lab, nil), 403)
	code(t, call(mux, foreign, "GET", "/api/sistu/subscopes?lab="+lab, nil), 403)
	code(t, call(mux, pic, "GET", "/api/sistu/subscopes?lab="+lab+"&subscope=foreign", nil), 400)
	code(t, call(mux, pic, "GET", "/api/sistu/subscopes?lab="+lab+"&measurement=volume", nil), 400)
	code(t, call(mux, session{}, "GET", "/api/sistu/subscopes/export", nil), 401)
	input := MappingInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "ASSET", Subscopes: []string{"massa", "tekanan"}, State: "MAPPED", Basis: "Fixture reviewed shared use", Source: "Private source document"}
	path := "/api/sistu/subscopes/mappings/" + assetID
	w = call(mux, pic, "PUT", path, input)
	code(t, w, 200)
	var mutation Mutation
	if err = json.Unmarshal(w.Body.Bytes(), &mutation); err != nil {
		t.Fatal(err)
	}
	if mutation.Revision != 1 {
		t.Fatal("mapping changed source revision", mutation)
	}
	retry := call(mux, pic, "PUT", path, input)
	code(t, retry, 200)
	if !strings.Contains(retry.Body.String(), `"replayed":true`) {
		t.Fatal("mapping retry appended history")
	}
	input.RequestID = testID()
	code(t, call(mux, pic, "PUT", path, input), 409)
	input.Revision = 1
	input.LaboratoryID = other
	input.RequestID = testID()
	code(t, call(mux, pic, "PUT", path, input), 403)
	input.LaboratoryID = lab
	input.RequestID = testID()
	code(t, call(mux, director, "PUT", path, input), 403)
	input.RequestID = testID()
	input.Subscopes = []string{"foreign"}
	code(t, call(mux, pic, "PUT", path, input), 400)
	var storedState string
	var sourceRevision int
	_ = db.QueryRow(ctx, `SELECT status_rekaman,revisi FROM alat_laboratorium WHERE id=$1::uuid`, assetID).Scan(&storedState, &sourceRevision)
	if storedState != "DRAFT" || sourceRevision != 1 {
		t.Fatal("mapping mutated source state", storedState, sourceRevision)
	}
	load, err := subscope.Load(ctx, db, []string{lab}, nil, "massa", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(load.Rows) != 1 || load.Rows[0].Support.Assets < 1 {
		t.Fatal("explicit shared mapping was dropped", load.Rows)
	}
	w = call(mux, pic, "GET", "/api/sistu/assets?lab="+lab+"&subscope=tekanan", nil)
	code(t, w, 200)
	if !strings.Contains(w.Body.String(), assetID) {
		t.Fatal("operational filter did not use shared mapping")
	}
	legacy := call(mux, director, "GET", "/api/sistu/summary?lab="+lab+"&subscope=tekanan&year=0", nil)
	code(t, legacy, 200)
	var legacyData struct {
		Labs []struct {
			Equipment int `json:"equipment"`
			Personnel int `json:"personnel"`
		} `json:"labs"`
	}
	if err = json.Unmarshal(legacy.Body.Bytes(), &legacyData); err != nil {
		t.Fatal(err)
	}
	if len(legacyData.Labs) != 1 || legacyData.Labs[0].Equipment < 1 || legacyData.Labs[0].Personnel != 0 {
		t.Fatal("legacy recap ignored canonical mapping", legacy.Body.String())
	}
	cmcID := testID()
	_, err = db.Exec(ctx, `INSERT INTO kemampuan_cmc(id,laboratorium_id,referensi_pengajuan_lokal,judul,referensi_sumber,tahun_pengajuan) VALUES($1::uuid,$2::uuid,$3,'Subscope private CMC','Isolated test',2026)`, cmcID, lab, "SUBSCOPE-"+cmcID)
	if err != nil {
		t.Fatal(err)
	}
	cmcMapping := MappingInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "CMC", Subscopes: []string{"massa"}, State: "MAPPED", Basis: "Reviewed CMC measurement", Source: "Isolated test"}
	code(t, call(mux, pic, "PUT", "/api/sistu/subscopes/mappings/"+cmcID, cmcMapping), 200)
	cmcScope := call(mux, pic, "GET", "/api/cmc?lab="+lab+"&subscope=massa&year=0", nil)
	code(t, cmcScope, 200)
	if !strings.Contains(cmcScope.Body.String(), cmcID) || !strings.Contains(cmcScope.Body.String(), `"stock":[]`) {
		t.Fatal("CMC did not retain mapped identity and unknown stock", cmcScope.Body.String())
	}
	cmcOther := call(mux, pic, "GET", "/api/cmc?lab="+lab+"&subscope=tekanan&year=0", nil)
	code(t, cmcOther, 200)
	if strings.Contains(cmcOther.Body.String(), cmcID) {
		t.Fatal("CMC scope filter leaked unmatched identity")
	}
	w = call(mux, director, "GET", "/api/sistu/subscopes/export?lab="+lab+"&subscope=massa&year=0", nil)
	code(t, w, 200)
	book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	for _, sheet := range book.GetSheetList() {
		records, _ := book.GetRows(sheet)
		for _, record := range records {
			for _, cell := range record {
				if strings.Contains(cell, assetID) || strings.Contains(cell, asset.Name) || strings.Contains(cell, input.Source) {
					t.Fatal("aggregate workbook leaked private data", sheet)
				}
			}
		}
	}
}
