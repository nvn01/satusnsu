package portal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Only the in-process table adapter can request the complete source selection.
// Public pageSize values never activate this mode.
type completeTableKey struct{}

const completeTableLimit = 100000

func recordPageSize(r *http.Request) int {
	if complete, _ := r.Context().Value(completeTableKey{}).(bool); complete {
		return completeTableLimit
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	switch size {
	case 5, 10, 25, 50, 100:
		return size
	default:
		return 10
	}
}

type tableColumn struct {
	Label string `json:"label"`
	Type  string `json:"type"`
}

type tableRow struct {
	ID               string                    `json:"id"`
	Cells            []any                     `json:"cells"`
	Details          []mrqField                `json:"details"`
	SourceTable      string                    `json:"sourceTable"`
	SourceID         string                    `json:"sourceId"`
	Date             string                    `json:"-"`
	Groups           map[string]string         `json:"-"`
	MultiGroups      map[string][]string       `json:"-"`
	Postponement     *postponementEventContext `json:"postponement,omitempty"`
	ServiceStandards *serviceStandardOrder     `json:"serviceStandards,omitempty"`
}

type tableMetric struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit,omitempty"`
}

type tablePoint struct {
	Label     string  `json:"label"`
	Value     float64 `json:"value"`
	Remainder bool    `json:"remainder,omitempty"`
	Color     string  `json:"color,omitempty"`
	Missing   bool    `json:"missing,omitempty"`
	Attention string  `json:"attention,omitempty"`
}

type tableSeries struct {
	Label   string    `json:"label"`
	Color   string    `json:"color"`
	Values  []float64 `json:"values"`
	Missing []bool    `json:"missing,omitempty"`
}

type tableChart struct {
	Title           string                `json:"title"`
	Group           string                `json:"group"`
	GroupLabel      string                `json:"groupLabel"`
	ValueLabel      string                `json:"valueLabel"`
	Type            string                `json:"type"`
	Currency        bool                  `json:"currency"`
	Points          []tablePoint          `json:"points"`
	Series          []tableSeries         `json:"series,omitempty"`
	SeriesGroup     string                `json:"seriesGroup,omitempty"`
	RecordCount     int                   `json:"recordCount,omitempty"`
	RecordUnit      string                `json:"recordUnit,omitempty"`
	Percentage      bool                  `json:"percentage,omitempty"`
	MonthOfYear     bool                  `json:"-"`
	RequestOutcomes bool                  `json:"requestOutcomes,omitempty"`
	Overlapping     bool                  `json:"overlapping,omitempty"`
	Scores          []surveyQuestionScore `json:"scores,omitempty"`
}

type tableData struct {
	Title                   string                    `json:"title"`
	SourceLabel             string                    `json:"sourceLabel,omitempty"`
	ReportingDirectorate    string                    `json:"reportingDirectorate,omitempty"`
	GrainNote               string                    `json:"grainNote,omitempty"`
	CustomerReview          *customerReview           `json:"customerReview,omitempty"`
	Period                  *tablePeriod              `json:"period,omitempty"`
	DateLabel               string                    `json:"dateLabel"`
	Columns                 []tableColumn             `json:"columns"`
	Records                 []tableRow                `json:"records"`
	Total                   int                       `json:"total"`
	SourceTotal             int                       `json:"sourceTotal"`
	Page                    int                       `json:"page"`
	PageSize                int                       `json:"pageSize"`
	Metrics                 []tableMetric             `json:"metrics"`
	Chart                   tableChart                `json:"chart"`
	NativeChartType         string                    `json:"nativeChartType,omitempty"`
	Presentations           []tablePresentation       `json:"presentations,omitempty"`
	Groups                  []string                  `json:"groups"`
	Undated                 int                       `json:"undated"`
	AmountCol               int                       `json:"-"`
	WeightCol               *int                      `json:"-"`
	DateCol                 int                       `json:"-"`
	Query                   url.Values                `json:"-"`
	CategoryFilter          *tableCategoryFilter      `json:"categoryFilter,omitempty"`
	Facets                  []tableFacet              `json:"facets"`
	NumericFilters          []tableNumericFilter      `json:"numericFilters"`
	FacetLabels             []string                  `json:"-"`
	NumericLabels           []string                  `json:"-"`
	OutcomeContext          *requestOutcomeContext    `json:"outcomeContext,omitempty"`
	PostponementReview      *postponementReview       `json:"postponementReview,omitempty"`
	ServiceStageReview      *serviceStageReview       `json:"serviceStageReview,omitempty"`
	ServiceTimingReview     *serviceTimingReview      `json:"serviceTimingReview,omitempty"`
	ServiceStandardReview   *serviceStandardReview    `json:"serviceStandardReview,omitempty"`
	ServiceBacklogReview    *serviceBacklogReview     `json:"serviceBacklogReview,omitempty"`
	ServiceOperationsReview *serviceOperationsReview  `json:"serviceOperationsReview,omitempty"`
	PostponementExecutors   []postponementPersonCount `json:"postponementExecutors,omitempty"`
	MaintenanceReview       *maintenanceReview        `json:"maintenanceReview,omitempty"`
	BudgetReview            *budgetReview             `json:"budgetReview,omitempty"`
	QuarterCoverage         []quarterCoverage         `json:"quarterCoverage,omitempty"`
}

