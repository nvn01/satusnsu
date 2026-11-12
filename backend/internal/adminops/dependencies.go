package adminops

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Local cases and Sistu keep their recorded ownership. A source/mapping change
// cannot silently move the registrations on which that ownership was based.
func candidateOwnershipConflicts(ctx context.Context, tx pgx.Tx, id string) (int, error) {
	var count int
	e := tx.QueryRow(ctx, `WITH registration AS(
 SELECT source_key,payload,admin_sparta_lab(payload->>'attr_tipe_lab',(SELECT mapping_revision FROM sparta_calon WHERE id=$1::uuid)) lab FROM sparta_baris_calon WHERE candidate_id=$1::uuid AND source_table='tb_pendaftarankalibrasi'
 ), conflicts AS(
 SELECT 'case:'||s.id_umpanbalik k FROM sumber_tindak_lanjut_masukan s JOIN tindak_lanjut_masukan f ON f.id=s.tindak_lanjut_id JOIN baris_impor old ON old.id=s.baris_impor_awal_id JOIN LATERAL regexp_match(old.data_mentah->>'attr_noorder','^\s*([0-9]+)\s+([EI]-[0-9]{2}-[0-9]{2}-[0-9]+)\s*$') pair ON true
 LEFT JOIN registration r ON btrim(r.payload->>'attr_urut')=pair[1] AND btrim(r.payload->>'attr_noorder')=pair[2]
 WHERE r.lab IS DISTINCT FROM f.laboratorium_id OR lower(btrim(COALESCE(r.payload->>'attr_hapus','')) ) NOT IN('','null')
 UNION ALL
 SELECT 'request:'||p.id::text FROM permohonan_layanan p LEFT JOIN registration r ON r.source_key::text=p.id_sumber
 WHERE p.sumber='SPARTA' AND p.tabel_sumber='tb_pendaftarankalibrasi' AND EXISTS(SELECT 1 FROM order_pekerjaan_sistu o WHERE o.permohonan_id=p.id) AND (r.source_key IS NULL OR r.lab IS DISTINCT FROM p.laboratorium_id OR lower(btrim(COALESCE(r.payload->>'attr_hapus',''))) NOT IN('','null'))
 ) SELECT count(DISTINCT k) FROM conflicts`, id).Scan(&count)
	return count, e
}

func combinedCertificateConflicts(ctx context.Context, tx pgx.Tx, candidate string) (int, error) {
	var conflicts int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM fakta_sertifikat f
 JOIN permohonan_layanan p ON p.id=f.permohonan_id
 JOIN sparta_calon c ON c.id=$1::uuid
 LEFT JOIN sparta_baris_calon r ON r.candidate_id=c.id AND r.source_table='tb_pendaftarankalibrasi' AND r.source_key::text=p.id_sumber
 WHERE p.sumber='SPARTA' AND p.tabel_sumber='tb_pendaftarankalibrasi' AND p.ada_di_snapshot AND
 (r.source_key IS NULL OR admin_sparta_lab(r.payload->>'attr_tipe_lab',c.mapping_revision) IS DISTINCT FROM p.laboratorium_id
 OR (NOT p.dihapus_di_sumber AND lower(btrim(COALESCE(r.payload->>'attr_hapus',''))) NOT IN('','null')))`, candidate).Scan(&conflicts)
	return conflicts, err
}

func rollbackFeedbackConflicts(ctx context.Context, tx pgx.Tx, target string) (int, error) {
	var count int
	e := tx.QueryRow(ctx, `SELECT count(*) FROM sumber_tindak_lanjut_masukan s JOIN tindak_lanjut_masukan f ON f.id=s.tindak_lanjut_id JOIN baris_impor old ON old.id=s.baris_impor_awal_id JOIN sparta_publikasi p ON p.id=$1::uuid
 WHERE NOT EXISTS(SELECT 1 FROM baris_impor r WHERE r.batch_impor_id=p.batch_id AND r.lembar_sumber='tb_umpanbalik' AND r.data_mentah->>'id_umpanbalik'=s.id_umpanbalik AND r.data_mentah=old.data_mentah)
 OR NOT EXISTS(SELECT 1 FROM sparta_versi_proyeksi v JOIN LATERAL regexp_match(old.data_mentah->>'attr_noorder','^\s*([0-9]+)\s+([EI]-[0-9]{2}-[0-9]{2}-[0-9]+)\s*$') pair ON true WHERE v.publication_id=p.id AND v.entity='permohonan_layanan' AND v.payload->>'nomor_registrasi'=pair[1] AND v.payload->>'nomor_pesanan'=pair[2] AND v.payload->>'laboratorium_id'=f.laboratorium_id::text AND NOT COALESCE((v.payload->>'dihapus_di_sumber')::boolean,false) AND COALESCE((v.payload->>'ada_di_snapshot')::boolean,true))`, target).Scan(&count)
	return count, e
}
