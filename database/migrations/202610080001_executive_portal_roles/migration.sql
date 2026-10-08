-- Executive grants are separate from laboratory applications. Passwords are
-- provisioned at runtime, never embedded in a migration or an image.
INSERT INTO peran (id,kode,nama,deskripsi) VALUES
 ('20000000-0000-4000-8000-000000000010','snsu_deputy','Deputi SNSU','Reads combined SNSU and individual MRB/TK reporting cohorts.'),
 ('20000000-0000-4000-8000-000000000011','snsu_tk_director','Direktur SNSU TK','Reads only the SNSU TK directorate reporting cohort.'),
 ('20000000-0000-4000-8000-000000000012','snsu_mrb_director','Direktur SNSU MRB','Reads only the SNSU MRB directorate reporting cohort.'),
 ('20000000-0000-4000-8000-000000000013','snsu_tk_viewer','Pembaca SNSU TK','Reads SNSU TK through the main portal; laboratory grants remain separate.');

UPDATE hak_akses SET peran_id='20000000-0000-4000-8000-000000000012',diperbarui_pada=now()
 WHERE pengguna_id='40000000-0000-4000-8000-000000000001'
 AND aplikasi_id='30000000-0000-4000-8000-000000000001'
 AND peran_id='20000000-0000-4000-8000-000000000001';
UPDATE hak_akses SET peran_id='20000000-0000-4000-8000-000000000013',diperbarui_pada=now()
 WHERE pengguna_id='40000000-0000-4000-8000-000000000003'
 AND aplikasi_id='30000000-0000-4000-8000-000000000001'
 AND peran_id='20000000-0000-4000-8000-000000000001';

INSERT INTO pengguna (id,nama_pengguna,nama_tampilan,jabatan,sumber_autentikasi,wajib_ganti_sandi,status_akun) VALUES
 ('40000000-0000-4000-8000-000000000120','00120','Aditya Achmadi','Direktur Standar Nasional Satuan Ukuran Termoelektrik dan Kimia','LOCAL',true,'ACTIVE'),
 ('40000000-0000-4000-8000-000000000130','00130','Y. Kristianto Widiwardono','Deputi Bidang Standar Nasional Satuan Ukuran','LOCAL',true,'ACTIVE');
INSERT INTO hak_akses (id,pengguna_id,aplikasi_id,peran_id,aktif) VALUES
 ('50000000-0000-4000-8000-000000000120','40000000-0000-4000-8000-000000000120','30000000-0000-4000-8000-000000000001','20000000-0000-4000-8000-000000000011',true),
 ('50000000-0000-4000-8000-000000000130','40000000-0000-4000-8000-000000000130','30000000-0000-4000-8000-000000000001','20000000-0000-4000-8000-000000000010',true);
