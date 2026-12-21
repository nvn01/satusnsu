package portal

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type insightItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type divisionTarget struct {
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Known  int    `json:"known"`
	OnTime int    `json:"onTime"`
}

func topItems(values map[string]int, limit int) []insightItem {
	items := make([]insightItem, 0, len(values))
	for name, count := range values {
		items = append(items, insightItem{Name: name, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return items[i].Name < items[j].Name
		}
		return items[i].Count > items[j].Count
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}

func nonempty(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" {
		return "Tidak tercatat"
	}
	return value
}

func externalCertificateCustomer(relation string) bool {
	return strings.ToUpper(strings.TrimSpace(relation)) == "E"
}

func externalOrderCustomer(order string) bool {
	return tableOrderKind(order) == "Eksternal (E)"
}

// Insights only counts the certificates present in the SPARTA export. It does
// not infer incoming order volume, PNBP, sub-scope, or geographic distribution.
func (api *spartaAPI) insights(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT f.bidang_pengukuran, f.teks_status_alur, f.tanggal_daftar, f.tanggal_pengesahan,
		       NULLIF(r.data_mentah->>'Tgl target selesai','')::date,
		       COALESCE(r.data_mentah->>'Alat Pelanggan',''),
		       COALESCE(r.data_mentah->>'Kantor Pelanggan',''),
		       COALESCE(NULLIF(r.data_mentah->>'Tanggal Pengisian Survey',''),'') <> '',
		       COALESCE(f.kode_relasi_pelanggan,'')
		FROM fakta_sertifikat f JOIN baris_impor r ON r.id=f.baris_impor_id
		WHERE f.tanggal_pengesahan BETWEEN DATE '2026-01-01' AND DATE '2026-12-31'
		  AND ($1='' OR f.bidang_pengukuran=$1)
		  AND `+certificateScopeSQL("f", 2), api.reportField(r), directorateScope(r.Context()))
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	defer rows.Close()
	monthly := make([]int, 12)
	divisions, instruments, customers, statuses := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	externalCustomers := map[string]int{}
	classification := map[string]int{"external": 0, "internal": 0, "unknown": 0}
	durationBuckets := map[string]int{"0–30 hari": 0, "31–60 hari": 0, "61–90 hari": 0, "91–180 hari": 0, ">180 hari": 0}
	byDivision := map[string]*divisionTarget{}
	durations := []int{}
	total, targetKnown, onTime, surveyFilled := 0, 0, 0, 0
	for rows.Next() {
		var division, status, instrument, customer, relation string
		var registered, authorized time.Time
		var target *time.Time
		var survey bool
		if err := rows.Scan(&division, &status, &registered, &authorized, &target, &instrument, &customer, &survey, &relation); err != nil {
			writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
			return
		}
		total++
		monthly[int(authorized.Month())-1]++
		divisions[division]++
		instruments[nonempty(instrument)]++
		customers[nonempty(customer)]++
		switch mrqRelationLabel(relation) {
		case "Eksternal":
			classification["external"]++
			if customer = strings.TrimSpace(customer); customer != "" && customer != "-" {
				externalCustomers[customer]++
			}
		case "Internal/antar lab":
			classification["internal"]++
		default:
			classification["unknown"]++
		}
		statuses[nonempty(status)]++
		days := int(authorized.Sub(registered).Hours() / 24)
		if days >= 0 {
			durations = append(durations, days)
			switch {
			case days <= 30:
				durationBuckets["0–30 hari"]++
			case days <= 60:
				durationBuckets["31–60 hari"]++
			case days <= 90:
				durationBuckets["61–90 hari"]++
			case days <= 180:
				durationBuckets["91–180 hari"]++
			default:
				durationBuckets[">180 hari"]++
			}
		}
		if byDivision[division] == nil {
			byDivision[division] = &divisionTarget{Name: division}
		}
		byDivision[division].Total++
		if target != nil {
			targetKnown++
			byDivision[division].Known++
			if !authorized.After(*target) {
				onTime++
				byDivision[division].OnTime++
			}
		}
		if survey {
			surveyFilled++
		}
	}
	if rows.Err() != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	sort.Ints(durations)
	median := 0
	if len(durations) > 0 {
		median = durations[len(durations)/2]
		if len(durations)%2 == 0 {
			median = (durations[len(durations)/2-1] + durations[len(durations)/2]) / 2
		}
	}
	targets := make([]divisionTarget, 0, len(byDivision))
	for _, value := range byDivision {
		targets = append(targets, *value)
	}
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].Total == targets[j].Total {
			return targets[i].Name < targets[j].Name
		}
		return targets[i].Total > targets[j].Total
	})
	var sourceAsOf *time.Time
	_ = api.db.QueryRow(r.Context(), `SELECT max(tanggal_data_sumber) FROM batch_impor WHERE sistem_sumber='SPARTA' AND status='APPLIED'`).Scan(&sourceAsOf)
	writeJSON(w, 200, map[string]any{
		"year": 2026, "sourceAsOf": sourceAsOf, "total": total, "monthly": monthly,
		"divisions": topItems(divisions, 0), "distinctCustomers": len(customers),
		"distinctInstruments": len(instruments), "topCustomers": topItems(externalCustomers, 8),
		"externalDistinctCustomers": len(externalCustomers), "customerClassification": classification,
		"customerRankingBasis": "Sertifikat berkode pelanggan E; internal/antarlaboratorium dan belum terklasifikasi tidak masuk peringkat. Denominator komposisi tetap seluruh sertifikat pada periode dan cakupan yang sama.",
		"topInstruments":       topItems(instruments, 8), "statuses": topItems(statuses, 0),
		"durationBuckets": []insightItem{{"0–30 hari", durationBuckets["0–30 hari"]}, {"31–60 hari", durationBuckets["31–60 hari"]}, {"61–90 hari", durationBuckets["61–90 hari"]}, {"91–180 hari", durationBuckets["91–180 hari"]}, {">180 hari", durationBuckets[">180 hari"]}},
		"medianDays":      median, "targetKnown": targetKnown, "onTime": onTime,
		"late": targetKnown - onTime, "targetByDivision": targets,
		"surveyFilled": surveyFilled,
	})
}

func (api *spartaAPI) insightRecords(w http.ResponseWriter, r *http.Request) {
	serveRecordPage(w, r, api.readInsightRecords)
}

func (api *spartaAPI) readInsightRecords(r *http.Request, scan *tableScan) (any, int, error) {
	if _, err := api.currentUser(r.Context(), r); err != nil {
		return nil, http.StatusUnauthorized, errors.New("Silakan masuk")
	}
	query := r.URL.Query()
	dimension, value := query.Get("dimension"), query.Get("value")
	if len(value) > 200 || len(query.Get("q")) > 120 {
		return nil, 400, errors.New("Filter terlalu panjang")
	}
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 || page > 10000 {
		page = 1
	}
	pageSize := recordPageSize(r)
	args := []any{}
	where := []string{"f.tanggal_pengesahan BETWEEN DATE '2026-01-01' AND DATE '2026-12-31'"}
	if query.Get("chartId") == "sparta-customers" || dimension == "customer" || query.Get("externalOnly") == "true" {
		where = append(where, "f.kode_relasi_pelanggan='E'")
	}
	if query.Get("chartId") == "sparta-customers" || dimension == "customer" {
		where = append(where, "BTRIM(COALESCE(r.data_mentah->>'Kantor Pelanggan','')) NOT IN ('','-')")
	}
	add := func(condition string, arg any) {
		args = append(args, arg)
		where = append(where, fmt.Sprintf(condition, len(args)))
	}
	if field := api.reportField(r); field != "" {
		add("f.bidang_pengukuran=$%d", field)
	}
	if code := directorateScope(r.Context()); code != "" {
		add(certificateDirectorateSQL("f")+"=$%d", code)
	}
	switch dimension {
	case "all":
	case "month":
		month, err := strconv.Atoi(value)
		if err != nil || month < 1 || month > 12 {
			return nil, 400, errors.New("Bulan tidak valid")
		}
		add("EXTRACT(MONTH FROM f.tanggal_pengesahan)::int=$%d", month)
	case "division":
		add("f.bidang_pengukuran=$%d", value)
	case "instrument":
		add("CASE WHEN BTRIM(COALESCE(r.data_mentah->>'Alat Pelanggan','')) IN ('','-') THEN 'Tidak tercatat' ELSE BTRIM(r.data_mentah->>'Alat Pelanggan') END=$%d", value)
	case "customer":
		add("CASE WHEN BTRIM(COALESCE(r.data_mentah->>'Kantor Pelanggan','')) IN ('','-') THEN 'Tidak tercatat' ELSE BTRIM(r.data_mentah->>'Kantor Pelanggan') END=$%d", value)
	case "status":
		add("f.teks_status_alur=$%d", value)
	case "duration":
		switch value {
		case "0–30 hari":
			where = append(where, "f.tanggal_pengesahan-f.tanggal_daftar BETWEEN 0 AND 30")
		case "31–60 hari":
			where = append(where, "f.tanggal_pengesahan-f.tanggal_daftar BETWEEN 31 AND 60")
		case "61–90 hari":
			where = append(where, "f.tanggal_pengesahan-f.tanggal_daftar BETWEEN 61 AND 90")
		case "91–180 hari":
			where = append(where, "f.tanggal_pengesahan-f.tanggal_daftar BETWEEN 91 AND 180")
		case ">180 hari":
			where = append(where, "f.tanggal_pengesahan-f.tanggal_daftar > 180")
		default:
			return nil, 400, errors.New("Rentang tidak valid")
		}
	case "target":
		switch value {
		case "tepat":
			where = append(where, "f.tanggal_pengesahan<=NULLIF(r.data_mentah->>'Tgl target selesai','')::date")
		case "lewat":
			where = append(where, "f.tanggal_pengesahan>NULLIF(r.data_mentah->>'Tgl target selesai','')::date")
		default:
			return nil, 400, errors.New("Target tidak valid")
		}
	case "survey":
		switch value {
		case "terisi":
			where = append(where, "COALESCE(NULLIF(r.data_mentah->>'Tanggal Pengisian Survey',''),'')<>''")
		case "belum":
			where = append(where, "COALESCE(NULLIF(r.data_mentah->>'Tanggal Pengisian Survey',''),'')=''")
		default:
			return nil, 400, errors.New("Filter tidak valid")
		}
	default:
		return nil, 400, errors.New("Grafik tidak valid")
	}
	if q := strings.TrimSpace(query.Get("q")); q != "" {
		q = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
		add(`(f.nomor_sertifikat ILIKE $%d OR f.nomor_pesanan ILIKE $%[1]d OR r.data_mentah->>'Kantor Pelanggan' ILIKE $%[1]d OR r.data_mentah->>'Alat Pelanggan' ILIKE $%[1]d)`, "%"+q+"%")
	}
	filter := strings.Join(where, " AND ")
	from := ` FROM fakta_sertifikat f JOIN baris_impor r ON r.id=f.baris_impor_id WHERE ` + filter
	var total int
	if scan == nil {
		if err := api.db.QueryRow(r.Context(), `SELECT count(*)::int`+from, args...).Scan(&total); err != nil {
			return nil, 503, errors.New("Data belum tersedia")
		}
	}
	args = append(args, scan.limit(pageSize), (page-1)*pageSize)
	rows, err := api.db.Query(r.Context(), `SELECT f.nomor_sertifikat, f.nomor_pesanan, f.bidang_pengukuran,
		COALESCE(r.data_mentah->>'Kantor Pelanggan',''), COALESCE(r.data_mentah->>'Alat Pelanggan',''),
		COALESCE(r.data_mentah->>'Merk',''), COALESCE(r.data_mentah->>'Model',''),
		f.tanggal_daftar, f.tanggal_pengesahan, NULLIF(r.data_mentah->>'Tgl target selesai','')::date,
		f.teks_status_alur, r.nomor_baris_sumber, f.tanggal_pengesahan-f.tanggal_daftar,
		COALESCE(NULLIF(r.data_mentah->>'Tanggal Pengisian Survey',''),'') <> '',
		COALESCE(f.kode_relasi_pelanggan,'')`+from+
		fmt.Sprintf(` ORDER BY f.tanggal_pengesahan DESC, f.nomor_sertifikat DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 503, errors.New("Data belum tersedia")
	}
	defer rows.Close()
	type record struct {
		Certificate  string     `json:"certificate"`
		Order        string     `json:"order"`
		Division     string     `json:"division"`
		Customer     string     `json:"customer"`
		Instrument   string     `json:"instrument"`
		Brand        string     `json:"brand"`
		Model        string     `json:"model"`
		Registered   time.Time  `json:"registered"`
		Authorized   time.Time  `json:"authorized"`
		Target       *time.Time `json:"target"`
		Status       string     `json:"status"`
		SourceRow    int        `json:"sourceRow"`
		DurationDays int        `json:"durationDays"`
		SurveyFilled bool       `json:"surveyFilled"`
		Relation     string     `json:"relation"`
	}
	records := []record{}
	for rows.Next() {
		var item record
		if err := rows.Scan(&item.Certificate, &item.Order, &item.Division, &item.Customer,
			&item.Instrument, &item.Brand, &item.Model, &item.Registered, &item.Authorized,
			&item.Target, &item.Status, &item.SourceRow, &item.DurationDays, &item.SurveyFilled, &item.Relation); err != nil {
			return nil, 503, errors.New("Data belum tersedia")
		}
		if scan != nil {
			var target any
			if item.Target != nil {
				target = item.Target.Format(time.RFC3339Nano)
			}
			scan.add(map[string]any{
				"certificate": item.Certificate, "order": item.Order, "division": item.Division,
				"customer": item.Customer, "instrument": item.Instrument, "brand": item.Brand,
				"model": item.Model, "registered": item.Registered.Format(time.RFC3339Nano), "authorized": item.Authorized.Format(time.RFC3339Nano),
				"target": target, "status": item.Status, "sourceRow": item.SourceRow,
				"durationDays": item.DurationDays, "surveyFilled": item.SurveyFilled, "relation": item.Relation,
			})
		} else {
			records = append(records, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Data belum tersedia")
	}
	return map[string]any{"total": total, "page": page, "pageSize": pageSize, "records": records}, http.StatusOK, nil
}
