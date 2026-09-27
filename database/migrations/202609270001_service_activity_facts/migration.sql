-- The source worksheet stays immutable in import_rows. This table holds only
-- fields needed to link and analyze each service event.
CREATE TABLE "service_activity_facts" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "import_row_id" BIGINT NOT NULL,
    "kind" VARCHAR(32) NOT NULL,
    "event_on" DATE,
    "actor_name" TEXT,
    "reason" TEXT,
    "amount_rupiah" BIGINT,
    "paid_on" DATE,
    "certificate_number" VARCHAR(128),
    "join_status" VARCHAR(16) NOT NULL,
    "created_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "service_activity_facts_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "service_activity_facts_join_status_check"
      CHECK ("join_status" IN ('linked', 'ambiguous', 'unmatched')),
    CONSTRAINT "service_activity_facts_link_check"
      CHECK (("join_status" = 'linked') = ("certificate_number" IS NOT NULL))
);

CREATE UNIQUE INDEX "service_activity_facts_import_row_id_key"
  ON "service_activity_facts"("import_row_id");
CREATE INDEX "service_activity_facts_kind_event_on_idx"
  ON "service_activity_facts"("kind", "event_on");
CREATE INDEX "service_activity_facts_certificate_number_event_on_idx"
  ON "service_activity_facts"("certificate_number", "event_on");

ALTER TABLE "service_activity_facts"
  ADD CONSTRAINT "service_activity_facts_import_row_id_fkey"
  FOREIGN KEY ("import_row_id") REFERENCES "import_rows"("id")
  ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "service_activity_facts"
  ADD CONSTRAINT "service_activity_facts_certificate_number_fkey"
  FOREIGN KEY ("certificate_number") REFERENCES "certificate_facts"("certificate_number")
  ON DELETE RESTRICT ON UPDATE CASCADE;

-- Prisma's @@unique cannot express NULLS NOT DISTINCT. With the original
-- index, two directorate-wide publications (laboratory_id NULL) can share
-- the same metric and period. Build the stronger index before dropping it.
CREATE UNIQUE INDEX "portal_metric_publications_scope_period_not_distinct"
  ON "portal_metric_publications"
  ("metric_definition_id", "laboratory_id", "period_start", "period_end")
  NULLS NOT DISTINCT;
DROP INDEX "portal_metric_publications_metric_definition_id_laboratory__key";
ALTER INDEX "portal_metric_publications_scope_period_not_distinct"
  RENAME TO "portal_metric_publications_metric_definition_id_laboratory__key";
