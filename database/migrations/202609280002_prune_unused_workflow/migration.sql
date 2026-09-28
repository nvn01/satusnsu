-- These prototype workflow tables have no application reads/writes and were
-- confirmed empty on Oracle on 2026-09-28. The source registration grain now
-- lives in permohonan_layanan; lab-owned assets and media stay available.
-- Abort if data appears between the audit and deployment.
DO $guard$
BEGIN
  IF (SELECT count(*) FROM customer_organizations) > 0 OR
     (SELECT count(*) FROM customer_contacts) > 0 OR
     (SELECT count(*) FROM customer_instruments) > 0 OR
     (SELECT count(*) FROM service_orders) > 0 OR
     (SELECT count(*) FROM service_order_items) > 0 OR
     (SELECT count(*) FROM calibration_jobs) > 0 OR
     (SELECT count(*) FROM staff_assignments) > 0 OR
     (SELECT count(*) FROM workflow_events) > 0 OR
     (SELECT count(*) FROM target_changes) > 0 OR
     (SELECT count(*) FROM reports) > 0 OR
     (SELECT count(*) FROM certificates) > 0 OR
     (SELECT count(*) FROM certificate_revisions) > 0 OR
     (SELECT count(*) FROM billing_events) > 0 OR
     (SELECT count(*) FROM survey_participation) > 0 OR
     EXISTS (SELECT 1 FROM attachments WHERE service_order_item_id IS NOT NULL
       OR customer_instrument_id IS NOT NULL OR report_id IS NOT NULL
       OR certificate_id IS NOT NULL)
  THEN
    RAISE EXCEPTION 'Prototype workflow tables or attachment links contain data; aborting prune';
  END IF;
END
$guard$;

ALTER TABLE attachments
  DROP COLUMN service_order_item_id,
  DROP COLUMN customer_instrument_id,
  DROP COLUMN report_id,
  DROP COLUMN certificate_id;

DROP TABLE survey_participation;
DROP TABLE billing_events;
DROP TABLE certificate_revisions;
DROP TABLE certificates;
DROP TABLE reports;
DROP TABLE staff_assignments;
DROP TABLE target_changes;
DROP TABLE workflow_events;
DROP TABLE calibration_jobs;
DROP TABLE service_order_items;
DROP TABLE customer_instruments;
DROP TABLE service_orders;
DROP TABLE customer_contacts;
DROP TABLE customer_organizations;

DROP TYPE "BillingStatus";
DROP TYPE "TargetType";
DROP TYPE "DocumentStatus";
DROP TYPE "AssignmentRole";
DROP TYPE "CalibrationStatus";
DROP TYPE "OrderStatus";
