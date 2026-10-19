-- Generated from reviewed CMC Submission rows, plus captured official evidence.
-- No raw import rows, user accounts, grants, stock figures, or other facts are updated.
-- Source/verification dates are observations, never fabricated transition dates.
BEGIN;
SET LOCAL lock_timeout = '5s';
DO $seed$
DECLARE item jsonb; source_id bigint; lab_id uuid; seq integer; actual_id text; actual_status text;
BEGIN
 IF EXISTS(SELECT 1 FROM kemampuan_cmc) THEN RAISE EXCEPTION 'CMC register is not empty; reconcile before seeding'; END IF;
 FOR item IN SELECT * FROM jsonb_array_elements($cmc$[{"id": "1cd950b9-6bb0-5492-9c7c-fc5520102e8b", "row": 6, "labCode": "SNSU-MASSA", "title": "Gauge pressure: gas medium (7 ~ 70) bar (Baru)", "identifier": "APMP-M-ID-00000PVO-1", "kind": "NEW", "year": 2025, "date": null, "dateText": "2025", "status": "PUBLISHED", "statusText": "Published, 8 Agustus 2025", "publicationDate": "2025-08-08", "checkedAt": "2026-10-19T04:38:14.298017+00:00", "kcdbUrl": "https://si-digital-framework.org/kcdb-cmc/APMP-M-ID-00000PVO-1?type=json", "kcdbHash": "ab0d726111f40bc8c7bc9fe7606af885f679379dd4df087b86c6146592179093", "reportPage": 16}, {"id": "6a478a3e-a906-508f-95c7-6c5eff896a10", "row": 7, "labCode": "SNSU-MASSA", "title": "Force : (0,2 ~ 20) kN (Revisi)", "identifier": "APMP-M-ID-00000LU4-2", "kind": "REVISION", "year": 2025, "date": null, "dateText": "2025", "status": "PUBLISHED", "statusText": "Published, 29 July 2025", "publicationDate": "2025-07-29", "checkedAt": "2026-10-19T04:38:14.976142+00:00", "kcdbUrl": "https://si-digital-framework.org/kcdb-cmc/APMP-M-ID-00000LU4-2?type=json", "kcdbHash": "6f0a7a86459d7b3e98b379747b0def17f4584f9fb2aa4f16b3998d503e40ab36", "reportPage": 14}, {"id": "a5aac72b-1722-5b93-9704-33c299a8770a", "row": 8, "labCode": "SNSU-MASSA", "title": "Force : (0,04 ~ 1,0) kN (Baru) -- Published", "identifier": "APMP-M-ID-00000QMN-1", "kind": "NEW", "year": 2025, "date": null, "dateText": "2025", "status": "PUBLISHED", "statusText": "Published, 29 July 2025", "publicationDate": "2025-07-29", "checkedAt": "2026-10-19T04:38:15.616561+00:00", "kcdbUrl": "https://si-digital-framework.org/kcdb-cmc/APMP-M-ID-00000QMN-1?type=json", "kcdbHash": "8f259b1436673b98762d40f097d6ac1f73b6fe3cbb5d3e48a6aa375d3076f45a", "reportPage": 14}, {"id": "032f9313-33d2-5a7c-836f-3db653d23417", "row": 9, "labCode": "SNSU-MASSA", "title": "Force : (2 ~ 1000) kN (Revisi)", "identifier": null, "kind": "REVISION", "year": 2025, "date": null, "dateText": "2025", "status": "UNDER_REVIEW", "statusText": "Under Review", "publicationDate": null, "checkedAt": null, "kcdbUrl": null, "kcdbHash": null, "reportPage": null}, {"id": "db7484d0-a98d-534f-8cad-d766d6eb634f", "row": 10, "labCode": "SNSU-MASSA", "title": "Torque : (5 ~ 100) N.m (Revisi)", "identifier": null, "kind": "REVISION", "year": 2025, "date": null, "dateText": "2025", "status": "UNDER_REVIEW", "statusText": "Under Review", "publicationDate": null, "checkedAt": null, "kcdbUrl": null, "kcdbHash": null, "reportPage": null}, {"id": "c868a260-aeff-523a-81eb-82c64c94269d", "row": 11, "labCode": "SNSU-MASSA", "title": "Torque : (100 ~ 2000) N.m (Revisi)", "identifier": null, "kind": "REVISION", "year": 2025, "date": null, "dateText": "2025", "status": "UNDER_REVIEW", "statusText": "Under Review", "publicationDate": null, "checkedAt": null, "kcdbUrl": null, "kcdbHash": null, "reportPage": null}, {"id": "da65cc56-e11a-5651-a401-316fc82b7838", "row": 12, "labCode": "SNSU-AKUSTIK-VIBRASI", "title": "Sound Calibrator: Rentang 94 dB ~ 114 dB pada frekuensi 63 Hz ~ 16 kHz", "identifier": null, "kind": "UNKNOWN", "year": 2025, "date": null, "dateText": "2025", "status": "TCQS_SUBMITTED", "statusText": "Dokumen sudah disubmit ke TCQS", "publicationDate": null, "checkedAt": null, "kcdbUrl": null, "kcdbHash": null, "reportPage": null}, {"id": "d17b4bb4-2553-5086-b04e-76b409566143", "row": 14, "labCode": "SNSU-MASSA", "title": "Fluid Gas Flow", "identifier": null, "kind": "UNKNOWN", "year": 2026, "date": "2026-04-08", "dateText": "8 April 2026", "status": "RMO_SUBMITTED", "statusText": "RMO submitted", "publicationDate": null, "checkedAt": null, "kcdbUrl": null, "kcdbHash": null, "reportPage": null}]$cmc$::jsonb) LOOP
  SELECT r.id,r.data_mentah->>'F',r.data_mentah->>'E' INTO STRICT source_id,actual_id,actual_status
   FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
   WHERE b.checksum_berkas='e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36' AND b.status='APPLIED'
   AND r.lembar_sumber='CMC Submission' AND r.nomor_baris_sumber=(item->>'row')::int;
  IF actual_id IS DISTINCT FROM item->>'identifier' OR actual_status IS DISTINCT FROM item->>'statusText' THEN
   RAISE EXCEPTION 'CMC source disagrees at row %',item->>'row';
  END IF;
  SELECT id INTO STRICT lab_id FROM laboratorium WHERE kode=item->>'labCode' AND aktif;
  INSERT INTO kemampuan_cmc(id,laboratorium_id,kode_kemampuan,judul,status_pengakuan,referensi_kcdb,diajukan_pada,tahun_pengajuan,
   teks_status_eksternal,diakui_pada,baris_impor_id,referensi_pengajuan_lokal,jenis_pengajuan,teks_tanggal_pengajuan,referensi_sumber)
  VALUES((item->>'id')::uuid,lab_id,item->>'identifier',item->>'title',
   CASE WHEN item->>'identifier' IS NULL THEN NULL ELSE 'RECOGNIZED'::"CmcRecognitionState" END,
   item->>'kcdbUrl',(item->>'date')::date,(item->>'year')::int,item->>'statusText',(item->>'publicationDate')::date,source_id,
   'workbook:e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36:CMC Submission:'||(item->>'row'),item->>'kind',item->>'dateText','CMC Submission!C'||(item->>'row')||':F'||(item->>'row')||' / SHA256 e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36');
  seq:=1;
  IF item->>'identifier' IS NOT NULL THEN
   INSERT INTO riwayat_status_cmc(kemampuan_cmc_id,revisi,kode_status,teks_status,menjadi_status_terakhir,tanggal_observasi_sumber,
    diverifikasi_pada,metode_verifikasi,jenis_sumber,referensi_sumber,checksum_sumber,catatan,identitas_sesudah)
   VALUES((item->>'id')::uuid,seq,'JCRB_REVIEW','JCRB: Under Review',false,DATE '2025-06-26',(item->>'checkedAt')::timestamptz,
    'public-official-report','OFFICIAL_REPORT','https://www.bipm.org/documents/20126/275177729/CCM-25_11-2_APMP-report/69726c92-c79f-7eab-fbfc-ff4470139acd#page='||(item->>'reportPage'),'f7576442da77c2d62ad054cde0e2a33288a6f2ac7d4540da8d6df5462c03b128',
    'Status yang teramati pada laporan 26 Juni 2025. Tanggal mulai review tidak diketahui.',item->>'identifier');
   seq:=seq+1;
  END IF;
  INSERT INTO riwayat_status_cmc(kemampuan_cmc_id,revisi,kode_status,teks_status,menjadi_status_terakhir,tanggal_kejadian,jenis_sumber,
   referensi_sumber,checksum_sumber,catatan,identitas_sesudah)
  VALUES((item->>'id')::uuid,seq,item->>'status',item->>'statusText',true,(item->>'publicationDate')::date,'WORKBOOK',
   'CMC Submission!E'||(item->>'row')||':F'||(item->>'row')||' / baris impor '||source_id,'e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36',
   'Status dilaporkan pada rekap; cutoff sumber tidak tersedia. Tanggal pengajuan tahun-saja tetap tanpa tanggal lengkap.',item->>'identifier');
  IF item->>'identifier' IS NOT NULL THEN
   seq:=seq+1;
   INSERT INTO riwayat_status_cmc(kemampuan_cmc_id,revisi,kode_status,teks_status,menjadi_status_terakhir,tanggal_kejadian,tanggal_observasi_sumber,
    diverifikasi_pada,metode_verifikasi,jenis_sumber,referensi_sumber,checksum_sumber,catatan,identitas_sesudah)
   VALUES((item->>'id')::uuid,seq,'PUBLISHED','Published',true,(item->>'publicationDate')::date,DATE '2026-10-19',
    (item->>'checkedAt')::timestamptz,'public-kcdb','KCDB',item->>'kcdbUrl',item->>'kcdbHash',
    'ID dan lembaga SNSU-BSN cocok pada respons publik KCDB; tanggal publikasi cocok dengan rekap. Endpoint versi 2.0 Beta.',item->>'identifier');
  END IF;
  UPDATE kemampuan_cmc SET revisi_catatan=seq WHERE id=(item->>'id')::uuid;
 END LOOP;
END;
$seed$;
COMMIT;
