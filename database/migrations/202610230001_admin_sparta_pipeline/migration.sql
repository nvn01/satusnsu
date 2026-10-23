-- Additive staging/publication storage. No source SQL or business rows are executed here.
CREATE TABLE sparta_calon (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 upload_id uuid NOT NULL REFERENCES operasi_data_pekerjaan(id) ON DELETE RESTRICT,
 adapter_version varchar(64) NOT NULL,
 request_id uuid NOT NULL UNIQUE,
 baseline_batch_id uuid REFERENCES batch_impor(id) ON DELETE RESTRICT,
 baseline_revision bigint NOT NULL DEFAULT 0 CHECK(baseline_revision>=0),
 mapping_revision integer NOT NULL DEFAULT 0 CHECK(mapping_revision>=0),
 state varchar(16) NOT NULL CHECK(state IN('QUEUED','RUNNING','READY','BLOCKED','FAILED','CANCELLED')),
 phase varchar(64) NOT NULL,
 attempt integer NOT NULL DEFAULT 0 CHECK(attempt>=0),
 creator_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,
 lease_owner varchar(128), lease_until timestamptz(6), heartbeat_at timestamptz(6),
 cancel_requested boolean NOT NULL DEFAULT false,
 processed_rows integer NOT NULL DEFAULT 0 CHECK(processed_rows>=0),
 extraction jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(extraction)='object' AND octet_length(extraction::text)<=262144),
 comparison jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(comparison)='object' AND octet_length(comparison::text)<=262144),
 error_code varchar(64),error_message varchar(1000),
 created_at timestamptz(6) NOT NULL DEFAULT now(),updated_at timestamptz(6) NOT NULL DEFAULT now(),finished_at timestamptz(6),
 CHECK((lease_owner IS NULL)=(lease_until IS NULL))
);
CREATE UNIQUE INDEX sparta_calon_one_active_upload ON sparta_calon(upload_id) WHERE state IN('QUEUED','RUNNING');
CREATE INDEX sparta_calon_claim_idx ON sparta_calon(state,lease_until,created_at);
CREATE INDEX sparta_calon_upload_idx ON sparta_calon(upload_id,created_at DESC);
CREATE TABLE sparta_baris_calon (
 candidate_id uuid NOT NULL REFERENCES sparta_calon(id) ON DELETE CASCADE,
 source_table varchar(96) NOT NULL,
 source_key integer NOT NULL CHECK(source_key>=0),
 source_ordinal integer NOT NULL CHECK(source_ordinal>0),
 payload jsonb NOT NULL CHECK(jsonb_typeof(payload)='object' AND octet_length(payload::text)<=2097152),
 PRIMARY KEY(candidate_id,source_table,source_key)
);
CREATE TABLE sparta_hasil_validasi (
 id bigserial PRIMARY KEY,candidate_id uuid NOT NULL REFERENCES sparta_calon(id) ON DELETE CASCADE,
 rule varchar(64) NOT NULL,severity varchar(16) NOT NULL CHECK(severity IN('BLOCK','WARNING','INFO')),
 source_table varchar(96),affected integer NOT NULL CHECK(affected>=0),
 sample_keys jsonb NOT NULL DEFAULT '[]' CHECK(jsonb_typeof(sample_keys)='array' AND octet_length(sample_keys::text)<=8192),
 message varchar(1000) NOT NULL,
 UNIQUE(candidate_id,rule,source_table)
);
CREATE TABLE sparta_publikasi (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),candidate_id uuid REFERENCES sparta_calon(id) ON DELETE RESTRICT,
 batch_id uuid NOT NULL REFERENCES batch_impor(id) ON DELETE RESTRICT,
 previous_id uuid REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 action varchar(16) NOT NULL CHECK(action IN('BASELINE','PUBLISH','ROLLBACK')),
 revision bigint NOT NULL UNIQUE CHECK(revision>=0),
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,
 request_id uuid NOT NULL UNIQUE,reason varchar(1000) NOT NULL,
 declared_source_date date,adapter_version varchar(64) NOT NULL,
 manifest jsonb NOT NULL CHECK(jsonb_typeof(manifest)='object' AND octet_length(manifest::text)<=262144),
 created_at timestamptz(6) NOT NULL DEFAULT now()
);
CREATE TABLE sparta_aktif (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 publication_id uuid NOT NULL UNIQUE REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 revision bigint NOT NULL CHECK(revision>=0)
);
CREATE TABLE sparta_versi_proyeksi (
 publication_id uuid NOT NULL REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 entity varchar(32) NOT NULL CHECK(entity IN('permohonan_layanan','katalog_layanan','aktivitas_layanan','pihak_layanan','rincian_layanan')),
 canonical_id uuid NOT NULL,
 source_key varchar(256) NOT NULL,
 payload jsonb NOT NULL CHECK(jsonb_typeof(payload)='object'),
 PRIMARY KEY(publication_id,entity,canonical_id),UNIQUE(publication_id,entity,source_key)
);
CREATE TABLE sparta_mapping (
 revision integer NOT NULL CHECK(revision>0),source_alias varchar(96) NOT NULL,
 laboratory_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,reason varchar(1000) NOT NULL,
 created_at timestamptz(6) NOT NULL DEFAULT now(),PRIMARY KEY(revision,source_alias)
);

-- The fallback is the already accepted complete raw snapshot, not an arbitrary
-- recent workbook. A publication switches this pointer atomically with projections.
CREATE FUNCTION admin_sparta_active_batch() RETURNS uuid LANGUAGE sql STABLE AS $$
 SELECT COALESCE(
  (SELECT p.batch_id FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id WHERE a.singleton),
  (SELECT b.id FROM batch_impor b WHERE b.sistem_sumber='SPARTA' AND b.status='APPLIED'
   AND (SELECT count(*) FROM cakupan_impor c WHERE c.batch_impor_id=b.id)=95
   ORDER BY b.diterapkan_pada DESC NULLS LAST,b.id DESC LIMIT 1))
$$;

-- Candidate payloads stay private; published lineage and projection versions are
-- retained. No policy here deletes imported rows, audit, proofs or local work.
