\set ON_ERROR_STOP on
-- Private CSVs are transferred directly to Oracle, never committed to Git.
-- Run after 202610030001/2. Idempotent; enriches the existing dump snapshot.
BEGIN;
SET LOCAL lock_timeout='15s';
CREATE TEMP TABLE baseline ON COMMIT DROP AS SELECT
 (SELECT md5(string_agg(row_to_json(u)::text,'|' ORDER BY id)) FROM pengguna u) AS users_hash,
 (SELECT md5(string_agg(row_to_json(g)::text,'|' ORDER BY id)) FROM hak_akses g) AS grants_hash,
 (SELECT md5(string_agg(row_to_json(f)::text,'|' ORDER BY nomor_sertifikat)) FROM fakta_sertifikat f) AS certificates_hash,
 (SELECT md5(string_agg(row_to_json(a)::text,'|' ORDER BY id)) FROM aktivitas_layanan a
  WHERE tabel_sumber<>'tb_bahan_acuan_billing') AS events_hash;
CREATE TEMP TABLE source_rows(tabel text,id_sumber integer,data jsonb,PRIMARY KEY(tabel,id_sumber)) ON COMMIT DROP;
\copy source_rows FROM '/tmp/full-sparta-20261003.csv' WITH(FORMAT csv,ENCODING 'UTF8')
CREATE TEMP TABLE source_coverage(tabel text,jumlah_sumber integer,jumlah_diimpor integer,kelompok text,keputusan text,struktur jsonb,kolom jsonb,dikecualikan jsonb,PRIMARY KEY(tabel)) ON COMMIT DROP;
\copy source_coverage FROM '/tmp/sparta-coverage-20261003.csv' WITH(FORMAT csv,ENCODING 'UTF8')
CREATE TEMP TABLE batch ON COMMIT DROP AS
 SELECT id FROM batch_impor WHERE sistem_sumber='SPARTA' AND checksum_berkas='037F4B21152F31C39E8A2EB70FAB5A02548DFF29D4BDE201DE1463462BAE5BC4';
DO $$ BEGIN
 IF (SELECT count(*) FROM batch)<>1 OR (SELECT count(*) FROM source_coverage)<>95
 OR (SELECT count(*) FROM source_rows)<>143159 THEN RAISE EXCEPTION 'Unexpected complete source inventory'; END IF;
 IF EXISTS(SELECT 1 FROM source_coverage c WHERE c.jumlah_diimpor<>(SELECT count(*) FROM source_rows r WHERE r.tabel=c.tabel))
 THEN RAISE EXCEPTION 'Per-table source counts differ'; END IF;
 IF EXISTS(SELECT 1 FROM source_rows r CROSS JOIN LATERAL jsonb_object_keys(r.data) k
 WHERE k IN('attr_password','attr_password_bcrypt','attr_bank','attr_bankaccount','last_login','login_count','last_password_change'))
 THEN RAISE EXCEPTION 'Excluded account field present'; END IF;
 -- No previously accepted value may be replaced by an unexplained source change.
 IF EXISTS(SELECT 1 FROM baris_impor old JOIN batch b ON b.id=old.batch_impor_id
 LEFT JOIN source_rows s ON s.tabel=old.lembar_sumber AND s.id_sumber=old.nomor_baris_sumber
 CROSS JOIN LATERAL jsonb_each(old.data_mentah) v
 WHERE s.tabel IS NULL OR v.value IS DISTINCT FROM s.data->v.key)
 THEN RAISE EXCEPTION 'Current source differs from previously imported values'; END IF;
END $$;

CREATE FUNCTION pg_temp.bersih(v text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
 SELECT CASE WHEN btrim(coalesce(v,''))='' OR upper(btrim(v))='NULL' THEN NULL ELSE btrim(v) END $$;
CREATE FUNCTION pg_temp.tanggal(v text) RETURNS date LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF pg_temp.bersih(v) !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}($|[ T])' THEN RETURN NULL; END IF;
 RETURN left(pg_temp.bersih(v),10)::date;
