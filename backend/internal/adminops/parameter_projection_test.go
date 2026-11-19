package adminops

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestParameterSourcePreservesWideIdentityLiteralZerosAndContractVersion(t *testing.T) {
	contracts, err := selectedV2Catalog(v2PublicationTables())
	if err != nil {
		t.Fatal(err)
	}
	fixture := reconciliationFixture(contracts, map[string][]map[string]string{
		"kalibrasi_parameter": {{"id": previewWideKey, "kalibrasi_id": previewWideKey, "tarif_v4_id": "489", "qty": "0", "harga": "0", "total": "NULL", "satuan": "'per arah'"}},
		"alat":                {{"id": "22", "nama": "'Torque Transducer'", "jenis_layanan_id": "4"}},
	})
	var parameter sourceValues
	_, err = extractWithCatalog(t.Context(), strings.NewReader(fixture), combinedSourceVersion, contracts, func(row extractedRow) error {
		if row.Table == "kalibrasi_parameter" {
			return json.Unmarshal(row.Data, &parameter)
		}
		return nil
	}, nil)
	if err != nil || parameter.key("id") != previewWideKey || parameter.text("qty") != "0" || parameter.text("harga") != "0" || parameter.text("satuan") != "per arah" || string(parameter["total"]) != "null" {
		t.Fatal("parameter identity, literal zero or NULL changed", err, parameter)
	}
	previous := v2PublicationTables()
	delete(previous, "kalibrasi_parameter")
	old, err := selectedV2Catalog(previous)
	if err != nil || rawSourceProfile(old, true) == rawSourceProfile(contracts, true) {
		t.Fatal("parameter enrichment reused old raw evidence", err)
	}
}

