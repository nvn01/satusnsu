-- Authorized by the user on 20 October 2026: one temporary SNSU-wide operator.
DO $$
DECLARE account_id uuid;
BEGIN
 IF EXISTS (SELECT 1 FROM pengguna WHERE nama_pengguna='00500') THEN
  RAISE EXCEPTION 'Cooperation username already exists; review its identity first';
 END IF;
 INSERT INTO pengguna(nama_pengguna,nama_tampilan,jabatan,status_akun,wajib_ganti_sandi)
 VALUES('00500','PIC Tim Kerja Sama SNSU (sementara)','Tim Kerja Sama SNSU · MRB dan TK','ACTIVE',true)
 RETURNING id INTO account_id;
 INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id)
 SELECT account_id,a.id,p.id FROM aplikasi a CROSS JOIN peran p WHERE a.kode='main-portal' AND p.kode='cooperation_snsu';
 IF NOT FOUND THEN RAISE EXCEPTION 'Cooperation application or role is missing'; END IF;
 INSERT INTO peristiwa_audit(tindakan,jenis_entitas,entitas_id,data_sesudah)
 VALUES('CREATE_TEMP_COOPERATION_PIC','pengguna',account_id::text,
 jsonb_build_object('username','00500','role','cooperation_snsu','scope','SNSU_MRB,SNSU_TK,SNSU',
 'temporary',true,'authorization','Direct user answers 2026-10-20: whole SNSU MRB/TK and temporary account 00500'));
END $$;
