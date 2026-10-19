-- Additive Sistu foundation. Existing records, users and source rows are retained.
BEGIN;
ALTER TABLE "alat_laboratorium" ALTER COLUMN "status" DROP NOT NULL, ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "alat_laboratorium"
 ADD COLUMN "status_rekaman" VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
 ADD COLUMN "revisi" INTEGER NOT NULL DEFAULT 0,
 ADD COLUMN "lingkup_penggunaan" TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
 ADD COLUMN "referensi_sumber" TEXT,
 ADD COLUMN "kunci_rekaman_sumber" TEXT,
 ADD CONSTRAINT "sistu_asset_state" CHECK ("status_rekaman" IN ('DRAFT','RECORDED','ARCHIVED')),
 ADD CONSTRAINT "sistu_asset_revision" CHECK ("revisi">=0);
CREATE UNIQUE INDEX "alat_laboratorium_laboratorium_id_kunci_rekaman_sumber_key" ON "alat_laboratorium"("laboratorium_id","kunci_rekaman_sumber");

ALTER TABLE "kalibrasi_alat" ALTER COLUMN "dikalibrasi_pada" DROP NOT NULL;
ALTER TABLE "kalibrasi_alat"
 ADD COLUMN "tahun_kalibrasi" INTEGER,
 ADD COLUMN "tahun_jatuh_tempo" INTEGER,
 ADD COLUMN "teks_jadwal_sumber" TEXT,
 ADD COLUMN "referensi_sumber" TEXT,
 ADD COLUMN "catatan" TEXT,
 ADD COLUMN "fungsi_pengukuran" TEXT,
 ADD CONSTRAINT "sistu_calibration_date_precision" CHECK (NOT ("dikalibrasi_pada" IS NOT NULL AND "tahun_kalibrasi" IS NOT NULL)),
 ADD CONSTRAINT "sistu_due_date_precision" CHECK (NOT ("jatuh_tempo_berikutnya" IS NOT NULL AND "tahun_jatuh_tempo" IS NOT NULL)),
 ADD CONSTRAINT "sistu_calibration_year" CHECK ("tahun_kalibrasi" BETWEEN 1900 AND 2200),
 ADD CONSTRAINT "sistu_due_year" CHECK ("tahun_jatuh_tempo" BETWEEN 1900 AND 2200);

CREATE TABLE "dokumen_laboratorium" (
 "id" UUID NOT NULL DEFAULT gen_random_uuid(), "laboratorium_id" UUID NOT NULL,
 "judul" TEXT NOT NULL, "kode_dokumen" TEXT, "jenis" VARCHAR(24) NOT NULL,
 "status_rekaman" VARCHAR(16) NOT NULL DEFAULT 'DRAFT', "revisi" INTEGER NOT NULL DEFAULT 0,
 "lingkup_penggunaan" TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[], "kunci_rekaman_sumber" TEXT,
 "catatan" TEXT, "dibuat_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 "diperbarui_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 CONSTRAINT "dokumen_laboratorium_pkey" PRIMARY KEY ("id"),
 CONSTRAINT "dokumen_laboratorium_laboratorium_id_fkey" FOREIGN KEY ("laboratorium_id") REFERENCES "laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "sistu_document_state" CHECK ("status_rekaman" IN ('DRAFT','RECORDED','ARCHIVED')),
 CONSTRAINT "sistu_document_kind" CHECK ("jenis" IN ('TEMPLATE','RECORD','REFERENCE','REPORT','APPROVAL')),
 CONSTRAINT "sistu_document_revision" CHECK ("revisi">=0)
);
CREATE UNIQUE INDEX "dokumen_laboratorium_laboratorium_id_kunci_rekaman_sumber_key" ON "dokumen_laboratorium"("laboratorium_id","kunci_rekaman_sumber");
CREATE INDEX "dokumen_laboratorium_laboratorium_id_status_rekaman_idx" ON "dokumen_laboratorium"("laboratorium_id","status_rekaman");

