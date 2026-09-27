package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Source rows remain the event identity. Only unambiguous links to a
// certificate are included in charts; the rest remain visible for auditing.
type activityCertificate struct {
	Number       string
	Order        string
	Field        string
	AuthorizedOn time.Time
}

type linkedActivity struct {
	Kind        string
	Sheet       string
	SourceRow   int
	Actor       string
	Reason      string
	Certificate *activityCertificate
	JoinStatus  string
	EventDate   *time.Time
}

type activitySnapshot struct {
	Checksum     string           `json:"checksum"`
	SourceAsOf   time.Time        `json:"sourceAsOf"`
	Certificates int              `json:"certificates"`
	Fields       []string         `json:"fields"`
	Events       []linkedActivity `json:"-"`
}

var activityKinds = map[string]struct {
	Label string
}{
	"pelaksana":      {"Catatan pelaksana"},
	"penyelia":       {"Catatan penyelia"},
	"billing":        {"Baris tagihan"},
	"target-selesai": {"Perubahan target selesai"},
	"target-terima":  {"Perubahan target terima alat"},
	"revisi":         {"Revisi sertifikat"},
}

func (api *spartaAPI) loadActivitySnapshot(r *http.Request) (activitySnapshot, error) {
	var result activitySnapshot
	var batchID string
	err := api.db.QueryRow(r.Context(), `SELECT id::text,file_checksum,source_as_of
		FROM import_batches WHERE source_system='SPARTA' AND status='APPLIED'
		ORDER BY source_as_of DESC NULLS LAST,uploaded_at DESC LIMIT 1`).
		Scan(&batchID, &result.Checksum, &result.SourceAsOf)
	if err != nil {
		return result, err
	}
	err = api.db.QueryRow(r.Context(), `SELECT count(*) FROM certificate_facts
		WHERE import_batch_id=$1::uuid`, batchID).Scan(&result.Certificates)
	if err != nil {
		return result, err
	}
	rows, err := api.db.Query(r.Context(), `SELECT DISTINCT lower(measurement_field)
		FROM certificate_facts WHERE import_batch_id=$1::uuid
		ORDER BY lower(measurement_field)`, batchID)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var field string
		if err := rows.Scan(&field); err != nil {
			rows.Close()
			return result, err
		}
		result.Fields = append(result.Fields, field)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = api.db.Query(r.Context(), `SELECT a.kind,r.source_sheet,r.source_row_number,
		a.actor_name,a.reason,a.join_status,a.event_on,
		c.certificate_number,c.order_number,lower(c.measurement_field),c.authorized_on
		FROM service_activity_facts a
		JOIN import_rows r ON r.id=a.import_row_id
		LEFT JOIN certificate_facts c ON c.certificate_number=a.certificate_number
		WHERE r.import_batch_id=$1::uuid ORDER BY r.source_sheet,r.source_row_number`, batchID)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var event linkedActivity
		var actor, reason, number, order, field sql.NullString
		var eventOn, authorized sql.NullTime
		if err := rows.Scan(&event.Kind, &event.Sheet, &event.SourceRow,
			&actor, &reason, &event.JoinStatus, &eventOn,
			&number, &order, &field, &authorized); err != nil {
			rows.Close()
			return result, err
		}
		event.Actor, event.Reason = actor.String, reason.String
		if eventOn.Valid {
			event.EventDate = &eventOn.Time
		}
		if number.Valid && authorized.Valid {
			event.Certificate = &activityCertificate{
				Number: number.String, Order: order.String,
				Field: field.String, AuthorizedOn: authorized.Time,
			}
		}
		result.Events = append(result.Events, event)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	var sourceRows int
	err = api.db.QueryRow(r.Context(), `SELECT count(*) FROM import_rows
		WHERE import_batch_id=$1::uuid AND source_sheet IN
		('Daftar Pelaksana','Daftar Penyelia','Billing','Perubahan Target Selesai',
		 'Perubahan Target Terima Alat','Revisi Sertifikat')`, batchID).Scan(&sourceRows)
	if err != nil {
		return result, err
	}
	if sourceRows != len(result.Events) {
		return result, errors.New("service activity normalization incomplete")
	}
	return result, nil
}

func activityFilters(w http.ResponseWriter, r *http.Request, sourceAsOf time.Time) (time.Time, string, bool) {
	cutoff := sourceAsOf.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02")
	if requested := r.URL.Query().Get("through"); requested != "" {
		cutoff = requested
	}
	through, err := time.Parse("2006-01-02", cutoff)
	if err != nil || through.Year() != 2026 || cutoff > sourceAsOf.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tanggal cutoff tidak valid"})
		return time.Time{}, "", false
	}
	field := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("field")))
	if len(field) > 64 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bidang tidak valid"})
		return time.Time{}, "", false
	}
	return through, field, true
}

func activityInPeriod(event linkedActivity, through time.Time, field string) bool {
	if event.Certificate == nil || event.EventDate == nil ||
		event.Certificate.AuthorizedOn.After(through) || event.EventDate.After(through) ||
		event.EventDate.Year() != 2026 {
		return false
	}
	return field == "" || event.Certificate.Field == field
}

