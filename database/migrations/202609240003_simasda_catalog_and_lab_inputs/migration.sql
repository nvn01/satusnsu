-- CreateEnum
CREATE TYPE "MetrologyServiceType" AS ENUM ('MEASUREMENT', 'CALIBRATION', 'PROFICIENCY_TESTING', 'REFERENCE_MATERIAL', 'OTHER');

-- CreateEnum
CREATE TYPE "AccreditationState" AS ENUM ('ACCREDITED', 'NOT_ACCREDITED', 'PROPOSED', 'SUSPENDED', 'WITHDRAWN');

-- CreateEnum
CREATE TYPE "CmcRecognitionState" AS ENUM ('RECOGNIZED', 'PROPOSED', 'WITHDRAWN');

-- CreateEnum
CREATE TYPE "KnowledgePublicationType" AS ENUM ('CALIBRATION_GUIDE', 'SNSU_GUIDE', 'SCIENTIFIC_PAPER');

-- CreateEnum
CREATE TYPE "InternalContributionStatus" AS ENUM ('DRAFT', 'FORMAT_VALID', 'SUBMITTED', 'REVISION_REQUIRED', 'LAB_APPROVED', 'DIRECTORATE_APPROVED', 'INCLUDED_IN_AGGREGATE', 'EXPORTED_TO_SIMASDA');

-- CreateEnum
CREATE TYPE "SiMasdaExternalStatus" AS ENUM ('NOT_UPDATED', 'UNVERIFIED', 'VERIFIED', 'INVALID', 'UNKNOWN');

-- CreateEnum
CREATE TYPE "SiMasdaSemanticState" AS ENUM ('CONFIRMED', 'NEEDS_CONFIRMATION', 'SEMANTIC_MISMATCH');

-- CreateEnum
CREATE TYPE "SiMasdaLabResponsibilityType" AS ENUM ('CONTRIBUTOR', 'REFERENCE_ONLY');

-- CreateEnum
CREATE TYPE "SiMasdaValueOrigin" AS ENUM ('EXTERNAL_OBSERVED', 'INTERNAL_CALCULATED', 'MANUAL_ENTRY', 'FILE_IMPORT');

-- CreateEnum
CREATE TYPE "SiMasdaAggregationBasis" AS ENUM ('SERVICE_SCOPE', 'CMC_CAPABILITY', 'SERVICE_ORDER', 'SERVICE_ORDER_ITEM', 'CERTIFICATE', 'CUSTOMER_INSTRUMENT', 'PUBLICATION', 'MANUAL_VALUE', 'UNKNOWN');

-- CreateEnum
CREATE TYPE "SiMasdaSubmissionStatus" AS ENUM ('DRAFT', 'READY', 'EXPORTED', 'SUBMITTED', 'REVISION_REQUIRED', 'ACCEPTED');

-- AlterTable
ALTER TABLE "service_order_items" ADD COLUMN     "metrology_service_type" "MetrologyServiceType";

