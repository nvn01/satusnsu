-- Olahan.Direktorat in the July certificate workbook and PNBP Per Lab in
-- REKAP CAPAIAN SNSU MRB_awal.xlsx both assign PR to SNSU TK. The roster
-- identifies laboratories, but does not establish their directorates.
UPDATE laboratorium SET kode_direktorat='SNSU_TK'
WHERE kode='SNSU-FOTOMETRI-RADIOMETRI';
