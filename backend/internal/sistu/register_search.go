package sistu

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Read only the search fields before paging. Match the same latest-per-function
// schedule and latest document version as the detail and export projections.
const searchAssets = `SELECT a.id::text,a.status_rekaman::text,a.lingkup_penggunaan,
 a.nama,a.kode_alat,COALESCE(a.nomor_seri,''),COALESCE(a.pabrikan,''),COALESCE(a.model,''),COALESCE(a.lokasi,''),
 CASE WHEN $3 THEN (
  SELECT json_agg(json_build_object('dueAt',c.jatuh_tempo_berikutnya,'dueYear',c.tahun_jatuh_tempo))
  FROM (SELECT DISTINCT ON (COALESCE(fungsi_pengukuran,'')) jatuh_tempo_berikutnya,tahun_jatuh_tempo
   FROM kalibrasi_alat WHERE alat_laboratorium_id=a.id
   ORDER BY COALESCE(fungsi_pengukuran,''),dibuat_pada DESC,id DESC) c)
 END
 FROM alat_laboratorium a
 WHERE a.laboratorium_id=ANY($1::uuid[]) AND ($2::uuid[] IS NULL OR a.id=ANY($2))` + assetOrder

const searchDocuments = `SELECT d.id::text,d.status_rekaman::text,d.lingkup_penggunaan,d.jenis::text,
 d.judul,COALESCE(d.kode_dokumen,''),COALESCE(d.catatan,''),COALESCE(v.nama_berkas,''),COALESCE(v.referensi_sumber,'')
 FROM dokumen_laboratorium d
 LEFT JOIN LATERAL (
  SELECT version.nama_berkas,version.referensi_sumber FROM versi_dokumen_laboratorium version
  WHERE $3 AND version.dokumen_id=d.id ORDER BY version.urutan DESC LIMIT 1
 ) v ON true
 WHERE d.laboratorium_id=ANY($1::uuid[]) AND ($2::uuid[] IS NULL OR d.id=ANY($2))` + documentOrder

// Store matching identities only, retaining the catalog order within the two
// priority groups. Exact serial and code matches must precede page slicing.
type registerMatches struct {
	exact, others []string
}

func (m *registerMatches) addAsset(f registerFilter, v Asset) {
	if !f.matchesAsset(v) {
		return
	}
	q := f.q
	if q != "" && (strings.EqualFold(v.AssetCode, q) || strings.EqualFold(v.Serial, q) ||
		v.Serial != "" && (strings.EqualFold("SN"+v.Serial, q) || strings.EqualFold("SN "+v.Serial, q))) {
		m.exact = append(m.exact, v.ID)
	} else {
		m.others = append(m.others, v.ID)
	}
}

func (m registerMatches) page(requested int) ([]string, int, int) {
	total := len(m.exact) + len(m.others)
	page := min(requested, max(1, (total+19)/20))
	start := (page - 1) * 20
	end := min(start+20, total)
	n := len(m.exact)
	ids := make([]string, 0, end-start)
	ids = append(ids, m.exact[min(n, start):min(n, end)]...)
	ids = append(ids, m.others[max(0, start-n):max(0, end-n)]...)
	return ids, page, total
}

func (f registerFilter) searchIDs(r *http.Request, db querier, catalog string, labs, assets, documents []string) (registerMatches, error) {
	query, scope, extra := searchAssets, assets, f.due != ""
	if catalog == "documents" {
		query, scope, extra = searchDocuments, documents, f.q != ""
	}
	var matches registerMatches
	rows, err := db.Query(r.Context(), query, labs, scope, extra)
	if err != nil {
		return matches, err
	}
	defer rows.Close()
	for rows.Next() {
		if catalog == "documents" {
			v := Document{Latest: &Version{}}
			if err := rows.Scan(&v.ID, &v.State, &v.Fields, &v.Kind, &v.Title, &v.Code, &v.Notes, &v.Latest.FileName, &v.Latest.Source); err != nil {
				return matches, err
			}
			if f.matchesDocument(v) {
				matches.others = append(matches.others, v.ID)
			}
			continue
		}
		var v Asset
		var dates []byte
		if err := rows.Scan(&v.ID, &v.State, &v.Fields, &v.Name, &v.AssetCode, &v.Serial, &v.Manufacturer, &v.Model, &v.Location, &dates); err != nil {
			return matches, err
		}
		if len(dates) > 0 {
			if err := json.Unmarshal(dates, &v.Schedules); err != nil {
				return matches, err
			}
		}
		matches.addAsset(f, v)
	}
	return matches, rows.Err()
}

func (p registerPage) search(r *http.Request, db querier, catalog string, requested int, labs, assets, documents []string) (registerPage, error) {
	f, err := parseRegisterFilter(r, catalog)
	if err != nil {
		return p, err
	}
	matches, err := f.searchIDs(r, db, catalog, labs, assets, documents)
	if err != nil {
		return p, err
	}
	var ids []string
	ids, p.Page, p.Total = matches.page(requested)
	if err := db.QueryRow(r.Context(), "SELECT "+registerFields, labs, assets, documents).Scan(&p.RelatedFields); err != nil {
		return p, err
	}
	if len(ids) == 0 {
		return p, nil
	}
	if catalog == "assets" {
		const details = `SELECT item FROM (` + scopedAssets + `) selected(item)
			ORDER BY array_position($2::uuid[], (item->>'id')::uuid)`
		p.Assets, err = loadRows[Asset](r.Context(), db, details, labs, ids)
	} else {
		p.Documents, err = loadRows[Document](r.Context(), db, scopedDocuments, labs, ids)
	}
	return p, err
}