type tableSourceResponse struct {
	Total   int              `json:"total"`
	Columns []string         `json:"columns"`
	Records []map[string]any `json:"records"`
}

type tableResponseBuffer struct {
	bytes.Buffer
	header http.Header
	status int
}

func (w *tableResponseBuffer) Header() http.Header  { return w.header }
func (w *tableResponseBuffer) WriteHeader(code int) { w.status = code }

func textValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

var tableDivisionNames = map[string]string{
	"massa": "Massa", "panjang": "Panjang", "suhu": "Suhu",
	"akustik": "Akustik dan Vibrasi", "waktu&frekuensi": "Waktu dan Frekuensi",
	"kelistrikan": "Kelistrikan", "radiasipengion": "Radiasi Pengion", "pr": "PR", "metkim": "Metkim",
	"biologi": "Biologi",
}

func tableDay(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 10 {
		if _, err := time.Parse("2006-01-02", value[:10]); err == nil {
			return value[:10]
		}
	}
	return ""
}

func tableNumber(value any) float64 {
	// Aggregations treat absent normalized cells as an empty summand. Table
	// normalization and exports use availability-aware tableNumericValue instead.
	if number, available := parseTableNumber(value); available {
		return number
	}
	return 0
}

func tableColumnType(label string) string {
	lower := strings.ToLower(label)
	if strings.HasPrefix(lower, "tanggal ") || strings.HasPrefix(lower, "tgl ") || lower == "disahkan" || lower == "target selesai" || lower == "target lama" || lower == "target baru" {
		return "date"
	}
	if label == "Nilai Tagihan" || label == "Harga Final" {
		return "currency"
	}
	if label == "Durasi (hari)" || label == "Revisi Ke" || label == "Tagihan Ke" {
		return "number"
	}
	return "text"
}

