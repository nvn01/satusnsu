-- Repair the audited PMD gas identity literal. The canonical catalogue and PIC
-- classification remain unchanged. Unicode escapes avoid transport re-encoding.
BEGIN;
DO $$
DECLARE affected integer;
BEGIN
 UPDATE sparta_aturan_katalog_massa
 SET canonical_source_name=U&'Pressure Measuring Device (PMD) \2013 Gas'
 WHERE source_key='6' AND canonical_source_key='6'
  AND source_name=U&'Pressure Measuring Device (PMD) \2013 Gas'
  AND canonical_source_name IN (
   U&'Pressure Measuring Device (PMD) \2013 Gas',
   U&'Pressure Measuring Device (PMD) \00e2\20ac\201c Gas');
 GET DIAGNOSTICS affected=ROW_COUNT;
 IF affected<>1 THEN RAISE EXCEPTION 'Expected the reviewed PMD gas identity rule'; END IF;
END $$;
COMMIT;
