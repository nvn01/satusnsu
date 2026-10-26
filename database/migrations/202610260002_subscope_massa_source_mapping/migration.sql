-- Existing labels and exact audited source identities. No business/source rows
-- are changed, and classification never grants accreditation or competence.
INSERT INTO sub_lingkup_laboratorium(id,laboratorium_id,kode,nama,alias,urutan,referensi_sumber)
SELECT md5('subscope:'||l.id::text||':'||x.kode)::uuid,l.id,x.kode,x.nama,x.alias,x.urutan,
 'Label lingkup Sistu Lab Massa dan pengajuan reakreditasi KAN SNSU Massa 2026; klasifikasi aplikasi, bukan hierarki organisasi resmi'
FROM laboratorium l CROSS JOIN (VALUES
 ('massa','Massa',ARRAY['massa']::text[],1),
 ('volume-densitas','Volume & Densitas',ARRAY['volume & densitas','volume dan densitas','volume-densitas'],2),
 ('tekanan','Tekanan',ARRAY['tekanan','pressure'],3),
 ('gaya-torsi','Gaya & Torsi',ARRAY['gaya & torsi','gaya dan torsi','gaya-torsi'],4),
 ('aliran','Aliran',ARRAY['aliran','flow','aliran fluida'],5)
) x(kode,nama,alias,urutan) WHERE l.kode='SNSU-MASSA'
ON CONFLICT(laboratorium_id,kode) DO NOTHING;

INSERT INTO jenis_pengukuran_sublingkup(id,sub_lingkup_id,kode,nama,alias,urutan)
SELECT md5('measurement:'||s.id::text||':'||x.kode)::uuid,s.id,x.kode,x.nama,x.alias,x.urutan
FROM sub_lingkup_laboratorium s JOIN laboratorium l ON l.id=s.laboratorium_id
JOIN (VALUES
 ('massa','massa','Massa',ARRAY['massa']::text[],1),
 ('volume-densitas','volume','Volume',ARRAY['volume'],1),
 ('volume-densitas','densitas','Densitas',ARRAY['densitas','density'],2),
 ('tekanan','tekanan','Tekanan',ARRAY['tekanan','pressure'],1),
 ('gaya-torsi','gaya','Gaya',ARRAY['gaya','force'],1),
 ('gaya-torsi','torsi','Torsi',ARRAY['torsi','torque'],2),
 ('aliran','aliran','Aliran',ARRAY['aliran','flow'],1)
) x(grup,kode,nama,alias,urutan) ON x.grup=s.kode
WHERE l.kode='SNSU-MASSA' ON CONFLICT(sub_lingkup_id,kode) DO NOTHING;

-- Exact source catalogue IDs and labels are both checked. New/renamed source
-- items remain unmapped rather than inheriting a keyword-based guess.
WITH source_map AS (
 SELECT * FROM (VALUES
 ('2','Dead Weight Tester (DWT)',NULL::text,NULL::text,'AMBIGUOUS'),
 ('4','Dead Weight Tester (DWT) - Gas',NULL,NULL,'AMBIGUOUS'),
 ('5','Pressure Measuring Device (PMD)','tekanan','tekanan','MAPPED'),
 ('6','Pressure Measuring Device (PMD) – Gas','tekanan','tekanan','MAPPED'),
 ('7','Flowmeter media air','aliran','aliran','MAPPED'),
 ('8','Gas Flowmeter','aliran','aliran','MAPPED'),
 ('15','Anak timbangan','massa','massa','MAPPED'),
 ('16','Anak timbangan E2, F1, F2, M1','massa','massa','MAPPED'),
 ('17','Timbangan Elektronik','massa','massa','MAPPED'),
 ('18','Beban DWT','massa','massa','MAPPED'),
 ('19','Load Cell','gaya-torsi','gaya','MAPPED'),
 ('20','Proving Ring','gaya-torsi','gaya','MAPPED'),
 ('21','Universal Testing Machine / UTM','gaya-torsi','gaya','MAPPED'),
 ('22','Torque Transducer','gaya-torsi','torsi','MAPPED'),
 ('23','Reference Torque Wrench','gaya-torsi','torsi','MAPPED'),
 ('24','Torque Wrench Tester','gaya-torsi','torsi','MAPPED'),
 ('26','Hand Torque Wrench','gaya-torsi','torsi','MAPPED'),
 ('27','Hidrometer (specific gravity, alcohol meter, API, density, soil hydrometer, dll.)','volume-densitas','densitas','MAPPED'),
 ('28','Solid density (anak timbangan)','volume-densitas','densitas','MAPPED'),
 ('30','Gelas Ukur','volume-densitas','volume','MAPPED'),
 ('31','Pipet ukur','volume-densitas','volume','MAPPED'),
 ('32','Pipet Volume','volume-densitas','volume','MAPPED'),
 ('33','Buret','volume-densitas','volume','MAPPED'),
 ('35','Labu ukur','volume-densitas','volume','MAPPED'),
 ('214','Micropipet','volume-densitas','volume','MAPPED'),
 ('241','Ventilator Tester','aliran','aliran','MAPPED'),
 ('253','Infusion Device Analyzer (IDA)','volume-densitas','volume','MAPPED'),
 ('262','Flowmeter media Udara (Gas)','aliran','aliran','MAPPED'),
 ('266','Micropipet Multichanel','volume-densitas','volume','MAPPED')
 ) x(source_id,source_name,grup,measurement,state)
)
INSERT INTO pemetaan_katalog_sublingkup(katalog_id,laboratorium_id,sub_lingkup_id,jenis_pengukuran_id,status,dasar,referensi_sumber)
SELECT k.id,k.laboratorium_id,s.id,d.id,x.state,
 CASE WHEN x.state='AMBIGUOUS' THEN 'Jenis layanan DWT memerlukan tinjauan PIC; nama DWT tidak cukup untuk membedakan kalibrasi tekanan dan beban massa'
 ELSE 'Identitas dan nama katalog sumber yang diperiksa pada 26 Oktober 2026; pengelompokan layanan, bukan keputusan teknis' END,
 'SPARTA db_sparta_230926.sql · tb_alat_order · id_alat_order='||x.source_id