// Reuse each existing source selector, including its application access checks,
// source cutoffs, validated joins and chart filters. Table filters/paging happen
// once after normalization so table totals and both exports use the same rows.
func (api *spartaAPI) loadTable(r *http.Request) (*tableData, int, error) {
	query := r.URL.Query()
	if err := validateCustomerTypeFilter(query); err != nil {
		return nil, http.StatusBadRequest, err
	}
	if strings.Contains(query.Get("year"), ",") {
		query.Set("years", query.Get("year"))
		query.Set("year", "0")
		copyRequest := r.Clone(r.Context())
		copyURL := *r.URL
		copyURL.RawQuery = query.Encode()
		copyRequest.URL = &copyURL
		return api.loadTable(copyRequest)
	}
	if err := validateTableYears(query); err != nil {
		return nil, 400, err
	}
	if len(query.Get("q")) > 120 || len(query.Get("group")) > 120 || len(query.Get("category")) > 120 {
		return nil, 400, errors.New("Pencarian terlalu panjang")
	}
	from, to := query.Get("from"), query.Get("to")
	for _, value := range []string{from, to} {
		if value != "" && tableDay(value) != value {
			return nil, 400, errors.New("Tanggal tidak valid")
		}
	}
	if from != "" && to != "" && to < from {
		return nil, 400, errors.New("Rentang tanggal tidak valid")
	}
	contract, hasContract, err := resolveDashboardChart(query)
	if err != nil {
		return nil, 400, err
	}
	if query.Get("metric") == "comparison" {
		if !hasContract || query.Get("chartId") != "mrq-comparison" {
			return nil, 400, errors.New("Perbandingan membutuhkan dua sumber MRQ")
		}
		return api.loadComparisonTable(r)
	}
	view := query.Get("view")
	if hasContract && (view == "cmc" || view == "budget-outputs") {
		return nil, 400, errors.New("Diagram tidak sesuai sumber tabel")
	}
	if view == "cmc" {
		return api.loadCmcSourceTable(r)
	}
	if view == "budget-outputs" {
		return api.loadBudgetSourceTable(r)
	}
	if directorateScope(r.Context()) == "SNSU_TK" && (view == "mrb" && !isPNBPMetric(query.Get("metric")) || view == "mrq") {
		return nil, 403, errors.New("Sumber MRB tidak tersedia untuk cakupan TK")
	}
	if view == "mrb" {
		if hasContract {
			return nil, 400, errors.New("Diagram tidak sesuai sumber tabel")
		}
		return api.loadMrbTable(r)
	}
	if view == "recap" || view == "services" || view == "deadlines" || view == "delays" || view == "survey" {
		if hasContract {
			return nil, 400, errors.New("Diagram tidak sesuai sumber tabel")
		}
		return api.loadExplorationTable(r)
	}
	var handler http.HandlerFunc
	switch view {
	case "history":
		handler = api.certificateRecords
		if isServiceCertificateSource(query) {
			handler = api.serviceCertificateRecords
		}
	case "sparta":
		handler = api.insightRecords
	case "activities":
		handler = api.activityRecords
	case "validated":
		handler = api.validatedActivityRecords
		if isServiceRevisionSource(query) {
			handler = api.serviceRevisionRecords
		}
	case "mrq":
		handler = api.mrqDashboardRecords
	default:
		return nil, 400, errors.New("Tabel tidak valid")
	}
	sourceRequest := r.Clone(context.WithValue(r.Context(), completeTableKey{}, true))
	copyURL := *r.URL
	sourceRequest.URL = &copyURL
	sourceQuery := sourceRequest.URL.Query()
	sourceQuery.Set("page", "1")
	sourceQuery.Set("q", "")
	sourceRequest.URL.RawQuery = sourceQuery.Encode()
	response := &tableResponseBuffer{header: make(http.Header), status: http.StatusOK}
	handler(response, sourceRequest)
	if response.status != http.StatusOK {
		var body struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(response.Bytes(), &body)
		if body.Error == "" {
			body.Error = "Data tabel belum tersedia"
		}
		return nil, response.status, errors.New(body.Error)
	}
	var source tableSourceResponse
	if err := json.Unmarshal(response.Bytes(), &source); err != nil {
		return nil, 503, errors.New("Data tabel belum tersedia")
	}
	if source.Total != len(source.Records) {
		return nil, 503, errors.New("Data terlalu besar untuk ekspor lengkap; persempit filter grafik")
	}
	data := normalizeTable(view, query, source)
	if err := filterTableSourceYear(data, query); err != nil {
		return nil, http.StatusBadRequest, err
	}
	if hasContract && contract.Group == "Tahun" && view != "history" {
		data.Groups = append(data.Groups, "Tahun")
		for i := range data.Records {
			if data.Records[i].Date != "" {
				data.Records[i].Groups["Tahun"] = data.Records[i].Date[:4]
			}
		}
	}
	if hasContract && contract.Group == "Ringkasan" {
		data.Groups = append(data.Groups, "Ringkasan")
		for i := range data.Records {
			data.Records[i].Groups["Ringkasan"] = "Tanggal survei"
		}
	}
	if hasContract {
		normalizeDashboardChartPeriod(data, contract)
	}
	if err := filterTableCustomerType(data, query); err != nil {
		return nil, http.StatusBadRequest, err
	}
	data.SourceTotal = len(data.Records)
	configureTablePeriod(data, query)
	if data.Period != nil && hasContract && !isServiceRevisionSource(query) && (contract.View == "sparta" && contract.Period == "month" || contract.View == "validated" && contract.Period == "quarter") {
		cutoff, err := api.certificateSourceCutoff(r.Context())
		if err != nil {
			return nil, 503, errors.New("Cakupan data sumber belum dapat dimuat")
		}
		data.Period.Cutoff = cutoff
	}
	configureTableFilters(data, query)
	buildTableFilterOptions(data)
	if view == "sparta" {
		buildSpartaChartFacets(data)
	}
	if err := filterTableCategory(data, query.Get("category")); err != nil {
		return nil, 400, err
	}
	if err := filterTableFacets(data, query); err != nil {
		return nil, 400, err
	}
	filterTable(data, query.Get("q"), from, to)
	if err := selectTableRows(data, r); err != nil {
		return nil, 400, err
	}
	group := query.Get("group")
	if hasContract {
		group = contract.Group
	}
	if group == "" {
		group = data.Groups[0]
	}
	validGroup := false
	for _, name := range data.Groups {
		if name == group {
			validGroup = true
		}
	}
	if !validGroup {
		return nil, 400, errors.New("Kelompok diagram tidak valid")
	}
	data.Chart = buildTableChart(data, group)
	if hasContract {
		applyDashboardChart(data, query, contract)
	} else if err := configureTableChart(data, query); err != nil {
		return nil, 400, err
	}
	data.Metrics = tableInsightMetrics(data, query)
	configureTableYearComparison(data, query)
	if isServiceRevisionSource(query) {
		configureServiceRevisionChart(data)
	}
	if view == "history" && hasContract && query.Get("chartId") == "history-quarters" {
		var coverage map[string]certificateYearCoverage
		if isServiceCertificateSource(query) {
			coverage = serviceCertificateQuarterCoverage(data.Records)
		} else {
			var coverageErr error
			coverage, coverageErr = api.certificateQuarterCoverage(r.Context(), api.reportField(r))
			if coverageErr != nil {
				return nil, 503, errors.New("Cakupan triwulan sertifikat belum dapat dimuat")
			}
			coverage = customerTypeQuarterCoverage(data, query, coverage)
		}
		configureCertificateQuarterChart(data, query, coverage)
	}
	data.Query = query
	return data, http.StatusOK, nil
}

