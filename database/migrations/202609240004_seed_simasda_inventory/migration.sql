-- SI-MASDA development inventory observed on 24 September 2026.
-- The observed series are reference evidence only, never authoritative SNSU values.
-- Laboratory responsibilities cover the five initial applications and are partial
-- until the remaining SNSU MRB and SNSU TK laboratories are onboarded.

INSERT INTO "simasda_source_datasets" (
  "id", "code", "name", "columns", "source_environment", "observed_at", "notes"
) VALUES
  (
    '60000000-0000-4000-8000-000000000001',
    'SIMASDA-CMC-2025',
    'Jumlah CMC yang telah diakui dan sedang diajukan di tingkat internasional_2025',
    ARRAY['Tahun', 'Jumlah CMC SNSU TK', 'Jumlah CMC SNSU MRB', 'Total'],
    'SI-MASDA development/training',
    '2026-09-24T00:00:00+07:00',
    'Shared annual aggregate exposed by both SNSU MRB and SNSU TK training accounts.'
  ),
  (
    '60000000-0000-4000-8000-000000000002',
    'SIMASDA-METROLOGY-SERVICES-2025',
    'Jumlah layanan kemetrologian MRB & TK_2025',
    ARRAY['Tahun', 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'Bidang Termoelektrik dan Kimia (TK)', 'Total'],
    'SI-MASDA development/training',
    '2026-09-24T00:00:00+07:00',
    'Annual directorate totals. The official counting basis is not defined in the inspected metadata.'
  );

INSERT INTO "simasda_source_dataset_rows" ("id", "dataset_id", "year", "raw_data") VALUES
  ('62000000-0000-4000-8000-000000000001', '60000000-0000-4000-8000-000000000001', 2019, '{"snsu_tk":68,"snsu_mrb":59,"total":127}'::jsonb),
  ('62000000-0000-4000-8000-000000000002', '60000000-0000-4000-8000-000000000001', 2020, '{"snsu_tk":68,"snsu_mrb":61,"total":129}'::jsonb),
  ('62000000-0000-4000-8000-000000000003', '60000000-0000-4000-8000-000000000001', 2021, '{"snsu_tk":78,"snsu_mrb":68,"total":146}'::jsonb),
  ('62000000-0000-4000-8000-000000000004', '60000000-0000-4000-8000-000000000001', 2022, '{"snsu_tk":78,"snsu_mrb":68,"total":146}'::jsonb),
  ('62000000-0000-4000-8000-000000000005', '60000000-0000-4000-8000-000000000001', 2023, '{"snsu_tk":79,"snsu_mrb":69,"total":148}'::jsonb),
  ('62000000-0000-4000-8000-000000000006', '60000000-0000-4000-8000-000000000001', 2024, '{"snsu_tk":87,"snsu_mrb":74,"total":161}'::jsonb),
  ('62000000-0000-4000-8000-000000000007', '60000000-0000-4000-8000-000000000001', 2025, '{"snsu_tk":88,"snsu_mrb":76,"total":164}'::jsonb),
  ('62000000-0000-4000-8000-000000000008', '60000000-0000-4000-8000-000000000002', 2021, '{"mrb":748,"tk":579,"total":1327}'::jsonb),
  ('62000000-0000-4000-8000-000000000009', '60000000-0000-4000-8000-000000000002', 2022, '{"mrb":958,"tk":852,"total":1810}'::jsonb),
  ('62000000-0000-4000-8000-000000000010', '60000000-0000-4000-8000-000000000002', 2023, '{"mrb":1200,"tk":1096,"total":2296}'::jsonb),
  ('62000000-0000-4000-8000-000000000011', '60000000-0000-4000-8000-000000000002', 2024, '{"mrb":1311,"tk":1112,"total":2423}'::jsonb),
  ('62000000-0000-4000-8000-000000000012', '60000000-0000-4000-8000-000000000002', 2025, '{"mrb":1345,"tk":1204,"total":2549}'::jsonb);

