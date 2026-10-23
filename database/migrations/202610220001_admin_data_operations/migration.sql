-- Additive operations storage only. No source batches, business records, accounts or grants.
CREATE TABLE operasi_data_pekerjaan (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 source_sha256 char(64) NOT NULL CHECK (source_sha256 ~ '^[0-9a-f]{64}$'),
 adapter_version varchar(64) NOT NULL CHECK (length(adapter_version) > 0),
 operation_type varchar(32) NOT NULL DEFAULT 'inspect_sparta'
  CHECK (operation_type = 'inspect_sparta'),
 storage_key varchar(160) NOT NULL
  CHECK (storage_key ~ '^[A-Za-z0-9][A-Za-z0-9_.-]{0,159}$'),
 filename varchar(255) NOT NULL CHECK (length(filename) > 0),
 size_bytes bigint NOT NULL CHECK (size_bytes > 0),
 state varchar(16) NOT NULL DEFAULT 'QUEUED'
  CHECK (state IN ('QUEUED','RUNNING','INSPECTED','FAILED','CANCELLED')),
 phase varchar(64) NOT NULL DEFAULT 'QUEUED' CHECK (length(phase) > 0),
 attempt integer NOT NULL DEFAULT 0 CHECK (attempt >= 0),
 progress_completed bigint NOT NULL DEFAULT 0 CHECK (progress_completed >= 0),
 progress_total bigint CHECK (progress_total >= 0),
 progress_unit varchar(32),
 inspection jsonb NOT NULL DEFAULT '{}'
  CHECK (jsonb_typeof(inspection) = 'object' AND octet_length(inspection::text) <= 262144),
 summary jsonb NOT NULL DEFAULT '{}'
  CHECK (jsonb_typeof(summary) = 'object' AND octet_length(summary::text) <= 65536),
 error_code varchar(64),
 error_message varchar(1000),
 lease_owner varchar(128),
 lease_until timestamptz(6),
 heartbeat_at timestamptz(6),
 cancel_requested boolean NOT NULL DEFAULT false,
 creator_id uuid REFERENCES pengguna(id) ON DELETE SET NULL ON UPDATE CASCADE,
 execution_actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL ON UPDATE CASCADE,
 created_at timestamptz(6) NOT NULL DEFAULT now(),
 updated_at timestamptz(6) NOT NULL DEFAULT now(),
 started_at timestamptz(6),
 finished_at timestamptz(6),
 CONSTRAINT operasi_data_pekerjaan_identity_key UNIQUE (operation_type, adapter_version, source_sha256),
 CHECK (progress_total IS NULL OR progress_completed <= progress_total),
 CHECK ((lease_owner IS NULL) = (lease_until IS NULL))
);
CREATE INDEX operasi_data_pekerjaan_claim_idx ON operasi_data_pekerjaan(state,lease_until,created_at);
CREATE INDEX operasi_data_pekerjaan_created_idx ON operasi_data_pekerjaan(created_at);
CREATE INDEX operasi_data_pekerjaan_creator_idx ON operasi_data_pekerjaan(creator_id);
CREATE INDEX operasi_data_pekerjaan_executor_idx ON operasi_data_pekerjaan(execution_actor_id);

CREATE TABLE operasi_data_peristiwa (
 id bigserial PRIMARY KEY,
 job_id uuid REFERENCES operasi_data_pekerjaan(id) ON DELETE RESTRICT ON UPDATE CASCADE,
 event_type varchar(64) NOT NULL CHECK (length(event_type) > 0),
 state varchar(16),
 phase varchar(64),
 message varchar(1000) NOT NULL,
 metadata jsonb NOT NULL DEFAULT '{}'
  CHECK (jsonb_typeof(metadata) = 'object' AND octet_length(metadata::text) <= 16384),
 occurred_at timestamptz(6) NOT NULL DEFAULT now(),
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL ON UPDATE CASCADE
);
CREATE INDEX operasi_data_peristiwa_job_idx ON operasi_data_peristiwa(job_id,occurred_at);
CREATE INDEX operasi_data_peristiwa_time_idx ON operasi_data_peristiwa(occurred_at,id);
CREATE INDEX operasi_data_peristiwa_type_idx ON operasi_data_peristiwa(event_type,occurred_at);
CREATE INDEX operasi_data_peristiwa_actor_idx ON operasi_data_peristiwa(actor_id);
-- SQL-only partial index: Prisma schema does not represent the runtime retention predicate.
CREATE INDEX operasi_data_peristiwa_runtime_id_idx ON operasi_data_peristiwa(id DESC) WHERE job_id IS NULL;

