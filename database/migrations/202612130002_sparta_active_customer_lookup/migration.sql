-- sparta_aktif is a singleton. Resolve its evidence publication once so the
-- planner can use the unique (publication_id, permohonan_id) customer key.
-- A missing publication must leave the canonical request in the result.
CREATE OR REPLACE VIEW sparta_pelanggan_aktif AS
 SELECT p.*, b.registration_row_id AS pelanggan_registration_row_id,
 b.equipment_row_id AS pelanggan_equipment_row_id,b.owner_row_id AS pelanggan_owner_row_id,
 b.instrument_row_id AS pelanggan_instrument_row_id,b.province_row_id AS pelanggan_province_row_id,
 b.city_row_id AS pelanggan_city_row_id,
 e.data_mentah->>'master_pemilik_alat_id' AS pemilik_master_sumber,
 e.data_mentah->>'master_data_alat_id' AS alat_master_sumber,
 e.data_mentah->>'jenis_instansi_pemilik' AS jenis_instansi_order,
 o.data_mentah->>'nama_pemilik_alat' AS nama_master_pemilik,
 o.data_mentah->>'alamat_pemilik_alat' AS alamat_master_pemilik,
 v.data_mentah->>'propinsi' AS provinsi_sumber,c.data_mentah->>'kota' AS kota_sumber,
 r.data_mentah->>'is_internal' AS penanda_internal_sumber,
 COALESCE(NULLIF(btrim(f.kode_relasi_pelanggan),''),CASE r.data_mentah->>'is_internal' WHEN '0' THEN 'E' WHEN '1' THEN 'I' END) AS relasi_pelanggan_terpadu,
 CASE WHEN NULLIF(btrim(f.kode_relasi_pelanggan),'') IS NOT NULL THEN 'Kode sertifikat'
  WHEN r.data_mentah->>'is_internal' IN('0','1') THEN 'Penanda internal pendaftaran' ELSE 'Belum tercatat' END AS asal_klasifikasi_pelanggan,
 f.kode_kategori_pemilik AS kategori_instansi_sertifikat,
 f.singkatan_instansi_pemerintah AS instansi_sertifikat,
 f.harga_tagihan_rupiah AS tagihan_sertifikat,
 f.baris_impor_id AS sertifikat_baris_sumber
 FROM sparta_permohonan_aktif p
 LEFT JOIN sparta_pelanggan_order b ON b.permohonan_id=p.id AND b.publication_id=(
   SELECT COALESCE(publication.evidence_origin_id,publication.id)
   FROM sparta_aktif a JOIN sparta_publikasi publication ON publication.id=a.publication_id
   WHERE a.singleton
 )
 LEFT JOIN baris_impor r ON r.id=b.registration_row_id
 LEFT JOIN baris_impor e ON e.id=b.equipment_row_id
 LEFT JOIN baris_impor o ON o.id=b.owner_row_id
 LEFT JOIN baris_impor v ON v.id=b.province_row_id
 LEFT JOIN baris_impor c ON c.id=b.city_row_id
 LEFT JOIN fakta_sertifikat f ON f.permohonan_id=p.id AND f.nomor_sertifikat=btrim(p.nomor_sertifikat_sumber)
  AND f.bidang_pengukuran='massa' AND (f.kode_direktorat IS NULL OR f.kode_direktorat='SNSU_MRB');