INSERT INTO "simasda_components" (
  "id", "code", "producer_directorate", "title", "priority", "frequency",
  "definition", "classifications", "measure", "unit", "source_dataset_id",
  "series_method", "series_column", "visualization", "proposal_status",
  "system_status", "walidata_status", "semantic_state", "semantic_note",
  "public_url", "source_environment", "last_observed_at"
) VALUES
  (
    '61000000-0000-4000-8000-000000000001', 'MRB/001', 'SNSU_MRB',
    'Jumlah lingkup layanan Standar Nasional Satuan Ukuran Mekanika, Radiasi, dan Biologi (SNSU MRB)',
    true, 'ANNUAL',
    'Jumlah lingkup layanan SNSU MRB yang terakreditasi dan tidak terakreditasi KAN.',
    ARRAY[]::text[], 'TOTAL', 'lingkup layanan', NULL, 'SUM', 'Jumlah CMC SNSU MRB', 'BAR', 'DITERIMA',
    'UNVERIFIED', 'UNVERIFIED', 'SEMANTIC_MISMATCH',
    'Komponen didefinisikan sebagai lingkup layanan, tetapi kolom seri bernama Jumlah CMC SNSU MRB dan nilai 2024-2025 berbeda dari seri CMC MRB.',
    'https://dev-data.bsn.go.id/dataset/96a8eec3-8605-4c81-81ca-4146e4e644f8',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000002', 'MRB/002', 'SNSU_MRB',
    'Jumlah Calibration and Measurement Capability (CMC) yang telah diakui dan sedang diajukan di tingkat internasional',
    true, 'ANNUAL',
    'Jumlah kemampuan pengukuran dan kalibrasi yang diakui secara global atau sedang diajukan ke BIPM untuk dimuat di KCDB.',
    ARRAY['Jenis Laboratorium', 'Jumlah CMC yang telah diakui', 'Jumlah CMC yang sedang diajukan'],
    'TOTAL', 'lingkup', '60000000-0000-4000-8000-000000000001', 'SUM', 'Jumlah CMC SNSU MRB', 'BAR', 'DITERIMA',
    'UNVERIFIED', 'UNVERIFIED', 'CONFIRMED', NULL,
    'https://dev-data.bsn.go.id/dataset/1c31a27a-fa2d-42a2-bb8d-1b64a2b1dfda',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000003', 'MRB/003', 'SNSU_MRB',
    'Jumlah layanan kemetrologian di bidang mekanika, radiasi, dan biologi',
    true, 'ANNUAL',
    'Layanan pengukuran, kalibrasi, uji profisiensi, dan bahan acuan bagi pengguna internal dan eksternal di bidang MRB.',
    ARRAY['Jenis laboratorium', 'Jumlah sertifikat'], 'TOTAL', 'layanan',
    '60000000-0000-4000-8000-000000000002', 'SUM', 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'BAR', 'DITERIMA',
    'UNVERIFIED', 'UNVERIFIED', 'NEEDS_CONFIRMATION',
    'Metadata menyebut layanan dan jumlah sertifikat, tetapi belum menetapkan apakah agregasi resmi menghitung order, item layanan, sertifikat, atau instrumen pelanggan.',
    'https://dev-data.bsn.go.id/dataset/cb42b1b0-841b-42e0-9341-49501f2b2154',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000004', 'MRB/004', 'SNSU_MRB',
    'Jumlah panduan kalibrasi di bidang Standar Nasional Satuan Ukuran Mekanika, Radiasi, dan Biologi (SNSU MRB)',
    true, 'ANNUAL',
    'Jumlah panduan kalibrasi SNSU MRB yang resmi diterbitkan dan dipublikasikan pada situs BSN.',
    ARRAY['Jenis layanan'], 'TOTAL', 'dokumen', NULL, NULL, NULL, NULL, 'DITERIMA',
    NULL, 'NOT_UPDATED', 'CONFIRMED', 'Belum ada data atau seri yang diimpor pada sistem pengembangan.',
    'https://dev-data.bsn.go.id/dataset/d144e58a-aa7b-4848-b99b-a114c1b20b9e',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000005', 'TEK/001', 'SNSU_TK',
    'Jumlah lingkup layanan Standar Nasional Satuan Ukuran Termoelektrik dan Kimia (SNSU TK)',
    true, 'ANNUAL',
    'Jumlah lingkup layanan SNSU TK yang terakreditasi dan tidak terakreditasi KAN.',
    ARRAY[]::text[], 'TOTAL', 'lingkup layanan', NULL, NULL, NULL, NULL, 'DITERIMA',
    NULL, 'NOT_UPDATED', 'NEEDS_CONFIRMATION', 'Belum ada data, seri, atau kolom sumber yang diimpor pada sistem pengembangan.',
    'https://dev-data.bsn.go.id/dataset/16691922-1c07-47dc-a608-b4bbcd00f3a7',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000006', 'TEK/002', 'SNSU_TK',
    'Jumlah Calibration and Measurement Capability (CMC) yang telah diakui dan sedang diajukan di tingkat internasional',
    true, 'ANNUAL',
    'Jumlah kemampuan pengukuran dan kalibrasi yang diakui secara global atau sedang diajukan ke BIPM untuk dimuat di KCDB.',
    ARRAY['Jenis Laboratorium', 'Jumlah CMC yang telah diakui', 'Jumlah CMC yang sedang diajukan'],
    'TOTAL', 'lingkup', '60000000-0000-4000-8000-000000000001', 'SUM', 'Jumlah CMC SNSU TK', 'BAR', 'DITERIMA',
    'UNVERIFIED', 'UNVERIFIED', 'CONFIRMED', NULL,
    'https://dev-data.bsn.go.id/dataset/3ae1b27f-3375-467c-a6b9-b8ba26ad506a',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000007', 'TEK/003', 'SNSU_TK',
    'Jumlah layanan kemetrologian di bidang termoelektrik dan kimia',
    true, 'ANNUAL',
    'Layanan pengukuran, kalibrasi, uji profisiensi, dan bahan acuan bagi pengguna internal dan eksternal di bidang TK.',
    ARRAY['Jenis laboratorium', 'Jumlah sertifikat'], 'TOTAL', 'layanan',
    '60000000-0000-4000-8000-000000000002', 'SUM', 'Bidang Termoelektrik dan Kimia (TK)', 'BAR', 'DITERIMA',
    'UNVERIFIED', 'UNVERIFIED', 'NEEDS_CONFIRMATION',
    'Metadata menyebut layanan dan jumlah sertifikat, tetapi belum menetapkan apakah agregasi resmi menghitung order, item layanan, sertifikat, atau instrumen pelanggan.',
    'https://dev-data.bsn.go.id/dataset/435192bf-7f57-4100-b204-1b0a969429d4',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000008', 'TEK/004', 'SNSU_TK',
    'Jumlah panduan Standar Nasional Satuan Ukuran Termoelektrik dan Kimia (SNSU TK) yang sudah dipublikasikan',
    true, 'ANNUAL',
    'Jumlah panduan SNSU TK yang resmi diterbitkan dan dipublikasikan pada situs BSN.',
    ARRAY['Jenis layanan'], 'TOTAL', 'dokumen', NULL, NULL, NULL, NULL, 'DITERIMA',
    NULL, 'NOT_UPDATED', 'CONFIRMED', 'Belum ada data atau seri yang diimpor pada sistem pengembangan.',
    'https://dev-data.bsn.go.id/dataset/7800fba6-90c5-44d8-bb4d-37d366aaf65a',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  ),
  (
    '61000000-0000-4000-8000-000000000009', 'TEK/005', 'SNSU_TK',
    'Jumlah karya tulis yang telah dipublikasikan', false, 'ANNUAL',
    'Jumlah karya tulis ilmiah di bidang SNSU TK yang telah dipublikasikan.',
    ARRAY['Jenis laboratorium'], 'TOTAL', 'dokumen', NULL, NULL, NULL, NULL, 'DITERIMA',
    NULL, 'NOT_UPDATED', 'CONFIRMED', 'Belum ada data atau seri yang diimpor pada sistem pengembangan.',
    'https://dev-data.bsn.go.id/dataset/05c7549f-0f7f-4b92-b7ad-dfdeee5bafc7',
    'SI-MASDA development/training', '2026-09-24T00:00:00+07:00'
  );

