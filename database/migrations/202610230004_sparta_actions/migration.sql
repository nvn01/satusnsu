CREATE TABLE sparta_tindakan (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),request_id uuid NOT NULL UNIQUE,
 action varchar(16) NOT NULL CHECK(action IN('PUBLISH','ROLLBACK')),
 candidate_id uuid REFERENCES sparta_calon(id) ON DELETE RESTRICT,
 target_publication_id uuid REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 expected_revision bigint NOT NULL CHECK(expected_revision>=0),
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,
 reason varchar(1000) NOT NULL CHECK(length(btrim(reason))>=8),declared_source_date date,
 acknowledge_unknown_cutoff boolean NOT NULL DEFAULT false,
 state varchar(16) NOT NULL CHECK(state IN('QUEUED','RUNNING','APPLIED','FAILED','CANCELLED')),
 phase varchar(64) NOT NULL,attempt integer NOT NULL DEFAULT 0 CHECK(attempt>=0),
 lease_owner varchar(128),lease_until timestamptz(6),heartbeat_at timestamptz(6),
 result_publication_id uuid REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 error_code varchar(64),error_message varchar(1000),
 created_at timestamptz(6) NOT NULL DEFAULT now(),updated_at timestamptz(6) NOT NULL DEFAULT now(),finished_at timestamptz(6),
 CHECK((action='PUBLISH' AND candidate_id IS NOT NULL AND target_publication_id IS NULL)
    OR(action='ROLLBACK' AND candidate_id IS NULL AND target_publication_id IS NOT NULL)),
 CHECK((lease_owner IS NULL)=(lease_until IS NULL))
);
CREATE INDEX sparta_tindakan_claim_idx ON sparta_tindakan(state,lease_until,created_at);
CREATE INDEX sparta_tindakan_candidate_idx ON sparta_tindakan(candidate_id,created_at DESC);
