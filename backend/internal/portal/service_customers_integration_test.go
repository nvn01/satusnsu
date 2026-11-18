package portal

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestCIUnifiedCustomers(t *testing.T) {
	dsn := os.Getenv("CUSTOMER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable GitHub Actions database required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || os.Getenv("GITHUB_ACTIONS") != "true" || cfg.ConnConfig.Database != "customer_reader_test" || (cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "127.0.0.1") {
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
	base, batch, pub := feedbackTestID(), feedbackTestID(), feedbackTestID()
	exec(`INSERT INTO batch_impor(id,sistem_sumber,status,profil_ekstraksi) VALUES($1::uuid,'SPARTA','APPLIED','legacy'),($2::uuid,'SPARTA','APPLIED','customer-fixture')`, base, batch)
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,action,revision,request_id,reason,adapter_version,manifest) VALUES($1::uuid,$2::uuid,$3::uuid,'BASELINE',1,$4::uuid,'Customer reader CI','ci','{}')`, pub, base, batch, feedbackTestID())
	for i := 1; i <= 32; i++ {
		id, key := feedbackTestID(), fmt.Sprint(i)
		owner := fmt.Sprintf("Nama order %d", i)
		if i == 2 {
			owner = "Nama order 1"
		}
		internal := "0"
		if i <= 10 {
			internal = "1"
		}
		var raw int64
		if err := db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi) VALUES($1::uuid,'kalibrasi',$2,$3::text,jsonb_build_object('id',$3::text,'is_internal',$4::text),'VALID') RETURNING id`, batch, i, key, internal).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		exec(`INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi) VALUES($1::uuid,'kalibrasi_alat',$2,$3::text,jsonb_build_object('kalibrasi_id',$3::text,'nama_pemilik_alat',$4::text,'alamat_pemilik_alat','Alamat order di Jakarta'),'VALID')`, batch, i, key, owner)
		exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,tabel_sumber,laboratorium_id,bidang_sumber,nomor_pesanan,nomor_sertifikat_sumber,tanggal_daftar,tanggal_pengesahan_sumber,batch_impor_id)
		 SELECT $1::uuid,'SPARTA',$2::text,'kalibrasi','kalibrasi',id,'massa',CASE WHEN $3=32 THEN NULL ELSE 'ORDER-'||$2::text END,CASE WHEN $3<=13 THEN 'CERT-'||$2::text ELSE NULL END,'2026-10-30',CASE WHEN $3<=13 THEN '2026-11-06'::date ELSE NULL END,$4::uuid FROM laboratorium WHERE kode='SNSU-MASSA'`, id, key, i, base)
		exec(`INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id) VALUES($1::uuid,'kalibrasi',$2,$3,$4::uuid)`, pub, key, raw, id)
		if i <= 2 {
			exec(`INSERT INTO fakta_sertifikat(nomor_sertifikat,batch_impor_id,baris_impor_id,nomor_pesanan,bidang_pengukuran,kode_direktorat,tanggal_pengesahan,tanggal_data_sumber,permohonan_id,kode_relasi_pelanggan,harga_tagihan_rupiah)
			 VALUES('CERT-'||$1::text,$2::uuid,$3,'ORDER-'||$1::text,'massa','SNSU_MRB','2026-11-06',now(),$4::uuid,CASE WHEN $5=1 THEN 'E' ELSE NULL END,CASE WHEN $5=1 THEN 0 ELSE 1250000 END)`, key, batch, raw, id, i)
		}
	}
	exec(`SELECT sparta_project_customers($1::uuid)`, pub)
	exec(`INSERT INTO sparta_aktif(publication_id,revision) VALUES($1::uuid,1)`, pub)
	h := New("main-portal", db)
	feedbackExpect(t, feedbackTestCall(h, feedbackTestSession{}, "GET", "/api/table-view?view=services&field=massa&year=2026&metric=customer-orders", nil), 401)
	mrb := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	baseQuery := "view=services&field=massa&year=2026&pageSize=100&group=Nama+Pemilik"
	read := func(extra string) tableData {
		t.Helper()
		response := feedbackTestCall(h, mrb, "GET", "/api/table-view?"+baseQuery+extra, nil)
		feedbackExpect(t, response, 200)
		var data tableData
		if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	orders := read("&metric=customer-orders")
	if orders.Total != 32 || orders.CustomerReview == nil || orders.CustomerReview.OwnerMissing != 0 || orders.CustomerReview.AddressMissing != 0 {
		t.Fatal("32 owners/addresses not available in reader", orders.Total, orders.CustomerReview)
	}
	certs := read("&metric=customer-certificates")
	if certs.Total != 13 || certs.CustomerReview.PriceKnown != 2 || certs.CustomerReview.PriceMissing != 11 {
		t.Fatal("certificate grain or missing billing differs", certs.Total, certs.CustomerReview)
	}
	all := read("&metric=customer-frequency")
	external := read("&metric=customer-frequency&customerType=external")
	if all.Total != 12 || all.CustomerReview.Records != 13 || external.Total != 4 || external.CustomerReview.Records != 4 {
		t.Fatal("customer origin applied after name aggregation", all.Total, external.Total)
	}
	for _, row := range external.Records {
		if row.Cells[0] == "Nama order 1" && row.Cells[2] != float64(1) {
			t.Fatal("mixed-origin name aggregate leaked another origin", row.Cells)
		}
	}
	for _, selection := range []struct {
		value string
		want  int
	}{{"external", 4}, {"internal", 9}, {"unknown", 0}} {
		data := read("&metric=customer-certificates&customerType=" + selection.value)
		if data.Total != selection.want {
			t.Fatal("wrong unified origin", selection, data.Total)
		}
		response := feedbackTestCall(h, mrb, "GET", "/api/table-view?view=history&metric=service-certificates&field=massa&year=2026&group=Jenis+Pelanggan&customerType="+selection.value, nil)
		feedbackExpect(t, response, 200)
		var certificates tableData
		if json.Unmarshal(response.Body.Bytes(), &certificates) != nil || certificates.Total != selection.want {
			t.Fatal("certificate/customer origins disagree", selection, certificates.Total)
		}
	}
	for _, fixture := range []struct {
		metric               string
		rows, owner, address int
	}{{"customer-price", 14, 2, 3}, {"customer-orders", 33, 1, 2}} {
		for _, format := range []string{"csv", "xlsx"} {
			response := feedbackTestCall(h, mrb, "GET", "/api/table-view/export?"+baseQuery+"&metric="+fixture.metric+"&format="+format+"&exportScope=all", nil)
			feedbackExpect(t, response, 200)
			var rows [][]string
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
			if err != nil || len(rows) != fixture.rows {
				t.Fatal("export population differs", format, len(rows), err)
			}
			known, zero, missing := 0, 0, 0
			withoutOrder := 0
			for _, row := range rows[1:] {
				if fixture.metric == "customer-price" {
					if row[8] == "" {
						missing++
					} else {
						known++
						if row[8] == "0" {
							zero++
						}
					}
				} else if row[0] == "" {
					withoutOrder++
				}
				if row[fixture.owner] == "" || row[fixture.address] != "Alamat order di Jakarta" {
					t.Fatal("export lost owner/address", format)
				}
			}
			if fixture.metric == "customer-price" && (known != 2 || zero != 1 || missing != 11) {
				t.Fatal("export changed zero/missing billing", format, known, zero, missing)
			}
			if fixture.metric == "customer-orders" && withoutOrder != 1 {
				t.Fatal("order without number lost", format, withoutOrder)
			}
		}
	}
	feedbackExpect(t, feedbackTestCall(h, tk, "GET", "/api/table-view?"+baseQuery+"&metric=customer-orders", nil), 403)
	feedbackExpect(t, feedbackTestCall(h, mrb, "GET", "/api/table-view?"+baseQuery+"&metric=customer-orders&customerType=invalid", nil), 400)
	feedbackExpect(t, feedbackTestCall(h, mrb, "GET", "/api/table-view?view=services&field=panjang&year=2026&metric=customer-orders", nil), 400)
}
