package portal

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run only in a newly migrated, disposable CI or explicitly opted-in local database. These fixtures
// prove source identity, source-date precedence, scoped authorization and full
// exports together; production data is never written by this test.
func TestCIServiceTimingUnified(t *testing.T) {
	dsn := os.Getenv("SERVICE_TIMING_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable test database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || (os.Getenv("GITHUB_ACTIONS") != "true" && os.Getenv("SATUSNSU_LOCAL_TESTS") != "true") || cfg.ConnConfig.Database != "service_timing_test" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing fixture writes outside the isolated test database")
	}
	ctx := context.Background()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	var existing int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM sparta_aktif`).Scan(&existing); err != nil || existing != 0 {
		t.Fatal("timing test requires a pristine migrated database", existing, err)
	}
	lab := func(code string) string {
		t.Helper()
		var id string
		if err := db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode=$1 AND aktif`, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	massa, tkLab := lab("SNSU-MASSA"), lab("SNSU-KELISTRIKAN")
	v1, v2, baseline, publication := feedbackTestID(), feedbackTestID(), feedbackTestID(), feedbackTestID()
	for index, batch := range []string{v1, v2} {
		exec(`INSERT INTO batch_impor(id,sistem_sumber,status,nama_berkas_asli,checksum_berkas) VALUES($1::uuid,'SPARTA','APPLIED',$2,repeat($3,64))`, batch, fmt.Sprintf("ci-timing-%d.sql", index), []string{"a", "b"}[index])
	}
	exec(`INSERT INTO sparta_publikasi(id,batch_id,action,revision,request_id,reason,adapter_version,manifest) VALUES($1::uuid,$2::uuid,'BASELINE',0,$3::uuid,'Disposable timing baseline','ci','{}')`, baseline, v1, feedbackTestID())
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,previous_id,action,revision,request_id,reason,adapter_version,manifest) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'PUBLISH',1,$5::uuid,'Disposable timing publication','ci','{}')`, publication, v1, v2, baseline, feedbackTestID())
	exec(`INSERT INTO sparta_aktif(publication_id,revision) VALUES($1::uuid,1)`, publication)
	ordinal := map[string]int{}
	raw := func(batch, table, key string, payload map[string]any) int64 {
		t.Helper()
		ordinal[batch+table]++
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		var id int64
		if err = db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi) VALUES($1::uuid,$2,$3,$4,$5::jsonb,'VALID') RETURNING id`, batch, table, ordinal[batch+table], key, string(body)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ids := []string{}
	seed := func(key, laboratory, field string, legacy map[string]any, registration, process map[string]any) string {
		t.Helper()
		id := feedbackTestID()
		ids = append(ids, id)
		raw(v1, "tb_pendaftarankalibrasi", key, legacy)
		// Deliberately stale projected dates prove active literal blank/invalid
		// values cannot be repaired from p or an older imported source row.
		exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,tabel_sumber,jenis_layanan,bidang_sumber,laboratorium_id,nomor_pesanan,nama_alat,tanggal_daftar,tanggal_pengesahan_sumber,target_selesai,tanggal_mulai_pengukuran,tanggal_selesai_pengukuran,batch_impor_id)
 VALUES($1::uuid,'SPARTA',$2,'tb_pendaftarankalibrasi','kalibrasi',$3,$4::uuid,'E-CI-SHARED','CI instrument','2026-01-01','2026-01-10','2026-01-20','2026-01-01','2026-01-02',$5::uuid)`, id, key, field, laboratory, v1)
		if registration != nil {
			rowID := raw(v2, "kalibrasi", key, registration)
			exec(`INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id) VALUES($1::uuid,'kalibrasi',$2,$3,$4::uuid)`, publication, key, rowID, id)
			if process != nil {
				raw(v2, "kalibrasi_pelaksanaan", key, process)
			}
		}
		return id
	}
	valid := seed("910001", massa, "massa", map[string]any{"attr_tanggal_daftar": "2024-01-01", "attr_pengesahan": "2024-01-02"},
		map[string]any{"id": 910001, "tgl_pendaftaran": "2025-12-30"}, map[string]any{"tgl_pengesahan": "2026-02-01", "tgl_target_selesai": "2026-02-01", "tgl_ukur_mulai": "2025-12-31", "tgl_ukur_selesai": "2026-01-01"})
	seed("910002", massa, "massa", map[string]any{"attr_pengesahan": "2026-01-10"},
		map[string]any{"id": 910002, "tgl_pendaftaran": "2026-01-01"}, map[string]any{"tgl_pengesahan": "", "tgl_target_selesai": ""})
	seed("910003", massa, "massa", map[string]any{"attr_tanggal_daftar": "2025-01-01", "attr_pengesahan": "2026-01-01", "attr_target": "2026-01-02", "attr_mulai_pengukuran": "2025-01-01", "attr_selesai_pengukuran": "2025-01-01"}, nil, nil)
	seed("910004", massa, "massa", map[string]any{"attr_tanggal_daftar": "2026-04-01", "attr_pengesahan": "2026-03-01", "attr_target": "2026-02-01", "attr_mulai_pengukuran": "2026-03-02", "attr_selesai_pengukuran": "2026-03-01"}, nil, nil)
	seed("910005", massa, "massa", map[string]any{}, map[string]any{"id": 910005, "tgl_pendaftaran": "2026-01-01"}, map[string]any{"tgl_pengesahan": "2026-02-30", "tgl_target_selesai": 123})
	seed("910006", massa, "massa", map[string]any{"attr_tanggal_daftar": "2026-01-01", "attr_pengesahan": "2026-01-01", "attr_target": "", "attr_mulai_pengukuran": "", "attr_selesai_pengukuran": ""}, nil, nil)
	seed("910007", tkLab, "kelistrikan", map[string]any{"attr_tanggal_daftar": "2026-01-01", "attr_pengesahan": "2026-01-01"}, nil, nil)
	group, measurement, catalogue := feedbackTestID(), feedbackTestID(), feedbackTestID()
	exec(`INSERT INTO sub_lingkup_laboratorium(id,laboratorium_id,kode,nama,referensi_sumber) VALUES($1::uuid,$2::uuid,'ci-timing','CI timing','Disposable fixture')`, group, massa)
	exec(`INSERT INTO jenis_pengukuran_sublingkup(id,sub_lingkup_id,kode,nama) VALUES($1::uuid,$2::uuid,'ci-torque','CI torque')`, measurement, group)
	exec(`INSERT INTO katalog_layanan(id,sumber,id_sumber,laboratorium_id,bidang_sumber,nama,batch_impor_id) VALUES($1::uuid,'SPARTA','ci-timing',$2::uuid,'massa','CI timing',$3::uuid)`, catalogue, massa, v1)
	exec(`INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'MAPPED','Explicit timing fixture','Disposable fixture')`, catalogue, massa, group, measurement)
	exec(`UPDATE permohonan_layanan SET katalog_layanan_id=$1::uuid WHERE id=$2::uuid`, catalogue, valid)
	director := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	pic := feedbackTestUser(t, db, "lab_staff", massa, false)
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
	decode := func(path string) tableData {
		t.Helper()
		var data tableData
		if err := json.Unmarshal(call(director, path, 200).Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	const base = "/api/table-view?view=services&metric=service-timing&field=massa&directorate=mrb"
	data := decode(base + "&timing=duration&year=2026&pageSize=5")
	if data.Total != 4 || data.ServiceTimingReview.Requests != 4 || data.ServiceTimingReview.Valid != 3 || data.ServiceTimingReview.Invalid != 1 || data.Chart.Points[0].Value != 1 || data.Chart.Points[1].Value != 1 || data.Chart.Points[4].Value != 1 {
		t.Fatal("authorization cohort, active dates or retained history changed", data.ServiceTimingReview, data.Chart)
	}
	for _, row := range data.Records {
		if row.SourceID == "910001" && (row.Cells[5] != "2025-12-30" || row.Cells[10] != float64(33) || row.Groups["ID Permohonan"] != "") {
			// Groups are internal and absent from JSON; provenance is asserted in
			// details/export below instead of relying on transport-only fields.
			t.Fatal("matched request used historical instead of active dates", row)
		}
	}
	data = decode(base + "&timing=duration&year=0&pageSize=5")
	if data.Total != 6 || len(data.Records) != 5 || data.ServiceTimingReview.Requests != 6 || data.ServiceTimingReview.Valid != 3 || data.ServiceTimingReview.Missing != 1 || data.ServiceTimingReview.Invalid != 2 {
		t.Fatal("all-year quality coverage or pagination changed", data.Total, data.ServiceTimingReview)
	}
	data = decode(base + "&timing=target&year=2026&group=Bidang&chartType=target")
	if data.Total != 4 || data.ServiceTimingReview.Valid != 3 || data.ServiceTimingReview.Within != 2 || data.ServiceTimingReview.Late != 1 || data.ServiceTimingReview.Missing != 1 || data.Chart.Points[0].Value != 3 || len(data.Chart.Series) != 2 {
		t.Fatal("target denominator includes unknowns or dropped a V2-only authorization", data.ServiceTimingReview, data.Chart)
	}
	data = decode(base + "&timing=measurement&year=2025&group=Bidang")
	if data.Total != 2 || data.ServiceTimingReview.Valid != 2 || data.ServiceTimingReview.Median == nil || *data.ServiceTimingReview.Median != 0.5 {
		t.Fatal("measurement ignored registration cohort or same-day zero", data.ServiceTimingReview)
	}
	data = decode(base + "&timing=duration&year=2026&subscope=ci-timing&measurement=ci-torque")
	if data.Total != 1 || data.Records[0].ID != "timing-request:"+valid || data.ServiceTimingReview.Valid != 1 {
		t.Fatal("catalogue scope used an order number rather than canonical request identity", data)
	}
	data = decode(base + "&timing=duration&year=2026&filters=%7B%22Kelengkapan%20tanggal%22%3A%5B%22Urutan%20tanggal%20terbalik%22%5D%7D")
	if data.Total != 1 || data.ServiceTimingReview.Valid != 0 || data.ServiceTimingReview.Invalid != 1 {
		t.Fatal("date-quality facet retained stale chart coverage", data.ServiceTimingReview)
	}
	response := call(director, "/api/table-view/export?view=services&metric=service-timing&timing=duration&year=0&field=massa&format=csv&pageSize=5&page=2", 200)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(response.Body.String(), "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 7 {
		t.Fatal("export lost unknown dates or followed pagination", len(rows), err)
	}
	if !strings.Contains(response.Body.String(), "2026-02-30") || !strings.Contains(response.Body.String(), publication) || !strings.Contains(response.Body.String(), valid) {
		t.Fatal("export omitted literal invalid dates or canonical/publication evidence")
	}
	call(director, base+"&timing=0&year=2026", 400)
	call(director, base+"&timing=duration&year=2026&customerType=external", 400)
	call(feedbackTestSession{}, base+"&timing=duration&year=2026", 401)
	call(pic, base+"&timing=duration&year=2026", 403)
	// A director cannot broaden the query through the same order number or a
	// foreign laboratory field; a deputy can select its authorized directorate.
	data = decode("/api/table-view?view=services&metric=service-timing&timing=duration&year=0&directorate=mrb")
	if data.Total != 6 {
		t.Fatal("MRB scope included TK timing", data.Total)
	}
	call(deputy, "/api/table-view?view=services&metric=service-timing&timing=duration&year=2026&directorate=tk&field=kelistrikan", 200)

	// Exercise SQL projection precedence itself. Every request starts with
	// valid projected dates, so explicit null/empty/malformed source values
	// would become false observations if SQL used COALESCE as a fallback.
	projectionCases := []struct {
		name, key                     string
		legacy, registration, process map[string]any
		want                          [5]string
	}{
		{name: "active empty literals", key: "910101", legacy: map[string]any{"attr_tanggal_daftar": "2025-01-01", "attr_pengesahan": "2025-01-02"},
			registration: map[string]any{"id": 910101, "tgl_pendaftaran": ""}, process: map[string]any{"tgl_pengesahan": "", "tgl_target_selesai": "", "tgl_ukur_mulai": "", "tgl_ukur_selesai": ""}},
		{name: "active null literals", key: "910102", legacy: map[string]any{},
			registration: map[string]any{"id": 910102, "tgl_pendaftaran": nil}, process: map[string]any{"tgl_pengesahan": nil, "tgl_target_selesai": nil, "tgl_ukur_mulai": nil, "tgl_ukur_selesai": nil}},
		{name: "active missing process and date keys", key: "910103", legacy: map[string]any{"attr_target": "2026-01-20"},
			registration: map[string]any{"id": 910103}},
		{name: "active malformed date types", key: "910104", legacy: map[string]any{},
			registration: map[string]any{"id": 910104, "tgl_pendaftaran": "bad date"}, process: map[string]any{"tgl_pengesahan": true, "tgl_target_selesai": 123, "tgl_ukur_mulai": map[string]any{"bad": true}, "tgl_ukur_selesai": []any{1}},
			want: [5]string{"bad date", "true", "123", `{"bad": true}`, "[1]"}},
		{name: "historical explicit nulls", key: "910105", legacy: map[string]any{"attr_tanggal_daftar": nil, "attr_pengesahan": nil, "attr_target": nil, "attr_mulai_pengukuran": nil, "attr_selesai_pengukuran": nil}},
		{name: "historical absent keys use projected dates", key: "910106", legacy: map[string]any{},
			want: [5]string{"2026-01-01", "2026-01-10", "2026-01-20", "2026-01-01", "2026-01-02"}},
		{name: "historical malformed date types", key: "910107", legacy: map[string]any{"attr_tanggal_daftar": "2026-02-30", "attr_pengesahan": false, "attr_target": 123, "attr_mulai_pengukuran": "0000-00-00", "attr_selesai_pengukuran": []any{}},
			want: [5]string{"2026-02-30", "false", "123", "0000-00-00", "[]"}},
		{name: "historical indexed row-number fallback", key: "910108", legacy: map[string]any{"id_pendaftarankalibrasi": "910108", "attr_tanggal_daftar": "2025-01-01", "attr_pengesahan": "2026-01-10"},
			want: [5]string{"2025-01-01", "2026-01-10", "2026-01-20", "2026-01-01", "2026-01-02"}},
	}
	projectionIDs := map[string]string{}
	for _, test := range projectionCases {
		projectionIDs[test.key] = seed(test.key, massa, "massa", test.legacy, test.registration, test.process)
	}
	exec(`UPDATE baris_impor SET id_sumber_teks=NULL,nomor_baris_sumber=910108 WHERE batch_impor_id=$1::uuid AND lembar_sumber='tb_pendaftarankalibrasi' AND id_sumber_teks='910108'`, v1)
	projectedRows, err := db.Query(ctx, serviceTimingSQL, "SNSU_MRB", "SNSU-MASSA")
	if err != nil {
		t.Fatal(err)
	}
	defer projectedRows.Close()
	projected := map[string]serviceTimingRequest{}
	for projectedRows.Next() {
		var item serviceTimingRequest
		if err := projectedRows.Scan(&item.ID, &item.SourceID, &item.SourceTable, &item.Order, &item.Field, &item.Instrument,
			&item.Customer, &item.Status, &item.Registered, &item.Authorized, &item.Target, &item.Started, &item.Finished,
			&item.UpdatedAt, &item.PublicationID, &item.RegistrationRowID, &item.ProcessRowID); err != nil {
			t.Fatal(err)
		}
		if _, duplicate := projected[item.SourceID]; duplicate {
			t.Fatal("narrow projection duplicated a canonical source identity", item.SourceID)
		}
		projected[item.SourceID] = item
	}
	if projectedRows.Err() != nil {
		t.Fatal(projectedRows.Err())
	}
	for _, test := range projectionCases {
		item, exists := projected[test.key]
		got := [5]string{item.Registered, item.Authorized, item.Target, item.Started, item.Finished}
		if !exists || item.ID != projectionIDs[test.key] || got != test.want || item.RegistrationRowID == "" {
			t.Errorf("%s: date precedence or canonical provenance changed: got=%q want=%q identity=%q row=%q", test.name, got, test.want, item.ID, item.RegistrationRowID)
		}
		if current := test.registration != nil; current != (item.PublicationID == publication) {
			t.Errorf("%s: active/historical provenance changed", test.name)
		}
		if test.process != nil && item.ProcessRowID == "" {
			t.Errorf("%s: active process provenance was lost", test.name)
		}
	}

	// The year picker must see the same coverage as its full source even
	// with missing active literals, retained history and invalid dates.
	const years = "/api/table-view?view=services&year=0&directorate=mrb&pageSize=5&metric="
	for _, source := range []string{
		"service-stages&phase=lab-total",
		"service-timing&timing=duration",
		"service-timing&timing=measurement",
		"service-timing&timing=target&group=Bidang&chartType=target",
	} {
		full := decode(years + source)
		response := call(director, years+source+"&projection=years", 200)
		var compact map[string][]string
		if err := json.Unmarshal(response.Body.Bytes(), &compact); err != nil {
			t.Fatal(err)
		}
		if len(compact) != 1 || compact["years"] == nil || full.Period == nil || !slices.Equal(compact["years"], full.Period.Years) {
			t.Fatal("year projection differs from table", source, compact, full.Period)
		}
	}
	const picker = years + "service-timing&timing=duration&projection=years"
	call(feedbackTestSession{}, picker, 401)
	call(pic, picker, 403)
	call(director, strings.Replace(picker, "directorate=mrb", "directorate=tk", 1), 403)
	for _, suffix := range []string{"&field=massa", "&subscope=ci-timing", "&year=2026", "&customerType=external", "&exportScope=all"} {
		call(director, picker+suffix, 400)
	}

	const overview = base + "&projection=timing-overview"
	for _, period := range []string{"year=2026", "year=2025", "year=0", "year=0&years=2025,2026&compareYears=1", "year=2026&subscope=ci-timing&measurement=ci-torque"} {
		var cards map[string]timingCard
		response := call(director, overview+"&"+period, 200)
		if err := json.Unmarshal(response.Body.Bytes(), &cards); err != nil || len(cards) != 3 || strings.Contains(response.Body.String(), `"records":`) {
			t.Fatal("expected only the three overview cards", period, err)
		}
		for _, mode := range []string{"duration", "target", "measurement"} {
			kind := "bar"
			if mode == "target" {
				kind = "target"
			}
			detail := decode(base + "&timing=" + mode + "&chartType=" + kind + "&" + period)
			want := timingCard{Chart: detail.Chart, Period: detail.Period, Total: detail.Total, Review: detail.ServiceTimingReview}
			if !reflect.DeepEqual(cards[mode], want) {
				t.Fatalf("%s %s overview differs from detail: got %+v, want %+v", mode, period, cards[mode], want)
			}
		}
	}
	call(feedbackTestSession{}, overview, 401)
	call(pic, overview, 403)
	call(director, strings.Replace(overview, "directorate=mrb", "directorate=tk", 1), 403)
	for _, suffix := range []string{"&q=hidden", "&field=massa", "&customerType=external", "&year=2026&years=2024", "&exportScope=all"} {
		call(director, overview+suffix, 400)
	}

	// Exercise the actual pgx reader as well as the boundary unit tests.
	// This insert is guarded by the disposable database check above.
	exec(`WITH raw AS (
		INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi)
		SELECT $1::uuid,'ci-history',n,'{}','VALID' FROM generate_series(1,100001) n
		RETURNING id,nomor_baris_sumber
	)
	INSERT INTO fakta_sertifikat(nomor_sertifikat,batch_impor_id,baris_impor_id,nomor_pesanan,
		bidang_pengukuran,kode_direktorat,tanggal_pengesahan,tanggal_data_sumber)
	SELECT 'CI-PAGE-'||lpad(nomor_baris_sumber::text,6,'0'),$1::uuid,id,'CI-'||nomor_baris_sumber,
		'massa','SNSU_MRB','2026-01-11','2026-01-11T00:00:00Z' FROM raw`, v1)
	const history = "?view=history&year=0&directorate=mrb&chartId=history-year&pageSize=10"
	last := decode("/api/table-view" + history + "&page=10001")
	if last.Total != 100001 || last.SourceTotal != 100001 || last.Page != 10001 || len(last.Records) != 1 ||
		len(last.Chart.Points) != 1 || last.Chart.Points[0].Value != 100001 {
		t.Fatal("large history totals, chart or last page mismatch", last.Total, last.SourceTotal, last.Page, len(last.Records), last.Chart)
	}
	certificate := textValue(last.Records[0].Cells[0])
	export := call(director, "/api/table-view/export"+history+"&format=csv&q="+certificate, 200)
	if !strings.HasPrefix(certificate, "CI-PAGE-") || !strings.Contains(export.Body.String(), certificate) {
		t.Fatal("last certificate missing from export", certificate)
	}
}
