BEGIN;
CREATE TABLE personel_laboratorium (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), laboratorium_id UUID NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 nama TEXT NOT NULL, peran_operasional TEXT, lingkup TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
 status_rekaman VARCHAR(16) NOT NULL DEFAULT 'DRAFT' CHECK(status_rekaman IN ('DRAFT','RECORDED','ARCHIVED')),
 revisi INTEGER NOT NULL DEFAULT 0 CHECK(revisi>=0), tahun_sumber INTEGER CHECK(tahun_sumber BETWEEN 1900 AND 2200),
 referensi_sumber TEXT NOT NULL, kunci_rekaman_sumber TEXT, dokumen_id UUID REFERENCES dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 catatan TEXT, diperbarui_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX personel_laboratorium_laboratorium_id_kunci_rekaman_sumber_key ON personel_laboratorium(laboratorium_id,kunci_rekaman_sumber);
CREATE INDEX personel_laboratorium_laboratorium_id_status_rekaman_idx ON personel_laboratorium(laboratorium_id,status_rekaman);
CREATE TABLE kompetensi_personel (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), personel_id UUID NOT NULL REFERENCES personel_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 urutan INTEGER NOT NULL CHECK(urutan>0), jenis VARCHAR(24) NOT NULL CHECK(jenis IN ('EVALUATION','TRAINING','GAP','DEVELOPMENT','AUTHORIZATION')),
 judul TEXT NOT NULL, lingkup TEXT NOT NULL, periode TEXT, tanggal DATE, tahun INTEGER CHECK(tahun BETWEEN 1900 AND 2200), berlaku_sampai DATE,
 hasil_dilaporkan TEXT, penilai TEXT, status_rekaman VARCHAR(16) NOT NULL DEFAULT 'DRAFT' CHECK(status_rekaman IN ('DRAFT','RECORDED')),
 referensi_sumber TEXT NOT NULL, dokumen_id UUID REFERENCES dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 dicatat_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(), CHECK(NOT(tanggal IS NOT NULL AND tahun IS NOT NULL)), CHECK(berlaku_sampai IS NULL OR tanggal IS NULL OR berlaku_sampai>=tanggal)
);
CREATE UNIQUE INDEX kompetensi_personel_personel_id_urutan_key ON kompetensi_personel(personel_id,urutan);
CREATE TABLE seri_lingkungan (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), laboratorium_id UUID NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 ruang TEXT NOT NULL, parameter VARCHAR(24) NOT NULL CHECK(parameter IN ('TEMPERATURE','HUMIDITY','PRESSURE','DENSITY')), satuan VARCHAR(24) NOT NULL,
 sensor TEXT, alat_id UUID REFERENCES alat_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 tahun INTEGER NOT NULL CHECK(tahun BETWEEN 1900 AND 2200), bulan INTEGER CHECK(bulan BETWEEN 1 AND 12),
 ketelitian_waktu VARCHAR(16) NOT NULL CHECK(ketelitian_waktu IN ('DATETIME','ORDER')),
 batas_bawah DOUBLE PRECISION, batas_atas DOUBLE PRECISION, referensi_batas TEXT,
 referensi_sumber TEXT NOT NULL, kunci_rekaman_sumber TEXT NOT NULL, dokumen_id UUID REFERENCES dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 status_rekaman VARCHAR(16) NOT NULL DEFAULT 'DRAFT' CHECK(status_rekaman IN ('DRAFT','RECORDED','ARCHIVED')),
 revisi INTEGER NOT NULL DEFAULT 0 CHECK(revisi>=0), catatan TEXT, diperbarui_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
 CHECK(batas_bawah IS NULL OR batas_atas IS NULL OR batas_bawah<=batas_atas),
 CHECK((batas_bawah IS NULL AND batas_atas IS NULL) OR length(trim(referensi_batas))>0),
 CHECK((parameter='TEMPERATURE' AND satuan='°C') OR (parameter='HUMIDITY' AND satuan='%') OR (parameter='PRESSURE' AND satuan IN ('Pa','hPa')) OR (parameter='DENSITY' AND satuan='kg/m³'))
);
CREATE UNIQUE INDEX seri_lingkungan_laboratorium_id_kunci_rekaman_sumber_key ON seri_lingkungan(laboratorium_id,kunci_rekaman_sumber);
CREATE INDEX seri_lingkungan_laboratorium_id_tahun_ruang_idx ON seri_lingkungan(laboratorium_id,tahun,ruang);
CREATE TABLE pengamatan_lingkungan (
 seri_id UUID NOT NULL REFERENCES seri_lingkungan(id) ON DELETE RESTRICT ON UPDATE CASCADE, urutan INTEGER NOT NULL CHECK(urutan>0),
 diamati_pada TIMESTAMPTZ(6), label_sumber TEXT NOT NULL, nilai DOUBLE PRECISION, turunan BOOLEAN NOT NULL DEFAULT false, sel_sumber TEXT NOT NULL,
 PRIMARY KEY(seri_id,urutan), CHECK(nilai IS NULL OR nilai BETWEEN -1e12 AND 1e12)
);
ALTER TABLE riwayat_sistu
 ADD COLUMN personel_id UUID REFERENCES personel_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 ADD COLUMN seri_lingkungan_id UUID REFERENCES seri_lingkungan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 DROP CONSTRAINT sistu_event_one_object,
 ADD CONSTRAINT sistu_event_one_object CHECK(num_nonnulls(alat_id,dokumen_id,personel_id,seri_lingkungan_id)=1);
