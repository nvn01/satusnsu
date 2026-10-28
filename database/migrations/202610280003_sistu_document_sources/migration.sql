-- Additive, forward-only source catalogue and reviewed ingestion. No source grants or business seeds.
CREATE TABLE sumber_dokumen_sistu (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
  jenis varchar(16) NOT NULL CHECK (jenis IN ('DRIVE','MANUAL')),
  nama varchar(160) NOT NULL,
  folder_induk varchar(160),
  aktif boolean NOT NULL DEFAULT true,
  revisi integer NOT NULL DEFAULT 1,
  diperiksa_pada timestamptz,
  status_pemeriksaan varchar(32) NOT NULL DEFAULT 'NOT_CHECKED',
  pesan_pemeriksaan text,
  dibuat_oleh uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
  id_permintaan uuid NOT NULL UNIQUE,
  hash_permintaan char(64) NOT NULL,
  dibuat_pada timestamptz NOT NULL DEFAULT now(),
  diperbarui_pada timestamptz NOT NULL DEFAULT now(),
  UNIQUE (id,laboratorium_id),
  UNIQUE (laboratorium_id,jenis,folder_induk)
);
CREATE TABLE berkas_sumber_sistu (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  sumber_id uuid NOT NULL,
  laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
  id_berkas_sumber varchar(200) NOT NULL,
  jalur text NOT NULL,
  nama_berkas text NOT NULL,
  jenis_media varchar(160) NOT NULL,
  versi_sumber varchar(160) NOT NULL DEFAULT '',
  versi_diambil varchar(160),
  diubah_di_sumber timestamptz,
  ukuran_bita bigint,
  status varchar(32) NOT NULL DEFAULT 'AVAILABLE',
  catatan text,
  dokumen_id uuid REFERENCES dokumen_laboratorium(id) ON DELETE RESTRICT,
  versi_dokumen_id uuid REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT,
  checksum_sha256 char(64),
  isi_titipan bytea,
  terlihat_pada timestamptz NOT NULL DEFAULT now(),
  diambil_pada timestamptz,
  FOREIGN KEY(sumber_id,laboratorium_id) REFERENCES sumber_dokumen_sistu(id,laboratorium_id) ON DELETE RESTRICT,
  UNIQUE(sumber_id,id_berkas_sumber)
);
CREATE INDEX berkas_sumber_sistu_lab_idx ON berkas_sumber_sistu(laboratorium_id,sumber_id,status);
CREATE TABLE versi_berkas_sumber_sistu (
  berkas_id uuid NOT NULL REFERENCES berkas_sumber_sistu(id) ON DELETE RESTRICT,
  versi_dokumen_id uuid NOT NULL REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT,
  versi_sumber varchar(160) NOT NULL,
  checksum_sha256 char(64) NOT NULL,
  dibuat_pada timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY(berkas_id,versi_dokumen_id)
);
CREATE TABLE ekstraksi_dokumen_sistu (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
  versi_dokumen_id uuid NOT NULL REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT,
  jenis varchar(24) NOT NULL CHECK(jenis IN ('INVENTORY','ENVIRONMENT','METADATA')),
  konfigurasi jsonb NOT NULL,
  hasil jsonb NOT NULL,
  status varchar(16) NOT NULL DEFAULT 'PREVIEW' CHECK(status IN ('PREVIEW','APPLIED','REJECTED')),
  dibuat_oleh uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
  dibuat_pada timestamptz NOT NULL DEFAULT now(),
  ditinjau_oleh uuid REFERENCES pengguna(id) ON DELETE RESTRICT,
  ditinjau_pada timestamptz,
  id_permintaan uuid UNIQUE,
  hash_tinjauan char(64),
  hasil_penerapan jsonb,
  alasan_tinjauan text,
  UNIQUE(id,laboratorium_id)
);
CREATE INDEX ekstraksi_dokumen_sistu_lab_idx ON ekstraksi_dokumen_sistu(laboratorium_id,status,dibuat_pada DESC);
CREATE TABLE riwayat_sumber_sistu (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
  sumber_id uuid,
  ekstraksi_id uuid,
  aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
  jenis varchar(48) NOT NULL,
  rekaman jsonb NOT NULL,
  dibuat_pada timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY(sumber_id,laboratorium_id) REFERENCES sumber_dokumen_sistu(id,laboratorium_id) ON DELETE RESTRICT,
  FOREIGN KEY(ekstraksi_id,laboratorium_id) REFERENCES ekstraksi_dokumen_sistu(id,laboratorium_id) ON DELETE RESTRICT
);
CREATE FUNCTION sistu_source_history_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Source audit history is append-only'; END $$;
CREATE TRIGGER sistu_source_history_immutable BEFORE UPDATE OR DELETE ON riwayat_sumber_sistu FOR EACH ROW EXECUTE FUNCTION sistu_source_history_immutable();
CREATE TRIGGER sistu_source_version_link_immutable BEFORE UPDATE OR DELETE ON versi_berkas_sumber_sistu FOR EACH ROW EXECUTE FUNCTION sistu_source_history_immutable();

