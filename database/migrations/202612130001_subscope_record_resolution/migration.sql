-- This is a planner estimate, never a limit on multi-scope assignments.
ALTER FUNCTION subscope_assignments(uuid,text,uuid,text[]) ROWS 2;

-- Label-only assignments depend on the lab, record kind and exact field array.
-- Resolve those once per distinct input. Always pass the original identity for
-- any mapping history, including exclusions, overrides and stale versions.
-- Keep the view live so an edit takes effect in the next read snapshot.
CREATE OR REPLACE VIEW subscope_record_facts AS
WITH records AS (
 SELECT a.laboratorium_id lab,'ASSET'::text kind,a.id,a.nama title,a.lingkup_penggunaan fields,
 a.status_rekaman state,NULL::integer source_year,NULL::date source_date,a.revisi revision FROM alat_laboratorium a
 UNION ALL SELECT p.laboratorium_id,'PERSONNEL',p.id,p.nama,p.lingkup,p.status_rekaman,p.tahun_sumber,NULL::date,p.revisi FROM personel_laboratorium p
 UNION ALL SELECT d.laboratorium_id,'DOCUMENT',d.id,d.judul,d.lingkup_penggunaan,d.status_rekaman,NULL::integer,NULL::date,d.revisi FROM dokumen_laboratorium d
 UNION ALL SELECT s.laboratorium_id,'ENVIRONMENT',s.id,s.ruang||' · '||s.parameter,'{}'::text[],s.status_rekaman,s.tahun,NULL::date,s.revisi FROM seri_lingkungan s
 UNION ALL SELECT r.laboratorium_id,r.jenis,r.id,v.judul,v.lingkup,v.status_rekaman,
 COALESCE(v.tahun,extract(year FROM v.tanggal)::int),v.tanggal,r.revisi
 FROM rekaman_kapabilitas r JOIN LATERAL(SELECT * FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true
 UNION ALL SELECT c.laboratorium_id,'CMC',c.id,c.judul,'{}'::text[],c.status::text,c.tahun_pengajuan,c.diajukan_pada,c.revisi_catatan
 FROM kemampuan_cmc c WHERE length(btrim(c.judul))>0
 UNION ALL SELECT w.laboratorium_id,w.jenis,w.id,v.rekaman->>'title',
 CASE WHEN jsonb_typeof(v.rekaman->'fields')='array' THEN ARRAY(SELECT jsonb_array_elements_text(v.rekaman->'fields')) ELSE '{}'::text[] END,
 v.rekaman->>'state',COALESCE(NULLIF(v.rekaman->>'year','0')::int,NULLIF(left(v.rekaman->>'date',4),'')::int),
 NULLIF(v.rekaman->>'date','')::date,w.revisi FROM pekerjaan_sistu w
 JOIN LATERAL(SELECT * FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id ORDER BY urutan DESC LIMIT 1) v ON true
), inputs AS MATERIALIZED (
 SELECT r.*,CASE WHEN h.entitas_id IS NOT NULL OR r.kind='CATALOG' THEN r.id END AS binding_id
 FROM records r
 LEFT JOIN (SELECT DISTINCT laboratorium_id,entitas_id FROM riwayat_pemetaan_sublingkup) h
   ON h.laboratorium_id=r.lab AND h.entitas_id=r.id
 WHERE r.state<>'ARCHIVED'
), groups AS (
 SELECT lab,kind,fields,binding_id,array_agg(id) AS ids
 FROM inputs
 GROUP BY lab,kind,fields,binding_id
), resolved AS MATERIALIZED (
 SELECT g.lab,g.kind,g.ids,m.subscope_id,m.measurement_id,m.mapping_state,m.basis
 FROM groups g
 CROSS JOIN LATERAL subscope_assignments(g.lab,g.kind,g.binding_id,g.fields) m
)
SELECT r.lab,r.kind,r.id,r.title,r.fields,r.state,r.source_year,r.source_date,r.revision,
       m.subscope_id,m.measurement_id,m.mapping_state,m.basis
FROM resolved m
CROSS JOIN LATERAL unnest(m.ids) AS member(id)
JOIN inputs r ON r.lab=m.lab AND r.kind=m.kind AND r.id=member.id;
