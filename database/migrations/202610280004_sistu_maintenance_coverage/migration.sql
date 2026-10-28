-- Additive schema only. No laboratory assets, historical calibrations, source
-- records, grants or CMC claims are created or changed by this migration.
CREATE TABLE "rencana_pemeliharaan_lab" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "laboratorium_id" UUID NOT NULL REFERENCES "laboratorium"("id") ON DELETE RESTRICT,
  "jenis" VARCHAR(24) NOT NULL CHECK ("jenis" IN ('MAINTENANCE','RECALIBRATION_PLAN')),
  "kunci_sumber" TEXT NOT NULL,
  "revisi" INTEGER NOT NULL DEFAULT 0 CHECK ("revisi">=0),
  "dibuat_pada" TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE ("laboratorium_id","jenis","kunci_sumber")
);
CREATE TABLE "versi_rencana_pemeliharaan_lab" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "rekaman_id" UUID NOT NULL REFERENCES "rencana_pemeliharaan_lab"("id") ON DELETE RESTRICT,
  "urutan" INTEGER NOT NULL CHECK ("urutan">0),
  "alat_id" UUID REFERENCES "alat_laboratorium"("id") ON DELETE RESTRICT,
  "data" JSONB NOT NULL CHECK (jsonb_typeof("data")='object'),
  "hash_isi" CHAR(64) NOT NULL,
  "alasan" TEXT NOT NULL,
  "aktor_id" UUID NOT NULL REFERENCES "pengguna"("id") ON DELETE RESTRICT,
  "id_permintaan" UUID NOT NULL UNIQUE,
  "hash_permintaan" CHAR(64) NOT NULL,
  "dibuat_pada" TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE ("rekaman_id","urutan")
);
CREATE INDEX "rencana_pemeliharaan_lab_scope_idx" ON "rencana_pemeliharaan_lab"("laboratorium_id","jenis");
CREATE TABLE "tinjauan_cakupan_cmc" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "permohonan_id" UUID NOT NULL REFERENCES "permohonan_layanan"("id") ON DELETE RESTRICT,
  "laboratorium_id" UUID NOT NULL REFERENCES "laboratorium"("id") ON DELETE RESTRICT,
  "urutan" INTEGER NOT NULL CHECK ("urutan">0),
  "kategori" VARCHAR(24) NOT NULL CHECK ("kategori" IN ('VERIFIED','PARTIAL','INSUFFICIENT','CONFIRMED_GAP')),
  "id_cmc_kcdb" TEXT,
  "baris_cmc_sumber_id" BIGINT REFERENCES "baris_impor"("id") ON DELETE RESTRICT,
  "data" JSONB NOT NULL CHECK (jsonb_typeof("data")='object'),
  "hash_permohonan" CHAR(64) NOT NULL,
  "hash_cmc" CHAR(64),
  "alasan" TEXT NOT NULL,
  "aktor_id" UUID NOT NULL REFERENCES "pengguna"("id") ON DELETE RESTRICT,
  "id_permintaan" UUID NOT NULL UNIQUE,
  "hash_permintaan" CHAR(64) NOT NULL,
  "dibuat_pada" TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE ("permohonan_id","urutan"),
  CHECK (("id_cmc_kcdb" IS NULL)=("baris_cmc_sumber_id" IS NULL)),
  CHECK ("kategori" NOT IN ('VERIFIED','PARTIAL') OR "id_cmc_kcdb" IS NOT NULL)
);
CREATE INDEX "tinjauan_cakupan_cmc_scope_idx" ON "tinjauan_cakupan_cmc"("laboratorium_id","permohonan_id","urutan" DESC);

CREATE FUNCTION "sistu_followup_immutable"() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'History is append-only; create a new version';
END;
$$;
CREATE TRIGGER "maintenance_versions_immutable" BEFORE UPDATE OR DELETE ON "versi_rencana_pemeliharaan_lab" FOR EACH ROW EXECUTE FUNCTION "sistu_followup_immutable"();
CREATE TRIGGER "cmc_coverage_reviews_immutable" BEFORE UPDATE OR DELETE ON "tinjauan_cakupan_cmc" FOR EACH ROW EXECUTE FUNCTION "sistu_followup_immutable"();

CREATE FUNCTION "sistu_maintenance_same_lab"() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.alat_id IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM alat_laboratorium a JOIN rencana_pemeliharaan_lab r ON r.id=NEW.rekaman_id
    WHERE a.id=NEW.alat_id AND a.laboratorium_id=r.laboratorium_id
  ) THEN RAISE EXCEPTION 'Maintenance asset is outside the record laboratory'; END IF;
  RETURN NEW;
END;
$$;
CREATE TRIGGER "maintenance_asset_scope" BEFORE INSERT ON "versi_rencana_pemeliharaan_lab" FOR EACH ROW EXECUTE FUNCTION "sistu_maintenance_same_lab"();

CREATE FUNCTION "cmc_coverage_same_lab"() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM permohonan_layanan p LEFT JOIN katalog_layanan k ON k.id=p.katalog_layanan_id
    WHERE p.id=NEW.permohonan_id AND COALESCE(p.laboratorium_id,k.laboratorium_id)=NEW.laboratorium_id
  ) THEN RAISE EXCEPTION 'Coverage request is outside the review laboratory'; END IF;
  IF NEW.baris_cmc_sumber_id IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM baris_impor b JOIN laboratorium l ON l.id=NEW.laboratorium_id
    WHERE b.id=NEW.baris_cmc_sumber_id AND b.jenis_entitas_tujuan='CMC_KCDB'
      AND b.data_ternormalisasi->>'identifier'=NEW.id_cmc_kcdb
      AND b.data_ternormalisasi->>'labCode'=l.kode
      AND b.data_ternormalisasi->>'status'='PUBLISHED'
  ) THEN RAISE EXCEPTION 'Coverage CMC source is outside the review laboratory'; END IF;
  RETURN NEW;
END;
$$;
CREATE TRIGGER "coverage_source_scope" BEFORE INSERT ON "tinjauan_cakupan_cmc" FOR EACH ROW EXECUTE FUNCTION "cmc_coverage_same_lab"();