CREATE UNIQUE INDEX riwayat_sistu_personel_id_revisi_key ON riwayat_sistu(personel_id,revisi);
CREATE UNIQUE INDEX riwayat_sistu_seri_lingkungan_id_revisi_key ON riwayat_sistu(seri_lingkungan_id,revisi);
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
  ELSE SELECT laboratorium_id INTO object_lab FROM seri_lingkungan WHERE id=NEW.seri_lingkungan_id; END IF;
  other_lab:=NEW.laboratorium_id;
 END IF;
 IF object_lab IS DISTINCT FROM other_lab THEN RAISE EXCEPTION 'Sistu object laboratory mismatch'; END IF;
 RETURN NEW;
END;
$$;
CREATE FUNCTION sistu_m2_links() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE object_lab UUID; linked_lab UUID;
BEGIN
 IF TG_TABLE_NAME='kompetensi_personel' THEN SELECT laboratorium_id INTO object_lab FROM personel_laboratorium WHERE id=NEW.personel_id;
 ELSE object_lab:=NEW.laboratorium_id; END IF;
 IF NEW.dokumen_id IS NOT NULL THEN
  SELECT laboratorium_id INTO linked_lab FROM dokumen_laboratorium WHERE id=NEW.dokumen_id;
  IF object_lab IS DISTINCT FROM linked_lab THEN RAISE EXCEPTION 'Sistu evidence laboratory mismatch'; END IF;
 END IF;
 IF TG_TABLE_NAME='seri_lingkungan' THEN
  IF NEW.alat_id IS NOT NULL THEN
   SELECT laboratorium_id INTO linked_lab FROM alat_laboratorium WHERE id=NEW.alat_id;
   IF object_lab IS DISTINCT FROM linked_lab THEN RAISE EXCEPTION 'Sistu sensor laboratory mismatch'; END IF;
  END IF;
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER sistu_personnel_links BEFORE INSERT OR UPDATE ON personel_laboratorium FOR EACH ROW EXECUTE FUNCTION sistu_m2_links();
CREATE TRIGGER sistu_competence_links BEFORE INSERT ON kompetensi_personel FOR EACH ROW EXECUTE FUNCTION sistu_m2_links();
CREATE TRIGGER sistu_environment_links BEFORE INSERT OR UPDATE ON seri_lingkungan FOR EACH ROW EXECUTE FUNCTION sistu_m2_links();
CREATE TRIGGER sistu_competence_immutable BEFORE UPDATE OR DELETE ON kompetensi_personel FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_observation_immutable BEFORE UPDATE OR DELETE ON pengamatan_lingkungan FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
COMMIT;
