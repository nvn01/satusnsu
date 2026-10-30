-- User decision 2026-10-30: 00200 = Pelaksana + Penyelia + Kepala Lab app contexts.
-- This does not issue or infer technical signing authorization.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

DO $role_grants$
DECLARE
  target_user uuid;
  target_app uuid;
  target_lab uuid;
BEGIN
  SELECT id INTO STRICT target_user
  FROM pengguna
  WHERE nama_pengguna='00200' AND status_akun='ACTIVE'
  FOR UPDATE;

  SELECT id INTO STRICT target_app
  FROM aplikasi
  WHERE kode='main-portal' AND aktif
  FOR SHARE;

  SELECT id INTO STRICT target_lab
  FROM laboratorium
  WHERE kode='SNSU-MASSA' AND aktif
  FOR SHARE;

  PERFORM 1
  FROM keanggotaan_laboratorium
  WHERE pengguna_id=target_user AND laboratorium_id=target_lab
    AND (mulai_pada IS NULL OR mulai_pada<=current_date)
    AND (berakhir_pada IS NULL OR berakhir_pada>=current_date)
  FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION '00200 has no current Massa membership';
  END IF;

  IF (SELECT count(*) FROM keanggotaan_laboratorium m
      JOIN laboratorium l ON l.id=m.laboratorium_id
      WHERE m.pengguna_id=target_user AND l.aktif
        AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date)
        AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date)) <> 1 THEN
    RAISE EXCEPTION '00200 laboratory scope differs from reviewed Massa-only scope';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM hak_akses g JOIN peran p ON p.id=g.peran_id
    WHERE g.pengguna_id=target_user AND g.aplikasi_id=target_app
      AND p.kode='lab_staff' AND g.aktif AND g.berlaku_mulai<=now()
      AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
  ) THEN
    RAISE EXCEPTION '00200 current main-portal staff baseline is missing';
  END IF;

  IF (SELECT count(*) FROM peran
      WHERE kode IN ('lab_executor','lab_supervisor','lab_head')) <> 3 THEN
    RAISE EXCEPTION 'Required laboratory context definitions are missing';
  END IF;

  INSERT INTO hak_akses AS existing
    (pengguna_id,aplikasi_id,peran_id,aktif,berlaku_mulai,berlaku_sampai)
  SELECT target_user,target_app,p.id,true,now(),NULL
  FROM peran p
  WHERE p.kode IN ('lab_executor','lab_supervisor','lab_head')
  ON CONFLICT (pengguna_id,aplikasi_id,peran_id) DO UPDATE
    SET aktif=true,
        berlaku_mulai=LEAST(existing.berlaku_mulai,now()),
        berlaku_sampai=NULL,
        diperbarui_pada=now()
    WHERE NOT existing.aktif
       OR existing.berlaku_mulai>now()
       OR existing.berlaku_sampai IS NOT NULL;
END
$role_grants$;

COMMIT;
