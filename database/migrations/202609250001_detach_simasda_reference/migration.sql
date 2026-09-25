-- SI-MASDA was used for research only. Keep operational laboratory records,
-- but remove the imported development catalogue and its submission workflow.
BEGIN;

-- Refuse to discard any manually entered work if this migration is ever run
-- against a database that has been used beyond the current prototype.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM "simasda_lab_contributions")
     OR EXISTS (SELECT 1 FROM "simasda_submissions") THEN
    RAISE EXCEPTION 'Review SI-MASDA contribution/submission rows before detaching reference tables';
  END IF;
END $$;

DROP TABLE "simasda_submissions";
DROP TABLE "simasda_export_mappings";
DROP TABLE "simasda_lab_contributions";
DROP TABLE "simasda_component_lab_responsibilities";
DROP TABLE "simasda_series_values";
DROP TABLE "simasda_components";
DROP TABLE "simasda_source_dataset_rows";
DROP TABLE "simasda_source_datasets";

DROP TYPE "SiMasdaSubmissionStatus";
DROP TYPE "SiMasdaAggregationBasis";
DROP TYPE "SiMasdaValueOrigin";
DROP TYPE "SiMasdaLabResponsibilityType";
DROP TYPE "SiMasdaSemanticState";
DROP TYPE "SiMasdaExternalStatus";

CREATE TYPE "LabRecordStatus" AS ENUM ('DRAFT', 'IN_REVIEW', 'APPROVED', 'REJECTED', 'ARCHIVED');

ALTER TABLE "service_scopes" ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "cmc_capabilities" ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "knowledge_publications" ALTER COLUMN "status" DROP DEFAULT;

ALTER TABLE "service_scopes" ALTER COLUMN "status" TYPE "LabRecordStatus"
  USING (CASE
    WHEN "status"::text = 'DRAFT' THEN 'DRAFT'
    WHEN "status"::text IN ('FORMAT_VALID', 'SUBMITTED') THEN 'IN_REVIEW'
    WHEN "status"::text = 'REVISION_REQUIRED' THEN 'REJECTED'
    ELSE 'APPROVED'
  END)::"LabRecordStatus";
ALTER TABLE "cmc_capabilities" ALTER COLUMN "status" TYPE "LabRecordStatus"
  USING (CASE
    WHEN "status"::text = 'DRAFT' THEN 'DRAFT'
    WHEN "status"::text IN ('FORMAT_VALID', 'SUBMITTED') THEN 'IN_REVIEW'
    WHEN "status"::text = 'REVISION_REQUIRED' THEN 'REJECTED'
    ELSE 'APPROVED'
  END)::"LabRecordStatus";
ALTER TABLE "knowledge_publications" ALTER COLUMN "status" TYPE "LabRecordStatus"
  USING (CASE
    WHEN "status"::text = 'DRAFT' THEN 'DRAFT'
    WHEN "status"::text IN ('FORMAT_VALID', 'SUBMITTED') THEN 'IN_REVIEW'
    WHEN "status"::text = 'REVISION_REQUIRED' THEN 'REJECTED'
    ELSE 'APPROVED'
  END)::"LabRecordStatus";

ALTER TABLE "service_scopes" ALTER COLUMN "status" SET DEFAULT 'DRAFT';
ALTER TABLE "cmc_capabilities" ALTER COLUMN "status" SET DEFAULT 'DRAFT';
ALTER TABLE "knowledge_publications" ALTER COLUMN "status" SET DEFAULT 'DRAFT';

DROP TYPE "InternalContributionStatus";
COMMIT;
