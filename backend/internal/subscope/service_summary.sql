-- Coverage spans the authorized display labs. Only the detail series and
-- cutoffs are narrowed by the selected scope and measurement.
WITH facts AS MATERIALIZED (
  SELECT f.id, f.lab, f.subscope_id, f.mapping_state, f.certificate_no,
         f.registered_on, f.authorized_on, s.kode, s.nama,
         (cardinality($2::int[])=0 OR extract(year FROM f.registered_on)::int=ANY($2)) AS registration_year,
         (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2)) AS authorization_year,
         ($3='' OR s.kode=$3 OR ($3='unmapped' AND f.subscope_id IS NULL))
           AND ($4='' OR d.kode=$4) AS selected
  FROM subscope_service_facts f
  LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id
  LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id
  WHERE f.lab=ANY($1::uuid[])
), totals AS (
  SELECT l.nama, f.kode, jsonb_build_object(
    'laboratoryId',f.lab,'laboratoryName',l.nama,
    'code',COALESCE(f.kode,'unmapped'),'name',COALESCE(f.nama,'Belum terpetakan'),
    'unassigned',f.subscope_id IS NULL,
    'services',jsonb_build_object(
      'requests',count(DISTINCT f.id) FILTER (WHERE f.registered_on IS NOT NULL AND f.registration_year),
      'certificates',count(DISTINCT f.certificate_no) FILTER (WHERE f.authorized_on IS NOT NULL AND f.authorization_year),
      'datedCertificates',count(DISTINCT f.certificate_no) FILTER (WHERE f.authorized_on>=f.registered_on AND f.authorization_year),
      'medianDays',percentile_cont(0.5) WITHIN GROUP (ORDER BY f.authorized_on-f.registered_on)
        FILTER (WHERE f.certificate_no IS NOT NULL AND f.authorized_on>=f.registered_on AND f.authorization_year),
      'p90Days',percentile_cont(0.9) WITHIN GROUP (ORDER BY f.authorized_on-f.registered_on)
        FILTER (WHERE f.certificate_no IS NOT NULL AND f.authorized_on>=f.registered_on AND f.authorization_year)
    )) AS item
  FROM facts f JOIN laboratorium l ON l.id=f.lab
  WHERE f.selected
  GROUP BY f.lab,l.nama,f.kode,f.nama,f.subscope_id
), identities AS (
  SELECT 'REQUEST' AS kind,id,mapping_state FROM facts WHERE registered_on IS NOT NULL AND registration_year
  UNION ALL
  SELECT 'CERTIFICATE',id,mapping_state FROM facts WHERE certificate_no IS NOT NULL AND authorization_year
), coverage AS (
  SELECT kind,jsonb_build_object(
    'kind',kind,'total',count(DISTINCT id),
    'mapped',count(DISTINCT id) FILTER (WHERE mapping_state='MAPPED'),
    'unmapped',count(DISTINCT id) FILTER (WHERE mapping_state='UNMAPPED'),
    'ambiguous',count(DISTINCT id) FILTER (WHERE mapping_state='AMBIGUOUS'),
    'excluded',count(DISTINCT id) FILTER (WHERE mapping_state='EXCLUDED'),
    'multiScope',0) AS item
  FROM identities GROUP BY kind
), dates AS (
  SELECT lab,kode,nama,registered_on AS event_day,1 AS req,0 AS cert
  FROM facts WHERE selected AND registered_on IS NOT NULL AND registration_year
  UNION ALL
  SELECT lab,kode,nama,authorized_on,0,1
  FROM facts WHERE selected AND certificate_no IS NOT NULL AND authorized_on IS NOT NULL AND authorization_year
), monthly AS (
  SELECT lab,kode,nama,extract(year FROM event_day)::int AS year,extract(month FROM event_day)::int AS month,
         sum(req) AS requests,sum(cert) AS certificates
  FROM dates GROUP BY 1,2,3,4,5
)
SELECT COALESCE((SELECT jsonb_agg(item ORDER BY nama,kode NULLS LAST) FROM totals),'[]'),
       COALESCE((SELECT jsonb_agg(item ORDER BY kind) FROM coverage),'[]'),
       COALESCE((SELECT jsonb_agg(jsonb_build_object(
         'laboratoryId',lab,'code',COALESCE(kode,'unmapped'),'name',COALESCE(nama,'Belum terpetakan'),
         'year',year,'month',month,'requests',requests,'certificates',certificates)
         ORDER BY lab,year,month,kode) FROM monthly),'[]'),
       COALESCE(max(registered_on) FILTER (WHERE registration_year)::text,''),
       COALESCE(max(authorized_on) FILTER (WHERE authorization_year)::text,'')
FROM facts WHERE selected