CREATE TABLE operasi_data_telemetri (
 bucket_minute timestamptz(6) NOT NULL CHECK (date_trunc('minute',bucket_minute) = bucket_minute),
 method varchar(10) NOT NULL CHECK (method IN ('GET','HEAD','POST','PUT','PATCH','DELETE','OPTIONS','OTHER')),
 route varchar(160) NOT NULL CHECK (length(route) > 0),
 status_class smallint NOT NULL CHECK (status_class BETWEEN 1 AND 5),
 request_count bigint NOT NULL DEFAULT 0 CHECK (request_count >= 0),
 error_count bigint NOT NULL DEFAULT 0 CHECK (error_count >= 0 AND error_count <= request_count),
 duration_sum_ms double precision NOT NULL DEFAULT 0
  CHECK (duration_sum_ms >= 0 AND duration_sum_ms < 'Infinity'::double precision),
 duration_histogram jsonb NOT NULL DEFAULT '{}'
  CHECK (jsonb_typeof(duration_histogram) = 'object' AND octet_length(duration_histogram::text) <= 8192),
 updated_at timestamptz(6) NOT NULL DEFAULT now(),
 PRIMARY KEY(bucket_minute,method,route,status_class)
);
CREATE INDEX operasi_data_telemetri_route_idx ON operasi_data_telemetri(route,bucket_minute);

CREATE FUNCTION admin_data_upload_identity_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.id IS DISTINCT FROM OLD.id
  OR NEW.source_sha256 IS DISTINCT FROM OLD.source_sha256
  OR NEW.adapter_version IS DISTINCT FROM OLD.adapter_version
  OR NEW.operation_type IS DISTINCT FROM OLD.operation_type
  OR NEW.storage_key IS DISTINCT FROM OLD.storage_key
  OR NEW.filename IS DISTINCT FROM OLD.filename
  OR NEW.size_bytes IS DISTINCT FROM OLD.size_bytes
  OR (NEW.creator_id IS DISTINCT FROM OLD.creator_id AND NEW.creator_id IS NOT NULL)
  OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
  RAISE EXCEPTION 'Admin data upload identity is immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER admin_data_upload_identity_immutable BEFORE UPDATE ON operasi_data_pekerjaan
 FOR EACH ROW EXECUTE FUNCTION admin_data_upload_identity_guard();

-- Event content is append-only; actor may become NULL when its IAM user is deleted.
-- Retention can delete old operational events. Durable action audit uses peristiwa_audit.
CREATE FUNCTION admin_data_event_content_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.id IS DISTINCT FROM OLD.id
  OR NEW.job_id IS DISTINCT FROM OLD.job_id
  OR NEW.event_type IS DISTINCT FROM OLD.event_type
  OR NEW.state IS DISTINCT FROM OLD.state
  OR NEW.phase IS DISTINCT FROM OLD.phase
  OR NEW.message IS DISTINCT FROM OLD.message
  OR NEW.metadata IS DISTINCT FROM OLD.metadata
  OR NEW.occurred_at IS DISTINCT FROM OLD.occurred_at
  OR (NEW.actor_id IS DISTINCT FROM OLD.actor_id AND NEW.actor_id IS NOT NULL) THEN
  RAISE EXCEPTION 'Admin data event content is immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER admin_data_event_content_immutable BEFORE UPDATE ON operasi_data_peristiwa
 FOR EACH ROW EXECUTE FUNCTION admin_data_event_content_guard();