UPDATE "simasda_components"
SET
  "publication_access" = 'PUBLIC',
  "temporary_data" = false,
  "has_dynamic_tables" = false,
  "has_activity_metadata" = false;

UPDATE "simasda_components"
SET
  "publication_content" = 'DATA_AND_SERIES',
  "imported_data_present" = true,
  "generated_series_present" = true
WHERE "code" IN ('MRB/001', 'MRB/002', 'MRB/003', 'TEK/002', 'TEK/003');

UPDATE "simasda_components"
SET
  "publication_content" = 'EMPTY_SERIES',
  "imported_data_present" = false,
  "generated_series_present" = false
WHERE "code" IN ('MRB/004', 'TEK/001', 'TEK/004', 'TEK/005');

UPDATE "simasda_components"
SET
  "statistical_scope" = 'Standar Nasional Satuan Ukuran',
  "statistical_activity" = 'Kompilasi Produk Administrasi',
  "concept" = '-'
WHERE "code" IN ('MRB/001', 'MRB/002', 'MRB/003', 'TEK/002', 'TEK/003');

UPDATE "simasda_components" SET "source_updated_at" = '2026-06-19T15:07:00+07:00' WHERE "code" = 'MRB/001';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-19T16:05:00+07:00' WHERE "code" = 'MRB/002';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-22T20:41:00+07:00' WHERE "code" = 'MRB/003';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-08T13:25:00+07:00' WHERE "code" = 'MRB/004';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-08T13:24:00+07:00' WHERE "code" = 'TEK/001';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-19T16:09:00+07:00' WHERE "code" = 'TEK/002';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-22T20:42:00+07:00' WHERE "code" = 'TEK/003';
UPDATE "simasda_components" SET "source_updated_at" = '2026-06-08T13:24:00+07:00' WHERE "code" IN ('TEK/004', 'TEK/005');