func normalizeTable(view string, query url.Values, source tableSourceResponse) *tableData {
	data := &tableData{Records: make([]tableRow, 0, len(source.Records)), AmountCol: -1, DateCol: -1}
	serviceCertificates := view == "history" && isServiceCertificateSource(query)
	serviceRevisions := view == "validated" && isServiceRevisionSource(query)
	var labels []string
	var keys []string
	dateKey, primaryGroup := "", "Bulan"
	switch view {
	case "history":
		data.Title, data.DateLabel = "Sertifikat tahun "+query.Get("year"), "Tanggal pengesahan"
		data.SourceLabel = "Riwayat sertifikat database · rekap historis dan ekspor SPARTA"
		data.GrainNote = "Satu baris per nomor sertifikat yang tersimpan di fakta_sertifikat. Cakupan berbeda dari rekap Biologi dan snapshot SQL SPARTA; total sumber tersebut tidak dijumlahkan. Bulan tanpa catatan bukan bukti nihil layanan."
		if query.Get("year") == "0" {
			data.Title = "Riwayat sertifikat seluruh tahun"
		}
		labels = []string{"No. Sertifikat", "No. Order", "Bidang", "Direktorat", "Jenis Pelanggan", "Nama Pemilik", "Tanggal Pengesahan"}
		keys = []string{"certificate", "order", "field", "directorate", "relation", "owner", "authorized"}
		if serviceCertificates {
			data.SourceLabel = "SPARTA · data layanan terpadu"
			data.GrainNote = "Satu baris per nomor sertifikat unik. Tahun mengikuti tanggal pengesahan yang tercatat. Asal pelanggan mengikuti catatan yang cocok dengan sertifikat dan permohonannya."
			labels = append(labels, "ID Permohonan", "Tanggal Daftar", "Status SPARTA")
			keys = append(keys, "requestId", "registered", "status")
		}
		dateKey = "authorized"
	case "sparta":
		data.Title, data.DateLabel = "Sertifikat SPARTA 2026", "Tanggal pengesahan"
		if query.Get("chartId") == "sparta-customers" || query.Get("dimension") == "customer" {
			data.Title = "Kantor pelanggan eksternal · sertifikat 2026"
			data.GrainNote = "Satu baris per sertifikat berkode pelanggan E. Internal/antarlaboratorium dan klasifikasi kosong tidak masuk peringkat; total layanan keseluruhan tetap mencakupnya. Nama kantor mengikuti sumber."
		}
		labels = []string{"No. Sertifikat", "No. Order", "Bidang", "Kantor Pelanggan", "Alat Pelanggan", "Tanggal Pengesahan", "Durasi (hari)"}
		keys = []string{"certificate", "order", "division", "customer", "instrument", "authorized", "durationDays"}
		dateKey, primaryGroup = "authorized", "Bidang"
	case "activities":
		definition := activityDefinitions[query.Get("kind")]
		data.Title, data.DateLabel, labels, dateKey = definition.Title, definition.DateKey, source.Columns, definition.DateKey
	case "validated":
		data.Title, data.DateLabel = "Aktivitas layanan tervalidasi", "Tanggal kejadian"
		labels = []string{"No. Sertifikat", "No. Order", "Bidang", "Tanggal Kejadian", "Tanggal Pengesahan", "Nama Petugas", "Alasan"}
		keys = []string{"certificate", "order", "field", "eventDate", "authorized", "actor", "reason"}
		dateKey, primaryGroup = "eventDate", "Triwulan"
		if query.Get("kind") == "revisi" {
			data.Title = "Revisi sertifikat · tanggal aktivitas"
			data.GrainNote = "Satu baris per aktivitas revisi bertanggal pada tahun pilihan. Sertifikat asal dapat disahkan pada tahun sebelumnya; tanggal/tahun yang belum diketahui tetap kosong atau ditandai. Jumlah aktivitas berbeda dari jumlah sertifikat unik dan bukan tingkat kesalahan."
			labels = append(labels, "Tahun Pengesahan Asal")
			keys = append(keys, "authorizationYear")
		}
		if serviceRevisions {
			data.SourceLabel = "SPARTA · riwayat revisi terpadu"
			data.GrainNote = "Satu baris per kejadian revisi pada permohonan yang tertaut. Tahun mengikuti tanggal revisi. Revisi berulang pada sertifikat yang sama dihitung sebagai kejadian tersendiri. Tanggal pengesahan mengikuti data layanan."
			labels = append(labels, "ID Revisi", "ID Permohonan", "Tabel Revisi Sumber", "ID Revisi Sumber", "Tanggal Pengesahan pada Catatan Revisi", "Revisi Ke", "Persetujuan Direktur")
			keys = append(keys, "id", "requestId", "sourceSheet", "sourceRow", "revisionAuthorized", "sourceRevisionNumber", "approval")
		}
	case "mrq":
		labels = source.Columns
		primaryGroup = "Sublingkup"
		switch query.Get("metric") {
		case "requests", "insitu":
			data.Title, data.DateLabel = "Permohonan MRQ 2026", "Tanggal daftar"
		case "certificates":
			data.Title, data.DateLabel = "Sertifikat MRQ 2026", "Tanggal pengesahan"
		case "pnbp":
			data.Title, data.DateLabel = "Tagihan dibayar MRQ 2026", "Tanggal bayar"
		case "executor", "supervisor":
			data.Title, data.DateLabel, primaryGroup = "Aktivitas petugas MRQ 2026", "Tanggal kegiatan", "Nama Petugas"
		}
	}
	for i, label := range labels {
		kind := tableColumnType(label)
		if view == "activities" && label == dateKey {
			kind = "date"
			data.DateCol = i
		}
		data.Columns = append(data.Columns, tableColumn{label, kind})
		if kind == "currency" {
			data.AmountCol = i
		}
		if strings.EqualFold(strings.ReplaceAll(label, "Tgl ", "Tanggal "), data.DateLabel) {
			data.DateCol = i
		}
	}
	// MRQ, unified certificates and revisions carry their own source IDs.
	// Only legacy rows need content hashes and duplicate occurrence numbers.
	nativeID := view == "mrq" || serviceCertificates || serviceRevisions
	var occurrences map[[32]byte]int
	if !nativeID {
		occurrences = make(map[[32]byte]int, len(source.Records))
	}
	for _, record := range source.Records {
		row := tableRow{Details: []mrqField{}, Groups: make(map[string]string, len(labels)+3)}
		if !nativeID {
			encoded, _ := json.Marshal(record)
			identity := sha256.Sum256(encoded)
			occurrences[identity]++
			row.ID = fmt.Sprintf("%s:%x:%d", view, identity, occurrences[identity])
		}
		fields := record
		if view == "activities" {
			fields, _ = record["fields"].(map[string]any)
		}
		if view == "mrq" {
			row.ID, row.SourceTable, row.SourceID = textValue(record["id"]), textValue(record["sourceTable"]), textValue(record["sourceId"])
			cells, _ := record["cells"].([]any)
			row.Cells = append(row.Cells, cells...)
			details, _ := record["details"].([]any)
			for _, raw := range details {
				field, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				row.Details = append(row.Details, mrqField{Label: textValue(field["label"]), Value: textValue(field["value"])})
			}
		} else {
			row.Cells = make([]any, 0, len(labels))
			row.Details = make([]mrqField, 0, len(labels))
			for i, label := range labels {
				key := label
				if len(keys) > i {
					key = keys[i]
				}
				value := fields[key]
				if label == "Bidang" {
					if name, ok := tableDivisionNames[textValue(value)]; ok {
						value = name
					}
				}
				if label == "Jenis Pelanggan" {
					value = mrqRelationLabel(textValue(value))
				}
				if label == "Tahun Pengesahan Asal" && textValue(value) == "unknown" {
					value = "Belum diketahui"
				}
				row.Cells = append(row.Cells, value)
			}
			row.Date = tableDay(textValue(fields[dateKey]))
			row.SourceID = textValue(record["sourceRow"])
			row.SourceTable = "baris_impor"
			if view == "history" {
				row.SourceTable, row.SourceID = "fakta_sertifikat", textValue(record["certificate"])
				if serviceCertificates {
					row.SourceTable, row.SourceID = "permohonan_layanan", textValue(record["requestId"])
					row.ID = "certificate:" + row.SourceID
				}
			}
			if view == "validated" {
				row.SourceTable = "aktivitas_layanan"
				if serviceRevisions {
					row.SourceID = textValue(record["id"])
					row.ID = "revision:" + row.SourceID
				}
			}
			if view == "sparta" {
				row.Details = append(row.Details, mrqField{Label: "Jenis Pelanggan", Value: mrqRelationLabel(textValue(record["relation"]))})
				for _, extra := range []struct{ label, key string }{{"Merek", "brand"}, {"Model", "model"}, {"Tanggal Daftar", "registered"}, {"Target Selesai", "target"}, {"Status SPARTA", "status"}} {
					value := textValue(record[extra.key])
					if day := tableDay(value); day != "" {
						value = day
					}
					row.Details = append(row.Details, mrqField{Label: extra.label, Value: value})
					row.Groups[extra.label] = value
				}
				duration := tableNumber(record["durationDays"])
				bucket := ">180 hari"
				switch {
				case duration <= 30:
					bucket = "0–30 hari"
				case duration <= 60:
					bucket = "31–60 hari"
				case duration <= 90:
					bucket = "61–90 hari"
				case duration <= 180:
					bucket = "91–180 hari"
				}
				row.Groups["Rentang durasi"] = bucket
				target := tableDay(textValue(record["target"]))
				row.Groups["Target selesai"] = "Tanpa target"
				if target != "" {
					if row.Date <= target {
						row.Groups["Target selesai"] = "Sesuai target"
					} else {
						row.Groups["Target selesai"] = "Melewati target"
					}
				}
				row.Groups["Kepatuhan target"] = row.Groups["Target selesai"]
				row.Details = append(row.Details, mrqField{Label: "Kepatuhan target", Value: row.Groups["Kepatuhan target"]})
				row.Groups["Kelengkapan survei"] = "Belum terisi"
				if filled, _ := record["surveyFilled"].(bool); filled {
					row.Groups["Kelengkapan survei"] = "Terisi"
				}
				row.Details = append(row.Details, mrqField{Label: "Kelengkapan survei", Value: row.Groups["Kelengkapan survei"]})
			}
			if view == "validated" {
				row.Details = append(row.Details, mrqField{Label: "Lembar Sumber", Value: textValue(record["sourceSheet"])})
			}
		}
		for i, column := range data.Columns {
			if i >= len(row.Cells) {
				row.Cells = append(row.Cells, nil)
			}
			if column.Type == "date" {
				row.Cells[i] = tableDay(textValue(row.Cells[i]))
			}
			if column.Type == "currency" || column.Type == "number" {
				original := row.Cells[i]
				row.Cells[i] = tableNumericValue(original)
				if column.Type == "currency" {
					if source, ok := original.(string); ok && strings.TrimSpace(source) != "" {
						row.Details = append(row.Details, mrqField{Label: column.Label + " (teks sumber)", Value: source})
					}
				}
				if row.Cells[i] == nil && original != nil && strings.TrimSpace(textValue(original)) != "" && textValue(original) != "–" {
					row.Details = append(row.Details, mrqField{Label: column.Label + " (keterangan)", Value: "Nilai belum dapat dibaca dari sumber"})
				}
			}
			if view == "mrq" && i == data.DateCol {
				row.Date = tableDay(textValue(row.Cells[i]))
			}
			text := textValue(row.Cells[i])
			row.Groups[column.Label] = text
			if view != "mrq" {
				row.Details = append(row.Details, mrqField{Label: column.Label, Value: text})
			}
		}
		row.Groups["Bulan"], row.Groups["Triwulan"] = "Tanpa tanggal", "Tanpa tanggal"
		if row.Date != "" {
			row.Groups["Bulan"] = row.Date[:7]
			month, _ := strconv.Atoi(row.Date[5:7])
			row.Groups["Triwulan"] = fmt.Sprintf("TW %d", (month-1)/3+1)
		}
		if view == "history" || serviceRevisions {
			row.Groups["Tahun"] = "Tanpa tanggal"
			if row.Date != "" {
				row.Groups["Tahun"] = row.Date[:4]
			}
		}
		data.Records = append(data.Records, row)
	}
	data.Groups = []string{primaryGroup}
	for _, group := range []string{"Bulan", "Triwulan", "Tahun", "Direktorat", "Bidang", "Sublingkup", "Jenis Pelanggan", "Kantor Pelanggan", "Pelanggan", "Nama Pemilik", "Alat Pelanggan", "Nama Petugas", "Nama Pelaksana", "Nama Penyelia", "Status", "Status SPARTA", "Provinsi", "Rentang durasi", "Target selesai"} {
		if group == primaryGroup {
			continue
		}
		available := group == "Bulan" || group == "Triwulan" || (view == "history" || serviceRevisions) && group == "Tahun" || view == "sparta" && (group == "Rentang durasi" || group == "Target selesai" || group == "Status SPARTA")
		for _, column := range data.Columns {
			if column.Label == group {
				available = true
			}
		}
		if available {
			data.Groups = append(data.Groups, group)
		}
	}
	return data
}

