-- Additive schema expansion. Rollback leaves these unused nullable fields/tables
-- intact; removing them is a separate forward migration after data recovery.
ALTER TABLE permohonan_layanan
  ADD COLUMN tabel_sumber varchar(96), ADD COLUMN tahun_sumber integer,
  ADD COLUMN tanggal_mulai_pengukuran date, ADD COLUMN tanggal_selesai_pengukuran date,
  ADD COLUMN tanggal_selesai_laporan date, ADD COLUMN tanggal_verifikasi date,
  ADD COLUMN tanggal_keluar_lab date, ADD COLUMN tanggal_dibatalkan date;
ALTER TABLE katalog_layanan
  ADD COLUMN jenis_layanan varchar(64) NOT NULL DEFAULT 'kalibrasi',
  ADD COLUMN tabel_sumber varchar(96), ADD COLUMN tahun_sumber integer,
  ADD COLUMN kode_produk text, ADD COLUMN parameter text;

CREATE TABLE cakupan_impor (
  batch_impor_id uuid NOT NULL REFERENCES batch_impor(id) ON DELETE RESTRICT,
  tabel_sumber varchar(96) NOT NULL,
  jumlah_sumber integer NOT NULL CHECK (jumlah_sumber >= 0),
  jumlah_diimpor integer NOT NULL CHECK (jumlah_diimpor >= 0 AND jumlah_diimpor <= jumlah_sumber),
  kelompok text NOT NULL, keputusan varchar(32) NOT NULL,
  struktur_sumber jsonb NOT NULL, kolom_diimpor jsonb NOT NULL, kolom_dikecualikan jsonb NOT NULL,
  PRIMARY KEY (batch_impor_id,tabel_sumber)
);
CREATE TABLE pihak_layanan (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), sumber varchar(32) NOT NULL,
  tabel_sumber varchar(96) NOT NULL, id_sumber varchar(128) NOT NULL,
  jenis varchar(32) NOT NULL, nama text, organisasi text, email text, telepon text,
  alamat text, kota text, provinsi text, kode_peserta text,
  laboratorium_id uuid REFERENCES laboratorium(id) ON DELETE SET NULL,
  dihapus_di_sumber boolean NOT NULL DEFAULT false,
  batch_impor_id uuid NOT NULL REFERENCES batch_impor(id) ON DELETE RESTRICT,
  baris_impor_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX pihak_layanan_sumber_tabel_sumber_id_sumber_key ON pihak_layanan(sumber,tabel_sumber,id_sumber);
CREATE UNIQUE INDEX pihak_layanan_baris_impor_id_key ON pihak_layanan(baris_impor_id);
CREATE TABLE rincian_layanan (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), sumber varchar(32) NOT NULL,
  tabel_sumber varchar(96) NOT NULL, id_sumber varchar(128) NOT NULL,
  jenis varchar(64) NOT NULL, id_induk_sumber text,
  permohonan_id uuid REFERENCES permohonan_layanan(id) ON DELETE SET NULL,
  katalog_layanan_id uuid REFERENCES katalog_layanan(id) ON DELETE SET NULL,
  nama text, parameter text, jumlah decimal(18,6), harga_rupiah bigint, subtotal_rupiah bigint,
  status_kaitan varchar(32) NOT NULL,
  batch_impor_id uuid NOT NULL REFERENCES batch_impor(id) ON DELETE RESTRICT,
  baris_impor_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX rincian_layanan_sumber_tabel_sumber_id_sumber_key ON rincian_layanan(sumber,tabel_sumber,id_sumber);
CREATE UNIQUE INDEX rincian_layanan_baris_impor_id_key ON rincian_layanan(baris_impor_id);
CREATE INDEX rincian_layanan_permohonan_id_idx ON rincian_layanan(permohonan_id);