-- CreateTable
CREATE TABLE "service_scopes" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "laboratory_id" UUID NOT NULL,
    "scope_code" VARCHAR(128),
    "name" TEXT NOT NULL,
    "service_type" "MetrologyServiceType",
    "accreditation_state" "AccreditationState" NOT NULL,
    "accreditation_number" VARCHAR(128),
    "accredited_at" DATE,
    "accreditation_expires_at" DATE,
    "status" "InternalContributionStatus" NOT NULL DEFAULT 'DRAFT',
    "source_reference" TEXT,
    "notes" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "service_scopes_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "cmc_capabilities" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "laboratory_id" UUID NOT NULL,
    "capability_code" VARCHAR(128),
    "title" TEXT NOT NULL,
    "measurement_field" TEXT,
    "recognition_state" "CmcRecognitionState" NOT NULL,
    "kcdb_reference" VARCHAR(256),
    "proposed_at" DATE,
    "recognized_at" DATE,
    "withdrawn_at" DATE,
    "status" "InternalContributionStatus" NOT NULL DEFAULT 'DRAFT',
    "source_reference" TEXT,
    "notes" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "cmc_capabilities_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "knowledge_publications" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "laboratory_id" UUID,
    "directorate_code" "DirectorateCode" NOT NULL,
    "publication_type" "KnowledgePublicationType" NOT NULL,
    "title" TEXT NOT NULL,
    "document_number" VARCHAR(128),
    "doi" VARCHAR(256),
    "publication_url" TEXT,
    "published_at" DATE,
    "officially_published" BOOLEAN NOT NULL DEFAULT false,
    "status" "InternalContributionStatus" NOT NULL DEFAULT 'DRAFT',
    "source_reference" TEXT,
    "notes" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "knowledge_publications_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_source_datasets" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(128) NOT NULL,
    "name" TEXT NOT NULL,
    "columns" TEXT[] DEFAULT ARRAY[]::TEXT[],
    "source_environment" VARCHAR(64) NOT NULL,
    "observed_at" TIMESTAMPTZ(6) NOT NULL,
    "notes" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_source_datasets_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_source_dataset_rows" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "dataset_id" UUID NOT NULL,
    "year" SMALLINT NOT NULL,
    "raw_data" JSONB NOT NULL,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_source_dataset_rows_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_components" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(32) NOT NULL,
    "producer_directorate" "DirectorateCode" NOT NULL,
    "title" TEXT NOT NULL,
    "priority" BOOLEAN NOT NULL DEFAULT true,
    "frequency" VARCHAR(32) NOT NULL,
    "publication_access" VARCHAR(32),
    "publication_content" VARCHAR(64),
    "temporary_data" BOOLEAN NOT NULL DEFAULT false,
    "statistical_scope" TEXT,
    "statistical_activity" TEXT,
    "concept" TEXT,
    "definition" TEXT NOT NULL,
    "classifications" TEXT[] DEFAULT ARRAY[]::TEXT[],
    "measure" VARCHAR(64) NOT NULL,
    "unit" VARCHAR(64) NOT NULL,
    "imported_data_present" BOOLEAN NOT NULL DEFAULT false,
    "generated_series_present" BOOLEAN NOT NULL DEFAULT false,
    "source_dataset_id" UUID,
    "series_method" VARCHAR(64),
    "series_column" TEXT,
    "visualization" VARCHAR(64),
    "proposal_status" VARCHAR(64),
    "system_status" "SiMasdaExternalStatus",
    "walidata_status" "SiMasdaExternalStatus",
    "semantic_state" "SiMasdaSemanticState" NOT NULL DEFAULT 'NEEDS_CONFIRMATION',
    "semantic_note" TEXT,
    "public_url" TEXT,
    "source_environment" VARCHAR(64) NOT NULL,
    "source_updated_at" TIMESTAMPTZ(6),
    "last_observed_at" TIMESTAMPTZ(6) NOT NULL,
    "has_dynamic_tables" BOOLEAN NOT NULL DEFAULT false,
    "has_activity_metadata" BOOLEAN NOT NULL DEFAULT false,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_components_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_component_lab_responsibilities" (
    "component_id" UUID NOT NULL,
    "laboratory_id" UUID NOT NULL,
    "responsibility" "SiMasdaLabResponsibilityType" NOT NULL DEFAULT 'CONTRIBUTOR',
    "can_submit" BOOLEAN NOT NULL DEFAULT true,
    "can_view" BOOLEAN NOT NULL DEFAULT true,
    "coverage_note" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_component_lab_responsibilities_pkey" PRIMARY KEY ("component_id","laboratory_id")
);

-- CreateTable
CREATE TABLE "simasda_series_values" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "component_id" UUID NOT NULL,
    "year" SMALLINT NOT NULL,
    "numeric_value" DECIMAL(24,6) NOT NULL,
    "value_origin" "SiMasdaValueOrigin" NOT NULL DEFAULT 'EXTERNAL_OBSERVED',
    "is_authoritative" BOOLEAN NOT NULL DEFAULT false,
    "source_column" TEXT,
    "source_reference" TEXT,
    "observed_at" TIMESTAMPTZ(6) NOT NULL,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_series_values_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_lab_contributions" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "component_id" UUID NOT NULL,
    "laboratory_id" UUID NOT NULL,
    "year" SMALLINT NOT NULL,
    "numeric_value" DECIMAL(24,6) NOT NULL,
    "value_origin" "SiMasdaValueOrigin" NOT NULL,
    "status" "InternalContributionStatus" NOT NULL DEFAULT 'DRAFT',
    "source_record_count" INTEGER,
    "source_description" TEXT,
    "approved_by_user_id" UUID,
    "approved_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_lab_contributions_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_export_mappings" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "component_id" UUID NOT NULL,
    "laboratory_id" UUID,
    "scope_key" VARCHAR(128) NOT NULL,
    "version" INTEGER NOT NULL DEFAULT 1,
    "source_entity" VARCHAR(128) NOT NULL,
    "aggregation_method" VARCHAR(64) NOT NULL,
    "aggregation_basis" "SiMasdaAggregationBasis" NOT NULL,
    "filter_definition" JSONB NOT NULL DEFAULT '{}',
    "semantic_state" "SiMasdaSemanticState" NOT NULL DEFAULT 'NEEDS_CONFIRMATION',
    "mapping_note" TEXT,
    "requires_lab_approval" BOOLEAN NOT NULL DEFAULT true,
    "requires_directorate_approval" BOOLEAN NOT NULL DEFAULT true,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_export_mappings_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "simasda_submissions" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "component_id" UUID NOT NULL,
    "year" SMALLINT NOT NULL,
    "numeric_value" DECIMAL(24,6),
    "export_format" VARCHAR(32),
    "file_reference" TEXT,
    "status" "SiMasdaSubmissionStatus" NOT NULL DEFAULT 'DRAFT',
    "system_status" "SiMasdaExternalStatus",
    "walidata_status" "SiMasdaExternalStatus",
    "external_record_id" VARCHAR(128),
    "external_response" JSONB,
    "created_by_user_id" UUID,
    "exported_at" TIMESTAMPTZ(6),
    "submitted_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "simasda_submissions_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE INDEX "service_scopes_laboratory_id_accreditation_state_status_idx" ON "service_scopes"("laboratory_id", "accreditation_state", "status");

