package adminops

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

// This fixture runs only in the disposable GitHub Actions database. The normal
// publication transaction is also covered by TestCISpartaCombinedPublication.
func TestCISpartaCustomerProjection(t *testing.T) {
	ctx, db, _ := integrationDB(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	legacy, batch, publication := newID(), newID(), newID()
	for _, b := range []struct{ id, profile string }{{legacy, "legacy"}, {batch, "customer-fixture"}} {
		exec(`INSERT INTO batch_impor(id,sistem_sumber,checksum_berkas,profil_ekstraksi,status) VALUES($1::uuid,'SPARTA',repeat('d',64),$2,'APPLIED')`, b.id, b.profile)
	}
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,action,revision,request_id,reason,adapter_version,manifest)
	 VALUES($1::uuid,$2::uuid,$3::uuid,'BASELINE',1,$4::uuid,'Customer CI fixture','ci','{}')`, publication, legacy, batch, newID())
	raw := func(target, table, key string, ordinal int, values map[string]string) int64 {
		t.Helper()
		payload, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		var id int64
		if err := db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi)
		 VALUES($1::uuid,$2,$3,$4,$5::jsonb,'VALID') RETURNING id`, target, table, ordinal, key, string(payload)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	oldRow := raw(legacy, "kalibrasi", "1", 1, map[string]string{"id": "1"})
	for i := 1; i <= 19; i++ {
		raw(batch, "master_pemilik_alat", fmt.Sprint(i), i, map[string]string{"id": fmt.Sprint(i), "nama_pemilik_alat": "Nama master berbeda", "alamat_pemilik_alat": "Alamat master berbeda"})
	}
	for i := 1; i <= 26; i++ {
		raw(batch, "master_data_alat", fmt.Sprint(i), i, map[string]string{"id": fmt.Sprint(i), "nomor_seri": fmt.Sprint(i)})
	}
	raw(batch, "propinsi", "1", 1, map[string]string{"id": "1", "propinsi": "ACEH"})
	raw(batch, "kota", "2", 1, map[string]string{"id": "2", "kota": "Kota sumber"})
	requests := []string{}
	for i := 1; i <= 34; i++ {
		id, key := newID(), fmt.Sprint(i)
		if i == 32 {
			key = previewWideKey
		}
		requests = append(requests, id)
		flag, place := "0", "LAB SNSU"
		if i <= 10 {
			flag, place = "1", "INSITU"
		}
		registration := raw(batch, "kalibrasi", key, i, map[string]string{"id": key, "is_internal": flag, "tempat_kalibrasi": place})
		exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,jenis_layanan,tabel_sumber,laboratorium_id,bidang_sumber,nama_pemilik,alamat_pemilik,batch_impor_id)
		 SELECT $1::uuid,'SPARTA',$2,'kalibrasi','kalibrasi',id,'massa','Nama historis','Alamat historis',$3::uuid FROM laboratorium WHERE kode='SNSU-MASSA'`, id, "customer:"+key, legacy)
		exec(`INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id) VALUES($1::uuid,'kalibrasi',$2,$3,$4::uuid)`, publication, key, registration, id)
		if i <= 32 || i == 34 {
			owner, address := fmt.Sprintf("Nama order %d", i), fmt.Sprintf("Alamat Jakarta %d", i)
			if i == 34 {
				owner, address = "", ""
			}
			raw(batch, "kalibrasi_alat", key, i, map[string]string{"kalibrasi_id": key, "master_pemilik_alat_id": fmt.Sprint((i-1)%19 + 1), "master_data_alat_id": fmt.Sprint((i-1)%26 + 1), "nama_pemilik_alat": owner, "alamat_pemilik_alat": address, "propinsi_id": "1", "kota_id": "2"})
		}
	}
	before, err := protectedDigests(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	project := func() {
		t.Helper()
		var count int
		if err := db.QueryRow(ctx, `SELECT sparta_project_customers($1::uuid)`, publication).Scan(&count); err != nil || count != 34 {
			t.Fatal("customer projection", count, err)
		}
	}
	project()
	project()
	var linked, complete, onsite, blank, retained int
	if err := db.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE b.equipment_row_id IS NOT NULL AND p.nama_pemilik LIKE 'Nama order %' AND p.alamat_pemilik LIKE 'Alamat Jakarta %'),count(*) FILTER(WHERE p.insitu),count(*) FILTER(WHERE p.id=$2::uuid AND p.nama_pemilik IS NULL AND p.alamat_pemilik IS NULL),count(*) FILTER(WHERE p.id=$3::uuid AND p.nama_pemilik='Nama historis' AND p.alamat_pemilik='Alamat historis') FROM sparta_pelanggan_order b JOIN permohonan_layanan p ON p.id=b.permohonan_id WHERE b.publication_id=$1::uuid`, publication, requests[33], requests[32]).Scan(&linked, &complete, &onsite, &blank, &retained); err != nil || linked != 34 || complete != 32 || onsite != 10 || blank != 1 || retained != 1 {
		t.Fatal("32 owners, missing row, explicit blanks or onsite flag differ", linked, complete, onsite, blank, retained, err)
	}
	var unchanged bool
	if err := db.QueryRow(ctx, `SELECT data_mentah='{"id":"1"}'::jsonb AND batch_impor_id=$2::uuid FROM baris_impor WHERE id=$1`, oldRow, legacy).Scan(&unchanged); err != nil || !unchanged {
		t.Fatal("old raw evidence changed", err)
	}
	after, err := protectedDigests(ctx, db)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("customer projection changed protected facts/access", err)
	}
	exec(`INSERT INTO sparta_aktif(publication_id,revision) VALUES($1::uuid,1)`, publication)
	var master, owner, province, relation string
	if err := db.QueryRow(ctx, `SELECT nama_pemilik,nama_master_pemilik,provinsi_sumber,relasi_pelanggan_terpadu FROM sparta_pelanggan_aktif WHERE id=$1::uuid`, requests[0]).Scan(&owner, &master, &province, &relation); err != nil || owner != "Nama order 1" || master != "Nama master berbeda" || province != "ACEH" || relation != "I" {
		t.Fatal("read model replaced order evidence with master values", err)
	}
	// Rollback snapshots restore the common request; the evidence-origin link
	// selects the target's immutable customer bindings without copying raw rows.
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = snapshotProjection(ctx, tx, publication); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE permohonan_layanan SET nama_pemilik='Temporary later value' WHERE id=$1::uuid`, requests[0])
	tx, err = db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = restoreProjection(ctx, tx, publication); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	restored := newID()
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,action,revision,request_id,reason,adapter_version,manifest,evidence_origin_id)
	 VALUES($1::uuid,$2::uuid,$3::uuid,'ROLLBACK',2,$4::uuid,'Customer CI restore','ci','{}',$5::uuid)`, restored, legacy, batch, newID(), publication)
	exec(`UPDATE sparta_aktif SET publication_id=$1::uuid,revision=2`, restored)
	if err := db.QueryRow(ctx, `SELECT nama_pemilik,nama_master_pemilik FROM sparta_pelanggan_aktif WHERE id=$1::uuid`, requests[0]).Scan(&owner, &master); err != nil || owner != "Nama order 1" || master != "Nama master berbeda" {
		t.Fatal("rollback lost owner/evidence", err)
	}
}
