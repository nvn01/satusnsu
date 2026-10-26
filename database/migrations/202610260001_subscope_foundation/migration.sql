-- Shared classification only. No measurement, source status or approval changes.
CREATE TABLE sub_lingkup_laboratorium (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
 kode varchar(64) NOT NULL CHECK (kode ~ '^[a-z][a-z0-9-]{0,63}$'),
 nama text NOT NULL CHECK (length(btrim(nama)) BETWEEN 1 AND 160),
 alias text[] NOT NULL DEFAULT '{}',
 urutan integer NOT NULL DEFAULT 0,
 aktif boolean NOT NULL DEFAULT true,
 referensi_sumber text NOT NULL,
 dibuat_pada timestamptz NOT NULL DEFAULT now(),
 UNIQUE(laboratorium_id,kode), UNIQUE(id,laboratorium_id)
);
CREATE TABLE jenis_pengukuran_sublingkup (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 sub_lingkup_id uuid NOT NULL REFERENCES sub_lingkup_laboratorium(id) ON DELETE RESTRICT,
 kode varchar(64) NOT NULL CHECK (kode ~ '^[a-z][a-z0-9-]{0,63}$'),
 nama text NOT NULL CHECK (length(btrim(nama)) BETWEEN 1 AND 160),
 alias text[] NOT NULL DEFAULT '{}', urutan integer NOT NULL DEFAULT 0,
 UNIQUE(sub_lingkup_id,kode), UNIQUE(id,sub_lingkup_id)
);
CREATE UNIQUE INDEX katalog_layanan_id_laboratorium_key ON katalog_layanan(id,laboratorium_id);
CREATE TABLE pemetaan_katalog_sublingkup (
 katalog_id uuid PRIMARY KEY REFERENCES katalog_layanan(id) ON DELETE RESTRICT,
 laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
 sub_lingkup_id uuid,
 jenis_pengukuran_id uuid,
 status varchar(16) NOT NULL CHECK (status IN ('MAPPED','UNMAPPED','AMBIGUOUS','EXCLUDED')),
 dasar text NOT NULL CHECK (length(btrim(dasar)) BETWEEN 1 AND 2000),
 referensi_sumber text NOT NULL,
 versi_aturan varchar(64) NOT NULL DEFAULT 'subscope-2026-10-v1',
 revisi integer NOT NULL DEFAULT 1 CHECK (revisi>0),
 diperbarui_pada timestamptz NOT NULL DEFAULT now(),
 aktor_id uuid REFERENCES pengguna(id) ON DELETE RESTRICT,
 FOREIGN KEY(katalog_id,laboratorium_id) REFERENCES katalog_layanan(id,laboratorium_id) ON DELETE RESTRICT,
 FOREIGN KEY(sub_lingkup_id,laboratorium_id) REFERENCES sub_lingkup_laboratorium(id,laboratorium_id) ON DELETE RESTRICT,
 FOREIGN KEY(jenis_pengukuran_id,sub_lingkup_id) REFERENCES jenis_pengukuran_sublingkup(id,sub_lingkup_id) ON DELETE RESTRICT,
 CHECK ((status='MAPPED' AND sub_lingkup_id IS NOT NULL) OR
        (status<>'MAPPED' AND sub_lingkup_id IS NULL AND jenis_pengukuran_id IS NULL))
);
CREATE INDEX pemetaan_katalog_sublingkup_lab_idx ON pemetaan_katalog_sublingkup(laboratorium_id,status);
CREATE TABLE riwayat_pemetaan_sublingkup (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
 jenis_entitas varchar(24) NOT NULL CHECK (jenis_entitas IN ('CATALOG','ASSET','PERSONNEL','DOCUMENT','ENVIRONMENT','CAPABILITY','CMC','WORK')),
 entitas_id uuid NOT NULL,
 versi_sumber_id uuid,
 revisi integer NOT NULL CHECK(revisi>0),
 permintaan_id uuid NOT NULL UNIQUE,
 hash_permintaan text NOT NULL,
 sub_lingkup_ids uuid[] NOT NULL DEFAULT '{}',
 jenis_pengukuran_ids uuid[] NOT NULL DEFAULT '{}',
 status varchar(16) NOT NULL CHECK(status IN ('MAPPED','UNMAPPED','AMBIGUOUS','EXCLUDED')),
 dasar text NOT NULL CHECK(length(btrim(dasar)) BETWEEN 1 AND 2000),
 referensi_sumber text NOT NULL,
 aktor_id uuid REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz NOT NULL DEFAULT now(),
 UNIQUE(laboratorium_id,jenis_entitas,entitas_id,revisi),
 CHECK(cardinality(sub_lingkup_ids)<=32 AND cardinality(jenis_pengukuran_ids)<=64),
 CHECK((status='MAPPED' AND cardinality(sub_lingkup_ids)>0) OR
       (status<>'MAPPED' AND cardinality(sub_lingkup_ids)=0 AND cardinality(jenis_pengukuran_ids)=0))
);
CREATE INDEX riwayat_pemetaan_sublingkup_latest_idx ON riwayat_pemetaan_sublingkup(laboratorium_id,jenis_entitas,entitas_id,revisi DESC);

