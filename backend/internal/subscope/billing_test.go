package subscope

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func billingID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func TestIsolatedInvoiceAttributionIsInvariantUnderDisplayFilters(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, "p02_test") {
		t.Fatal("isolated database required")
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	lab, other, batch := billingID(), billingID(), billingID()
	for i, id := range []string{lab, other} {
		_, err = tx.Exec(ctx, `INSERT INTO laboratorium(id,kode,slug,nama,kode_direktorat) VALUES($1::uuid,$2,$2,$3,'SNSU_MRB')`, id, "BILL-"+id, fmt.Sprintf("Invoice fixture %d", i))
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO batch_impor(id,sistem_sumber,nama_berkas_asli,checksum_berkas,status,total_baris,baris_diterima) VALUES($1::uuid,'BILLING_FIXTURE','isolated.sql',$2,'APPLIED',0,0)`, batch, strings.ReplaceAll(billingID()+billingID(), "-", ""))
	if err != nil {
		t.Fatal(err)
	}
	makeScope := func(owner, code string) (string, string) {
		t.Helper()
		scope, detail := billingID(), billingID()
		_, err := tx.Exec(ctx, `INSERT INTO sub_lingkup_laboratorium(id,laboratorium_id,kode,nama,referensi_sumber) VALUES($1::uuid,$2::uuid,$3::text,$3::text,'Isolated billing fixture')`, scope, owner, code)
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO jenis_pengukuran_sublingkup(id,sub_lingkup_id,kode,nama) VALUES($1::uuid,$2::uuid,$3::text,$3::text)`, detail, scope, code)
		if err != nil {
			t.Fatal(err)
		}
		return scope, detail
	}
	mass, massDetail := makeScope(lab, "massa")
	pressure, pressureDetail := makeScope(lab, "tekanan")
	otherScope, otherDetail := makeScope(other, "massa")
	makeRequest := func(owner, scope, detail string) string {
		t.Helper()
		catalog, request := billingID(), billingID()
		_, err := tx.Exec(ctx, `INSERT INTO katalog_layanan(id,sumber,id_sumber,laboratorium_id,nama,batch_impor_id) VALUES($1::uuid,'BILLING_FIXTURE',$1::uuid::text,$2::uuid,'Fixture calibration',$3::uuid)`, catalog, owner, batch)
		if err != nil {
			t.Fatal(err)
		}
		if scope != "" {
			_, err = tx.Exec(ctx, `INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'MAPPED','Explicit fixture mapping','Isolated test')`, catalog, owner, scope, detail)
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,laboratorium_id,katalog_layanan_id,tanggal_daftar,batch_impor_id) VALUES($1::uuid,'BILLING_FIXTURE',$1::uuid::text,'kalibrasi',$2::uuid,$3::uuid,'2098-01-01',$4::uuid)`, request, owner, catalog, batch)
		if err != nil {
			t.Fatal(err)
		}
		return request
	}
	massRequest := makeRequest(lab, mass, massDetail)
	pressureRequest := makeRequest(lab, pressure, pressureDetail)
	unknownRequest := makeRequest(lab, "", "")
	otherRequest := makeRequest(other, otherScope, otherDetail)
	invoice := func(code, request string, amount any) {
		t.Helper()
		id := billingID()
		_, err := tx.Exec(ctx, `INSERT INTO aktivitas_layanan(id,sumber,tabel_sumber,id_sumber,permohonan_id,jenis,tanggal_bayar,jumlah_rupiah,kode_tagihan,status_kaitan,batch_impor_id) VALUES($1::uuid,'BILLING_FIXTURE','tb_pendaftarankalibrasi_billing',$1::uuid::text,$2::uuid,'tagihan','2098-01-02',$3,$4,'linked',$5::uuid)`, id, request, amount, code, batch)
		if err != nil {
			t.Fatal(err)
		}
	}
	// Duplicate copies of one known invoice remain one amount. A same-lab
	// invoice spanning known and unknown/different scopes is explicitly unassigned.
	invoice("KNOWN", massRequest, int64(700))
	invoice("KNOWN", massRequest, int64(700))
	invoice("TWO-SCOPES", massRequest, int64(100))
	invoice("TWO-SCOPES", pressureRequest, int64(100))
	invoice("KNOWN-UNKNOWN", massRequest, int64(50))
	invoice("KNOWN-UNKNOWN", unknownRequest, int64(50))
	invoice("CONFLICT", massRequest, int64(200))
	invoice("CONFLICT", pressureRequest, int64(250))
	invoice("MULTI-LAB", massRequest, int64(300))
	invoice("MULTI-LAB", otherRequest, int64(300))
	invoice("NULL-CONFLICT", massRequest, int64(60))
	invoice("NULL-CONFLICT", pressureRequest, nil)
	authorized := []string{lab, other}
	check := func(display []string, selected, measurement string, want map[string]int64) {
		t.Helper()
		items, err := loadBilling(ctx, tx, authorized, display, []int{2098}, selected, measurement)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]int64{}
		var held, ambiguous int64
		for _, item := range items {
			if item.Metadata {
				held = item.Withheld
				ambiguous = item.Ambiguous
			} else {
				got[item.Code] += item.Amount
			}
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("selection %s/%s amount=%v want=%v", selected, measurement, got, want)
		}
		if held != 3 || ambiguous != 2 {
			t.Fatalf("unexplained invoice population: held=%d ambiguous=%d", held, ambiguous)
		}
	}
	check([]string{lab}, "", "", map[string]int64{"massa": 700, "unmapped": 150})
	check([]string{lab}, "massa", "", map[string]int64{"massa": 700})
	check([]string{lab}, "massa", "massa", map[string]int64{"massa": 700})
	check([]string{lab}, "tekanan", "", map[string]int64{})
	check([]string{lab}, "unmapped", "", map[string]int64{"unmapped": 150})
	// Choosing a laboratory after attribution cannot turn a multi-lab invoice
	// into a full amount for that laboratory, even with a matching sublingkup.
	check([]string{lab, other}, "massa", "", map[string]int64{"massa": 700})
}
