package portal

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
	SourceRow   string
	Actor       string
	Reason      string
	Certificate *activityCertificate
	JoinStatus  string
	EventDate   *time.Time
}

type activitySnapshot struct {
	Checksum     string           `json:"checksum"`
	SourceFile   string           `json:"sourceFile"`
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
	return cachedReportSource(r.Context(), "activity-snapshot", func() (activitySnapshot, error) {
		return api.loadActivitySnapshotUncached(r)
	})
}

func (api *spartaAPI) loadActivitySnapshotUncached(r *http.Request) (activitySnapshot, error) {
	var result activitySnapshot
	err := api.db.QueryRow(r.Context(), `SELECT b.checksum_berkas,b.nama_berkas_asli
		FROM batch_impor b
		WHERE b.sistem_sumber='SPARTA' AND b.status='APPLIED'
		  AND EXISTS (SELECT 1 FROM aktivitas_layanan a WHERE a.batch_impor_id=b.id)
		ORDER BY b.diterapkan_pada DESC NULLS LAST,b.diunggah_pada DESC LIMIT 1`).
		Scan(&result.Checksum, &result.SourceFile)
	if err != nil {
		return result, err
	}
	err = api.db.QueryRow(r.Context(), `SELECT count(*),max(tanggal_data_sumber)
		FROM fakta_sertifikat
		WHERE tanggal_pengesahan >= DATE '2026-01-01' AND tanggal_pengesahan < DATE '2027-01-01'
		AND ($1='' OR kode_direktorat::text=$1)`, directorateScope(r.Context())).
		Scan(&result.Certificates, &result.SourceAsOf)
	if err != nil {
		return result, err
	}
	rows, err := api.db.Query(r.Context(), `SELECT DISTINCT lower(bidang_pengukuran)
		FROM fakta_sertifikat
		WHERE tanggal_pengesahan >= DATE '2026-01-01' AND tanggal_pengesahan < DATE '2027-01-01'
		AND ($1='' OR kode_direktorat::text=$1)
		ORDER BY lower(bidang_pengukuran)`, directorateScope(r.Context()))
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
	rows, err = api.db.Query(r.Context(), `SELECT a.jenis,a.tabel_sumber,a.id_sumber,
		a.nama_aktor,a.alasan,a.tanggal_kejadian,
		CASE WHEN a.permohonan_id IS NULL THEN 'unmatched'
		     WHEN c.nomor_sertifikat IS NULL THEN 'outside-scope'
		     ELSE 'linked' END,
		c.nomor_sertifikat,c.nomor_pesanan,lower(c.bidang_pengukuran),c.tanggal_pengesahan
		FROM aktivitas_layanan a
		LEFT JOIN permohonan_layanan p ON p.id=a.permohonan_id
		LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		LEFT JOIN fakta_sertifikat c ON c.permohonan_id=p.id
		  AND c.tanggal_pengesahan >= DATE '2026-01-01' AND c.tanggal_pengesahan < DATE '2027-01-01'
		WHERE a.dihapus_di_sumber=false
		  AND (p.id IS NULL OR p.dihapus_di_sumber=false)
		  AND ($2='' OR l.kode_direktorat::text=$2)
		  AND (a.tanggal_kejadian IS NULL OR a.tanggal_kejadian <= $1::date)
		  AND ((a.tanggal_kejadian >= DATE '2026-01-01')
		    OR (c.tanggal_pengesahan >= DATE '2026-01-01' AND c.tanggal_pengesahan < DATE '2027-01-01'))
		ORDER BY a.tabel_sumber,a.id_sumber`, result.SourceAsOf.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02"), directorateScope(r.Context()))
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var event linkedActivity
		var sourceKind string
		var actor, reason, number, order, field sql.NullString
		var eventOn, authorized sql.NullTime
		if err := rows.Scan(&sourceKind, &event.Sheet, &event.SourceRow,
			&actor, &reason, &eventOn, &event.JoinStatus,
			&number, &order, &field, &authorized); err != nil {
			rows.Close()
			return result, err
		}
		event.Kind = canonicalActivityKind(sourceKind)
		if event.Kind == "" {
			rows.Close()
			return result, errors.New("unknown service activity kind")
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
	return result, nil
}

func canonicalActivityKind(kind string) string {
	switch kind {
	case "pelaksana", "penyelia":
		return kind
	case "tagihan":
		return "billing"
	case "target_selesai":
		return "target-selesai"
	case "target_terima_alat":
		return "target-terima"
	case "revisi_sertifikat":
		return "revisi"
	default:
		return ""
	}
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
		event.Certificate.AuthorizedOn.Year() != 2026 ||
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
		Kind         string   `json:"kind"`
		Label        string   `json:"label"`
		Count        int      `json:"count"`
		Quarterly    [4]int   `json:"quarterly"`
		People       []person `json:"people,omitempty"`
		SourceRows   int      `json:"sourceRows"`
		LinkedRows   int      `json:"linkedRows"`
		Ambiguous    int      `json:"ambiguous"`
		Unmatched    int      `json:"unmatched"`
		OutsideScope int      `json:"outsideScope"`
		Undated      int      `json:"undated"`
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
		case "outside-scope":
			item.OutsideScope++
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
		"source": map[string]any{"system": "SPARTA", "file": snapshot.SourceFile,
			"sha256": snapshot.Checksum, "asOf": snapshot.SourceAsOf,
			"certificateRows": snapshot.Certificates},
		"unit": "source event rows linked to published 2026 certificates", "fields": snapshot.Fields, "charts": charts,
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
		SourceRow   string `json:"sourceRow"`
	}
	pageSize := recordPageSize(r)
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
