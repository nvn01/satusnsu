package portal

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

func TestCIRecalibrationCalendarJourney(t *testing.T) {
	dsn := os.Getenv("RECALIBRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable GitHub Actions database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "satusnsu_ci" ||
		(cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing fixture writes outside the isolated CI database")
	}
	ctx := context.Background()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	labID := func(code string) string {
		t.Helper()
		var id string
		if err := db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode=$1 AND aktif`, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	mass, length, tkLab := labID("SNSU-MASSA"), labID("SNSU-PANJANG"), labID("SNSU-KELISTRIKAN")
	pic := feedbackTestUser(t, db, "lab_staff", mass, false)
	foreign := feedbackTestUser(t, db, "lab_staff", length, false)
	director := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	mux := http.NewServeMux()
	registerSpartaRoutes(mux, "satusnsu-test", db)
	call := func(s feedbackTestSession, method, path string, body any, expected int, result any) string {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if s.cookie != nil {
			request.AddCookie(s.cookie)
		}
		request.Header.Set("Origin", s.origin)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-SatuSNSU-Request", "sistu")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		feedbackExpect(t, response, expected)
		if result != nil {
			if err = json.Unmarshal(response.Body.Bytes(), result); err != nil {
				t.Fatal(err)
			}
		}
		return response.Body.String()
	}
	const register = "/api/sistu/maintenance"
	const calendar = "/api/analytics/recalibration-calendar"
	data := map[string]any{"name": "Standar Massa CI", "dueYear": 2026, "state": "PLANNED", "costKind": "ESTIMATE",
		"costRupiah": 0, "source": "Evidence-private-fixture", "recalibration": map[string]any{"serial": "Serial-private-fixture"}}
	body := map[string]any{"laboratoryId": mass, "kind": "RECALIBRATION_PLAN", "sourceKey": "manual:" + feedbackTestID(),
		"revision": 0, "requestId": feedbackTestID(), "reason": "Fixture pencatatan", "data": data}
	call(director, "POST", register, body, 403, nil)
	call(foreign, "POST", register, body, 403, nil)
	var saved struct {
		ID       string
		Revision int
		Replayed bool
	}
	call(pic, "POST", register, body, 200, &saved)
	id := saved.ID
	call(pic, "POST", register, body, 200, &saved)
	if !saved.Replayed || saved.ID != id || saved.Revision != 1 {
		t.Fatal("create replay changed the record", saved)
	}
	call(feedbackTestSession{}, "GET", calendar, nil, 401, nil)
	call(pic, "GET", calendar, nil, 403, nil)
	call(tk, "GET", calendar, nil, 403, nil)
	call(deputy, "GET", calendar+"?directorate=mrb", nil, 403, nil)
	call(director, "GET", calendar+"?lab="+tkLab, nil, 403, nil)
	call(director, "GET", register+"/"+id, nil, 403, nil)
	call(foreign, "GET", register+"/"+id, nil, 404, nil)
	var result struct{ Items []calendarSchedule }
	output := call(director, "GET", calendar+"?year=2026&lab="+mass, nil, 200, &result)
	if len(result.Items) != 1 || result.Items[0].ID != id || result.Items[0].DueYear != 2026 || result.Items[0].DueAt != "" ||
		result.Items[0].CostRupiah == nil || *result.Items[0].CostRupiah != 0 || strings.Contains(output, "private-fixture") {
		t.Fatal("projection lost precision or exposed private fields", output)
	}
	body["revision"], body["requestId"] = 1, feedbackTestID()
	data["recalibration"].(map[string]any)["month"] = 8
	data["externalCalibration"] = map[string]any{"stage": "OUTBOUND_SHIPPING", "dates": map[string]any{"outboundShipping": "2026-07-11"},
		"costs": map[string]any{"calibration": 12000, "outboundShipping": 0}, "outboundForwarder": "Forwarder-private-fixture"}
	call(foreign, "PUT", register+"/"+id, body, 403, nil)
	call(pic, "PUT", register+"/"+id, body, 200, &saved)
	call(director, "GET", calendar+"?year=2026&lab="+mass, nil, 200, &result)
	if saved.Revision != 2 || len(result.Items) != 1 || result.Items[0].Month != 8 {
		t.Fatal("month update not reflected")
	}
	output = call(director, "GET", calendar+"?year=2026&lab="+mass, nil, 200, &result)
	projected := result.Items[0]
	if projected.Stage != "OUTBOUND_SHIPPING" || projected.ActualCosts.Calibration == nil || *projected.ActualCosts.Calibration != 12000 ||
		projected.ActualCosts.OutboundShipping == nil || *projected.ActualCosts.OutboundShipping != 0 || projected.ActualCosts.ReturnShipping != nil ||
		projected.CostRupiah == nil || *projected.CostRupiah != 0 || strings.Contains(output, "private-fixture") {
		t.Fatal("director projection changed missing/zero costs, source amount, workflow stage or private boundaries", output)
	}
	body["requestId"] = feedbackTestID()
	call(pic, "PUT", register+"/"+id, body, 409, nil)
	body["revision"], body["requestId"] = 2, feedbackTestID()
	data["dueAt"], data["dueYear"], data["at"] = "2027-04-17", 0, "2027-04-20"
	delete(data["recalibration"].(map[string]any), "month")
	call(pic, "PUT", register+"/"+id, body, 200, &saved)
	call(director, "GET", calendar+"?year=2026&lab="+mass, nil, 200, &result)
	if len(result.Items) != 0 {
		t.Fatal("calendar filter followed the old year")
	}
	call(director, "GET", calendar+"?year=2027&lab="+mass, nil, 200, &result)
	var detail struct{ History []json.RawMessage }
	call(pic, "GET", register+"/"+id, nil, 200, &detail)
	if len(result.Items) != 1 || result.Items[0].DueAt != "2027-04-17" || result.Items[0].ActualAt != "2027-04-20" || len(detail.History) != 3 {
		t.Fatal("date update or revision history lost", result, detail.History)
	}
	legacy := map[string]any{"laboratoryId": mass, "kind": "RECALIBRATION_PLAN", "sourceKey": "legacy:" + feedbackTestID(),
		"revision": 0, "requestId": feedbackTestID(), "reason": "Fixture rekaman lama",
		"data": map[string]any{"name": "Rekaman lama CI", "year": 2027, "dueYear": 2027, "state": "REPORTED", "costKind": "UNKNOWN", "source": "Fixture sumber lama"}}
	call(pic, "POST", register, legacy, 200, nil)

	book := excelize.NewFile()
	defer book.Close()
	const sheet = "Kalender Rekal (Tahun)"
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(book.SetSheetName("Sheet1", sheet))
	for cell, value := range map[string]any{"A3": "Laboratorium", "B3": "Alat / Standar", "E3": "No. Seri", "H3": 2027,
		"A5": "Massa", "B5": "Rekaman lama CI", "H5": 0, "A6": "Massa", "B6": "Jadwal Excel CI", "H6": 0,
		"A7": "Estimasi Biaya per Tahun*", "K9": "Rencana", "K10": "Proses", "K11": "Realisasi"} {
		check(book.SetCellValue(sheet, cell, value))
	}
	for cell, color := range map[string]string{"H5": "FF0000", "H6": "FF0000", "J9": "FF0000", "J10": "FFFF00", "J11": "00FF00"} {
		style, e := book.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
		check(e)
		check(book.SetCellStyle(sheet, cell, cell, style))
	}
	content, err := book.WriteToBuffer()
	check(err)
	batch := map[string]any{"laboratoryId": mass, "kind": "RECALIBRATION_PLAN", "fileName": "test.xlsx", "content": content.Bytes()}
	var preview struct {
		Checksum string
		Items    []struct{ SourceKey, Status, ID string }
	}
	call(pic, "POST", register+"/import/preview", batch, 200, &preview)
	if len(preview.Items) != 2 || preview.Items[0].Status != "CONFLICT" || preview.Items[1].Status != "NEW" {
		t.Fatal("overlap was not held for reconciliation", preview)
	}
	batch["expectedChecksum"], batch["reviewed"], batch["requestId"] = preview.Checksum, true, feedbackTestID()
	batch["choices"] = []map[string]any{{"sourceKey": preview.Items[1].SourceKey, "revision": 0}}
	var applied struct{ Applied, Unchanged int }
	call(pic, "POST", register+"/import/apply", batch, 200, &applied)
	if applied.Applied != 1 {
		t.Fatal("selected source slot did not apply", applied)
	}
	call(pic, "POST", register+"/import/preview", batch, 200, &preview)
	importedID := preview.Items[1].ID
	importedDetail := call(pic, "GET", register+"/"+importedID, nil, 200, nil)
	var record struct{ Item struct{ Data map[string]any } }
	check(json.Unmarshal([]byte(importedDetail), &record))
	record.Item.Data["provider"] = "NMI hasil koreksi CI"
	edit := map[string]any{"laboratoryId": mass, "kind": "RECALIBRATION_PLAN", "sourceKey": preview.Items[1].SourceKey,
		"revision": 1, "requestId": feedbackTestID(), "reason": "Koreksi sumber", "data": record.Item.Data}
	call(pic, "PUT", register+"/"+importedID, edit, 200, &saved)
	call(pic, "POST", register+"/import/apply", batch, 200, &applied)
	if applied.Applied != 0 || applied.Unchanged != 1 || !strings.Contains(call(pic, "GET", register+"/"+importedID, nil, 200, nil), "NMI hasil koreksi CI") {
		t.Fatal("repeat import overwrote a corrected plan", applied)
	}
}
