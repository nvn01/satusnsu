package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestIsolatedMaintenanceFollowupJourneys(t *testing.T) {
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
	var name, mass, other string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || !strings.HasPrefix(name, "p02_test") {
		t.Fatal("Refusing tests outside p02_test database")
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&mass); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	api := &API{db: db}
	mux := http.NewServeMux()
	api.RegisterMaintenanceRoutes(mux)
	pic := fixture(t, db, "lab_staff", mass, false)
	director := fixture(t, db, "snsu_mrb_director", "", false)
	code(t, call(mux, director, "GET", "/api/sistu/maintenance", nil), 403)
	code(t, call(mux, director, "GET", "/api/sistu/maintenance/summary", nil), 200)
	code(t, call(mux, pic, "GET", "/api/sistu/maintenance?lab="+other, nil), 403)
	var before int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM kalibrasi_alat`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	input := maintenanceInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Kind: "MAINTENANCE", SourceKey: "test:" + testID(), Reason: "Source-reviewed isolated fixture", Data: maintenanceData{Name: "Facility maintenance without fabricated asset", Year: 2026, State: "PLANNED", CostKind: "ESTIMATE", CostRupiah: &zero, Source: "Isolated source row"}}
	created := call(mux, pic, "POST", "/api/sistu/maintenance", input)
	code(t, created, 200)
	id := mutationID(t, created)
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance", input), 200)
	var versions int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM versi_rencana_pemeliharaan_lab WHERE rekaman_id=$1::uuid`, id).Scan(&versions); err != nil || versions != 1 {
		t.Fatal("replay duplicated history", versions, err)
	}
	input.Revision = 1
	input.RequestID = testID()
	input.Data.State = "IN_PROGRESS"
	input.Reason = "Reviewed progress"
	code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+id, input), 200)
	input.RequestID = testID()
	code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+id, input), 409)
	detail := call(mux, pic, "GET", "/api/sistu/maintenance/"+id, nil)
	code(t, detail, 200)
	var body struct {
		Item    maintenanceRecord `json:"item"`
		History []json.RawMessage `json:"history"`
	}
	if err = json.Unmarshal(detail.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.History) != 2 || body.Item.Data.AssetID != "" || body.Item.Data.CostRupiah == nil || *body.Item.Data.CostRupiah != 0 || body.Item.Data.CostKind != "ESTIMATE" {
		t.Fatal(detail.Body.String())
	}
	if _, err = db.Exec(ctx, `UPDATE versi_rencana_pemeliharaan_lab SET alasan='overwrite' WHERE rekaman_id=$1::uuid`, id); err == nil {
		t.Fatal("history is mutable")
	}
	book := excelize.NewFile()
	defer book.Close()
	if err = book.SetSheetName("Sheet1", "Rekal_MRB"); err != nil {
		t.Fatal(err)
	}
	planName := "Isolated standard " + testID()
	for cell, value := range map[string]any{"A1": "TA 2026", "A2": 1, "B2": "M", "C2": planName, "D2": "GTM", "E2": "2 MN", "G2": "Mei-Juni 2027", "H2": "Menunggu anggaran", "I2": "KRISS", "L2": 500000} {
		if err = book.SetCellValue("Rekal_MRB", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	batch := maintenanceImportInput{Common: Common{LaboratoryID: mass, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", FileName: "source.xlsx", Content: buffer.Bytes()}
	preview := call(mux, pic, "POST", "/api/sistu/maintenance/import/preview", batch)
	code(t, preview, 200)
	var parsed struct {
		Items    []maintenanceCandidate `json:"items"`
		Checksum string                 `json:"checksum"`
	}
	if err = json.Unmarshal(preview.Body.Bytes(), &parsed); err != nil || len(parsed.Items) != 1 {
		t.Fatal(preview.Body.String(), err)
	}
	if parsed.Items[0].Data.DueAt != "" || parsed.Items[0].Data.DueYear != 2027 || parsed.Items[0].Data.CostKind != "ESTIMATE" {
		t.Fatal("import lost source precision", parsed.Items[0])
	}
	batch.Reviewed = true
	batch.ExpectedChecksum = parsed.Checksum
	batch.Choices = []maintenanceImportChoice{{SourceKey: parsed.Items[0].SourceKey, Revision: 0}}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 200)
	repeat := call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch)
	code(t, repeat, 200)
	var outcome struct {
		Applied   int `json:"applied"`
		Unchanged int `json:"unchanged"`
	}
	if err = json.Unmarshal(repeat.Body.Bytes(), &outcome); err != nil || outcome.Applied != 0 || outcome.Unchanged != 1 {
		t.Fatal("repeat import duplicated a plan", repeat.Body.String(), err)
	}
	var after int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM kalibrasi_alat`).Scan(&after); err != nil || before != after {
		t.Fatal("maintenance changed calibration history", before, after, err)
	}
}
