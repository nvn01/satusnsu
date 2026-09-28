-- The portal API now reads aktivitas_layanan. The workbook event rows remain
-- in import_rows as lineage, so this redundant normalized projection can go.
-- Lab asset calibration dates/certificate are derived from the event history.
DO $guard$
BEGIN
  IF (SELECT count(*) FROM service_activity_facts) <> 7560
     OR (SELECT count(*) FROM aktivitas_layanan) < 63630
     OR (SELECT count(*) FROM lab_assets) <> 0
     OR (SELECT count(*) FROM service_activity_facts a
         JOIN import_rows r ON r.id=a.import_row_id) <> 7560
  THEN
    RAISE EXCEPTION 'Activity projection or asset state changed; inspect before pruning';
  END IF;
END
$guard$;

DROP TABLE service_activity_facts;

ALTER TABLE lab_assets
  DROP COLUMN last_calibration_at,
  DROP COLUMN next_calibration_due_at,
  DROP COLUMN calibration_certificate;
