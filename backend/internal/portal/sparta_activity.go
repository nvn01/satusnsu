package portal

import (
	"errors"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type activityDefinition struct {
	Sheet   string
	Title   string
	DateKey string
	Columns []string
}

var activityDefinitions = map[string]activityDefinition{
	"pelaksana":      {"Daftar Pelaksana", "Catatan pelaksana", "Tanggal mulai kalibrasi", []string{"No. Order", "Alat Pelanggan", "Nama Pelaksana", "Tanggal mulai kalibrasi", "Tanggal selesai kalibrasi", "Tanggal laporan"}},
	"penyelia":       {"Daftar Penyelia", "Catatan penyelia", "Tanggal penyeliaan", []string{"No. Order", "Alat Pelanggan", "Nama Penyelia", "Tanggal penyeliaan"}},
	"target-selesai": {"Perubahan Target Selesai", "Perubahan target selesai", "Perubahan", []string{"ID Pendaftarankalibrasi Detil", "Perubahan", "Target Lama", "Target Baru", "Alasan Perubahan"}},
	"target-terima":  {"Perubahan Target Terima Alat", "Perubahan target terima alat", "Perubahan", []string{"ID Pendaftarankalibrasi Detil", "Perubahan", "Target Datang Alat 1 (Lama)", "Target Datang Alat 1 (Baru)", "Target Datang Alat 2 (Lama)", "Target Datang Alat 2 (Baru)", "Alasan Perubahan"}},
	"revisi":         {"Revisi Sertifikat", "Revisi sertifikat", "Tanggal Revisi", []string{"ID Pendaftarankalibrasi", "Revisi Ke", "Tanggal Pengesahan", "Tanggal Revisi", "Alasan", "Disetujui Direktur"}},
	"billing":        {"Billing", "Baris tagihan", "Tanggal Tagih", []string{"No. Order", "Tagihan Ke", "Harga Final", "Tanggal Tagih", "Tanggal Bayar"}},
}

func (api *spartaAPI) activities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, 401, map[string]string{"error": "Silakan masuk"})
		return
	}
	// These are source event counts, not unique orders or revenue.
	rows, err := api.db.Query(r.Context(), `SELECT lembar_sumber,data_mentah FROM baris_impor
		WHERE batch_impor_id=(SELECT id FROM batch_impor WHERE sistem_sumber='SPARTA' AND status='APPLIED'
		AND EXISTS(SELECT 1 FROM baris_impor workbook WHERE workbook.batch_impor_id=batch_impor.id AND workbook.lembar_sumber='Daftar Order')
		ORDER BY tanggal_data_sumber DESC NULLS LAST, diunggah_pada DESC LIMIT 1)
		AND lembar_sumber IN ('Daftar Pelaksana','Daftar Penyelia','Perubahan Target Selesai','Perubahan Target Terima Alat','Revisi Sertifikat','Billing')
		AND `+workbookActivityScopeSQL(1), directorateScope(r.Context()))
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	defer rows.Close()
	type activity struct {
		Kind              string `json:"kind"`
		Title             string `json:"title"`
		Count             int    `json:"count"`
		Monthly           []int  `json:"monthly"`
		Undated           int    `json:"undated"`
		PaymentDateFilled int    `json:"paymentDateFilled,omitempty"`
	}
	order := []string{"pelaksana", "penyelia", "target-selesai", "target-terima", "revisi", "billing"}
	result := make([]*activity, 0, len(order))
	bySheet := map[string]*activity{}
	for _, kind := range order {
		definition := activityDefinitions[kind]
		entry := &activity{Kind: kind, Title: definition.Title, Monthly: make([]int, 12)}
		result = append(result, entry)
		bySheet[definition.Sheet] = entry
	}
	for rows.Next() {
		var sheet string
		var raw []byte
		if err := rows.Scan(&sheet, &raw); err != nil {
			writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
			return
		}
		entry := bySheet[sheet]
		if entry == nil {
			continue
		}
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
			return
		}
		entry.Count++
		definition := activityDefinitions[entry.Kind]
		monthFound := false
		if date := fmt.Sprint(fields[definition.DateKey]); len(date) >= 7 && date[4] == '-' {
			if month, err := strconv.Atoi(date[5:7]); err == nil && month >= 1 && month <= 12 {
				entry.Monthly[month-1]++
				monthFound = true
			}
		}
		if !monthFound {
			entry.Undated++
		}
		if entry.Kind == "billing" && fields["Tanggal Bayar"] != nil && strings.TrimSpace(fmt.Sprint(fields["Tanggal Bayar"])) != "" {
			entry.PaymentDateFilled++
		}
	}
	if rows.Err() != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	writeJSON(w, 200, map[string]any{"activities": result})
}

