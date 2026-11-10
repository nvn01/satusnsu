package portal

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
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
}
