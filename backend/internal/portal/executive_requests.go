package portal

import (
	"context"
	"errors"
)

// The overview needs counts and the last observed workflow date. Keep personal
// details and source bindings on the detail and workbook paths.
type executiveRequests struct {
	Year        int
	Directorate string
	Kind        string
	Total       int
	Queue       int
}

const executiveRequestSQL = `SELECT COALESCE(EXTRACT(year FROM p.tanggal_daftar)::int,p.tahun_sumber,0),
	COALESCE(l.kode_direktorat::text,''), p.jenis_layanan,
	count(*), count(*) FILTER (WHERE p.status_analitik='diproses'),
	COALESCE(GREATEST(max(p.tanggal_daftar),max(p.tanggal_selesai_pengukuran),
		max(p.tanggal_selesai_laporan),max(p.tanggal_verifikasi))::text,'')
	FROM sparta_permohonan_aktif p
	LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
	LEFT JOIN laboratorium l ON l.id=COALESCE(p.laboratorium_id,k.laboratorium_id)
	WHERE NOT p.dihapus_di_sumber AND ($1='' OR l.kode_direktorat::text=$1)
	GROUP BY 1,2,3`

func (api *spartaAPI) fetchExecutiveRequests(ctx context.Context) ([]executiveRequests, string, error) {
	rows, err := api.db.Query(ctx, executiveRequestSQL, directorateScope(ctx))
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var groups []executiveRequests
	var reference string
	for rows.Next() {
		var g executiveRequests
		var latest string
		if err := rows.Scan(&g.Year, &g.Directorate, &g.Kind, &g.Total, &g.Queue, &latest); err != nil {
			return nil, "", err
		}
		groups = append(groups, g)
		if latest > reference {
			reference = latest
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if reference == "" {
		return nil, "", errors.New("tanggal acuan permohonan belum tersedia")
	}
	return groups, reference, nil
}

// Workbooks already have the individual requests. Use the same aggregation
// contract without another database query.
func executiveGroups(requests []explorationRequest) []executiveRequests {
	type key struct {
		year              int
		directorate, kind string
	}
	index := map[key]int{}
	var groups []executiveRequests
	for _, p := range requests {
		k := key{p.Year, p.Directorate, p.Kind}
		i, ok := index[k]
		if !ok {
			i = len(groups)
			index[k] = i
			groups = append(groups, executiveRequests{Year: p.Year, Directorate: p.Directorate, Kind: p.Kind})
		}
		groups[i].Total++
		if p.AnalyticalStatus == "diproses" {
			groups[i].Queue++
		}
	}
	return groups
}