func (api *spartaAPI) validatedActivities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	snapshot, err := api.loadActivitySnapshot(r)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Analisis belum tersedia"})
		return
	}
	through, field, ok := activityFilters(w, r, snapshot.SourceAsOf)
	if !ok {
		return
	}
	type person struct {
		Name      string `json:"name"`
		Count     int    `json:"count"`
		Quarterly [4]int `json:"quarterly"`
	}
	type chart struct {
		Kind       string   `json:"kind"`
		Label      string   `json:"label"`
		Count      int      `json:"count"`
		Quarterly  [4]int   `json:"quarterly"`
		People     []person `json:"people,omitempty"`
		SourceRows int      `json:"sourceRows"`
		LinkedRows int      `json:"linkedRows"`
		Ambiguous  int      `json:"ambiguous"`
		Unmatched  int      `json:"unmatched"`
		Undated    int      `json:"undated"`
	}
	order := []string{"pelaksana", "penyelia", "target-selesai", "target-terima", "revisi", "billing"}
	charts := make([]*chart, 0, len(order))
	byKind := map[string]*chart{}
	peopleByKind := map[string]map[string]*person{"pelaksana": {}, "penyelia": {}}
	for _, kind := range order {
		item := &chart{Kind: kind, Label: activityKinds[kind].Label}
		charts = append(charts, item)
		byKind[kind] = item
	}
	for _, event := range snapshot.Events {
		item := byKind[event.Kind]
		item.SourceRows++
		switch event.JoinStatus {
		case "linked":
			item.LinkedRows++
		case "ambiguous":
			item.Ambiguous++
		case "unmatched":
			item.Unmatched++
		}
		if event.Certificate == nil || event.Certificate.AuthorizedOn.After(through) ||
			(field != "" && event.Certificate.Field != field) {
			continue
		}
		if event.EventDate == nil {
			item.Undated++
			continue
		}
		if activityInPeriod(event, through, field) {
			quarter := (int(event.EventDate.Month()) - 1) / 3
			item.Quarterly[quarter]++
			item.Count++
			if people := peopleByKind[event.Kind]; people != nil {
				name := event.Actor
				if name == "" {
					name = "Tanpa nama petugas"
				}
				entry := people[name]
				if entry == nil {
					entry = &person{Name: name}
					people[name] = entry
				}
				entry.Count++
				entry.Quarterly[quarter]++
			}
		}
	}
	for kind, people := range peopleByKind {
		for _, entry := range people {
			byKind[kind].People = append(byKind[kind].People, *entry)
		}
		sort.Slice(byKind[kind].People, func(i, j int) bool {
			left, right := byKind[kind].People[i], byKind[kind].People[j]
			if left.Count != right.Count {
				return left.Count > right.Count
			}
			return left.Name < right.Name
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"year": 2026, "through": through.Format("2006-01-02"), "field": field,
		"source": map[string]any{"system": "SPARTA workbook snapshot", "sha256": snapshot.Checksum,
			"asOf": snapshot.SourceAsOf, "certificateRows": snapshot.Certificates},
		"unit": "linked source event rows", "fields": snapshot.Fields, "charts": charts,
	})
}

func (api *spartaAPI) validatedActivityRecords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	kind := r.URL.Query().Get("kind")
	if _, valid := activityKinds[kind]; !valid {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Jenis catatan tidak valid"})
		return
	}
	quarter, err := strconv.Atoi(r.URL.Query().Get("quarter"))
	if err != nil || quarter < 0 || quarter > 4 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Triwulan tidak valid"})
		return
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > 10000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Halaman tidak valid"})
		return
	}
	snapshot, err := api.loadActivitySnapshot(r)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Analisis belum tersedia"})
		return
	}
	through, field, ok := activityFilters(w, r, snapshot.SourceAsOf)
	if !ok {
		return
	}
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if len(search) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pencarian terlalu panjang"})
		return
	}
	type record struct {
		Certificate string `json:"certificate"`
		Order       string `json:"order"`
		Field       string `json:"field"`
		EventDate   string `json:"eventDate"`
		Authorized  string `json:"authorized"`
		Actor       string `json:"actor"`
		Reason      string `json:"reason"`
		SourceSheet string `json:"sourceSheet"`
		SourceRow   int    `json:"sourceRow"`
	}
	const pageSize = 25
	total := 0
	result := []record{}
	for _, event := range snapshot.Events {
		if event.Kind != kind || !activityInPeriod(event, through, field) ||
			(quarter != 0 && (int(event.EventDate.Month())-1)/3+1 != quarter) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(strings.Join([]string{
			event.Certificate.Number, event.Certificate.Order,
			event.Actor, event.Reason,
		}, " ")), search) {
			continue
		}
		if total >= (page-1)*pageSize && len(result) < pageSize {
			result = append(result, record{
				Certificate: event.Certificate.Number, Order: event.Certificate.Order,
				Field: event.Certificate.Field, EventDate: event.EventDate.Format("2006-01-02"),
				Authorized:  event.Certificate.AuthorizedOn.Format("2006-01-02"),
				Actor:       event.Actor,
				Reason:      event.Reason,
				SourceSheet: event.Sheet, SourceRow: event.SourceRow,
			})
		}
		total++
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"kind": kind, "quarter": quarter, "field": field,
		"through": through.Format("2006-01-02"), "total": total,
		"page": page, "pageSize": pageSize, "records": result,
		"source": map[string]any{"sha256": snapshot.Checksum, "asOf": snapshot.SourceAsOf},
	})
}
