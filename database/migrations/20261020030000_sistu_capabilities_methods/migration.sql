BEGIN;
-- One versioning envelope per method/result or existing KAN/CMC identity.
CREATE TABLE rekaman_kapabilitas (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), laboratorium_id UUID NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 jenis VARCHAR(16) NOT NULL CHECK(jenis IN ('METHOD','ASSURANCE','SCOPE','CMC')), kode TEXT NOT NULL,
 lingkup_id UUID UNIQUE REFERENCES lingkup_layanan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 cmc_id UUID UNIQUE REFERENCES kemampuan_cmc(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 revisi INTEGER NOT NULL DEFAULT 0 CHECK(revisi>=0), kunci_sumber TEXT,
 diperbarui_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
 CHECK((jenis='SCOPE')=(lingkup_id IS NOT NULL)), CHECK((jenis='CMC')=(cmc_id IS NOT NULL))
);
CREATE UNIQUE INDEX rekaman_kapabilitas_laboratorium_id_jenis_kode_key ON rekaman_kapabilitas(laboratorium_id,jenis,kode);
CREATE UNIQUE INDEX rekaman_kapabilitas_laboratorium_id_kunci_sumber_key ON rekaman_kapabilitas(laboratorium_id,kunci_sumber);
CREATE TABLE versi_kapabilitas (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), rekaman_id UUID NOT NULL REFERENCES rekaman_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 urutan INTEGER NOT NULL CHECK(urutan>0), judul TEXT NOT NULL, lingkup TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[], label_versi TEXT,
 status_rekaman VARCHAR(16) NOT NULL DEFAULT 'DRAFT' CHECK(status_rekaman IN ('DRAFT','RECORDED','ARCHIVED')),
 tanggal DATE, tahun INTEGER CHECK(tahun BETWEEN 1900 AND 2200), periode TEXT, objek TEXT, jenis_hasil VARCHAR(32),
 penilaian VARCHAR(24) CHECK(penilaian IN ('NOT_EVALUATED','REPORTED_PASS','REPORTED_FAIL','OTHER')),
 hasil_dilaporkan TEXT, kriteria TEXT, penilai TEXT,
 tahap VARCHAR(16) CHECK(tahap IN ('PROPOSAL','ASSESSOR','PANEL','DECISION')), rentang TEXT, satuan TEXT, ketidakpastian TEXT, metode_acuan TEXT,
 jenis_sumber_metode VARCHAR(16) CHECK(jenis_sumber_metode IN ('PRIMARY','REFERENCE')),
 referensi_sumber TEXT NOT NULL, catatan TEXT, dicatat_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
 CHECK(NOT(tanggal IS NOT NULL AND tahun IS NOT NULL)), CHECK(length(trim(judul))>0 AND length(trim(referensi_sumber))>0)
);
CREATE UNIQUE INDEX versi_kapabilitas_rekaman_id_urutan_key ON versi_kapabilitas(rekaman_id,urutan);
CREATE FUNCTION sistu_m3_version_type() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE record_kind TEXT;
BEGIN
 SELECT jenis INTO record_kind FROM rekaman_kapabilitas WHERE id=NEW.rekaman_id;
 IF record_kind='CMC' OR (record_kind='SCOPE')<>(NEW.tahap IS NOT NULL) OR (record_kind='ASSURANCE')<>(NEW.penilaian IS NOT NULL AND NEW.jenis_hasil IS NOT NULL) OR (record_kind='METHOD')<>(NEW.jenis_sumber_metode IS NOT NULL) THEN RAISE EXCEPTION 'Sistu version type mismatch'; END IF;
 RETURN NEW;
