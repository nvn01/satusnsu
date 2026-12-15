-- Include archived and incomplete identities for operational filters. Aggregate
-- facts omit archived records and untitled CMC entries and cannot supply this population.
WITH identities AS (
 SELECT laboratorium_id lab,'ASSET'::text kind,id,lingkup_penggunaan fields FROM alat_laboratorium
 UNION ALL SELECT laboratorium_id,'PERSONNEL',id,lingkup FROM personel_laboratorium
 UNION ALL SELECT laboratorium_id,'DOCUMENT',id,lingkup_penggunaan FROM dokumen_laboratorium
 UNION ALL SELECT laboratorium_id,'ENVIRONMENT',id,ARRAY[]::text[] FROM seri_lingkungan
 UNION ALL SELECT r.laboratorium_id,'CAPABILITY',r.id,COALESCE(v.lingkup,ARRAY[]::text[]) FROM rekaman_kapabilitas r LEFT JOIN LATERAL(SELECT lingkup FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true
 UNION ALL SELECT laboratorium_id,'CMC',id,ARRAY[]::text[] FROM kemampuan_cmc
 UNION ALL SELECT w.laboratorium_id,'WORK',w.id,CASE WHEN jsonb_typeof(v.rekaman->'fields')='array' THEN ARRAY(SELECT jsonb_array_elements_text(v.rekaman->'fields')) ELSE ARRAY[]::text[] END FROM pekerjaan_sistu w LEFT JOIN LATERAL(SELECT rekaman FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id ORDER BY urutan DESC LIMIT 1) v ON true
), inputs AS (
 SELECT i.*,CASE WHEN h.entitas_id IS NOT NULL THEN i.id END AS binding_id
 FROM identities i
 LEFT JOIN (SELECT DISTINCT laboratorium_id,entitas_id FROM riwayat_pemetaan_sublingkup
            WHERE laboratorium_id=ANY($1::uuid[])) h
   ON h.laboratorium_id=i.lab AND h.entitas_id=i.id
 WHERE i.lab=ANY($1::uuid[])
), batches AS (
 -- A reviewed identity always resolves separately. Otherwise assignments
 -- depend only on laboratory, entity kind and the exact field array.
 SELECT lab,kind,fields,binding_id,array_agg(id) AS ids
 FROM inputs GROUP BY lab,kind,fields,binding_id
), matched AS MATERIALIZED (
 SELECT b.kind,b.ids FROM batches b
 WHERE EXISTS (
   SELECT 1 FROM subscope_assignments(b.lab,b.kind,b.binding_id,b.fields) f
   LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id
   LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id
   WHERE (s.kode=$2 OR $2='unmapped' AND f.subscope_id IS NULL) AND ($3='' OR d.kode=$3)
 )
)
SELECT jsonb_build_object('kind',m.kind,'id',member.id)
FROM matched m CROSS JOIN LATERAL unnest(m.ids) AS member(id)
