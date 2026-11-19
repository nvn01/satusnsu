package portal

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestCIServiceParameters(t *testing.T) {
	dsn := os.Getenv("PARAMETER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable CI database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "parameter_reader_test" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
		t.Fatal("refusing parameter fixture outside disposable CI")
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
	base, batch, pub := feedbackTestID(), feedbackTestID(), feedbackTestID()
	exec(`INSERT INTO batch_impor(id,sistem_sumber,status,profil_ekstraksi) VALUES($1::uuid,'SPARTA','APPLIED','legacy'),($2::uuid,'SPARTA','APPLIED','parameter-ci')`, base, batch)
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,action,revision,request_id,reason,adapter_version,manifest) VALUES($1::uuid,$2::uuid,$3::uuid,'BASELINE',1,$4::uuid,'Parameter reader CI','ci','{}')`, pub, base, batch, feedbackTestID())
	for _, scope := range []struct{ code, name, detail string }{{"gaya-torsi", "Gaya & Torsi", "torsi"}, {"tekanan", "Tekanan", "tekanan"}} {
		exec(`INSERT INTO sub_lingkup_laboratorium(laboratorium_id,kode,nama,referensi_sumber) SELECT id,$1,$2,'Disposable CI fixture' FROM laboratorium WHERE kode='SNSU-MASSA'`, scope.code, scope.name)
		exec(`INSERT INTO jenis_pengukuran_sublingkup(sub_lingkup_id,kode,nama) SELECT s.id,$1::text,$1::text FROM sub_lingkup_laboratorium s JOIN laboratorium l ON l.id=s.laboratorium_id AND l.kode='SNSU-MASSA' WHERE s.kode=$2`, scope.detail, scope.code)
	}
	var cat string
	if err := db.QueryRow(ctx, `INSERT INTO katalog_layanan(sumber,id_sumber,tabel_sumber,jenis_layanan,nama,laboratorium_id,batch_impor_id) SELECT 'SPARTA','22','tb_alat_order','kalibrasi','Torque Transducer',id,$1::uuid FROM laboratorium WHERE kode='SNSU-MASSA' RETURNING id::text`, base).Scan(&cat); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber) SELECT $1::uuid,l.id,s.id,m.id,'MAPPED','CI exact attribution','Disposable CI fixture' FROM laboratorium l JOIN sub_lingkup_laboratorium s ON s.laboratorium_id=l.id AND s.kode='gaya-torsi' JOIN jenis_pengukuran_sublingkup m ON m.sub_lingkup_id=s.id AND m.kode='torsi' WHERE l.kode='SNSU-MASSA'`, cat)
	raw := func(table, key string, ordinal int, fields map[string]any) int64 {
		t.Helper()
		body, _ := json.Marshal(fields)
		var id int64
		if err := db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,id_sumber_teks,nomor_baris_sumber,data_mentah,status_validasi) VALUES($1::uuid,$2,$3,$4,$5::jsonb,'VALID') RETURNING id`, batch, table, key, ordinal, string(body)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	raw("alat", "22", 1, map[string]any{"nama": "Torque Transducer"})
	raw("tarif_v4", "489", 1, map[string]any{"nama": "10–2000 Nm"})
	raw("tarif_v4", "682", 2, map[string]any{"nama": "Source conflict"})
	raw("alat_tarif_v4", "1", 1, map[string]any{"alat_id": "22", "tarif_v4_id": "489"})
	requestID := feedbackTestID()
	registration := raw("kalibrasi", "1", 1, map[string]any{"alat_id": "22", "is_internal": "0"})
	exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,tabel_sumber,jenis_layanan,laboratorium_id,tanggal_daftar,batch_impor_id) SELECT $1::uuid,'SPARTA','parameter-reader:1','kalibrasi','kalibrasi',id,'2026-11-06',$2::uuid FROM laboratorium WHERE kode='SNSU-MASSA'`, requestID, base)
	exec(`INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id) VALUES($1::uuid,'kalibrasi','1',$2,$3::uuid)`, pub, registration, requestID)
	raw("kalibrasi_parameter", "1", 1, map[string]any{"kalibrasi_id": "1", "tarif_v4_id": "489", "qty": "0", "harga": "0", "total": nil, "satuan": "per arah"})
	raw("kalibrasi_parameter", "2", 2, map[string]any{"kalibrasi_id": "1", "tarif_v4_id": "682", "qty": "1", "harga": "7", "total": "7", "satuan": "per arah"})
	exec(`SELECT sparta_project_parameters($1::uuid)`, pub)
	exec(`SELECT sparta_project_customers($1::uuid)`, pub)
	exec(`INSERT INTO sparta_aktif(publication_id,revision) VALUES($1::uuid,1)`, pub)
	h := New("main-portal", db)
	mrb := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	var massaID string
	if err := db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&massaID); err != nil {
		t.Fatal(err)
	}
	pic := feedbackTestUser(t, db, "lab_staff", massaID, false)
	query := "view=services&metric=service-parameters&field=massa&year=2026&group=Kaitan+tarif&pageSize=100"
	read := func(q string) tableData {
		t.Helper()
		response := feedbackTestCall(h, mrb, "GET", "/api/table-view?"+q, nil)
		feedbackExpect(t, response, 200)
		var data tableData
		if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := read(query)
	if data.Total != 2 || data.Records[0].Cells[4] != float64(0) || data.Records[0].Cells[5] != float64(0) || data.Records[0].Cells[6] != nil {
		t.Fatal("parameter grain/zero/NULL lost", data.Records)
	}
	for _, extra := range []string{"&subscope=gaya-torsi&measurement=torsi", "&customerType=external"} {
		if read(query+extra).Total != 2 {
			t.Fatal("numberless order lost source attribution", extra)
		}
	}
	for _, extra := range []string{"&subscope=tekanan", "&customerType=internal"} {
		if read(query+extra).Total != 0 {
			t.Fatal("foreign cohort leaked", extra)
		}
	}
	for _, session := range []feedbackTestSession{tk, pic} {
		feedbackExpect(t, feedbackTestCall(h, session, "GET", "/api/table-view?"+query, nil), 403)
	}
	feedbackExpect(t, feedbackTestCall(h, feedbackTestSession{}, "GET", "/api/table-view?"+query, nil), 401)
	for _, format := range []string{"csv", "xlsx"} {
		response := feedbackTestCall(h, mrb, "GET", "/api/table-view/export?"+query+"&exportScope=all&format="+format, nil)
		feedbackExpect(t, response, 200)
		var rows [][]string
		var err error
		if format == "csv" {
			rows, err = csv.NewReader(strings.NewReader(strings.TrimPrefix(response.Body.String(), "\ufeff"))).ReadAll()
		} else {
			book, e := excelize.OpenReader(bytes.NewReader(response.Body.Bytes()))
			if e != nil {
				t.Fatal(e)
			}
			rows, err = book.GetRows("Data", excelize.Options{RawCellValue: true})
			_ = book.Close()
		}
		if err != nil || len(rows) != 3 || rows[1][4] != "0" || rows[1][5] != "0" || rows[1][6] != "" || rows[2][7] != "Tarif tidak sesuai katalog alat" {
			t.Fatal("parameter export changed literal values/conflict", format, rows, err)
		}
	}
}