CREATE FUNCTION guard_subscope_mapping_history() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_lab uuid; prior_revision integer;
BEGIN
 IF TG_OP<>'INSERT' THEN RAISE EXCEPTION 'Subscope mapping history is append only' USING ERRCODE='23514'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.laboratorium_id::text||NEW.jenis_entitas||NEW.entitas_id::text,261026));
 CASE NEW.jenis_entitas
 WHEN 'CATALOG' THEN SELECT laboratorium_id INTO owner_lab FROM katalog_layanan WHERE id=NEW.entitas_id;
 WHEN 'ASSET' THEN SELECT laboratorium_id INTO owner_lab FROM alat_laboratorium WHERE id=NEW.entitas_id;
 WHEN 'PERSONNEL' THEN SELECT laboratorium_id INTO owner_lab FROM personel_laboratorium WHERE id=NEW.entitas_id;
 WHEN 'DOCUMENT' THEN SELECT laboratorium_id INTO owner_lab FROM dokumen_laboratorium WHERE id=NEW.entitas_id;
 WHEN 'ENVIRONMENT' THEN SELECT laboratorium_id INTO owner_lab FROM seri_lingkungan WHERE id=NEW.entitas_id;
 WHEN 'CAPABILITY' THEN SELECT laboratorium_id INTO owner_lab FROM rekaman_kapabilitas WHERE id=NEW.entitas_id;
 WHEN 'CMC' THEN SELECT laboratorium_id INTO owner_lab FROM kemampuan_cmc WHERE id=NEW.entitas_id;
 WHEN 'WORK' THEN SELECT laboratorium_id INTO owner_lab FROM pekerjaan_sistu WHERE id=NEW.entitas_id;
 ELSE RAISE EXCEPTION 'Unknown mapping source' USING ERRCODE='23514';
 END CASE;
 IF owner_lab IS DISTINCT FROM NEW.laboratorium_id THEN RAISE EXCEPTION 'Mapping source must belong to its laboratory' USING ERRCODE='23514'; END IF;
 IF NEW.jenis_entitas='CATALOG' AND (cardinality(NEW.sub_lingkup_ids)>1 OR cardinality(NEW.jenis_pengukuran_ids)>1)
 THEN RAISE EXCEPTION 'A catalogue has one attribution or an explicit ambiguous state' USING ERRCODE='23514'; END IF;
 IF NEW.versi_sumber_id IS NOT NULL AND (NEW.jenis_entitas<>'CAPABILITY' OR NOT EXISTS(
  SELECT 1 FROM versi_kapabilitas WHERE id=NEW.versi_sumber_id AND rekaman_id=NEW.entitas_id))
 THEN RAISE EXCEPTION 'Mapping source version must belong to its capability' USING ERRCODE='23514'; END IF;
 IF cardinality(NEW.sub_lingkup_ids)<>(SELECT count(DISTINCT x) FROM unnest(NEW.sub_lingkup_ids) x)
 OR cardinality(NEW.jenis_pengukuran_ids)<>(SELECT count(DISTINCT x) FROM unnest(NEW.jenis_pengukuran_ids) x)
 OR EXISTS(SELECT 1 FROM unnest(NEW.sub_lingkup_ids) x LEFT JOIN sub_lingkup_laboratorium s ON s.id=x AND s.laboratorium_id=NEW.laboratorium_id AND s.aktif WHERE s.id IS NULL)
 OR EXISTS(SELECT 1 FROM unnest(NEW.jenis_pengukuran_ids) x LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=x AND d.sub_lingkup_id=ANY(NEW.sub_lingkup_ids) WHERE d.id IS NULL)
 THEN RAISE EXCEPTION 'Mapping targets must be unique and in the source laboratory' USING ERRCODE='23514'; END IF;
 SELECT COALESCE(max(revisi),0) INTO prior_revision FROM riwayat_pemetaan_sublingkup
 WHERE laboratorium_id=NEW.laboratorium_id AND jenis_entitas=NEW.jenis_entitas AND entitas_id=NEW.entitas_id;
 IF NEW.revisi<>prior_revision+1 THEN RAISE EXCEPTION 'Mapping revision changed' USING ERRCODE='40001'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER riwayat_pemetaan_sublingkup_guard BEFORE INSERT OR UPDATE OR DELETE ON riwayat_pemetaan_sublingkup
 FOR EACH ROW EXECUTE FUNCTION guard_subscope_mapping_history();

