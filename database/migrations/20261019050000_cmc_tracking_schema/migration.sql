-- Additive expansion; rollback leaves evidence in place and restores prior binaries.
-- Forward removal requires an explicit data-retention decision; do not DROP history.
BEGIN;
SET LOCAL lock_timeout = '5s';
ALTER TABLE kemampuan_cmc ALTER COLUMN status_pengakuan DROP NOT NULL;
ALTER TABLE kemampuan_cmc
  ADD COLUMN baris_impor_id BIGINT REFERENCES baris_impor(id) ON DELETE RESTRICT,
  ADD COLUMN referensi_pengajuan_lokal VARCHAR(256),
  ADD COLUMN jenis_pengajuan VARCHAR(16) NOT NULL DEFAULT 'UNKNOWN',
  ADD COLUMN teks_tanggal_pengajuan TEXT,
  ADD COLUMN revisi_catatan INTEGER NOT NULL DEFAULT 0,
  ADD CONSTRAINT cmc_submission_kind CHECK (jenis_pengajuan IN ('NEW','REVISION','UNKNOWN')),
  ADD CONSTRAINT cmc_revision_nonnegative CHECK (revisi_catatan >= 0),
  ADD CONSTRAINT cmc_official_identifier CHECK (kode_kemampuan IS NULL OR kode_kemampuan ~ '^[A-Z][A-Z0-9]{1,15}-[A-Z][A-Z0-9]{0,7}-[A-Z]{2,8}-[A-Z0-9]{8}-[1-9A-Z]$');
-- This existing table is empty at the audited baseline; no large-table index build.
CREATE UNIQUE INDEX kemampuan_cmc_kode_kemampuan_key ON kemampuan_cmc(kode_kemampuan);
CREATE UNIQUE INDEX kemampuan_cmc_baris_impor_id_key ON kemampuan_cmc(baris_impor_id);
CREATE UNIQUE INDEX kemampuan_cmc_laboratorium_id_referensi_pengajuan_lokal_key
  ON kemampuan_cmc(laboratorium_id, referensi_pengajuan_lokal);

CREATE TABLE riwayat_status_cmc (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  kemampuan_cmc_id UUID NOT NULL REFERENCES kemampuan_cmc(id) ON DELETE RESTRICT,
  revisi INTEGER NOT NULL CHECK (revisi > 0),
  kode_status VARCHAR(32) NOT NULL CHECK (kode_status IN ('UNKNOWN','TCQS_SUBMITTED','RMO_SUBMITTED','UNDER_REVIEW','JCRB_REVIEW','REVISION_REQUESTED','PUBLISHED','WITHDRAWN')),
  teks_status TEXT NOT NULL,
  menjadi_status_terakhir BOOLEAN NOT NULL DEFAULT true,
  tanggal_kejadian DATE,
  tanggal_observasi_sumber DATE,
  dicatat_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
  diverifikasi_pada TIMESTAMPTZ(6),
  metode_verifikasi VARCHAR(64),
  aktor_id UUID REFERENCES pengguna(id) ON DELETE RESTRICT,
  jenis_sumber VARCHAR(32) NOT NULL CHECK (jenis_sumber IN ('WORKBOOK','OFFICIAL_REPORT','KCDB','USER')),
  referensi_sumber TEXT NOT NULL CHECK (length(trim(referensi_sumber)) > 0),
  checksum_sumber VARCHAR(64),
  catatan TEXT,
  identitas_sebelum VARCHAR(128),
  identitas_sesudah VARCHAR(128),
  id_permintaan UUID,
  hash_permintaan VARCHAR(64),
  CONSTRAINT cmc_manual_actor CHECK (jenis_sumber <> 'USER' OR (aktor_id IS NOT NULL AND id_permintaan IS NOT NULL AND hash_permintaan IS NOT NULL)),
  CONSTRAINT cmc_verification_pair CHECK ((diverifikasi_pada IS NULL) = (metode_verifikasi IS NULL)),
  CONSTRAINT riwayat_status_cmc_kemampuan_cmc_id_revisi_key UNIQUE(kemampuan_cmc_id,revisi),
  CONSTRAINT riwayat_status_cmc_id_permintaan_key UNIQUE(id_permintaan)
);
CREATE INDEX riwayat_status_cmc_kemampuan_cmc_id_menjadi_status_terakhir_re_idx
  ON riwayat_status_cmc(kemampuan_cmc_id,menjadi_status_terakhir,revisi);
CREATE FUNCTION cmc_history_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'CMC history is append-only; record a correction event'; END;
$$;
CREATE TRIGGER cmc_history_no_rewrite BEFORE UPDATE OR DELETE ON riwayat_status_cmc
  FOR EACH ROW EXECUTE FUNCTION cmc_history_append_only();
COMMIT;
