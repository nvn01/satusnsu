package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestCIEquipmentLinks(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable GitHub Actions database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "p02_test_equipment_links" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing mutations outside the isolated equipment-links CI database")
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
		if err := db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode=$1`, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	massa, other := labID("SNSU-MASSA"), labID("SNSU-PANJANG")
	pic, foreign, director := fixture(t, db, "lab_staff", massa, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	asset := func(s session, lab, name string) string {
		t.Helper()
		response := call(mux, s, "POST", "/api/sistu/assets", AssetInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Name: name, Serial: "CI-" + testID(), Manufacturer: "Isolated fixture", State: "DRAFT", Fields: []string{"Massa"}, Source: "Disposable asset evidence"})
		code(t, response, 201)
		return mutationID(t, response)
	}
	a, b, c := asset(pic, massa, "Canonical reference A"), asset(pic, massa, "Canonical reference B"), asset(pic, massa, "Canonical reference C")
	archived, outside := asset(pic, massa, "Archived canonical reference"), asset(foreign, other, "Other laboratory reference")
	if _, err := db.Exec(ctx, `UPDATE alat_laboratorium SET status_rekaman='ARCHIVED' WHERE id=$1::uuid`, archived); err != nil {
		t.Fatal(err)
	}
	counts := func() [3]int {
		t.Helper()
		var result [3]int
		if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM alat_laboratorium),(SELECT count(*) FROM kalibrasi_alat),(SELECT count(*) FROM fakta_sertifikat)`).Scan(&result[0], &result[1], &result[2]); err != nil {
			t.Fatal(err)
		}
		return result
	}
	beforeCounts := counts()
	detail := func(id string) maintenanceRecord {
		t.Helper()
		response := call(mux, pic, "GET", "/api/sistu/maintenance/"+id, nil)
		code(t, response, 200)
		var body struct {
			Item maintenanceRecord `json:"item"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Item
	}
	clone := func(value maintenanceData) maintenanceData {
		t.Helper()
		raw, _ := json.Marshal(value)
		var result maintenanceData
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	save := func(record maintenanceRecord, data maintenanceData, request string, status int) {
		t.Helper()
		response := call(mux, pic, "PUT", "/api/sistu/maintenance/"+record.ID, maintenanceInput{Common: Common{LaboratoryID: massa, Revision: record.Revision, RequestID: request}, Kind: record.Kind, SourceKey: record.SourceKey, Reason: "Explicit reviewed canonical equipment mapping", Data: data})
		code(t, response, status)
	}
	create := func(data maintenanceData, source string) maintenanceRecord {
		t.Helper()
		response := call(mux, pic, "POST", "/api/sistu/maintenance", maintenanceInput{Common: Common{LaboratoryID: massa, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", SourceKey: source, Reason: "Disposable reviewed source plan", Data: data})
		code(t, response, 200)
		return detail(mutationID(t, response))
	}
	related := func(assetID string) []maintenanceRecord {
		t.Helper()
		response := call(mux, pic, "GET", "/api/sistu/assets/"+assetID, nil)
		code(t, response, 200)
		var body struct {
			Plans []maintenanceRecord `json:"relatedPlans"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Plans
	}
	amount := int64(100000)
	singleData := maintenanceData{Name: "Single source function", Year: 2026, DueYear: 2026, State: "PLANNED", CostKind: "ESTIMATE", CostRupiah: &amount, Source: "Literal isolated source", Recalibration: &recalibrationDetails{Serial: "Single literal serial"}}
	single := create(singleData, "ci-single:"+testID())
	groupData := clone(singleData)
	groupData.Name = "Grouped source functions"
	groupData.Recalibration = &recalibrationDetails{Members: []recalibrationMember{{Name: "Flow function A", Serial: "Literal A"}, {Name: "Flow function B", Serial: "Literal B"}, {Name: "Shared physical reference function", Serial: "Literal A"}, {Name: "Flow function D", Serial: "Literal D"}}}
	group := create(groupData, "ci-group:"+testID())
	summary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa+"&year=2026", nil)
	code(t, summary, 200)
	beforeSummary := summary.Body.String()
	singleLinked := clone(single.Data)
	singleLinked.AssetID = a
	save(single, singleLinked, testID(), 200)
	single = detail(single.ID)
	groupLinked := clone(group.Data)
	for i, id := range []string{a, b, a, c} {
		groupLinked.Recalibration.Members[i].AssetID = id
	}
	replayRequest := testID()
	save(group, groupLinked, replayRequest, 200)
	save(group, groupLinked, replayRequest, 200)
	changedReplay := clone(groupLinked)
	changedReplay.Recalibration.Members[0].AssetID = b
	save(group, changedReplay, replayRequest, 409)
	save(group, groupLinked, testID(), 409)
	group = detail(group.ID)
	if group.Revision != 2 || group.VersionID == "" || group.Hash == maintenanceBusinessHash(groupData) || group.Data.Recalibration.Members[2].AssetID != a {
		t.Fatal("mapping did not append one hashed revision or lost shared-asset functions", group)
	}
	var linkCount, versions int
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM tautan_anggota_rekalibrasi WHERE versi_id=$1::uuid),(SELECT count(*) FROM versi_rencana_pemeliharaan_lab WHERE rekaman_id=$2::uuid)`, group.VersionID, group.ID).Scan(&linkCount, &versions); err != nil || linkCount != 4 || versions != 2 {
		t.Fatal("group evidence or replay duplicated/lost links", linkCount, versions, err)
	}
	if currentSummary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa+"&year=2026", nil); currentSummary.Code != 200 || currentSummary.Body.String() != beforeSummary {
		t.Fatal("linking multiplied plan/cost aggregates", currentSummary.Body.String())
	}
	if plans := related(a); len(plans) != 2 {
		t.Fatal("shared member functions must return one grouped plan, plus the single plan", plans)
	}
	for _, forbidden := range []string{outside, archived} {
		bad := clone(group.Data)
		bad.Recalibration.Members[0].AssetID = forbidden
		save(group, bad, testID(), 400)
		badSingle := clone(single.Data)
		badSingle.AssetID = forbidden
		save(single, badSingle, testID(), 400)
	}
	if after := detail(group.ID); after.Revision != group.Revision || after.Hash != group.Hash {
		t.Fatal("failed foreign/archived mapping partially wrote a revision", after)
	}
	code(t, call(mux, foreign, "GET", "/api/sistu/maintenance/"+group.ID, nil), 404)
	code(t, call(mux, director, "GET", "/api/sistu/assets/"+a, nil), 403)
	code(t, call(mux, director, "PUT", "/api/sistu/maintenance/"+group.ID, maintenanceInput{Common: Common{LaboratoryID: massa, Revision: group.Revision, RequestID: testID()}, Kind: group.Kind, SourceKey: group.SourceKey, Reason: "Unauthorized", Data: group.Data}), 403)
	// Annual plans are separate source records even when they use one asset.
	annualData := clone(single.Data)
	annualData.Year, annualData.DueYear = 2027, 2027
	annual := create(annualData, "ci-annual:"+testID())
	if plans := related(a); len(plans) != 3 {
		t.Fatal("annual source plans were deduplicated by physical identity", plans)
	}
	// An older client's omitted member IDs preserve unchanged source rows.
	omitted := clone(group.Data)
	for i := range omitted.Recalibration.Members {
		omitted.Recalibration.Members[i].AssetID = ""
		omitted.Recalibration.Members[i].assetIDSpecified = false
	}
	save(group, omitted, testID(), 200)
	group = detail(group.ID)
	if group.Data.Recalibration.Members[0].AssetID != a || group.Data.Recalibration.Members[1].AssetID != b {
		t.Fatal("omitted optional fields dropped manual maps")
	}
	reordered := clone(omitted)
	reordered.Recalibration.Members[0], reordered.Recalibration.Members[1] = reordered.Recalibration.Members[1], reordered.Recalibration.Members[0]
	save(group, reordered, testID(), 409)
	priorVersion := group.VersionID
	unlinked := clone(group.Data)
	for _, i := range []int{0, 2} {
		unlinked.Recalibration.Members[i].AssetID = ""
		unlinked.Recalibration.Members[i].assetIDSpecified = true
	}
	save(group, unlinked, testID(), 200)
	group = detail(group.ID)
	if plans := related(a); len(plans) != 2 {
		t.Fatal("reverse lookup followed old-version member links", plans)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM tautan_anggota_rekalibrasi WHERE versi_id=$1::uuid`, priorVersion).Scan(&linkCount); err != nil || linkCount != 4 {
		t.Fatal("unlink changed historical FK evidence", linkCount, err)
	}
	for _, statement := range []string{`UPDATE tautan_anggota_rekalibrasi SET urutan_anggota=99 WHERE versi_id=$1::uuid`, `DELETE FROM tautan_anggota_rekalibrasi WHERE versi_id=$1::uuid`} {
		if _, err := db.Exec(ctx, statement, priorVersion); err == nil {
			t.Fatal("member FK evidence is mutable")
		}
	}
	if _, err := db.Exec(ctx, `INSERT INTO tautan_anggota_rekalibrasi(versi_id,urutan_anggota,alat_id) VALUES($1::uuid,1,$2::uuid)`, testID(), a); err == nil {
		t.Fatal("link accepted an unavailable version reference")
	}
	if _, err := db.Exec(ctx, `INSERT INTO tautan_anggota_rekalibrasi(versi_id,urutan_anggota,alat_id) VALUES($1::uuid,1,$2::uuid)`, group.VersionID, a); err == nil {
		t.Fatal("link added equipment absent from its own immutable member JSON")
	}
	// Exercise DB scope and deferred completeness independently of HTTP checks.
	for _, test := range []struct {
		name, asset string
		insert      bool
	}{{"foreign lab FK", outside, true}, {"archived FK", archived, true}, {"missing normalized evidence", a, false}} {
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		invalid := clone(group.Data)
		invalid.Recalibration.Members[0].AssetID = test.asset
		raw, _ := json.Marshal(invalid)
		var versionID string
		err = tx.QueryRow(ctx, `INSERT INTO versi_rencana_pemeliharaan_lab(rekaman_id,urutan,data,hash_isi,alasan,aktor_id,id_permintaan,hash_permintaan) SELECT rekaman_id,100,$2::jsonb,repeat('a',64),'DB constraint fixture',aktor_id,$3::uuid,repeat('b',64) FROM versi_rencana_pemeliharaan_lab WHERE id=$1::uuid RETURNING id::text`, group.VersionID, raw, testID()).Scan(&versionID)
		if err != nil {
			_ = tx.Rollback(ctx)
			t.Fatal(err)
		}
		if test.insert {
			_, err = tx.Exec(ctx, `INSERT INTO tautan_anggota_rekalibrasi(versi_id,urutan_anggota,alat_id) VALUES($1::uuid,1,$2::uuid)`, versionID, test.asset)
			_ = tx.Rollback(ctx)
		} else {
			err = tx.Commit(ctx)
		}
		if err == nil {
			t.Fatal("database accepted " + test.name)
		}
	}
	archivedPlan := clone(annual.Data)
	archivedPlan.State, archivedPlan.Notes = "ARCHIVED", "Explicit reviewed archival"
	save(annual, archivedPlan, testID(), 200)
	if plans := related(a); len(plans) != 1 || plans[0].ID != single.ID {
		t.Fatal("reverse current plans included an archived plan or duplicate member occurrence", plans)
	}

	// Real import path: unchanged source retains maps, reordered source is a
	// review conflict. The workbook has one grouped slot and one shared cost.
	book := excelize.NewFile()
	defer book.Close()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(book.SetSheetName("Sheet1", recalibrationCalendarSheet))
	for cell, value := range map[string]any{"A3": "Laboratorium", "B3": "Alat / Standar", "E3": "No. Seri", "H3": 2026, "A5": "Massa", "B5": "Import function A", "E5": "IMPORT-A", "B6": "Import function B", "E6": "IMPORT-B", "H5": 0, "A7": "Estimasi Biaya per Tahun*", "K9": "Realisasi", "K10": "Rencana", "K11": "Proses"} {
		check(book.SetCellValue(recalibrationCalendarSheet, cell, value))
	}
	check(book.MergeCell(recalibrationCalendarSheet, "A5", "A6"))
	check(book.MergeCell(recalibrationCalendarSheet, "H5", "H6"))
	for color, cells := range map[string][]string{"00FF00": {"J9"}, "FF0000": {"J10", "H5"}, "FFFF00": {"J11"}} {
		style, err := book.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
		check(err)
		for _, cell := range cells {
			check(book.SetCellStyle(recalibrationCalendarSheet, cell, cell, style))
		}
	}
	buffer, err := book.WriteToBuffer()
	check(err)
	batch := maintenanceImportInput{Common: Common{LaboratoryID: massa, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", FileName: "ci-equipment-links.xlsx", Content: buffer.Bytes()}
	preview := func(input maintenanceImportInput) ([]maintenanceCandidate, string) {
		t.Helper()
		response := call(mux, pic, "POST", "/api/sistu/maintenance/import/preview", input)
		code(t, response, 200)
		var body struct {
			Items    []maintenanceCandidate `json:"items"`
			Checksum string                 `json:"checksum"`
		}
		check(json.Unmarshal(response.Body.Bytes(), &body))
		return body.Items, body.Checksum
	}
	items, checksum := preview(batch)
	if len(items) != 1 || len(items[0].Data.Recalibration.Members) != 2 {
		t.Fatal("fixture lost grouped calendar grain", items)
	}
	batch.ExpectedChecksum, batch.Reviewed, batch.Choices = checksum, true, []maintenanceImportChoice{{SourceKey: items[0].SourceKey}}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 200)
	items, _ = preview(batch)
	imported := detail(items[0].ID)
	calendarSummary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa+"&year=2026", nil)
	code(t, calendarSummary, 200)
	mapped := clone(imported.Data)
	mapped.Recalibration.Members[0].AssetID, mapped.Recalibration.Members[1].AssetID = a, b
	save(imported, mapped, testID(), 200)
	imported = detail(imported.ID)
	// Two member links still represent one plan with one zero-valued estimate.
	linkedSummary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa+"&year=2026", nil)
	code(t, linkedSummary, 200)
	if calendarSummary.Body.String() != linkedSummary.Body.String() {
		t.Fatal("member mapping multiplied grouped calendar counts/costs", linkedSummary.Body.String())
	}
	corrected := clone(imported.Data)
	corrected.State, corrected.Notes = "IN_PROGRESS", "Reviewed PIC correction retained across source append"
	save(imported, corrected, testID(), 200)
	imported = detail(imported.ID)
	items, _ = preview(batch)
	if items[0].Status != "SAME" || items[0].Data.Recalibration.Members[0].AssetID != a {
		t.Fatal("same-file preview lost reviewed mapping", items)
	}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 200)
	if got := detail(imported.ID); got.Revision != imported.Revision || got.Hash != imported.Hash || got.Data.SourceChecksum != checksum || got.Data.Recalibration.Source.Range != "H5:H6" {
		t.Fatal("repeat import rewrote mapping/source evidence", got)
	}
	// Appending an unrelated slot changes the file checksum, but the old slot
	// and member literal rows remain exactly the same. Its old provenance and
	// all later PIC corrections must survive while only the new plan is added.
	for cell, value := range map[string]any{"A7": "Massa", "B7": "Appended independent function", "E7": "IMPORT-C", "H7": 123, "A8": "Estimasi Biaya per Tahun*"} {
		check(book.SetCellValue(recalibrationCalendarSheet, cell, value))
	}
	style, err := book.GetCellStyle(recalibrationCalendarSheet, "H5")
	check(err)
	check(book.SetCellStyle(recalibrationCalendarSheet, "H7", "H7", style))
	appended, err := book.WriteToBuffer()
	check(err)
	batch.Content, batch.RequestID = appended.Bytes(), testID()
	items, checksum = preview(batch)
	if len(items) != 2 || items[0].Status != "SAME" || items[0].ID != imported.ID || items[0].Data.Recalibration.Members[0].AssetID != a || items[0].Data.State != "IN_PROGRESS" || items[1].Status != "NEW" {
		t.Fatal("appended source lost mappings/corrections or duplicated its existing slot", items)
	}
	batch.ExpectedChecksum, batch.Choices = checksum, []maintenanceImportChoice{{SourceKey: items[0].SourceKey, Revision: items[0].Revision}, {SourceKey: items[1].SourceKey}}
	applied := call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch)
	code(t, applied, 200)
	var importResult struct {
		Applied   int `json:"applied"`
		Unchanged int `json:"unchanged"`
	}
	check(json.Unmarshal(applied.Body.Bytes(), &importResult))
	if importResult.Applied != 1 || importResult.Unchanged != 1 {
		t.Fatal("append did not preserve one source plan and add exactly one independent plan", importResult)
	}
	if got := detail(imported.ID); got.Revision != imported.Revision || got.Hash != imported.Hash || got.Data.SourceChecksum != imported.Data.SourceChecksum {
		t.Fatal("source append rewrote prior audited mapping/provenance", got)
	}
	check(book.SetCellValue(recalibrationCalendarSheet, "B5", "Import function B"))
	check(book.SetCellValue(recalibrationCalendarSheet, "B6", "Import function A"))
	check(book.SetCellValue(recalibrationCalendarSheet, "E5", "IMPORT-B"))
	check(book.SetCellValue(recalibrationCalendarSheet, "E6", "IMPORT-A"))
	changed, err := book.WriteToBuffer()
	check(err)
	batch.Content, batch.RequestID = changed.Bytes(), testID()
	items, checksum = preview(batch)
	if items[0].Status != "CONFLICT" || hasMaintenanceAssetLinks(items[0].Data) {
		t.Fatal("reordered source auto-transferred equipment links", items)
	}
	batch.ExpectedChecksum, batch.Choices = checksum, []maintenanceImportChoice{{SourceKey: items[0].SourceKey}}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 409)
	if got := detail(imported.ID); got.Revision != imported.Revision || got.Hash != imported.Hash {
		t.Fatal("source conflict partially changed an audited plan", got)
	}
	if after := counts(); after != beforeCounts {
		t.Fatal("equipment linking created assets, calibrations or certificates", beforeCounts, after)
	}
}