EXCEPTION WHEN others THEN RETURN NULL; END $$;
CREATE FUNCTION pg_temp.angka(v text) RETURNS numeric LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF pg_temp.bersih(v) !~ '^[0-9]+([.,][0-9]+)?$' THEN RETURN NULL; END IF;
 RETURN replace(pg_temp.bersih(v),',','.')::numeric;
EXCEPTION WHEN others THEN RETURN NULL; END $$;
CREATE FUNCTION pg_temp.rupiah(v text) RETURNS bigint LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF pg_temp.bersih(v) !~ '^(Rp[.]? *)?[0-9]+([.][0-9]{3})*(,-)?$' THEN RETURN NULL; END IF;
 RETURN regexp_replace(pg_temp.bersih(v),'[^0-9]','','g')::bigint;
EXCEPTION WHEN others THEN RETURN NULL; END $$;
CREATE FUNCTION pg_temp.tahun(v text) RETURNS integer LANGUAGE sql IMMUTABLE AS $$
 SELECT CASE WHEN pg_temp.bersih(v) ~ '^(19|20)[0-9]{2}$' THEN v::integer END $$;
CREATE FUNCTION pg_temp.slug(v text) RETURNS text LANGUAGE sql IMMUTABLE AS $$ SELECT CASE lower(pg_temp.bersih(v))
 WHEN 'massa' THEN 'lab-massa' WHEN 'panjang' THEN 'lab-panjang' WHEN 'akustik' THEN 'lab-akustik-vibrasi'
 WHEN 'suhu' THEN 'lab-suhu' WHEN 'pr' THEN 'lab-fotometri-radiometri' WHEN 'kelistrikan' THEN 'lab-kelistrikan'
 WHEN 'waktu&frekuensi' THEN 'lab-waktu-frekuensi' WHEN 'tf' THEN 'lab-waktu-frekuensi'
 WHEN 'radiasipengion' THEN 'lab-radiasi-pengion' WHEN 'metkim' THEN 'lab-kimia'
 WHEN 'kimia' THEN 'lab-kimia' WHEN 'biologi' THEN 'lab-biologi' END $$;

INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi)
 SELECT b.id,s.tabel,s.id_sumber,s.data,'SOURCE_PRESERVED' FROM source_rows s CROSS JOIN batch b
ON CONFLICT(batch_impor_id,lembar_sumber,nomor_baris_sumber) DO UPDATE SET data_mentah=EXCLUDED.data_mentah;
INSERT INTO cakupan_impor(batch_impor_id,tabel_sumber,jumlah_sumber,jumlah_diimpor,kelompok,keputusan,struktur_sumber,kolom_diimpor,kolom_dikecualikan)
 SELECT b.id,c.tabel,c.jumlah_sumber,c.jumlah_diimpor,c.kelompok,c.keputusan,c.struktur,c.kolom,c.dikecualikan
 FROM source_coverage c CROSS JOIN batch b
ON CONFLICT(batch_impor_id,tabel_sumber) DO UPDATE SET jumlah_sumber=EXCLUDED.jumlah_sumber,
 jumlah_diimpor=EXCLUDED.jumlah_diimpor,struktur_sumber=EXCLUDED.struktur_sumber,
 kolom_diimpor=EXCLUDED.kolom_diimpor,kolom_dikecualikan=EXCLUDED.kolom_dikecualikan;
UPDATE batch_impor SET total_baris=143159,baris_diterima=143159,baris_ditolak=0,diterapkan_pada=now()
 WHERE id=(SELECT id FROM batch);

UPDATE permohonan_layanan p SET
 tanggal_mulai_pengukuran=pg_temp.tanggal(s.data->>'attr_mulai_pengukuran'),
 tanggal_selesai_pengukuran=pg_temp.tanggal(s.data->>'attr_selesai_pengukuran'),
 tanggal_selesai_laporan=pg_temp.tanggal(s.data->>'attr_selesai_laporan'),
 tanggal_verifikasi=pg_temp.tanggal(s.data->>'attr_verifikasi'),
 tanggal_keluar_lab=pg_temp.tanggal(s.data->>'attr_keluar_lab'),
 tanggal_dibatalkan=pg_temp.tanggal(s.data->>'attr_tglbatalorderlab'),
 tahun_sumber=extract(year FROM p.tanggal_daftar)::integer
