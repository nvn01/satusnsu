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

func TestCIRecalibrationCompletion(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable GitHub Actions database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "p02_test_recalibration_completion" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing mutations outside the isolated recalibration-completion CI database")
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
	var massa, other string
	check(db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&massa))
	check(db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-PANJANG'`).Scan(&other))
	pic, foreign, director := fixture(t, db, "lab_staff", massa, false), fixture(t, db, "lab_staff", other, false), fixture(t, db, "snsu_mrb_director", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	asset := func(s session, lab string) string {
		t.Helper()
		response := call(mux, s, "POST", "/api/sistu/assets", AssetInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Name: "Disposable completion reference", Serial: testID(), State: "DRAFT", Source: "Explicit isolated source"})
		code(t, response, 201)
		return mutationID(t, response)
	}
	a, b, outsider := asset(pic, massa), asset(pic, massa), asset(foreign, other)
	for i, function := range []string{"Pressure", "Mass"} {
		code(t, call(mux, pic, "POST", "/api/sistu/assets/"+a+"/calibrations", CalibrationInput{Common: Common{LaboratoryID: massa, RequestID: testID(), Revision: i + 1}, Function: function, CalibratedYear: 2025, DueYear: 2026, Source: "Original function history; unknown type"}), 201)
	}
	document := func(s session, lab string, stored bool) (string, string) {
		t.Helper()
		input := DocumentInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Title: "Disposable certificate " + testID(), Kind: "RECORD", State: "DRAFT", Source: "Explicit isolated certificate", VersionLabel: "v1", FileName: "certificate.pdf", Content: []byte("%PDF-1.4\n" + testID() + "\n%%EOF")}
		if !stored {
			input.Content, input.SourceURL = nil, "https://example.com/"+testID()
		}
		response := call(mux, s, "POST", "/api/sistu/documents", input)
		code(t, response, 201)
		id := mutationID(t, response)
		var version string
		check(db.QueryRow(ctx, `SELECT id::text FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid AND urutan=1`, id).Scan(&version))
		return id, version
	}
	docID, certificate := document(pic, massa, true)
	_, unrelated := document(pic, massa, true)
	_, foreignProof := document(foreign, other, true)
	_, metadata := document(pic, massa, false)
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
	newPlan := func(single string, members []recalibrationMember, proof string, stage string) maintenanceRecord {
		t.Helper()
		amount := int64(100958000)
		data := maintenanceData{Name: "Literal grouped/source plan", AssetID: single, Year: 2026, DueYear: 2026, State: "REPORTED", CostKind: "UNKNOWN", CostRupiah: &amount, Provider: "Source provider is not an actual result", Source: "Literal workbook source", Recalibration: &recalibrationDetails{Members: members}, ExternalCalibration: &externalCalibration{Stage: stage, Dates: externalCalibrationDates{CertificateIssued: "2026-11-24", ReceivedLab: "2026-11-26"}, Proofs: []externalCalibrationProof{{Purpose: "CERTIFICATE", DocumentVersionID: proof}}}}
		if proof == "" {
			data.ExternalCalibration.Proofs = nil
		}
		response := call(mux, pic, "POST", "/api/sistu/maintenance", maintenanceInput{Common: Common{LaboratoryID: massa, RequestID: testID()}, Kind: "RECALIBRATION_PLAN", SourceKey: "completion:" + testID(), Reason: "Isolated explicit source", Data: data})
		code(t, response, 200)
		return detail(mutationID(t, response))
	}
	plan := newPlan("", []recalibrationMember{{Name: "Pressure source", AssetID: a}, {Name: "Mass source", AssetID: a}, {Name: "Second physical asset", AssetID: b}}, certificate, "RECEIVED_LAB")
	input := recalibrationCompletionInput{Common: Common{LaboratoryID: massa, Revision: plan.Revision, RequestID: testID()}, Confirmed: true, Reason: "PIC reviewed actual certificate; manual schedule", Records: []recalibrationCompletionRowInput{
		{AssetID: a, AssetRevision: 3, Function: "Pressure", CalibratedAt: "2026-11-20", DueAt: "2030-11-20", Certificate: "CERT-P", DocumentVersionID: certificate, Provider: "Explicit actual provider", Result: "Literal result text"},
		{AssetID: a, AssetRevision: 3, Function: "Mass", CalibratedAt: "2026-11-21", Certificate: "CERT-M", DocumentVersionID: certificate},
		{AssetID: b, AssetRevision: 1, CalibratedAt: "2026-11-22", DueAt: "2026-11-22", Certificate: "CERT-B", DocumentVersionID: certificate},
	}}
	clone := func(v recalibrationCompletionInput) recalibrationCompletionInput {
		v.Records = append([]recalibrationCompletionRowInput(nil), v.Records...)
		v.RequestID = testID()
		return v
	}
	// Counts, immutable payload hashes, links and asset revisions prove no
	// partial calibration/audit/link survives a rejected or rolled-back write.
	fingerprint := func() string {
		t.Helper()
		var value string
		check(db.QueryRow(ctx, `SELECT jsonb_build_object('assets',(SELECT jsonb_agg(to_jsonb(a) ORDER BY a.id) FROM alat_laboratorium a),'calibrations',(SELECT jsonb_agg(to_jsonb(c) ORDER BY c.id) FROM kalibrasi_alat c),'events',(SELECT count(*) FROM riwayat_sistu),'links',(SELECT count(*) FROM dokumen_alat),'plans',(SELECT jsonb_agg(to_jsonb(v) ORDER BY v.id) FROM versi_rencana_pemeliharaan_lab v),'documents',(SELECT count(*) FROM versi_dokumen_laboratorium),'completion',(SELECT count(*) FROM penyelesaian_rekalibrasi),'results',(SELECT count(*) FROM hasil_penyelesaian_rekalibrasi))::text`).Scan(&value))
		return value
	}
	for _, tc := range []struct {
		name string
		edit func(*recalibrationCompletionInput)
		want int
	}{
		{"explicit PIC confirmation", func(v *recalibrationCompletionInput) { v.Confirmed = false }, 400},
		{"stale plan", func(v *recalibrationCompletionInput) { v.Revision++ }, 409},
		{"stale asset", func(v *recalibrationCompletionInput) { v.Records[2].AssetRevision++ }, 409},
		{"missing physical asset", func(v *recalibrationCompletionInput) { v.Records = v.Records[:2] }, 400},
		{"foreign physical asset", func(v *recalibrationCompletionInput) { v.Records[2].AssetID = outsider }, 400},
		{"certificate not pinned", func(v *recalibrationCompletionInput) { v.Records[1].DocumentVersionID = unrelated }, 400},
		{"foreign certificate", func(v *recalibrationCompletionInput) { v.Records[1].DocumentVersionID = foreignProof }, 400},
		{"metadata only", func(v *recalibrationCompletionInput) { v.Records[1].DocumentVersionID = metadata }, 400},
		{"no exact actual date", func(v *recalibrationCompletionInput) { v.Records[1].CalibratedAt = "" }, 400},
		{"after receipt", func(v *recalibrationCompletionInput) { v.Records[1].CalibratedAt = "2026-11-27" }, 400},
		{"after known certificate issuance", func(v *recalibrationCompletionInput) { v.Records[1].CalibratedAt = "2026-11-25" }, 400},
		{"due before actual", func(v *recalibrationCompletionInput) { v.Records[1].DueAt = "2026-11-01" }, 400},
		{"general over known functions", func(v *recalibrationCompletionInput) {
			v.Records = []recalibrationCompletionRowInput{v.Records[0], v.Records[2]}
			v.Records[0].Function = ""
		}, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := clone(input)
			tc.edit(&v)
			before := fingerprint()
			code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", v), tc.want)
			if fingerprint() != before {
				t.Fatal("rejection mutated business evidence")
			}
		})
	}
	beforeDenied := fingerprint()
	code(t, call(mux, foreign, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", input), 403)
	code(t, call(mux, director, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", input), 403)
	code(t, call(mux, session{}, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", input), 401)
	code(t, call(mux, director, "GET", "/api/sistu/recalibration/overview?lab="+massa, nil), 403)
	code(t, call(mux, foreign, "GET", "/api/sistu/recalibration/overview?lab="+massa, nil), 403)
	if fingerprint() != beforeDenied {
		t.Fatal("authorization failure mutated records")
	}
	// A failure after one actual row was already appended must roll back all
	// rows, receipt, document links, revisions and audits in the transaction.
	_, err = db.Exec(ctx, `CREATE FUNCTION completion_ci_reject_row() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.ringkasan_hasil='CI_ROLLBACK_SECOND_ROW' THEN RAISE EXCEPTION 'Disposable injected second-row failure'; END IF; RETURN NEW; END; $$; CREATE TRIGGER completion_ci_reject_row BEFORE INSERT ON kalibrasi_alat FOR EACH ROW EXECUTE FUNCTION completion_ci_reject_row()`)
	check(err)
	rollback := clone(input)
	rollback.Records[1].Result = "CI_ROLLBACK_SECOND_ROW"
	beforeRollback := fingerprint()
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", rollback), 503)
	if fingerprint() != beforeRollback {
		t.Fatal("mid-transaction failure leaked an actual row or changed source evidence")
	}
	_, err = db.Exec(ctx, `DROP TRIGGER completion_ci_reject_row ON kalibrasi_alat; DROP FUNCTION completion_ci_reject_row()`)
	check(err)
	// Case variants still bind the same UUID and retain retry semantics.
	input.Records[0].DocumentVersionID = strings.ToUpper(certificate)
	input.Records[0].AssetID = strings.ToUpper(a)
	beforeData, _ := json.Marshal(plan.Data)
	beforeSummary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa, nil)
	code(t, beforeSummary, 200)
	response := call(mux, pic, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", input)
	code(t, response, 201)
	var body struct {
		Completion recalibrationCompletion `json:"completion"`
		Replayed   bool                    `json:"replayed"`
	}
	check(json.Unmarshal(response.Body.Bytes(), &body))
	if body.Replayed || body.Completion.PlanID != plan.ID || body.Completion.PlanVersionID != plan.VersionID || body.Completion.PlanRevision != plan.Revision || len(body.Completion.Records) != 3 || body.Completion.Actor.ID == "" || body.Completion.Actor.Name == "" {
		t.Fatal("completion receipt lost owner/actor/record evidence", response.Body.String())
	}
	for _, row := range body.Completion.Records {
		if row.CalibrationID == "" || row.Source == "" || row.Proof.ID != certificate || row.Proof.ParentID != docID || !row.Proof.HasFile || row.Proof.Checksum == "" {
			t.Fatal("actual row lost immutable certificate provenance", row)
		}
	}
	if row := body.Completion.Records[1]; row.DueAt != "" || row.Provider != "" || row.Result != "" || row.Notes != "" {
		t.Fatal("blank actual values were inferred from process/source", row)
	}
	after := detail(plan.ID)
	afterData, _ := json.Marshal(after.Data)
	if string(beforeData) != string(afterData) || after.Revision != plan.Revision || after.Hash != plan.Hash || after.VersionID != plan.VersionID || after.Completion == nil {
		t.Fatal("completion rewrote plan source, cost, dates or version")
	}
	if summary := call(mux, pic, "GET", "/api/sistu/maintenance/summary?lab="+massa, nil); summary.Body.String() != beforeSummary.Body.String() {
		t.Fatal("grouped plan cost was duplicated by completion", summary.Body.String())
	}
	var actualRows, resultRows, linkedDocs, aRevision, bRevision, externalRows int
	check(db.QueryRow(ctx, `SELECT (SELECT count(*) FROM kalibrasi_alat),(SELECT count(*) FROM hasil_penyelesaian_rekalibrasi),(SELECT count(*) FROM dokumen_alat WHERE dokumen_id=$1::uuid),(SELECT revisi FROM alat_laboratorium WHERE id=$2::uuid),(SELECT revisi FROM alat_laboratorium WHERE id=$3::uuid),(SELECT count(*) FROM kalibrasi_alat WHERE jenis_kalibrasi='EXTERNAL')`, docID, a, b).Scan(&actualRows, &resultRows, &linkedDocs, &aRevision, &bRevision, &externalRows))
	if actualRows != 5 || resultRows != 3 || linkedDocs != 2 || aRevision != 5 || bRevision != 2 || externalRows != 3 {
		t.Fatal("physical/function counts, revisions, certificate links or external type incorrect", actualRows, resultRows, linkedDocs, aRevision, bRevision, externalRows)
	}
	beforeReplay := fingerprint()
	response = call(mux, pic, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", input)
	code(t, response, 200)
	check(json.Unmarshal(response.Body.Bytes(), &body))
	if !body.Replayed || fingerprint() != beforeReplay {
		t.Fatal("identical retry appended duplicate results")
	}
	changed := input
	changed.Reason = "Different payload on same key"
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", changed), 409)
	secondPIC := fixture(t, db, "lab_staff", massa, false)
	code(t, call(mux, secondPIC, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", input), 409)
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+plan.ID+"/complete", clone(input)), 409)
	code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+plan.ID, maintenanceInput{Common: Common{LaboratoryID: massa, Revision: plan.Revision, RequestID: testID()}, Kind: plan.Kind, SourceKey: plan.SourceKey, Reason: "Attempt mutation after completion", Data: plan.Data}), 409)
	if fingerprint() != beforeReplay {
		t.Fatal("duplicate completion or edit changed closed cycle")
	}
	// Read endpoints expose the same receipt, including reverse asset links.
	for _, path := range []string{"/api/sistu/maintenance?lab=" + massa, "/api/sistu/assets/" + a} {
		read := call(mux, pic, "GET", path, nil)
		code(t, read, 200)
		if !strings.Contains(read.Body.String(), body.Completion.ID) {
			t.Fatal("receipt missing from list/reverse read", path)
		}
	}
	overviewResponse := call(mux, pic, "GET", "/api/sistu/recalibration/overview?lab="+massa, nil)
	code(t, overviewResponse, 200)
	var overview recalibrationOverview
	check(json.Unmarshal(overviewResponse.Body.Bytes(), &overview))
	if overview.Plans.Total != 1 || overview.Plans.Completed != 1 || overview.Plans.Grouped != 1 || overview.Plans.LinkedSourceMembers != 3 || overview.Plans.DistinctLinkedAssets != 2 || overview.CalibrationTypes.External.Records != 3 || overview.CalibrationTypes.External.Assets != 2 {
		t.Fatal("overview changed canonical/function/group grain", overviewResponse.Body.String())
	}
	// DB evidence cannot be edited, deleted, extended in a later transaction,
	// or followed by a replacement plan version outside the HTTP guard.
	for _, sql := range []string{
		`UPDATE penyelesaian_rekalibrasi SET alasan='changed' WHERE id=$1::uuid`,
		`DELETE FROM penyelesaian_rekalibrasi WHERE id=$1::uuid`,
		`UPDATE hasil_penyelesaian_rekalibrasi SET revisi_alat=revisi_alat+1 WHERE penyelesaian_id=$1::uuid`,
	} {
		if _, err = db.Exec(ctx, sql, body.Completion.ID); err == nil {
			t.Fatal("immutable receipt accepted mutation", sql)
		}
	}
	beforeLate := fingerprint()
	_, err = db.Exec(ctx, `WITH fresh AS (INSERT INTO kalibrasi_alat(alat_laboratorium_id,jenis_kalibrasi,dikalibrasi_pada,nomor_sertifikat,referensi_sumber) VALUES($2::uuid,'EXTERNAL','2026-11-20','LATE-APPEND','Disposable late insert') RETURNING id) INSERT INTO hasil_penyelesaian_rekalibrasi(penyelesaian_id,urutan,alat_id,revisi_alat,kalibrasi_id,versi_dokumen_id,cuplikan_bukti) SELECT $1::uuid,99,$2::uuid,5,fresh.id,$3::uuid,'{}'::jsonb FROM fresh`, body.Completion.ID, a, certificate)
	if err == nil || !strings.Contains(err.Error(), "sealed to its insertion transaction") || fingerprint() != beforeLate {
		t.Fatal("old receipt was not sealed against fresh late records", err)
	}
	_, err = db.Exec(ctx, `INSERT INTO versi_rencana_pemeliharaan_lab(rekaman_id,urutan,data,hash_isi,alasan,aktor_id,id_permintaan,hash_permintaan) SELECT rekaman_id,urutan+1,data,hash_isi,'Illegal replacement',aktor_id,$2::uuid,hash_permintaan FROM versi_rencana_pemeliharaan_lab WHERE id=$1::uuid`, plan.VersionID, testID())
	if err == nil {
		t.Fatal("completed plan accepted a replacement version")
	}
	// More persisted eligibility cases use a fresh unconsumed asset revision.
	c := asset(pic, massa)
	missingDatePlan := newPlan(c, nil, certificate, "RECEIVED_LAB")
	missingDate := missingDatePlan.Data
	processCopy := *missingDate.ExternalCalibration
	missingDate.ExternalCalibration = &processCopy
	missingDate.ExternalCalibration.Dates.ReceivedLab = ""
	code(t, call(mux, pic, "PUT", "/api/sistu/maintenance/"+missingDatePlan.ID, maintenanceInput{Common: Common{LaboratoryID: massa, Revision: missingDatePlan.Revision, RequestID: testID()}, Kind: missingDatePlan.Kind, SourceKey: missingDatePlan.SourceKey, Reason: "Explicitly unknown receipt date", Data: missingDate}), 200)
	missingDateInput := recalibrationCompletionInput{Common: Common{LaboratoryID: massa, Revision: missingDatePlan.Revision + 1, RequestID: testID()}, Confirmed: true, Reason: "No date must not be inferred", Records: []recalibrationCompletionRowInput{{AssetID: c, AssetRevision: 1, CalibratedAt: "2026-11-20", Certificate: "CERT-C", DocumentVersionID: certificate}}}
	beforeMissingDate := fingerprint()
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+missingDatePlan.ID+"/complete", missingDateInput), 400)
	if fingerprint() != beforeMissingDate {
		t.Fatal("missing persisted receipt date inferred or mutated actual history")
	}
	for _, tc := range []struct {
		name         string
		members      []recalibrationMember
		proof, stage string
	}{
		{"unlinked group", []recalibrationMember{{Name: "Linked", AssetID: c}, {Name: "Unresolved"}}, certificate, "RECEIVED_LAB"},
		{"not received", nil, certificate, "CALIBRATION"},
		{"no certificate proof", nil, "", "RECEIVED_LAB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			single := c
			if len(tc.members) > 0 {
				single = ""
			}
			p := newPlan(single, tc.members, tc.proof, tc.stage)
			v := recalibrationCompletionInput{Common: Common{LaboratoryID: massa, Revision: p.Revision, RequestID: testID()}, Confirmed: true, Reason: "Explicit eligibility test", Records: []recalibrationCompletionRowInput{{AssetID: c, AssetRevision: 1, CalibratedAt: "2026-11-20", Certificate: "CERT-C", DocumentVersionID: certificate}}}
			before := fingerprint()
			code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+p.ID+"/complete", v), 400)
			if before != fingerprint() {
				t.Fatal("ineligible persisted plan mutated actual history")
			}
		})
	}
	archivedPlan := newPlan(c, nil, certificate, "RECEIVED_LAB")
	_, err = db.Exec(ctx, `UPDATE alat_laboratorium SET status_rekaman='ARCHIVED' WHERE id=$1::uuid`, c)
	check(err)
	archivedInput := recalibrationCompletionInput{Common: Common{LaboratoryID: massa, Revision: archivedPlan.Revision, RequestID: testID()}, Confirmed: true, Reason: "Archived reference rejected", Records: []recalibrationCompletionRowInput{{AssetID: c, AssetRevision: 1, CalibratedAt: "2026-11-20", Certificate: "CERT-C", DocumentVersionID: certificate}}}
	beforeArchive := fingerprint()
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+archivedPlan.ID+"/complete", archivedInput), 409)
	if beforeArchive != fingerprint() {
		t.Fatal("archived asset acquired actual history")
	}
	// A persisted pin is not a perpetual lease after document archival.
	d := asset(pic, massa)
	archiveDoc, archiveVersion := document(pic, massa, true)
	archiveProofPlan := newPlan(d, nil, archiveVersion, "RECEIVED_LAB")
	_, err = db.Exec(ctx, `UPDATE dokumen_laboratorium SET status_rekaman='ARCHIVED' WHERE id=$1::uuid`, archiveDoc)
	check(err)
	archiveProofInput := recalibrationCompletionInput{Common: Common{LaboratoryID: massa, Revision: archiveProofPlan.Revision, RequestID: testID()}, Confirmed: true, Reason: "Archived document rejected", Records: []recalibrationCompletionRowInput{{AssetID: d, AssetRevision: 1, CalibratedAt: "2026-11-20", Certificate: "CERT-D", DocumentVersionID: archiveVersion}}}
	beforeArchive = fingerprint()
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+archiveProofPlan.ID+"/complete", archiveProofInput), 400)
	if beforeArchive != fingerprint() {
		t.Fatal("archived certificate acquired new actual binding")
	}
	// Explicitly revoked captured sources are checked even for retained pins.
	_, revokedVersion := document(pic, massa, true)
	revokedPlan := newPlan(d, nil, revokedVersion, "RECEIVED_LAB")
	source, file := testID(), testID()
	_, err = db.Exec(ctx, `INSERT INTO sumber_dokumen_sistu(id,laboratorium_id,jenis,nama,folder_induk,aktif,status_pemeriksaan,dibuat_oleh,id_permintaan,hash_permintaan) SELECT $1::uuid,$2::uuid,'DRIVE','Revoked disposable source',$1::text,false,'ACCESS_DENIED',aktor_id,$3::uuid,repeat('c',64) FROM versi_rencana_pemeliharaan_lab WHERE id=$4::uuid`, source, massa, testID(), revokedPlan.VersionID)
	check(err)
	_, err = db.Exec(ctx, `INSERT INTO berkas_sumber_sistu(id,sumber_id,laboratorium_id,id_berkas_sumber,jalur,nama_berkas,jenis_media,dokumen_id,versi_dokumen_id) SELECT $1::uuid,$2::uuid,$3::uuid,$1::text,'fixture','fixture.pdf','application/pdf',dokumen_id,id FROM versi_dokumen_laboratorium WHERE id=$4::uuid`, file, source, massa, revokedVersion)
	check(err)
	_, err = db.Exec(ctx, `INSERT INTO versi_berkas_sumber_sistu(berkas_id,versi_dokumen_id,versi_sumber,checksum_sha256) SELECT $1::uuid,id,'fixture',checksum_sha256 FROM versi_dokumen_laboratorium WHERE id=$2::uuid`, file, revokedVersion)
	check(err)
	revokedInput := archiveProofInput
	revokedInput.Common = Common{LaboratoryID: massa, Revision: revokedPlan.Revision, RequestID: testID()}
	revokedInput.Records = append([]recalibrationCompletionRowInput(nil), archiveProofInput.Records...)
	revokedInput.Records[0].DocumentVersionID = revokedVersion
	beforeRevoked := fingerprint()
	code(t, call(mux, pic, "POST", "/api/sistu/maintenance/"+revokedPlan.ID+"/complete", revokedInput), 403)
	if beforeRevoked != fingerprint() {
		t.Fatal("revoked source produced actual calibration")
	}
	// Two different requests for one eligible plan have one winner.
	e := asset(pic, massa)
	concurrentPlan := newPlan(e, nil, certificate, "RECEIVED_LAB")
	concurrentInput := recalibrationCompletionInput{Common: Common{LaboratoryID: massa, Revision: concurrentPlan.Revision, RequestID: testID()}, Confirmed: true, Reason: "Concurrent reviewed completion", Records: []recalibrationCompletionRowInput{{AssetID: e, AssetRevision: 1, CalibratedAt: "2026-11-20", Certificate: "CERT-E", DocumentVersionID: certificate}}}
	statuses := make(chan int, 2)
	for range 2 {
		v := clone(concurrentInput)
		go func() {
			statuses <- call(mux, pic, "POST", "/api/sistu/maintenance/"+concurrentPlan.ID+"/complete", v).Code
		}()
	}
	x, y := <-statuses, <-statuses
	if !(x == 201 && y == 409 || x == 409 && y == 201) {
		t.Fatal("concurrent completion did not have one atomic winner", x, y)
	}
}
