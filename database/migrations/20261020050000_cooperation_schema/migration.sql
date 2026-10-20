CREATE TABLE rekaman_kerja_sama (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 jenis varchar(20) NOT NULL CHECK (jenis IN ('AGREEMENT','REPRESENTATION','ACTIVITY')),
 cakupan varchar(16) NOT NULL CHECK (cakupan IN ('SNSU_MRB','SNSU_TK','SNSU')),
 kunci_identitas text NOT NULL CHECK (length(kunci_identitas) BETWEEN 1 AND 1200),
 kunci_sumber text UNIQUE,
 revisi integer NOT NULL DEFAULT 0 CHECK (revisi>=0),
 diperbarui_pada timestamptz(6) NOT NULL DEFAULT now(),
 UNIQUE(cakupan,jenis,kunci_identitas)
);
CREATE TABLE versi_kerja_sama (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 rekaman_id uuid NOT NULL REFERENCES rekaman_kerja_sama(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 urutan integer NOT NULL CHECK (urutan>0),
 induk_id uuid REFERENCES rekaman_kerja_sama(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 data jsonb NOT NULL CHECK (jsonb_typeof(data)='object'),
 alasan text NOT NULL,
 aktor_id uuid REFERENCES pengguna(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 id_permintaan uuid UNIQUE,
 hash_permintaan char(64),
 dicatat_pada timestamptz(6) NOT NULL DEFAULT now(),
 UNIQUE(rekaman_id,urutan),
 CHECK ((id_permintaan IS NULL)=(hash_permintaan IS NULL))
);
CREATE TABLE berkas_kerja_sama (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 cakupan varchar(16) NOT NULL CHECK (cakupan IN ('SNSU_MRB','SNSU_TK','SNSU')),
 checksum_sha256 char(64) NOT NULL CHECK (checksum_sha256~'^[0-9a-f]{64}$'),
 nama_berkas text NOT NULL,
 jenis_media varchar(128) NOT NULL,
 isi bytea NOT NULL CHECK (octet_length(isi)>0 AND octet_length(isi)<=8388608),
 dibuat_pada timestamptz(6) NOT NULL DEFAULT now(),
 UNIQUE(cakupan,checksum_sha256)
);
CREATE TABLE bukti_kerja_sama (
 versi_id uuid NOT NULL REFERENCES versi_kerja_sama(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 berkas_id uuid NOT NULL REFERENCES berkas_kerja_sama(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 referensi text NOT NULL,
 PRIMARY KEY(versi_id,berkas_id)
);
CREATE FUNCTION cooperation_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Cooperation history and source bytes are immutable'; END $$;
CREATE TRIGGER cooperation_versions_immutable BEFORE UPDATE OR DELETE ON versi_kerja_sama FOR EACH ROW EXECUTE FUNCTION cooperation_immutable();
CREATE TRIGGER cooperation_files_immutable BEFORE UPDATE OR DELETE ON berkas_kerja_sama FOR EACH ROW EXECUTE FUNCTION cooperation_immutable();
CREATE TRIGGER cooperation_proofs_immutable BEFORE UPDATE OR DELETE ON bukti_kerja_sama FOR EACH ROW EXECUTE FUNCTION cooperation_immutable();
CREATE FUNCTION cooperation_scope_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_scope text; parent_scope text; parent_kind text;
BEGIN
 IF TG_TABLE_NAME='rekaman_kerja_sama' THEN
  IF NEW.id<>OLD.id OR NEW.jenis<>OLD.jenis OR NEW.cakupan<>OLD.cakupan OR NEW.kunci_sumber IS DISTINCT FROM OLD.kunci_sumber THEN
   RAISE EXCEPTION 'Cooperation identity and source scope are immutable';
  END IF;
 ELSIF TG_TABLE_NAME='versi_kerja_sama' THEN
  IF NEW.induk_id IS NOT NULL THEN
   SELECT cakupan INTO owner_scope FROM rekaman_kerja_sama WHERE id=NEW.rekaman_id AND jenis='ACTIVITY';
   SELECT cakupan,jenis INTO parent_scope,parent_kind FROM rekaman_kerja_sama WHERE id=NEW.induk_id;
   IF owner_scope IS NULL OR owner_scope IS DISTINCT FROM parent_scope OR parent_kind='ACTIVITY' THEN
    RAISE EXCEPTION 'Cooperation activity parent is outside its scope';
   END IF;
  END IF;
 ELSIF TG_TABLE_NAME='bukti_kerja_sama' THEN
  SELECT r.cakupan INTO owner_scope FROM rekaman_kerja_sama r JOIN versi_kerja_sama v ON v.rekaman_id=r.id WHERE v.id=NEW.versi_id;
  SELECT cakupan INTO parent_scope FROM berkas_kerja_sama WHERE id=NEW.berkas_id;
  IF owner_scope IS DISTINCT FROM parent_scope THEN RAISE EXCEPTION 'Cooperation proof is outside its scope'; END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER cooperation_identity_guard BEFORE UPDATE ON rekaman_kerja_sama FOR EACH ROW EXECUTE FUNCTION cooperation_scope_guard();
CREATE TRIGGER cooperation_parent_guard BEFORE INSERT ON versi_kerja_sama FOR EACH ROW EXECUTE FUNCTION cooperation_scope_guard();
CREATE TRIGGER cooperation_proof_guard BEFORE INSERT ON bukti_kerja_sama FOR EACH ROW EXECUTE FUNCTION cooperation_scope_guard();
