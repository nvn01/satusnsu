package sistu

import "context"

// Aggregate-only projection: source paths, personal names, IDs and evidence
// snapshots never enter a director response.
func capabilitySummary(ctx context.Context, db querier, ids []string, year []int, allowed ...[]string) (map[string]any, error) {
	filtered, recordIDs := canonicalArgs(allowed...)
	groups, err := loadRows[map[string]any](ctx, db, `WITH latest AS(SELECT DISTINCT ON(r.id) r.jenis,v.* FROM rekaman_kapabilitas r JOIN versi_kapabilitas v ON v.rekaman_id=r.id WHERE r.laboratorium_id=ANY($1::uuid[]) AND (NOT $3::boolean OR r.id=ANY($4::uuid[])) ORDER BY r.id,v.urutan DESC)
 SELECT jsonb_build_object('kind',jenis,'field',f.field,'state',status_rekaman,'methodSource',COALESCE(jenis_sumber_metode,''),'count',count(*)) FROM latest CROSS JOIN LATERAL unnest(CASE WHEN cardinality(lingkup)=0 THEN ARRAY['Lingkup belum tercantum']::text[] ELSE lingkup END) f(field) WHERE status_rekaman<>'ARCHIVED' AND (jenis='METHOD' OR cardinality($2::int[])=0 OR COALESCE(tahun,extract(year FROM tanggal)::int)=ANY($2::int[])) GROUP BY jenis,f.field,status_rekaman,jenis_sumber_metode ORDER BY jenis,f.field,status_rekaman,jenis_sumber_metode`, ids, year, filtered, recordIDs)
	if err != nil {
		return nil, err
	}
	results, err := loadRows[map[string]any](ctx, db, `WITH latest AS(SELECT DISTINCT ON(r.id) v.* FROM rekaman_kapabilitas r JOIN versi_kapabilitas v ON v.rekaman_id=r.id WHERE r.laboratorium_id=ANY($1::uuid[]) AND (NOT $3::boolean OR r.id=ANY($4::uuid[])) AND r.jenis='ASSURANCE' ORDER BY r.id,v.urutan DESC)
 SELECT jsonb_build_object('kind',jenis_hasil,'outcome',penilaian,'state',status_rekaman,'count',count(*)) FROM latest WHERE status_rekaman<>'ARCHIVED' AND (cardinality($2::int[])=0 OR COALESCE(tahun,extract(year FROM tanggal)::int)=ANY($2::int[])) GROUP BY jenis_hasil,penilaian,status_rekaman ORDER BY jenis_hasil,penilaian,status_rekaman`, ids, year, filtered, recordIDs)
	if err != nil {
		return nil, err
	}
	scopes, err := loadRows[map[string]any](ctx, db, `WITH latest AS(SELECT DISTINCT ON(r.id) v.* FROM rekaman_kapabilitas r JOIN versi_kapabilitas v ON v.rekaman_id=r.id WHERE r.laboratorium_id=ANY($1::uuid[]) AND (NOT $3::boolean OR r.id=ANY($4::uuid[])) AND r.jenis='SCOPE' ORDER BY r.id,v.urutan DESC)
 SELECT jsonb_build_object('stage',tahap,'state',status_rekaman,'count',count(*)) FROM latest WHERE status_rekaman<>'ARCHIVED' AND (cardinality($2::int[])=0 OR COALESCE(tahun,extract(year FROM tanggal)::int)=ANY($2::int[])) GROUP BY tahap,status_rekaman ORDER BY tahap,status_rekaman`, ids, year, filtered, recordIDs)
	if err != nil {
		return nil, err
	}
	cmc, err := loadRows[map[string]any](ctx, db, `SELECT jsonb_build_object('status',COALESCE(e.kode_status,'UNKNOWN'),'verified',e.diverifikasi_pada IS NOT NULL,'count',count(*)) FROM kemampuan_cmc c LEFT JOIN LATERAL(SELECT * FROM riwayat_status_cmc WHERE kemampuan_cmc_id=c.id AND menjadi_status_terakhir ORDER BY revisi DESC LIMIT 1) e ON true WHERE c.laboratorium_id=ANY($1::uuid[]) AND (NOT $3::boolean OR c.id=ANY($4::uuid[])) AND length(trim(c.judul))>0 AND (cardinality($2::int[])=0 OR c.tahun_pengajuan=ANY($2::int[])) GROUP BY COALESCE(e.kode_status,'UNKNOWN'),e.diverifikasi_pada IS NOT NULL ORDER BY COALESCE(e.kode_status,'UNKNOWN')`, ids, year, filtered, recordIDs)
	if err != nil {
		return nil, err
	}
	return map[string]any{"groups": groups, "results": results, "scopes": scopes, "cmc": cmc}, nil
}
