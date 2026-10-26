package sistu

import "context"

// SQL-only aggregates: no names, source text, customer data or source URLs enter
// the director projection. Year is the recorded source date/year, not upload.
func workSummary(ctx context.Context, db querier, ids []string, year []int, allowed ...[]string) (map[string]any, error) {
	filtered, recordIDs := canonicalArgs(allowed...)
	const base = ` FROM pekerjaan_sistu w JOIN LATERAL(SELECT * FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id ORDER BY urutan DESC LIMIT 1) v ON true WHERE w.laboratorium_id=ANY($1::uuid[]) AND (NOT $3::boolean OR w.id=ANY($4::uuid[])) AND v.rekaman->>'state'<>'ARCHIVED' AND (cardinality($2::int[])=0 OR COALESCE(NULLIF(v.rekaman->>'year','0')::int,NULLIF(left(v.rekaman->>'date',4),'')::int)=ANY($2::int[]))`
	phases, err := loadRows[map[string]any](ctx, db, `SELECT jsonb_build_object('kind',w.jenis,'phase',v.rekaman->>'phase','state',v.rekaman->>'state','count',count(*))`+base+` GROUP BY w.jenis,v.rekaman->>'phase',v.rekaman->>'state' ORDER BY w.jenis,v.rekaman->>'phase'`, ids, year, filtered, recordIDs)
	if err != nil {
		return nil, err
	}
	coverage, err := loadRows[map[string]any](ctx, db, `SELECT jsonb_build_object('coverage',coverage,'count',count(*)) FROM (SELECT CASE WHEN NOT EXISTS(SELECT 1 FROM peralatan_pekerjaan_sistu e WHERE e.versi_id=v.id) THEN 'NO_ITEMS' WHEN NOT EXISTS(SELECT 1 FROM peralatan_pekerjaan_sistu e WHERE e.versi_id=v.id AND (trim(e.kondisi_kembali)='' OR trim(e.pemeriksa_kembali)='')) THEN 'RECORDED' WHEN EXISTS(SELECT 1 FROM peralatan_pekerjaan_sistu e WHERE e.versi_id=v.id AND (trim(e.kondisi_kembali)<>'' OR trim(e.pemeriksa_kembali)<>'')) THEN 'PARTIAL' ELSE 'UNKNOWN' END coverage`+base+` AND w.jenis='INSITU') x GROUP BY coverage ORDER BY coverage`, ids, year, filtered, recordIDs)
	if err != nil {
		return nil, err
	}
	return map[string]any{"phases": phases, "returnCoverage": coverage}, nil
}
