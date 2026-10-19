-- User-authorized temporary Tim Layanan identity; no password is stored in source.
-- The runtime provisioning command initializes only this exact, still-unset account.
BEGIN;
SET LOCAL lock_timeout = '5s';
DO $$
DECLARE portal_id uuid; role_id uuid; account_id uuid;
BEGIN
  SELECT id INTO STRICT portal_id FROM aplikasi WHERE kode='main-portal' AND aktif;
  IF EXISTS(SELECT 1 FROM pengguna WHERE nama_pengguna='00400') THEN
    RAISE EXCEPTION 'Temporary service username already exists; review identity before migration';
  END IF;
  INSERT INTO peran(kode,nama,deskripsi) VALUES('service_followup_mrb','Tim Layanan MRB',
    'Mencatat tanggapan, tindakan, PIC dan penyelesaian masukan MRB; tidak memberi akses edit kepada direktur atau PIC lab') RETURNING id INTO role_id;
  INSERT INTO pengguna(nama_pengguna,nama_tampilan,jabatan,status_akun,wajib_ganti_sandi)
    VALUES('00400','PIC Tim Layanan MRB (sementara)','Tim Layanan MRB','ACTIVE',false) RETURNING id INTO account_id;
  INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id,aktif) VALUES(account_id,portal_id,role_id,true);
  INSERT INTO peristiwa_audit(tindakan,jenis_entitas,entitas_id,data_sesudah)
    VALUES('CREATE_TEMP_SERVICE_PIC','pengguna',account_id::text,
      jsonb_build_object('username','00400','role','service_followup_mrb','scope','SNSU_MRB',
        'temporary',true,'authorization','Direct user instruction 2026-10-19; Tim Layanan manages all follow-up; laboratory PIC reads own laboratory'));
END $$;
COMMIT;