FROM source_rows s WHERE s.tabel='tb_pendaftarankalibrasi' AND p.sumber='SPARTA' AND p.id_sumber=s.id_sumber::text;

INSERT INTO pihak_layanan(sumber,tabel_sumber,id_sumber,jenis,nama,organisasi,email,telepon,alamat,kota,provinsi,
 kode_peserta,laboratorium_id,dihapus_di_sumber,batch_impor_id,baris_impor_id)
SELECT 'SPARTA',r.lembar_sumber,r.nomor_baris_sumber::text,
 CASE WHEN r.lembar_sumber='tb_pesertaup' THEN 'peserta_uji_profisiensi'
 WHEN EXISTS(SELECT 1 FROM aktivitas_layanan a WHERE a.id_aktor_sumber=r.nomor_baris_sumber::text) THEN 'personel' ELSE 'pelanggan' END,
 CASE WHEN r.lembar_sumber='tb_customer' THEN pg_temp.bersih(r.data_mentah->>'attr_name') END,
 pg_temp.bersih(r.data_mentah->>'attr_company'),pg_temp.bersih(r.data_mentah->>'attr_email'),
 pg_temp.bersih(r.data_mentah->>'attr_phone'),
 pg_temp.bersih(coalesce(r.data_mentah->>'attr_address',r.data_mentah->>'attr_jalan')),
 pg_temp.bersih(r.data_mentah->>'attr_kota'),pg_temp.bersih(r.data_mentah->>'attr_provinsi'),
 pg_temp.bersih(r.data_mentah->>'attr_nopesertaup'),l.id,
 pg_temp.bersih(r.data_mentah->>'attr_hapus') IS NOT NULL,r.batch_impor_id,r.id
FROM baris_impor r JOIN batch b ON b.id=r.batch_impor_id
LEFT JOIN laboratorium l ON l.slug=pg_temp.slug(r.data_mentah->>'attr_subbidang')
WHERE r.lembar_sumber IN('tb_customer','tb_pesertaup')
ON CONFLICT(sumber,tabel_sumber,id_sumber) DO UPDATE SET nama=EXCLUDED.nama,organisasi=EXCLUDED.organisasi,
 email=EXCLUDED.email,telepon=EXCLUDED.telepon,alamat=EXCLUDED.alamat,kota=EXCLUDED.kota,provinsi=EXCLUDED.provinsi,
 kode_peserta=EXCLUDED.kode_peserta,laboratorium_id=EXCLUDED.laboratorium_id,dihapus_di_sumber=EXCLUDED.dihapus_di_sumber,
 batch_impor_id=EXCLUDED.batch_impor_id,baris_impor_id=EXCLUDED.baris_impor_id;

WITH sources AS (
 SELECT s.*,CASE s.tabel WHEN 'tb_bahan_acuan' THEN 'bahan_acuan' WHEN 'tb_parameterup' THEN 'uji_profisiensi'
 ELSE 'pelatihan' END jenis,
 CASE s.tabel WHEN 'tb_pelatihan' THEN CASE left(s.data->>'attr_lab',1)
 WHEN 'A' THEN 'suhu' WHEN 'B' THEN 'panjang' WHEN 'C' THEN 'kelistrikan' WHEN 'D' THEN 'massa'
 WHEN 'E' THEN 'akustik' WHEN 'F' THEN 'pr' WHEN 'G' THEN 'tf' WHEN 'J' THEN 'metkim' END
 ELSE s.data->>'attr_metrologi' END bidang
 FROM source_rows s WHERE s.tabel IN('tb_bahan_acuan','tb_parameterup','tb_pelatihan')
)
INSERT INTO katalog_layanan(sumber,id_sumber,jenis_layanan,tabel_sumber,tahun_sumber,kode_produk,parameter,
 laboratorium_id,bidang_sumber,nama,keterangan,biaya_saat_ini,aktif,batch_impor_id)
