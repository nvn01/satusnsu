-- Trusted application projection only. Source SQL is never executed.
CREATE OR REPLACE FUNCTION pg_temp.bersih(v text) RETURNS text
LANGUAGE sql IMMUTABLE AS $fn$
  SELECT CASE WHEN btrim(coalesce(v,''))='' OR upper(btrim(v))='NULL'
    THEN NULL ELSE btrim(v) END
$fn$;

CREATE OR REPLACE FUNCTION pg_temp.tanggal(v text) RETURNS date
LANGUAGE plpgsql IMMUTABLE AS $fn$
DECLARE normalized text := pg_temp.bersih(v);
BEGIN
  IF normalized IS NULL OR normalized !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}($|[ T])' THEN
    RETURN NULL;
  END IF;
  RETURN left(normalized,10)::date;
EXCEPTION WHEN others THEN RETURN NULL;
END
$fn$;

CREATE OR REPLACE FUNCTION pg_temp.rupiah(v text) RETURNS bigint
LANGUAGE plpgsql IMMUTABLE AS $fn$
DECLARE normalized text := pg_temp.bersih(v);
DECLARE amount bigint;
BEGIN
  IF normalized IS NULL OR NOT (
    normalized ~ '^[0-9]+$' OR normalized ~ '^Rp[.] ?[0-9.]+,-$'
  ) THEN RETURN NULL; END IF;
  amount := regexp_replace(normalized,'[^0-9]','','g')::bigint;
  IF amount <> 0 AND amount < 1000 THEN RETURN NULL; END IF;
  RETURN amount;
EXCEPTION WHEN others THEN RETURN NULL;
END
$fn$;


-- Resolve the small alias dimension once, rather than querying its mapping for
-- every row/laboratory pair in a large source snapshot.
CREATE TEMP TABLE resolved_labs ON COMMIT DROP AS
WITH aliases AS (
  SELECT DISTINCT lower(btrim(v.alias)) alias
  FROM source_rows s
  CROSS JOIN LATERAL (VALUES (s.data->>'attr_kode_lab'),(s.data->>'attr_tipe_lab'),
    (s.data->>'attr_subbidang'),(s.data->>'attr_metrologi')) v(alias)
  WHERE NULLIF(btrim(v.alias),'') IS NOT NULL
  UNION SELECT unnest(ARRAY['massa','panjang','akustik','suhu','pr','kelistrikan','tf','metkim','kimia'])
)
SELECT alias,admin_sparta_lab(alias,(SELECT mapping_revision FROM candidate_settings)) id FROM aliases;
CREATE UNIQUE INDEX resolved_labs_alias ON resolved_labs(alias);
ANALYZE resolved_labs;
WITH source AS (
  SELECT r.*, lower(pg_temp.bersih(r.data_mentah->>'attr_kode_lab')) AS bidang
  FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
  WHERE b.id=(SELECT id FROM batch)
    AND r.lembar_sumber='tb_alat_order'
)
INSERT INTO katalog_layanan (
  sumber,id_sumber,laboratorium_id,bidang_sumber,nama,keterangan,
  biaya_saat_ini,aktif,batch_impor_id
)
SELECT 'SPARTA', r.nomor_baris_sumber::text, l.id, r.bidang,
  pg_temp.bersih(r.data_mentah->>'attr_nama_alat'),
  pg_temp.bersih(r.data_mentah->>'attr_keterangan'),
  pg_temp.rupiah(r.data_mentah->>'attr_biaya'),
  pg_temp.bersih(r.data_mentah->>'attr_hapus') IS NULL,
  r.batch_impor_id
FROM source r
LEFT JOIN resolved_labs l ON l.alias=lower(btrim(r.bidang))
WHERE pg_temp.bersih(r.data_mentah->>'attr_nama_alat') IS NOT NULL
ON CONFLICT (sumber,id_sumber) DO UPDATE SET
  laboratorium_id=EXCLUDED.laboratorium_id,
  bidang_sumber=EXCLUDED.bidang_sumber,
  nama=EXCLUDED.nama,
  keterangan=EXCLUDED.keterangan,
  biaya_saat_ini=EXCLUDED.biaya_saat_ini,
  aktif=EXCLUDED.aktif,
  batch_impor_id=EXCLUDED.batch_impor_id;

