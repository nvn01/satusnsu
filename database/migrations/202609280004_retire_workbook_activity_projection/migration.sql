-- The portal API now reads aktivitas_layanan. The workbook event rows remain
-- in import_rows as lineage, so this redundant normalized projection can go.
-- Lab asset calibration dates/certificate are derived from the event history.
DO $guard$
DECLARE old_count bigint;
DECLARE canonical_count bigint;
DECLARE linked_raw_count bigint;
BEGIN
  SELECT count(*) INTO old_count FROM service_activity_facts;
  SELECT count(*) INTO canonical_count FROM aktivitas_layanan;
  SELECT count(*) INTO linked_raw_count FROM service_activity_facts a
    JOIN import_rows r ON r.id=a.import_row_id;
  IF (SELECT count(*) FROM lab_assets) <> 0
     OR NOT (
       (old_count=0 AND canonical_count=0 AND linked_raw_count=0)
       OR (old_count=7560 AND canonical_count>=63630 AND linked_raw_count=7560)
     )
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