SELECT 'SPARTA',s.jenis||':'||s.id_sumber,s.jenis,s.tabel,pg_temp.tahun(s.data->>'attr_tahun'),
 pg_temp.bersih(coalesce(s.data->>'attr_nomor_seri',s.data->>'attr_kode')),
 pg_temp.bersih(coalesce(s.data->>'attr_analytes',s.data->>'attr_parameteruji')),
 l.id,pg_temp.bersih(s.bidang),coalesce(pg_temp.bersih(coalesce(s.data->>'attr_deskripsi',s.data->>'attr_name',s.data->>'attr_mataajar')),s.jenis||' #'||s.id_sumber),
 pg_temp.bersih(coalesce(s.data->>'attr_spesifikasi_detail',s.data->>'attr_bahanuji',s.data->>'attr_lab')),
 pg_temp.rupiah(coalesce(s.data->>'attr_harga',s.data->>'attr_biaya')),
 pg_temp.bersih(s.data->>'attr_hapus') IS NULL,b.id
FROM sources s CROSS JOIN batch b LEFT JOIN laboratorium l ON l.slug=pg_temp.slug(s.bidang)
ON CONFLICT(sumber,id_sumber) DO UPDATE SET jenis_layanan=EXCLUDED.jenis_layanan,tabel_sumber=EXCLUDED.tabel_sumber,
 tahun_sumber=EXCLUDED.tahun_sumber,kode_produk=EXCLUDED.kode_produk,parameter=EXCLUDED.parameter,
 laboratorium_id=EXCLUDED.laboratorium_id,bidang_sumber=EXCLUDED.bidang_sumber,nama=EXCLUDED.nama,
 keterangan=EXCLUDED.keterangan,biaya_saat_ini=EXCLUDED.biaya_saat_ini,aktif=EXCLUDED.aktif,batch_impor_id=EXCLUDED.batch_impor_id;

WITH sources AS (
 SELECT s.*,CASE s.tabel WHEN 'tb_bahan_acuan_datapesanan' THEN 'bahan_acuan'
 WHEN 'tb_pendaftaranup' THEN 'uji_profisiensi' ELSE 'pelatihan' END jenis,
 CASE s.tabel WHEN 'tb_bahan_acuan_datapesanan' THEN 'kimia'
 WHEN 'tb_pendaftaranup' THEN pg_temp.bersih(s.data->>'attr_metrologi') ELSE NULL END bidang
 FROM source_rows s WHERE s.tabel IN('tb_bahan_acuan_datapesanan','tb_pendaftaranup','tb_pendaftaranpelatihan')
)
INSERT INTO permohonan_layanan(sumber,id_sumber,jenis_layanan,tabel_sumber,tahun_sumber,laboratorium_id,bidang_sumber,
 nomor_pesanan,nomor_registrasi,email_pemohon,nama_pemilik,alamat_pemilik,parameter,status_sumber,
 tanggal_daftar,harga_estimasi_rupiah,dihapus_di_sumber,batch_impor_id)
SELECT 'SPARTA',s.jenis||':'||s.id_sumber,s.jenis,s.tabel,
 coalesce(pg_temp.tahun(s.data->>'attr_tahun'),extract(year FROM pg_temp.tanggal(s.data->>'attr_tgl_pesan'))::integer),
 l.id,s.bidang,pg_temp.bersih(s.data->>'id_pesanan'),pg_temp.bersih(coalesce(s.data->>'attr_nopesertaup',s.data->>'attr_urut')),
 pg_temp.bersih(s.data->>'attr_email'),pg_temp.bersih(coalesce(s.data->>'attr_penerima',s.data->>'attr_name')),
 pg_temp.bersih(s.data->>'attr_alamat'),pg_temp.bersih(coalesce(s.data->>'attr_bahanuji',s.data->>'mata_pelatihan')),
 pg_temp.bersih(s.data->>'attr_status'),pg_temp.tanggal(s.data->>'attr_tgl_pesan'),
 pg_temp.rupiah(coalesce(s.data->>'attr_total_harga',s.data->>'attr_estimasibiaya')),
 pg_temp.bersih(s.data->>'attr_hapus') IS NOT NULL,b.id