CREATE FUNCTION subscope_assignments(p_lab uuid,p_kind text,p_entity uuid,p_fields text[])
RETURNS TABLE(subscope_id uuid,measurement_id uuid,mapping_state text,basis text)
LANGUAGE plpgsql STABLE AS $$
DECLARE e riwayat_pemetaan_sublingkup%ROWTYPE; c pemetaan_katalog_sublingkup%ROWTYPE;
        entity_kind text; recognized integer; unrecognized integer;
BEGIN
 entity_kind:=CASE WHEN p_kind IN ('METHOD','SCOPE','ASSURANCE') THEN 'CAPABILITY'
                   WHEN p_kind IN ('INSITU','IMPROVEMENT','CORRECTION') THEN 'WORK' ELSE p_kind END;
 SELECT * INTO e FROM riwayat_pemetaan_sublingkup
 WHERE laboratorium_id=p_lab AND jenis_entitas=entity_kind AND entitas_id=p_entity ORDER BY revisi DESC LIMIT 1;
 IF FOUND AND (e.versi_sumber_id IS NULL OR e.versi_sumber_id=(
  SELECT id FROM versi_kapabilitas WHERE rekaman_id=p_entity ORDER BY urutan DESC LIMIT 1)) THEN
  IF e.status='MAPPED' THEN
   RETURN QUERY SELECT g.id,d.id,e.status::text,e.dasar FROM unnest(e.sub_lingkup_ids) g(id)
    LEFT JOIN jenis_pengukuran_sublingkup d ON d.sub_lingkup_id=g.id AND d.id=ANY(e.jenis_pengukuran_ids);
  ELSE RETURN QUERY SELECT NULL::uuid,NULL::uuid,e.status::text,e.dasar; END IF;
  RETURN;
 END IF;
 IF entity_kind='CATALOG' THEN
  SELECT * INTO c FROM pemetaan_katalog_sublingkup WHERE katalog_id=p_entity AND laboratorium_id=p_lab;
  IF FOUND THEN RETURN QUERY SELECT c.sub_lingkup_id,c.jenis_pengukuran_id,c.status::text,c.dasar; RETURN; END IF;
 END IF;
 SELECT count(*) FILTER(WHERE matched),count(*) FILTER(WHERE NOT matched) INTO recognized,unrecognized FROM (
  SELECT EXISTS(SELECT 1 FROM sub_lingkup_laboratorium s
    LEFT JOIN jenis_pengukuran_sublingkup d ON d.sub_lingkup_id=s.id
    WHERE s.laboratorium_id=p_lab AND s.aktif
    AND (lower(btrim(f))=lower(s.nama) OR lower(btrim(f))=s.kode OR lower(btrim(f))=ANY(s.alias)
      OR lower(btrim(f))=lower(d.nama) OR lower(btrim(f))=d.kode OR lower(btrim(f))=ANY(d.alias))) matched
  FROM unnest(COALESCE(p_fields,'{}'::text[])) f WHERE btrim(f)<>''
 ) q;
 IF recognized=0 THEN RETURN QUERY SELECT NULL::uuid,NULL::uuid,'UNMAPPED'::text,'NO_EXACT_MAPPING'::text; RETURN; END IF;
 IF unrecognized>0 THEN RETURN QUERY SELECT NULL::uuid,NULL::uuid,'AMBIGUOUS'::text,'PARTIAL_LABEL_MAPPING'::text; RETURN; END IF;
 RETURN QUERY SELECT DISTINCT s.id,COALESCE(d.id,
  (SELECT min(one.id::text)::uuid FROM jenis_pengukuran_sublingkup one WHERE one.sub_lingkup_id=s.id HAVING count(*)=1)),
  'MAPPED'::text,'EXACT_SOURCE_LABEL'::text
 FROM sub_lingkup_laboratorium s
 LEFT JOIN jenis_pengukuran_sublingkup d ON d.sub_lingkup_id=s.id AND EXISTS(
  SELECT 1 FROM unnest(COALESCE(p_fields,'{}'::text[])) f
  WHERE lower(btrim(f))=lower(d.nama) OR lower(btrim(f))=d.kode OR lower(btrim(f))=ANY(d.alias))
 WHERE s.laboratorium_id=p_lab AND s.aktif AND EXISTS(
  SELECT 1 FROM unnest(COALESCE(p_fields,'{}'::text[])) f
  WHERE lower(btrim(f))=lower(s.nama) OR lower(btrim(f))=s.kode OR lower(btrim(f))=ANY(s.alias)
    OR d.id IS NOT NULL AND (lower(btrim(f))=lower(d.nama) OR lower(btrim(f))=d.kode OR lower(btrim(f))=ANY(d.alias)));
