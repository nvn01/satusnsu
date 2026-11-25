package sistu

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestCIRecalibrationWorkflow(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable GitHub Actions database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "p02_test_recalibration_workflow" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing mutations outside the isolated recalibration-workflow CI database")
	}
	ctx := context.Background()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	labID := func(code string) string {
		t.Helper()
		var id string
		check(db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode=$1`, code).Scan(&id))
		return id
	}
	massa, other := labID("SNSU-MASSA"), labID("SNSU-PANJANG")
	pic, foreign, director := fixture(t, db, "lab_staff", massa, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	assetResponse := call(mux, pic, "POST", "/api/sistu/assets", AssetInput{Common: Common{LaboratoryID: massa, RequestID: testID()}, Name: "Workflow reference", Serial: testID(), State: "DRAFT", Source: "Disposable source evidence"})
	code(t, assetResponse, 201)
	asset := mutationID(t, assetResponse)
	// Omitted type remains genuinely unknown, despite an NMI-looking provider.
	for i, kind := range []string{"", "INTERNAL", "EXTERNAL"} {
		input := CalibrationInput{Common: Common{LaboratoryID: massa, Revision: i + 1, RequestID: testID()}, CalibrationType: kind, CalibratedYear: 2026, Source: "Explicit source reference; SPARTA text is not an integration", Provider: "KRISS KOREA", Function: "Function " + strconv.Itoa(i)}
		code(t, call(mux, pic, "POST", "/api/sistu/assets/"+asset+"/calibrations", input), 201)
	}
	assetDetail := call(mux, pic, "GET", "/api/sistu/assets/"+asset, nil)
	code(t, assetDetail, 200)
	var assetBody struct {
		Calibrations []Calibration `json:"calibrations"`
	}
	check(json.Unmarshal(assetDetail.Body.Bytes(), &assetBody))
	types := map[string]bool{}
	for _, c := range assetBody.Calibrations {
		types[c.CalibrationType] = true
	}
	if len(assetBody.Calibrations) != 3 || !types["UNKNOWN"] || !types["INTERNAL"] || !types["EXTERNAL"] {
		t.Fatal("explicit types or unknown history lost", assetDetail.Body.String())
	}
	var omittedNull bool
	check(db.QueryRow(ctx, `SELECT jenis_kalibrasi IS NULL FROM kalibrasi_alat WHERE alat_laboratorium_id=$1::uuid AND fungsi_pengukuran='Function 0'`, asset).Scan(&omittedNull))
	if !omittedNull {
		t.Fatal("omitted type was backfilled/inferred")
	}
	code(t, call(mux, pic, "POST", "/api/sistu/assets/"+asset+"/calibrations", CalibrationInput{Common: Common{LaboratoryID: massa, Revision: 4, RequestID: testID()}, CalibrationType: "PROVIDER_DERIVED", CalibratedYear: 2026, Source: "Invalid fixture"}), 400)
	versions := func(s session, id string) []Version {
		t.Helper()
		r := call(mux, s, "GET", "/api/sistu/documents/"+id, nil)
		code(t, r, 200)
		var body struct {
			Versions []Version `json:"versions"`
		}
		check(json.Unmarshal(r.Body.Bytes(), &body))
		return body.Versions
	}
	document := func(s session, lab, name string, content bool) (string, string, DocumentInput) {
		t.Helper()
		input := DocumentInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Title: name, Kind: "RECORD", State: "DRAFT", Source: "Explicit test evidence", VersionLabel: "v1", FileName: "evidence.pdf", Content: []byte("%PDF-1.4\n" + name + testID() + "\n%%EOF")}
		if !content {
			input.Content = nil
			input.SourceURL = "https://example.com/catalogue/" + testID()
		}
		response := call(mux, s, "POST", "/api/sistu/documents", input)
		code(t, response, 201)
		id := mutationID(t, response)
		return id, versions(s, id)[0].ID, input
	}
	quoteDoc, quoteVersion, quoteInput := document(pic, massa, "Quotation source", true)
	_, certificateVersion, _ := document(pic, massa, "Certificate source A", true)
	_, certificateVersionB, _ := document(pic, massa, "Certificate source B", true)
	_, foreignVersion, _ := document(foreign, other, "Foreign quotation", true)
	_, metadataVersion, _ := document(pic, massa, "Catalogue without bytes", false)
	archivedDoc, archivedVersion, _ := document(pic, massa, "Already archived evidence", true)
	_, revokedVersion, _ := document(pic, massa, "Captured source evidence", true)
	_, err = db.Exec(ctx, `UPDATE dokumen_laboratorium SET status_rekaman='ARCHIVED' WHERE id=$1::uuid`, archivedDoc)
	check(err)
	duplicate := quoteInput
	duplicate.RequestID = testID()
	duplicate.Title = "Duplicate upload name"
	duplicateResponse := call(mux, pic, "POST", "/api/sistu/documents", duplicate)
	code(t, duplicateResponse, 409)
	var duplicateBody struct {
		ExistingID string `json:"existingId"`
	}
	check(json.Unmarshal(duplicateResponse.Body.Bytes(), &duplicateBody))
	if duplicateBody.ExistingID != quoteDoc {
		t.Fatal("same-file conflict did not identify reusable existing document", duplicateResponse.Body.String())
	}
	clone := func(data maintenanceData) maintenanceData {
		t.Helper()
		raw, _ := json.Marshal(data)
		var next maintenanceData
		check(json.Unmarshal(raw, &next))
		return next
	}
	detail := func(id string) maintenanceRecord {
		t.Helper()
		response := call(mux, pic, "GET", "/api/sistu/maintenance/"+id, nil)
		code(t, response, 200)
		var body struct {
			Item maintenanceRecord `json:"item"`
		}
		check(json.Unmarshal(response.Body.Bytes(), &body))
		return body.Item
	}
	inputFor := func(record maintenanceRecord, data maintenanceData, request string) maintenanceInput {
		return maintenanceInput{Common: Common{LaboratoryID: massa, Revision: record.Revision, RequestID: request}, Kind: record.Kind, SourceKey: record.SourceKey, Reason: "Reviewed explicit process update", Data: data}
	}
	save := func(record maintenanceRecord, data maintenanceData, request string, status int) {
		t.Helper()
		code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+record.ID, inputFor(record, data, request)), status)
	}
	amount, zero, estimate, quotation := int64(100958000), int64(0), int64(900000), int64(800000)
	data := maintenanceData{Name: "Grouped original source", Year: 2026, DueYear: 2026, State: "REPORTED", CostKind: "UNKNOWN", CostRupiah: &amount, Provider: "KRISS KOREA", Source: "Literal original workbook", Recalibration: &recalibrationDetails{Members: []recalibrationMember{{Name: "Function A", Serial: "Literal A", AssetID: asset}, {Name: "Function B", Serial: "Literal B", AssetID: asset}}}}
	create := call(mux, pic, "POST", "/api/sistu/maintenance", maintenanceInput{Common: Common{LaboratoryID: massa, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", SourceKey: "workflow:" + testID(), Reason: "Isolated source", Data: data})
	code(t, create, 200)
	plan := detail(mutationID(t, create))
	originalVersion, originalHash := plan.VersionID, plan.Hash
	if plan.Data.ExternalCalibration != nil {
		t.Fatal("historical plan acquired an inferred process", plan)
	}
	counts := func() [4]int {
		t.Helper()
		var result [4]int
		check(db.QueryRow(ctx, `SELECT (SELECT count(*) FROM alat_laboratorium),(SELECT count(*) FROM kalibrasi_alat),(SELECT count(*) FROM fakta_sertifikat),(SELECT count(*) FROM versi_dokumen_laboratorium)`).Scan(&result[0], &result[1], &result[2], &result[3]))
		return result
	}
	beforeCounts := counts()
	beforeSummary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa+"&year=2026", nil)
	code(t, beforeSummary, 200)
	workflow := clone(plan.Data)
	workflow.ExternalCalibration = &externalCalibration{Stage: "PLANNING", Costs: externalCalibrationCosts{Estimate: &estimate, Quotation: &quotation, Calibration: &zero, OutboundShipping: &zero}, OutboundForwarder: "Explicit outbound forwarder", ReturnForwarder: "Explicit return forwarder", Proofs: []externalCalibrationProof{{Purpose: "QUOTATION", DocumentVersionID: quoteVersion}, {Purpose: "CERTIFICATE", DocumentVersionID: certificateVersion}, {Purpose: "CERTIFICATE", DocumentVersionID: certificateVersionB, Section: "Function B"}}}
	replay := testID()
	save(plan, workflow, replay, 200)
	save(plan, workflow, replay, 200)
	differentReplay := clone(workflow)
	differentReplay.ExternalCalibration.Stage = "QUOTATION"
	save(plan, differentReplay, replay, 409)
	plan = detail(plan.ID)
	if plan.Revision != 2 || len(plan.WorkflowEvidence) != 3 || plan.Hash == originalHash {
		t.Fatal("atomic process revision/proofs/replay failed", plan)
	}
	var ownerLinks, memberLinks int
	check(db.QueryRow(ctx, `SELECT (SELECT count(*) FROM bukti_rekalibrasi_eksternal WHERE versi_id=$1::uuid),(SELECT count(*) FROM tautan_anggota_rekalibrasi WHERE versi_id=$1::uuid)`, plan.VersionID).Scan(&ownerLinks, &memberLinks))
	if ownerLinks != 3 || memberLinks != 2 {
		t.Fatal("process lost normalized proof or member links", ownerLinks, memberLinks)
	}
	for _, p := range plan.WorkflowEvidence {
		if !p.Target.HasFile || p.Target.Checksum == "" || p.Target.ID != p.DocumentVersionID {
			t.Fatal("server source snapshot incomplete", p)
		}
	}
	response := call(mux, pic, "GET", "/api/sistu/maintenance/"+plan.ID, nil)
	var totalsBody struct {
		Item struct {
			ExternalTotals externalCalibrationTotals `json:"externalTotals"`
		} `json:"item"`
	}
	check(json.Unmarshal(response.Body.Bytes(), &totalsBody))
	if totalsBody.Item.ExternalTotals.Shipping != nil || totalsBody.Item.ExternalTotals.Actual != nil {
		t.Fatal("partial process costs acquired totals")
	}
	for _, invalidProof := range []string{foreignVersion, metadataVersion, archivedVersion, testID()} {
		invalid := clone(plan.Data)
		invalid.ExternalCalibration.Proofs = append(invalid.ExternalCalibration.Proofs, externalCalibrationProof{Purpose: "QUOTATION", DocumentVersionID: invalidProof})
		save(plan, invalid, testID(), 400)
	}
	invalid := clone(plan.Data)
	invalid.ExternalCalibration.Dates = externalCalibrationDates{Planning: "2026-11-25", ReceivedLab: "2026-11-24"}
	save(plan, invalid, testID(), 400)
	tooMuch := int64(1000000000000001)
	invalid = clone(plan.Data)
	invalid.ExternalCalibration.Costs.ReturnShipping = &tooMuch
	save(plan, invalid, testID(), 400)
	forgedJSON, _ := json.Marshal(inputFor(plan, plan.Data, testID()))
	var forged map[string]any
	check(json.Unmarshal(forgedJSON, &forged))
	forged["data"].(map[string]any)["externalCalibration"].(map[string]any)["proofs"].([]any)[0].(map[string]any)["target"] = map[string]any{"title": "Forged source snapshot"}
	code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+plan.ID, forged), 400)
	if after := detail(plan.ID); after.Revision != plan.Revision || after.Hash != plan.Hash {
		t.Fatal("invalid process partially wrote a revision", after)
	}
	code(t, call(mux, director, "GET", "/api/sistu/maintenance/"+plan.ID, nil), 403)
	code(t, call(mux, foreign, "GET", "/api/sistu/maintenance/"+plan.ID, nil), 404)
	code(t, call(mux, director, "PUT", "/api/sistu/maintenance/"+plan.ID, inputFor(plan, plan.Data, testID())), 403)
	code(t, call(mux, pic, "GET", "/api/sistu/evidence/options?kind=DOCUMENT&lab="+other, nil), 403)
	outsidePilot := inputFor(plan, plan.Data, testID())
	outsidePilot.LaboratoryID, outsidePilot.Revision, outsidePilot.SourceKey = other, 0, "outside-pilot:"+testID()
	code(t, call(mux, foreign, "POST", "/api/sistu/maintenance", outsidePilot), 403)
	// A new document version never moves an existing pin or its stored snapshot.
	var oldQuote externalCalibrationEvidence
	for _, p := range plan.WorkflowEvidence {
		if p.Purpose == "QUOTATION" {
			oldQuote = p
		}
	}
	quoteInput.RequestID, quoteInput.Revision, quoteInput.VersionLabel = testID(), 1, "v2"
	quoteInput.Content = []byte("%PDF-1.4\nExplicit second source version\n%%EOF")
	code(t, call(mux, pic, "POST", "/api/sistu/documents/"+quoteDoc+"/versions", quoteInput), 201)
	if versions(pic, quoteDoc)[0].ID == quoteVersion {
		t.Fatal("new evidence version fixture failed")
	}
	beforeCounts[3]++
	// Advance all stages explicitly with sparse dates; source state stays REPORTED.
	for _, stage := range externalCalibrationStages[2:] {
		next := clone(plan.Data)
		next.ExternalCalibration.Stage = stage
		save(plan, next, testID(), 200)
		plan = detail(plan.ID)
		if plan.Data.State != "REPORTED" || plan.Data.At != "" || plan.Data.CostKind != "UNKNOWN" || *plan.Data.CostRupiah != amount || plan.Data.ExternalCalibration.Dates != (externalCalibrationDates{}) {
			t.Fatal("stage inferred historical facts", plan)
		}
		for _, p := range plan.WorkflowEvidence {
			if p.Purpose == "QUOTATION" && (p.DocumentVersionID != quoteVersion || p.Target != oldQuote.Target) {
				t.Fatal("pin/snapshot drifted to latest document", p)
			}
		}
	}
	// Retaining an already pinned archived catalogue entry is allowed; changing
	// its purpose is a new binding and must be rejected.
	_, err = db.Exec(ctx, `UPDATE dokumen_laboratorium SET status_rekaman='ARCHIVED' WHERE id=$1::uuid`, quoteDoc)
	check(err)
	known := clone(plan.Data)
	known.ExternalCalibration.Costs.ReturnShipping = &zero
	save(plan, known, testID(), 200)
	plan = detail(plan.ID)
	if totals := plan.Data.ExternalCalibration.Costs.totals(); totals.Actual == nil || *totals.Actual != 0 {
		t.Fatal("explicit zero actual total lost")
	}
	newPurpose := clone(plan.Data)
	newPurpose.ExternalCalibration.Proofs = append(newPurpose.ExternalCalibration.Proofs, externalCalibrationProof{Purpose: "CERTIFICATE", DocumentVersionID: quoteVersion})
	save(plan, newPurpose, testID(), 400)
	// Older full-form clients may omit/null the new envelope without dropping it.
	beforeWorkflow, _ := json.Marshal(plan.Data.ExternalCalibration)
	omitted := clone(plan.Data)
	omitted.ExternalCalibration = nil
	save(plan, omitted, testID(), 200)
	plan = detail(plan.ID)
	afterWorkflow, _ := json.Marshal(plan.Data.ExternalCalibration)
	if !bytes.Equal(beforeWorkflow, afterWorkflow) {
		t.Fatal("omitted optional process dropped facts")
	}
	raw, _ := json.Marshal(inputFor(plan, omitted, testID()))
	var nullInput map[string]any
	check(json.Unmarshal(raw, &nullInput))
	nullInput["data"].(map[string]any)["externalCalibration"] = nil
	code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+plan.ID, nullInput), 200)
	plan = detail(plan.ID)
	afterWorkflow, _ = json.Marshal(plan.Data.ExternalCalibration)
	if !bytes.Equal(beforeWorkflow, afterWorkflow) {
		t.Fatal("null optional process dropped facts")
	}
	// Compare-and-append concurrency: exactly one new request wins the revision.
	results := make(chan int, 2)
	for _, note := range []string{"Concurrent A", "Concurrent B"} {
		next := clone(plan.Data)
		next.Notes = note
		input := inputFor(plan, next, testID())
		go func() { results <- call(mux, pic, "PUT", "/api/sistu/maintenance/"+plan.ID, input).Code }()
	}
	x, y := <-results, <-results
	if !(x == 200 && y == 409 || x == 409 && y == 200) {
		t.Fatal("concurrent updates lost revision protection", x, y)
	}
	plan = detail(plan.ID)
	concurrentReplay := inputFor(plan, plan.Data, testID())
	for range 2 {
		go func() { results <- call(mux, pic, "PUT", "/api/sistu/maintenance/"+plan.ID, concurrentReplay).Code }()
	}
	if x, y = <-results, <-results; x != 200 || y != 200 {
		t.Fatal("concurrent identical replay failed", x, y)
	}
	plan = detail(plan.ID)
	if afterSummary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa+"&year=2026", nil); afterSummary.Code != 200 || afterSummary.Body.String() != beforeSummary.Body.String() {
		t.Fatal("workflow multiplied plan/cost aggregates", afterSummary.Body.String())
	}
	if after := counts(); after != beforeCounts {
		t.Fatal("process stage created asset/calibration/certificate/document rows", beforeCounts, after)
	}
	var unchangedHash string
	check(db.QueryRow(ctx, `SELECT hash_isi FROM versi_rencana_pemeliharaan_lab WHERE id=$1::uuid`, originalVersion).Scan(&unchangedHash))
	if unchangedHash != originalHash {
		t.Fatal("historical plan changed")
	}
	// Proof FK evidence is immutable and cannot be detached from its own JSON.
	for _, statement := range []string{`UPDATE bukti_rekalibrasi_eksternal SET referensi_bagian='changed' WHERE versi_id=$1::uuid`, `DELETE FROM bukti_rekalibrasi_eksternal WHERE versi_id=$1::uuid`} {
		if _, err := db.Exec(ctx, statement, plan.VersionID); err == nil {
			t.Fatal("proof evidence was mutable")
		}
	}
	if _, err := db.Exec(ctx, `INSERT INTO bukti_rekalibrasi_eksternal(versi_id,kegunaan,versi_dokumen_id,referensi_bagian,cuplikan_sumber) VALUES($1::uuid,'CERTIFICATE',$2::uuid,'','{}')`, plan.VersionID, foreignVersion); err == nil {
		t.Fatal("proof FK accepted evidence outside owner JSON/laboratory")
	}
	// An insert cannot commit an owner JSON with missing normalized proof rows.
	tx, err := db.Begin(ctx)
	check(err)
	raw, _ = json.Marshal(plan.Data)
	var incompleteVersion string
	err = tx.QueryRow(ctx, `INSERT INTO versi_rencana_pemeliharaan_lab(rekaman_id,urutan,data,hash_isi,alasan,aktor_id,id_permintaan,hash_permintaan) SELECT rekaman_id,100,$2::jsonb,repeat('a',64),'Missing evidence fixture',aktor_id,$3::uuid,repeat('b',64) FROM versi_rencana_pemeliharaan_lab WHERE id=$1::uuid RETURNING id::text`, plan.VersionID, raw, testID()).Scan(&incompleteVersion)
	check(err)
	for i, member := range plan.Data.Recalibration.Members {
		_, err = tx.Exec(ctx, `INSERT INTO tautan_anggota_rekalibrasi(versi_id,urutan_anggota,alat_id) VALUES($1::uuid,$2,$3::uuid)`, incompleteVersion, i+1, member.AssetID)
		check(err)
	}
	if err = tx.Commit(ctx); err == nil {
		t.Fatal("owner without normalized evidence committed")
	}
	// Export has one plan row and separately normalized proof rows, with exact
	// zero/unknown source/process costs and the pinned version checksum.
	exported := call(mux, pic, "GET", "/api/sistu/maintenance/export?lab="+massa+"&kind=RECALIBRATION_PLAN", nil)
	code(t, exported, 200)
	book, err := excelize.OpenReader(bytes.NewReader(exported.Body.Bytes()))
	check(err)
	details, err := book.GetRows("Rincian")
	check(err)
	proofRows, err := book.GetRows("Bukti proses")
	check(err)
	check(book.Close())
	foundPlan, foundQuote := 0, false
	for _, row := range details[1:] {
		if row[0] == plan.ID {
			foundPlan++
			columns := map[string]string{}
			for i, key := range details[0] {
				if i < len(row) {
					columns[key] = row[i]
				}
			}
			if columns["Biaya Rp"] != "100958000" || columns["Jenis biaya"] != "UNKNOWN" || columns["Total aktual Rp (lengkap)"] != "0" || columns["Penawaran Rp"] != "800000" {
				t.Fatal("export mixed or lost source/process costs", columns)
			}
		}
	}
	for _, row := range proofRows[1:] {
		if row[0] == plan.ID && row[3] == "QUOTATION" {
			foundQuote = row[4] == quoteVersion && row[8] == oldQuote.Target.Checksum
		}
	}
	if foundPlan != 1 || !foundQuote {
		t.Fatal("export plan grain or pinned proof drift", foundPlan, foundQuote)
	}
	// Capture fixtures are created only in this disposable DB. Disabled Drive
	// sources fail before any external network access, both new and retained.
	revoke := func(version string) {
		t.Helper()
		source, file := testID(), testID()
		_, err := db.Exec(ctx, `INSERT INTO sumber_dokumen_sistu(id,laboratorium_id,jenis,nama,folder_induk,aktif,status_pemeriksaan,dibuat_oleh,id_permintaan,hash_permintaan) SELECT $1::uuid,$2::uuid,'DRIVE','Revoked disposable source',$1::text,false,'ACCESS_DENIED',aktor_id,$3::uuid,repeat('c',64) FROM versi_rencana_pemeliharaan_lab WHERE id=$4::uuid`, source, massa, testID(), plan.VersionID)
		check(err)
		_, err = db.Exec(ctx, `INSERT INTO berkas_sumber_sistu(id,sumber_id,laboratorium_id,id_berkas_sumber,jalur,nama_berkas,jenis_media,dokumen_id,versi_dokumen_id) SELECT $1::uuid,$2::uuid,$3::uuid,$1::text,'fixture','fixture.pdf','application/pdf',dokumen_id,id FROM versi_dokumen_laboratorium WHERE id=$4::uuid`, file, source, massa, version)
		check(err)
		_, err = db.Exec(ctx, `INSERT INTO versi_berkas_sumber_sistu(berkas_id,versi_dokumen_id,versi_sumber,checksum_sha256) SELECT $1::uuid,id,'fixture',checksum_sha256 FROM versi_dokumen_laboratorium WHERE id=$2::uuid`, file, version)
		check(err)
	}
	revoke(revokedVersion)
	denied := clone(plan.Data)
	denied.ExternalCalibration.Proofs = append(denied.ExternalCalibration.Proofs, externalCalibrationProof{Purpose: "QUOTATION", DocumentVersionID: revokedVersion})
	save(plan, denied, testID(), 403)
	revoke(certificateVersion)
	denied = clone(plan.Data)
	denied.Notes = "Unrelated cost edit must not lease revoked proof"
	save(plan, denied, testID(), 403)
	if after := detail(plan.ID); after.Revision != plan.Revision || after.Hash != plan.Hash {
		t.Fatal("revoked proof partially wrote new owner", after)
	}
	// Explicit reset/removal is a new audited revision, leaving old pin history.
	reset := clone(plan.Data)
	reset.ExternalCalibration = &externalCalibration{}
	save(plan, reset, testID(), 200)
	resetPlan := detail(plan.ID)
	if resetPlan.Data.ExternalCalibration.Stage != "UNKNOWN" || len(resetPlan.WorkflowEvidence) != 0 {
		t.Fatal("explicit reset retained current stage/proof", resetPlan)
	}
	var oldProofs int
	check(db.QueryRow(ctx, `SELECT count(*) FROM bukti_rekalibrasi_eksternal WHERE versi_id=$1::uuid`, plan.VersionID).Scan(&oldProofs))
	if oldProofs != 3 {
		t.Fatal("reset removed historical evidence")
	}
	reattach := clone(resetPlan.Data)
	reattach.ExternalCalibration.Proofs = []externalCalibrationProof{{Purpose: "QUOTATION", DocumentVersionID: quoteVersion}}
	save(resetPlan, reattach, testID(), 400)
	// Generic source imports preserve the new envelope BEFORE business-hash
	// comparison; repeated source remains SAME and genuine edits retain process.
	sourceBook := excelize.NewFile()
	defer sourceBook.Close()
	check(sourceBook.SetSheetName("Sheet1", "Rekal_MRB"))
	name := "Workflow import " + testID()
	for cell, value := range map[string]any{"A1": "TA 2026", "A2": 1, "B2": "M", "C2": name, "D2": "GTM", "E2": "2 MN", "G2": "Mei-Juni 2027", "H2": "Menunggu anggaran", "I2": "KRISS", "L2": 500000} {
		check(sourceBook.SetCellValue("Rekal_MRB", cell, value))
	}
	buffer, err := sourceBook.WriteToBuffer()
	check(err)
	batch := maintenanceImportInput{Common: Common{LaboratoryID: massa, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", FileName: "workflow-source.xlsx", Content: buffer.Bytes()}
	preview := func() ([]maintenanceCandidate, string) {
		t.Helper()
		r := call(mux, pic, "POST", "/api/sistu/maintenance/import/preview", batch)
		code(t, r, 200)
		var b struct {
			Items    []maintenanceCandidate `json:"items"`
			Checksum string                 `json:"checksum"`
		}
		check(json.Unmarshal(r.Body.Bytes(), &b))
		return b.Items, b.Checksum
	}
	items, sum := preview()
	if len(items) != 1 || items[0].Status != "NEW" {
		t.Fatal("isolated import fixture is not new", items)
	}
	batch.ExpectedChecksum, batch.Reviewed, batch.Choices = sum, true, []maintenanceImportChoice{{SourceKey: items[0].SourceKey}}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 200)
	items, _ = preview()
	imported := detail(items[0].ID)
	process := clone(imported.Data)
	process.ExternalCalibration = &externalCalibration{Stage: "QUOTATION", Costs: externalCalibrationCosts{Quotation: &zero}}
	save(imported, process, testID(), 200)
	imported = detail(imported.ID)
	items, _ = preview()
	if items[0].Status != "SAME" || items[0].Data.ExternalCalibration == nil || items[0].Data.ExternalCalibration.Stage != "QUOTATION" {
		t.Fatal("unchanged source forever CHANGED or lost process", items)
	}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 200)
	if got := detail(imported.ID); got.Revision != imported.Revision || got.Hash != imported.Hash {
		t.Fatal("same import appended/dropped workflow", got)
	}
	check(sourceBook.SetCellValue("Rekal_MRB", "L2", 600000))
	buffer, err = sourceBook.WriteToBuffer()
	check(err)
	batch.Content, batch.RequestID = buffer.Bytes(), testID()
	items, sum = preview()
	if items[0].Status != "CHANGED" || items[0].Data.ExternalCalibration == nil {
		t.Fatal("changed source dropped optional process", items)
	}
	batch.ExpectedChecksum, batch.Choices = sum, []maintenanceImportChoice{{SourceKey: items[0].SourceKey, Revision: items[0].Revision}}
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/import/apply", batch), 200)
	if got := detail(imported.ID); got.Data.ExternalCalibration.Stage != "QUOTATION" || *got.Data.CostRupiah != 600000 || *got.Data.ExternalCalibration.Costs.Quotation != 0 {
		t.Fatal("source update replaced process costs/stage", got)
	}
	if after := counts(); after != beforeCounts {
		t.Fatal("imports/process created unrelated calibration evidence", beforeCounts, after)
	}
	// Ensure appended headers did not relabel UNKNOWN imported actual records.
	if !strings.Contains(string(assetDetail.Body.Bytes()), `"calibrationType":"UNKNOWN"`) {
		t.Fatal("unknown calibration type unavailable")
	}
}
