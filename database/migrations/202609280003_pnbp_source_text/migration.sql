-- SPARTA attr_kode_pnbp contains a semicolon-separated list and can exceed
-- 64 characters. Preserve the source value as text; it is not a single code.
ALTER TABLE "permohonan_layanan" RENAME COLUMN "kode_pnbp" TO "rincian_pnbp_sumber";
ALTER TABLE "permohonan_layanan" ALTER COLUMN "rincian_pnbp_sumber" TYPE TEXT;