END $$;

CREATE VIEW subscope_record_facts AS
WITH records AS (
 SELECT a.laboratorium_id lab,'ASSET'::text kind,a.id,a.nama title,a.lingkup_penggunaan fields,
 a.status_rekaman state,NULL::integer source_year,NULL::date source_date,a.revisi revision FROM alat_laboratorium a
 UNION ALL SELECT p.laboratorium_id,'PERSONNEL',p.id,p.nama,p.lingkup,p.status_rekaman,p.tahun_sumber,NULL::date,p.revisi FROM personel_laboratorium p
 UNION ALL SELECT d.laboratorium_id,'DOCUMENT',d.id,d.judul,d.lingkup_penggunaan,d.status_rekaman,NULL::integer,NULL::date,d.revisi FROM dokumen_laboratorium d
 UNION ALL SELECT s.laboratorium_id,'ENVIRONMENT',s.id,s.ruang||' · '||s.parameter,'{}'::text[],s.status_rekaman,s.tahun,NULL::date,s.revisi FROM seri_lingkungan s
 UNION ALL SELECT r.laboratorium_id,r.jenis,r.id,v.judul,v.lingkup,v.status_rekaman,
 COALESCE(v.tahun,extract(year FROM v.tanggal)::int),v.tanggal,r.revisi
 FROM rekaman_kapabilitas r JOIN LATERAL(SELECT * FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true
 UNION ALL SELECT c.laboratorium_id,'CMC',c.id,c.judul,'{}'::text[],c.status::text,c.tahun_pengajuan,c.diajukan_pada,c.revisi_catatan
 FROM kemampuan_cmc c WHERE length(btrim(c.judul))>0
 UNION ALL SELECT w.laboratorium_id,w.jenis,w.id,v.rekaman->>'title',
 CASE WHEN jsonb_typeof(v.rekaman->'fields')='array' THEN ARRAY(SELECT jsonb_array_elements_text(v.rekaman->'fields')) ELSE '{}'::text[] END,
 v.rekaman->>'state',COALESCE(NULLIF(v.rekaman->>'year','0')::int,NULLIF(left(v.rekaman->>'date',4),'')::int),
 NULLIF(v.rekaman->>'date','')::date,w.revisi FROM pekerjaan_sistu w
 JOIN LATERAL(SELECT * FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id ORDER BY urutan DESC LIMIT 1) v ON true
)
SELECT r.*,m.subscope_id,m.measurement_id,m.mapping_state,m.basis
FROM records r CROSS JOIN LATERAL subscope_assignments(r.lab,r.kind,r.id,r.fields) m
WHERE r.state<>'ARCHIVED';

CREATE VIEW subscope_service_facts AS
WITH catalogue_mapping AS MATERIALIZED (
 SELECT k.id,k.laboratorium_id,m.subscope_id,m.measurement_id,m.mapping_state,m.basis
 FROM sparta_katalog_aktif k CROSS JOIN LATERAL subscope_assignments(k.laboratorium_id,'CATALOG',k.id,'{}'::text[]) m
)
SELECT p.id,COALESCE(p.laboratorium_id,k.laboratorium_id) lab,p.katalog_layanan_id catalog_id,
 m.subscope_id,m.measurement_id,COALESCE(m.mapping_state,'UNMAPPED') mapping_state,COALESCE(m.basis,'NO_EXACT_MAPPING') basis,
 p.tanggal_daftar registered_on,c.tanggal_pengesahan authorized_on,c.nomor_sertifikat certificate_no,
 p.tanggal_terima_lab received_lab_on,p.status_analitik source_status,p.insitu
FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
LEFT JOIN fakta_sertifikat c ON c.permohonan_id=p.id
LEFT JOIN catalogue_mapping m ON m.id=p.katalog_layanan_id AND (m.laboratorium_id=p.laboratorium_id OR p.laboratorium_id IS NULL)
WHERE p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber;
