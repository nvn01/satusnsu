package portal

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

// Source rows remain the event identity. Revisions are scoped by event date
// and their linked request; the original certificate can be from an earlier
// year or have an unknown approval date. Other activities retain their cohort.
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
	RequestID   string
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
		WHERE b.id=(SELECT admin_sparta_active_batch()) AND b.status='APPLIED'
		ORDER BY b.diterapkan_pada DESC NULLS LAST,b.diunggah_pada DESC LIMIT 1`).
		Scan(&result.Checksum, &result.SourceFile)
	if err != nil {
		return result, err
	}
	err = api.db.QueryRow(r.Context(), `SELECT count(*),max(tanggal_data_sumber)
		FROM fakta_sertifikat f
		WHERE tanggal_pengesahan >= DATE '2026-01-01' AND tanggal_pengesahan < DATE '2027-01-01'
		AND `+certificateScopeSQL("f", 1), directorateScope(r.Context())).
		Scan(&result.Certificates, &result.SourceAsOf)
	if err != nil {
		return result, err
	}
	rows, err := api.db.Query(r.Context(), `SELECT DISTINCT lower(bidang_pengukuran)
		FROM fakta_sertifikat f
		WHERE `+certificateScopeSQL("f", 1)+`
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
	rows, err = api.db.Query(r.Context(), `SELECT a.jenis,a.tabel_sumber,a.id_sumber,COALESCE(p.id::text,''),
		a.nama_aktor,a.alasan,a.tanggal_kejadian,
		CASE WHEN p.id IS NULL THEN 'unmatched'
		     WHEN a.jenis='revisi_sertifikat' THEN 'linked'
		     WHEN c.nomor_sertifikat IS NULL OR c.tanggal_pengesahan < DATE '2026-01-01'
		       OR c.tanggal_pengesahan >= DATE '2027-01-01' THEN 'outside-scope'
		     ELSE 'linked' END,
		COALESCE(NULLIF(c.nomor_sertifikat,''),NULLIF(p.nomor_sertifikat_sumber,'')),
		COALESCE(c.nomor_pesanan,p.nomor_pesanan),lower(COALESCE(c.bidang_pengukuran,p.bidang_sumber)),
		COALESCE(c.tanggal_pengesahan,p.tanggal_pengesahan_sumber)
		FROM sparta_aktivitas_aktif a
		LEFT JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
		LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		LEFT JOIN fakta_sertifikat c ON c.permohonan_id=p.id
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
		if err := rows.Scan(&sourceKind, &event.Sheet, &event.SourceRow, &event.RequestID,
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
		if field.Valid {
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

func activityFilters(r *http.Request, sourceAsOf time.Time) (time.Time, string, error) {
	cutoff := sourceAsOf.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02")
	if requested := r.URL.Query().Get("through"); requested != "" {
		cutoff = requested
	}
	through, err := time.Parse("2006-01-02", cutoff)
	if err != nil || through.Year() != 2026 || cutoff > sourceAsOf.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02") {
		return time.Time{}, "", errors.New("Tanggal cutoff tidak valid")
	}
	field := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("field")))
	if len(field) > 64 {
		return time.Time{}, "", errors.New("Bidang tidak valid")
	}
	return through, field, nil
}

func activityInPeriod(event linkedActivity, through time.Time, field string) bool {
	if event.JoinStatus != "" && event.JoinStatus != "linked" {
		return false
	}
	if event.Certificate == nil || event.EventDate == nil || event.EventDate.After(through) || event.EventDate.Year() != through.Year() {
		return false
	}
	if !event.Certificate.AuthorizedOn.IsZero() && event.Certificate.AuthorizedOn.After(through) {
		return false
	}
	if event.Kind != "revisi" && event.Certificate.AuthorizedOn.Year() != 2026 {
		return false
	}
	return field == "" || event.Certificate.Field == field
}

func activityAuthorizationYear(event linkedActivity) string {
	if event.Certificate == nil || event.Certificate.AuthorizedOn.IsZero() {
		return "unknown"
	}
	return strconv.Itoa(event.Certificate.AuthorizedOn.Year())
}

func activityAuthorizationDate(event linkedActivity) string {
	if event.Certificate == nil || event.Certificate.AuthorizedOn.IsZero() {
		return ""
	}
	return event.Certificate.AuthorizedOn.Format("2006-01-02")
}

func activityMatchesAuthorizationYear(event linkedActivity, selected string) bool {
	return selected == "" || selected == "all" || activityAuthorizationYear(event) == selected
}

func activityAuthorizationFilter(r *http.Request) (string, bool) {
	value := r.URL.Query().Get("authorizationYear")
	if value == "" || value == "all" || value == "unknown" {
		return value, true
	}
	year, err := strconv.Atoi(value)
	return value, err == nil && year >= 1900 && year <= 2100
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
	through, field, err := activityFilters(r, snapshot.SourceAsOf)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	type person struct {
		Name      string `json:"name"`
		Count     int    `json:"count"`
		Quarterly [4]int `json:"quarterly"`
	}
	type chart struct {
		Kind               string         `json:"kind"`
		Label              string         `json:"label"`
		Count              int            `json:"count"`
		Quarterly          [4]int         `json:"quarterly"`
		People             []person       `json:"people,omitempty"`
		SourceRows         int            `json:"sourceRows"`
		LinkedRows         int            `json:"linkedRows"`
		Ambiguous          int            `json:"ambiguous"`
		Unmatched          int            `json:"unmatched"`
		OutsideScope       int            `json:"outsideScope"`
		Undated            int            `json:"undated"`
		Certificates       int            `json:"certificates"`
		AuthorizationYears map[string]int `json:"authorizationYears,omitempty"`
	}
	order := []string{"pelaksana", "penyelia", "target-selesai", "target-terima", "revisi", "billing"}
	charts := make([]*chart, 0, len(order))
	byKind := map[string]*chart{}
	peopleByKind := map[string]map[string]*person{"pelaksana": {}, "penyelia": {}}
	certificatesByKind := map[string]map[string]bool{}
	for _, kind := range order {
		item := &chart{Kind: kind, Label: activityKinds[kind].Label}
		charts = append(charts, item)
		byKind[kind] = item
		certificatesByKind[kind] = map[string]bool{}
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
		if event.Certificate == nil || (!event.Certificate.AuthorizedOn.IsZero() && event.Certificate.AuthorizedOn.After(through)) ||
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
			if event.Certificate.Number != "" {
				certificatesByKind[event.Kind][event.Certificate.Number] = true
			}
			if event.Kind == "revisi" {
				if item.AuthorizationYears == nil {
					item.AuthorizationYears = map[string]int{}
				}
				item.AuthorizationYears[activityAuthorizationYear(event)]++
			}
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
	for kind, certificates := range certificatesByKind {
		byKind[kind].Certificates = len(certificates)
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
		"unit": "source event rows; revisions use event-year workload and retain the original authorization year", "fields": snapshot.Fields, "charts": charts,
		"revisionBasis": "Tanggal aktivitas revisi pada tahun pilihan, termasuk sertifikat yang disahkan pada tahun sebelumnya. Tahun/tanggal pengesahan asal yang belum diketahui tetap ditandai; jumlah kejadian berbeda dari sertifikat unik dan bukan error rate.",
	})
}

func (api *spartaAPI) validatedActivityRecords(w http.ResponseWriter, r *http.Request) {
	serveRecordPage(w, r, api.readValidatedActivityRecords)
}

func (api *spartaAPI) readValidatedActivityRecords(r *http.Request, scan *tableScan) (any, int, error) {
	if _, err := api.currentUser(r.Context(), r); err != nil {
		return nil, http.StatusUnauthorized, errors.New("Silakan masuk")
	}
	kind := r.URL.Query().Get("kind")
	if _, valid := activityKinds[kind]; !valid {
		return nil, http.StatusBadRequest, errors.New("Jenis catatan tidak valid")
	}
	quarter, err := strconv.Atoi(r.URL.Query().Get("quarter"))
	if err != nil || quarter < 0 || quarter > 4 {
		return nil, http.StatusBadRequest, errors.New("Triwulan tidak valid")
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > 10000 {
		return nil, http.StatusBadRequest, errors.New("Halaman tidak valid")
	}
	snapshot, err := api.loadActivitySnapshot(r)
	if err != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Analisis belum tersedia")
	}
	through, field, err := activityFilters(r, snapshot.SourceAsOf)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	authorizationYear, validAuthorizationYear := activityAuthorizationFilter(r)
	if !validAuthorizationYear {
		return nil, http.StatusBadRequest, errors.New("Tahun pengesahan asal tidak valid")
	}
	var resolver *subscope.Resolver
	if kind == "revisi" {
		resolver, err = api.serviceSubscopeResolver(r, field)
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, http.StatusBadRequest, err
		}
		if err != nil {
			return nil, http.StatusServiceUnavailable, errors.New("Pemetaan sublingkup belum dapat dimuat")
		}
	}
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if len(search) > 100 {
		return nil, http.StatusBadRequest, errors.New("Pencarian terlalu panjang")
	}
	type record struct {
		Certificate       string `json:"certificate"`
		Order             string `json:"order"`
		Field             string `json:"field"`
		EventDate         string `json:"eventDate"`
		Authorized        string `json:"authorized"`
		AuthorizationYear string `json:"authorizationYear"`
		Actor             string `json:"actor"`
		Reason            string `json:"reason"`
		SourceSheet       string `json:"sourceSheet"`
		SourceRow         string `json:"sourceRow"`
	}
	pageSize := recordPageSize(r)
	total := 0
	result := []record{}
	for _, event := range snapshot.Events {
		if event.Kind != kind || !activityInPeriod(event, through, field) || !activityMatchesAuthorizationYear(event, authorizationYear) ||
			!resolver.Match("REQUEST", event.RequestID) ||
			(quarter != 0 && (int(event.EventDate.Month())-1)/3+1 != quarter) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(strings.Join([]string{
			event.Certificate.Number, event.Certificate.Order,
			event.Actor, event.Reason,
		}, " ")), search) {
			continue
		}
		if scan != nil || total >= (page-1)*pageSize && len(result) < pageSize {
			item := record{
				Certificate: event.Certificate.Number, Order: event.Certificate.Order,
				Field: event.Certificate.Field, EventDate: event.EventDate.Format("2006-01-02"),
				Authorized:        activityAuthorizationDate(event),
				AuthorizationYear: activityAuthorizationYear(event),
				Actor:             event.Actor,
				Reason:            event.Reason,
				SourceSheet:       event.Sheet, SourceRow: event.SourceRow,
			}
			if scan != nil {
				scan.add(map[string]any{
					"certificate": item.Certificate, "order": item.Order, "field": item.Field,
					"eventDate": item.EventDate, "authorized": item.Authorized, "authorizationYear": item.AuthorizationYear,
					"actor": item.Actor, "reason": item.Reason, "sourceSheet": item.SourceSheet,
					"sourceRow": item.SourceRow,
				})
			} else {
				result = append(result, item)
			}
		}
		total++
	}
	return map[string]any{
		"kind": kind, "quarter": quarter, "field": field, "authorizationYear": authorizationYear,
		"through": through.Format("2006-01-02"), "total": total,
		"page": page, "pageSize": pageSize, "records": result,
		"source": map[string]any{"sha256": snapshot.Checksum, "asOf": snapshot.SourceAsOf},
	}, http.StatusOK, nil
}