func filterTable(data *tableData, search, from, to string) {
	data.Undated = 0
	search = strings.ToLower(strings.TrimSpace(search))
	if search == "" && from == "" && to == "" {
		data.Total = len(data.Records)
		for i := range data.Records {
			if data.Records[i].Date == "" {
				data.Undated++
			}
		}
		return
	}
	filtered := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		if (from != "" || to != "") && (row.Date == "" || from != "" && row.Date < from || to != "" && row.Date > to) {
			continue
		}
		if search != "" {
			values := make([]string, 0, 2+len(row.Cells)+len(row.Details))
			values = append(values, row.SourceTable, row.SourceID)
			for _, cell := range row.Cells {
				values = append(values, textValue(cell))
			}
			for _, field := range row.Details {
				values = append(values, field.Value)
			}
			if !strings.Contains(strings.ToLower(strings.Join(values, " ")), search) {
				continue
			}
		}
		filtered = append(filtered, row)
		if row.Date == "" {
			data.Undated++
		}
	}
	data.Records, data.Total = filtered, len(filtered)
}

func buildTableChart(data *tableData, group string) tableChart {
	chart := tableChart{Title: data.Title + " · " + group, Group: group, GroupLabel: group, ValueLabel: "Jumlah baris", Type: "bar", Currency: data.AmountCol >= 0, Points: []tablePoint{}}
	if chart.Currency {
		chart.ValueLabel = "Nilai tagihan (Rp)"
	}
	if group == "Bulan" || group == "Triwulan" {
		chart.Type = "column"
	}
	if group == "Jenis Pelanggan" || group == "Target selesai" {
		chart.Type = "doughnut"
	}
	counts := map[string]float64{}
	for _, row := range data.Records {
		label := row.Groups[group]
		if strings.TrimSpace(label) == "" || label == "–" {
			label = "Tidak tercatat"
		}
		value := 1.0
		if data.WeightCol != nil {
			value = tableNumber(row.Cells[*data.WeightCol])
		}
		if chart.Currency {
			value = tableNumber(row.Cells[data.AmountCol])
		}
		counts[label] += value
	}
	for label, value := range counts {
		chart.Points = append(chart.Points, tablePoint{Label: label, Value: value})
	}
	sort.Slice(chart.Points, func(i, j int) bool {
		if group == "Bulan" || group == "Triwulan" || group == "Rentang durasi" {
			return chart.Points[i].Label < chart.Points[j].Label
		}
		if chart.Points[i].Value == chart.Points[j].Value {
			return chart.Points[i].Label < chart.Points[j].Label
		}
		return chart.Points[i].Value > chart.Points[j].Value
	})
	if len(chart.Points) > 12 && group != "Bulan" && group != "Triwulan" && group != "Provinsi" {
		other := tablePoint{Label: fmt.Sprintf("Kelompok lain (%d)", len(chart.Points)-12), Remainder: true}
		for _, point := range chart.Points[12:] {
			other.Value += point.Value
		}
		chart.Points = append(chart.Points[:12], other)
	}
	return chart
}

