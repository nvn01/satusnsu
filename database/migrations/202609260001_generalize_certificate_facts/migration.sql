-- Preserve the existing certificate rows while making certificate number the
-- cross-source identity. Import rows retain the original source-specific keys.
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM sparta_certificate_facts
    GROUP BY certificate_number HAVING count(*) > 1
  ) THEN
    RAISE EXCEPTION 'Cannot generalize certificate facts: duplicate certificate numbers';
  END IF;
END $$;

ALTER TYPE "PortalRecordCategory" ADD VALUE 'INTERLABORATORY_COMPARISON';
ALTER TYPE "PortalRecordCategory" ADD VALUE 'STAKEHOLDER_NEED';
ALTER TYPE "PortalRecordCategory" ADD VALUE 'SNI_SUPPORT';
ALTER TYPE "PortalRecordCategory" ADD VALUE 'RISK_REGISTER';

ALTER TABLE "sparta_certificate_facts" RENAME TO "certificate_facts";
ALTER TABLE "certificate_facts" RENAME COLUMN "source_division" TO "measurement_field";
ALTER TABLE "certificate_facts" RENAME COLUMN "source_status" TO "workflow_status_text";
ALTER TABLE "certificate_facts" ALTER COLUMN "workflow_status_text" DROP NOT NULL;
ALTER TABLE "certificate_facts" ALTER COLUMN "registered_on" DROP NOT NULL;
ALTER TABLE "certificate_facts" DROP CONSTRAINT "sparta_certificate_facts_pkey";
ALTER TABLE "certificate_facts" ALTER COLUMN "source_detail_id" DROP NOT NULL;
ALTER TABLE "certificate_facts" ADD CONSTRAINT "certificate_facts_pkey" PRIMARY KEY ("certificate_number");
CREATE UNIQUE INDEX "certificate_facts_source_detail_id_key" ON "certificate_facts"("source_detail_id");

ALTER TABLE "certificate_facts"
  ADD COLUMN "registration_number" VARCHAR(128),
  ADD COLUMN "directorate_code" "DirectorateCode",
  ADD COLUMN "customer_relation_code" VARCHAR(32),
  ADD COLUMN "requesting_lab_name" TEXT,
  ADD COLUMN "customer_owner_name" TEXT,
  ADD COLUMN "customer_owner_address" TEXT,
  ADD COLUMN "customer_owner_city" TEXT,
  ADD COLUMN "owner_category_code" VARCHAR(32),
  ADD COLUMN "government_agency_name" TEXT,
  ADD COLUMN "government_agency_abbreviation" TEXT,
  ADD COLUMN "calibration_lab_code" VARCHAR(64),
  ADD COLUMN "received_upk_on" DATE;

ALTER INDEX "sparta_certificate_facts_import_row_id_key" RENAME TO "certificate_facts_import_row_id_key";
ALTER INDEX "sparta_certificate_facts_source_division_authorized_on_idx" RENAME TO "certificate_facts_measurement_field_authorized_on_idx";
ALTER INDEX "sparta_certificate_facts_authorized_on_idx" RENAME TO "certificate_facts_authorized_on_idx";
ALTER INDEX "sparta_certificate_facts_order_number_idx" RENAME TO "certificate_facts_order_number_idx";
CREATE INDEX "certificate_facts_directorate_code_authorized_on_idx"
  ON "certificate_facts"("directorate_code", "authorized_on");
ALTER TABLE "certificate_facts" RENAME CONSTRAINT "sparta_certificate_facts_import_batch_id_fkey" TO "certificate_facts_import_batch_id_fkey";
ALTER TABLE "certificate_facts" RENAME CONSTRAINT "sparta_certificate_facts_import_row_id_fkey" TO "certificate_facts_import_row_id_fkey";

-- Read compatibility for the currently deployed 2026 API. New imports and
-- analytics use certificate_facts directly. This view creates no second pool.
CREATE VIEW "sparta_certificate_facts" AS
SELECT f."source_detail_id", f."import_batch_id", f."import_row_id",
       f."certificate_number", f."order_number",
       f."measurement_field" AS "source_division",
       f."workflow_status_text" AS "source_status",
       f."registered_on", f."authorized_on",
       f."estimated_price_rupiah", f."billed_price_rupiah",
       f."source_as_of", f."updated_at"
FROM "certificate_facts" f
JOIN "import_batches" b ON b."id" = f."import_batch_id"
WHERE b."source_system" = 'SPARTA' AND f."source_detail_id" IS NOT NULL;

ALTER TABLE "portal_records"
  ADD COLUMN "reporting_year" INTEGER,
  ADD COLUMN "measurement_field" VARCHAR(128),
  ADD COLUMN "person_in_charge" TEXT,
  ADD COLUMN "progress_text" TEXT;
ALTER TABLE "cmc_capabilities"
  ADD COLUMN "submitted_at" DATE,
  ADD COLUMN "submission_year" INTEGER,
  ADD COLUMN "external_status_text" TEXT;
ALTER TABLE "lab_assets"
  ADD COLUMN "calibration_interval_years" DECIMAL(6, 2);
ALTER TABLE "knowledge_publications"
  ADD COLUMN "authors_text" TEXT,
  ADD COLUMN "progress_text" TEXT;
CREATE INDEX "import_rows_target_entity_type_target_entity_id_idx"
  ON "import_rows"("target_entity_type", "target_entity_id");
