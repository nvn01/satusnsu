-- CreateSchema
CREATE SCHEMA IF NOT EXISTS "public";

-- CreateEnum
CREATE TYPE "DirectorateCode" AS ENUM ('SNSU_MRB', 'SNSU_TK');

-- CreateEnum
CREATE TYPE "AccountStatus" AS ENUM ('PENDING', 'ACTIVE', 'LOCKED', 'DISABLED');

-- CreateEnum
CREATE TYPE "AuthSource" AS ENUM ('LOCAL', 'OIDC');

-- CreateEnum
CREATE TYPE "ApplicationType" AS ENUM ('PORTAL', 'LABORATORY');

-- CreateEnum
CREATE TYPE "OrderStatus" AS ENUM ('DRAFT', 'REGISTERED', 'CONFIRMED', 'RECEIVED_UPK', 'RECEIVED_LAB', 'INSPECTED', 'MEASURING', 'REPORT_DRAFT', 'VERIFIED', 'APPROVED', 'AUTHORIZED', 'COMPLETED', 'CANCELLED');

-- CreateEnum
CREATE TYPE "AssetStatus" AS ENUM ('ACTIVE', 'OUT_OF_SERVICE', 'UNDER_MAINTENANCE', 'CALIBRATION_DUE', 'RETIRED');

-- CreateEnum
CREATE TYPE "CalibrationStatus" AS ENUM ('NOT_STARTED', 'IN_PROGRESS', 'REPORTING', 'REVIEW', 'APPROVED', 'COMPLETED', 'CANCELLED');

-- CreateEnum
CREATE TYPE "AssignmentRole" AS ENUM ('EXECUTOR', 'TECHNICAL_SUPERVISOR', 'VALIDATOR', 'APPROVER', 'OTHER');

-- CreateEnum
CREATE TYPE "DocumentStatus" AS ENUM ('DRAFT', 'IN_REVIEW', 'VERIFIED', 'APPROVED', 'AUTHORIZED', 'ISSUED', 'REVISED', 'CANCELLED');

-- CreateEnum
CREATE TYPE "TargetType" AS ENUM ('EQUIPMENT_ARRIVAL', 'COMPLETION');

-- CreateEnum
CREATE TYPE "BillingStatus" AS ENUM ('DRAFT', 'ISSUED', 'PAID', 'CANCELLED', 'REPLACED');

-- CreateEnum
CREATE TYPE "ImportStatus" AS ENUM ('UPLOADED', 'VALIDATING', 'PARTIALLY_ACCEPTED', 'ACCEPTED', 'REJECTED', 'APPLIED');

-- CreateEnum
CREATE TYPE "PublicationStatus" AS ENUM ('DRAFT', 'SUBMITTED', 'APPROVED', 'PUBLISHED', 'REJECTED', 'SUPERSEDED');

-- CreateEnum
CREATE TYPE "PortalSection" AS ENUM ('DASHBOARD', 'SCIENTIFIC', 'QMS', 'SERVICES', 'COOPERATION', 'FINANCIAL');

-- CreateEnum
CREATE TYPE "PortalRecordCategory" AS ENUM ('CMC', 'KEY_COMPARISON', 'PEER_REVIEW', 'NEW_DEVELOPMENT', 'RECALIBRATION', 'SNSU_GUIDELINE', 'SCIENTIFIC_PAPER', 'COMPLIANCE', 'HUMAN_RESOURCES', 'CERTIFICATE_ISSUED', 'TURNAROUND_TIME', 'BACKLOG_RATE', 'SATISFACTION_SCORE', 'CERTIFICATE_ACCURACY', 'CRM', 'CLIENT_COMPANY', 'INTERNATIONAL_REPRESENTATION', 'NATIONAL_COOPERATION', 'INTERNATIONAL_COOPERATION', 'BUDGET', 'PNBP', 'GRANT', 'MAINTENANCE');

