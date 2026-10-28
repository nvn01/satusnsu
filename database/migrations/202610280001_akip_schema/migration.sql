-- AKIP workflow: additive schema only. Source/business records are not seeded.
-- Rollback is a reviewed forward migration; preserve immutable evidence/history.
CREATE TABLE akip_rekaman (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 jenis varchar(32) NOT NULL CHECK (jenis IN ('INDICATOR','RO_ACTIVITY','RO_FINANCE','RISK','NEW_SERVICE','CMC_REPORTED','NARASUMBER','EVENT','COOPERATION','ILC','RECALIBRATION','PUBLICATION','GUIDE','DEVELOPMENT','INTERNATIONAL','PEER_REVIEW','REVENUE','SERVICE_RECONCILIATION')),
 cakupan varchar(8) NOT NULL CHECK (cakupan IN ('MRB','TK','SNSU')),
 tahun integer NOT NULL CHECK (tahun BETWEEN 2000 AND 2100),
 periode varchar(7) NOT NULL DEFAULT '' CHECK (periode='' OR periode ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
 kunci_sumber varchar(128) NOT NULL,
 revisi integer NOT NULL DEFAULT 0 CHECK (revisi>=0),
 dibuat_pada timestamptz NOT NULL DEFAULT now(),
 diperbarui_pada timestamptz NOT NULL DEFAULT now(),
 UNIQUE(jenis,cakupan,tahun,periode,kunci_sumber),
 CHECK(periode='' OR left(periode,4)=tahun::text)
);
CREATE INDEX akip_rekaman_filter_idx ON akip_rekaman(tahun,cakupan,jenis,periode);

CREATE TABLE akip_versi_rekaman (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 rekaman_id uuid NOT NULL REFERENCES akip_rekaman(id) ON DELETE RESTRICT,
 urutan integer NOT NULL CHECK(urutan>0),
 data jsonb NOT NULL CHECK(jsonb_typeof(data)='object'),
 sidik_data char(64) NOT NULL,
 referensi_sumber text NOT NULL,
 baris_impor_id bigint REFERENCES baris_impor(id) ON DELETE RESTRICT,
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz NOT NULL DEFAULT now(),
 UNIQUE(rekaman_id,urutan),
 UNIQUE(rekaman_id,id)
);
CREATE INDEX akip_versi_sumber_idx ON akip_versi_rekaman(baris_impor_id);

CREATE TABLE akip_review (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 versi_id uuid NOT NULL REFERENCES akip_versi_rekaman(id) ON DELETE RESTRICT,
 keputusan varchar(16) NOT NULL CHECK(keputusan IN ('VERIFIED','REJECTED')),
 catatan text NOT NULL CHECK(length(btrim(catatan))>0),
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX akip_review_versi_idx ON akip_review(versi_id,dicatat_pada DESC,id);

CREATE TABLE akip_publikasi (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 rekaman_id uuid NOT NULL REFERENCES akip_rekaman(id) ON DELETE RESTRICT,
 versi_id uuid NOT NULL UNIQUE,
 review_id uuid NOT NULL REFERENCES akip_review(id) ON DELETE RESTRICT,
 catatan text NOT NULL,
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 diterbitkan_pada timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(rekaman_id,versi_id) REFERENCES akip_versi_rekaman(rekaman_id,id) ON DELETE RESTRICT
);
CREATE INDEX akip_publikasi_rekaman_idx ON akip_publikasi(rekaman_id,diterbitkan_pada DESC,id);

CREATE TABLE akip_impor (
 batch_id uuid PRIMARY KEY REFERENCES batch_impor(id) ON DELETE RESTRICT,
 tahun integer NOT NULL CHECK(tahun BETWEEN 2000 AND 2100),
 periode varchar(7) NOT NULL DEFAULT '',
 cakupan varchar(8) NOT NULL CHECK(cakupan IN ('MRB','TK','SNSU')),
 status varchar(16) NOT NULL DEFAULT 'PREVIEW' CHECK(status IN ('PREVIEW','PARTIAL','APPLIED')),
 revisi integer NOT NULL DEFAULT 1 CHECK(revisi>0),
 peringatan jsonb NOT NULL DEFAULT '[]'::jsonb CHECK(jsonb_typeof(peringatan)='array'),
 isi_berkas bytea NOT NULL CHECK(octet_length(isi_berkas)<=16777216),
 CHECK(periode='' OR periode ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' AND left(periode,4)=tahun::text)
);
CREATE TABLE akip_kandidat_impor (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 baris_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
 jenis varchar(32) NOT NULL,
 cakupan varchar(8) NOT NULL CHECK(cakupan IN ('MRB','TK','SNSU')),
 tahun integer NOT NULL CHECK(tahun BETWEEN 2000 AND 2100),
 periode varchar(7) NOT NULL DEFAULT '',
 kunci_sumber varchar(128) NOT NULL,
 klasifikasi varchar(16) NOT NULL CHECK(klasifikasi IN ('NEW','CHANGED','SAME','CONFLICT','INVALID','SKIPPED')),
 data jsonb NOT NULL CHECK(jsonb_typeof(data)='object'),
 UNIQUE(baris_id,jenis,cakupan,tahun,periode,kunci_sumber)
);
CREATE INDEX akip_kandidat_baris_idx ON akip_kandidat_impor(baris_id,klasifikasi);
CREATE TABLE akip_impor_diterapkan (
 kandidat_id uuid PRIMARY KEY REFERENCES akip_kandidat_impor(id) ON DELETE RESTRICT,
 versi_id uuid NOT NULL UNIQUE REFERENCES akip_versi_rekaman(id) ON DELETE RESTRICT,
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE akip_tindakan (
 id_permintaan uuid PRIMARY KEY,
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 jenis varchar(24) NOT NULL,
 hash_permintaan char(64) NOT NULL,
 rekaman_id uuid REFERENCES akip_rekaman(id) ON DELETE RESTRICT,
 versi_id uuid REFERENCES akip_versi_rekaman(id) ON DELETE RESTRICT,
 batch_id uuid REFERENCES batch_impor(id) ON DELETE RESTRICT,
 hasil jsonb NOT NULL CHECK(jsonb_typeof(hasil)='object'),
 dicatat_pada timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX akip_tindakan_rekaman_idx ON akip_tindakan(rekaman_id,dicatat_pada DESC);

CREATE FUNCTION akip_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'AKIP evidence and history are append-only' USING ERRCODE='55000';
END;
$$;
CREATE TRIGGER akip_versi_immutable BEFORE UPDATE OR DELETE ON akip_versi_rekaman FOR EACH ROW EXECUTE FUNCTION akip_immutable();
CREATE TRIGGER akip_review_immutable BEFORE UPDATE OR DELETE ON akip_review FOR EACH ROW EXECUTE FUNCTION akip_immutable();
CREATE TRIGGER akip_publikasi_immutable BEFORE UPDATE OR DELETE ON akip_publikasi FOR EACH ROW EXECUTE FUNCTION akip_immutable();
CREATE TRIGGER akip_applied_immutable BEFORE UPDATE OR DELETE ON akip_impor_diterapkan FOR EACH ROW EXECUTE FUNCTION akip_immutable();
CREATE TRIGGER akip_candidate_immutable BEFORE UPDATE OR DELETE ON akip_kandidat_impor FOR EACH ROW EXECUTE FUNCTION akip_immutable();
CREATE TRIGGER akip_tindakan_immutable BEFORE UPDATE OR DELETE ON akip_tindakan FOR EACH ROW EXECUTE FUNCTION akip_immutable();

CREATE FUNCTION akip_import_content_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.isi_berkas IS DISTINCT FROM OLD.isi_berkas OR NEW.tahun IS DISTINCT FROM OLD.tahun
 OR NEW.periode IS DISTINCT FROM OLD.periode OR NEW.cakupan IS DISTINCT FROM OLD.cakupan
 OR NEW.peringatan IS DISTINCT FROM OLD.peringatan THEN
  RAISE EXCEPTION 'AKIP source content and declared scope are immutable' USING ERRCODE='55000';
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER akip_import_source_immutable BEFORE UPDATE ON akip_impor FOR EACH ROW EXECUTE FUNCTION akip_import_content_immutable();

CREATE FUNCTION akip_record_identity_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.jenis IS DISTINCT FROM OLD.jenis OR NEW.cakupan IS DISTINCT FROM OLD.cakupan
 OR NEW.tahun IS DISTINCT FROM OLD.tahun OR NEW.periode IS DISTINCT FROM OLD.periode
 OR NEW.kunci_sumber IS DISTINCT FROM OLD.kunci_sumber THEN
  RAISE EXCEPTION 'AKIP record identity is immutable' USING ERRCODE='55000';
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER akip_record_identity_immutable BEFORE UPDATE ON akip_rekaman FOR EACH ROW EXECUTE FUNCTION akip_record_identity_immutable();

-- Existing general portal metrics do not encode immutable definition versions,
-- source-row reconciliation, explicit drafts or append-only review. They remain
-- untouched. AKIP reuses the shared batch_impor/baris_impor source ledger.
