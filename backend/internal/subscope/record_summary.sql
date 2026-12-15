-- Resolve each record once. Mapping coverage deliberately ignores the
-- selected scope, while support and capability counts honor the selection.
WITH facts AS MATERIALIZED (
  SELECT f.lab,f.kind,f.id,f.state,f.mapping_state,f.subscope_id,f.measurement_id
  FROM subscope_record_facts f
  WHERE f.lab=ANY($1::uuid[]) AND (f.kind IN ('ASSET','PERSONNEL','DOCUMENT','METHOD')
    OR cardinality($2::int[])=0 OR f.source_year=ANY($2))
), totals AS (
  SELECT l.nama,s.kode,jsonb_build_object('laboratoryId',f.lab,'laboratoryName',l.nama,'code',COALESCE(s.kode,'unmapped'),'name',COALESCE(s.nama,'Belum terpetakan'),'unassigned',f.subscope_id IS NULL,
 'capabilities',jsonb_build_object(
 'scopes',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE'),
 'scopeDrafts',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND f.state='DRAFT'),
 'scopeProposals',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND v.tahap='PROPOSAL'),
 'scopeDecisions',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND v.tahap='DECISION'),
 'methods',count(DISTINCT f.id) FILTER(WHERE f.kind='METHOD'),
 'methodPrimary',count(DISTINCT f.id) FILTER(WHERE f.kind='METHOD' AND v.jenis_sumber_metode='PRIMARY'),
 'methodReference',count(DISTINCT f.id) FILTER(WHERE f.kind='METHOD' AND v.jenis_sumber_metode='REFERENCE'),
 'assurance',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSURANCE'),
 'assurancePass',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSURANCE' AND v.penilaian='REPORTED_PASS'),
 'assuranceFail',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSURANCE' AND v.penilaian='REPORTED_FAIL'),
 'withReferenceMethod',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND NULLIF(trim(v.metode_acuan),'') IS NOT NULL)),
 'support',jsonb_build_object('assets',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSET'),
 'assetsUnknownCondition',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSET' AND a.status IS NULL),
 'personnel',count(DISTINCT f.id) FILTER(WHERE f.kind='PERSONNEL'),
 'documents',count(DISTINCT f.id) FILTER(WHERE f.kind='DOCUMENT'),
 'environmentSeries',count(DISTINCT f.id) FILTER(WHERE f.kind='ENVIRONMENT'),
 'cmc',count(DISTINCT f.id) FILTER(WHERE f.kind='CMC'),
 'quality',count(DISTINCT f.id) FILTER(WHERE f.kind IN ('IMPROVEMENT','CORRECTION')),
 'insitu',count(DISTINCT f.id) FILTER(WHERE f.kind='INSITU')))
 AS item
 FROM facts f JOIN laboratorium l ON l.id=f.lab LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id
 LEFT JOIN LATERAL(SELECT tahap,jenis_sumber_metode,penilaian,metode_acuan FROM versi_kapabilitas WHERE rekaman_id=f.id ORDER BY urutan DESC LIMIT 1) v ON f.kind IN ('METHOD','ASSURANCE','SCOPE')
 LEFT JOIN alat_laboratorium a ON a.id=f.id AND f.kind='ASSET'
 WHERE ($3='' OR s.kode=$3 OR ($3='unmapped' AND f.subscope_id IS NULL)) AND ($4='' OR d.kode=$4)
 GROUP BY f.lab,l.nama,s.kode,s.nama,f.subscope_id
), identities AS (
  SELECT kind,id,bool_or(mapping_state='MAPPED') AS mapped,bool_or(mapping_state='AMBIGUOUS') AS ambiguous,
         bool_or(mapping_state='EXCLUDED') AS excluded,count(DISTINCT subscope_id) AS scopes
  FROM facts GROUP BY kind,id
), coverage AS (
  SELECT kind,jsonb_build_object('kind',kind,'total',count(*),
    'mapped',count(*) FILTER (WHERE mapped),
    'unmapped',count(*) FILTER (WHERE NOT mapped AND NOT ambiguous AND NOT excluded),
    'ambiguous',count(*) FILTER (WHERE ambiguous),'excluded',count(*) FILTER (WHERE excluded),
    'multiScope',count(*) FILTER (WHERE scopes>1)) AS item
  FROM identities GROUP BY kind
)
SELECT COALESCE((SELECT jsonb_agg(item ORDER BY nama,kode NULLS LAST) FROM totals),'[]'),
       COALESCE((SELECT jsonb_agg(item ORDER BY kind) FROM coverage),'[]')
