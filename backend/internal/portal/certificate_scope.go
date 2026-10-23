package portal

import (
	"context"
	"fmt"
	"time"
)

// Keep the published directorate authoritative. Missing classification can be
// resolved only through the certificate's exact request FK, an active SPARTA
// request and a matching measurement field. Order strings never establish
// scope, and this expression does not update the original fact or source row.
func certificateDirectorateSQL(alias string) string {
	return fmt.Sprintf(`COALESCE(%[1]s.kode_direktorat::text,
        (SELECT l.kode_direktorat::text
         FROM sparta_permohonan_aktif p JOIN laboratorium l ON l.id=p.laboratorium_id
         WHERE p.id=%[1]s.permohonan_id AND p.sumber='SPARTA'
           AND NOT p.dihapus_di_sumber
           AND NULLIF(lower(btrim(p.bidang_sumber)),'')=NULLIF(lower(btrim(%[1]s.bidang_pengukuran)),'')))`, alias)
}

func certificateScopeSQL(alias string, parameter int) string {
	return fmt.Sprintf("($%[1]d::text='' OR %[2]s=$%[1]d::text)", parameter, certificateDirectorateSQL(alias))
}

func reportCertificateDirectorate(item reportCertificate) string {
	if original := textValue(item.Fact["kode_direktorat"]); original != "" {
		return original
	}
	return item.Directorate
}

// Source coverage belongs to the authorized snapshot, not the most recent event
// in a filtered chart. Cache it only within this request, like its forming rows.
func (api *spartaAPI) certificateSourceCutoff(ctx context.Context) (string, error) {
	return cachedReportSource(ctx, "certificate-cutoff", func() (string, error) {
		var cutoff *time.Time
		err := api.db.QueryRow(ctx, `SELECT max(f.tanggal_data_sumber)
			FROM fakta_sertifikat f
			WHERE f.tanggal_pengesahan >= DATE '2026-01-01' AND f.tanggal_pengesahan < DATE '2027-01-01'
			AND `+certificateScopeSQL("f", 1), directorateScope(ctx)).Scan(&cutoff)
		if err != nil || cutoff == nil {
			return "", err
		}
		return cutoff.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02"), nil
	})
}
