-- PostgreSQL truncates the original generated name at 63 bytes.
-- Keep that applied migration immutable and align the index with Prisma explicitly.
BEGIN;
SET LOCAL lock_timeout = '5s';
ALTER INDEX "riwayat_status_cmc_kemampuan_cmc_id_menjadi_status_terakhir_re_"
  RENAME TO cmc_history_current_revision_idx;
COMMIT;