-- Initial lab ownership: every selected lab can submit the components belonging
-- to its directorate. These rows do not claim complete directorate coverage.
INSERT INTO "simasda_component_lab_responsibilities" (
  "component_id", "laboratory_id", "responsibility", "can_submit", "can_view", "coverage_note"
)
SELECT component_id, laboratory_id, 'CONTRIBUTOR', true, true,
  'Initial application contributor only; remaining laboratories in this directorate must be onboarded before totals are complete.'
FROM (VALUES
  ('61000000-0000-4000-8000-000000000001'::uuid, '10000000-0000-4000-8000-000000000001'::uuid),
  ('61000000-0000-4000-8000-000000000001'::uuid, '10000000-0000-4000-8000-000000000002'::uuid),
  ('61000000-0000-4000-8000-000000000001'::uuid, '10000000-0000-4000-8000-000000000003'::uuid),
  ('61000000-0000-4000-8000-000000000002'::uuid, '10000000-0000-4000-8000-000000000001'::uuid),
  ('61000000-0000-4000-8000-000000000002'::uuid, '10000000-0000-4000-8000-000000000002'::uuid),
  ('61000000-0000-4000-8000-000000000002'::uuid, '10000000-0000-4000-8000-000000000003'::uuid),
  ('61000000-0000-4000-8000-000000000003'::uuid, '10000000-0000-4000-8000-000000000001'::uuid),
  ('61000000-0000-4000-8000-000000000003'::uuid, '10000000-0000-4000-8000-000000000002'::uuid),
  ('61000000-0000-4000-8000-000000000003'::uuid, '10000000-0000-4000-8000-000000000003'::uuid),
  ('61000000-0000-4000-8000-000000000004'::uuid, '10000000-0000-4000-8000-000000000001'::uuid),
  ('61000000-0000-4000-8000-000000000004'::uuid, '10000000-0000-4000-8000-000000000002'::uuid),
  ('61000000-0000-4000-8000-000000000004'::uuid, '10000000-0000-4000-8000-000000000003'::uuid),
  ('61000000-0000-4000-8000-000000000005'::uuid, '10000000-0000-4000-8000-000000000004'::uuid),
  ('61000000-0000-4000-8000-000000000005'::uuid, '10000000-0000-4000-8000-000000000005'::uuid),
  ('61000000-0000-4000-8000-000000000006'::uuid, '10000000-0000-4000-8000-000000000004'::uuid),
  ('61000000-0000-4000-8000-000000000006'::uuid, '10000000-0000-4000-8000-000000000005'::uuid),
  ('61000000-0000-4000-8000-000000000007'::uuid, '10000000-0000-4000-8000-000000000004'::uuid),
  ('61000000-0000-4000-8000-000000000007'::uuid, '10000000-0000-4000-8000-000000000005'::uuid),
  ('61000000-0000-4000-8000-000000000008'::uuid, '10000000-0000-4000-8000-000000000004'::uuid),
  ('61000000-0000-4000-8000-000000000008'::uuid, '10000000-0000-4000-8000-000000000005'::uuid),
  ('61000000-0000-4000-8000-000000000009'::uuid, '10000000-0000-4000-8000-000000000004'::uuid),
  ('61000000-0000-4000-8000-000000000009'::uuid, '10000000-0000-4000-8000-000000000005'::uuid)
) AS ownership(component_id, laboratory_id);