func (api *spartaAPI) activityRecords(w http.ResponseWriter, r *http.Request) {
	serveRecordPage(w, r, api.readActivityRecords)
}

func (api *spartaAPI) readActivityRecords(r *http.Request, scan *tableScan) (any, int, error) {
	if _, err := api.currentUser(r.Context(), r); err != nil {
		return nil, 401, errors.New("Silakan masuk")
	}
	kind := r.URL.Query().Get("kind")
	definition, ok := activityDefinitions[kind]
	if !ok {
		return nil, 400, errors.New("Jenis data tidak valid")
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 || page > 10000 {
		page = 1
	}
	month, _ := strconv.Atoi(r.URL.Query().Get("month"))
	if month < 0 || month > 12 {
		return nil, 400, errors.New("Bulan tidak valid")
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 120 {
		return nil, 400, errors.New("Pencarian terlalu panjang")
	}
	pageSize := recordPageSize(r)
	where := `batch_impor_id=(SELECT id FROM batch_impor WHERE sistem_sumber='SPARTA' AND status='APPLIED'
		AND EXISTS(SELECT 1 FROM baris_impor workbook WHERE workbook.batch_impor_id=batch_impor.id AND workbook.lembar_sumber='Daftar Order')
		ORDER BY tanggal_data_sumber DESC NULLS LAST, diunggah_pada DESC LIMIT 1) AND lembar_sumber=$1`
	args := []any{definition.Sheet}
	if code := directorateScope(r.Context()); code != "" {
		args = append(args, code)
		where += ` AND ` + workbookActivityScopeSQL(2)
	}
	if month > 0 {
		args = append(args, fmt.Sprintf("2026-%02d", month))
		where += fmt.Sprintf(` AND LEFT(data_mentah->>'%s',7)=$%d`, definition.DateKey, len(args))
	}
	if search != "" {
		args = append(args, "%"+strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search)+"%")
		where += fmt.Sprintf(` AND data_mentah::text ILIKE $%d`, len(args))
	}
	var total int
	if scan == nil {
		if err := api.db.QueryRow(r.Context(), `SELECT count(*)::int FROM baris_impor WHERE `+where, args...).Scan(&total); err != nil {
			return nil, 503, errors.New("Data belum tersedia")
		}
	}
	args = append(args, scan.limit(pageSize), (page-1)*pageSize)
	rows, err := api.db.Query(r.Context(), `SELECT nomor_baris_sumber,data_mentah FROM baris_impor WHERE `+where+
		fmt.Sprintf(` ORDER BY nomor_baris_sumber DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 503, errors.New("Data belum tersedia")
	}
	defer rows.Close()
	type item struct {
		SourceRow int            `json:"sourceRow"`
		Fields    map[string]any `json:"fields"`
	}
	items := []item{}
	for rows.Next() {
		var sourceRow int
		var raw []byte
		if err := rows.Scan(&sourceRow, &raw); err != nil {
			return nil, 503, errors.New("Data belum tersedia")
		}
		var all map[string]any
		if err := json.Unmarshal(raw, &all); err != nil {
			return nil, 503, errors.New("Data belum tersedia")
		}
		fields := map[string]any{}
		for _, column := range definition.Columns {
			fields[column] = all[column]
		}
		if scan != nil {
			scan.add(map[string]any{"sourceRow": sourceRow, "fields": fields})
		} else {
			items = append(items, item{SourceRow: sourceRow, Fields: fields})
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Data belum tersedia")
	}
	return map[string]any{"kind": kind, "title": definition.Title, "columns": definition.Columns, "total": total, "page": page, "pageSize": pageSize, "records": items}, http.StatusOK, nil
}