func TestCISpartaParameterProjection(t *testing.T) {
	ctx, db, _ := integrationDB(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	base, batch, pub := newID(), newID(), newID()
	exec(`INSERT INTO batch_impor(id,sistem_sumber,status,profil_ekstraksi) VALUES($1::uuid,'SPARTA','APPLIED','legacy'),($2::uuid,'SPARTA','APPLIED','parameter-fixture')`, base, batch)
	exec(`INSERT INTO sparta_publikasi(id,batch_id,v2_batch_id,action,revision,request_id,reason,adapter_version,manifest) VALUES($1::uuid,$2::uuid,$3::uuid,'BASELINE',1,$4::uuid,'Parameter CI','ci','{}')`, pub, base, batch, newID())
	var catalogue string
	if err := db.QueryRow(ctx, `INSERT INTO katalog_layanan(sumber,id_sumber,tabel_sumber,jenis_layanan,nama,laboratorium_id,batch_impor_id) SELECT 'SPARTA','22','tb_alat_order','kalibrasi','Torque Transducer',id,$1::uuid FROM laboratorium WHERE kode='SNSU-MASSA' RETURNING id::text`, base).Scan(&catalogue); err != nil {
		t.Fatal(err)
	}
	const pressureGas = "Pressure Measuring Device (PMD) \u2013 Gas"
	var pressureCatalogue, resolved string
	if err := db.QueryRow(ctx, `INSERT INTO katalog_layanan(sumber,id_sumber,tabel_sumber,jenis_layanan,nama,laboratorium_id,batch_impor_id) SELECT 'SPARTA','6','tb_alat_order','kalibrasi',$2,id,$1::uuid FROM laboratorium WHERE kode='SNSU-MASSA' RETURNING id::text`, base, pressureGas).Scan(&pressureCatalogue); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT sparta_massa_catalogue('6',$1)::text`, pressureGas).Scan(&resolved); err != nil || resolved != pressureCatalogue {
		t.Fatal("reviewed Unicode catalogue identity did not bind", resolved, err)
	}
	var rejected bool
	if err := db.QueryRow(ctx, `SELECT sparta_massa_catalogue('6',$1) IS NULL`, "Pressure Measuring Device (PMD) \u00e2\u20ac\u201c Gas").Scan(&rejected); err != nil || !rejected {
		t.Fatal("a re-encoded source name reused the reviewed identity", err)
	}
	raw := func(table, key string, ordinal int, fields map[string]any) int64 {
		t.Helper()
		payload, _ := json.Marshal(fields)
		var id int64
		if err := db.QueryRow(ctx, `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,id_sumber_teks,nomor_baris_sumber,data_mentah,status_validasi) VALUES($1::uuid,$2,$3,$4,$5::jsonb,'VALID') RETURNING id`, batch, table, key, ordinal, string(payload)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	raw("alat", "22", 1, map[string]any{"id": "22", "nama": "Torque Transducer"})
	raw("alat", "999", 2, map[string]any{"id": "999", "nama": "Unreviewed new instrument"})
	raw("tarif_v1", "1", 1, map[string]any{"nama": "Massa dan Turunannya"})
	raw("tarif_v2", "2", 1, map[string]any{"nama": "Torsi", "tarif_v1_id": "1"})
	raw("tarif_v3", "3", 1, map[string]any{"nama": "Transduser torsi", "tarif_v2_id": "2"})
	raw("tarif_v4", "489", 1, map[string]any{"nama": "10–2000 Nm", "tarif_v3_id": "3"})
	raw("tarif_v4", "682", 2, map[string]any{"nama": "Other department tariff"})
	raw("alat_tarif_v4", "1", 1, map[string]any{"alat_id": "22", "tarif_v4_id": "489"})
	requests := []string{newID(), newID(), newID()}
	for i, id := range requests {
		key := []string{"1", previewWideKey, "3"}[i]
		instrument := "22"
		if i == 2 {
			instrument = "999"
		}
		row := raw("kalibrasi", key, i+1, map[string]any{"id": key, "alat_id": instrument})
		exec(`INSERT INTO permohonan_layanan(id,sumber,id_sumber,tabel_sumber,jenis_layanan,laboratorium_id,batch_impor_id) SELECT $1::uuid,'SPARTA',$2,'kalibrasi','kalibrasi',id,$3::uuid FROM laboratorium WHERE kode='SNSU-MASSA'`, id, "parameter:"+key, base)
		exec(`INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id) VALUES($1::uuid,'kalibrasi',$2,$3,$4::uuid)`, pub, key, row, id)
	}
	raw("kalibrasi_parameter", previewWideKey, 1, map[string]any{"kalibrasi_id": "1", "tarif_v4_id": "489", "qty": "0", "harga": "0", "total": nil, "satuan": "per arah"})
	raw("kalibrasi_parameter", "2", 2, map[string]any{"kalibrasi_id": previewWideKey, "tarif_v4_id": "682", "qty": "1", "harga": "7", "total": "7"})
	raw("kalibrasi_parameter", "3", 3, map[string]any{"kalibrasi_id": "3", "tarif_v4_id": "489", "qty": "1"})
	before, err := protectedDigests(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	project := func() {
		t.Helper()
		var count int
		if err := db.QueryRow(ctx, `SELECT sparta_project_parameters($1::uuid)`, pub).Scan(&count); err != nil || count != 3 {
			t.Fatal("parameter projection/replay", count, err)
		}
	}
	project()
	project()
	var rows, linked, conflicts, zero, nulls int
	if err := db.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE katalog_layanan_id=$1::uuid),count(*) FILTER(WHERE status_kaitan='TARIFF_CONFLICT'),count(*) FILTER(WHERE jumlah=0 AND harga_rupiah=0),count(*) FILTER(WHERE subtotal_rupiah IS NULL) FROM rincian_layanan WHERE batch_impor_id=$2::uuid`, catalogue, batch).Scan(&rows, &linked, &conflicts, &zero, &nulls); err != nil || rows != 3 || linked != 2 || conflicts != 2 || zero != 1 || nulls != 2 {
		t.Fatal("grain, conflicts, zero or NULL changed", rows, linked, conflicts, zero, nulls, err)
	}
	var unknown bool
	if err := db.QueryRow(ctx, `SELECT katalog_layanan_id IS NULL AND nama_alat='Unreviewed new instrument' FROM permohonan_layanan WHERE id=$1::uuid`, requests[2]).Scan(&unknown); err != nil || !unknown {
		t.Fatal("unreviewed catalogue guessed", err)
	}
	after, err := protectedDigests(ctx, db)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("PIC mappings, access or unrelated facts changed", err)
	}
	// The normal publication snapshot also restores detail presence, values and
	// canonical request links; old raw rows are never changed by restoration.
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = snapshotProjection(ctx, tx, pub); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE rincian_layanan SET subtotal_rupiah=99,ada_di_snapshot=false WHERE batch_impor_id=$1::uuid`, batch)
	tx, err = db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = restoreProjection(ctx, tx, pub); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM rincian_layanan WHERE batch_impor_id=$1::uuid AND ada_di_snapshot AND subtotal_rupiah IS NULL`, batch).Scan(&nulls); err != nil || nulls != 2 {
		t.Fatal("parameter snapshot not restored", nulls, err)
	}
}
