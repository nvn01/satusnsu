package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// This fixture only runs against a disposable Actions database. The browser
// then uses the compiled cmd/api and the compiled portal, with no API mocks.
func TestCICompletionBrowserFixture(t *testing.T) {
	dsn, output := os.Getenv("SISTU_TEST_DATABASE_URL"), os.Getenv("SISTU_BROWSER_FIXTURE")
	if dsn == "" || output == "" {
		t.Skip("disposable browser fixture only")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "p02_test_completion_browser" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing browser fixtures outside the isolated CI database")
	}
	ctx := context.Background()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(ctx, `UPDATE aplikasi SET url_dasar='http://127.0.0.1:3405' WHERE kode='main-portal'`); err != nil {
		t.Fatal(err)
	}
	var mass, other string
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&mass); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	pic, foreign, director := fixture(t, db, "lab_staff", mass, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	createAsset := func(name, serial string) string {
		response := call(mux, pic, "POST", "/api/sistu/assets", AssetInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Name: name, Manufacturer: "Disposable CI fixture", Serial: serial, State: "DRAFT", Fields: []string{"Massa"}, Source: "Synthetic CI fixture; never production"})
		code(t, response, 201)
		return mutationID(t, response)
	}
	// Match the observed register sizes with synthetic rows only. The existing
	// workflow adds six assets and one document below. One extra asset is
	// archived so the unfiltered count must exclude it.
	if _, err := db.Exec(ctx, `INSERT INTO alat_laboratorium
		(laboratorium_id,kode_alat,nama,nomor_seri,status_rekaman,revisi,lingkup_penggunaan)
		SELECT $1::uuid, 'CI-PAGE-'||n, 'ZZ CI asset '||lpad(n::text,3,'0'), 'CI-SERIAL-'||n,
			CASE WHEN n=203 THEN 'ARCHIVED' ELSE 'DRAFT' END, 1, ARRAY['Massa']::text[]
		FROM generate_series(1,203) AS series(n)`, mass); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO dokumen_laboratorium
		(laboratorium_id,judul,jenis,status_rekaman,revisi,lingkup_penggunaan)
		SELECT $1::uuid, 'ZZ CI document '||lpad(n::text,3,'0'), 'REFERENCE', 'DRAFT', 1, ARRAY['Massa']::text[]
		FROM generate_series(1,507) AS series(n)`, mass); err != nil {
		t.Fatal(err)
	}
	internal := createAsset("CI internal calibration", "CI-INTERNAL")
	single := createAsset("CI two function piston", "CI-TWO-FUNCTION")
	for index, function := range []string{"Tekanan", "Massa"} {
		response := call(mux, pic, "POST", "/api/sistu/assets/"+single+"/calibrations", CalibrationInput{Common: Common{LaboratoryID: mass, Revision: index + 1, RequestID: testID()}, Function: function, CalibrationType: "UNKNOWN", CalibratedYear: 2025, DueAt: "2026-11-01", Source: "Synthetic CI previous function"})
		code(t, response, 201)
	}
	doc := call(mux, pic, "POST", "/api/sistu/documents", DocumentInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Title: "CI completion certificate", Kind: "RECORD", State: "RECORDED", Fields: []string{"Massa"}, FileName: "ci-certificate.pdf", Content: []byte("%PDF-1.4\n% disposable CI fixture\n%%EOF"), Source: "Synthetic CI certificate evidence; never production"})
	code(t, doc, 201)
	documentID := mutationID(t, doc)
	var certificateVersion string
	if err = db.QueryRow(ctx, `SELECT id::text FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid ORDER BY urutan DESC LIMIT 1`, documentID).Scan(&certificateVersion); err != nil {
		t.Fatal(err)
	}
	workflow := func() *externalCalibration {
		return &externalCalibration{Stage: "RECEIVED_LAB", Dates: externalCalibrationDates{Calibration: "2026-11-18", CalibrationComplete: "2026-11-20", CertificateIssued: "2026-11-23", ReceivedLab: "2026-11-26"}, Proofs: []externalCalibrationProof{{Purpose: "CERTIFICATE", DocumentVersionID: certificateVersion}}}
	}
	createPlan := func(name, asset string, members []recalibrationMember, ready bool) string {
		data := maintenanceData{Name: name, AssetID: asset, Year: 2026, DueYear: 2026, State: "PLANNED", CostKind: "ESTIMATE", Source: "Synthetic CI process source; original status and costs stay unchanged", Recalibration: &recalibrationDetails{Members: members}}
		if ready {
			data.ExternalCalibration = workflow()
		}
		response := call(mux, pic, "POST", "/api/sistu/maintenance", maintenanceInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", SourceKey: "ci-browser:" + testID(), Reason: "Disposable CI workflow", Data: data})
		code(t, response, 200)
		return mutationID(t, response)
	}
	singlePlan := createPlan("CI piston completion", single, nil, true)
	members := []recalibrationMember{}
	groupAssets := []string{}
	for _, serial := range []string{"CI-GROUP-A", "CI-GROUP-B", "CI-GROUP-C", "CI-GROUP-D"} {
		asset := createAsset("CI group reference "+serial, serial)
		groupAssets = append(groupAssets, asset)
		members = append(members, recalibrationMember{Name: "CI grouped member", AssetID: asset, Serial: serial})
	}
	groupPlan := createPlan("CI grouped completion", "", members, true)
	unreadyPlan := createPlan("CI process not yet received", single, nil, false)
	unlinkedPlan := createPlan("CI unresolved identity", "", nil, true)
	fixtureData := map[string]any{"laboratoryId": mass, "foreignLaboratoryId": other, "internalAssetId": internal, "singleAssetId": single, "singlePlanId": singlePlan, "groupAssetIds": groupAssets, "groupPlanId": groupPlan, "unreadyPlanId": unreadyPlan, "unlinkedPlanId": unlinkedPlan, "certificateDocumentId": documentID, "certificateVersionId": certificateVersion,
		"cookies": map[string]string{"pic": pic.cookie.Value, "foreign": foreign.cookie.Value, "director": director.cookie.Value}}
	raw, err := json.MarshalIndent(fixtureData, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(output), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(output, raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Log("Isolated real-browser fixture ready; authentication values were not logged")
}
