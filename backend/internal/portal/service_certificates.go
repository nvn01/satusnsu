package portal

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

const serviceCertificateMetric = "service-certificates"

func isServiceCertificateSource(query url.Values) bool {
	return query.Get("view") == "history" && query.Get("metric") == serviceCertificateMetric
}

// A customer category is carried forward only for the same certificate on the
// same request. One order number may refer to several instrument requests.
const serviceCertificateSQL = `
WITH candidates AS (
 SELECT p.id, btrim(p.nomor_sertifikat_sumber) AS certificate, p.nomor_pesanan,
        p.nama_pemilik, p.tanggal_pengesahan_sumber, p.tanggal_daftar, p.status_sumber, p.relasi_pelanggan_terpadu,
        count(*) OVER (PARTITION BY btrim(p.nomor_sertifikat_sumber)) AS occurrences
 FROM sparta_pelanggan_aktif p
 JOIN laboratorium l ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
 WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
   AND NULLIF(btrim(p.nomor_sertifikat_sumber),'') IS NOT NULL AND p.tanggal_pengesahan_sumber IS NOT NULL
)
SELECT c.id::text,c.certificate,COALESCE(c.nomor_pesanan,''),
       COALESCE(c.relasi_pelanggan_terpadu,''),COALESCE(c.nama_pemilik,''),c.tanggal_pengesahan_sumber::text,
       COALESCE(c.tanggal_daftar::text,''),COALESCE(c.status_sumber,''),c.occurrences
FROM candidates c
WHERE ($1=0 OR (c.tanggal_pengesahan_sumber >= make_date(NULLIF($1,0),1,1)
               AND c.tanggal_pengesahan_sumber < make_date(NULLIF($1,0)+1,1,1)))
ORDER BY c.tanggal_pengesahan_sumber DESC,c.certificate DESC,c.id`

type serviceCertificateRecord struct {
	certificateRecord
	RequestID  string `json:"requestId"`
	Registered string `json:"registered"`
	Status     string `json:"status"`
}

// Internal source for table-view. The route applies portal role and directorate
// scope before invoking it. The shared table pipeline handles charts and exports.
func (api *spartaAPI) readServiceCertificateRecords(r *http.Request, scan *tableScan) (any, int, error) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, http.StatusForbidden, errors.New("Sertifikat Massa berada di luar cakupan TK")
	}
	if api.reportField(r) != "massa" {
		return nil, http.StatusBadRequest, errors.New("Pilih Lab Massa untuk sertifikat layanan")
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year != 0 && (year < 2000 || year > 2100) {
		return nil, http.StatusBadRequest, errors.New("Tahun tidak valid")
	}
	resolver, err := api.serviceSubscopeResolver(r, "massa")
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, http.StatusBadRequest, err
		}
		return nil, http.StatusServiceUnavailable, errors.New("Pemetaan sublingkup sertifikat belum dapat dimuat")
	}
	rows, err := api.db.Query(r.Context(), serviceCertificateSQL, year)
	if err != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Sertifikat layanan belum dapat dimuat")
	}
	defer rows.Close()
	for rows.Next() {
		record := serviceCertificateRecord{certificateRecord: certificateRecord{Field: "massa", Directorate: "SNSU_MRB"}}
		var occurrences int
		if err := rows.Scan(&record.RequestID, &record.Certificate, &record.Order, &record.Relation, &record.Owner,
			&record.Authorized, &record.Registered, &record.Status, &occurrences); err != nil {
			return nil, http.StatusServiceUnavailable, errors.New("Sertifikat layanan belum dapat dimuat")
		}
		if !resolver.Match("REQUEST", record.RequestID) {
			continue
		}
		if occurrences > 1 {
			return nil, http.StatusServiceUnavailable, errors.New("Nomor sertifikat berulang perlu diperiksa")
		}
		fields := record.fields()
		fields["requestId"], fields["registered"], fields["status"] = record.RequestID, record.Registered, record.Status
		scan.add(fields)
	}
	if rows.Err() != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Sertifikat layanan belum dapat dimuat")
	}
	return nil, http.StatusOK, nil
}

// Observed dates describe the selected records. The combined register has no
// common certified cutoff to use when deciding whether an empty quarter is zero.
func serviceCertificateQuarterCoverage(rows []tableRow) map[string]certificateYearCoverage {
	coverage := map[string]certificateYearCoverage{}
	for _, row := range rows {
		if day := tableDay(row.Date); day != "" && day > coverage[day[:4]].ObservedThrough {
			coverage[day[:4]] = certificateYearCoverage{ObservedThrough: day}
		}
	}
	return coverage
}
