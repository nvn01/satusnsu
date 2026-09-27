package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// This adapter reads one immutable export batch. Source rows remain the event
// identity; an order or registration ID is never assumed to identify a single
// certificate without checking the snapshot.
type activityCertificate struct {
	Number       string
	Order        string
	Detail       string
	Field        string
	AuthorizedOn time.Time
}

type linkedActivity struct {
	Kind        string
	Sheet       string
	SourceRow   int
	Raw         map[string]any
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

var activitySheets = []string{
	"Daftar Pelaksana", "Daftar Penyelia", "Billing",
	"Perubahan Target Selesai", "Perubahan Target Terima Alat", "Revisi Sertifikat",
}

var activityKinds = map[string]struct {
	Sheet     string
	Label     string
	DateKey   string
	ActorKey  string
	ReasonKey string
}{
	"pelaksana":      {"Daftar Pelaksana", "Catatan pelaksana", "Tanggal mulai kalibrasi", "Nama Pelaksana", ""},
	"penyelia":       {"Daftar Penyelia", "Catatan penyelia", "Tanggal penyeliaan", "Nama Penyelia", ""},
	"billing":        {"Billing", "Baris tagihan", "Tanggal Tagih", "", ""},
	"target-selesai": {"Perubahan Target Selesai", "Perubahan target selesai", "Perubahan", "", "Alasan Perubahan"},
	"target-terima":  {"Perubahan Target Terima Alat", "Perubahan target terima alat", "Perubahan", "", "Alasan Perubahan"},
	"revisi":         {"Revisi Sertifikat", "Revisi sertifikat", "Tanggal Revisi", "", "Alasan"},
}

var documentNumberPattern = regexp.MustCompile(`S\.[0-9]{2}-[0-9]{4}`)

func activityText(raw map[string]any, field string) string {
	value := raw[field]
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func activityDate(raw map[string]any, field string) *time.Time {
	value := activityText(raw, field)
	if len(value) < 10 {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", value[:10])
	if err != nil {
		return nil
	}
	return &parsed
}

func resolveActivity(sheet string, raw map[string]any,
	byOrder, byDetail map[string][]*activityCertificate,
	byNumber map[string]*activityCertificate,
) (*activityCertificate, string) {
	if sheet == "Revisi Sertifikat" {
		oldNumber := documentNumberPattern.FindString(activityText(raw, "File Lama"))
		newNumber := documentNumberPattern.FindString(activityText(raw, "File Baru"))
		if oldNumber != "" && newNumber != "" && oldNumber != newNumber {
			return nil, "ambiguous"
		}
		if oldNumber == "" {
			oldNumber = newNumber
		}
		if certificate := byNumber[oldNumber]; certificate != nil {
			return certificate, "linked"
		}
		return nil, "unmatched"
	}
	var candidates []*activityCertificate
	switch sheet {
	case "Daftar Pelaksana", "Daftar Penyelia", "Billing":
		if order := activityText(raw, "No. Order"); order != "" {
			candidates = byOrder[order]
		}
	case "Perubahan Target Selesai", "Perubahan Target Terima Alat":
		if detail := activityText(raw, "ID Pendaftarankalibrasi Detil"); detail != "" {
			candidates = byDetail[detail]
		}
	}
	switch len(candidates) {
	case 0:
		return nil, "unmatched"
	case 1:
		return candidates[0], "linked"
	default:
		return nil, "ambiguous"
	}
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
	byOrder := map[string][]*activityCertificate{}
	byDetail := map[string][]*activityCertificate{}
	byNumber := map[string]*activityCertificate{}
	rows, err := api.db.Query(r.Context(), `SELECT raw_data FROM import_rows
		WHERE import_batch_id=$1::uuid AND source_sheet='Daftar Order'`, batchID)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var rawBytes []byte
		if err := rows.Scan(&rawBytes); err != nil {
			rows.Close()
			return result, err
		}
		var raw map[string]any
		if err := json.Unmarshal(rawBytes, &raw); err != nil {
			rows.Close()
			return result, err
		}
		authorized := activityDate(raw, "Tgl Pengesahan")
		if authorized == nil {
			rows.Close()
			return result, errors.New("invalid certificate authorization date")
		}
		certificate := &activityCertificate{
			Number:       activityText(raw, "No. Sertifikat"),
			Order:        activityText(raw, "No. Order"),
			Detail:       activityText(raw, "ID Pendaftarankalibrasi Detil"),
			Field:        strings.ToLower(activityText(raw, "Bidang SNSU")),
			AuthorizedOn: *authorized,
		}
		if certificate.Number == "" || byNumber[certificate.Number] != nil {
			rows.Close()
			return result, errors.New("duplicate or missing certificate number")
		}
		byNumber[certificate.Number] = certificate
		if certificate.Order != "" {
			byOrder[certificate.Order] = append(byOrder[certificate.Order], certificate)
		}
		if certificate.Detail != "" {
			byDetail[certificate.Detail] = append(byDetail[certificate.Detail], certificate)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	result.Certificates = len(byNumber)
	fieldSet := map[string]bool{}
	for _, certificate := range byNumber {
		fieldSet[certificate.Field] = true
	}
	for field := range fieldSet {
		result.Fields = append(result.Fields, field)
	}
	sort.Strings(result.Fields)
	rows, err = api.db.Query(r.Context(), `SELECT source_sheet,source_row_number,raw_data
		FROM import_rows WHERE import_batch_id=$1::uuid
		AND source_sheet=ANY($2::text[]) ORDER BY source_sheet,source_row_number`, batchID, activitySheets)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var event linkedActivity
		var rawBytes []byte
		if err := rows.Scan(&event.Sheet, &event.SourceRow, &rawBytes); err != nil {
			rows.Close()
			return result, err
		}
		if err := json.Unmarshal(rawBytes, &event.Raw); err != nil {
			rows.Close()
			return result, err
		}
		for kind, definition := range activityKinds {
			if event.Sheet == definition.Sheet {
				event.Kind = kind
				event.EventDate = activityDate(event.Raw, definition.DateKey)
				break
			}
		}
		event.Certificate, event.JoinStatus = resolveActivity(event.Sheet, event.Raw, byOrder, byDetail, byNumber)
		result.Events = append(result.Events, event)
	}
	err = rows.Err()
	rows.Close()
	return result, err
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
				name := activityText(event.Raw, activityKinds[event.Kind].ActorKey)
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
	definition := activityKinds[kind]
	for _, event := range snapshot.Events {
		if event.Kind != kind || !activityInPeriod(event, through, field) ||
			(quarter != 0 && (int(event.EventDate.Month())-1)/3+1 != quarter) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(strings.Join([]string{
			event.Certificate.Number, event.Certificate.Order,
			activityText(event.Raw, definition.ActorKey),
			activityText(event.Raw, definition.ReasonKey),
		}, " ")), search) {
			continue
		}
		if total >= (page-1)*pageSize && len(result) < pageSize {
			result = append(result, record{
				Certificate: event.Certificate.Number, Order: event.Certificate.Order,
				Field: event.Certificate.Field, EventDate: event.EventDate.Format("2006-01-02"),
				Authorized:  event.Certificate.AuthorizedOn.Format("2006-01-02"),
				Actor:       activityText(event.Raw, definition.ActorKey),
				Reason:      activityText(event.Raw, definition.ReasonKey),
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