FROM sources s CROSS JOIN batch b LEFT JOIN laboratorium l ON l.slug=pg_temp.slug(s.bidang)
ON CONFLICT(sumber,id_sumber) DO UPDATE SET jenis_layanan=EXCLUDED.jenis_layanan,tabel_sumber=EXCLUDED.tabel_sumber,
 tahun_sumber=EXCLUDED.tahun_sumber,laboratorium_id=EXCLUDED.laboratorium_id,bidang_sumber=EXCLUDED.bidang_sumber,
 nomor_pesanan=EXCLUDED.nomor_pesanan,nomor_registrasi=EXCLUDED.nomor_registrasi,email_pemohon=EXCLUDED.email_pemohon,
 nama_pemilik=EXCLUDED.nama_pemilik,alamat_pemilik=EXCLUDED.alamat_pemilik,parameter=EXCLUDED.parameter,
 status_sumber=EXCLUDED.status_sumber,tanggal_daftar=EXCLUDED.tanggal_daftar,harga_estimasi_rupiah=EXCLUDED.harga_estimasi_rupiah,
 dihapus_di_sumber=EXCLUDED.dihapus_di_sumber,batch_impor_id=EXCLUDED.batch_impor_id;

UPDATE permohonan_layanan p SET katalog_layanan_id=k.id,laboratorium_id=k.laboratorium_id,
 bidang_sumber=k.bidang_sumber,tahun_sumber=k.tahun_sumber
FROM (SELECT kode_produk,min(id::text)::uuid AS id FROM katalog_layanan
 WHERE tabel_sumber='tb_pelatihan' AND sumber='SPARTA' GROUP BY kode_produk HAVING count(*)=1) unique_k
JOIN katalog_layanan k ON k.id=unique_k.id
WHERE p.sumber='SPARTA' AND p.jenis_layanan='pelatihan' AND p.parameter=unique_k.kode_produk;

INSERT INTO aktivitas_layanan(sumber,tabel_sumber,id_sumber,id_permohonan_sumber,permohonan_id,jenis,
 tanggal_kejadian,tanggal_bayar,jumlah_rupiah,kode_tagihan,urutan_tagihan,status_kaitan,dihapus_di_sumber,batch_impor_id)
SELECT 'SPARTA',s.tabel,s.id_sumber::text,pg_temp.bersih(s.data->>'id_pesanan'),p.id,'tagihan',
 pg_temp.tanggal(s.data->>'attr_tanggal_tagih'),pg_temp.tanggal(s.data->>'attr_tanggal_bayar'),
 pg_temp.rupiah(s.data->>'attr_harga_final'),pg_temp.bersih(s.data->>'attr_kode_billing'),
 pg_temp.angka(s.data->>'attr_tagihan_ke')::integer,CASE WHEN p.id IS NULL THEN 'unmatched' ELSE 'linked' END,
 pg_temp.bersih(s.data->>'attr_hapus') IS NOT NULL,b.id
FROM source_rows s CROSS JOIN batch b
LEFT JOIN permohonan_layanan p ON p.sumber='SPARTA' AND p.jenis_layanan='bahan_acuan'
 AND p.nomor_pesanan=pg_temp.bersih(s.data->>'id_pesanan')
WHERE s.tabel='tb_bahan_acuan_billing'
ON CONFLICT(sumber,tabel_sumber,id_sumber) DO UPDATE SET permohonan_id=EXCLUDED.permohonan_id,
 tanggal_kejadian=EXCLUDED.tanggal_kejadian,tanggal_bayar=EXCLUDED.tanggal_bayar,jumlah_rupiah=EXCLUDED.jumlah_rupiah,
 kode_tagihan=EXCLUDED.kode_tagihan,urutan_tagihan=EXCLUDED.urutan_tagihan,status_kaitan=EXCLUDED.status_kaitan,
 dihapus_di_sumber=EXCLUDED.dihapus_di_sumber,batch_impor_id=EXCLUDED.batch_impor_id;

