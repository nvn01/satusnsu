package portal

import (
	"net/http"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

type calendarLaboratory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type calendarMember struct {
	Name          string `json:"name"`
	Specification string `json:"specification"`
}

type calendarActualCosts struct {
	Calibration      *int64 `json:"calibration"`
	OutboundShipping *int64 `json:"outboundShipping"`
	ReturnShipping   *int64 `json:"returnShipping"`
}

// Only these fields cross from the operational register into the MRB page.
type calendarSchedule struct {
	ID            string              `json:"id"`
	LaboratoryID  string              `json:"laboratoryId"`
	LabName       string              `json:"labName"`
	Name          string              `json:"name"`
	Specification string              `json:"specification"`
	Provider      string              `json:"provider"`
	State         string              `json:"state"`
	DueAt         string              `json:"dueAt"`
	DueYear       int                 `json:"dueYear"`
	Month         int                 `json:"month"`
	ActualAt      string              `json:"actualAt"`
	CostKind      string              `json:"costKind"`
	CostRupiah    *int64              `json:"costRupiah"`
	Members       []calendarMember    `json:"members"`
	Stage         string              `json:"stage"`
	ActualCosts   calendarActualCosts `json:"actualCosts"`
}

const calendarSchedulesSQL = `
SELECT r.id::text, l.id::text, l.nama, v.data->>'name', COALESCE(v.data->>'specification',''),
  COALESCE(v.data->>'provider',''),
  CASE WHEN v.data->>'state'='REPORTED' AND lower(v.data->'recalibration'->'source'->>'status')='realisasi'
    THEN 'REALIZATION_REPORTED' ELSE v.data->>'state' END,
  COALESCE(v.data->>'dueAt',''), COALESCE((v.data->>'dueYear')::int,0),
  COALESCE((v.data->'recalibration'->>'month')::int,0), COALESCE(v.data->>'at',''),
  v.data->>'costKind', (v.data->>'costRupiah')::bigint,
  COALESCE((
    SELECT jsonb_agg(jsonb_build_object('name', item->>'name', 'specification', COALESCE(item->>'specification','')) ORDER BY member_order)
    FROM jsonb_array_elements(COALESCE(v.data->'recalibration'->'members', '[]'::jsonb)) WITH ORDINALITY AS m(item, member_order)
  ), '[]'::jsonb),
  COALESCE(NULLIF(v.data->'externalCalibration'->>'stage',''), 'UNKNOWN'),
  jsonb_build_object(
    'calibration', v.data->'externalCalibration'->'costs'->'calibration',
    'outboundShipping', v.data->'externalCalibration'->'costs'->'outboundShipping',
    'returnShipping', v.data->'externalCalibration'->'costs'->'returnShipping'
  )
FROM rencana_pemeliharaan_lab r
JOIN laboratorium l ON l.id=r.laboratorium_id
JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=r.revisi
WHERE r.jenis='RECALIBRATION_PLAN' AND l.aktif AND l.kode_direktorat='SNSU_MRB'
  AND jsonb_typeof(v.data->'recalibration')='object' AND v.data->>'state'<>'ARCHIVED'
  AND ($1='' OR l.id::text=$1)
  AND (cardinality($2::int[])=0 OR
    COALESCE(NULLIF(left(v.data->>'dueAt',4),'')::int, (v.data->>'dueYear')::int, 0)=ANY($2::int[]))
ORDER BY l.nama, v.data->>'name', r.id
LIMIT 5001`

func (api *spartaAPI) recalibrationCalendar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, _ := r.Context().Value(portalUserKey{}).(signedInUser)
	if user.Profile != "mrb" || directorateScope(r.Context()) != "SNSU_MRB" {
		writeJSON(w, 403, map[string]string{"error": "Kalender tersedia untuk Direktur MRB"})
		return
	}
	years, err := reportingperiod.Parse(r.URL.Query().Get("year"))
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "Pilihan tahun jadwal tidak valid"})
		return
	}
	lab := strings.TrimSpace(r.URL.Query().Get("lab"))
	unavailable := func() {
		writeJSON(w, 503, map[string]string{"error": "Jadwal rekalibrasi belum dapat dimuat"})
	}
	rows, err := api.db.Query(r.Context(), `SELECT id::text,nama FROM laboratorium WHERE aktif AND kode_direktorat='SNSU_MRB' ORDER BY nama,id`)
	if err != nil {
		unavailable()
		return
	}
	defer rows.Close()
	labs := []calendarLaboratory{}
	allowed := lab == ""
	for rows.Next() {
		var item calendarLaboratory
		if err = rows.Scan(&item.ID, &item.Name); err != nil {
			unavailable()
			return
		}
		allowed = allowed || item.ID == lab
		labs = append(labs, item)
	}
	if rows.Err() != nil {
		unavailable()
		return
	}
	if !allowed {
		writeJSON(w, 403, map[string]string{"error": "Laboratorium di luar cakupan MRB"})
		return
	}
	schedules, err := api.db.Query(r.Context(), calendarSchedulesSQL, lab, years)
	if err != nil {
		unavailable()
		return
	}
	defer schedules.Close()
	items := []calendarSchedule{}
	for schedules.Next() {
		var item calendarSchedule
		if err = schedules.Scan(&item.ID, &item.LaboratoryID, &item.LabName, &item.Name, &item.Specification, &item.Provider,
			&item.State, &item.DueAt, &item.DueYear, &item.Month, &item.ActualAt, &item.CostKind, &item.CostRupiah, &item.Members, &item.Stage, &item.ActualCosts); err != nil {
			unavailable()
			return
		}
		items = append(items, item)
	}
	if schedules.Err() != nil {
		unavailable()
		return
	}
	if len(items) > 5000 {
		writeJSON(w, 400, map[string]string{"error": "Pilih laboratorium atau tahun untuk mempersempit jadwal"})
		return
	}
	writeJSON(w, 200, map[string]any{"labs": labs, "items": items})
}
