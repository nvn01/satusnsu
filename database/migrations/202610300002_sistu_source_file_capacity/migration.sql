-- Source archives accept files up to 16 MiB. Ordinary evidence APIs retain
-- their 8 MiB request limit; this storage ceiling accommodates source copies.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE "isi_berkas_sistu"
  DROP CONSTRAINT "sistu_file_size",
  ADD CONSTRAINT "sistu_file_size"
    CHECK (octet_length("isi") BETWEEN 1 AND 16777216);

COMMIT;
