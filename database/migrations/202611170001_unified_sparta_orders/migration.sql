-- Business requests have one identity; source layout is internal provenance.
BEGIN;
ALTER TABLE permohonan_layanan
 ADD COLUMN kode_status_sumber varchar(32),
 ADD COLUMN tanggal_konfirmasi_pendaftaran date,
 ADD COLUMN tanggal_penyeliaan date,
 ADD COLUMN tanggal_draft_sertifikat date,
 ADD COLUMN tanggal_persetujuan date,
 ADD COLUMN tanggal_serah_alat date;

-- PostgreSQL expands SELECT * when a view is defined. Refresh its projection
-- explicitly so readers see the newly added common workflow columns too.
CREATE OR REPLACE VIEW sparta_permohonan_aktif AS
 SELECT * FROM permohonan_layanan WHERE sumber<>'SPARTA' OR ada_di_snapshot;

-- Separate projection bindings from the immutable reconciliation verdict. A
-- V2_ONLY verdict remains truthful even after that order gets a business UUID.
CREATE TABLE sparta_proyeksi_order (
 publication_id uuid NOT NULL REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 source_table varchar(96) NOT NULL,
 source_key varchar(32) NOT NULL,
 source_row_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
 permohonan_id uuid NOT NULL REFERENCES permohonan_layanan(id) ON DELETE RESTRICT,
 PRIMARY KEY(publication_id,source_table,source_key),
 UNIQUE(publication_id,permohonan_id),
 UNIQUE(publication_id,source_row_id)
);
CREATE INDEX sparta_order_projection_identity_idx ON sparta_proyeksi_order(source_table,source_key);

CREATE FUNCTION sparta_order_day(value text) RETURNS date LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF value !~ '^(19|20)[0-9]{2}-[0-9]{2}-[0-9]{2}($|[ T])' THEN RETURN NULL; END IF;
 RETURN left(value,10)::date;
EXCEPTION WHEN others THEN RETURN NULL;
END $$;

