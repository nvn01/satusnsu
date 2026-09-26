-- Enrich the existing 2026 facts from their stored source rows. The source
-- rows remain the audit trail; this migration creates no additional facts.
UPDATE certificate_facts f
SET registration_number = COALESCE(f.registration_number, NULLIF(trim(r.raw_data->>'No. Registrasi'), '')),
    customer_owner_name = COALESCE(f.customer_owner_name, NULLIF(trim(r.raw_data->>'Nama Pemilik'), '')),
    customer_owner_address = COALESCE(f.customer_owner_address, NULLIF(trim(r.raw_data->>'Alamat Pemilik'), '')),
    calibration_lab_code = COALESCE(f.calibration_lab_code,
      CASE WHEN trim(r.raw_data->>'Kode LK') ~* '^LK[0-9]+$' THEN trim(r.raw_data->>'Kode LK') END),
    received_upk_on = COALESCE(f.received_upk_on,
      CASE WHEN trim(r.raw_data->>'Tgl diterima UPK') ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
        THEN (r.raw_data->>'Tgl diterima UPK')::date END),
    updated_at = now()
FROM import_rows r
WHERE r.id = f.import_row_id AND f.source_detail_id IS NOT NULL;

UPDATE import_rows r
SET target_entity_type = 'CertificateFact',
    target_entity_id = f.certificate_number
FROM certificate_facts f
WHERE r.id = f.import_row_id AND f.source_detail_id IS NOT NULL;
