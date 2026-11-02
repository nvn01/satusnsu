-- Additive scheduling metadata only. Existing sources remain manual/off.
-- Reverting the feature means disabling schedules; no source/history deletion.
ALTER TABLE sumber_dokumen_sistu
  ADD COLUMN pemeriksaan_otomatis boolean NOT NULL DEFAULT false,
  ADD COLUMN interval_pemeriksaan_menit integer NOT NULL DEFAULT 60,
  ADD COLUMN pemeriksaan_berikutnya timestamptz,
  ADD COLUMN sewa_pemeriksaan_sampai timestamptz,
  ADD COLUMN pemeriksaan_dimulai_pada timestamptz,
  ADD COLUMN kegagalan_beruntun integer NOT NULL DEFAULT 0,
  ADD COLUMN pengatur_pemeriksaan_id uuid REFERENCES pengguna(id) ON DELETE RESTRICT,
  ADD CONSTRAINT sumber_sistu_interval_check CHECK(interval_pemeriksaan_menit BETWEEN 15 AND 1440),
  ADD CONSTRAINT sumber_sistu_failure_check CHECK(kegagalan_beruntun BETWEEN 0 AND 12),
  ADD CONSTRAINT sumber_sistu_schedule_check CHECK(NOT pemeriksaan_otomatis OR
    (jenis='DRIVE' AND aktif AND pengatur_pemeriksaan_id IS NOT NULL AND pemeriksaan_berikutnya IS NOT NULL));

-- The source catalogue is bounded and small; no imported document bytes change.
CREATE INDEX sumber_sistu_due_check_idx ON sumber_dokumen_sistu(pemeriksaan_berikutnya,id)
  WHERE pemeriksaan_otomatis AND aktif AND jenis='DRIVE';