CREATE FUNCTION sparta_project_massa(publication uuid) RETURNS integer LANGUAGE plpgsql AS $$
DECLARE source_batch uuid; observed timestamptz; projected integer;
BEGIN
 SELECT v2_batch_id,created_at INTO source_batch,observed FROM sparta_publikasi WHERE id=publication;
 IF source_batch IS NULL THEN RETURN 0; END IF;
 IF EXISTS(SELECT 1 FROM sparta_identitas_versi i JOIN laboratorium l ON l.id=i.laboratorium_id
  WHERE i.publication_id=publication AND i.schema_version='V2' AND l.slug='lab-massa' AND i.resolution='REVIEW') THEN
  RAISE EXCEPTION 'Unresolved Massa identities require review before publication';
 END IF;
 CREATE TEMP TABLE unified_massa_orders ON COMMIT DROP AS
 SELECT i.source_table,i.source_key,i.source_row_id,i.laboratorium_id,i.permohonan_id AS reviewed_id,
  COALESCE(i.permohonan_id,prior.request_id,md5('SPARTA:kalibrasi:'||i.source_key)::uuid) AS request_id,
  r.data_mentah AS registration,process.data_mentah AS process,
  certificate.data_mentah AS certificate,
  COALESCE(NULLIF(btrim(status.data_mentah->>'status_kalab'),''),NULLIF(btrim(status.data_mentah->>'status_upk'),'')) AS status
 FROM sparta_identitas_versi i
 JOIN laboratorium l ON l.id=i.laboratorium_id AND l.slug='lab-massa' AND l.kode_direktorat='SNSU_MRB'
 JOIN baris_impor r ON r.id=i.source_row_id AND r.batch_impor_id=source_batch
 LEFT JOIN LATERAL (
  SELECT min(binding.permohonan_id::text)::uuid AS request_id
  FROM sparta_proyeksi_order binding WHERE binding.source_table=i.source_table AND binding.source_key=i.source_key
 ) prior ON true
 LEFT JOIN baris_impor process ON process.batch_impor_id=source_batch AND process.lembar_sumber='kalibrasi_pelaksanaan' AND process.id_sumber_teks=i.source_key
 LEFT JOIN baris_impor certificate ON certificate.batch_impor_id=source_batch AND certificate.lembar_sumber='kalibrasi_sertifikat' AND certificate.id_sumber_teks=i.source_key
 LEFT JOIN baris_impor status ON status.batch_impor_id=source_batch AND status.lembar_sumber='status_tracking' AND status.id_sumber_teks=r.data_mentah->>'status_tracking_id'
 WHERE i.publication_id=publication AND i.schema_version='V2' AND i.resolution IN('LINKED','V2_ONLY');

 -- Never turn a new matching ambiguity into a second request or move a UUID to
 -- another laboratory. Existing local records keep their canonical ownership.
 IF EXISTS(SELECT 1 FROM unified_massa_orders u JOIN sparta_proyeksi_order b USING(source_table,source_key) WHERE b.permohonan_id<>u.request_id)
 OR EXISTS(SELECT request_id FROM unified_massa_orders GROUP BY request_id HAVING count(*)>1)
 OR EXISTS(SELECT 1 FROM unified_massa_orders u JOIN permohonan_layanan p ON p.id=u.request_id
  WHERE p.sumber<>'SPARTA' OR p.jenis_layanan<>'kalibrasi' OR p.laboratorium_id IS DISTINCT FROM u.laboratorium_id) THEN
  RAISE EXCEPTION 'Unified SPARTA identity/ownership conflict';
 END IF;

 INSERT INTO permohonan_layanan (
  id,sumber,id_sumber,jenis_layanan,tabel_sumber,laboratorium_id,bidang_sumber,
  nomor_pesanan,nomor_sertifikat_sumber,kode_status_sumber,status_sumber,status_analitik,
  tanggal_daftar,tanggal_konfirmasi_pendaftaran,tanggal_terima_upk,tanggal_terima_lab,
  tanggal_mulai_pengukuran,tanggal_selesai_pengukuran,tanggal_selesai_laporan,
  tanggal_penyeliaan,tanggal_draft_sertifikat,tanggal_verifikasi,tanggal_persetujuan,
  tanggal_pengesahan_sumber,target_selesai,tanggal_keluar_lab,tanggal_serah_alat,
  ada_di_snapshot,batch_impor_id,diperbarui_pada
 )
 SELECT u.request_id,'SPARTA','order:'||u.source_key,'kalibrasi','kalibrasi',u.laboratorium_id,'massa',
  NULLIF(btrim(u.registration->>'no_order'),''),NULLIF(btrim(u.certificate->>'no_sertifikat'),''),
  u.registration->>'status_tracking_id',u.status,
  CASE u.registration->>'status_tracking_id'
   WHEN '1' THEN 'menunggu_konfirmasi'
   WHEN '2' THEN 'dibatalkan' WHEN '4' THEN 'ditolak' WHEN '14' THEN 'dibatalkan'
   WHEN '13' THEN 'bersertifikat' WHEN '15' THEN 'bersertifikat' WHEN '16' THEN 'bersertifikat'
   WHEN '3' THEN 'diproses' WHEN '5' THEN 'diproses' WHEN '6' THEN 'diproses'
   WHEN '7' THEN 'diproses' WHEN '8' THEN 'diproses' WHEN '9' THEN 'diproses'
   WHEN '10' THEN 'diproses' WHEN '11' THEN 'diproses' WHEN '12' THEN 'diproses'
   ELSE 'tidak_diketahui' END,
  sparta_order_day(u.registration->>'tgl_pendaftaran'),sparta_order_day(u.process->>'tgl_konfirmasi_pendaftaran'),
  sparta_order_day(u.process->>'tgl_terima_upk'),sparta_order_day(u.process->>'tgl_terima_lab'),
  sparta_order_day(u.process->>'tgl_ukur_mulai'),sparta_order_day(u.process->>'tgl_ukur_selesai'),
  sparta_order_day(u.process->>'tgl_laporan_selesai'),sparta_order_day(u.process->>'tgl_penyeliaan'),
  sparta_order_day(u.process->>'tgl_draft_sertifikat'),sparta_order_day(u.process->>'tgl_verifikasi'),
  sparta_order_day(u.process->>'tgl_persetujuan'),sparta_order_day(u.process->>'tgl_pengesahan'),
  sparta_order_day(u.process->>'tgl_target_selesai'),sparta_order_day(u.process->>'tgl_keluar_lab'),
  sparta_order_day(u.process->>'tgl_serah_alat'),true,source_batch,observed
 FROM unified_massa_orders u
 ON CONFLICT(id) DO UPDATE SET
  nomor_pesanan=EXCLUDED.nomor_pesanan,nomor_sertifikat_sumber=EXCLUDED.nomor_sertifikat_sumber,
  kode_status_sumber=EXCLUDED.kode_status_sumber,status_sumber=EXCLUDED.status_sumber,status_analitik=EXCLUDED.status_analitik,
  tanggal_daftar=EXCLUDED.tanggal_daftar,tanggal_konfirmasi_pendaftaran=EXCLUDED.tanggal_konfirmasi_pendaftaran,
  tanggal_terima_upk=EXCLUDED.tanggal_terima_upk,tanggal_terima_lab=EXCLUDED.tanggal_terima_lab,
  tanggal_mulai_pengukuran=EXCLUDED.tanggal_mulai_pengukuran,tanggal_selesai_pengukuran=EXCLUDED.tanggal_selesai_pengukuran,
  tanggal_selesai_laporan=EXCLUDED.tanggal_selesai_laporan,tanggal_penyeliaan=EXCLUDED.tanggal_penyeliaan,
  tanggal_draft_sertifikat=EXCLUDED.tanggal_draft_sertifikat,tanggal_verifikasi=EXCLUDED.tanggal_verifikasi,
  tanggal_persetujuan=EXCLUDED.tanggal_persetujuan,tanggal_pengesahan_sumber=EXCLUDED.tanggal_pengesahan_sumber,
  target_selesai=EXCLUDED.target_selesai,tanggal_keluar_lab=EXCLUDED.tanggal_keluar_lab,tanggal_serah_alat=EXCLUDED.tanggal_serah_alat,
  -- The original batch/table/key remain the provenance of the durable UUID.
  -- The publication binding above identifies the latest contributing row.
  ada_di_snapshot=true,diperbarui_pada=EXCLUDED.diperbarui_pada;

 INSERT INTO sparta_proyeksi_order(publication_id,source_table,source_key,source_row_id,permohonan_id)
 SELECT publication,source_table,source_key,source_row_id,request_id FROM unified_massa_orders
 ON CONFLICT(publication_id,source_table,source_key) DO NOTHING;
 SELECT count(*) INTO projected FROM unified_massa_orders;
 DROP TABLE unified_massa_orders;
 RETURN projected;
END $$;

COMMIT;