-- CreateTable
CREATE TABLE "laboratories" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(64) NOT NULL,
    "slug" VARCHAR(64) NOT NULL,
    "name" TEXT NOT NULL,
    "directorate_code" "DirectorateCode" NOT NULL,
    "subdomain" TEXT,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "laboratories_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "users" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "username" VARCHAR(64) NOT NULL,
    "display_name" TEXT NOT NULL,
    "job_title" TEXT,
    "auth_source" "AuthSource" NOT NULL DEFAULT 'LOCAL',
    "password_hash" TEXT,
    "must_change_password" BOOLEAN NOT NULL DEFAULT true,
    "account_status" "AccountStatus" NOT NULL DEFAULT 'PENDING',
    "failed_login_count" INTEGER NOT NULL DEFAULT 0,
    "locked_until" TIMESTAMPTZ(6),
    "last_login_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "users_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "roles" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(64) NOT NULL,
    "name" TEXT NOT NULL,
    "description" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "roles_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "applications" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(64) NOT NULL,
    "name" TEXT NOT NULL,
    "application_type" "ApplicationType" NOT NULL,
    "laboratory_id" UUID,
    "base_url" TEXT,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "applications_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "user_lab_memberships" (
    "user_id" UUID NOT NULL,
    "laboratory_id" UUID NOT NULL,
    "membership_title" TEXT,
    "is_primary" BOOLEAN NOT NULL DEFAULT false,
    "starts_at" DATE,
    "ends_at" DATE,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "user_lab_memberships_pkey" PRIMARY KEY ("user_id","laboratory_id")
);

