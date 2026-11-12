-- A publication can retain a second source and its reviewed evidence. The active
-- raw batch and the existing five projections still use the V1 contract.
ALTER TABLE sparta_publikasi
 ADD COLUMN v2_batch_id uuid REFERENCES batch_impor(id) ON DELETE RESTRICT,
 ADD COLUMN evidence_origin_id uuid REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 ADD CONSTRAINT sparta_publication_distinct_sources CHECK(v2_batch_id IS NULL OR v2_batch_id <> batch_id),
 ADD CONSTRAINT sparta_publication_evidence_origin CHECK(evidence_origin_id IS NULL OR (action='ROLLBACK' AND v2_batch_id IS NOT NULL AND evidence_origin_id<>id));

ALTER TABLE baris_impor ADD COLUMN id_sumber_teks varchar(32);
CREATE UNIQUE INDEX sparta_import_text_key_idx ON baris_impor(batch_impor_id,lembar_sumber,id_sumber_teks)
 WHERE id_sumber_teks IS NOT NULL;

CREATE TABLE sparta_identitas_versi (
 publication_id uuid NOT NULL REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 schema_version varchar(2) NOT NULL,
 source_table varchar(96) NOT NULL,
 source_key varchar(32) NOT NULL CHECK(source_key ~ '^[1-9][0-9]*$'),
 source_row_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
 permohonan_id uuid REFERENCES permohonan_layanan(id) ON DELETE RESTRICT,
 laboratorium_id uuid REFERENCES laboratorium(id) ON DELETE RESTRICT,
 resolution varchar(16) NOT NULL,
 match_evidence varchar(32),
 counterpart_key varchar(32),
 differences jsonb NOT NULL DEFAULT '[]' CHECK(jsonb_typeof(differences)='array'),
 PRIMARY KEY(publication_id,schema_version,source_key),
 UNIQUE(publication_id,source_row_id),
 CHECK((schema_version='V1' AND source_table='tb_pendaftarankalibrasi' AND resolution='V1_PROJECTION' AND permohonan_id IS NOT NULL)
    OR (schema_version='V2' AND source_table='kalibrasi' AND
        ((resolution='LINKED' AND permohonan_id IS NOT NULL AND match_evidence IS NOT NULL AND match_evidence IN('certificate','source-id-and-order') AND counterpart_key IS NOT NULL)
         OR (resolution IN('V2_ONLY','REVIEW') AND permohonan_id IS NULL))))
);
CREATE INDEX sparta_identity_request_idx ON sparta_identitas_versi(permohonan_id);
CREATE INDEX sparta_identity_lab_idx ON sparta_identitas_versi(publication_id,schema_version,laboratorium_id);

CREATE TABLE sparta_observasi_monitoring (
 publication_id uuid NOT NULL REFERENCES sparta_publikasi(id) ON DELETE RESTRICT,
 source_key varchar(32) NOT NULL CHECK(source_key ~ '^[1-9][0-9]*$'),
 order_schema varchar(2) NOT NULL DEFAULT 'V2' CHECK(order_schema='V2'),
 order_source_key varchar(32) NOT NULL,
 stage_source_key varchar(32) NOT NULL,
 source_row_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
 standard_row_id bigint NOT NULL REFERENCES baris_impor(id) ON DELETE RESTRICT,
 target integer NOT NULL CHECK(target>=0),
 realization integer NOT NULL CHECK(realization>=0),
 source_status varchar(32) NOT NULL,
 PRIMARY KEY(publication_id,source_key),
 UNIQUE(publication_id,order_source_key,stage_source_key),
 FOREIGN KEY(publication_id,order_schema,order_source_key) REFERENCES sparta_identitas_versi(publication_id,schema_version,source_key) ON DELETE RESTRICT
);

CREATE VIEW sparta_identitas_aktif AS
 SELECT i.*, a.publication_id AS active_publication_id
 FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id
 JOIN sparta_identitas_versi i ON i.publication_id=COALESCE(p.evidence_origin_id,p.id)
 WHERE a.singleton;

CREATE VIEW sparta_monitoring_aktif AS
 SELECT m.*, i.permohonan_id, i.laboratorium_id, i.resolution, i.active_publication_id
 FROM sparta_identitas_aktif i JOIN sparta_observasi_monitoring m
  ON m.publication_id=i.publication_id AND m.order_schema=i.schema_version AND m.order_source_key=i.source_key;