ANALYZE katalog_layanan;
WITH source AS (
  SELECT r.*,
    lower(pg_temp.bersih(r.data_mentah->>'attr_tipe_lab')) AS bidang,
    pg_temp.bersih(r.data_mentah->>'attr_nosertifikat') AS nomor_sertifikat,
    pg_temp.bersih(r.data_mentah->>'attr_status') AS status_sumber
  FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
  WHERE b.id=(SELECT id FROM batch)
    AND r.lembar_sumber='tb_pendaftarankalibrasi'
)
INSERT INTO permohonan_layanan (
  sumber,id_sumber,jenis_layanan,laboratorium_id,bidang_sumber,katalog_layanan_id,
  nomor_pesanan,nomor_registrasi,nomor_sertifikat_sumber,email_pemohon,
  nama_pemilik,alamat_pemilik,nama_alat,merek,model,nomor_seri,parameter,
  status_sumber,status_analitik,tanggal_daftar,tanggal_pengesahan_sumber,
  tanggal_terima_upk,tanggal_terima_lab,target_selesai,insitu,rincian_pnbp_sumber,
  harga_estimasi_rupiah,dihapus_di_sumber,batch_impor_id
)
SELECT 'SPARTA',r.nomor_baris_sumber::text,'kalibrasi',l.id,r.bidang,k.id,
  pg_temp.bersih(r.data_mentah->>'attr_noorder'),
  pg_temp.bersih(r.data_mentah->>'attr_urut'),r.nomor_sertifikat,
  pg_temp.bersih(r.data_mentah->>'attr_email'),
  pg_temp.bersih(r.data_mentah->>'attr_nama'),
  pg_temp.bersih(r.data_mentah->>'attr_alamat'),
  pg_temp.bersih(r.data_mentah->>'attr_nama_alat_sertifikat'),
  pg_temp.bersih(r.data_mentah->>'attr_merk'),
  pg_temp.bersih(r.data_mentah->>'attr_model'),
  pg_temp.bersih(r.data_mentah->>'attr_noseri'),
  pg_temp.bersih(r.data_mentah->>'attr_parameter'),
  r.status_sumber,
  CASE WHEN r.nomor_sertifikat IS NOT NULL THEN 'bersertifikat'
       WHEN r.status_sumber ILIKE '%batal%' THEN 'dibatalkan'
       WHEN r.status_sumber ILIKE '%tolak%' THEN 'ditolak'
       WHEN r.status_sumber IS NULL THEN 'tidak_diketahui'
       ELSE 'diproses' END,
  pg_temp.tanggal(r.data_mentah->>'attr_tanggal_daftar'),
  pg_temp.tanggal(r.data_mentah->>'attr_pengesahan'),
  pg_temp.tanggal(r.data_mentah->>'attr_diterima_upk'),
  pg_temp.tanggal(r.data_mentah->>'attr_diterima_lab'),
  pg_temp.tanggal(r.data_mentah->>'attr_target'),
  CASE WHEN pg_temp.bersih(r.data_mentah->>'attr_insitu') IN ('insitu','insitu-a')
       THEN true ELSE NULL END,
  pg_temp.bersih(r.data_mentah->>'attr_kode_pnbp'),
  pg_temp.rupiah(r.data_mentah->>'attr_harga'),
  pg_temp.bersih(r.data_mentah->>'attr_hapus') IS NOT NULL,
  r.batch_impor_id
FROM source r
LEFT JOIN resolved_labs l ON l.alias=lower(btrim(r.bidang))
LEFT JOIN katalog_layanan k ON k.sumber='SPARTA'
  AND k.id_sumber=pg_temp.bersih(r.data_mentah->>'id_alat_order')
ON CONFLICT (sumber,id_sumber) DO UPDATE SET
  laboratorium_id=EXCLUDED.laboratorium_id,
  bidang_sumber=EXCLUDED.bidang_sumber,
  katalog_layanan_id=EXCLUDED.katalog_layanan_id,
  nomor_pesanan=EXCLUDED.nomor_pesanan,
  nomor_registrasi=EXCLUDED.nomor_registrasi,
  nomor_sertifikat_sumber=EXCLUDED.nomor_sertifikat_sumber,
  email_pemohon=EXCLUDED.email_pemohon,
  nama_pemilik=EXCLUDED.nama_pemilik,
  alamat_pemilik=EXCLUDED.alamat_pemilik,
  nama_alat=EXCLUDED.nama_alat,
  merek=EXCLUDED.merek,
  model=EXCLUDED.model,
  nomor_seri=EXCLUDED.nomor_seri,
  parameter=EXCLUDED.parameter,
  status_sumber=EXCLUDED.status_sumber,
  kode_status_sumber=NULL,
  tanggal_konfirmasi_pendaftaran=NULL,
  tanggal_penyeliaan=NULL,
  tanggal_draft_sertifikat=NULL,
  tanggal_persetujuan=NULL,
  tanggal_serah_alat=NULL,
  status_analitik=EXCLUDED.status_analitik,
  tanggal_daftar=EXCLUDED.tanggal_daftar,
  tanggal_pengesahan_sumber=EXCLUDED.tanggal_pengesahan_sumber,
  tanggal_terima_upk=EXCLUDED.tanggal_terima_upk,
  tanggal_terima_lab=EXCLUDED.tanggal_terima_lab,
  target_selesai=EXCLUDED.target_selesai,
  insitu=EXCLUDED.insitu,
  rincian_pnbp_sumber=EXCLUDED.rincian_pnbp_sumber,
  harga_estimasi_rupiah=EXCLUDED.harga_estimasi_rupiah,
  dihapus_di_sumber=EXCLUDED.dihapus_di_sumber,
  batch_impor_id=EXCLUDED.batch_impor_id,
  diperbarui_pada=now();

