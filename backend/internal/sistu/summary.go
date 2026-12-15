package sistu

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

func (api *API) workspaces(w http.ResponseWriter, r *http.Request) {
	a, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"laboratories": a.labs})
}
func (api *API) summary(w http.ResponseWriter, r *http.Request) {
	a, ids, billingLabIDs, err := api.aggregateScope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	year, err := reportingperiod.Parse(r.URL.Query().Get("year"))
	if err != nil {
		respondError(w, fail(400, "Tahun tidak valid"))
		return
	}
	// Filter controls need the same authorized choices as the dashboard,
	// without evaluating record histories, invoices, charts or month series.
	switch r.URL.Query().Get("projection") {
	case "options":
		options, err := subscope.Options(r.Context(), api.db, ids)
		if err == nil {
			err = subscope.ValidateSelection(options, subscope.Selection{
				Subscope:    r.URL.Query().Get("subscope"),
				Measurement: r.URL.Query().Get("measurement"),
			})
		}
		if err != nil {
			respondError(w, subscopeError(err))
			return
		}
		respond(w, 200, map[string]any{"laboratories": a.labs, "subscopes": map[string]any{"options": options}})
		return
	case "":
	default:
		respondError(w, fail(400, "Pilihan ringkasan tidak valid"))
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
	selected := r.URL.Query().Get("subscope") != "" || r.URL.Query().Get("measurement") != ""
	allowed := resolver.IDs()
	var restriction [][]string
	if selected {
		restriction = [][]string{allowed}
	}
	// Deliberately project aggregates in SQL. Names, document URLs, individual
	// assessments, source notes and observation rows never enter this response.
	labs, err := loadRows[map[string]any](r.Context(), tx, `SELECT jsonb_build_object('id',l.id,'name',l.nama,'code',l.kode,
 'equipment',(SELECT count(*) FROM alat_laboratorium WHERE laboratorium_id=l.id AND status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'equipmentDrafts',(SELECT count(*) FROM alat_laboratorium WHERE laboratorium_id=l.id AND status_rekaman='DRAFT' AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'unknownCondition',(SELECT count(*) FROM alat_laboratorium WHERE laboratorium_id=l.id AND status_rekaman<>'ARCHIVED' AND status IS NULL AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'personnel',(SELECT count(*) FROM personel_laboratorium WHERE laboratorium_id=l.id AND status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'personnelDrafts',(SELECT count(*) FROM personel_laboratorium WHERE laboratorium_id=l.id AND status_rekaman='DRAFT' AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'personnelRecorded',(SELECT count(*) FROM personel_laboratorium WHERE laboratorium_id=l.id AND status_rekaman='RECORDED' AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'withEvaluation',(SELECT count(DISTINCT p.id) FROM personel_laboratorium p JOIN kompetensi_personel k ON k.personel_id=p.id WHERE p.laboratorium_id=l.id AND p.status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR p.id=ANY($4::uuid[])) AND k.jenis='EVALUATION' AND (cardinality($2::int[])=0 OR COALESCE(k.tahun,extract(year FROM k.tanggal)::int)=ANY($2::int[]))),
 'withTraining',(SELECT count(DISTINCT p.id) FROM personel_laboratorium p JOIN kompetensi_personel k ON k.personel_id=p.id WHERE p.laboratorium_id=l.id AND p.status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR p.id=ANY($4::uuid[])) AND k.jenis='TRAINING' AND (cardinality($2::int[])=0 OR COALESCE(k.tahun,extract(year FROM k.tanggal)::int)=ANY($2::int[]))),
 'documents',(SELECT count(*) FROM dokumen_laboratorium WHERE laboratorium_id=l.id AND status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR id=ANY($4::uuid[]))),
 'series',(SELECT count(*) FROM seri_lingkungan WHERE laboratorium_id=l.id AND status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR id=ANY($4::uuid[])) AND (cardinality($2::int[])=0 OR tahun=ANY($2::int[]))),
 'updatedAt',(SELECT max(t) FROM (SELECT max(diperbarui_pada) t FROM personel_laboratorium WHERE laboratorium_id=l.id AND (NOT $3::boolean OR id=ANY($4::uuid[])) UNION ALL SELECT max(diperbarui_pada) FROM alat_laboratorium WHERE laboratorium_id=l.id AND (NOT $3::boolean OR id=ANY($4::uuid[])) UNION ALL SELECT max(diperbarui_pada) FROM seri_lingkungan WHERE laboratorium_id=l.id AND (NOT $3::boolean OR id=ANY($4::uuid[]))) v)
 ) FROM laboratorium l WHERE l.id=ANY($1::uuid[]) ORDER BY l.nama`, ids, year, selected, allowed)
	if err != nil {
		respondError(w, err)
		return
	}
	environment, err := loadRows[map[string]any](r.Context(), tx, `SELECT jsonb_build_object('laboratoryId',s.laboratorium_id,'room',s.ruang,'parameter',s.parameter,'unit',s.satuan,'year',s.tahun,'month',COALESCE(s.bulan,0),'state',s.status_rekaman,'count',v.n,'valid',v.valid,'outside',v.outside,'minimum',v.minimum,'maximum',v.maximum,'mean',v.mean,'lower',s.batas_bawah,'upper',s.batas_atas,'hasBounds',s.batas_bawah IS NOT NULL OR s.batas_atas IS NOT NULL)
 FROM seri_lingkungan s CROSS JOIN LATERAL(SELECT count(*) n,count(nilai) valid,count(*) FILTER(WHERE nilai<s.batas_bawah OR nilai>s.batas_atas) outside,min(nilai) minimum,max(nilai) maximum,avg(nilai) mean FROM pengamatan_lingkungan WHERE seri_id=s.id) v
 WHERE s.laboratorium_id=ANY($1::uuid[]) AND s.status_rekaman<>'ARCHIVED' AND (NOT $3::boolean OR s.id=ANY($4::uuid[])) AND (cardinality($2::int[])=0 OR s.tahun=ANY($2::int[])) ORDER BY s.ruang,s.parameter,s.satuan,s.tahun,s.bulan`, ids, year, selected, allowed)
	if err != nil {
		respondError(w, err)
		return
	}
	schedule, err := loadRows[map[string]any](r.Context(), tx, `SELECT jsonb_build_object('year',COALESCE(extract(year FROM c.jatuh_tempo_berikutnya)::int,c.tahun_jatuh_tempo),'count',count(*),'exact',count(c.jatuh_tempo_berikutnya),'yearOnly',count(c.tahun_jatuh_tempo)) FROM alat_laboratorium a CROSS JOIN LATERAL(SELECT DISTINCT ON(COALESCE(fungsi_pengukuran,'')) * FROM kalibrasi_alat WHERE alat_laboratorium_id=a.id ORDER BY COALESCE(fungsi_pengukuran,''),dibuat_pada DESC,id DESC) c WHERE a.laboratorium_id=ANY($1::uuid[]) AND a.status_rekaman<>'ARCHIVED' AND (NOT $2::boolean OR a.id=ANY($3::uuid[])) AND (c.jatuh_tempo_berikutnya IS NOT NULL OR c.tahun_jatuh_tempo IS NOT NULL) GROUP BY COALESCE(extract(year FROM c.jatuh_tempo_berikutnya)::int,c.tahun_jatuh_tempo) ORDER BY COALESCE(extract(year FROM c.jatuh_tempo_berikutnya)::int,c.tahun_jatuh_tempo)`, ids, selected, allowed)
	if err != nil {
		respondError(w, err)
		return
	}
	years, err := loadRows[int](r.Context(), tx, `SELECT to_jsonb(y) FROM(SELECT DISTINCT tahun y FROM seri_lingkungan WHERE laboratorium_id=ANY($1::uuid[]) UNION SELECT DISTINCT COALESCE(tahun,extract(year FROM tanggal)::int) FROM kompetensi_personel k JOIN personel_laboratorium p ON p.id=k.personel_id WHERE p.laboratorium_id=ANY($1::uuid[]) UNION SELECT DISTINCT COALESCE(v.tahun,extract(year FROM v.tanggal)::int) FROM rekaman_kapabilitas r JOIN versi_kapabilitas v ON v.rekaman_id=r.id WHERE r.laboratorium_id=ANY($1::uuid[]) AND r.jenis IN ('ASSURANCE','SCOPE') UNION SELECT DISTINCT tahun_pengajuan FROM kemampuan_cmc WHERE laboratorium_id=ANY($1::uuid[])) v WHERE y IS NOT NULL ORDER BY y DESC`, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	capabilities, err := capabilitySummary(r.Context(), tx, ids, year, restriction...)
	if err != nil {
		respondError(w, err)
		return
	}
	works, err := workSummary(r.Context(), tx, ids, year, restriction...)
	if err != nil {
		respondError(w, err)
		return
	}
	workYears, err := loadRows[int](r.Context(), tx, `SELECT to_jsonb(y) FROM (SELECT DISTINCT COALESCE(NULLIF(v.rekaman->>'year','0')::int,NULLIF(left(v.rekaman->>'date',4),'')::int) y FROM pekerjaan_sistu w JOIN versi_pekerjaan_sistu v ON v.pekerjaan_id=w.id WHERE w.laboratorium_id=ANY($1::uuid[])) x WHERE y IS NOT NULL ORDER BY y DESC`, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	for _, y := range workYears {
		found := false
		for _, old := range years {
			found = found || old == y
		}
		if !found {
			years = append(years, y)
		}
	}
	coverage, err := recordCoverage(r.Context(), tx, ids, restriction...)
	if err != nil {
		respondError(w, err)
		return
	}
	subscopes, err := subscope.Load(r.Context(), tx, ids, year, r.URL.Query().Get("subscope"), r.URL.Query().Get("measurement"), billingLabIDs)
	if err != nil {
		respondError(w, subscopeError(err))
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	singleYear := 0
	if len(year) == 1 {
		singleYear = year[0]
	}
	respond(w, 200, map[string]any{"laboratories": a.labs, "labs": labs, "environment": environment, "schedule": schedule, "years": years, "year": singleYear, "selectedYears": year, "capabilities": capabilities, "works": works, "coverage": coverage, "subscopes": subscopes})
}
