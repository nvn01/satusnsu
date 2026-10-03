-- Olahan.Direktorat in the July certificate workbook and PNBP Per Lab in
-- REKAP CAPAIAN SNSU MRB_awal.xlsx both assign PR to SNSU TK. The roster
-- identifies laboratories, but does not establish their directorates.
-- July workbook SHA256: 6e3bca9968d67c0fef1b10eead8212fad998fc8bf0f89454da21f9ab55519728.
-- Evidence and scope: docs/exploration-dashboard-contract.md.
UPDATE laboratorium SET kode_direktorat='SNSU_TK'
WHERE kode='SNSU-FOTOMETRI-RADIOMETRI';
