CREATE TABLE sparta_mapping_versi (
 revision integer PRIMARY KEY CHECK(revision>0),entry_count integer NOT NULL CHECK(entry_count BETWEEN 0 AND 32),
 reason varchar(1000) NOT NULL,actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,
 created_at timestamptz(6) NOT NULL DEFAULT now()
);
CREATE FUNCTION admin_sparta_mapping_revision() RETURNS integer LANGUAGE sql STABLE AS $$
 SELECT GREATEST(COALESCE((SELECT max(revision) FROM sparta_mapping_versi),0),COALESCE((SELECT max(revision) FROM sparta_mapping),0))
$$;
CREATE TABLE operasi_konfigurasi_tindakan (
 request_id uuid PRIMARY KEY,kind varchar(16) NOT NULL CHECK(kind IN('SETTINGS','MAPPING','CLEANUP')),
 request_hash char(64) NOT NULL,actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,
 result jsonb NOT NULL CHECK(jsonb_typeof(result)='object'),created_at timestamptz(6) NOT NULL DEFAULT now()
);
ALTER TABLE sparta_calon ADD COLUMN artifacts_expired_at timestamptz(6);