END; $$;
CREATE TRIGGER sistu_m3_version_type BEFORE INSERT ON versi_kapabilitas FOR EACH ROW EXECUTE FUNCTION sistu_m3_version_type();
CREATE TABLE bukti_kapabilitas (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), rekaman_id UUID NOT NULL REFERENCES rekaman_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 versi_pemilik_id UUID REFERENCES versi_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 versi_dokumen_id UUID REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 versi_kapabilitas_id UUID REFERENCES versi_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 alat_id UUID REFERENCES alat_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 kalibrasi_id UUID REFERENCES kalibrasi_alat(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 kompetensi_id UUID REFERENCES kompetensi_personel(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 lingkungan_id UUID REFERENCES seri_lingkungan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 tujuan TEXT NOT NULL, referensi_bagian TEXT, cuplikan JSONB NOT NULL DEFAULT '{}',
 dicatat_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
 CHECK(num_nonnulls(versi_dokumen_id,versi_kapabilitas_id,alat_id,kalibrasi_id,kompetensi_id,lingkungan_id)=1)
);
CREATE INDEX bukti_kapabilitas_rekaman_id_versi_pemilik_id_idx ON bukti_kapabilitas(rekaman_id,versi_pemilik_id);
CREATE TABLE pembatalan_bukti_kapabilitas (
 bukti_id UUID PRIMARY KEY REFERENCES bukti_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 alasan TEXT NOT NULL CHECK(length(trim(alasan))>0), dicatat_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now()
);
ALTER TABLE riwayat_sistu ADD COLUMN kapabilitas_id UUID REFERENCES rekaman_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 DROP CONSTRAINT sistu_event_one_object,
 ADD CONSTRAINT sistu_event_one_object CHECK(num_nonnulls(alat_id,dokumen_id,personel_id,seri_lingkungan_id,kapabilitas_id)=1);
CREATE UNIQUE INDEX riwayat_sistu_kapabilitas_id_revisi_key ON riwayat_sistu(kapabilitas_id,revisi);
CREATE OR REPLACE FUNCTION sistu_same_lab() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE object_lab UUID; other_lab UUID;
BEGIN
 IF TG_TABLE_NAME='dokumen_alat' THEN
  SELECT laboratorium_id INTO object_lab FROM alat_laboratorium WHERE id=NEW.alat_id;
  SELECT laboratorium_id INTO other_lab FROM dokumen_laboratorium WHERE id=NEW.dokumen_id;
 ELSE
  IF NEW.alat_id IS NOT NULL THEN SELECT laboratorium_id INTO object_lab FROM alat_laboratorium WHERE id=NEW.alat_id;
  ELSIF NEW.dokumen_id IS NOT NULL THEN SELECT laboratorium_id INTO object_lab FROM dokumen_laboratorium WHERE id=NEW.dokumen_id;
  ELSIF NEW.personel_id IS NOT NULL THEN SELECT laboratorium_id INTO object_lab FROM personel_laboratorium WHERE id=NEW.personel_id;
  ELSIF NEW.seri_lingkungan_id IS NOT NULL THEN SELECT laboratorium_id INTO object_lab FROM seri_lingkungan WHERE id=NEW.seri_lingkungan_id;
  ELSE SELECT laboratorium_id INTO object_lab FROM rekaman_kapabilitas WHERE id=NEW.kapabilitas_id; END IF;
  other_lab:=NEW.laboratorium_id;
 END IF;
 IF object_lab IS DISTINCT FROM other_lab THEN RAISE EXCEPTION 'Sistu object laboratory mismatch'; END IF;
 RETURN NEW;
END; $$;
CREATE FUNCTION sistu_m3_record_links() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE linked_lab UUID;
BEGIN
 IF NEW.lingkup_id IS NOT NULL THEN SELECT laboratorium_id INTO linked_lab FROM lingkup_layanan WHERE id=NEW.lingkup_id;
 ELSIF NEW.cmc_id IS NOT NULL THEN SELECT laboratorium_id INTO linked_lab FROM kemampuan_cmc WHERE id=NEW.cmc_id;
 ELSE linked_lab:=NEW.laboratorium_id; END IF;
 IF linked_lab IS DISTINCT FROM NEW.laboratorium_id THEN RAISE EXCEPTION 'Sistu identity laboratory mismatch'; END IF;
 IF TG_OP='UPDATE' AND (NEW.laboratorium_id,NEW.jenis,NEW.kode,NEW.lingkup_id,NEW.cmc_id) IS DISTINCT FROM (OLD.laboratorium_id,OLD.jenis,OLD.kode,OLD.lingkup_id,OLD.cmc_id) THEN RAISE EXCEPTION 'Sistu identity is immutable'; END IF;
 RETURN NEW;
END; $$;
CREATE TRIGGER sistu_m3_record_links BEFORE INSERT OR UPDATE ON rekaman_kapabilitas FOR EACH ROW EXECUTE FUNCTION sistu_m3_record_links();
CREATE FUNCTION sistu_m3_evidence_links() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_lab UUID; linked_lab UUID; owner_kind TEXT; owner_id UUID;
BEGIN
 SELECT laboratorium_id,jenis INTO owner_lab,owner_kind FROM rekaman_kapabilitas WHERE id=NEW.rekaman_id;
 IF (owner_kind='CMC')<>(NEW.versi_pemilik_id IS NULL) THEN RAISE EXCEPTION 'Sistu evidence requires a pinned owner version'; END IF;
 IF NEW.versi_pemilik_id IS NOT NULL THEN
  SELECT rekaman_id INTO owner_id FROM versi_kapabilitas WHERE id=NEW.versi_pemilik_id;
  IF owner_id IS DISTINCT FROM NEW.rekaman_id THEN RAISE EXCEPTION 'Sistu evidence owner version mismatch'; END IF;
 END IF;
 IF NEW.versi_dokumen_id IS NOT NULL THEN SELECT d.laboratorium_id INTO linked_lab FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=NEW.versi_dokumen_id;
 ELSIF NEW.versi_kapabilitas_id IS NOT NULL THEN SELECT r.laboratorium_id INTO linked_lab FROM versi_kapabilitas v JOIN rekaman_kapabilitas r ON r.id=v.rekaman_id WHERE v.id=NEW.versi_kapabilitas_id AND r.id<>NEW.rekaman_id;
 ELSIF NEW.alat_id IS NOT NULL THEN SELECT laboratorium_id INTO linked_lab FROM alat_laboratorium WHERE id=NEW.alat_id;
 ELSIF NEW.kalibrasi_id IS NOT NULL THEN SELECT a.laboratorium_id INTO linked_lab FROM kalibrasi_alat c JOIN alat_laboratorium a ON a.id=c.alat_laboratorium_id WHERE c.id=NEW.kalibrasi_id;
 ELSIF NEW.kompetensi_id IS NOT NULL THEN SELECT p.laboratorium_id INTO linked_lab FROM kompetensi_personel c JOIN personel_laboratorium p ON p.id=c.personel_id WHERE c.id=NEW.kompetensi_id;
 ELSE SELECT laboratorium_id INTO linked_lab FROM seri_lingkungan WHERE id=NEW.lingkungan_id; END IF;
 IF owner_lab IS NULL OR linked_lab IS DISTINCT FROM owner_lab THEN RAISE EXCEPTION 'Sistu evidence laboratory mismatch'; END IF;
 RETURN NEW;
END; $$;
CREATE TRIGGER sistu_m3_evidence_links BEFORE INSERT ON bukti_kapabilitas FOR EACH ROW EXECUTE FUNCTION sistu_m3_evidence_links();
CREATE TRIGGER sistu_m3_version_immutable BEFORE UPDATE OR DELETE ON versi_kapabilitas FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_m3_evidence_immutable BEFORE UPDATE OR DELETE ON bukti_kapabilitas FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_m3_retraction_immutable BEFORE UPDATE OR DELETE ON pembatalan_bukti_kapabilitas FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
COMMIT;
