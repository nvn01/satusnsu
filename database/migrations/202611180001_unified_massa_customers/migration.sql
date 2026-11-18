-- Expand the extraction contract without rewriting an earlier file's rows.
-- Existing importers retain the legacy profile through the column default.
BEGIN;
ALTER TABLE batch_impor ADD COLUMN profil_ekstraksi varchar(64) NOT NULL DEFAULT 'legacy';
DROP INDEX import_batches_source_system_file_checksum_key;
CREATE UNIQUE INDEX batch_impor_sumber_checksum_profil_key
 ON batch_impor(sistem_sumber,checksum_berkas,profil_ekstraksi);

CREATE TABLE sparta_pelanggan_order (
 publication_id uuid NOT NULL REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 permohonan_id uuid NOT NULL REFERENCES permohonan_layanan(id) ON DELETE RESTRICT,
 registration_row_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
 equipment_row_id bigint REFERENCES baris_impor(id) ON DELETE RESTRICT,
 owner_row_id bigint REFERENCES baris_impor(id) ON DELETE RESTRICT,
 instrument_row_id bigint REFERENCES baris_impor(id) ON DELETE RESTRICT,
 province_row_id bigint REFERENCES baris_impor(id) ON DELETE RESTRICT,
 city_row_id bigint REFERENCES baris_impor(id) ON DELETE RESTRICT,
 PRIMARY KEY(publication_id,permohonan_id),
 UNIQUE(publication_id,registration_row_id)
);

CREATE FUNCTION sparta_project_customers(publication uuid) RETURNS integer LANGUAGE plpgsql AS $$
DECLARE source_batch uuid; profile text; observed timestamptz; projected integer;
BEGIN
 SELECT p.v2_batch_id,b.profil_ekstraksi,p.created_at INTO source_batch,profile,observed
 FROM sparta_publikasi p JOIN batch_impor b ON b.id=p.v2_batch_id WHERE p.id=publication;
 -- Older publications remain valid and recoverable without invented links.
 IF source_batch IS NULL OR profile='legacy' THEN RETURN 0; END IF;
 IF EXISTS(SELECT 1 FROM baris_impor WHERE batch_impor_id=source_batch
  AND lembar_sumber IN('kalibrasi','kalibrasi_alat','master_pemilik_alat','master_data_alat','propinsi','kota')
  GROUP BY lembar_sumber,id_sumber_teks HAVING id_sumber_teks IS NULL OR count(*)>1) THEN
  RAISE EXCEPTION 'Customer source identities are incomplete or ambiguous';
 END IF;
 INSERT INTO sparta_pelanggan_order(publication_id,permohonan_id,registration_row_id,
  equipment_row_id,owner_row_id,instrument_row_id,province_row_id,city_row_id)
 SELECT publication,b.permohonan_id,r.id,e.id,o.id,i.id,v.id,c.id
 FROM sparta_proyeksi_order b
 JOIN permohonan_layanan p ON p.id=b.permohonan_id AND p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi'
 JOIN laboratorium l ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
 JOIN baris_impor r ON r.id=b.source_row_id AND r.batch_impor_id=source_batch AND r.lembar_sumber='kalibrasi'
 LEFT JOIN baris_impor e ON e.batch_impor_id=source_batch AND e.lembar_sumber='kalibrasi_alat' AND e.id_sumber_teks=b.source_key
 LEFT JOIN baris_impor o ON o.batch_impor_id=source_batch AND o.lembar_sumber='master_pemilik_alat' AND o.id_sumber_teks=e.data_mentah->>'master_pemilik_alat_id'
 LEFT JOIN baris_impor i ON i.batch_impor_id=source_batch AND i.lembar_sumber='master_data_alat' AND i.id_sumber_teks=e.data_mentah->>'master_data_alat_id'
 LEFT JOIN baris_impor v ON v.batch_impor_id=source_batch AND v.lembar_sumber='propinsi' AND v.id_sumber_teks=e.data_mentah->>'propinsi_id'
 LEFT JOIN baris_impor c ON c.batch_impor_id=source_batch AND c.lembar_sumber='kota' AND c.id_sumber_teks=e.data_mentah->>'kota_id'
 WHERE b.publication_id=publication AND b.source_table='kalibrasi'
 ON CONFLICT(publication_id,permohonan_id) DO NOTHING;

 UPDATE permohonan_layanan p SET
  nama_pemilik=CASE WHEN e.id IS NOT NULL THEN NULLIF(btrim(e.data_mentah->>'nama_pemilik_alat'),'') ELSE p.nama_pemilik END,
  alamat_pemilik=CASE WHEN e.id IS NOT NULL THEN NULLIF(btrim(e.data_mentah->>'alamat_pemilik_alat'),'') ELSE p.alamat_pemilik END,
  insitu=CASE r.data_mentah->>'tempat_kalibrasi' WHEN 'INSITU' THEN true WHEN 'LAB SNSU' THEN false ELSE NULL END,
  diperbarui_pada=observed
 FROM sparta_pelanggan_order b JOIN baris_impor r ON r.id=b.registration_row_id
 LEFT JOIN baris_impor e ON e.id=b.equipment_row_id
 WHERE b.publication_id=publication AND p.id=b.permohonan_id
 AND (p.nama_pemilik,p.alamat_pemilik,p.insitu) IS DISTINCT FROM
  (CASE WHEN e.id IS NOT NULL THEN NULLIF(btrim(e.data_mentah->>'nama_pemilik_alat'),'') ELSE p.nama_pemilik END,
   CASE WHEN e.id IS NOT NULL THEN NULLIF(btrim(e.data_mentah->>'alamat_pemilik_alat'),'') ELSE p.alamat_pemilik END,
   CASE r.data_mentah->>'tempat_kalibrasi' WHEN 'INSITU' THEN true WHEN 'LAB SNSU' THEN false ELSE NULL END);
 SELECT count(*) INTO projected FROM sparta_pelanggan_order WHERE publication_id=publication;
 IF projected<>(SELECT count(*) FROM sparta_proyeksi_order WHERE publication_id=publication) THEN
  RAISE EXCEPTION 'Customer projection does not match canonical request bindings';
 END IF;
 RETURN projected;
END $$;

-- This is a read model over the same requests, with immutable source bindings.
-- Restoration selects the target publication's metadata through its origin.
CREATE VIEW sparta_pelanggan_aktif AS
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
 LEFT JOIN (sparta_aktif a JOIN sparta_publikasi publication ON publication.id=a.publication_id
  JOIN sparta_pelanggan_order b ON b.publication_id=COALESCE(publication.evidence_origin_id,publication.id))
 ON b.permohonan_id=p.id
 LEFT JOIN baris_impor r ON r.id=b.registration_row_id
 LEFT JOIN baris_impor e ON e.id=b.equipment_row_id
 LEFT JOIN baris_impor o ON o.id=b.owner_row_id
 LEFT JOIN baris_impor v ON v.id=b.province_row_id
 LEFT JOIN baris_impor c ON c.id=b.city_row_id
 LEFT JOIN fakta_sertifikat f ON f.permohonan_id=p.id AND f.nomor_sertifikat=btrim(p.nomor_sertifikat_sumber)
  AND f.bidang_pengukuran='massa' AND (f.kode_direktorat IS NULL OR f.kode_direktorat='SNSU_MRB');
COMMIT;