func tableMetrics(data *tableData) []tableMetric {
	rowLabel := "Total catatan"
	if strings.Contains(data.Title, "Sertifikat") {
		rowLabel = "Total sertifikat"
	}
	if strings.Contains(data.Title, "Permohonan") {
		rowLabel = "Total permohonan"
	}
	if data.AmountCol >= 0 {
		rowLabel = "Total tagihan"
	}
	metrics := []tableMetric{{Label: rowLabel, Value: float64(data.Total)}}
	for _, candidate := range []struct {
		label string
		keys  []string
	}{
		{"Order berbeda", []string{"No. Order"}},
		{"Petugas berbeda", []string{"Nama Petugas", "Nama Pelaksana", "Nama Penyelia"}},
		{"Pelanggan berbeda", []string{"Kantor Pelanggan", "Pelanggan", "Nama Pemilik"}},
		{"Bidang / sublingkup", []string{"Bidang", "Sublingkup"}},
	} {
		key := ""
		for _, option := range candidate.keys {
			for _, column := range data.Columns {
				if column.Label == option {
					key = option
					break
				}
			}
			if key != "" {
				break
			}
		}
		if key == "" {
			continue
		}
		values := map[string]bool{}
		for _, row := range data.Records {
			if value := strings.TrimSpace(row.Groups[key]); value != "" && value != "–" {
				values[value] = true
			}
		}
		label := candidate.label
		if key == "Nama Pemilik" {
			label = "Pemilik berbeda"
		}
		metrics = append(metrics, tableMetric{Label: label, Value: float64(len(values))})
		if len(metrics) == 3 {
			break
		}
	}
	if data.AmountCol >= 0 {
		var amount float64
		for _, row := range data.Records {
			amount += tableNumber(row.Cells[data.AmountCol])
		}
		metrics = append(metrics, tableMetric{Label: "Nilai tagihan sesuai filter", Value: amount, Unit: "IDR"})
	} else if len(metrics) < 4 {
		metrics = append(metrics, tableMetric{Label: "Memiliki tanggal", Value: float64(data.Total - data.Undated)})
	}
	return metrics
}

func (api *spartaAPI) tableView(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Get("projection") == "years" {
		api.serviceYears(w, r)
		return
	}
	r, _, err := prepareTableRequest(w, r, false)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	data, status, err := api.loadPresentedTable(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if r.URL.Query().Get("exportScope") != "" {
		w.Header().Set("X-Export-Filename", tableExportFilename(data, "png", time.Now()))
	}
	data.PageSize = recordPageSize(r)
	data.Page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	if data.Page < 1 {
		data.Page = 1
	}
	pages := max(1, (data.Total+data.PageSize-1)/data.PageSize)
	if data.Page > pages {
		data.Page = pages
	}
	start := (data.Page - 1) * data.PageSize
	end := min(start+data.PageSize, data.Total)
	data.Records = data.Records[start:end]
	writeJSON(w, http.StatusOK, data)
}
