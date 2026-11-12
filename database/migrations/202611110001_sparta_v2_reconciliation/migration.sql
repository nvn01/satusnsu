ALTER TABLE sparta_calon
 ADD COLUMN v1_upload_id uuid REFERENCES operasi_data_pekerjaan(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 ADD CONSTRAINT sparta_calon_distinct_reconciliation_uploads CHECK (v1_upload_id IS NULL OR v1_upload_id <> upload_id);

CREATE INDEX sparta_calon_v1_upload_idx ON sparta_calon(v1_upload_id);
