-- Laboratory identities follow the supplied March 2026 SNSU roster.
-- This creates data dimensions only, without applications or login grants.
INSERT INTO laboratorium (id,kode,slug,nama,kode_direktorat) VALUES
 ('10000000-0000-4000-8000-000000000006','SNSU-FOTOMETRI-RADIOMETRI','lab-fotometri-radiometri','Laboratorium SNSU Fotometri dan Radiometri','SNSU_MRB'),
 ('10000000-0000-4000-8000-000000000007','SNSU-KELISTRIKAN','lab-kelistrikan','Laboratorium SNSU Kelistrikan','SNSU_TK'),
 ('10000000-0000-4000-8000-000000000008','SNSU-WAKTU-FREKUENSI','lab-waktu-frekuensi','Laboratorium SNSU Waktu dan Frekuensi','SNSU_TK'),
 ('10000000-0000-4000-8000-000000000009','SNSU-RADIASI-PENGION','lab-radiasi-pengion','Laboratorium SNSU Radiasi Pengion','SNSU_MRB'),
 ('10000000-0000-4000-8000-000000000010','SNSU-BIOLOGI','lab-biologi','Laboratorium SNSU Biologi','SNSU_MRB')
ON CONFLICT (kode) DO NOTHING;

UPDATE permohonan_layanan p SET laboratorium_id=l.id
FROM laboratorium l WHERE p.sumber='SPARTA' AND l.slug=CASE lower(p.bidang_sumber)
 WHEN 'massa' THEN 'lab-massa' WHEN 'panjang' THEN 'lab-panjang'
 WHEN 'akustik' THEN 'lab-akustik-vibrasi' WHEN 'suhu' THEN 'lab-suhu'
 WHEN 'pr' THEN 'lab-fotometri-radiometri' WHEN 'kelistrikan' THEN 'lab-kelistrikan'
 WHEN 'waktu&frekuensi' THEN 'lab-waktu-frekuensi' WHEN 'tf' THEN 'lab-waktu-frekuensi'
 WHEN 'radiasipengion' THEN 'lab-radiasi-pengion' WHEN 'metkim' THEN 'lab-kimia'
 WHEN 'kimia' THEN 'lab-kimia' WHEN 'biologi' THEN 'lab-biologi' END;
UPDATE katalog_layanan k SET laboratorium_id=l.id
FROM laboratorium l WHERE k.sumber='SPARTA' AND l.slug=CASE lower(k.bidang_sumber)
 WHEN 'massa' THEN 'lab-massa' WHEN 'panjang' THEN 'lab-panjang'
 WHEN 'akustik' THEN 'lab-akustik-vibrasi' WHEN 'suhu' THEN 'lab-suhu'
 WHEN 'pr' THEN 'lab-fotometri-radiometri' WHEN 'kelistrikan' THEN 'lab-kelistrikan'
 WHEN 'waktu&frekuensi' THEN 'lab-waktu-frekuensi' WHEN 'tf' THEN 'lab-waktu-frekuensi'
 WHEN 'radiasipengion' THEN 'lab-radiasi-pengion' WHEN 'metkim' THEN 'lab-kimia'
 WHEN 'kimia' THEN 'lab-kimia' WHEN 'biologi' THEN 'lab-biologi' END;
UPDATE permohonan_layanan SET tabel_sumber='tb_pendaftarankalibrasi' WHERE sumber='SPARTA' AND jenis_layanan='kalibrasi';
UPDATE katalog_layanan SET tabel_sumber='tb_alat_order' WHERE sumber='SPARTA' AND jenis_layanan='kalibrasi';
