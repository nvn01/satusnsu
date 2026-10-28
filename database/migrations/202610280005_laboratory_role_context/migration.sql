-- Add role definitions only; no user receives a new grant or lab membership.
-- Operational roles retain the existing same-laboratory manager boundaries.
-- A technical signing authority must still be evidenced independently.
INSERT INTO peran(kode,nama,deskripsi) VALUES
('lab_executor','Pelaksana laboratorium','Ruang kerja Sistu sesuai keanggotaan lab yang aktif; bukan pengesahan kewenangan teknis.'),
('lab_supervisor','Penyelia laboratorium','Ruang kerja Sistu sesuai keanggotaan lab yang aktif; kewenangan teknis mengikuti bukti dan kebijakan lab.')
ON CONFLICT(kode) DO NOTHING;
