package portal

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestCIServiceStandardsPublishedPilot(t *testing.T) {
	dsn := os.Getenv("SERVICE_STANDARDS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable GitHub Actions database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "service_standards_test" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing fixture writes outside the isolated CI database")
	}
	ctx := context.Background()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	var sourceCount int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM sparta_aktif`).Scan(&sourceCount); err != nil || sourceCount != 0 {
		t.Fatal("test requires a pristine migrated database", sourceCount, err)
	}
	labID := func(code string) string {
		t.Helper()
		var id string
		if err := db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode=$1 AND aktif`, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	massa, tkLab := labID("SNSU-MASSA"), labID("SNSU-KELISTRIKAN")
	fixture, _ := serviceStandardFixture(t)
	v1Batch, v2Batch, baseline, publication := feedbackTestID(), feedbackTestID(), feedbackTestID(), feedbackTestID()
	for _, item := range []struct{ id, file, checksum string }{{v1Batch, "ci-standards-v1.sql", strings.Repeat("a", 64)}, {v2Batch, fixture.Source.File, fixture.Source.Checksum}} {
		exec(`INSERT INTO batch_impor(id,sistem_sumber,status,nama_berkas_asli,checksum_berkas) VALUES($1::uuid,'SPARTA','APPLIED',$2,$3)`, item.id, item.file, item.checksum)
	}
	exec(`INSERT INTO sparta_publikasi(id,batch_id,action,revision,request_id,reason,adapter_version,manifest)
 VALUES($1::uuid,$2::uuid,'BASELINE',0,$3::uuid,'Disposable source baseline','ci','{}')`, baseline, v1Batch, feedbackTestID())
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,previous_id,action,revision,request_id,reason,adapter_version,manifest)
 VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'PUBLISH',1,$5::uuid,'Disposable 27-order source fixture','sparta-v1-v2-publication-v1','{}')`, publication, v1Batch, v2Batch, baseline, feedbackTestID())
	exec(`INSERT INTO sparta_aktif(publication_id,revision) VALUES($1::uuid,1)`, publication)
	ordinals := map[string]int{}
	rawRow := func(table, key string, data any) int64 {
		t.Helper()
		ordinals[table]++
		payload, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		var id int64
		if err = db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi)
 VALUES($1::uuid,$2,$3,$4,$5::jsonb,'VALID') RETURNING id`, v2Batch, table, ordinals[table], key, string(payload)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	standardRows := map[string]int64{}
	for _, stage := range fixture.Standards {
		var days any
		if stage.Days != nil {
			days = strconv.Itoa(*stage.Days)
		}
		standardRows[stage.ID] = rawRow("standar_layanan", stage.ID, map[string]any{"id": stage.ID, "standar_layanan": stage.Label, "hari": days})
	}
	states := map[string]string{}
	for _, order := range fixture.Orders {
		states[order.StatusCode] = order.SourceStatus
	}
	for id, label := range states {
		rawRow("status_tracking", id, map[string]string{"id": id, "status_kalab": label, "status_upk": label})
	}
	seedOrder := func(order serviceStandardOrder, lab string) {
		t.Helper()
		statusCode, _ := strconv.Atoi(order.StatusCode)
		rowID := rawRow("kalibrasi", order.SourceID, map[string]any{"id": json.Number(order.SourceID), "no_order": "CI-" + order.SourceID, "tgl_pendaftaran": order.Registered, "status_tracking_id": statusCode})
		exec(`INSERT INTO sparta_identitas_versi(publication_id,schema_version,source_table,source_key,source_row_id,laboratorium_id,resolution)
 VALUES($1::uuid,'V2','kalibrasi',$2,$3,$4::uuid,'V2_ONLY')`, publication, order.SourceID, rowID, lab)
		if order.Milestones != nil {
			timing := map[string]any{"kalibrasi_id": json.Number(order.SourceID)}
			for key, value := range order.Milestones {
				timing[key] = value
			}
			rawRow("kalibrasi_pelaksanaan", order.SourceID, timing)
		}
		if order.HasCertificate {
			rawRow("kalibrasi_sertifikat", order.SourceID, map[string]string{"kalibrasi_id": order.SourceID, "no_sertifikat": "CI-CERT-" + order.SourceID})
		}
		for _, change := range order.TargetChanges {
			rawRow("kalibrasi_riwayat_ubah_target", change.SourceID, map[string]string{"id": change.SourceID, "kalibrasi_id": order.SourceID,
				"tgl_perubahan": change.ChangedOn, "tgl_lama": change.OldTarget, "tgl_baru": change.NewTarget,
				"ket_ubah": change.Reason, "status_persetujuan": change.Approval, "diproses_pada": change.ProcessedAt})
		}
		for _, observation := range order.Monitoring {
			id := rawRow("kalibrasi_monitoring", observation.SourceID, map[string]string{"id": observation.SourceID, "kalibrasi_id": order.SourceID, "standar_layanan_id": observation.Stage, "target": strconv.Itoa(observation.Target), "realisasi": strconv.Itoa(observation.Realization), "status": observation.Status})
			exec(`INSERT INTO sparta_observasi_monitoring(publication_id,source_key,order_source_key,stage_source_key,source_row_id,standard_row_id,target,realization,source_status)
 VALUES($1::uuid,$2,$3,$4,$5,$6,$7,$8,$9)`, publication, observation.SourceID, order.SourceID, observation.Stage, id, standardRows[observation.Stage], observation.Target, observation.Realization, observation.Status)
		}
	}
	for _, order := range fixture.Orders {
		seedOrder(order, massa)
	}
	seedOrder(serviceStandardOrder{SourceID: "900001", Registered: "2026-11-06", Monitoring: []serviceStandardObservation{{SourceID: "900002", Stage: "3", Target: 2, Realization: 99, Status: "Terlambat"}}}, tkLab)
	seedOrder(serviceStandardOrder{SourceID: "900003", Registered: "2026-09-01"}, massa)
	seedOrder(serviceStandardOrder{SourceID: "900004"}, massa)
	// Raw orders outside the active identity version cannot move the pilot
	// window or enter either the detail table or export.
	rawRow("kalibrasi", "900005", map[string]string{"id": "900005", "tgl_pendaftaran": "2030-12-31"})
	// The empty migration database deliberately omits institutional mapping
	// seeds. Give one published order an explicit canonical scope attribution.
	groupID, measurementID, catalogueID, requestID := feedbackTestID(), feedbackTestID(), feedbackTestID(), feedbackTestID()
	exec(`INSERT INTO sub_lingkup_laboratorium(id,laboratorium_id,kode,nama,referensi_sumber) VALUES($1::uuid,$2::uuid,'gaya-torsi','Gaya & Torsi','Disposable CI fixture')`, groupID, massa)
	exec(`INSERT INTO jenis_pengukuran_sublingkup(id,sub_lingkup_id,kode,nama) VALUES($1::uuid,$2::uuid,'torsi','Torsi')`, measurementID, groupID)
	exec(`INSERT INTO katalog_layanan(id,sumber,id_sumber,laboratorium_id,nama,batch_impor_id) VALUES($1::uuid,'SPARTA','ci-torsi',$2::uuid,'CI torsi',$3::uuid)`, catalogueID, massa, v1Batch)
	exec(`INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'MAPPED','Disposable explicit attribution','Disposable CI fixture')`, catalogueID, massa, groupID, measurementID)
	exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,tabel_sumber,jenis_layanan,bidang_sumber,laboratorium_id,katalog_layanan_id,tanggal_daftar,batch_impor_id) VALUES($1::uuid,'SPARTA','ci-torsi','kalibrasi','kalibrasi','massa',$2::uuid,$3::uuid,$4::date,$5::uuid)`, requestID, massa, catalogueID, fixture.Orders[0].Registered, v1Batch)
	exec(`INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id) SELECT publication_id,source_table,source_key,source_row_id,$1::uuid FROM sparta_identitas_versi WHERE publication_id=$2::uuid AND source_key=$3 AND schema_version='V2'`, requestID, publication, fixture.Orders[0].SourceID)
	director := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	pic := feedbackTestUser(t, db, "lab_staff", massa, false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	mux := http.NewServeMux()
	registerSpartaRoutes(mux, "satusnsu-test", db)
	call := func(session feedbackTestSession, path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest("GET", path, nil)
		if session.cookie != nil {
			request.AddCookie(session.cookie)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		feedbackExpect(t, response, status)
		return response
	}
	const query = "view=services&metric=service-standards&field=massa&year=2026&cohort=pilot"
	var data tableData
	decode := func(path string) tableData {
		t.Helper()
		var result tableData
		if err := json.Unmarshal(call(director, path, 200).Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	data = decode("/api/table-view?" + query + "&pageSize=5")
	if data.Total != 27 || len(data.Records) != 5 || data.ServiceStandardReview.Orders != 27 || data.ServiceStandardReview.CompleteReview != 10 || data.ServiceStandardReview.Source.PublicationID != publication || data.ServiceStandardReview.Source.PilotThrough != "2026-11-06" {
		t.Fatal("published pilot or pagination changed the cohort", data.ServiceStandardReview)
	}
	seen := map[string]bool{}
	for page := 1; page <= 6; page++ {
		data = decode("/api/table-view?" + query + "&pageSize=5&page=" + strconv.Itoa(page))
		for _, row := range data.Records {
			if seen[row.SourceID] {
				t.Fatal("order duplicated across pages", row.SourceID)
			}
			seen[row.SourceID] = true
		}
	}
	if len(seen) != 27 {
		t.Fatal("pagination omitted source identities")
	}
	data = decode("/api/table-view?" + query + "&delayView=late&pageSize=5")
	if data.Total != 6 || len(data.Records) != 5 || data.ServiceStandardReview.Delay.LateOrders != 6 || data.ServiceStandardReview.Delay.LateObservations != 10 {
		t.Fatal("late-stage observations became duplicated orders", data.ServiceStandardReview)
	}
	data = decode("/api/table-view?" + query + "&delayView=late&lateStage=3")
	if data.Total != 5 {
		t.Fatal("late stage filter does not match the pilot")
	}
	data = decode("/api/table-view?" + query + "&delayView=late&q=24270")
	if data.Total != 1 || len(data.Records[0].ServiceStandards.TargetChanges) != 1 || data.Records[0].ServiceStandards.TargetChanges[0].NewTarget != "2026-10-29" || data.ServiceStandardReview.Delay.FinalWithinOrders != 1 {
		t.Fatal("published V2 target chronology or final outcome changed", data)
	}
	call(director, "/api/table-view?"+query+"&delayView=bogus", 400)
	call(director, "/api/table-view?"+query+"&lateStage=6", 400)
	data = decode("/api/table-view?" + query + "&q=24194")
	if data.Total != 1 || data.ServiceStandardReview.CompleteReview != 1 || data.ServiceStandardReview.Stages[2].Late != 1 {
		t.Fatal("search and summaries differ", data.ServiceStandardReview)
	}
	data = decode("/api/table-view?" + query + "&filters=%7B%22Status%20Penyeliaan%22%3A%5B%22Terlambat%22%5D%7D")
	if data.Total != 5 || data.ServiceStandardReview.Orders != 5 || data.ServiceStandardReview.Stages[2].Late != 5 {
		t.Fatal("status facet broadened the denominator", data.Total, data.ServiceStandardReview)
	}
	data = decode("/api/table-view?view=services&metric=service-standards&field=massa&year=2026&cohort=year")
	if data.Total != 28 {
		t.Fatal("year scope lost the pre-pilot order", data.Total)
	}
	data = decode("/api/table-view?view=services&metric=service-standards&field=massa&year=0&cohort=year")
	if data.Total != 29 {
		t.Fatal("all-year scope lost the undated source order", data.Total)
	}
	data = decode("/api/table-view?view=services&metric=service-standards&field=massa&year=2025&cohort=pilot")
	if data.Total != 0 || data.ServiceStandardReview.Orders != 0 {
		t.Fatal("pilot ignored the selected year")
	}
	raw := call(director, "/api/table-view/export?"+query+"&format=csv&pageSize=5&page=2", 200).Body.String()
	csvRows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(raw, "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	assertStandardSourceRows(t, csvRows[0], csvRows[1:], fixture)
	exported := call(director, "/api/table-view/export?"+query+"&format=xlsx", 200)
	workbook, err := excelize.OpenReader(exported.Body)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := workbook.GetRows("Data")
	_ = workbook.Close()
	if err != nil || len(rows) != 28 {
		t.Fatal("Excel lost the complete pilot", len(rows), err)
	}
	filtered, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(call(director, "/api/table-view/export?"+query+"&format=csv&q=24194", 200).Body.String(), "\ufeff"))).ReadAll()
	if err != nil || len(filtered) != 2 {
		t.Fatal("export ignored search", len(filtered), err)
	}
	call(feedbackTestSession{}, "/api/table-view?"+query, 401)
	for _, session := range []feedbackTestSession{tk, pic} {
		call(session, "/api/table-view?"+query, 403)
		call(session, "/api/table-view/export?"+query+"&format=csv", 403)
	}
	call(deputy, "/api/table-view?"+query, 200)
	// The same published monitoring must support every MRB laboratory without
	// including TK orders or requiring a second canonical request projection.
	panjang := labID("SNSU-PANJANG")
	seedOrder(serviceStandardOrder{SourceID: "900010", Registered: "2026-10-05", Monitoring: []serviceStandardObservation{{SourceID: "900011", Stage: "3", Target: 2, Realization: 3, Status: "Terlambat"}}}, panjang)
	allMRB := decode("/api/table-view?view=services&metric=service-standards&field=&year=2026&cohort=year")
	if allMRB.Total != 29 || allMRB.ServiceStandardReview.Delay.LateOrders != 7 {
		t.Fatal("all-lab MRB cohort omitted Panjang or included TK", allMRB.Total, allMRB.ServiceStandardReview)
	}
	panjangData := decode("/api/table-view?view=services&metric=service-standards&field=panjang&year=2026&cohort=year&delayView=late")
	if panjangData.Total != 1 || panjangData.Records[0].ServiceStandards.Laboratory != "Panjang" || panjangData.Records[0].SourceID != "900010" {
		t.Fatal("lab filtering or identity attribution changed", panjangData)
	}
	if biologi := decode("/api/table-view?view=services&metric=service-standards&field=biologi&year=2026&cohort=year"); biologi.Total != 0 {
		t.Fatal("missing Biologi evidence borrowed another laboratory")
	}
	call(tk, "/api/table-view?view=services&metric=service-standards&year=2026&cohort=year", 403)
	call(pic, "/api/table-view?view=services&metric=service-standards&field=panjang&year=2026&cohort=year", 403)
	call(director, "/api/table-view?"+query+"&subscope=gaya-torsi", 200)
	if scoped := decode("/api/table-view?" + query + "&subscope=gaya-torsi&measurement=torsi"); scoped.Total != 1 || scoped.Records[0].SourceID != fixture.Orders[0].SourceID {
		t.Fatal("monitoring ignored canonical subscope", scoped.Total)
	}
	call(director, "/api/table-view/export?"+query+"&format=xlsx&measurement=torsi", 400)
	const backlogQuery = "view=services&metric=backlog-v2&field=massa&year=2026"
	backlog := decode("/api/table-view?" + backlogQuery + "&pageSize=5")
	review := backlog.ServiceBacklogReview
	if backlog.Total != 28 || len(backlog.Records) != 5 || review == nil || review.Source == nil ||
		review.Source.PublicationID != publication || review.Source.AgeReference != "2026-11-06" ||
		review.Groups[backlogProcess] != 9 || review.Groups[backlogSigned] != 6 || review.Groups[backlogUnknown] != 1 {
		t.Fatal("Backlog V2 did not preserve its publication or registration cohort", review)
	}
	ageQuery := backlogQuery + "&group=Kelompok+Umur&backlogScope=process-signed&backlogPublication=" + publication
	backlog = decode("/api/table-view?" + ageQuery)
	if backlog.Total != 15 || backlog.SourceTotal != 15 {
		t.Fatal("Backlog age scope lost records", backlog.Total, backlog.SourceTotal)
	}
	ageCSV := call(director, "/api/table-view/export?"+ageQuery+"&format=csv&exportScope=all&q=no-matching-order", 200).Body.String()
	ageRows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(ageCSV, "\ufeff"))).ReadAll()
	if err != nil || len(ageRows) != 16 {
		t.Fatal("Backlog export widened or lost its age scope", len(ageRows), err)
	}
	columnIndex := map[string]int{}
	for i, label := range ageRows[0] {
		columnIndex[label] = i
	}
	for _, label := range []string{"Publikasi sumber", "Acuan umur", "Cutoff resmi"} {
		if _, ok := columnIndex[label]; !ok {
			t.Fatal("Backlog CSV omitted provenance", label)
		}
	}
	if ageRows[1][columnIndex["Publikasi sumber"]] != publication || ageRows[1][columnIndex["Acuan umur"]] != "2026-11-06" ||
		ageRows[1][columnIndex["Cutoff resmi"]] != "" {
		t.Fatal("Backlog CSV changed the snapshot or cutoff evidence")
	}
	ageExcel := call(director, "/api/table-view/export?"+ageQuery+"&format=xlsx", 200)
	backlogBook, err := excelize.OpenReader(ageExcel.Body)
	if err != nil {
		t.Fatal(err)
	}
	ageExcelRows, rowsErr := backlogBook.GetRows("Data")
	backlogNotes, notesErr := backlogBook.GetRows("Catatan data")
	_ = backlogBook.Close()
	if rowsErr != nil || notesErr != nil || len(ageExcelRows) != 16 || len(backlogNotes) == 0 {
		t.Fatal("Backlog Excel omitted source rows or provenance", rowsErr, notesErr)
	}
	backlog = decode("/api/table-view?" + backlogQuery + "&q=900003")
	if backlog.Total != 1 || backlog.ServiceBacklogReview.Orders != 1 || backlog.ServiceBacklogReview.Groups[backlogUnknown] != 1 {
		t.Fatal("Backlog review did not follow table search", backlog.ServiceBacklogReview)
	}
	call(tk, "/api/table-view?"+backlogQuery, 403)
	call(pic, "/api/table-view?"+backlogQuery, 403)
	call(director, "/api/table-view?"+backlogQuery+"&subscope=gaya-torsi", 200)
	if scoped := decode("/api/table-view?" + backlogQuery + "&subscope=gaya-torsi&measurement=torsi"); scoped.Total != 1 || scoped.Records[0].SourceID != fixture.Orders[0].SourceID {
		t.Fatal("backlog ignored canonical subscope", scoped.Total)
	}
	call(director, "/api/table-view/export?"+backlogQuery+"&format=csv&backlogScope=unknown", 400)
	rollback := feedbackTestID()
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,evidence_origin_id,previous_id,action,revision,request_id,reason,adapter_version,manifest)
 VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$4::uuid,'ROLLBACK',2,$5::uuid,'Disposable restored evidence','ci','{}')`, rollback, v1Batch, v2Batch, publication, feedbackTestID())
	exec(`UPDATE sparta_aktif SET publication_id=$1::uuid,revision=2`, rollback)
	data = decode("/api/table-view?" + query)
	if data.Total != 27 || data.ServiceStandardReview.Source.PublicationID != rollback || data.ServiceStandardReview.Source.EvidencePublicationID != publication || data.ServiceStandardReview.Source.Revision != 2 {
		t.Fatal("restored evidence lost its active publication identity", data.ServiceStandardReview)
	}
	backlog = decode("/api/table-view?" + backlogQuery)
	if backlog.Total != 28 || backlog.ServiceBacklogReview.Source.PublicationID != rollback {
		t.Fatal("Backlog did not follow the restored publication", backlog.ServiceBacklogReview)
	}
	call(director, "/api/table-view/export?"+ageQuery+"&format=csv", 409)
	exec(`UPDATE sparta_aktif SET publication_id=$1::uuid,revision=0`, baseline)
	data = decode("/api/table-view?" + query)
	if data.Total != 0 || data.ServiceStandardReview.Source != nil {
		t.Fatal("reader fell back to unpublished or inactive V2 evidence")
	}
	backlog = decode("/api/table-view?" + backlogQuery)
	if backlog.Total != 0 || backlog.ServiceBacklogReview.Source != nil {
		t.Fatal("Backlog fell back to unpublished or inactive V2 evidence")
	}
	// All Massa identities now share the common request reader and exports.
	exec(`SELECT sparta_project_massa($1::uuid)`, publication)
	exec(`UPDATE sparta_aktif SET publication_id=$1::uuid,revision=2`, rollback)
	operationsQuery := "view=services&metric=requests&field=massa&kind=kalibrasi&year=2026"
	operations := decode("/api/table-view?" + operationsQuery)
	if operations.Total != 28 || operations.ServiceOperationsReview == nil || operations.ServiceOperationsReview.CurrentSnapshot != 28 || operations.ServiceOperationsReview.HistoricalOnly != 0 {
		t.Fatal("common operations reader omitted newly bound identities", operations.Total, operations.ServiceOperationsReview)
	}
	stages := decode("/api/table-view?view=services&metric=service-stages&field=massa&year=2026&phase=lab-total")
	if stages.Total != operations.Total {
		t.Fatal("stage intervals dropped common requests", stages.Total)
	}
	outcomes := decode("/api/table-view?view=services&metric=request-outcomes&field=massa&year=2026")
	if outcomes.OutcomeContext == nil || outcomes.OutcomeContext.Population != 28 {
		t.Fatal("outcomes did not read the common request population", outcomes.OutcomeContext)
	}
	stageQuery := "view=services&metric=operations&field=massa&year=2026&phase=supervision&group=Bulan"
	stageData := decode("/api/table-view?" + stageQuery)
	expected := 0
	for _, order := range fixture.Orders {
		if day := tableDay(order.Milestones["tgl_penyeliaan"]); strings.HasPrefix(day, "2026-") {
			expected++
		}
	}
	if stageData.Total != expected {
		t.Fatal("operation month population differs from literal source dates", stageData.Total, expected)
	}
	file := call(director, "/api/table-view/export?"+stageQuery+"&format=csv", 200)
	stageCSV, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(file.Body.String(), "\ufeff"))).ReadAll()
	if err != nil || len(stageCSV) != expected+1 {
		t.Fatal("operation export lost or duplicated requests", err, len(stageCSV))
	}
	call(tk, "/api/table-view?"+stageQuery, 403)
	call(pic, "/api/table-view?"+stageQuery, 403)
	call(director, "/api/table-view?"+strings.Replace(stageQuery, "phase=supervision", "phase=unknown", 1), 400)
}
