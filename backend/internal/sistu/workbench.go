package sistu

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

// One row per current identity. Historical versions and multi-use evidence do
// not multiply this population. Source dates never fall back to upload dates.
const objectsCTE = `WITH objects AS (
 SELECT a.id,a.laboratorium_id lab,'ASSET'::text kind,a.nama title,a.status_rekaman state,a.revisi revision,NULL::uuid version_id,COALESCE(a.referensi_sumber,'') source,NULL::int source_year,''::text source_date,''::text phase,a.diperbarui_pada updated,''::text room,''::text parameter,0 source_month FROM alat_laboratorium a
 UNION ALL SELECT p.id,p.laboratorium_id,'PERSONNEL',p.nama,p.status_rekaman,p.revisi,NULL::uuid,p.referensi_sumber,p.tahun_sumber,'','',p.diperbarui_pada,'','',0 FROM personel_laboratorium p
 UNION ALL SELECT s.id,s.laboratorium_id,'ENVIRONMENT',s.ruang||' · '||s.parameter,s.status_rekaman,s.revisi,NULL::uuid,s.referensi_sumber,s.tahun,'','',s.diperbarui_pada,s.ruang,s.parameter,COALESCE(s.bulan,0) FROM seri_lingkungan s
 UNION ALL SELECT r.id,r.laboratorium_id,r.jenis,v.judul,v.status_rekaman,r.revisi,v.id,v.referensi_sumber,COALESCE(v.tahun,extract(year FROM v.tanggal)::int),COALESCE(v.tanggal::text,''),'',r.diperbarui_pada,'','',0 FROM rekaman_kapabilitas r JOIN LATERAL(SELECT * FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true
 UNION ALL SELECT w.id,w.laboratorium_id,w.jenis,v.rekaman->>'title',v.rekaman->>'state',w.revisi,v.id,v.rekaman->>'source',COALESCE(NULLIF(v.rekaman->>'year','0')::int,NULLIF(left(v.rekaman->>'date',4),'')::int),COALESCE(v.rekaman->>'date',''),v.rekaman->>'phase',w.diperbarui_pada,'','',0 FROM pekerjaan_sistu w JOIN LATERAL(SELECT * FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id ORDER BY urutan DESC LIMIT 1) v ON true
 ) `

