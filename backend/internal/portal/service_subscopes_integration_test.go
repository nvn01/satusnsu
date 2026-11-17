package portal

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

// The shared order deliberately contains several instrument requests. Scope
// selection must follow their catalogue identities, never the order number.
func TestCIServiceSubscopeFilters(t *testing.T) {
	dsn := os.Getenv("SERVICE_FILTER_TEST_DATABASE_URL")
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
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	labID := func(code string) string {
		t.Helper()
		var id string
		if err := db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode=$1 AND aktif`, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	mass, tkLab := labID("SNSU-MASSA"), labID("SNSU-KELISTRIKAN")
	batch, parent, foreign := feedbackTestID(), feedbackTestID(), feedbackTestID()
	force, torque := feedbackTestID(), feedbackTestID()
	exec(`INSERT INTO batch_impor(id,sistem_sumber,status,nama_berkas_asli,checksum_berkas)
	 VALUES($1::uuid,'SPARTA','APPLIED','scope-fixture.sql',repeat('c',64))`, batch)
	publication := feedbackTestID()
	exec(`INSERT INTO sparta_publikasi(id,batch_id,action,revision,request_id,reason,adapter_version,manifest)
	 VALUES($1::uuid,$2::uuid,'BASELINE',1,$3::uuid,'Disposable CI fixture','ci','{}')`, publication, batch, feedbackTestID())
	exec(`INSERT INTO sparta_aktif(publication_id,revision) VALUES($1::uuid,1)`, publication)
	for _, group := range []struct{ id, lab, code string }{{parent, mass, "ci-filter"}, {foreign, tkLab, "ci-foreign"}} {
		exec(`INSERT INTO sub_lingkup_laboratorium(id,laboratorium_id,kode,nama,referensi_sumber) VALUES($1::uuid,$2::uuid,$3::text,$3::text,'Disposable CI fixture')`, group.id, group.lab, group.code)
	}
	for _, detail := range []struct{ id, code string }{{force, "ci-force"}, {torque, "ci-torque"}} {
		exec(`INSERT INTO jenis_pengukuran_sublingkup(id,sub_lingkup_id,kode,nama) VALUES($1::uuid,$2::uuid,$3::text,$3::text)`, detail.id, parent, detail.code)
	}
	for i, item := range []struct{ lab, field, group, detail, status string }{
		{mass, "massa", parent, force, "Pendaftaran ditolak"},
		{mass, "massa", parent, torque, "Pendaftaran diterima"},
		{mass, "massa", "", "", "Order dibatalkan Lab"},
		{tkLab, "kelistrikan", foreign, "", "Pendaftaran ditolak"},
	} {
		request, catalogue := feedbackTestID(), ""
		if item.group != "" {
			catalogue = feedbackTestID()
			exec(`INSERT INTO katalog_layanan(id,sumber,id_sumber,laboratorium_id,bidang_sumber,nama,batch_impor_id)
			 VALUES($1::uuid,'CI_FILTER',$1::uuid::text,$2::uuid,$3,'CI instrument',$4::uuid)`, catalogue, item.lab, item.field, batch)
			exec(`INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber)
			 VALUES($1::uuid,$2::uuid,$3::uuid,NULLIF($4,'')::uuid,'MAPPED','Explicit fixture mapping','Disposable CI fixture')`, catalogue, item.lab, item.group, item.detail)
		}
		sourceID := fmt.Sprint(810001 + i)
		exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,tabel_sumber,laboratorium_id,bidang_sumber,katalog_layanan_id,
		 nomor_pesanan,nama_alat,status_sumber,status_analitik,tanggal_daftar,target_selesai,batch_impor_id)
		 VALUES($1::uuid,'SPARTA',$2,'kalibrasi','tb_pendaftarankalibrasi',$3::uuid,$4,NULLIF($5,'')::uuid,
		 'CI-SUBSCOPE-ORDER','CI instrument',$6,'diproses','2026-01-02','2026-01-20',$7::uuid)`, request, sourceID, item.lab, item.field, catalogue, item.status, batch)
		var rawID int64
		if err := db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi)
		 VALUES($1::uuid,'tb_pendaftarankalibrasi',$2,jsonb_build_object('id_pendaftarankalibrasi',$3::text,'attr_diterima_lab','2026-01-03','attr_pengesahan','2026-01-30'),'VALID') RETURNING id`, batch, 810001+i, sourceID).Scan(&rawID); err != nil {
			t.Fatal(err)
		}
		directorate := "SNSU_MRB"
		if item.field == "kelistrikan" {
			directorate = "SNSU_TK"
		}
		exec(`INSERT INTO fakta_sertifikat(nomor_sertifikat,batch_impor_id,baris_impor_id,nomor_pesanan,bidang_pengukuran,kode_direktorat,
		 tanggal_pengesahan,tanggal_data_sumber,permohonan_id) VALUES($1,$2::uuid,$3,'CI-SUBSCOPE-ORDER',$4,$5::"DirectorateCode",'2026-01-30','2026-09-23T00:00:00Z',$6::uuid)`,
			fmt.Sprintf("CI-SUBSCOPE-%d", i), batch, rawID, item.field, directorate, request)
		for j, day := range []string{"2025-12-10", "2026-01-10"} {
			exec(`INSERT INTO aktivitas_layanan(sumber,tabel_sumber,id_sumber,permohonan_id,jenis,tanggal_kejadian,tanggal_target_lama,tanggal_target_baru,status_kaitan,batch_impor_id)
			 VALUES('CI_FILTER','tb_target_ci',$1,$2::uuid,'target_selesai',$3::date,'2026-01-15','2026-01-20','linked',$4::uuid)`, fmt.Sprintf("%d-%d", i, j), request, day, batch)
		}
		exec(`INSERT INTO aktivitas_layanan(sumber,tabel_sumber,id_sumber,permohonan_id,jenis,tanggal_kejadian,status_kaitan,batch_impor_id)
		 VALUES('CI_FILTER','tb_revisi_ci',$1,$2::uuid,'revisi_sertifikat','2026-02-20','linked',$3::uuid)`, sourceID, request, batch)
	}
	handler := New("main-portal", db)
	mrb := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	queries := []string{
		"view=deadlines&kind=target_selesai&direction=postponed&group=Bulan",
		"view=services&metric=service-stages&phase=lab-total&group=Kelengkapan+tanggal",
		"view=delays&group=Bidang",
		"view=services&metric=requests&group=Bidang",
		"view=services&metric=queue&group=Bidang",
		"view=history&group=Tahun",
		"view=validated&kind=revisi&quarter=0&group=Bidang",
	}
	t.Run("request outcomes and scoped population", func(t *testing.T) {
		base := "view=services&metric=request-outcomes&group=Status+sumber&year=2026&field=massa&q=CI-SUBSCOPE-ORDER"
		for _, selection := range []struct {
			query             string
			cases, population int
		}{
			{"&subscope=ci-filter", 1, 2},
			{"&subscope=ci-filter&measurement=ci-force", 1, 1},
			{"&subscope=ci-filter&measurement=ci-torque", 0, 1},
			{"&subscope=unmapped", 1, 1},
		} {
			response := feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+base+selection.query, nil)
			feedbackExpect(t, response, 200)
			var data tableData
			if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			if data.Total != selection.cases || data.OutcomeContext == nil || data.OutcomeContext.Population != selection.population {
				t.Fatalf("%s: got %d cases and context %+v", selection.query, data.Total, data.OutcomeContext)
			}
		}
		feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+base+"&subscope=ci-foreign", nil), 400)
		feedbackExpect(t, feedbackTestCall(handler, tk, "GET", "/api/table-view?"+base+"&subscope=ci-filter", nil), 403)
		exported := feedbackTestCall(handler, mrb, "GET", "/api/table-view/export?"+base+"&subscope=ci-filter&format=csv&exportScope=all", nil)
		feedbackExpect(t, exported, 200)
		rows, err := csv.NewReader(strings.NewReader(exported.Body.String())).ReadAll()
		if err != nil || len(rows) != 2 || rows[1][0] != "810001" {
			t.Fatal("request-outcome export and filtered case disagree", rows, err)
		}
	})
	for _, query := range queries {
		t.Run(query, func(t *testing.T) {
			base := query + "&year=2026&field=massa&q=CI-SUBSCOPE-ORDER&pageSize=25"
			for _, selection := range []struct {
				query string
				total int
			}{{"", 3}, {"&subscope=ci-filter", 2}, {"&subscope=ci-filter&measurement=ci-force", 1}, {"&subscope=unmapped", 1}} {
				response := feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+base+selection.query, nil)
				feedbackExpect(t, response, 200)
				var data tableData
				if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
					t.Fatal(err)
				}
				if data.Total != selection.total || len(data.Records) != selection.total {
					t.Fatalf("canonical selection %s: got %d/%d rows, want %d", selection.query, data.Total, len(data.Records), selection.total)
				}
			}
			for _, invalid := range []string{"&subscope=missing", "&measurement=ci-force", "&subscope=ci-filter&measurement=foreign", "&subscope=ci-foreign"} {
				feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+base+invalid, nil), 400)
			}
			exported := feedbackTestCall(handler, mrb, "GET", "/api/table-view/export?"+base+"&subscope=ci-filter&measurement=ci-force&format=csv&exportScope=all", nil)
			feedbackExpect(t, exported, 200)
			rows, err := csv.NewReader(strings.NewReader(exported.Body.String())).ReadAll()
			if err != nil || len(rows) != 2 {
				t.Fatal("export and filtered table disagree", len(rows), err)
			}
			// A foreign directorate cannot acquire this group's identities.
			feedbackExpect(t, feedbackTestCall(handler, tk, "GET", "/api/table-view?"+base+"&subscope=ci-filter", nil), 403)
			tkBase := strings.Replace(base, "field=massa", "field=kelistrikan", 1)
			feedbackExpect(t, feedbackTestCall(handler, tk, "GET", "/api/table-view?"+tkBase+"&subscope=ci-filter", nil), 400)
			feedbackExpect(t, feedbackTestCall(handler, tk, "GET", "/api/table-view?"+tkBase+"&subscope=ci-foreign", nil), 200)
			feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+base+"&directorate=tk&subscope=ci-foreign", nil), 403)
			feedbackExpect(t, feedbackTestCall(handler, deputy, "GET", "/api/table-view?"+base+"&directorate=mrb&subscope=ci-foreign", nil), 400)
			feedbackExpect(t, feedbackTestCall(handler, feedbackTestSession{}, "GET", "/api/table-view?"+base, nil), 401)
		})
	}
	// Both event years remain selectable, and the detail preserves the complete
	// stored history of the selected request even when only 2026 is displayed.
	response := feedbackTestCall(handler, mrb, http.MethodGet, "/api/table-view?"+queries[0]+"&year=2026&field=massa&subscope=ci-filter&measurement=ci-force", nil)
	feedbackExpect(t, response, 200)
	if !strings.Contains(response.Body.String(), `"label":"Perubahan target alat (riwayat tersimpan)","value":"2"`) {
		t.Fatal("scope filter lost stored request history")
	}
	response = feedbackTestCall(handler, mrb, http.MethodGet, "/api/table-view?"+queries[0]+"&year=0&years=2025,2026&field=massa&subscope=ci-filter&measurement=ci-force", nil)
	feedbackExpect(t, response, 200)
	var all tableData
	if err = json.Unmarshal(response.Body.Bytes(), &all); err != nil || all.Total != 2 {
		t.Fatal("multi-year scope selection lost events", all.Total, err)
	}

	t.Run("Massa certificates use canonical dates and identities", func(t *testing.T) {
		t.Cleanup(func() {
			exec(`UPDATE permohonan_layanan SET nomor_sertifikat_sumber=NULL,tanggal_pengesahan_sumber=NULL,tanggal_daftar='2026-01-02',status_analitik='diproses',
			 status_sumber=CASE id_sumber WHEN '810002' THEN 'Pendaftaran diterima' WHEN '810003' THEN 'Order dibatalkan Lab' ELSE 'Pendaftaran ditolak' END
			 WHERE batch_impor_id=$1::uuid`, batch)
			exec(`UPDATE fakta_sertifikat SET kode_relasi_pelanggan=NULL WHERE batch_impor_id=$1::uuid`, batch)
		})
		// The archive has three January certificates. The active cohort has a
		// corrected date, a new certificate and one missing authorization date.
		exec(`UPDATE permohonan_layanan SET
		 nomor_sertifikat_sumber=CASE id_sumber WHEN '810001' THEN 'CI-SUBSCOPE-0' WHEN '810002' THEN 'CI-SERVICE-TORQUE' WHEN '810003' THEN 'CI-SUBSCOPE-2' ELSE 'CI-SUBSCOPE-3' END,
		 tanggal_pengesahan_sumber=CASE id_sumber WHEN '810001' THEN '2026-02-05'::date WHEN '810002' THEN '2026-10-23'::date WHEN '810004' THEN '2026-03-01'::date END,
		 tanggal_daftar=CASE WHEN id_sumber='810001' THEN '2025-12-30'::date ELSE tanggal_daftar END,
		 status_analitik='bersertifikat',status_sumber='Disahkan'
		 WHERE batch_impor_id=$1::uuid`, batch)
		exec(`UPDATE fakta_sertifikat SET kode_relasi_pelanggan=CASE nomor_sertifikat WHEN 'CI-SUBSCOPE-0' THEN 'E' ELSE 'IL' END WHERE batch_impor_id=$1::uuid`, batch)
		base := "view=history&metric=" + serviceCertificateMetric + "&field=massa&year=2026&pageSize=25"
		get := func(query string) tableData {
			t.Helper()
			res := feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+query, nil)
			feedbackExpect(t, res, http.StatusOK)
			var data tableData
			if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			return data
		}
		quarter := get(base + "&chartId=history-quarters")
		if quarter.Total != 2 || len(quarter.QuarterCoverage) != 4 || quarter.Period.LastDate != "2026-10-23" {
			t.Fatalf("unexpected dated cohort: %d rows, period %+v, coverage %+v", quarter.Total, quarter.Period, quarter.QuarterCoverage)
		}
		if quarter.QuarterCoverage[1].Value != nil || quarter.QuarterCoverage[1].Cutoff != "" || quarter.QuarterCoverage[3].Value == nil || *quarter.QuarterCoverage[3].Value != 1 {
			t.Fatalf("the archive cutoff supplied coverage to the service cohort: %+v", quarter.QuarterCoverage)
		}
		if quarter.Records[0].Cells[0] != "CI-SERVICE-TORQUE" || quarter.Records[1].Cells[6] != "2026-02-05" || quarter.Records[1].Cells[8] != "2025-12-30" {
			t.Fatalf("unexpected order, authorization or registration dates: %+v", quarter.Records)
		}
		for _, row := range quarter.Records {
			if row.ID != "certificate:"+row.SourceID || row.Cells[7] != row.SourceID || row.SourceTable != "permohonan_layanan" {
				t.Fatalf("missing canonical request link: %+v", row)
			}
		}
		for _, chart := range []string{"&group=Bulan&chartType=line", "&group=Bidang", "&chartId=history-year"} {
			data := get(base + chart)
			if data.Total != quarter.Total || len(data.Records) != len(quarter.Records) || data.Records[0].ID != quarter.Records[0].ID {
				t.Fatalf("chart %s did not use the same certificate cohort", chart)
			}
		}
		torque := base + "&subscope=ci-filter&measurement=ci-torque"
		if data := get(torque + "&customerType=unknown"); data.Total != 1 || data.Records[0].ID != quarter.Records[0].ID || data.Records[0].Cells[4] != "Tidak diketahui" {
			t.Fatalf("the new certificate acquired a different certificate's customer category: %+v", data.Records)
		}
		if get(torque+"&customerType=internal").Total != 0 || get(base+"&customerType=external").Total != 1 {
			t.Fatal("customer filters do not follow exact certificate attribution")
		}
		if archive := get("view=history&field=massa&year=2026&group=Tahun&q=CI-SUBSCOPE"); archive.Total != 3 || archive.Records[0].Cells[6] != "2026-01-30" {
			t.Fatal("the historical reader lost its original cohort or dates")
		}
		if filtered := get(base + "&subscope=unmapped"); filtered.Total != 0 {
			t.Fatal("the undated certificate entered the dated register")
		}
		undated := get("view=services&metric=requests&kind=kalibrasi&field=massa&year=2026&subscope=unmapped&q=CI-SUBSCOPE-ORDER")
		if undated.Total != 1 {
			t.Fatalf("expected the undated order in Operasional: %d", undated.Total)
		}
		details := map[string]string{}
		for _, field := range undated.Records[0].Details {
			details[field.Label] = field.Value
		}
		if details["No. Sertifikat Sumber"] != "CI-SUBSCOPE-2" || details["Tanggal Pengesahan Sumber"] != "" {
			t.Fatal("missing authorization was replaced in order details", details)
		}
		for _, format := range []string{"csv", "xlsx"} {
			res := feedbackTestCall(handler, mrb, "GET", "/api/table-view/export?"+torque+"&customerType=unknown&format="+format+"&exportScope=all", nil)
			feedbackExpect(t, res, http.StatusOK)
			var records [][]string
			var err error
			if format == "csv" {
				records, err = csv.NewReader(strings.NewReader(res.Body.String())).ReadAll()
			} else {
				book, openErr := excelize.OpenReader(bytes.NewReader(res.Body.Bytes()))
				if openErr != nil {
					t.Fatal(openErr)
				}
				defer book.Close()
				records, err = book.GetRows("Data")
				if err == nil && len(records) == 2 && len(records[1]) > 6 {
					rawDate, cellErr := book.GetCellValue("Data", "G2", excelize.Options{RawCellValue: true})
					if cellErr != nil {
						t.Fatal(cellErr)
					}
					serial, parseErr := strconv.ParseFloat(rawDate, 64)
					if parseErr != nil {
						t.Fatal(parseErr)
					}
					date, dateErr := excelize.ExcelDateToTime(serial, false)
					if dateErr != nil {
						t.Fatal(dateErr)
					}
					records[1][6] = date.Format("2006-01-02")
				}
			}
			if err != nil || len(records) != 2 || len(records[1]) < 9 || records[1][0] != "CI-SERVICE-TORQUE" || records[1][6] != "2026-10-23" || records[1][7] != quarter.Records[0].SourceID {
				t.Fatalf("%s export disagrees with filtered register: %v, %v", format, records, err)
			}
		}
		feedbackExpect(t, feedbackTestCall(handler, tk, "GET", "/api/table-view?"+base, nil), http.StatusForbidden)
		feedbackExpect(t, feedbackTestCall(handler, deputy, "GET", "/api/table-view?"+base+"&directorate=tk", nil), http.StatusForbidden)
		feedbackExpect(t, feedbackTestCall(handler, feedbackTestSession{}, "GET", "/api/table-view?"+base, nil), http.StatusUnauthorized)
		feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+strings.Replace(base, "field=massa", "field=panjang", 1), nil), http.StatusBadRequest)
		exec(`UPDATE permohonan_layanan SET tanggal_pengesahan_sumber='2025-12-31' WHERE batch_impor_id=$1::uuid AND id_sumber='810003'`, batch)
		combined := strings.Replace(base, "year=2026", "year=0&years=2025,2026&compareYears=1", 1)
		if data := get(combined + "&chartId=history-quarters"); data.Total != 3 || len(data.Chart.Series) != 2 {
			t.Fatal("multi-year certificate cohort lost dated orders", data.Total, data.Chart.Series)
		}
		exec(`UPDATE permohonan_layanan SET nomor_sertifikat_sumber='CI-SUBSCOPE-0' WHERE batch_impor_id=$1::uuid AND id_sumber='810003'`, batch)
		feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+base, nil), http.StatusServiceUnavailable)
	})

	t.Run("unified revisions retain event identity across years and exports", func(t *testing.T) {
		const order = "CI-UNIFIED-REVISION-ORDER"
		var catalogue string
		if err := db.QueryRow(ctx, `SELECT katalog_layanan_id::text FROM permohonan_layanan WHERE batch_impor_id=$1::uuid AND id_sumber='810001'`, batch).Scan(&catalogue); err != nil {
			t.Fatal(err)
		}
		firstRequest := feedbackTestID()
		for i := 0; i < 132; i++ {
			eventDate, authorized := "", ""
			switch {
			case i < 20:
				month := 2
				if i >= 16 {
					month = 11
				} else if i >= 10 {
					month = 8
				} else if i >= 6 {
					month = 5
				}
				eventDate, authorized = fmt.Sprintf("2026-%02d-05", month), "2026-01-02"
			case i < 37:
				eventDate, authorized = "2025-12-05", "2025-01-02"
			default:
				eventDate, authorized = "2021-07-05", "2021-01-02"
			}
			request := feedbackTestID()
			if i < 2 {
				request = firstRequest
			}
			if i != 1 {
				if i == 2 {
					authorized = "2025-12-31"
				}
				if i == 19 {
					authorized = ""
				}
				exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,tabel_sumber,laboratorium_id,bidang_sumber,katalog_layanan_id,
				 nomor_pesanan,nomor_sertifikat_sumber,tanggal_pengesahan_sumber,batch_impor_id)
				 VALUES($1::uuid,'SPARTA',$2,'kalibrasi','tb_pendaftarankalibrasi',$3::uuid,'massa',$4::uuid,$5,$6,NULLIF($7,'')::date,$8::uuid)`,
					request, fmt.Sprintf("ci-revision-request-%d", i), mass, catalogue, order, fmt.Sprintf("CI-REVISION-CERT-%d", i), authorized, batch)
			}
			sourceRow := 900000 + i
			exec(`INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi)
			 VALUES($1::uuid,'tb_sertifikat_revisi',$2,jsonb_build_object('attr_tanggal_pengesahan',$3::text,'attr_revisi_ke','1'),'VALID')`, batch, sourceRow, eventDate[:4]+"-01-01")
			exec(`INSERT INTO aktivitas_layanan(sumber,tabel_sumber,id_sumber,permohonan_id,jenis,tanggal_kejadian,alasan,status_kaitan,batch_impor_id)
			 VALUES('SPARTA','tb_sertifikat_revisi',$1,$2::uuid,'revisi_sertifikat',$3::date,'Alasan fixture terpadu','linked',$4::uuid)`, strconv.Itoa(sourceRow), request, eventDate, batch)
		}
		// Missing dates and removed activities cannot enter a dated register.
		exec(`INSERT INTO aktivitas_layanan(sumber,tabel_sumber,id_sumber,permohonan_id,jenis,tanggal_kejadian,dihapus_di_sumber,status_kaitan,batch_impor_id)
		 VALUES('SPARTA','tb_sertifikat_revisi','ci-undated',$1::uuid,'revisi_sertifikat',NULL,false,'linked',$2::uuid),
		 ('SPARTA','tb_sertifikat_revisi','ci-deleted',$1::uuid,'revisi_sertifikat','2026-11-06',true,'linked',$2::uuid)`, firstRequest, batch)
		base := "view=validated&kind=revisi&metric=" + serviceRevisionMetric + "&field=massa&quarter=0&pageSize=100&q=" + order
		get := func(query string) tableData {
			t.Helper()
			response := feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+query, nil)
			feedbackExpect(t, response, http.StatusOK)
			var data tableData
			if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			return data
		}
		for _, period := range []struct {
			year           string
			events, unique int
		}{{"2026", 20, 19}, {"2025", 17, 17}, {"0", 132, 131}} {
			query := base + "&year=" + period.year + "&chartId=validated-quarters"
			data := get(query)
			if data.Total != period.events || data.Period.Cutoff != "" || data.Period.LastDate != map[string]string{"2026": "2026-11-05", "2025": "2025-12-05", "0": "2026-11-05"}[period.year] {
				t.Fatalf("wrong revision cohort for %s: %+v, %d", period.year, data.Period, data.Total)
			}
			var sum float64
			for _, point := range data.Chart.Points {
				sum += point.Value
				if point.Value == 0 && !point.Missing {
					t.Fatal("an empty quarter acquired coverage without source evidence")
				}
			}
			if int(sum) != period.events {
				t.Fatal("quarter chart differs from dated events", sum, data.Total)
			}
			for _, metric := range data.Metrics {
				if metric.Label == "Sertifikat unik direvisi" && int(metric.Value) != period.unique {
					t.Fatal("repeat revisions were collapsed", metric)
				}
			}
			allRows := append([]tableRow{}, data.Records...)
			if data.Total > len(allRows) {
				allRows = append(allRows, get(query+"&page=2").Records...)
			}
			byID := map[string]tableRow{}
			for _, row := range allRows {
				if row.ID != "revision:"+row.SourceID || row.SourceTable != "aktivitas_layanan" || row.Cells[8] != row.SourceID {
					t.Fatalf("missing canonical event identity: %+v", row)
				}
				byID[row.SourceID] = row
			}
			if len(byID) != period.events {
				t.Fatal("pagination repeated or lost events", len(byID))
			}
			for _, format := range []string{"csv", "xlsx"} {
				response := feedbackTestCall(handler, mrb, "GET", "/api/table-view/export?"+query+"&format="+format+"&exportScope=filtered", nil)
				feedbackExpect(t, response, http.StatusOK)
				var exported [][]string
				if format == "csv" {
					exported, err = csv.NewReader(strings.NewReader(response.Body.String())).ReadAll()
				} else {
					book, openErr := excelize.OpenReader(bytes.NewReader(response.Body.Bytes()))
					if openErr != nil {
						t.Fatal(openErr)
					}
					exported, err = book.GetRows("Data")
					if err != nil || len(exported) != period.events+1 {
						book.Close()
						t.Fatal("Excel data worksheet lost events", len(exported), err)
					}
					for rowIndex, row := range exported[1:] {
						for colIndex, column := range data.Columns {
							if column.Type != "date" || colIndex >= len(row) || row[colIndex] == "" {
								continue
							}
							cell, _ := excelize.CoordinatesToCellName(colIndex+1, rowIndex+2)
							raw, cellErr := book.GetCellValue("Data", cell, excelize.Options{RawCellValue: true})
							serial, parseErr := strconv.ParseFloat(raw, 64)
							value, dateErr := excelize.ExcelDateToTime(serial, false)
							if cellErr != nil || parseErr != nil || dateErr != nil {
								t.Fatal("unreadable export date", cell, cellErr, parseErr, dateErr)
							}
							row[colIndex] = value.Format("2006-01-02")
						}
					}
					book.Close()
				}
				if err != nil || len(exported) != period.events+1 {
					t.Fatal("export lost events", format, len(exported), err)
				}
				seen := map[string]bool{}
				for _, row := range exported[1:] {
					wanted, exists := byID[row[8]]
					if !exists || seen[row[8]] {
						t.Fatal("export duplicated event identities", format)
					}
					seen[row[8]] = true
					for i := range data.Columns {
						if row[i] != textValue(wanted.Cells[i]) {
							t.Fatalf("%s column %s differs from the table: %q / %q", format, data.Columns[i].Label, row[i], textValue(wanted.Cells[i]))
						}
					}
				}
			}
		}
		if get(base+"&year=2026&authorizationYear=unknown").Total != 1 || get(base+"&year=2026&authorizationYear=2025").Total != 1 {
			t.Fatal("authorization dates were inferred or replaced by archived facts")
		}
		if get(base+"&year=2026&subscope=ci-filter&measurement=ci-force").Total != 20 || get(base+"&year=2026&subscope=ci-filter&measurement=ci-torque").Total != 0 {
			t.Fatal("revision scope followed an order number instead of its request identity")
		}
		if get(base+"&year=0&years=2025,2026&compareYears=1&chartId=validated-quarters").Total != 37 {
			t.Fatal("multi-year selection lost revision events")
		}
		feedbackExpect(t, feedbackTestCall(handler, tk, "GET", "/api/table-view?"+base+"&year=2026", nil), http.StatusForbidden)
		feedbackExpect(t, feedbackTestCall(handler, deputy, "GET", "/api/table-view?"+base+"&year=2026&directorate=tk", nil), http.StatusForbidden)
		feedbackExpect(t, feedbackTestCall(handler, feedbackTestSession{}, "GET", "/api/table-view?"+base+"&year=2026", nil), http.StatusUnauthorized)
		feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+strings.Replace(base, "field=massa", "field=panjang", 1)+"&year=2026", nil), http.StatusBadRequest)
		feedbackExpect(t, feedbackTestCall(handler, mrb, "GET", "/api/table-view?"+strings.Replace(base, "kind=revisi", "kind=pelaksana", 1)+"&year=2026", nil), http.StatusBadRequest)
	})
}