CREATE FUNCTION sistu_source_lab_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE target_lab uuid; target_document uuid;
BEGIN
  IF TG_TABLE_NAME='berkas_sumber_sistu' THEN
    IF NEW.dokumen_id IS NOT NULL THEN
      SELECT laboratorium_id INTO target_lab FROM dokumen_laboratorium WHERE id=NEW.dokumen_id;
      IF target_lab IS DISTINCT FROM NEW.laboratorium_id THEN RAISE EXCEPTION 'Source document must belong to the same lab'; END IF;
    END IF;
    IF NEW.versi_dokumen_id IS NOT NULL THEN
      SELECT d.laboratorium_id,v.dokumen_id INTO target_lab,target_document FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=NEW.versi_dokumen_id;
      IF target_lab IS DISTINCT FROM NEW.laboratorium_id OR target_document IS DISTINCT FROM NEW.dokumen_id THEN RAISE EXCEPTION 'Source version must belong to the same document and lab'; END IF;
    END IF;
  ELSIF TG_TABLE_NAME='ekstraksi_dokumen_sistu' THEN
    SELECT d.laboratorium_id INTO target_lab FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=NEW.versi_dokumen_id;
    IF target_lab IS DISTINCT FROM NEW.laboratorium_id THEN RAISE EXCEPTION 'Extraction version must belong to the same lab'; END IF;
  ELSE
    SELECT d.laboratorium_id INTO target_lab FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=NEW.versi_dokumen_id;
    IF target_lab IS DISTINCT FROM (SELECT laboratorium_id FROM berkas_sumber_sistu WHERE id=NEW.berkas_id) THEN RAISE EXCEPTION 'Captured source version must belong to the same lab'; END IF;
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER sistu_source_file_lab_guard BEFORE INSERT OR UPDATE ON berkas_sumber_sistu FOR EACH ROW EXECUTE FUNCTION sistu_source_lab_guard();
CREATE TRIGGER sistu_source_extraction_lab_guard BEFORE INSERT ON ekstraksi_dokumen_sistu FOR EACH ROW EXECUTE FUNCTION sistu_source_lab_guard();
CREATE TRIGGER sistu_captured_source_lab_guard BEFORE INSERT ON versi_berkas_sumber_sistu FOR EACH ROW EXECUTE FUNCTION sistu_source_lab_guard();

CREATE FUNCTION sistu_extraction_review_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.status<>'PREVIEW' OR NEW.hasil IS DISTINCT FROM OLD.hasil OR NEW.konfigurasi IS DISTINCT FROM OLD.konfigurasi OR NEW.versi_dokumen_id IS DISTINCT FROM OLD.versi_dokumen_id OR NEW.laboratorium_id IS DISTINCT FROM OLD.laboratorium_id THEN
    RAISE EXCEPTION 'Extraction preview is immutable and can be reviewed once';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER sistu_extraction_review_guard BEFORE UPDATE ON ekstraksi_dokumen_sistu FOR EACH ROW EXECUTE FUNCTION sistu_extraction_review_guard();