-- Series visible in SI-MASDA development. These are preserved exactly as
-- observations, including the MRB/001 mismatch.
INSERT INTO "simasda_series_values" (
  "component_id", "year", "numeric_value", "value_origin", "is_authoritative",
  "source_column", "source_reference", "observed_at"
) VALUES
  ('61000000-0000-4000-8000-000000000001', 2019, 59, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000001', 2020, 61, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000001', 2021, 68, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000001', 2022, 68, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000001', 2023, 69, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000001', 2024, 72, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000001', 2025, 79, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SI-MASDA MRB/001 development page', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2019, 59, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2020, 61, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2021, 68, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2022, 68, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2023, 69, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2024, 74, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000002', 2025, 76, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU MRB', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000003', 2021, 748, 'EXTERNAL_OBSERVED', false, 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000003', 2022, 958, 'EXTERNAL_OBSERVED', false, 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000003', 2023, 1200, 'EXTERNAL_OBSERVED', false, 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000003', 2024, 1311, 'EXTERNAL_OBSERVED', false, 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000003', 2025, 1345, 'EXTERNAL_OBSERVED', false, 'Bidang Mekanika, Radiasi, dan Biologi (MRB)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2019, 68, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2020, 68, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2021, 78, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2022, 78, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2023, 79, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2024, 87, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000006', 2025, 88, 'EXTERNAL_OBSERVED', false, 'Jumlah CMC SNSU TK', 'SIMASDA-CMC-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000007', 2021, 579, 'EXTERNAL_OBSERVED', false, 'Bidang Termoelektrik dan Kimia (TK)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000007', 2022, 852, 'EXTERNAL_OBSERVED', false, 'Bidang Termoelektrik dan Kimia (TK)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000007', 2023, 1096, 'EXTERNAL_OBSERVED', false, 'Bidang Termoelektrik dan Kimia (TK)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000007', 2024, 1112, 'EXTERNAL_OBSERVED', false, 'Bidang Termoelektrik dan Kimia (TK)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00'),
  ('61000000-0000-4000-8000-000000000007', 2025, 1204, 'EXTERNAL_OBSERVED', false, 'Bidang Termoelektrik dan Kimia (TK)', 'SIMASDA-METROLOGY-SERVICES-2025', '2026-09-24T00:00:00+07:00');

