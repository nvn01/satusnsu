-- Data-only migration: literal transcription of the user-supplied Bu Dyah table.
-- 2026 was confirmed directly by the user; message date is NOT the data cutoff.
-- No source-to-RO mapping, spending amount, or output count is inferred.
BEGIN;
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
    WHERE b.sistem_sumber='MRB_RO_IMAGE'
      OR (r.data_ternormalisasi->>'kind'='budget-output'
          AND r.data_ternormalisasi->>'directorate'='SNSU_MRB'
          AND r.data_ternormalisasi->>'year'='2026')
  ) THEN
    RAISE EXCEPTION 'An RO snapshot already exists. Reconcile with the user image before inserting.';
  END IF;
END $$;
INSERT INTO batch_impor (id,sistem_sumber,nama_berkas_asli,checksum_berkas,tanggal_data_sumber,status,total_baris,baris_diterima,baris_ditolak,diterapkan_pada)
VALUES ('ea8bf512-1f31-4d28-b7a5-3d8f628e8001','MRB_RO_IMAGE','Serapan dan Output per Rincian Output - gambar Bu Dyah.png','2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a',NULL,'APPLIED',3,3,0,now());
INSERT INTO baris_impor (batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,data_ternormalisasi,status_validasi,jenis_entitas_tujuan)
VALUES
('ea8bf512-1f31-4d28-b7a5-3d8f628e8001','Serapan dan Output per Rincian Output',1,
 $raw${"Rincian Output":"RO 1 – Sistem Pengukuran dan Bahan Acuan SNSU MRB","Pagu (Rp)":"590.438.000","Blokir (Rp)":"162.903.000","Target Output":"3 produk","Serapan":"44,34%","Realisasi Output":"2 produk (67%)"}$raw$::jsonb,
 $normalized${"schemaVersion":1,"kind":"budget-output","directorate":"SNSU_MRB","year":2026,"officialCode":null,"roNumber":1,"label":"Sistem Pengukuran dan Bahan Acuan SNSU MRB","pagu":590438000,"blocked":162903000,"targetCount":3,"outputUnit":"produk","absorptionPercent":44.34,"actualCount":2,"outputPercent":67,"cutoff":null,"absorptionDenominator":null,"yearBasis":"Tahun 2026 dikonfirmasi langsung oleh pengguna; tidak tercetak pada gambar.","sourceKind":"user-supplied-image","sourceLabel":"Tabel dari Bu Dyah melalui Pak Ian, pesan 15 Oktober 2026","forwardedMessageDate":"2026-10-15","imageSha256":"2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a"}$normalized$::jsonb,
 'VALIDATED_TRANSCRIPTION','budget-output-snapshot'),
('ea8bf512-1f31-4d28-b7a5-3d8f628e8001','Serapan dan Output per Rincian Output',2,
 $raw${"Rincian Output":"RO 2 – Penyidikan dan Pengujian SNSU MRB","Pagu (Rp)":"1.377.689.000","Blokir (Rp)":"125.895.000","Target Output":"1.090 sertifikat","Serapan":"72,65%","Realisasi Output":"1.042 sertifikat (96%)"}$raw$::jsonb,
 $normalized${"schemaVersion":1,"kind":"budget-output","directorate":"SNSU_MRB","year":2026,"officialCode":null,"roNumber":2,"label":"Penyidikan dan Pengujian SNSU MRB","pagu":1377689000,"blocked":125895000,"targetCount":1090,"outputUnit":"sertifikat","absorptionPercent":72.65,"actualCount":1042,"outputPercent":96,"cutoff":null,"absorptionDenominator":null,"yearBasis":"Tahun 2026 dikonfirmasi langsung oleh pengguna; tidak tercetak pada gambar.","sourceKind":"user-supplied-image","sourceLabel":"Tabel dari Bu Dyah melalui Pak Ian, pesan 15 Oktober 2026","forwardedMessageDate":"2026-10-15","imageSha256":"2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a"}$normalized$::jsonb,
 'VALIDATED_TRANSCRIPTION','budget-output-snapshot'),
('ea8bf512-1f31-4d28-b7a5-3d8f628e8001','Serapan dan Output per Rincian Output',3,
 $raw${"Rincian Output":"RO 3 – Prasarana Penunjang Lab SNSU (genset dan UPS)","Pagu (Rp)":"4.700.000.000","Blokir (Rp)":"–","Target Output":"1 set","Serapan":"0%","Realisasi Output":"0%"}$raw$::jsonb,
 $normalized${"schemaVersion":1,"kind":"budget-output","directorate":"SNSU_MRB","year":2026,"officialCode":null,"roNumber":3,"label":"Prasarana Penunjang Lab SNSU (genset dan UPS)","pagu":4700000000,"blocked":null,"targetCount":1,"outputUnit":"set","absorptionPercent":0,"actualCount":null,"outputPercent":0,"cutoff":null,"absorptionDenominator":null,"yearBasis":"Tahun 2026 dikonfirmasi langsung oleh pengguna; tidak tercetak pada gambar.","sourceKind":"user-supplied-image","sourceLabel":"Tabel dari Bu Dyah melalui Pak Ian, pesan 15 Oktober 2026","forwardedMessageDate":"2026-10-15","imageSha256":"2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a"}$normalized$::jsonb,
 'VALIDATED_TRANSCRIPTION','budget-output-snapshot');
COMMIT;
