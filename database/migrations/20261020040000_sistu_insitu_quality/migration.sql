BEGIN;
CREATE TABLE pekerjaan_sistu (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 laboratorium_id UUID NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 jenis VARCHAR(24) NOT NULL CHECK(jenis IN ('INSITU','IMPROVEMENT','CORRECTION')),
 kode VARCHAR(128) NOT NULL CHECK(length(trim(kode))>0), revisi INTEGER NOT NULL DEFAULT 0 CHECK(revisi>=0),
 kunci_sumber VARCHAR(160), diperbarui_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX pekerjaan_sistu_laboratorium_id_jenis_kode_key ON pekerjaan_sistu(laboratorium_id,jenis,kode);
CREATE UNIQUE INDEX pekerjaan_sistu_laboratorium_id_kunci_sumber_key ON pekerjaan_sistu(laboratorium_id,kunci_sumber);
CREATE TABLE versi_pekerjaan_sistu (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 pekerjaan_id UUID NOT NULL REFERENCES pekerjaan_sistu(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 urutan INTEGER NOT NULL CHECK(urutan>0), rekaman JSONB NOT NULL CHECK(jsonb_typeof(rekaman)='object'),
 asal_alat_id UUID REFERENCES alat_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 asal_lingkungan_id UUID REFERENCES seri_lingkungan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 asal_versi_kapabilitas_id UUID REFERENCES versi_kapabilitas(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 asal_masukan_id UUID REFERENCES tindak_lanjut_masukan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 dicatat_pada TIMESTAMPTZ(6) NOT NULL DEFAULT now(),
 CHECK(num_nonnulls(asal_alat_id,asal_lingkungan_id,asal_versi_kapabilitas_id,asal_masukan_id)<=1),
 CHECK(rekaman->>'state' IN ('DRAFT','RECORDED','ARCHIVED')),
 CHECK(rekaman->>'phase' IN ('UNCONFIRMED','RECORDED','IN_PROGRESS','WAITING','VERIFIED','CANCELLED'))
);
CREATE UNIQUE INDEX versi_pekerjaan_sistu_pekerjaan_id_urutan_key ON versi_pekerjaan_sistu(pekerjaan_id,urutan);
CREATE TABLE peralatan_pekerjaan_sistu (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 versi_id UUID NOT NULL REFERENCES versi_pekerjaan_sistu(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 urutan INTEGER NOT NULL CHECK(urutan>0),
 alat_id UUID REFERENCES alat_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 nama TEXT NOT NULL, identitas_sumber TEXT NOT NULL DEFAULT '', jumlah_sumber TEXT NOT NULL DEFAULT '',
 kondisi_keluar TEXT NOT NULL DEFAULT '', pemeriksa_keluar TEXT NOT NULL DEFAULT '',
 kondisi_kembali TEXT NOT NULL DEFAULT '', pemeriksa_kembali TEXT NOT NULL DEFAULT '', referensi_sumber TEXT NOT NULL
);
CREATE UNIQUE INDEX peralatan_pekerjaan_sistu_versi_id_urutan_key ON peralatan_pekerjaan_sistu(versi_id,urutan);
CREATE TABLE order_pekerjaan_sistu (
 versi_id UUID NOT NULL REFERENCES versi_pekerjaan_sistu(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 permohonan_id UUID NOT NULL REFERENCES permohonan_layanan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 cuplikan_sumber JSONB NOT NULL, PRIMARY KEY(versi_id,permohonan_id)
);
CREATE TABLE bukti_pekerjaan_sistu (
 versi_id UUID NOT NULL REFERENCES versi_pekerjaan_sistu(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 versi_dokumen_id UUID NOT NULL REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 kegunaan VARCHAR(32) NOT NULL CHECK(kegunaan IN ('SOURCE','MOVEMENT','MINUTES','ACTION','VERIFICATION')),
 referensi_bagian TEXT NOT NULL DEFAULT '', cuplikan_sumber JSONB NOT NULL,
 PRIMARY KEY(versi_id,versi_dokumen_id,kegunaan)
);
ALTER TABLE riwayat_sistu ADD COLUMN pekerjaan_id UUID REFERENCES pekerjaan_sistu(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 DROP CONSTRAINT sistu_event_one_object,
 ADD CONSTRAINT sistu_event_one_object CHECK(num_nonnulls(alat_id,dokumen_id,personel_id,seri_lingkungan_id,kapabilitas_id,pekerjaan_id)=1);
CREATE UNIQUE INDEX riwayat_sistu_pekerjaan_id_revisi_key ON riwayat_sistu(pekerjaan_id,revisi);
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
  ELSIF NEW.kapabilitas_id IS NOT NULL THEN SELECT laboratorium_id INTO object_lab FROM rekaman_kapabilitas WHERE id=NEW.kapabilitas_id;
  ELSE SELECT laboratorium_id INTO object_lab FROM pekerjaan_sistu WHERE id=NEW.pekerjaan_id; END IF;
  other_lab:=NEW.laboratorium_id;
 END IF;
 IF object_lab IS DISTINCT FROM other_lab THEN RAISE EXCEPTION 'Sistu object laboratory mismatch'; END IF;
 RETURN NEW;
END; $$;
CREATE FUNCTION sistu_m4_identity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF (NEW.laboratorium_id,NEW.jenis,NEW.kode,NEW.kunci_sumber) IS DISTINCT FROM (OLD.laboratorium_id,OLD.jenis,OLD.kode,OLD.kunci_sumber) THEN RAISE EXCEPTION 'Sistu work identity immutable'; END IF;
 RETURN NEW;
END; $$;
CREATE TRIGGER sistu_m4_identity BEFORE UPDATE ON pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_m4_identity();
CREATE FUNCTION sistu_m4_links() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_lab UUID; target_lab UUID;
BEGIN
 IF TG_TABLE_NAME='versi_pekerjaan_sistu' THEN
  SELECT laboratorium_id INTO owner_lab FROM pekerjaan_sistu WHERE id=NEW.pekerjaan_id;
  IF NEW.asal_alat_id IS NOT NULL THEN SELECT laboratorium_id INTO target_lab FROM alat_laboratorium WHERE id=NEW.asal_alat_id;
  ELSIF NEW.asal_lingkungan_id IS NOT NULL THEN SELECT laboratorium_id INTO target_lab FROM seri_lingkungan WHERE id=NEW.asal_lingkungan_id;
  ELSIF NEW.asal_versi_kapabilitas_id IS NOT NULL THEN SELECT r.laboratorium_id INTO target_lab FROM versi_kapabilitas v JOIN rekaman_kapabilitas r ON r.id=v.rekaman_id WHERE v.id=NEW.asal_versi_kapabilitas_id;
  ELSIF NEW.asal_masukan_id IS NOT NULL THEN SELECT laboratorium_id INTO target_lab FROM tindak_lanjut_masukan WHERE id=NEW.asal_masukan_id;
  ELSE target_lab:=owner_lab; END IF;
 ELSE
  SELECT w.laboratorium_id INTO owner_lab FROM versi_pekerjaan_sistu v JOIN pekerjaan_sistu w ON w.id=v.pekerjaan_id WHERE v.id=NEW.versi_id;
  IF TG_TABLE_NAME='peralatan_pekerjaan_sistu' THEN
   IF NEW.alat_id IS NULL THEN target_lab:=owner_lab; ELSE SELECT laboratorium_id INTO target_lab FROM alat_laboratorium WHERE id=NEW.alat_id; END IF;
  ELSIF TG_TABLE_NAME='order_pekerjaan_sistu' THEN SELECT laboratorium_id INTO target_lab FROM permohonan_layanan WHERE id=NEW.permohonan_id;
  ELSE SELECT d.laboratorium_id INTO target_lab FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=NEW.versi_dokumen_id;
  END IF;
 END IF;
 IF owner_lab IS NULL OR owner_lab IS DISTINCT FROM target_lab THEN RAISE EXCEPTION 'Sistu work link laboratory mismatch'; END IF;
 RETURN NEW;
END; $$;
CREATE TRIGGER sistu_m4_version_links BEFORE INSERT ON versi_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_m4_links();
CREATE TRIGGER sistu_m4_equipment_links BEFORE INSERT ON peralatan_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_m4_links();
CREATE TRIGGER sistu_m4_order_links BEFORE INSERT ON order_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_m4_links();
CREATE TRIGGER sistu_m4_proof_links BEFORE INSERT ON bukti_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_m4_links();
CREATE TRIGGER sistu_m4_version_immutable BEFORE UPDATE OR DELETE ON versi_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_m4_equipment_immutable BEFORE UPDATE OR DELETE ON peralatan_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_m4_order_immutable BEFORE UPDATE OR DELETE ON order_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
CREATE TRIGGER sistu_m4_proof_immutable BEFORE UPDATE OR DELETE ON bukti_pekerjaan_sistu FOR EACH ROW EXECUTE FUNCTION sistu_immutable_evidence();
COMMIT;
