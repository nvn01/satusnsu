-- A source-neutral service grain. No source-system table is copied into the
-- application schema. Existing identity, access grants and sessions stay intact.

CREATE TABLE "katalog_layanan" (
  "id" UUID NOT NULL DEFAULT gen_random_uuid(),
  "sumber" VARCHAR(32) NOT NULL,
  "id_sumber" VARCHAR(128) NOT NULL,
  "laboratorium_id" UUID,
  "bidang_sumber" VARCHAR(64),
  "nama" TEXT NOT NULL,
  "keterangan" TEXT,
  "biaya_saat_ini" BIGINT,
  "aktif" BOOLEAN NOT NULL DEFAULT true,
  "import_batch_id" UUID NOT NULL,
  CONSTRAINT "katalog_layanan_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "katalog_layanan_sumber_id_sumber_key" UNIQUE ("sumber", "id_sumber"),
  CONSTRAINT "katalog_layanan_laboratorium_id_fkey" FOREIGN KEY ("laboratorium_id") REFERENCES "laboratories"("id") ON DELETE SET NULL,
  CONSTRAINT "katalog_layanan_import_batch_id_fkey" FOREIGN KEY ("import_batch_id") REFERENCES "import_batches"("id") ON DELETE RESTRICT
);

CREATE TABLE "permohonan_layanan" (
  "id" UUID NOT NULL DEFAULT gen_random_uuid(),
  "sumber" VARCHAR(32) NOT NULL,
  "id_sumber" VARCHAR(128) NOT NULL,
  "jenis_layanan" VARCHAR(64) NOT NULL,
  "laboratorium_id" UUID,
  "bidang_sumber" VARCHAR(64),
  "katalog_layanan_id" UUID,
  "no_order" VARCHAR(128),
  "no_registrasi" VARCHAR(128),
  "nomor_sertifikat_sumber" VARCHAR(128),
  "email_pemohon" TEXT,
  "nama_pemilik" TEXT,
  "alamat_pemilik" TEXT,
  "nama_alat" TEXT,
  "merek" TEXT,
  "model" TEXT,
  "nomor_seri" TEXT,
  "parameter" TEXT,
  "status_sumber" TEXT,
  "status_analitik" VARCHAR(32),
  "tanggal_daftar" DATE,
  "tanggal_pengesahan_sumber" DATE,
  "tanggal_terima_upk" DATE,
  "tanggal_terima_lab" DATE,
  "target_selesai" DATE,
  "insitu" BOOLEAN,
  "kode_pnbp" VARCHAR(64),
  "harga_estimasi_rupiah" BIGINT,
  "dihapus_di_sumber" BOOLEAN NOT NULL DEFAULT false,
  "import_batch_id" UUID NOT NULL,
  "dibuat_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
  "diperbarui_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
  CONSTRAINT "permohonan_layanan_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "permohonan_layanan_sumber_id_sumber_key" UNIQUE ("sumber", "id_sumber"),
  CONSTRAINT "permohonan_layanan_laboratorium_id_fkey" FOREIGN KEY ("laboratorium_id") REFERENCES "laboratories"("id") ON DELETE SET NULL,
  CONSTRAINT "permohonan_layanan_katalog_layanan_id_fkey" FOREIGN KEY ("katalog_layanan_id") REFERENCES "katalog_layanan"("id") ON DELETE SET NULL,
  CONSTRAINT "permohonan_layanan_import_batch_id_fkey" FOREIGN KEY ("import_batch_id") REFERENCES "import_batches"("id") ON DELETE RESTRICT
);
CREATE INDEX "permohonan_layanan_laboratorium_tanggal_idx" ON "permohonan_layanan"("laboratorium_id", "tanggal_daftar");
CREATE INDEX "permohonan_layanan_status_tanggal_idx" ON "permohonan_layanan"("status_analitik", "tanggal_daftar");
CREATE INDEX "permohonan_layanan_no_order_idx" ON "permohonan_layanan"("no_order");

CREATE TABLE "aktivitas_layanan" (
  "id" UUID NOT NULL DEFAULT gen_random_uuid(),
  "sumber" VARCHAR(32) NOT NULL,
  "tabel_sumber" VARCHAR(96) NOT NULL,
  "id_sumber" VARCHAR(128) NOT NULL,
  "id_permohonan_sumber" VARCHAR(128),
  "permohonan_id" UUID,
  "jenis" VARCHAR(32) NOT NULL,
  "id_aktor_sumber" VARCHAR(128),
  "nama_aktor" TEXT,
  "tanggal_kejadian" DATE,
  "tanggal_mulai" DATE,
  "tanggal_selesai" DATE,
  "tanggal_laporan" DATE,
  "tanggal_target_lama" DATE,
  "tanggal_target_baru" DATE,
  "tanggal_bayar" DATE,
  "jumlah_rupiah" BIGINT,
  "kode_billing" VARCHAR(128),
  "urutan_tagihan" INTEGER,
  "alasan" TEXT,
  "status_sumber" TEXT,
  "status_kaitan" VARCHAR(16) NOT NULL,
  "dihapus_di_sumber" BOOLEAN NOT NULL DEFAULT false,
  "import_batch_id" UUID NOT NULL,
  CONSTRAINT "aktivitas_layanan_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "aktivitas_layanan_sumber_tabel_id_key" UNIQUE ("sumber", "tabel_sumber", "id_sumber"),
  CONSTRAINT "aktivitas_layanan_status_kaitan_check" CHECK ("status_kaitan" IN ('linked', 'unmatched', 'ambiguous')),
  CONSTRAINT "aktivitas_layanan_permohonan_id_fkey" FOREIGN KEY ("permohonan_id") REFERENCES "permohonan_layanan"("id") ON DELETE SET NULL,
  CONSTRAINT "aktivitas_layanan_import_batch_id_fkey" FOREIGN KEY ("import_batch_id") REFERENCES "import_batches"("id") ON DELETE RESTRICT
);
CREATE INDEX "aktivitas_layanan_jenis_tanggal_idx" ON "aktivitas_layanan"("jenis", "tanggal_kejadian");
CREATE INDEX "aktivitas_layanan_permohonan_jenis_idx" ON "aktivitas_layanan"("permohonan_id", "jenis");

ALTER TABLE "certificate_facts" ADD COLUMN "permohonan_id" UUID;
CREATE UNIQUE INDEX "certificate_facts_permohonan_id_key" ON "certificate_facts"("permohonan_id");
ALTER TABLE "certificate_facts" ADD CONSTRAINT "certificate_facts_permohonan_id_fkey"
  FOREIGN KEY ("permohonan_id") REFERENCES "permohonan_layanan"("id") ON DELETE SET NULL;
