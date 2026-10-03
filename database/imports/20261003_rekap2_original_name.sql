-- Run after loading CSV (source_row_id,certificate,original_owner) into the
-- session-local rekap2_original_names table. The private source name is not
-- included in this repository. Preserve published facts and all account data.
DO $$
DECLARE affected integer;
BEGIN
  IF (SELECT count(*) FROM rekap2_original_names) <> 1 THEN
    RAISE EXCEPTION 'Expected exactly the one audited workbook name';
  END IF;
  UPDATE baris_impor r SET data_mentah=jsonb_set(r.data_mentah,
    ARRAY['Nama Pemilik'],to_jsonb(n.original_owner),false)
  FROM rekap2_original_names n,batch_impor b
  WHERE r.id=n.source_row_id AND r.batch_impor_id=b.id
    AND b.checksum_berkas='6e3bca9968d67c0fef1b10eead8212fad998fc8bf0f89454da21f9ab55519728'
    AND r.lembar_sumber='Olahan' AND r.data_mentah->>'No. Sertifikat'=n.certificate;
  GET DIAGNOSTICS affected = ROW_COUNT;
  IF affected <> 1 THEN RAISE EXCEPTION 'Workbook source identity mismatch'; END IF;
END $$;
