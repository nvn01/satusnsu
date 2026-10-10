package portal

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func (api *spartaAPI) surveyFeedbackTable(r *http.Request, year int, field, metric, form string) (*tableData, int, error) {
	selectedYear := ""
	if year != 0 {
		selectedYear = strconv.Itoa(year)
	}
	// Establish source identity and the unique registration/order pair globally
	// before applying directorate/year scope. Only matched rows cross the wire;
	// feedback does not need thousands of unrelated requests or contact columns.
	rows, err := api.db.Query(r.Context(), `
		WITH latest AS (
		 SELECT c.batch_impor_id FROM cakupan_impor c JOIN batch_impor b ON b.id=c.batch_impor_id
		 WHERE c.tabel_sumber='tb_umpanbalik' AND b.sistem_sumber='SPARTA' AND b.status='APPLIED'
		 ORDER BY b.diterapkan_pada DESC NULLS LAST,b.id DESC LIMIT 1
		), raw AS (
		 SELECT r.id,r.nomor_baris_sumber,r.data_mentah d,
		        count(*) OVER (PARTITION BY r.data_mentah->>'id_umpanbalik') id_count
		 FROM baris_impor r JOIN latest b ON b.batch_impor_id=r.batch_impor_id
		 WHERE r.lembar_sumber='tb_umpanbalik'
		), parsed AS MATERIALIZED (
		 SELECT raw.*,regexp_match(d->>'attr_noorder','^\s*([0-9]+)\s+([EI]-[0-9]{2}-[0-9]{2}-[0-9]+)\s*$') ref
		 FROM raw WHERE raw.id_count=1 AND btrim(COALESCE(d->>'id_umpanbalik',''))<>''
		 AND ($2='' OR d->>'attr_tahun'=$2)
		 AND lower(btrim(COALESCE(d->>'attr_kritiksaran',''))) NOT IN ('','null','-','n/a','na')
		), pairs AS MATERIALIZED (
		 SELECT btrim(p.nomor_registrasi) registration,btrim(p.nomor_pesanan) order_number,
		        p.bidang_sumber field,l.kode_direktorat::text directorate,
		        count(*) OVER (PARTITION BY btrim(p.nomor_registrasi),btrim(p.nomor_pesanan)) pair_count
		 FROM permohonan_layanan p LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		 WHERE p.sumber='SPARTA' AND p.tabel_sumber='tb_pendaftarankalibrasi' AND NOT p.dihapus_di_sumber
		)
		SELECT parsed.id::text,d->>'id_umpanbalik',COALESCE(d->>'attr_tanggal_ikm',''),COALESCE(d->>'attr_tahun',''),
		       COALESCE(d->>'attr_kritiksaran',''),p.registration,p.order_number,COALESCE(p.field,''),p.directorate,
		       (SELECT jsonb_object_agg(k.key,k.value) FROM jsonb_each(d) k WHERE k.key ~ '^p([1-9]|1[0-9])$')
		FROM parsed JOIN pairs p ON p.registration=parsed.ref[1] AND p.order_number=parsed.ref[2]
		WHERE p.pair_count=1 AND p.directorate IS NOT NULL AND ($1='' OR p.directorate=$1)
		ORDER BY parsed.nomor_baris_sumber,parsed.id`, directorateScope(r.Context()), selectedYear)
	if err != nil {
		return nil, 503, errors.New("Masukan survei belum dapat dimuat")
	}
	defer rows.Close()
	items := []surveyResponse{}
	for rows.Next() {
		var item surveyResponse
		var answers []byte
		if err = rows.Scan(&item.ID, &item.SourceID, &item.Date, &item.Year, &item.Comment, &item.Registration, &item.Order, &item.Field, &item.Directorate, &answers); err != nil {
			return nil, 503, errors.New("Masukan survei belum dapat dibaca")
		}
		item.Field, item.Date = sourceField(item.Field), tableDay(item.Date)
		values := map[string]*string{}
		if err = json.Unmarshal(answers, &values); err != nil {
			return nil, 503, errors.New("Format masukan survei belum dapat dibaca")
		}
		for i := range item.Answers {
			if value := values["p"+strconv.Itoa(i+1)]; value != nil {
				item.Answers[i] = strings.TrimSpace(*value)
			}
		}
		if (field == "" || item.Field == field) && (form == "" || surveyForm(item) == form) {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Masukan survei belum dapat dibaca")
	}
	return buildSurveyFeedbackTable(items, metric, explorationScopeName(r.Context(), field)), 200, nil
}
