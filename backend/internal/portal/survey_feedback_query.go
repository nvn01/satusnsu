package portal

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (api *spartaAPI) surveyFeedbackTable(r *http.Request, year int, field, metric, form string) (*tableData, int, error) {
	items, err := loadSurveyFeedback(r.Context(), api.db, directorateScope(r.Context()), year, field, form)
	if err != nil {
		return nil, 503, err
	}
	return buildSurveyFeedbackTable(items, metric, explorationScopeName(r.Context(), field)), 200, nil
}

type feedbackDB interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func loadSurveyFeedback(ctx context.Context, db feedbackDB, scope string, year int, field, form string) ([]surveyResponse, error) {
	selectedYear := ""
	if year != 0 {
		selectedYear = strconv.Itoa(year)
	}
	// Establish source identity and the unique registration/order pair globally
	// before applying directorate/year scope. Only matched rows cross the wire;
	// feedback does not need thousands of unrelated requests or contact columns.
	rows, err := db.Query(ctx, `
		WITH raw AS (
		 SELECT r.id,r.nomor_baris_sumber,r.data_mentah d,
		        count(*) OVER (PARTITION BY r.data_mentah->>'id_umpanbalik') id_count
		 FROM baris_impor r
		 WHERE r.batch_impor_id=(SELECT admin_sparta_active_batch()) AND r.lembar_sumber='tb_umpanbalik'
		), parsed AS MATERIALIZED (
		 SELECT raw.*,regexp_match(d->>'attr_noorder','^\s*([0-9]+)\s+([EI]-[0-9]{2}-[0-9]{2}-[0-9]+)\s*$') ref
		 FROM raw WHERE raw.id_count=1 AND btrim(COALESCE(d->>'id_umpanbalik',''))<>''
		 AND ($2='' OR d->>'attr_tahun'=$2)
		 AND lower(btrim(COALESCE(d->>'attr_kritiksaran',''))) NOT IN ('','null','-','n/a','na')
		), pairs AS (
		 SELECT btrim(p.nomor_registrasi) registration,btrim(p.nomor_pesanan) order_number,
		        p.bidang_sumber field,l.kode_direktorat::text directorate,l.id::text lab_id,
		        count(*) OVER (PARTITION BY btrim(p.nomor_registrasi),btrim(p.nomor_pesanan)) pair_count
		 FROM sparta_permohonan_aktif p
		 -- Limit the window to referenced pairs without suppressing any of
		 -- their global duplicates, including those in another directorate.
		 JOIN (SELECT DISTINCT ref[1] registration,ref[2] order_number FROM parsed) keys
		   ON keys.registration=btrim(p.nomor_registrasi) AND keys.order_number=btrim(p.nomor_pesanan)
		 LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		 WHERE p.sumber='SPARTA' AND p.tabel_sumber='tb_pendaftarankalibrasi' AND NOT p.dihapus_di_sumber
		)
		SELECT parsed.id::text,d->>'id_umpanbalik',COALESCE(d->>'attr_tanggal_ikm',''),COALESCE(d->>'attr_tahun',''),
		       COALESCE(d->>'attr_kritiksaran',''),p.registration,p.order_number,COALESCE(p.field,''),p.directorate,p.lab_id,
		       (SELECT jsonb_object_agg(k.key,k.value) FROM jsonb_each(d) k WHERE k.key ~ '^p([1-9]|1[0-9])$')
		FROM parsed JOIN pairs p ON p.registration=parsed.ref[1] AND p.order_number=parsed.ref[2]
		WHERE p.pair_count=1 AND p.directorate IS NOT NULL AND ($1='' OR p.directorate=$1)
		ORDER BY parsed.nomor_baris_sumber,parsed.id`, scope, selectedYear)
	if err != nil {
		return nil, errors.New("Masukan survei belum dapat dimuat")
	}
	defer rows.Close()
	items := []surveyResponse{}
	for rows.Next() {
		var item surveyResponse
		var answers []byte
		if err = rows.Scan(&item.ID, &item.SourceID, &item.Date, &item.Year, &item.Comment, &item.Registration, &item.Order, &item.Field, &item.Directorate, &item.LabID, &answers); err != nil {
			return nil, errors.New("Masukan survei belum dapat dibaca")
		}
		item.Field, item.Date = sourceField(item.Field), tableDay(item.Date)
		values := map[string]*string{}
		if err = json.Unmarshal(answers, &values); err != nil {
			return nil, errors.New("Format masukan survei belum dapat dibaca")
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
		return nil, errors.New("Masukan survei belum dapat dibaca")
	}
	return items, nil
}
