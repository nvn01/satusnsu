-- Additive schema. No source survey rows or historical handling statuses are backfilled.
BEGIN;
SET LOCAL lock_timeout = '5s';
CREATE TABLE tindak_lanjut_masukan (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kunci_awal varchar(64) NOT NULL UNIQUE CHECK (kunci_awal ~ '^[0-9a-f]{64}$'),
  laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
  revisi integer NOT NULL DEFAULT 0 CHECK (revisi>=0),
  dibuat_pada timestamptz(6) NOT NULL DEFAULT now()
);
CREATE INDEX tindak_lanjut_masukan_laboratorium_id_idx ON tindak_lanjut_masukan(laboratorium_id);
CREATE TABLE sumber_tindak_lanjut_masukan (
  id_umpanbalik varchar(128) PRIMARY KEY,
  tindak_lanjut_id uuid NOT NULL REFERENCES tindak_lanjut_masukan(id) ON DELETE RESTRICT,
  baris_impor_awal_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
  ditautkan_pada timestamptz(6) NOT NULL DEFAULT now()
);
CREATE INDEX sumber_tindak_lanjut_masukan_tindak_lanjut_id_idx ON sumber_tindak_lanjut_masukan(tindak_lanjut_id);
CREATE TABLE riwayat_tindak_lanjut_masukan (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tindak_lanjut_id uuid NOT NULL REFERENCES tindak_lanjut_masukan(id) ON DELETE RESTRICT,
  revisi integer NOT NULL CHECK (revisi>0),
  kode_status varchar(32) NOT NULL CHECK (kode_status IN ('OPEN','RESPONDED','IN_PROGRESS','DONE','NO_ACTION')),
  tanggapan text NOT NULL DEFAULT '',
  tindakan text NOT NULL DEFAULT '',
  referensi_bukti text NOT NULL DEFAULT '',
  catatan text NOT NULL DEFAULT '',
  tanggal_kejadian date,
  dicatat_pada timestamptz(6) NOT NULL DEFAULT now(),
  aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
  penanggung_jawab_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
  id_permintaan uuid NOT NULL UNIQUE,
  hash_permintaan varchar(64) NOT NULL,
  UNIQUE(tindak_lanjut_id,revisi),
  CHECK (btrim(tanggapan)<>'' OR btrim(tindakan)<>'' OR btrim(catatan)<>''),
  CHECK (kode_status<>'RESPONDED' OR btrim(tanggapan)<>''),
  CHECK (kode_status NOT IN ('IN_PROGRESS','DONE') OR btrim(tindakan)<>''),
  CHECK (kode_status<>'DONE' OR btrim(referensi_bukti)<>''),
  CHECK (kode_status NOT IN ('OPEN','NO_ACTION') OR btrim(catatan)<>'')
);
CREATE FUNCTION protect_feedback_evidence() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Feedback evidence is append-only'; END $$;
CREATE TRIGGER feedback_history_append_only BEFORE UPDATE OR DELETE ON riwayat_tindak_lanjut_masukan
  FOR EACH ROW EXECUTE FUNCTION protect_feedback_evidence();
CREATE TRIGGER feedback_source_append_only BEFORE UPDATE OR DELETE ON sumber_tindak_lanjut_masukan
  FOR EACH ROW EXECUTE FUNCTION protect_feedback_evidence();
COMMIT;