FROM source_map x JOIN katalog_layanan k ON k.sumber='SPARTA' AND k.id_sumber=x.source_id
 AND k.tabel_sumber='tb_alat_order' AND k.nama=x.source_name
JOIN laboratorium l ON l.id=k.laboratorium_id AND l.kode='SNSU-MASSA'
LEFT JOIN sub_lingkup_laboratorium s ON s.laboratorium_id=l.id AND s.kode=x.grup
LEFT JOIN jenis_pengukuran_sublingkup d ON d.sub_lingkup_id=s.id AND d.kode=x.measurement
WHERE (x.state='AMBIGUOUS' OR s.id IS NOT NULL AND d.id IS NOT NULL)
ON CONFLICT(katalog_id) DO NOTHING;

INSERT INTO riwayat_pemetaan_sublingkup(laboratorium_id,jenis_entitas,entitas_id,revisi,permintaan_id,hash_permintaan,
 sub_lingkup_ids,jenis_pengukuran_ids,status,dasar,referensi_sumber)
SELECT p.laboratorium_id,'CATALOG',p.katalog_id,1,
 md5('subscope-source-catalogue:'||p.katalog_id::text)::uuid,md5('subscope-source-catalogue:'||p.katalog_id::text),
 CASE WHEN p.sub_lingkup_id IS NULL THEN '{}'::uuid[] ELSE ARRAY[p.sub_lingkup_id] END,
 CASE WHEN p.jenis_pengukuran_id IS NULL THEN '{}'::uuid[] ELSE ARRAY[p.jenis_pengukuran_id] END,
 p.status,p.dasar,p.referensi_sumber FROM pemetaan_katalog_sublingkup p
WHERE NOT EXISTS(SELECT 1 FROM riwayat_pemetaan_sublingkup h WHERE h.jenis_entitas='CATALOG' AND h.entitas_id=p.katalog_id);

-- Pin measurement details to the exact imported scope version. A later source
-- version falls back to its own tags until its detail is reviewed again.
WITH claims AS (
 SELECT r.id,r.laboratorium_id,v.id version_id,v.satuan,v.referensi_sumber,s.id subscope_id,s.kode,
 CASE s.kode WHEN 'massa' THEN 'massa' WHEN 'tekanan' THEN 'tekanan' WHEN 'aliran' THEN 'aliran'
 WHEN 'volume-densitas' THEN CASE WHEN v.satuan='kg/m3' THEN 'densitas'
   WHEN v.satuan IN ('ml','µl','cm3') THEN 'volume' END
 WHEN 'gaya-torsi' THEN CASE WHEN v.satuan='kN' THEN 'gaya' WHEN v.satuan IN ('N.m','N∙m') THEN 'torsi' END END detail
 FROM rekaman_kapabilitas r JOIN laboratorium l ON l.id=r.laboratorium_id AND l.kode='SNSU-MASSA'
 JOIN LATERAL(SELECT * FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true
 JOIN sub_lingkup_laboratorium s ON s.laboratorium_id=l.id AND s.nama=ANY(v.lingkup)
 WHERE r.jenis='SCOPE' AND r.kode LIKE 'KAN-2026-Scope-%' AND cardinality(v.lingkup)=1
 AND v.referensi_sumber LIKE 'Reakreditasi KAN SNSU 2026/%'
)
INSERT INTO riwayat_pemetaan_sublingkup(laboratorium_id,jenis_entitas,entitas_id,versi_sumber_id,revisi,permintaan_id,hash_permintaan,
 sub_lingkup_ids,jenis_pengukuran_ids,status,dasar,referensi_sumber)
SELECT c.laboratorium_id,'CAPABILITY',c.id,c.version_id,1,
 md5('subscope-source-claim:'||c.id::text)::uuid,md5('subscope-source-claim:'||c.id::text),
 ARRAY[c.subscope_id],CASE WHEN d.id IS NULL THEN '{}'::uuid[] ELSE ARRAY[d.id] END,
 'MAPPED','Label lingkup dan satuan pada versi usulan KAN 2026 yang diperiksa; status usulan dipertahankan',c.referensi_sumber
FROM claims c LEFT JOIN jenis_pengukuran_sublingkup d ON d.sub_lingkup_id=c.subscope_id AND d.kode=c.detail
WHERE NOT EXISTS(SELECT 1 FROM riwayat_pemetaan_sublingkup h WHERE h.jenis_entitas='CAPABILITY' AND h.entitas_id=c.id);
