-- User instruction, 19 October 2026: one portal for PIC, CMC and future Sistu.
-- Retire the separate application; retain laboratories, credentials and evidence.
BEGIN;
SET LOCAL lock_timeout = '5s';
DO $$
DECLARE
  pic pengguna%ROWTYPE;
  portal_id UUID;
  legacy_id UUID;
  staff_id UUID;
  old_grant hak_akses%ROWTYPE;
BEGIN
  SELECT * INTO STRICT pic FROM pengguna WHERE nama_pengguna='00200' FOR UPDATE;
  IF pic.id <> '40000000-0000-4000-8000-000000000002'::uuid
    OR pic.nama_tampilan NOT IN ('FADHLI IHSAN','Ian Rizky Ramadhan') THEN
    RAISE EXCEPTION 'PIC identity differs from the reviewed account';
  END IF;
  SELECT id INTO STRICT portal_id FROM aplikasi WHERE kode='main-portal' AND aktif;
  SELECT id INTO STRICT legacy_id FROM aplikasi WHERE kode='lab-massa';
  SELECT id INTO STRICT staff_id FROM peran WHERE kode='lab_staff';
  SELECT * INTO STRICT old_grant FROM hak_akses
    WHERE pengguna_id=pic.id AND aplikasi_id=legacy_id AND peran_id=staff_id;
  IF NOT old_grant.aktif OR NOT EXISTS (
    SELECT 1 FROM keanggotaan_laboratorium m JOIN laboratorium l ON l.id=m.laboratorium_id
    WHERE m.pengguna_id=pic.id AND l.kode='SNSU-MASSA' AND l.aktif
      AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date)
      AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date)
  ) THEN RAISE EXCEPTION 'Existing Massa PIC grant/membership is unavailable'; END IF;

  UPDATE pengguna SET nama_tampilan='Ian Rizky Ramadhan',diperbarui_pada=now() WHERE id=pic.id;
  INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id,diberikan_oleh_id,aktif,berlaku_mulai,berlaku_sampai)
    VALUES(pic.id,portal_id,staff_id,old_grant.diberikan_oleh_id,true,old_grant.berlaku_mulai,old_grant.berlaku_sampai)
    ON CONFLICT(pengguna_id,aplikasi_id,peran_id) DO UPDATE
      SET aktif=EXCLUDED.aktif,berlaku_mulai=EXCLUDED.berlaku_mulai,berlaku_sampai=EXCLUDED.berlaku_sampai,diperbarui_pada=now();
  -- This PIC no longer inherits the old generic MRB reader grant.
  UPDATE hak_akses SET aktif=false,diperbarui_pada=now()
    WHERE pengguna_id=pic.id AND aplikasi_id=portal_id
      AND peran_id IN (SELECT id FROM peran WHERE kode='director_viewer');
  UPDATE hak_akses SET aktif=false,diperbarui_pada=now() WHERE aplikasi_id=legacy_id AND aktif;
  UPDATE sesi_pengguna SET dicabut_pada=COALESCE(dicabut_pada,now()) WHERE aplikasi_id=legacy_id;
  UPDATE aplikasi SET aktif=false,diperbarui_pada=now() WHERE id=legacy_id;
  INSERT INTO peristiwa_audit(tindakan,jenis_entitas,entitas_id,data_sebelum,data_sesudah)
    VALUES('UNIFY_PORTAL_PIC','pengguna',pic.id::text,
      jsonb_build_object('displayName',pic.nama_tampilan,'operationalApp','lab-massa'),
      jsonb_build_object('displayName','Ian Rizky Ramadhan','operationalApp','main-portal',
        'role','lab_staff','laboratory','SNSU-MASSA','credentialChanged',false,
        'authorization','Direct user instruction 2026-10-19; PIC per laboratory, one entry point'));
  IF (SELECT hash_kata_sandi IS DISTINCT FROM pic.hash_kata_sandi
      OR nama_pengguna IS DISTINCT FROM pic.nama_pengguna
      OR wajib_ganti_sandi IS DISTINCT FROM pic.wajib_ganti_sandi FROM pengguna WHERE id=pic.id) THEN
    RAISE EXCEPTION 'Existing credential state changed';
  END IF;
END;
$$;
COMMIT;
