package portal

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

const serviceRevisionMetric = "service-revisions"

func isServiceRevisionSource(query url.Values) bool {
	return query.Get("view") == "validated" && query.Get("metric") == serviceRevisionMetric
}

// Read each canonical event once. Certificate facts describe a different
// reporting snapshot and cannot supply a cutoff or replace request dates.
const serviceRevisionSQL = `
SELECT a.id::text,p.id::text,COALESCE(p.nomor_sertifikat_sumber,''),COALESCE(p.nomor_pesanan,''),
       a.tanggal_kejadian::text,COALESCE(p.tanggal_pengesahan_sumber::text,''),
       COALESCE(a.nama_aktor,''),COALESCE(a.alasan,''),a.tabel_sumber,a.id_sumber,
       COALESCE(r.data_mentah->>'attr_tanggal_pengesahan',''),
       COALESCE(r.data_mentah->>'attr_revisi_ke',''),COALESCE(a.status_sumber,'')
FROM sparta_aktivitas_aktif a
JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
JOIN laboratorium l ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
LEFT JOIN baris_impor r ON r.batch_impor_id=a.batch_impor_id AND r.lembar_sumber=a.tabel_sumber
 AND r.nomor_baris_sumber::text=a.id_sumber
WHERE a.jenis='revisi_sertifikat' AND p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi'
 AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber AND a.tanggal_kejadian IS NOT NULL
 AND ($1=0 OR (a.tanggal_kejadian >= make_date(NULLIF($1,0),1,1)
               AND a.tanggal_kejadian < make_date(NULLIF($1,0)+1,1,1)))
ORDER BY a.tanggal_kejadian DESC,a.tabel_sumber,a.id_sumber,a.id`

type serviceRevisionRecord struct {
	ID                   string `json:"id"`
	RequestID            string `json:"requestId"`
	Certificate          string `json:"certificate"`
	Order                string `json:"order"`
	Field                string `json:"field"`
	EventDate            string `json:"eventDate"`
	Authorized           string `json:"authorized"`
	AuthorizationYear    string `json:"authorizationYear"`
	Actor                string `json:"actor"`
	Reason               string `json:"reason"`
	SourceSheet          string `json:"sourceSheet"`
	SourceRow            string `json:"sourceRow"`
	RevisionAuthorized   string `json:"revisionAuthorized"`
	SourceRevisionNumber string `json:"sourceRevisionNumber"`
	Approval             string `json:"approval"`
}

// The table adapter supplies authorization, charts, filtering and exports for
// this source. Original activity readers retain their existing source scope.
func (api *spartaAPI) readServiceRevisionRecords(r *http.Request, scan *tableScan) (any, int, error) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, http.StatusForbidden, errors.New("Revisi Massa berada di luar cakupan TK")
	}
	if api.reportField(r) != "massa" || r.URL.Query().Get("kind") != "revisi" {
		return nil, http.StatusBadRequest, errors.New("Pilih revisi sertifikat Lab Massa")
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year != 0 && (year < 2000 || year > 2100) {
		return nil, http.StatusBadRequest, errors.New("Tahun tidak valid")
	}
	quarter := 0
	if raw := r.URL.Query().Get("quarter"); raw != "" {
		quarter, err = strconv.Atoi(raw)
		if err != nil || quarter < 0 || quarter > 4 {
			return nil, http.StatusBadRequest, errors.New("Triwulan tidak valid")
		}
	}
	through := r.URL.Query().Get("through")
	if through != "" {
		if _, err := time.Parse("2006-01-02", through); err != nil {
			return nil, http.StatusBadRequest, errors.New("Tanggal akhir tidak valid")
		}
	}
	authorizationYear, valid := activityAuthorizationFilter(r)
	if !valid {
		return nil, http.StatusBadRequest, errors.New("Tahun pengesahan asal tidak valid")
	}
	resolver, err := api.serviceSubscopeResolver(r, "massa")
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, http.StatusBadRequest, err
		}
		return nil, http.StatusServiceUnavailable, errors.New("Pemetaan sublingkup revisi belum dapat dimuat")
	}
	rows, err := api.db.Query(r.Context(), serviceRevisionSQL, year)
	if err != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Riwayat revisi belum dapat dimuat")
	}
	defer rows.Close()
	for rows.Next() {
		record := serviceRevisionRecord{Field: "massa", AuthorizationYear: "unknown"}
		if err := rows.Scan(&record.ID, &record.RequestID, &record.Certificate, &record.Order,
			&record.EventDate, &record.Authorized, &record.Actor, &record.Reason, &record.SourceSheet, &record.SourceRow,
			&record.RevisionAuthorized, &record.SourceRevisionNumber, &record.Approval); err != nil {
			return nil, http.StatusServiceUnavailable, errors.New("Riwayat revisi belum dapat dimuat")
		}
		if record.Authorized != "" {
			record.AuthorizationYear = record.Authorized[:4]
		}
		month, _ := strconv.Atoi(record.EventDate[5:7])
		if !resolver.Match("REQUEST", record.RequestID) || through != "" && record.EventDate > through ||
			quarter != 0 && (month-1)/3+1 != quarter ||
			authorizationYear != "" && authorizationYear != "all" && record.AuthorizationYear != authorizationYear {
			continue
		}
		scan.add(map[string]any{
			"id": record.ID, "requestId": record.RequestID, "certificate": record.Certificate,
			"order": record.Order, "field": record.Field, "eventDate": record.EventDate,
			"authorized": record.Authorized, "authorizationYear": record.AuthorizationYear, "actor": record.Actor,
			"reason": record.Reason, "sourceSheet": record.SourceSheet, "sourceRow": record.SourceRow,
			"revisionAuthorized": record.RevisionAuthorized, "sourceRevisionNumber": record.SourceRevisionNumber, "approval": record.Approval,
		})
	}
	if rows.Err() != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Riwayat revisi belum dapat dimuat")
	}
	return nil, http.StatusOK, nil
}

func configureServiceRevisionChart(data *tableData) {
	if data.Chart.Group != "Triwulan" {
		return
	}
	// The source has recorded events, with no declared coverage cutoff. An empty
	// quarter alone does not establish that no revision occurred in that period.
	for i := range data.Chart.Points {
		data.Chart.Points[i].Missing = data.Chart.Points[i].Value == 0
	}
	for i := range data.Chart.Series {
		series := &data.Chart.Series[i]
		series.Missing = make([]bool, len(series.Values))
		for j, value := range series.Values {
			series.Missing[j] = value == 0
		}
	}
}