CREATE TABLE "versi_dokumen_laboratorium" (
 "id" UUID NOT NULL DEFAULT gen_random_uuid(), "dokumen_id" UUID NOT NULL, "urutan" INTEGER NOT NULL,
 "label_versi" TEXT, "tanggal_dokumen" DATE, "tahun_dokumen" INTEGER, "url_sumber" TEXT,
 "referensi_sumber" TEXT NOT NULL, "checksum_sha256" CHAR(64), "nama_berkas" TEXT,
 "lampiran_id" UUID, "dibuat_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 CONSTRAINT "versi_dokumen_laboratorium_pkey" PRIMARY KEY ("id"),
 CONSTRAINT "versi_dokumen_laboratorium_dokumen_id_fkey" FOREIGN KEY ("dokumen_id") REFERENCES "dokumen_laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "versi_dokumen_laboratorium_lampiran_id_fkey" FOREIGN KEY ("lampiran_id") REFERENCES "lampiran"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "sistu_document_date_precision" CHECK (NOT ("tanggal_dokumen" IS NOT NULL AND "tahun_dokumen" IS NOT NULL)),
 CONSTRAINT "sistu_document_year" CHECK ("tahun_dokumen" BETWEEN 1900 AND 2200),
 CONSTRAINT "sistu_version_evidence" CHECK ("lampiran_id" IS NOT NULL OR "url_sumber" IS NOT NULL),
 CONSTRAINT "sistu_version_positive" CHECK ("urutan">0)
);
CREATE UNIQUE INDEX "versi_dokumen_laboratorium_dokumen_id_urutan_key" ON "versi_dokumen_laboratorium"("dokumen_id","urutan");
CREATE TABLE "isi_berkas_sistu" (
 "lampiran_id" UUID NOT NULL, "isi" BYTEA NOT NULL,
 CONSTRAINT "isi_berkas_sistu_pkey" PRIMARY KEY ("lampiran_id"),
 CONSTRAINT "isi_berkas_sistu_lampiran_id_fkey" FOREIGN KEY ("lampiran_id") REFERENCES "lampiran"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "sistu_file_size" CHECK (octet_length("isi") BETWEEN 1 AND 8388608)
);
CREATE TABLE "dokumen_alat" (
 "alat_id" UUID NOT NULL, "dokumen_id" UUID NOT NULL, "dibuat_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 CONSTRAINT "dokumen_alat_pkey" PRIMARY KEY ("alat_id","dokumen_id"),
 CONSTRAINT "dokumen_alat_alat_id_fkey" FOREIGN KEY ("alat_id") REFERENCES "alat_laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "dokumen_alat_dokumen_id_fkey" FOREIGN KEY ("dokumen_id") REFERENCES "dokumen_laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE INDEX "dokumen_alat_dokumen_id_idx" ON "dokumen_alat"("dokumen_id");
CREATE TABLE "riwayat_sistu" (
 "id" UUID NOT NULL DEFAULT gen_random_uuid(), "laboratorium_id" UUID NOT NULL,
 "alat_id" UUID, "dokumen_id" UUID, "revisi" INTEGER NOT NULL, "jenis" VARCHAR(32) NOT NULL,
 "aktor_id" UUID, "id_permintaan" UUID NOT NULL, "hash_permintaan" CHAR(64) NOT NULL,
 "rekaman" JSONB NOT NULL, "dicatat_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
 CONSTRAINT "riwayat_sistu_pkey" PRIMARY KEY ("id"),
 CONSTRAINT "riwayat_sistu_laboratorium_id_fkey" FOREIGN KEY ("laboratorium_id") REFERENCES "laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "riwayat_sistu_alat_id_fkey" FOREIGN KEY ("alat_id") REFERENCES "alat_laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "riwayat_sistu_dokumen_id_fkey" FOREIGN KEY ("dokumen_id") REFERENCES "dokumen_laboratorium"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "riwayat_sistu_aktor_id_fkey" FOREIGN KEY ("aktor_id") REFERENCES "pengguna"("id") ON DELETE RESTRICT ON UPDATE CASCADE,
 CONSTRAINT "sistu_event_one_object" CHECK (("alat_id" IS NULL) <> ("dokumen_id" IS NULL)),
 CONSTRAINT "sistu_event_revision" CHECK ("revisi">0)
);
CREATE UNIQUE INDEX "riwayat_sistu_id_permintaan_key" ON "riwayat_sistu"("id_permintaan");
CREATE UNIQUE INDEX "riwayat_sistu_alat_id_revisi_key" ON "riwayat_sistu"("alat_id","revisi");
CREATE UNIQUE INDEX "riwayat_sistu_dokumen_id_revisi_key" ON "riwayat_sistu"("dokumen_id","revisi");
CREATE INDEX "riwayat_sistu_laboratorium_id_dicatat_pada_idx" ON "riwayat_sistu"("laboratorium_id","dicatat_pada");

CREATE FUNCTION sistu_immutable_evidence() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Sistu evidence is immutable; append a correction or new version'; END;
$$;
CREATE TRIGGER sistu_event_immutable BEFORE UPDATE OR DELETE ON "riwayat_sistu" FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_version_immutable BEFORE UPDATE OR DELETE ON "versi_dokumen_laboratorium" FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_content_immutable BEFORE UPDATE OR DELETE ON "isi_berkas_sistu" FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_calibration_immutable BEFORE UPDATE OR DELETE ON "kalibrasi_alat" FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();

CREATE FUNCTION sistu_same_lab() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE asset_lab UUID; document_lab UUID;
BEGIN
 IF TG_TABLE_NAME='dokumen_alat' THEN
  SELECT laboratorium_id INTO asset_lab FROM alat_laboratorium WHERE id=NEW.alat_id;
  SELECT laboratorium_id INTO document_lab FROM dokumen_laboratorium WHERE id=NEW.dokumen_id;
  IF asset_lab IS DISTINCT FROM document_lab THEN RAISE EXCEPTION 'Sistu links must stay in the same laboratory'; END IF;
 ELSE
  IF NEW.alat_id IS NOT NULL THEN SELECT laboratorium_id INTO asset_lab FROM alat_laboratorium WHERE id=NEW.alat_id;
  ELSE SELECT laboratorium_id INTO asset_lab FROM dokumen_laboratorium WHERE id=NEW.dokumen_id; END IF;
  IF asset_lab IS DISTINCT FROM NEW.laboratorium_id THEN RAISE EXCEPTION 'Sistu event laboratory mismatch'; END IF;
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER sistu_link_lab BEFORE INSERT OR UPDATE ON "dokumen_alat" FOR EACH ROW EXECUTE FUNCTION sistu_same_lab();
CREATE TRIGGER sistu_event_lab BEFORE INSERT ON "riwayat_sistu" FOR EACH ROW EXECUTE FUNCTION sistu_same_lab();
COMMIT;
