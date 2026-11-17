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
        p.nama_pemilik, p.tanggal_pengesahan_sumber, p.tanggal_daftar, p.status_sumber,
        count(*) OVER (PARTITION BY btrim(p.nomor_sertifikat_sumber)) AS occurrences
 FROM sparta_permohonan_aktif p
 JOIN laboratorium l ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
 WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
   AND NULLIF(btrim(p.nomor_sertifikat_sumber),'') IS NOT NULL AND p.tanggal_pengesahan_sumber IS NOT NULL
)
SELECT c.id::text,c.certificate,COALESCE(c.nomor_pesanan,''),
       COALESCE(f.kode_relasi_pelanggan,''),COALESCE(c.nama_pemilik,''),c.tanggal_pengesahan_sumber::text,
       COALESCE(c.tanggal_daftar::text,''),COALESCE(c.status_sumber,''),c.occurrences
FROM candidates c
LEFT JOIN fakta_sertifikat f ON f.permohonan_id=c.id AND f.nomor_sertifikat=c.certificate
 AND f.bidang_pengukuran='massa' AND (f.kode_direktorat IS NULL OR f.kode_direktorat='SNSU_MRB')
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
func (api *spartaAPI) serviceCertificateRecords(w http.ResponseWriter, r *http.Request) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Sertifikat Massa berada di luar cakupan TK"})
		return
	}
	if api.reportField(r) != "massa" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pilih Lab Massa untuk sertifikat layanan"})
		return
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year != 0 && (year < 2000 || year > 2100) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tahun tidak valid"})
		return
	}
	resolver, err := api.serviceSubscopeResolver(r, "massa")
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Pemetaan sublingkup sertifikat belum dapat dimuat"})
		}
		return
	}
	rows, err := api.db.Query(r.Context(), serviceCertificateSQL, year)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Sertifikat layanan belum dapat dimuat"})
		return
	}
	defer rows.Close()
	records := []serviceCertificateRecord{}
	for rows.Next() {
		record := serviceCertificateRecord{certificateRecord: certificateRecord{Field: "massa", Directorate: "SNSU_MRB"}}
		var occurrences int
		if err := rows.Scan(&record.RequestID, &record.Certificate, &record.Order, &record.Relation, &record.Owner,
			&record.Authorized, &record.Registered, &record.Status, &occurrences); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Sertifikat layanan belum dapat dimuat"})
			return
		}
		if !resolver.Match("REQUEST", record.RequestID) {
			continue
		}
		if occurrences > 1 {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Nomor sertifikat berulang perlu diperiksa"})
			return
		}
		records = append(records, record)
	}
	if rows.Err() != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Sertifikat layanan belum dapat dimuat"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": len(records), "records": records})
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