ANALYZE katalog_layanan;
ANALYZE permohonan_layanan;
WITH source AS (
  SELECT r.*,
    CASE r.lembar_sumber
      WHEN 'tb_pendaftarankalibrasi_billing' THEN pg_temp.bersih(r.data_mentah->>'id_pendaftarankalibrasi')
      WHEN 'tb_sertifikat_revisi' THEN pg_temp.bersih(r.data_mentah->>'id_pendaftarankalibrasi')
      ELSE pg_temp.bersih(r.data_mentah->>'id_pendaftarankalibrasi_detil')
    END AS id_induk,
    CASE r.lembar_sumber
      WHEN 'tb_pelaksanaankalibrasi_staf' THEN 'pelaksana'
      WHEN 'tb_pelaksanaankalibrasi_penyelia' THEN 'penyelia'
      WHEN 'tb_pendaftarankalibrasi_billing' THEN 'tagihan'
      WHEN 'tb_pendaftarankalibrasi_target' THEN 'target_selesai'
      WHEN 'tb_pendaftarankalibrasi_terima_alat' THEN 'target_terima_alat'
      WHEN 'tb_sertifikat_revisi' THEN 'revisi_sertifikat'
    END AS jenis_kejadian
  FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
  WHERE b.id=(SELECT id FROM batch)
    AND r.lembar_sumber IN (
      'tb_pelaksanaankalibrasi_staf','tb_pelaksanaankalibrasi_penyelia',
      'tb_pendaftarankalibrasi_billing','tb_pendaftarankalibrasi_target',
      'tb_pendaftarankalibrasi_terima_alat','tb_sertifikat_revisi'
    )
)
INSERT INTO aktivitas_layanan (
  sumber,tabel_sumber,id_sumber,id_permohonan_sumber,permohonan_id,jenis,
  id_aktor_sumber,nama_aktor,tanggal_kejadian,tanggal_mulai,tanggal_selesai,
  tanggal_laporan,tanggal_target_lama,tanggal_target_baru,tanggal_bayar,
  jumlah_rupiah,kode_tagihan,urutan_tagihan,alasan,status_sumber,
  status_kaitan,dihapus_di_sumber,batch_impor_id
)
SELECT 'SPARTA',r.lembar_sumber,r.nomor_baris_sumber::text,r.id_induk,p.id,r.jenis_kejadian,
  CASE WHEN r.jenis_kejadian IN ('pelaksana','penyelia')
       THEN pg_temp.bersih(r.data_mentah->>'id_customer') END,
  pg_temp.bersih(actor.data->>'attr_name'),
  pg_temp.tanggal(CASE r.jenis_kejadian
    WHEN 'pelaksana' THEN r.data_mentah->>'tanggal_mulai'
    WHEN 'penyelia' THEN r.data_mentah->>'tanggal_penyeliaan'
    WHEN 'tagihan' THEN r.data_mentah->>'attr_tanggal_tagih'
    WHEN 'target_selesai' THEN r.data_mentah->>'attr_perubahan'
    WHEN 'target_terima_alat' THEN r.data_mentah->>'attr_perubahan'
    WHEN 'revisi_sertifikat' THEN r.data_mentah->>'attr_tanggal_revisi' END),
  CASE WHEN r.jenis_kejadian='pelaksana' THEN pg_temp.tanggal(r.data_mentah->>'tanggal_mulai') END,
  CASE WHEN r.jenis_kejadian='pelaksana' THEN pg_temp.tanggal(r.data_mentah->>'tanggal_selesai') END,
  CASE WHEN r.jenis_kejadian='pelaksana' THEN pg_temp.tanggal(r.data_mentah->>'tanggal_laporan') END,
  pg_temp.tanggal(CASE r.jenis_kejadian
    WHEN 'target_selesai' THEN r.data_mentah->>'attr_target_old'
    WHEN 'target_terima_alat' THEN r.data_mentah->>'attr_target_datang_alat1_old' END),
  pg_temp.tanggal(CASE r.jenis_kejadian
    WHEN 'target_selesai' THEN r.data_mentah->>'attr_target'
    WHEN 'target_terima_alat' THEN r.data_mentah->>'attr_target_datang_alat1' END),
  CASE WHEN r.jenis_kejadian='tagihan' THEN pg_temp.tanggal(r.data_mentah->>'attr_tanggal_bayar') END,
  CASE WHEN r.jenis_kejadian='tagihan' THEN pg_temp.rupiah(r.data_mentah->>'attr_harga_final') END,
  CASE WHEN r.jenis_kejadian='tagihan' THEN pg_temp.bersih(r.data_mentah->>'attr_kode_billing') END,
  CASE WHEN r.jenis_kejadian='tagihan' AND pg_temp.bersih(r.data_mentah->>'attr_tagihan_ke') ~ '^[0-9]+$'
       THEN (r.data_mentah->>'attr_tagihan_ke')::integer END,
  CASE WHEN r.jenis_kejadian IN ('target_selesai','target_terima_alat','revisi_sertifikat')
       THEN pg_temp.bersih(r.data_mentah->>'attr_alasan') END,
  CASE WHEN r.jenis_kejadian='revisi_sertifikat'
       THEN pg_temp.bersih(r.data_mentah->>'attr_setujui_direktur') END,
  CASE WHEN p.id IS NULL THEN 'unmatched' ELSE 'linked' END,
  CASE WHEN r.jenis_kejadian IN ('pelaksana','penyelia')
       THEN pg_temp.bersih(r.data_mentah->>'hapus') IS NOT NULL
       WHEN r.jenis_kejadian='tagihan'
       THEN pg_temp.bersih(r.data_mentah->>'attr_hapus') IS NOT NULL
       ELSE false END,
  r.batch_impor_id