-- CreateIndex
CREATE UNIQUE INDEX "service_scopes_laboratory_id_scope_code_key" ON "service_scopes"("laboratory_id", "scope_code");

-- CreateIndex
CREATE INDEX "cmc_capabilities_laboratory_id_recognition_state_status_idx" ON "cmc_capabilities"("laboratory_id", "recognition_state", "status");

-- CreateIndex
CREATE UNIQUE INDEX "cmc_capabilities_laboratory_id_capability_code_key" ON "cmc_capabilities"("laboratory_id", "capability_code");

-- CreateIndex
CREATE INDEX "knowledge_publications_directorate_code_publication_type_pu_idx" ON "knowledge_publications"("directorate_code", "publication_type", "published_at");

-- CreateIndex
CREATE INDEX "knowledge_publications_laboratory_id_status_idx" ON "knowledge_publications"("laboratory_id", "status");

-- CreateIndex
CREATE UNIQUE INDEX "simasda_source_datasets_code_key" ON "simasda_source_datasets"("code");

-- CreateIndex
CREATE UNIQUE INDEX "simasda_source_dataset_rows_dataset_id_year_key" ON "simasda_source_dataset_rows"("dataset_id", "year");

-- CreateIndex
CREATE UNIQUE INDEX "simasda_components_code_key" ON "simasda_components"("code");

-- CreateIndex
CREATE INDEX "simasda_components_producer_directorate_is_active_idx" ON "simasda_components"("producer_directorate", "is_active");

-- CreateIndex
CREATE INDEX "simasda_component_lab_responsibilities_laboratory_id_respon_idx" ON "simasda_component_lab_responsibilities"("laboratory_id", "responsibility");

-- CreateIndex
CREATE INDEX "simasda_series_values_year_idx" ON "simasda_series_values"("year");

-- CreateIndex
CREATE UNIQUE INDEX "simasda_series_values_component_id_year_value_origin_key" ON "simasda_series_values"("component_id", "year", "value_origin");

-- CreateIndex
CREATE INDEX "simasda_lab_contributions_laboratory_id_year_status_idx" ON "simasda_lab_contributions"("laboratory_id", "year", "status");

-- CreateIndex
CREATE UNIQUE INDEX "simasda_lab_contributions_component_id_laboratory_id_year_key" ON "simasda_lab_contributions"("component_id", "laboratory_id", "year");

-- CreateIndex
CREATE INDEX "simasda_export_mappings_laboratory_id_is_active_idx" ON "simasda_export_mappings"("laboratory_id", "is_active");

-- CreateIndex
CREATE UNIQUE INDEX "simasda_export_mappings_component_id_scope_key_version_key" ON "simasda_export_mappings"("component_id", "scope_key", "version");

-- CreateIndex
CREATE INDEX "simasda_submissions_component_id_year_status_idx" ON "simasda_submissions"("component_id", "year", "status");

-- CreateIndex
CREATE INDEX "simasda_submissions_year_status_idx" ON "simasda_submissions"("year", "status");

-- AddForeignKey
ALTER TABLE "service_scopes" ADD CONSTRAINT "service_scopes_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "cmc_capabilities" ADD CONSTRAINT "cmc_capabilities_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "knowledge_publications" ADD CONSTRAINT "knowledge_publications_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_source_dataset_rows" ADD CONSTRAINT "simasda_source_dataset_rows_dataset_id_fkey" FOREIGN KEY ("dataset_id") REFERENCES "simasda_source_datasets"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_components" ADD CONSTRAINT "simasda_components_source_dataset_id_fkey" FOREIGN KEY ("source_dataset_id") REFERENCES "simasda_source_datasets"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_component_lab_responsibilities" ADD CONSTRAINT "simasda_component_lab_responsibilities_component_id_fkey" FOREIGN KEY ("component_id") REFERENCES "simasda_components"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_component_lab_responsibilities" ADD CONSTRAINT "simasda_component_lab_responsibilities_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_series_values" ADD CONSTRAINT "simasda_series_values_component_id_fkey" FOREIGN KEY ("component_id") REFERENCES "simasda_components"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_lab_contributions" ADD CONSTRAINT "simasda_lab_contributions_component_id_fkey" FOREIGN KEY ("component_id") REFERENCES "simasda_components"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_lab_contributions" ADD CONSTRAINT "simasda_lab_contributions_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_lab_contributions" ADD CONSTRAINT "simasda_lab_contributions_approved_by_user_id_fkey" FOREIGN KEY ("approved_by_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_export_mappings" ADD CONSTRAINT "simasda_export_mappings_component_id_fkey" FOREIGN KEY ("component_id") REFERENCES "simasda_components"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_export_mappings" ADD CONSTRAINT "simasda_export_mappings_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_submissions" ADD CONSTRAINT "simasda_submissions_component_id_fkey" FOREIGN KEY ("component_id") REFERENCES "simasda_components"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "simasda_submissions" ADD CONSTRAINT "simasda_submissions_created_by_user_id_fkey" FOREIGN KEY ("created_by_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;