-- Only validated, unique identities are joined. UP catalogue names/codes and
-- historical detail parents are unresolved, and are never forced by numeric coincidence.
WITH details AS (
 SELECT r.*,CASE r.lembar_sumber WHEN 'tb_bahan_acuan_datapesanan_detail' THEN 'bahan_acuan'
 WHEN 'tb_namapendaftarpelatihan' THEN 'peserta_pelatihan' ELSE 'parameter_uji_profisiensi' END jenis,
 CASE r.lembar_sumber WHEN 'tb_bahan_acuan_datapesanan_detail' THEN pg_temp.bersih(r.data_mentah->>'id_pesanan')
 WHEN 'tb_namapendaftarpelatihan' THEN pg_temp.bersih(r.data_mentah->>'attr_urut')
 ELSE pg_temp.bersih(r.data_mentah->>'id_pendaftaranup') END induk
 FROM baris_impor r JOIN batch b ON b.id=r.batch_impor_id
 WHERE r.lembar_sumber IN('tb_bahan_acuan_datapesanan_detail','tb_namapendaftarpelatihan','tb_pendaftaranup_detil')
)
INSERT INTO rincian_layanan(sumber,tabel_sumber,id_sumber,jenis,id_induk_sumber,permohonan_id,katalog_layanan_id,
 nama,parameter,jumlah,harga_rupiah,subtotal_rupiah,status_kaitan,batch_impor_id,baris_impor_id)
SELECT 'SPARTA',r.lembar_sumber,r.nomor_baris_sumber::text,r.jenis,r.induk,p.id,k.id,
 pg_temp.bersih(coalesce(r.data_mentah->>'attr_deskripsi',r.data_mentah->>'attr_nama')),
 pg_temp.bersih(coalesce(r.data_mentah->>'attr_parameteruji',r.data_mentah->>'attr_spesifikasi_detail')),
 pg_temp.angka(r.data_mentah->>'attr_jumlah'),pg_temp.rupiah(r.data_mentah->>'attr_harga'),
 pg_temp.rupiah(r.data_mentah->>'attr_subtotal_harga'),
 CASE WHEN r.lembar_sumber='tb_pendaftaranup_detil' THEN 'unverified'
 WHEN p.id IS NULL THEN 'unmatched' ELSE 'matched' END,r.batch_impor_id,r.id
FROM details r
LEFT JOIN LATERAL(SELECT min(x.id::text)::uuid id FROM permohonan_layanan x WHERE x.sumber='SPARTA' AND (
 (r.jenis='bahan_acuan' AND x.jenis_layanan='bahan_acuan' AND x.nomor_pesanan=r.induk) OR
 (r.jenis='peserta_pelatihan' AND x.jenis_layanan='pelatihan' AND x.nomor_registrasi=r.induk)) HAVING count(*)=1) p ON true
LEFT JOIN LATERAL(SELECT min(x.id::text)::uuid id FROM katalog_layanan x
 WHERE r.jenis='bahan_acuan' AND x.sumber='SPARTA' AND x.jenis_layanan='bahan_acuan'
 AND x.kode_produk=pg_temp.bersih(r.data_mentah->>'attr_nomor_seri') HAVING count(*)=1) k ON true
ON CONFLICT(sumber,tabel_sumber,id_sumber) DO UPDATE SET permohonan_id=EXCLUDED.permohonan_id,
 katalog_layanan_id=EXCLUDED.katalog_layanan_id,nama=EXCLUDED.nama,parameter=EXCLUDED.parameter,jumlah=EXCLUDED.jumlah,
 harga_rupiah=EXCLUDED.harga_rupiah,subtotal_rupiah=EXCLUDED.subtotal_rupiah,status_kaitan=EXCLUDED.status_kaitan,
 batch_impor_id=EXCLUDED.batch_impor_id,baris_impor_id=EXCLUDED.baris_impor_id;

INSERT INTO rincian_layanan(sumber,tabel_sumber,id_sumber,jenis,id_induk_sumber,katalog_layanan_id,
 nama,parameter,jumlah,status_kaitan,batch_impor_id,baris_impor_id)