FROM source r
LEFT JOIN permohonan_layanan p ON p.sumber='SPARTA' AND p.id_sumber=r.id_induk
LEFT JOIN source_rows actor ON actor.tabel='tb_customer'
  AND actor.id_sumber::text=pg_temp.bersih(r.data_mentah->>'id_customer')
ON CONFLICT (sumber,tabel_sumber,id_sumber) DO UPDATE SET
  id_permohonan_sumber=EXCLUDED.id_permohonan_sumber,
  permohonan_id=EXCLUDED.permohonan_id,
  jenis=EXCLUDED.jenis,
  id_aktor_sumber=EXCLUDED.id_aktor_sumber,
  nama_aktor=EXCLUDED.nama_aktor,
  tanggal_kejadian=EXCLUDED.tanggal_kejadian,
  tanggal_mulai=EXCLUDED.tanggal_mulai,
  tanggal_selesai=EXCLUDED.tanggal_selesai,
  tanggal_laporan=EXCLUDED.tanggal_laporan,
  tanggal_target_lama=EXCLUDED.tanggal_target_lama,
  tanggal_target_baru=EXCLUDED.tanggal_target_baru,
  tanggal_bayar=EXCLUDED.tanggal_bayar,
  jumlah_rupiah=EXCLUDED.jumlah_rupiah,
  kode_tagihan=EXCLUDED.kode_tagihan,
  urutan_tagihan=EXCLUDED.urutan_tagihan,
  alasan=EXCLUDED.alasan,
  status_sumber=EXCLUDED.status_sumber,
  status_kaitan=EXCLUDED.status_kaitan,
  dihapus_di_sumber=EXCLUDED.dihapus_di_sumber,
  batch_impor_id=EXCLUDED.batch_impor_id;


UPDATE katalog_layanan SET tabel_sumber='tb_alat_order',jenis_layanan='kalibrasi'
 WHERE sumber='SPARTA' AND id_sumber ~ '^[0-9]+$' AND batch_impor_id=(SELECT id FROM batch);
UPDATE permohonan_layanan SET tabel_sumber='tb_pendaftarankalibrasi',jenis_layanan='kalibrasi'
 WHERE sumber='SPARTA' AND id_sumber ~ '^[0-9]+$' AND batch_impor_id=(SELECT id FROM batch);