-- Versioned calculation contracts. Service totals intentionally remain UNKNOWN
-- until Bu Dyah/Pusdatin confirms the official counting event.
INSERT INTO "simasda_export_mappings" (
  "id", "component_id", "laboratory_id", "scope_key", "version", "source_entity",
  "aggregation_method", "aggregation_basis", "filter_definition", "semantic_state",
  "mapping_note", "requires_lab_approval", "requires_directorate_approval"
) VALUES
  ('64000000-0000-4000-8000-000000000001', '61000000-0000-4000-8000-000000000001', NULL, 'directorate', 1, 'service_scopes', 'COUNT', 'SERVICE_SCOPE', '{"directorate":"SNSU_MRB","accreditation_state":["ACCREDITED","NOT_ACCREDITED"]}'::jsonb, 'SEMANTIC_MISMATCH', 'Do not export until the mismatched SI-MASDA source column is clarified.', true, true),
  ('64000000-0000-4000-8000-000000000002', '61000000-0000-4000-8000-000000000002', NULL, 'directorate', 1, 'cmc_capabilities', 'COUNT', 'CMC_CAPABILITY', '{"directorate":"SNSU_MRB","recognition_state":["RECOGNIZED","PROPOSED"]}'::jsonb, 'CONFIRMED', 'Count current recognized and proposed CMC capabilities after lab approval.', true, true),
  ('64000000-0000-4000-8000-000000000003', '61000000-0000-4000-8000-000000000003', NULL, 'directorate', 1, 'service_order_items', 'COUNT', 'UNKNOWN', '{"directorate":"SNSU_MRB","service_type":["MEASUREMENT","CALIBRATION","PROFICIENCY_TESTING","REFERENCE_MATERIAL"]}'::jsonb, 'NEEDS_CONFIRMATION', 'Confirm whether one service means an order, service item, certificate, or customer instrument before calculation.', true, true),
  ('64000000-0000-4000-8000-000000000004', '61000000-0000-4000-8000-000000000004', NULL, 'directorate', 1, 'knowledge_publications', 'COUNT', 'PUBLICATION', '{"directorate":"SNSU_MRB","publication_type":["CALIBRATION_GUIDE","SNSU_GUIDE"],"officially_published":true}'::jsonb, 'CONFIRMED', 'Count officially issued and published guide documents.', true, true),
  ('64000000-0000-4000-8000-000000000005', '61000000-0000-4000-8000-000000000005', NULL, 'directorate', 1, 'service_scopes', 'COUNT', 'SERVICE_SCOPE', '{"directorate":"SNSU_TK","accreditation_state":["ACCREDITED","NOT_ACCREDITED"]}'::jsonb, 'NEEDS_CONFIRMATION', 'Definition is known; official initial values and source column are still absent.', true, true),
  ('64000000-0000-4000-8000-000000000006', '61000000-0000-4000-8000-000000000006', NULL, 'directorate', 1, 'cmc_capabilities', 'COUNT', 'CMC_CAPABILITY', '{"directorate":"SNSU_TK","recognition_state":["RECOGNIZED","PROPOSED"]}'::jsonb, 'CONFIRMED', 'Count current recognized and proposed CMC capabilities after lab approval.', true, true),
  ('64000000-0000-4000-8000-000000000007', '61000000-0000-4000-8000-000000000007', NULL, 'directorate', 1, 'service_order_items', 'COUNT', 'UNKNOWN', '{"directorate":"SNSU_TK","service_type":["MEASUREMENT","CALIBRATION","PROFICIENCY_TESTING","REFERENCE_MATERIAL"]}'::jsonb, 'NEEDS_CONFIRMATION', 'Confirm whether one service means an order, service item, certificate, or customer instrument before calculation.', true, true),
  ('64000000-0000-4000-8000-000000000008', '61000000-0000-4000-8000-000000000008', NULL, 'directorate', 1, 'knowledge_publications', 'COUNT', 'PUBLICATION', '{"directorate":"SNSU_TK","publication_type":["CALIBRATION_GUIDE","SNSU_GUIDE"],"officially_published":true}'::jsonb, 'CONFIRMED', 'Count officially issued and published guide documents.', true, true),
  ('64000000-0000-4000-8000-000000000009', '61000000-0000-4000-8000-000000000009', NULL, 'directorate', 1, 'knowledge_publications', 'COUNT', 'PUBLICATION', '{"directorate":"SNSU_TK","publication_type":["SCIENTIFIC_PAPER"],"officially_published":true}'::jsonb, 'CONFIRMED', 'Count published scientific papers in the SNSU TK field.', true, true);
