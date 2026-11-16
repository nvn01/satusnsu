package adminops

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

func validation(ctx context.Context, tx pgx.Tx, id, rule, severity, table, message string, count int, keys []int) error {
	if count == 0 {
		return nil
	}
	if keys == nil {
		keys = []int{}
	}
	sample, e := json.Marshal(keys)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO sparta_hasil_validasi(candidate_id,rule,severity,source_table,affected,sample_keys,message) VALUES($1::uuid,$2,$3,NULLIF($4,''),$5,$6::jsonb,$7)`, id, rule, severity, table, count, sample, message)
	return e
}

const v1CommunicationTable = "tb_pendaftarankalibrasi_komunikasi"

func (h *Handler) compareCandidate(ctx context.Context, tx pgx.Tx, id string, report extractionReport) (map[string]any, error) {
	contracts, e := sourceCatalog()
	if report.Version == combinedSourceVersion {
		contracts, e = expandedV1Catalog(len(report.Tables))
	}
	if e != nil {
		return nil, e
	}
	diffs := []DatasetDiff{}
	for _, contract := range contracts {
		if contract.Decision != "included" {
			continue
		}
		d := DatasetDiff{Table: contract.Table, IdentityKind: contract.IdentityKind}
		e = tx.QueryRow(ctx, `WITH old AS(SELECT r.nomor_baris_sumber k,r.data_mentah d FROM baris_impor r JOIN sparta_calon c ON c.baseline_batch_id=r.batch_impor_id WHERE c.id=$1::uuid AND r.lembar_sumber=$2), fresh AS(SELECT source_key k,payload d FROM sparta_baris_calon WHERE candidate_id=$1::uuid AND source_table=$2)
 SELECT count(old.k)::int,count(fresh.k)::int,count(*) FILTER(WHERE old.k IS NULL)::int,count(*) FILTER(WHERE old.k IS NOT NULL AND fresh.k IS NOT NULL AND old.d IS DISTINCT FROM fresh.d)::int,count(*) FILTER(WHERE old.k IS NOT NULL AND fresh.k IS NOT NULL AND old.d=fresh.d)::int,count(*) FILTER(WHERE fresh.k IS NULL)::int,count(*) FILTER(WHERE NULLIF(btrim(fresh.d->>'attr_hapus'),'') IS NOT NULL AND upper(btrim(fresh.d->>'attr_hapus'))<>'NULL')::int FROM old FULL JOIN fresh USING(k)`, id, contract.Table).Scan(&d.Before, &d.After, &d.Added, &d.Changed, &d.Unchanged, &d.Missing, &d.Deleted)
		if e != nil {
			return nil, e
		}
		diffs = append(diffs, d)
		if d.Missing > 0 && contract.IdentityKind != "snapshot_ordinal" {
			rule, severity, message := "SOURCE_ROWS_MISSING", "BLOCK", "Baris lama tidak ditemukan dalam file. Tidak dihapus otomatis; gunakan backup lengkap atau alur pemulihan."
			if report.Version == combinedSourceVersion && contract.Table == v1CommunicationTable {
				rule, severity, message = "COMMUNICATION_HISTORY_RETAINED", "WARNING", "Baris komunikasi lama disimpan pada batch asal. Angka backup baru mengikuti isi file sumber."
			}
			if e = validation(ctx, tx, id, rule, severity, contract.Table, message, d.Missing, nil); e != nil {
				return nil, e
			}
		}
		if contract.IdentityKind == "snapshot_ordinal" && (d.Changed > 0 || d.Added > 0 || d.Missing > 0) {
			if e = validation(ctx, tx, id, "ORDINAL_SNAPSHOT", "INFO", contract.Table, "Ordinal hanya identitas bukti snapshot; bukan identitas entitas lintas backup.", d.After, nil); e != nil {
				return nil, e
			}
		}
	}
	// Reference lookup is fixed and versioned. Unknown aliases do not become new
	// laboratories or access grants; they require a catalog mapping and re-preview.
	var unknown int
	e = tx.QueryRow(ctx, `SELECT count(*) FROM sparta_baris_calon r WHERE candidate_id=$1::uuid AND source_table='tb_pendaftarankalibrasi' AND NULLIF(btrim(payload->>'attr_tipe_lab'),'') IS NOT NULL AND lower(btrim(payload->>'attr_tipe_lab'))<>'null' AND admin_sparta_lab(payload->>'attr_tipe_lab',(SELECT mapping_revision FROM sparta_calon WHERE id=$1::uuid)) IS NULL`, id).Scan(&unknown)
	if e != nil {
		return nil, e
	}
	if e = validation(ctx, tx, id, "UNKNOWN_LAB_ALIAS", "BLOCK", "tb_pendaftarankalibrasi", "Kode lab belum ada dalam katalog. Pilih mapping lab yang diperbolehkan lalu buat pratinjau ulang.", unknown, nil); e != nil {
		return nil, e
	}
	var changedFeedback int
	e = tx.QueryRow(ctx, `SELECT count(*) FROM sumber_tindak_lanjut_masukan s JOIN baris_impor old ON old.id=s.baris_impor_awal_id LEFT JOIN sparta_baris_calon fresh ON fresh.candidate_id=$1::uuid AND fresh.source_table='tb_umpanbalik' AND fresh.payload->>'id_umpanbalik'=s.id_umpanbalik WHERE fresh.source_key IS NULL OR fresh.payload IS DISTINCT FROM old.data_mentah`, id).Scan(&changedFeedback)
	if e != nil {
		return nil, e
	}
	if e = validation(ctx, tx, id, "FOLLOWUP_SOURCE_CONFLICT", "BLOCK", "tb_umpanbalik", "Sumber masukan yang sudah ditangani berubah atau hilang. Pemilik, pengelompokan dan riwayat kasus tidak dipindahkan otomatis.", changedFeedback, nil); e != nil {
		return nil, e
	}
	// A stored case is also sensitive to changes in the registration/order pair.
	var changedPairs int
	e = tx.QueryRow(ctx, `SELECT count(DISTINCT s.id_umpanbalik) FROM sumber_tindak_lanjut_masukan s JOIN baris_impor old ON old.id=s.baris_impor_awal_id JOIN LATERAL regexp_match(old.data_mentah->>'attr_noorder','^\s*([0-9]+)\s+([EI]-[0-9]{2}-[0-9]{2}-[0-9]+)\s*$') pair ON true WHERE (SELECT count(*) FROM sparta_baris_calon r WHERE r.candidate_id=$1::uuid AND r.source_table='tb_pendaftarankalibrasi' AND btrim(r.payload->>'attr_urut')=pair[1] AND btrim(r.payload->>'attr_noorder')=pair[2])<>1`, id).Scan(&changedPairs)
	if e != nil {
		return nil, e
	}
	if e = validation(ctx, tx, id, "FOLLOWUP_REGISTRATION_CONFLICT", "BLOCK", "tb_pendaftarankalibrasi", "Pasangan registrasi/order untuk masukan tersimpan tidak lagi cocok secara unik; penerapan ditahan.", changedPairs, nil); e != nil {
		return nil, e
	}
	var extraCertificates int
	ownership, e := candidateOwnershipConflicts(ctx, tx, id)
	if e != nil {
		return nil, e
	}
	if e = validation(ctx, tx, id, "LOCAL_OWNERSHIP_CONFLICT", "BLOCK", "tb_pendaftarankalibrasi", "Lab atau ketersediaan order yang dipakai catatan lokal berubah. Kepemilikan dan riwayat tidak dipindahkan otomatis.", ownership, nil); e != nil {
		return nil, e
	}
	if report.Version == combinedSourceVersion {
		conflicts, err := combinedCertificateConflicts(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		if e = validation(ctx, tx, id, "WORKBOOK_ORDER_CONFLICT", "BLOCK", v1RequestTable, "Periksa perubahan lab atau ketersediaan order yang terhubung ke fakta sertifikat workbook.", conflicts, nil); e != nil {
			return nil, e
		}
	}
	e = tx.QueryRow(ctx, `SELECT count(DISTINCT NULLIF(btrim(payload->>'attr_nosertifikat'),'')) FROM sparta_baris_calon c WHERE candidate_id=$1::uuid AND source_table='tb_pendaftarankalibrasi' AND NOT EXISTS(SELECT 1 FROM fakta_sertifikat f WHERE f.nomor_sertifikat=btrim(c.payload->>'attr_nosertifikat'))`, id).Scan(&extraCertificates)
	if e != nil {
		return nil, e
	}
	if e = validation(ctx, tx, id, "CERTIFICATE_SCOPE_PRESERVED", "INFO", "tb_pendaftarankalibrasi", "Nomor sumber di luar populasi workbook tetap menjadi data registrasi. Tidak otomatis ditambahkan sebagai fakta sertifikat terbit.", extraCertificates, nil); e != nil {
		return nil, e
	}
	if e = validation(ctx, tx, id, "SOURCE_CUTOFF_UNKNOWN", "WARNING", "", "Tanggal unggah/nama file tidak membuktikan cutoff bisnis. Tanggal yang dinyatakan operator disimpan terpisah pada receipt penerapan.", 1, nil); e != nil {
		return nil, e
	}
	return map[string]any{"datasets": diffs, "includedRows": report.IncludedRows, "sourceRows": report.Rows, "protected": []string{"akun dan akses", "CMC", "Sistu dan bukti", "tindak lanjut layanan", "kerja sama", "fakta sertifikat workbook", "anggaran dan RO", "sumber non-SPARTA"}, "affectedPages": []string{"permohonan dan operasional layanan", "target selesai dan penugasan", "billing sumber", "survei dan pelanggan", "rincian serta ekspor berbasis SPARTA"}}, nil
}

// Only fixed, non-personal fields may cross the wire in before/after examples.
// The source payload itself is never downloadable through this endpoint.
var previewFields = map[string]bool{"attr_status": true, "attr_hapus": true, "attr_kode_lab": true, "attr_tipe_lab": true, "attr_tanggal_daftar": true, "attr_pengesahan": true, "attr_target": true, "attr_target_old": true, "attr_mulai_pengukuran": true, "attr_selesai_pengukuran": true, "attr_verifikasi": true, "attr_tahun": true}

func (h *Handler) candidateDiff(w http.ResponseWriter, r *http.Request, _ Actor) {
	id := r.PathValue("candidate")
	if !validID(id) {
		fail(w, 404, "PREVIEW_NOT_FOUND", "Pratinjau tidak ditemukan")
		return
	}
	table := r.URL.Query().Get("table")
	var adapter string
	if e := h.db.QueryRow(r.Context(), `SELECT adapter_version FROM sparta_calon WHERE id=$1::uuid`, id).Scan(&adapter); e != nil {
		fail(w, 404, "PREVIEW_NOT_FOUND", "Pratinjau tidak ditemukan")
		return
	}
	catalog, e := expandedV1Catalog(96)
	known := false
	for _, c := range catalog {
		if c.Table == table && c.Decision == "included" {
			known = true
		}
	}
	if adapter == v2UpdateVersion {
		_, known = v2PublicationTables()[table]
	}
	if e != nil || !known {
		fail(w, 400, "INVALID_DATASET", "Pilih dataset dari hasil pratinjau")
		return
	}
	p, n := pagination(r)
	type fieldChange struct {
		Field    string `json:"field"`
		Before   any    `json:"before"`
		After    any    `json:"after"`
		Redacted bool   `json:"redacted"`
	}
	type rowChange struct {
		Key    any           `json:"key"`
		Kind   string        `json:"kind"`
		Fields []fieldChange `json:"fields"`
	}
	items := []rowChange{}
	var rows pgx.Rows
	if adapter == v2UpdateVersion {
		rows, e = h.db.Query(r.Context(), `WITH candidate AS(SELECT id,baseline_revision FROM sparta_calon WHERE id=$1::uuid AND adapter_version=$5),
 old AS(SELECT r.id_sumber_teks k,r.data_mentah d FROM candidate c JOIN sparta_publikasi p ON p.revision=c.baseline_revision
 JOIN baris_impor r ON r.batch_impor_id=p.v2_batch_id AND r.lembar_sumber=$2),
 fresh AS(SELECT payload->'data'->>$6 k,payload->'data' d FROM sparta_baris_calon r JOIN candidate c ON c.id=r.candidate_id WHERE source_table=$7)
 SELECT COALESCE(old.k,fresh.k),CASE WHEN old.k IS NULL THEN 'added' WHEN fresh.k IS NULL THEN 'missing' ELSE 'changed' END,
 COALESCE(old.d,'{}'),COALESCE(fresh.d,'{}') FROM old FULL JOIN fresh USING(k) WHERE old.d IS DISTINCT FROM fresh.d
 ORDER BY length(COALESCE(old.k,fresh.k)),COALESCE(old.k,fresh.k) LIMIT $3 OFFSET $4`, id, table, n, (p-1)*n, v2UpdateVersion, v2PublicationTables()[table].key, v2StagePrefix+table)
	} else {
		rows, e = h.db.Query(r.Context(), `WITH candidate AS(SELECT id,baseline_batch_id FROM sparta_calon WHERE id=$1::uuid AND (v1_upload_id IS NULL OR adapter_version=$5)), old AS(SELECT r.nomor_baris_sumber k,r.data_mentah d FROM baris_impor r JOIN candidate c ON c.baseline_batch_id=r.batch_impor_id WHERE r.lembar_sumber=$2), fresh AS(SELECT source_key k,payload d FROM sparta_baris_calon r JOIN candidate c ON c.id=r.candidate_id WHERE source_table=$2) SELECT COALESCE(old.k,fresh.k),CASE WHEN old.k IS NULL THEN 'added' WHEN fresh.k IS NULL THEN 'missing' ELSE 'changed' END,COALESCE(old.d,'{}'),COALESCE(fresh.d,'{}') FROM old FULL JOIN fresh USING(k) WHERE old.d IS DISTINCT FROM fresh.d ORDER BY COALESCE(old.k,fresh.k) LIMIT $3 OFFSET $4`, id, table, n, (p-1)*n, combinedSourceVersion)
	}
	if e != nil {
		fail(w, 503, "DIFF_UNAVAILABLE", "Perbandingan belum tersedia")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var v rowChange
		var before, after []byte
		if e = rows.Scan(&v.Key, &v.Kind, &before, &after); e != nil {
			fail(w, 503, "DIFF_UNAVAILABLE", "Perbandingan belum tersedia")
			return
		}
		b, a := map[string]json.RawMessage{}, map[string]json.RawMessage{}
		if json.Unmarshal(before, &b) != nil || json.Unmarshal(after, &a) != nil {
			fail(w, 503, "DIFF_UNAVAILABLE", "Perbandingan belum tersedia")
			return
		}
		keys := map[string]bool{}
		for k := range b {
			keys[k] = true
		}
		for k := range a {
			keys[k] = true
		}
		v.Fields = []fieldChange{}
		for k := range keys {
			if string(b[k]) == string(a[k]) {
				continue
			}
			visible := previewFields[k]
			if adapter == v2UpdateVersion {
				visible = k == "target" || k == "realisasi" || k == "status" || k == "status_tracking_id" || k == "tgl_lama" || k == "tgl_baru" || k == "tgl_perubahan" || k == "status_persetujuan" || k == "diproses_pada" || strings.HasPrefix(k, "tgl_")
			}
			f := fieldChange{Field: k, Redacted: !visible}
			if !f.Redacted {
				_ = json.Unmarshal(b[k], &f.Before)
				_ = json.Unmarshal(a[k], &f.After)
			}
			v.Fields = append(v.Fields, f)
		}
		items = append(items, v)
	}
	if rows.Err() != nil {
		fail(w, 503, "DIFF_UNAVAILABLE", "Perbandingan belum tersedia")
		return
	}
	for i := range items {
		sort.Slice(items[i].Fields, func(a, b int) bool { return items[i].Fields[a].Field < items[i].Fields[b].Field })
	}
	respond(w, 200, map[string]any{"items": items, "page": p, "pageSize": n, "table": table, "redaction": "Nilai pribadi dan teks bebas disembunyikan; identitas sumber tetap dapat ditelusuri."})
}

func trimReason(v string) string { return strings.TrimSpace(v) }