CREATE OR REPLACE FUNCTION pg_temp.bersih(v text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
 SELECT CASE WHEN btrim(coalesce(v,''))='' OR upper(btrim(v))='NULL' THEN NULL ELSE btrim(v) END $$;
CREATE OR REPLACE FUNCTION pg_temp.tanggal(v text) RETURNS date LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF pg_temp.bersih(v) !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}($|[ T])' THEN RETURN NULL; END IF;
 RETURN left(pg_temp.bersih(v),10)::date;
EXCEPTION WHEN others THEN RETURN NULL; END $$;
CREATE OR REPLACE FUNCTION pg_temp.angka(v text) RETURNS numeric LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF pg_temp.bersih(v) !~ '^[0-9]+([.,][0-9]+)?$' THEN RETURN NULL; END IF;
 RETURN replace(pg_temp.bersih(v),',','.')::numeric;
EXCEPTION WHEN others THEN RETURN NULL; END $$;
CREATE OR REPLACE FUNCTION pg_temp.rupiah(v text) RETURNS bigint LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF pg_temp.bersih(v) !~ '^(Rp[.]? *)?[0-9]+([.][0-9]{3})*(,-)?$' THEN RETURN NULL; END IF;
 RETURN regexp_replace(pg_temp.bersih(v),'[^0-9]','','g')::bigint;
EXCEPTION WHEN others THEN RETURN NULL; END $$;
CREATE OR REPLACE FUNCTION pg_temp.tahun(v text) RETURNS integer LANGUAGE sql IMMUTABLE AS $$
 SELECT CASE WHEN pg_temp.bersih(v) ~ '^(19|20)[0-9]{2}$' THEN v::integer END $$;
CREATE OR REPLACE FUNCTION pg_temp.slug(v text) RETURNS text LANGUAGE sql IMMUTABLE AS $$ SELECT CASE lower(pg_temp.bersih(v))
 WHEN 'massa' THEN 'lab-massa' WHEN 'panjang' THEN 'lab-panjang' WHEN 'akustik' THEN 'lab-akustik-vibrasi'
 WHEN 'suhu' THEN 'lab-suhu' WHEN 'pr' THEN 'lab-fotometri-radiometri' WHEN 'kelistrikan' THEN 'lab-kelistrikan'
 WHEN 'waktu&frekuensi' THEN 'lab-waktu-frekuensi' WHEN 'tf' THEN 'lab-waktu-frekuensi'
 WHEN 'radiasipengion' THEN 'lab-radiasi-pengion' WHEN 'metkim' THEN 'lab-kimia'
 WHEN 'kimia' THEN 'lab-kimia' WHEN 'biologi' THEN 'lab-biologi' END $$;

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
LEFT JOIN resolved_labs l ON l.alias=lower(btrim(r.data_mentah->>'attr_subbidang'))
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
FROM sources s CROSS JOIN batch b LEFT JOIN resolved_labs l ON l.alias=lower(btrim(s.bidang))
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
FROM sources s CROSS JOIN batch b LEFT JOIN resolved_labs l ON l.alias=lower(btrim(s.bidang))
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

UPDATE katalog_layanan t SET ada_di_snapshot=EXISTS(SELECT 1 FROM source_rows r WHERE r.tabel=t.tabel_sumber AND r.id_sumber::text=CASE WHEN t.id_sumber LIKE '%:%' THEN split_part(t.id_sumber,':',2) ELSE t.id_sumber END) WHERE t.sumber='SPARTA';
UPDATE permohonan_layanan t SET ada_di_snapshot=EXISTS(SELECT 1 FROM source_rows r WHERE r.tabel=t.tabel_sumber AND r.id_sumber::text=CASE WHEN t.id_sumber LIKE '%:%' THEN split_part(t.id_sumber,':',2) ELSE t.id_sumber END) WHERE t.sumber='SPARTA';
UPDATE aktivitas_layanan t SET ada_di_snapshot=EXISTS(SELECT 1 FROM source_rows r WHERE r.tabel=t.tabel_sumber AND r.id_sumber::text=t.id_sumber) WHERE t.sumber='SPARTA';
UPDATE pihak_layanan t SET ada_di_snapshot=EXISTS(SELECT 1 FROM source_rows r WHERE r.tabel=t.tabel_sumber AND r.id_sumber::text=t.id_sumber) WHERE t.sumber='SPARTA';
UPDATE rincian_layanan t SET ada_di_snapshot=EXISTS(SELECT 1 FROM source_rows r WHERE r.tabel=t.tabel_sumber AND r.id_sumber::text=t.id_sumber) WHERE t.sumber='SPARTA';