SELECT 'SPARTA',r.lembar_sumber,r.nomor_baris_sumber::text,
 CASE r.lembar_sumber WHEN 'tb_parameterup_uji' THEN 'parameter_skema_uji' ELSE 'jadwal_pelatihan' END,
 coalesce(r.data_mentah->>'id_parameterup',r.data_mentah->>'id_pelatihan'),k.id,
 pg_temp.bersih(r.data_mentah->>'attr_tanggal'),pg_temp.bersih(r.data_mentah->>'attr_parameteruji'),
 pg_temp.angka(r.data_mentah->>'attr_jumlah'),CASE WHEN k.id IS NULL THEN 'unmatched' ELSE 'matched_catalogue' END,
 r.batch_impor_id,r.id
FROM baris_impor r JOIN batch b ON b.id=r.batch_impor_id
LEFT JOIN katalog_layanan k ON k.sumber='SPARTA' AND k.id_sumber=CASE r.lembar_sumber
 WHEN 'tb_parameterup_uji' THEN 'uji_profisiensi:'||(r.data_mentah->>'id_parameterup')
 ELSE 'pelatihan:'||(r.data_mentah->>'id_pelatihan') END
WHERE r.lembar_sumber IN('tb_parameterup_uji','tb_pelatihan_detil')
ON CONFLICT(sumber,tabel_sumber,id_sumber) DO UPDATE SET katalog_layanan_id=EXCLUDED.katalog_layanan_id,
 nama=EXCLUDED.nama,parameter=EXCLUDED.parameter,jumlah=EXCLUDED.jumlah,status_kaitan=EXCLUDED.status_kaitan,
 batch_impor_id=EXCLUDED.batch_impor_id,baris_impor_id=EXCLUDED.baris_impor_id;

DO $$ BEGIN
 IF (SELECT count(*) FROM baris_impor r JOIN batch b ON b.id=r.batch_impor_id)<>143159
 OR (SELECT count(*) FROM cakupan_impor c JOIN batch b ON b.id=c.batch_impor_id)<>95
 OR (SELECT count(*) FROM permohonan_layanan WHERE jenis_layanan='kalibrasi')<>21088
 OR (SELECT count(*) FROM permohonan_layanan WHERE tabel_sumber='tb_bahan_acuan_datapesanan')<>29
 OR (SELECT count(*) FROM permohonan_layanan WHERE tabel_sumber='tb_pendaftaranup')<>484
 OR (SELECT count(*) FROM permohonan_layanan WHERE tabel_sumber='tb_pendaftaranpelatihan')<>32
 OR (SELECT count(*) FROM pihak_layanan WHERE tabel_sumber='tb_customer')<>2077
 OR (SELECT count(*) FROM pihak_layanan WHERE tabel_sumber='tb_pesertaup')<>381
 OR (SELECT count(*) FROM rincian_layanan)<>351
 OR (SELECT count(*) FROM aktivitas_layanan WHERE tabel_sumber='tb_bahan_acuan_billing')<>23
 THEN RAISE EXCEPTION 'Normalized row count mismatch'; END IF;
 IF (SELECT users_hash FROM baseline) IS DISTINCT FROM (SELECT md5(string_agg(row_to_json(u)::text,'|' ORDER BY id)) FROM pengguna u)
 OR (SELECT grants_hash FROM baseline) IS DISTINCT FROM (SELECT md5(string_agg(row_to_json(g)::text,'|' ORDER BY id)) FROM hak_akses g)
 OR (SELECT certificates_hash FROM baseline) IS DISTINCT FROM (SELECT md5(string_agg(row_to_json(f)::text,'|' ORDER BY nomor_sertifikat)) FROM fakta_sertifikat f)
 OR (SELECT events_hash FROM baseline) IS DISTINCT FROM (SELECT md5(string_agg(row_to_json(a)::text,'|' ORDER BY id))
 FROM aktivitas_layanan a WHERE tabel_sumber<>'tb_bahan_acuan_billing')
 THEN RAISE EXCEPTION 'Existing authentication, certificate or event records changed'; END IF;
END $$;
COMMIT;
