-- Capabilities only. This migration does not create a user or activate a grant.
INSERT INTO peran(kode,nama,deskripsi) VALUES
 ('cooperation_mrb','Pengelola Kerja Sama MRB','Mengelola perjanjian, representasi dan kegiatan MRB; tanpa akses operasional Sistu atau Tim Layanan'),
 ('cooperation_tk','Pengelola Kerja Sama TK','Mengelola perjanjian, representasi dan kegiatan TK; tanpa akses operasional Sistu atau Tim Layanan'),
 ('cooperation_snsu','Pengelola Kerja Sama SNSU','Mengelola perjanjian, representasi dan kegiatan MRB, TK serta data SNSU bersama; tanpa hak operasional Sistu atau Tim Layanan');