-- CreateTable
CREATE TABLE "access_grants" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "application_id" UUID NOT NULL,
    "role_id" UUID NOT NULL,
    "granted_by_id" UUID,
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "valid_from" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "valid_until" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "access_grants_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "refresh_sessions" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "user_id" UUID NOT NULL,
    "application_id" UUID,
    "token_hash" CHAR(64) NOT NULL,
    "user_agent" TEXT,
    "ip_address" INET,
    "issued_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "expires_at" TIMESTAMPTZ(6) NOT NULL,
    "revoked_at" TIMESTAMPTZ(6),

    CONSTRAINT "refresh_sessions_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "auth_events" (
    "id" BIGSERIAL NOT NULL,
    "user_id" UUID,
    "application_id" UUID,
    "username_attempted" VARCHAR(64),
    "event_type" VARCHAR(32) NOT NULL,
    "was_successful" BOOLEAN NOT NULL,
    "ip_address" INET,
    "user_agent" TEXT,
    "metadata" JSONB NOT NULL DEFAULT '{}',
    "occurred_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "auth_events_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "audit_events" (
    "id" BIGSERIAL NOT NULL,
    "actor_user_id" UUID,
    "laboratory_id" UUID,
    "action" VARCHAR(64) NOT NULL,
    "entity_type" VARCHAR(64) NOT NULL,
    "entity_id" VARCHAR(128),
    "before_data" JSONB,
    "after_data" JSONB,
    "ip_address" INET,
    "occurred_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "audit_events_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "customer_organizations" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(64),
    "name" TEXT NOT NULL,
    "normalized_name" TEXT,
    "organization_type" VARCHAR(64),
    "address" TEXT,
    "external_code" VARCHAR(64),
    "source_system" VARCHAR(32),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "customer_organizations_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "customer_contacts" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "customer_organization_id" UUID NOT NULL,
    "full_name" TEXT NOT NULL,
    "email" TEXT,
    "mobile_phone" VARCHAR(64),
    "telephone" VARCHAR(64),
    "fax" VARCHAR(64),
    "address" TEXT,
    "is_primary" BOOLEAN NOT NULL DEFAULT false,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "customer_contacts_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "lab_assets" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "laboratory_id" UUID NOT NULL,
    "custodian_user_id" UUID,
    "asset_code" VARCHAR(64) NOT NULL,
    "name" TEXT NOT NULL,
    "category" VARCHAR(128),
    "manufacturer" TEXT,
    "model" TEXT,
    "serial_number" TEXT,
    "measurement_range" TEXT,
    "unit" VARCHAR(64),
    "location" TEXT,
    "acquired_at" DATE,
    "status" "AssetStatus" NOT NULL DEFAULT 'ACTIVE',
    "last_calibration_at" DATE,
    "next_calibration_due_at" DATE,
    "calibration_certificate" TEXT,
    "notes" TEXT,
    "metadata" JSONB NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "lab_assets_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "asset_calibrations" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "lab_asset_id" UUID NOT NULL,
    "calibrated_at" DATE NOT NULL,
    "next_due_at" DATE,
    "certificate_number" TEXT,
    "provider" TEXT,
    "result_summary" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "asset_calibrations_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "asset_maintenance" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "lab_asset_id" UUID NOT NULL,
    "maintenance_at" DATE NOT NULL,
    "maintenance_type" VARCHAR(64) NOT NULL,
    "description" TEXT,
    "provider" TEXT,
    "cost_rupiah" BIGINT,
    "next_due_at" DATE,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "asset_maintenance_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "service_orders" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "customer_organization_id" UUID,
    "order_number" VARCHAR(128) NOT NULL,
    "registration_number" VARCHAR(128),
    "customer_owner_name" TEXT,
    "customer_owner_address" TEXT,
    "registered_at" TIMESTAMPTZ(6),
    "confirmation_status" VARCHAR(64),
    "confirmation_reason" TEXT,
    "confirmed_at" TIMESTAMPTZ(6),
    "status" "OrderStatus" NOT NULL DEFAULT 'REGISTERED',
    "cancelled_by_customer_at" TIMESTAMPTZ(6),
    "cancelled_by_lab_at" TIMESTAMPTZ(6),
    "cancellation_reason" TEXT,
    "source_system" VARCHAR(32) NOT NULL DEFAULT 'MANUAL',
    "source_record_id" VARCHAR(128),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "service_orders_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "customer_instruments" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "customer_organization_id" UUID,
    "owner_name" TEXT,
    "owner_address" TEXT,
    "equipment_name" TEXT NOT NULL,
    "normalized_equipment_name" TEXT,
    "manufacturer" TEXT,
    "model" TEXT,
    "serial_number" TEXT,
    "photo_reference" TEXT,
    "metadata" JSONB NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "customer_instruments_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "service_order_items" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_id" UUID NOT NULL,
    "laboratory_id" UUID NOT NULL,
    "customer_instrument_id" UUID,
    "source_detail_id" VARCHAR(128),
    "requested_service" TEXT,
    "parameter_text" TEXT,
    "pnbp_code" VARCHAR(64),
    "target_arrival_at" TIMESTAMPTZ(6),
    "target_completion_at" TIMESTAMPTZ(6),
    "estimated_price_rupiah" BIGINT,
    "billed_price_rupiah" BIGINT,
    "status" "OrderStatus" NOT NULL DEFAULT 'REGISTERED',
    "source_data" JSONB NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "service_order_items_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "calibration_jobs" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_item_id" UUID NOT NULL,
    "laboratory_id" UUID NOT NULL,
    "status" "CalibrationStatus" NOT NULL DEFAULT 'NOT_STARTED',
    "received_upk_at" TIMESTAMPTZ(6),
    "visual_inspection_notes" TEXT,
    "completeness_notes" TEXT,
    "received_lab_at" TIMESTAMPTZ(6),
    "checked_lab_at" TIMESTAMPTZ(6),
    "functional_check_notes" TEXT,
    "measurement_started_at" TIMESTAMPTZ(6),
    "measurement_completed_at" TIMESTAMPTZ(6),
    "report_draft_completed_at" TIMESTAMPTZ(6),
    "verified_at" TIMESTAMPTZ(6),
    "approved_at" TIMESTAMPTZ(6),
    "authorized_at" TIMESTAMPTZ(6),
    "exited_lab_at" TIMESTAMPTZ(6),
    "handed_to_customer_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "calibration_jobs_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "staff_assignments" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "calibration_job_id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "assignment_role" "AssignmentRole" NOT NULL,
    "assigned_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "completed_at" TIMESTAMPTZ(6),
    "notes" TEXT,

    CONSTRAINT "staff_assignments_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "workflow_events" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_item_id" UUID NOT NULL,
    "actor_user_id" UUID,
    "previous_status" "OrderStatus",
    "new_status" "OrderStatus" NOT NULL,
    "notes" TEXT,
    "occurred_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "workflow_events_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "target_changes" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_item_id" UUID NOT NULL,
    "target_type" "TargetType" NOT NULL,
    "previous_target_at" TIMESTAMPTZ(6),
    "new_target_at" TIMESTAMPTZ(6) NOT NULL,
    "reason" TEXT,
    "changed_by_name" TEXT,
    "changed_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "source_record_id" VARCHAR(128),

    CONSTRAINT "target_changes_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "reports" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "calibration_job_id" UUID NOT NULL,
    "report_number" VARCHAR(128),
    "version" INTEGER NOT NULL DEFAULT 1,
    "status" "DocumentStatus" NOT NULL DEFAULT 'DRAFT',
    "author_user_id" UUID,
    "verifier_user_id" UUID,
    "approver_user_id" UUID,
    "drafted_at" TIMESTAMPTZ(6),
    "verified_at" TIMESTAMPTZ(6),
    "approved_at" TIMESTAMPTZ(6),
    "external_reference" TEXT,
    "metadata" JSONB NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "reports_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "certificates" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_item_id" UUID NOT NULL,
    "report_id" UUID,
    "certificate_number" VARCHAR(128) NOT NULL,
    "status" "DocumentStatus" NOT NULL DEFAULT 'DRAFT',
    "approved_by_user_id" UUID,
    "issued_at" TIMESTAMPTZ(6),
    "external_reference" TEXT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "certificates_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "certificate_revisions" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "certificate_id" UUID NOT NULL,
    "revision_number" INTEGER NOT NULL,
    "reason" TEXT,
    "requested_by_name" TEXT,
    "revised_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "source_record_id" VARCHAR(128),

    CONSTRAINT "certificate_revisions_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "billing_events" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_id" UUID NOT NULL,
    "billing_number" VARCHAR(128),
    "status" "BillingStatus" NOT NULL DEFAULT 'ISSUED',
    "amount_rupiah" BIGINT NOT NULL,
    "billed_at" TIMESTAMPTZ(6),
    "payment_proof_at" TIMESTAMPTZ(6),
    "paid_at" TIMESTAMPTZ(6),
    "source_record_id" VARCHAR(128),
    "source_data" JSONB NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "billing_events_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "survey_participation" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_item_id" UUID NOT NULL,
    "submitted_at" TIMESTAMPTZ(6),
    "score" DECIMAL(5,2),
    "source_record_id" VARCHAR(128),
    "response_data" JSONB,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "survey_participation_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "attachments" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "service_order_item_id" UUID,
    "customer_instrument_id" UUID,
    "lab_asset_id" UUID,
    "report_id" UUID,
    "certificate_id" UUID,
    "import_batch_id" UUID,
    "file_name" TEXT NOT NULL,
    "media_type" VARCHAR(128),
    "storage_key" TEXT NOT NULL,
    "checksum_sha256" CHAR(64),
    "size_bytes" BIGINT,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "attachments_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "import_batches" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "laboratory_id" UUID,
    "source_system" VARCHAR(32) NOT NULL,
    "original_file_name" TEXT,
    "file_checksum" CHAR(64),
    "status" "ImportStatus" NOT NULL DEFAULT 'UPLOADED',
    "total_rows" INTEGER NOT NULL DEFAULT 0,
    "accepted_rows" INTEGER NOT NULL DEFAULT 0,
    "rejected_rows" INTEGER NOT NULL DEFAULT 0,
    "uploaded_by_user_id" UUID,
    "uploaded_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "applied_at" TIMESTAMPTZ(6),

    CONSTRAINT "import_batches_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "import_rows" (
    "id" BIGSERIAL NOT NULL,
    "import_batch_id" UUID NOT NULL,
    "source_sheet" TEXT,
    "source_row_number" INTEGER NOT NULL,
    "raw_data" JSONB NOT NULL,
    "normalized_data" JSONB,
    "validation_state" VARCHAR(32) NOT NULL,
    "validation_errors" JSONB,
    "target_entity_type" VARCHAR(64),
    "target_entity_id" VARCHAR(128),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "import_rows_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "portal_records" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "laboratory_id" UUID,
    "owner_user_id" UUID,
    "section" "PortalSection" NOT NULL,
    "category" "PortalRecordCategory" NOT NULL,
    "title" TEXT NOT NULL,
    "description" TEXT,
    "organization_name" TEXT,
    "reference_number" VARCHAR(128),
    "starts_at" DATE,
    "ends_at" DATE,
    "amount_rupiah" BIGINT,
    "status" "PublicationStatus" NOT NULL DEFAULT 'DRAFT',
    "metadata" JSONB NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "portal_records_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "portal_metric_definitions" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "code" VARCHAR(128) NOT NULL,
    "section" "PortalSection" NOT NULL,
    "category" "PortalRecordCategory" NOT NULL,
    "name" TEXT NOT NULL,
    "description" TEXT,
    "unit" VARCHAR(64),
    "is_active" BOOLEAN NOT NULL DEFAULT true,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "portal_metric_definitions_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "portal_metric_publications" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "metric_definition_id" UUID NOT NULL,
    "laboratory_id" UUID,
    "period_start" DATE NOT NULL,
    "period_end" DATE NOT NULL,
    "numeric_value" DECIMAL(24,6),
    "text_value" TEXT,
    "status" "PublicationStatus" NOT NULL DEFAULT 'DRAFT',
    "source_description" TEXT,
    "source_record_count" INTEGER,
    "approved_by_user_id" UUID,
    "approved_at" TIMESTAMPTZ(6),
    "published_at" TIMESTAMPTZ(6),
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "portal_metric_publications_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE UNIQUE INDEX "laboratories_code_key" ON "laboratories"("code");

-- CreateIndex
CREATE UNIQUE INDEX "laboratories_slug_key" ON "laboratories"("slug");

-- CreateIndex
CREATE UNIQUE INDEX "laboratories_subdomain_key" ON "laboratories"("subdomain");

-- CreateIndex
CREATE UNIQUE INDEX "users_username_key" ON "users"("username");

-- CreateIndex
CREATE UNIQUE INDEX "roles_code_key" ON "roles"("code");

-- CreateIndex
CREATE UNIQUE INDEX "applications_code_key" ON "applications"("code");

-- CreateIndex
CREATE UNIQUE INDEX "applications_base_url_key" ON "applications"("base_url");

-- CreateIndex
CREATE INDEX "applications_laboratory_id_idx" ON "applications"("laboratory_id");

-- CreateIndex
CREATE INDEX "user_lab_memberships_laboratory_id_idx" ON "user_lab_memberships"("laboratory_id");

-- CreateIndex
CREATE INDEX "access_grants_user_id_is_active_idx" ON "access_grants"("user_id", "is_active");

-- CreateIndex
CREATE INDEX "access_grants_application_id_idx" ON "access_grants"("application_id");

-- CreateIndex
CREATE UNIQUE INDEX "access_grants_user_id_application_id_role_id_key" ON "access_grants"("user_id", "application_id", "role_id");

-- CreateIndex
CREATE UNIQUE INDEX "refresh_sessions_token_hash_key" ON "refresh_sessions"("token_hash");

-- CreateIndex
CREATE INDEX "refresh_sessions_user_id_expires_at_idx" ON "refresh_sessions"("user_id", "expires_at");

-- CreateIndex
CREATE INDEX "auth_events_user_id_occurred_at_idx" ON "auth_events"("user_id", "occurred_at");

-- CreateIndex
CREATE INDEX "auth_events_username_attempted_occurred_at_idx" ON "auth_events"("username_attempted", "occurred_at");

-- CreateIndex
CREATE INDEX "audit_events_entity_type_entity_id_idx" ON "audit_events"("entity_type", "entity_id");

-- CreateIndex
CREATE INDEX "audit_events_actor_user_id_occurred_at_idx" ON "audit_events"("actor_user_id", "occurred_at");

-- CreateIndex
CREATE INDEX "audit_events_laboratory_id_occurred_at_idx" ON "audit_events"("laboratory_id", "occurred_at");

-- CreateIndex
CREATE UNIQUE INDEX "customer_organizations_code_key" ON "customer_organizations"("code");

-- CreateIndex
CREATE INDEX "customer_organizations_normalized_name_idx" ON "customer_organizations"("normalized_name");

-- CreateIndex
CREATE INDEX "customer_contacts_customer_organization_id_idx" ON "customer_contacts"("customer_organization_id");

-- CreateIndex
CREATE UNIQUE INDEX "lab_assets_asset_code_key" ON "lab_assets"("asset_code");

-- CreateIndex
CREATE INDEX "lab_assets_laboratory_id_status_idx" ON "lab_assets"("laboratory_id", "status");

-- CreateIndex
CREATE INDEX "lab_assets_next_calibration_due_at_idx" ON "lab_assets"("next_calibration_due_at");

-- CreateIndex
CREATE INDEX "asset_calibrations_lab_asset_id_calibrated_at_idx" ON "asset_calibrations"("lab_asset_id", "calibrated_at");

-- CreateIndex
CREATE INDEX "asset_maintenance_lab_asset_id_maintenance_at_idx" ON "asset_maintenance"("lab_asset_id", "maintenance_at");

-- CreateIndex
CREATE UNIQUE INDEX "service_orders_order_number_key" ON "service_orders"("order_number");

-- CreateIndex
CREATE INDEX "service_orders_customer_organization_id_idx" ON "service_orders"("customer_organization_id");

-- CreateIndex
CREATE INDEX "service_orders_status_registered_at_idx" ON "service_orders"("status", "registered_at");

-- CreateIndex
CREATE INDEX "service_orders_source_system_source_record_id_idx" ON "service_orders"("source_system", "source_record_id");

-- CreateIndex
CREATE INDEX "customer_instruments_customer_organization_id_idx" ON "customer_instruments"("customer_organization_id");

-- CreateIndex
CREATE INDEX "customer_instruments_normalized_equipment_name_idx" ON "customer_instruments"("normalized_equipment_name");

-- CreateIndex
CREATE UNIQUE INDEX "service_order_items_source_detail_id_key" ON "service_order_items"("source_detail_id");

-- CreateIndex
CREATE INDEX "service_order_items_service_order_id_idx" ON "service_order_items"("service_order_id");

-- CreateIndex
CREATE INDEX "service_order_items_laboratory_id_status_idx" ON "service_order_items"("laboratory_id", "status");

-- CreateIndex
CREATE INDEX "service_order_items_customer_instrument_id_idx" ON "service_order_items"("customer_instrument_id");

-- CreateIndex
CREATE UNIQUE INDEX "calibration_jobs_service_order_item_id_key" ON "calibration_jobs"("service_order_item_id");

-- CreateIndex
CREATE INDEX "calibration_jobs_laboratory_id_status_idx" ON "calibration_jobs"("laboratory_id", "status");

-- CreateIndex
CREATE INDEX "staff_assignments_user_id_assignment_role_idx" ON "staff_assignments"("user_id", "assignment_role");

-- CreateIndex
CREATE UNIQUE INDEX "staff_assignments_calibration_job_id_user_id_assignment_rol_key" ON "staff_assignments"("calibration_job_id", "user_id", "assignment_role");

-- CreateIndex
CREATE INDEX "workflow_events_service_order_item_id_occurred_at_idx" ON "workflow_events"("service_order_item_id", "occurred_at");

-- CreateIndex
CREATE INDEX "workflow_events_actor_user_id_occurred_at_idx" ON "workflow_events"("actor_user_id", "occurred_at");

-- CreateIndex
CREATE INDEX "target_changes_service_order_item_id_changed_at_idx" ON "target_changes"("service_order_item_id", "changed_at");

-- CreateIndex
CREATE INDEX "reports_status_approved_at_idx" ON "reports"("status", "approved_at");

-- CreateIndex
CREATE UNIQUE INDEX "reports_calibration_job_id_version_key" ON "reports"("calibration_job_id", "version");

-- CreateIndex
CREATE UNIQUE INDEX "certificates_service_order_item_id_key" ON "certificates"("service_order_item_id");

-- CreateIndex
CREATE UNIQUE INDEX "certificates_certificate_number_key" ON "certificates"("certificate_number");

-- CreateIndex
CREATE INDEX "certificates_status_issued_at_idx" ON "certificates"("status", "issued_at");

-- CreateIndex
CREATE UNIQUE INDEX "certificate_revisions_certificate_id_revision_number_key" ON "certificate_revisions"("certificate_id", "revision_number");

-- CreateIndex
CREATE INDEX "billing_events_service_order_id_billed_at_idx" ON "billing_events"("service_order_id", "billed_at");

-- CreateIndex
CREATE INDEX "billing_events_status_paid_at_idx" ON "billing_events"("status", "paid_at");

-- CreateIndex
CREATE UNIQUE INDEX "survey_participation_service_order_item_id_key" ON "survey_participation"("service_order_item_id");

-- CreateIndex
CREATE INDEX "attachments_service_order_item_id_idx" ON "attachments"("service_order_item_id");

-- CreateIndex
CREATE INDEX "attachments_report_id_idx" ON "attachments"("report_id");

-- CreateIndex
CREATE INDEX "attachments_certificate_id_idx" ON "attachments"("certificate_id");

-- CreateIndex
CREATE INDEX "import_batches_laboratory_id_uploaded_at_idx" ON "import_batches"("laboratory_id", "uploaded_at");

-- CreateIndex
CREATE INDEX "import_batches_source_system_status_idx" ON "import_batches"("source_system", "status");

-- CreateIndex
CREATE INDEX "import_rows_import_batch_id_validation_state_idx" ON "import_rows"("import_batch_id", "validation_state");

-- CreateIndex
CREATE UNIQUE INDEX "import_rows_import_batch_id_source_sheet_source_row_number_key" ON "import_rows"("import_batch_id", "source_sheet", "source_row_number");

-- CreateIndex
CREATE INDEX "portal_records_section_category_status_idx" ON "portal_records"("section", "category", "status");

-- CreateIndex
CREATE INDEX "portal_records_laboratory_id_starts_at_idx" ON "portal_records"("laboratory_id", "starts_at");

-- CreateIndex
CREATE UNIQUE INDEX "portal_metric_definitions_code_key" ON "portal_metric_definitions"("code");

-- CreateIndex
CREATE INDEX "portal_metric_definitions_section_category_idx" ON "portal_metric_definitions"("section", "category");

-- CreateIndex
CREATE INDEX "portal_metric_publications_status_period_end_idx" ON "portal_metric_publications"("status", "period_end");

-- CreateIndex
CREATE UNIQUE INDEX "portal_metric_publications_metric_definition_id_laboratory__key" ON "portal_metric_publications"("metric_definition_id", "laboratory_id", "period_start", "period_end");

-- AddForeignKey
ALTER TABLE "applications" ADD CONSTRAINT "applications_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "user_lab_memberships" ADD CONSTRAINT "user_lab_memberships_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "user_lab_memberships" ADD CONSTRAINT "user_lab_memberships_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "access_grants" ADD CONSTRAINT "access_grants_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "access_grants" ADD CONSTRAINT "access_grants_application_id_fkey" FOREIGN KEY ("application_id") REFERENCES "applications"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "access_grants" ADD CONSTRAINT "access_grants_role_id_fkey" FOREIGN KEY ("role_id") REFERENCES "roles"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "access_grants" ADD CONSTRAINT "access_grants_granted_by_id_fkey" FOREIGN KEY ("granted_by_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "refresh_sessions" ADD CONSTRAINT "refresh_sessions_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "refresh_sessions" ADD CONSTRAINT "refresh_sessions_application_id_fkey" FOREIGN KEY ("application_id") REFERENCES "applications"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "auth_events" ADD CONSTRAINT "auth_events_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "auth_events" ADD CONSTRAINT "auth_events_application_id_fkey" FOREIGN KEY ("application_id") REFERENCES "applications"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "audit_events" ADD CONSTRAINT "audit_events_actor_user_id_fkey" FOREIGN KEY ("actor_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "customer_contacts" ADD CONSTRAINT "customer_contacts_customer_organization_id_fkey" FOREIGN KEY ("customer_organization_id") REFERENCES "customer_organizations"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "lab_assets" ADD CONSTRAINT "lab_assets_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "lab_assets" ADD CONSTRAINT "lab_assets_custodian_user_id_fkey" FOREIGN KEY ("custodian_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "asset_calibrations" ADD CONSTRAINT "asset_calibrations_lab_asset_id_fkey" FOREIGN KEY ("lab_asset_id") REFERENCES "lab_assets"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "asset_maintenance" ADD CONSTRAINT "asset_maintenance_lab_asset_id_fkey" FOREIGN KEY ("lab_asset_id") REFERENCES "lab_assets"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "service_orders" ADD CONSTRAINT "service_orders_customer_organization_id_fkey" FOREIGN KEY ("customer_organization_id") REFERENCES "customer_organizations"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "customer_instruments" ADD CONSTRAINT "customer_instruments_customer_organization_id_fkey" FOREIGN KEY ("customer_organization_id") REFERENCES "customer_organizations"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "service_order_items" ADD CONSTRAINT "service_order_items_service_order_id_fkey" FOREIGN KEY ("service_order_id") REFERENCES "service_orders"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "service_order_items" ADD CONSTRAINT "service_order_items_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "service_order_items" ADD CONSTRAINT "service_order_items_customer_instrument_id_fkey" FOREIGN KEY ("customer_instrument_id") REFERENCES "customer_instruments"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "calibration_jobs" ADD CONSTRAINT "calibration_jobs_service_order_item_id_fkey" FOREIGN KEY ("service_order_item_id") REFERENCES "service_order_items"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "calibration_jobs" ADD CONSTRAINT "calibration_jobs_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "staff_assignments" ADD CONSTRAINT "staff_assignments_calibration_job_id_fkey" FOREIGN KEY ("calibration_job_id") REFERENCES "calibration_jobs"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "staff_assignments" ADD CONSTRAINT "staff_assignments_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "workflow_events" ADD CONSTRAINT "workflow_events_service_order_item_id_fkey" FOREIGN KEY ("service_order_item_id") REFERENCES "service_order_items"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "target_changes" ADD CONSTRAINT "target_changes_service_order_item_id_fkey" FOREIGN KEY ("service_order_item_id") REFERENCES "service_order_items"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "reports" ADD CONSTRAINT "reports_calibration_job_id_fkey" FOREIGN KEY ("calibration_job_id") REFERENCES "calibration_jobs"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "reports" ADD CONSTRAINT "reports_author_user_id_fkey" FOREIGN KEY ("author_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "reports" ADD CONSTRAINT "reports_verifier_user_id_fkey" FOREIGN KEY ("verifier_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "reports" ADD CONSTRAINT "reports_approver_user_id_fkey" FOREIGN KEY ("approver_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "certificates" ADD CONSTRAINT "certificates_service_order_item_id_fkey" FOREIGN KEY ("service_order_item_id") REFERENCES "service_order_items"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "certificates" ADD CONSTRAINT "certificates_report_id_fkey" FOREIGN KEY ("report_id") REFERENCES "reports"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "certificates" ADD CONSTRAINT "certificates_approved_by_user_id_fkey" FOREIGN KEY ("approved_by_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "certificate_revisions" ADD CONSTRAINT "certificate_revisions_certificate_id_fkey" FOREIGN KEY ("certificate_id") REFERENCES "certificates"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "billing_events" ADD CONSTRAINT "billing_events_service_order_id_fkey" FOREIGN KEY ("service_order_id") REFERENCES "service_orders"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "survey_participation" ADD CONSTRAINT "survey_participation_service_order_item_id_fkey" FOREIGN KEY ("service_order_item_id") REFERENCES "service_order_items"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_service_order_item_id_fkey" FOREIGN KEY ("service_order_item_id") REFERENCES "service_order_items"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_customer_instrument_id_fkey" FOREIGN KEY ("customer_instrument_id") REFERENCES "customer_instruments"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_lab_asset_id_fkey" FOREIGN KEY ("lab_asset_id") REFERENCES "lab_assets"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_report_id_fkey" FOREIGN KEY ("report_id") REFERENCES "reports"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_certificate_id_fkey" FOREIGN KEY ("certificate_id") REFERENCES "certificates"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "attachments" ADD CONSTRAINT "attachments_import_batch_id_fkey" FOREIGN KEY ("import_batch_id") REFERENCES "import_batches"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "import_batches" ADD CONSTRAINT "import_batches_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "import_rows" ADD CONSTRAINT "import_rows_import_batch_id_fkey" FOREIGN KEY ("import_batch_id") REFERENCES "import_batches"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "portal_records" ADD CONSTRAINT "portal_records_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "portal_records" ADD CONSTRAINT "portal_records_owner_user_id_fkey" FOREIGN KEY ("owner_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "portal_metric_publications" ADD CONSTRAINT "portal_metric_publications_metric_definition_id_fkey" FOREIGN KEY ("metric_definition_id") REFERENCES "portal_metric_definitions"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "portal_metric_publications" ADD CONSTRAINT "portal_metric_publications_laboratory_id_fkey" FOREIGN KEY ("laboratory_id") REFERENCES "laboratories"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "portal_metric_publications" ADD CONSTRAINT "portal_metric_publications_approved_by_user_id_fkey" FOREIGN KEY ("approved_by_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;
