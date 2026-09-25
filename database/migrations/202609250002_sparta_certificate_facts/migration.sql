-- The workbook is imported once as a central, versioned SPARTA snapshot.
-- This fact table contains only fields needed for safe aggregate reporting;
-- every original worksheet cell remains available in import_rows.raw_data.
ALTER TABLE "import_batches" ADD COLUMN "source_as_of" TIMESTAMPTZ(6);

CREATE UNIQUE INDEX "import_batches_source_system_file_checksum_key"
  ON "import_batches"("source_system", "file_checksum");

CREATE TABLE "sparta_certificate_facts" (
  "source_detail_id" VARCHAR(128) NOT NULL,
  "import_batch_id" UUID NOT NULL,
  "import_row_id" BIGINT NOT NULL,
  "certificate_number" VARCHAR(128) NOT NULL,
  "order_number" VARCHAR(128) NOT NULL,
  "source_division" VARCHAR(64) NOT NULL,
  "source_status" VARCHAR(128) NOT NULL,
  "registered_on" DATE NOT NULL,
  "authorized_on" DATE NOT NULL,
  "estimated_price_rupiah" BIGINT,
  "billed_price_rupiah" BIGINT,
  "source_as_of" TIMESTAMPTZ(6) NOT NULL,
  "updated_at" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "sparta_certificate_facts_pkey" PRIMARY KEY ("source_detail_id")
);

CREATE UNIQUE INDEX "sparta_certificate_facts_import_row_id_key"
  ON "sparta_certificate_facts"("import_row_id");
CREATE INDEX "sparta_certificate_facts_source_division_authorized_on_idx"
  ON "sparta_certificate_facts"("source_division", "authorized_on");
CREATE INDEX "sparta_certificate_facts_authorized_on_idx"
  ON "sparta_certificate_facts"("authorized_on");
CREATE INDEX "sparta_certificate_facts_order_number_idx"
  ON "sparta_certificate_facts"("order_number");

ALTER TABLE "sparta_certificate_facts"
  ADD CONSTRAINT "sparta_certificate_facts_import_batch_id_fkey"
  FOREIGN KEY ("import_batch_id") REFERENCES "import_batches"("id")
  ON DELETE RESTRICT ON UPDATE CASCADE;
ALTER TABLE "sparta_certificate_facts"
  ADD CONSTRAINT "sparta_certificate_facts_import_row_id_fkey"
  FOREIGN KEY ("import_row_id") REFERENCES "import_rows"("id")
  ON DELETE RESTRICT ON UPDATE CASCADE;