type overviewObject struct {
	ID        string `json:"id"`
	Lab       string `json:"laboratoryId"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Revision  int    `json:"revision"`
	Version   string `json:"versionId"`
	Source    string `json:"source"`
	Year      int    `json:"year"`
	Date      string `json:"date"`
	Phase     string `json:"phase"`
	Updated   string `json:"updatedAt"`
	Room      string `json:"room"`
	Parameter string `json:"parameter"`
	Month     int    `json:"month"`
	Reason    string `json:"reason"`
	Href      string `json:"href"`
}

const objectJSON = `jsonb_build_object('id',id,'laboratoryId',lab,'kind',kind,'title',title,'state',state,'revision',revision,'versionId',COALESCE(version_id::text,''),'source',source,'year',COALESCE(source_year,0),'date',source_date,'phase',phase,'updatedAt',updated,'room',room,'parameter',parameter,'month',source_month)`

func objectHref(v overviewObject) string {
	q := url.Values{"lab": {v.Lab}}
	path := ""
	switch v.Kind {
	case "ASSET":
		path = "equipment"
		q.Set("asset", v.ID)
	case "PERSONNEL":
		path = "personnel"
		q.Set("person", v.ID)
	case "ENVIRONMENT":
		path = "environment"
		q.Set("series", v.ID)
		q.Set("year", strconv.Itoa(v.Year))
		q.Set("parameter", v.Parameter)
		q.Set("room", v.Room)
		if v.Month > 0 {
			q.Set("month", strconv.Itoa(v.Month))
		}
	case "DOCUMENT":
		path = "documents"
		q.Set("document", v.ID)
	case "METHOD", "ASSURANCE", "SCOPE":
		path = "capabilities"
		q.Set("record", v.ID)
		q.Set("version", v.Version)
		q.Set("view", map[string]string{"METHOD": "methods", "ASSURANCE": "assurance", "SCOPE": "scopes"}[v.Kind])
	case "INSITU", "IMPROVEMENT", "CORRECTION":
		path = "quality"
		if v.Kind == "INSITU" {
			path = "equipment"
			q.Set("view", "insitu")
		}
		q.Set("work", v.ID)
		q.Set("version", v.Version)
	default:
		return ""
	}
	return "/sistu/" + path + "?" + q.Encode()
}

func (api *API) workbench(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	tx, err := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	resolver, err := subscope.LoadResolver(r.Context(), tx, ids, r.URL.Query().Get("subscope"), r.URL.Query().Get("measurement"))
	if err != nil {
		respondError(w, subscopeError(err))
		return
	}
	filtered := r.URL.Query().Get("subscope") != "" || r.URL.Query().Get("measurement") != ""
	allowed := resolver.IDs()
	const reviewCTE = objectsCTE + `, candidates AS(SELECT *,CASE WHEN phase='WAITING' THEN 'Menunggu verifikasi PIC' WHEN phase='UNCONFIRMED' THEN 'Kegiatan belum dikonfirmasi dari sumber' WHEN kind IN ('IMPROVEMENT','CORRECTION') THEN 'Tindak lanjut belum selesai' ELSE 'Rekaman masih draf; tinjau sumber' END reason,CASE WHEN phase='WAITING' AND kind IN ('IMPROVEMENT','CORRECTION') THEN 0 ELSE 1 END priority FROM objects WHERE lab=ANY($1::uuid[]) AND (NOT $2::boolean OR id=ANY($3::uuid[])) AND state<>'ARCHIVED' AND (state='DRAFT' OR kind IN ('IMPROVEMENT','CORRECTION') AND phase NOT IN ('VERIFIED','CANCELLED') OR kind='INSITU' AND phase='UNCONFIRMED') AND phase NOT IN ('VERIFIED','CANCELLED')), ranked AS(SELECT *,row_number() OVER(PARTITION BY kind ORDER BY priority,updated DESC,id) rn FROM candidates) `
	review, err := loadRows[overviewObject](r.Context(), tx, reviewCTE+`SELECT `+objectJSON+`||jsonb_build_object('reason',reason) FROM ranked ORDER BY priority,rn,CASE kind WHEN 'CORRECTION' THEN 0 WHEN 'IMPROVEMENT' THEN 1 WHEN 'INSITU' THEN 2 WHEN 'ASSET' THEN 3 WHEN 'PERSONNEL' THEN 4 WHEN 'ENVIRONMENT' THEN 5 ELSE 6 END,kind,id LIMIT 30`, ids, filtered, allowed)
	if err != nil {
		respondError(w, err)
		return
	}
	var total int
	err = tx.QueryRow(r.Context(), reviewCTE+`SELECT count(*) FROM candidates`, ids, filtered, allowed).Scan(&total)
	if err != nil {
		respondError(w, err)
		return
	}
	for i := range review {
		review[i].Href = objectHref(review[i])
	}
	var restriction [][]string
	if filtered {
		restriction = [][]string{allowed}
	}
	recent, err := recentChanges(r.Context(), tx, ids, restriction...)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"review": review, "reviewTotal": total, "recent": recent})
}

func recentChanges(ctx context.Context, db querier, ids []string, allowed ...[]string) ([]map[string]any, error) {
	filtered, recordIDs := canonicalArgs(allowed...)
	return loadRows[map[string]any](ctx, db, objectsCTE+`, targets AS(SELECT id,lab,kind,title,version_id,source_year,room,parameter,source_month FROM objects UNION ALL SELECT d.id,d.laboratorium_id,'DOCUMENT',d.judul,d.id,NULL,'','',0 FROM dokumen_laboratorium d) SELECT jsonb_build_object('id',e.id,'kind',e.jenis,'recordedAt',e.dicatat_pada,'actor',COALESCE(u.nama_tampilan,'Aktor sumber'),'objectId',t.id,'laboratoryId',t.lab,'objectKind',t.kind,'title',t.title,'versionId',COALESCE(t.version_id::text,''),'year',COALESCE(t.source_year,0),'room',t.room,'parameter',t.parameter,'month',t.source_month) FROM riwayat_sistu e JOIN targets t ON t.id=COALESCE(e.alat_id,e.dokumen_id,e.personel_id,e.seri_lingkungan_id,e.kapabilitas_id,e.pekerjaan_id) LEFT JOIN pengguna u ON u.id=e.aktor_id WHERE e.laboratorium_id=ANY($1::uuid[]) AND (NOT $2::boolean OR t.id=ANY($3::uuid[])) AND e.jenis<>'SOURCE_IMPORTED' ORDER BY e.dicatat_pada DESC,e.id DESC LIMIT 6`, ids, filtered, recordIDs)
}

func recordCoverage(ctx context.Context, db querier, ids []string, allowed ...[]string) ([]map[string]any, error) {
	filtered, recordIDs := canonicalArgs(allowed...)
	return loadRows[map[string]any](ctx, db, objectsCTE+`SELECT jsonb_build_object('kind',kind,'state',state,'count',count(*)) FROM (SELECT kind,state FROM objects WHERE lab=ANY($1::uuid[]) AND (NOT $2::boolean OR id=ANY($3::uuid[])) UNION ALL SELECT 'DOCUMENT',status_rekaman FROM dokumen_laboratorium WHERE laboratorium_id=ANY($1::uuid[]) AND (NOT $2::boolean OR id=ANY($3::uuid[]))) x WHERE state<>'ARCHIVED' GROUP BY kind,state ORDER BY kind,state`, ids, filtered, recordIDs)
}
