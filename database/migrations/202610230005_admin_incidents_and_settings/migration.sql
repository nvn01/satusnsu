CREATE TABLE operasi_masalah (
 fingerprint char(32) PRIMARY KEY CHECK(fingerprint ~ '^[a-f0-9]{32}$'),
 status varchar(32) NOT NULL CHECK(status IN('new','in_progress','waiting_source','waiting_developer','resolved')),
 revision integer NOT NULL CHECK(revision>0),last_seen_event bigint NOT NULL,
 note varchar(2000) NOT NULL,verification varchar(2000) NOT NULL DEFAULT '',
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,updated_at timestamptz(6) NOT NULL DEFAULT now()
);
CREATE TABLE operasi_masalah_riwayat (
 request_id uuid PRIMARY KEY,fingerprint char(32) NOT NULL REFERENCES operasi_masalah(fingerprint) ON DELETE RESTRICT,
 request_hash char(64) NOT NULL,revision integer NOT NULL,status varchar(32) NOT NULL,note varchar(2000) NOT NULL,
 verification varchar(2000) NOT NULL,last_seen_event bigint NOT NULL,
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,created_at timestamptz(6) NOT NULL DEFAULT now(),UNIQUE(fingerprint,revision)
);
CREATE TABLE operasi_ui_telemetri (
 bucket_minute timestamptz(6) NOT NULL,page varchar(96) NOT NULL,event varchar(32) NOT NULL CHECK(event IN('page_view','frontend_error','export_requested')),
 event_count bigint NOT NULL CHECK(event_count>=0),PRIMARY KEY(bucket_minute,page,event)
);
CREATE TABLE operasi_pengaturan_versi (
 revision integer PRIMARY KEY CHECK(revision>0),retention_days integer NOT NULL CHECK(retention_days BETWEEN 7 AND 90),
 max_upload_bytes bigint NOT NULL CHECK(max_upload_bytes BETWEEN 8388608 AND 536870912),
 storage_quota_bytes bigint NOT NULL CHECK(storage_quota_bytes BETWEEN 268435456 AND 4294967296),
 max_files integer NOT NULL CHECK(max_files BETWEEN 16 AND 256),reason varchar(1000) NOT NULL,
 actor_id uuid REFERENCES pengguna(id) ON DELETE SET NULL,created_at timestamptz(6) NOT NULL DEFAULT now()
);
CREATE FUNCTION admin_sparta_lab(alias text,mapping_version integer) RETURNS uuid LANGUAGE sql STABLE AS $$
 SELECT COALESCE((SELECT m.laboratory_id FROM sparta_mapping m JOIN laboratorium l ON l.id=m.laboratory_id AND l.aktif WHERE m.revision=mapping_version AND m.source_alias=lower(btrim(alias))),
 (SELECT id FROM laboratorium WHERE slug=CASE lower(btrim(alias))
 WHEN 'massa' THEN 'lab-massa' WHEN 'panjang' THEN 'lab-panjang' WHEN 'akustik' THEN 'lab-akustik-vibrasi'
 WHEN 'suhu' THEN 'lab-suhu' WHEN 'pr' THEN 'lab-fotometri-radiometri' WHEN 'kelistrikan' THEN 'lab-kelistrikan'
 WHEN 'waktu&frekuensi' THEN 'lab-waktu-frekuensi' WHEN 'tf' THEN 'lab-waktu-frekuensi'
 WHEN 'radiasipengion' THEN 'lab-radiasi-pengion' WHEN 'metkim' THEN 'lab-kimia'
 WHEN 'kimia' THEN 'lab-kimia' WHEN 'biologi' THEN 'lab-biologi' END))
$$;
