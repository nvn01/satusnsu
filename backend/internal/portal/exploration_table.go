package portal

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

func newExplorationTable(title, dateLabel string, columns []tableColumn, groups []string) *tableData {
	return &tableData{Title: title, DateLabel: dateLabel, Columns: columns, Groups: groups, Records: []tableRow{}, AmountCol: -1, DateCol: -1}
}
func addExplorationRow(data *tableData, id, sourceTable, sourceID, day string, cells []any, extras map[string]string) {
	row := tableRow{ID: id, SourceTable: sourceTable, SourceID: sourceID, Date: day, Cells: cells, Details: []mrqField{}, Groups: map[string]string{}}
	for i, col := range data.Columns {
		row.Groups[col.Label] = textValue(cells[i])
		detail := textValue(cells[i])
		if cells[i] != nil && detail != "" {
			switch col.Type {
			case "currency":
				detail = mrqFormatRupiah(int64(tableNumber(cells[i])))
			case "number":
				detail = strconv.FormatFloat(tableNumber(cells[i]), 'f', -1, 64)
			}
		}
		row.Details = append(row.Details, mrqField{Label: col.Label, Value: detail})
	}
	keys := []string{}
	for k := range extras {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		row.Groups[k] = extras[k]
		row.Details = append(row.Details, mrqField{Label: k, Value: extras[k]})
	}
	row.Groups["Bulan"] = "Tanpa tanggal"
	if day != "" {
		row.Groups["Bulan"] = day[:7]
	}
	data.Records = append(data.Records, row)
}
func (api *spartaAPI) recapTable(r *http.Request) (*tableData, int, error) {
	q := r.URL.Query()
	year, field, err := explorationFilter(q, 2021, true)
	if err != nil {
		return nil, 400, err
	}
	mode := q.Get("snapshot")
	if mode != "" && mode != "july" && mode != "latest" {
		return nil, 400, errors.New("Snapshot tidak valid")
	}
	items, source, err := api.fetchRecap(r.Context(), mode)
	if err != nil {
		return nil, 503, errors.New("Sumber rekap belum dapat dimuat")
	}
	items = selectRecap(items, year, field)
	metric := q.Get("metric")
	title := fmt.Sprintf("Rekap2 · %s · %d · %s", explorationScopeName(r.Context(), field), year, source.Label)
	if year == 0 {
		title = fmt.Sprintf("Rekap2 · %s · semua tahun · %s", explorationScopeName(r.Context(), field), source.Label)
	}
	data, err := buildRecapTable(items, source, title, field, metric, q.Get("value"))
	if err != nil {
		return nil, 400, err
	}
	return data, 200, nil
}

func buildRecapTable(items []recapCertificate, source explorationSource, title, field, metric, value string) (*tableData, error) {
	data := newExplorationTable(title, "Tanggal pengesahan", []tableColumn{{"No. Sertifikat", "text"}, {"No. Order", "text"}, {"Nama Pemilik", "text"}, {"Bidang", "text"}, {"Instansi", "text"}, {"Kategori Instansi", "text"}, {"Tanggal Pengesahan", "date"}, {"Nilai Tagihan", "currency"}, {"Rentang Tagihan", "text"}}, []string{"Rentang Tagihan", "Bidang", "Instansi", "Kategori Instansi", "Nama Pemilik", "Bulan", "Tahun"})
	data.DateCol = 6
	switch metric {
	case "frequency", "contribution", "customers":
		data = newExplorationTable(title, "Tahun sertifikat (agregat pelanggan)", []tableColumn{{"Nama Pemilik", "text"}, {"Tahun", "text"}, {"Jumlah Sertifikat", "number"}, {"Nilai Tagihan", "currency"}, {"Kelompok Pelanggan", "text"}}, []string{"Kelompok Pelanggan", "Nama Pemilik", "Tahun"})
		data.GrainNote = "Satu baris adalah satu nama pelanggan dalam satu tahun. Nama yang sama pada tahun berbeda tetap menjadi baris terpisah."
		sourceTable := "agregat fakta_sertifikat"
		if source.Mode == "july" {
			sourceTable = "agregat baris_impor · Olahan"
		}
		for _, g := range recapCustomers(items, field) {
			bins := frequencyBins(field)
			v := float64(g.Count)
			if metric == "contribution" {
				bins = contributionBins(field)
				v = g.Amount
			}
			i := recapBinIndex(bins, v)
			label := "Nilai tidak positif / tidak tersedia"
			if i >= 0 {
				label = bins[i].Label
			}
			addExplorationRow(data, g.ID, sourceTable, g.ID, "", []any{g.Owner, strconv.Itoa(g.Year), float64(g.Count), g.Amount, label}, map[string]string{"Sertifikat pembentuk": strings.Join(g.Certificates, ", "), "Snapshot": source.Label})
		}
		if value == "amount" {
			data.AmountCol = 3
		}
	case "price", "government":
		for _, c := range items {
			if metric == "government" && !isRecapGovernment(c) {
				continue
			}
			label := "Tidak tersedia"
			var amount any
			if c.Amount != nil {
				amount = *c.Amount
				if i := recapBinIndex(certificatePriceBins(), *c.Amount); i >= 0 {
					label = certificatePriceBins()[i].Label
				}
			}
			sourceTable := "fakta_sertifikat"
			if source.Mode == "july" {
				sourceTable = "baris_impor · Olahan"
			}
			agency := c.Agency
			if agency == "" {
				agency = "Instansi belum diisi"
			}
			addExplorationRow(data, "certificate:"+c.ID, sourceTable, c.ID, tableDay(c.Date), []any{c.Certificate, c.Order, c.Owner, explorationFieldNames[c.Field], agency, c.Category, tableDay(c.Date), amount, label}, map[string]string{"Snapshot": source.Label, "Tahun": strconv.Itoa(c.Year)})
		}
		if value == "amount" {
			data.AmountCol = 7
		}
	default:
		return nil, errors.New("Metrik rekap tidak valid")
	}
	return data, nil
}
func (api *spartaAPI) serviceTable(r *http.Request) (*tableData, int, error) {
	q := r.URL.Query()
	year, field, err := explorationFilter(q, 2017, true)
	if err != nil {
		return nil, 400, err
	}
	metric := q.Get("metric")
	if isCustomerMetric(metric) {
		return api.customerTable(r, year, field)
	}
	if metric == backlogV2Metric {
		return api.serviceBacklogTable(r, year, field)
	}
	if metric == "service-standards" {
		return api.serviceStandardTable(r)
	}
	if metric == "service-stages" {
		return api.serviceStageTable(r)
	}
	if metric == serviceTimingMetric {
		return api.serviceTimingTable(r)
	}
	if metric == "operations" {
		return api.serviceOperationTable(r, year, field)
	}
	if metric == "service-parameters" {
		return api.serviceParameterTable(r, year, field)
	}
	if metric == "request-outcomes" {
		if q.Get("value") == "amount" || q.Get("kind") != "" && q.Get("kind") != "kalibrasi" {
			return nil, 400, errors.New("Analisis ini menghitung pendaftaran kalibrasi")
		}
		return api.requestOutcomeTable(r)
	}
	if metric == "materials" {
		data, err := api.materialTable(r.Context(), year, field)
		if err != nil {
			return nil, 503, errors.New("Sumber bahan acuan belum dapat dimuat")
		}
		if q.Get("value") == "amount" {
			data.AmountCol = 6
		}
		return data, 200, nil
	}
	if metric != "requests" && metric != "queue" && metric != "measurement" && metric != "up" && metric != "locations" {
		return nil, 400, errors.New("Metrik layanan tidak valid")
	}
	items, reference, err := api.fetchServiceRequests(r.Context())
	if err != nil {
		return nil, 503, errors.New("Sumber layanan belum dapat dimuat")
	}
	kind := q.Get("kind")
	if kind != "" {
		if _, ok := serviceKindNames[kind]; !ok {
			return nil, 400, errors.New("Jenis layanan tidak valid")
		}
	}
	items = selectServiceRequests(items, year, field, kind)
	if cohort := q.Get("cohort"); cohort != "" {
		if cohort != "registered" {
			return nil, 400, errors.New("Kohort permohonan tidak valid")
		}
		items = selectRegisteredServiceRequests(items)
	}
	items, err = api.selectServiceSubscope(r, items, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan sublingkup layanan belum dapat dimuat")
	}
	if metric == "locations" {
		return buildServiceLocationTable(items, "Lokasi permohonan kalibrasi · "+explorationScopeName(r.Context(), field)), 200, nil
	}
	data := buildServiceRequestTable(items, reference, metric, explorationScopeName(r.Context(), field))
	if metric == "requests" && field == "massa" {
		data.ServiceOperationsReview = summarizeServiceOperations(data)
	}
	if q.Get("subscope") != "" {
		data.GrainNote += " Sublingkup dan jenis pengukuran mengikuti pemetaan katalog kanonis yang sama dengan rekap layanan."
	}
	if q.Get("cohort") == "registered" {
		data.GrainNote += " Hanya permohonan bertanggal daftar yang masuk kohort ini; tahun sumber tanpa tanggal tidak menggantikannya."
	}
	return data, 200, nil
}

func buildServiceRequestTable(items []explorationRequest, reference, metric, scope string) *tableData {
	data := newExplorationTable("Permohonan layanan SPARTA · "+scope, "Tanggal daftar (bila tersedia)", []tableColumn{{"No. Order", "text"}, {"Jenis Layanan", "text"}, {"Bidang", "text"}, {"Direktorat", "text"}, {"Tahun Sumber", "text"}, {"Nama pada permohonan (sumber)", "text"}, {"Alat / Skema", "text"}, {"Parameter", "text"}, {"Status SPARTA", "text"}, {"Status Analitik", "text"}, {"Tanggal Daftar", "date"}, {"Umur Permohonan (hari)", "number"}, {"Kelompok Umur", "text"}, {"Lama Pengukuran (hari)", "number"}}, []string{"Jenis Layanan", "Bidang", "Direktorat", "Tahun Sumber", "Status SPARTA", "Status Analitik", "Kelompok Umur", "Bulan", "Alat / Skema", "Merek", "Model"})
	data.DateCol = 10
	data.SourceLabel = "SQL SPARTA · permohonan layanan aktif"
	data.GrainNote = "Satu baris adalah satu permohonan unik di aplikasi. Pasangan sumber yang terverifikasi memakai identitas yang sama. Nomor order kosong tetap disertakan; rincian yang belum tersedia tidak diterka. Riwayat di luar backup terbaru tetap disimpan dan statusnya belum tentu menggambarkan kondisi saat ini."
	for _, p := range items {
		if metric == "queue" && (p.Kind != "kalibrasi" || p.AnalyticalStatus != "diproses") {
			continue
		}
		if metric == "up" && p.Kind != "uji_profisiensi" {
			continue
		}
		var duration any
		days, valid := measurementDays(p)
		if p.Kind == "kalibrasi" && valid {
			duration = days
		}
		if metric == "measurement" && (p.Kind != "kalibrasi" || !valid) {
			continue
		}
		var age any
		ageLabel := "Bukan antrean kalibrasi"
		if p.Kind == "kalibrasi" && p.AnalyticalStatus == "diproses" {
			var value *float64
			ageLabel, value = requestAge(p, reference)
			if value != nil {
				age = *value
			}
		}
		yearLabel := "Tidak tercatat"
		if p.Year != 0 {
			yearLabel = strconv.Itoa(p.Year)
		}
		lab := explorationLabName(p.Field)
		instrument := p.Instrument
		if instrument == "" {
			instrument = p.Parameter
		}
		if instrument == "" {
			instrument = "Tidak tercatat"
		}
		coverage := "Riwayat tersimpan"
		if p.CurrentSnapshot {
			coverage = "Tercakup backup terbaru"
		}
		addExplorationRow(data, "request:"+p.ID, p.SourceTable, p.SourceID, p.Registered, []any{p.Order, serviceKindNames[p.Kind], lab, p.Directorate, yearLabel, p.Customer, instrument, p.Parameter, p.Status, requestStatusNames[p.AnalyticalStatus], p.Registered, age, ageLabel, duration}, map[string]string{"ID Permohonan": p.ID, "No. Registrasi": p.Registration, "Merek": p.Manufacturer, "Model": p.Model, "Nomor Seri": p.Serial, "No. Sertifikat Sumber": p.Certificate, "Tanggal Pengesahan Sumber": p.CertificateDate, "Acuan umur": reference, "Alamat pelanggan (sumber)": p.Address, "Tanggal Mulai Pengukuran": p.Started, "Tanggal Selesai Pengukuran": p.Finished, "Tanggal Selesai Laporan": p.Reported, "Tanggal Verifikasi": p.Verified, "Cakupan pembaruan": coverage})
	}
	return data
}

// Geography and onsite flags belong to requests across all laboratories. The
// Massa-only MRQ sub-scope classification must not be applied to other labs.
func buildServiceLocationTable(items []explorationRequest, title string) *tableData {
	data := newExplorationTable(title, "Tanggal daftar (bila tersedia)", []tableColumn{{"No. Order", "text"}, {"Bidang", "text"}, {"Tahun Sumber", "text"}, {"Nama pada permohonan (sumber)", "text"}, {"Alamat pelanggan (sumber)", "text"}, {"Provinsi", "text"}, {"Penanda Insitu", "text"}, {"Tanggal Daftar", "date"}}, []string{"Provinsi", "Penanda Insitu", "Bidang", "Tahun Sumber", "Bulan"})
	data.DateCol = 7
	data.SourceLabel = "SQL SPARTA · permohonan kalibrasi"
	data.GrainNote = "Satu baris adalah satu permohonan kalibrasi. Provinsi dipetakan dari alamat pelanggan; alamat yang belum dikenali tetap ditampilkan. Penanda insitu kosong tidak disamakan dengan non-insitu."
	for _, p := range items {
		if p.Kind != "kalibrasi" {
			continue
		}
		province := mrqProvince(p.Address)
		if province == "" {
			province = "Belum terpetakan"
		}
		onsite := "Belum diisi"
		if p.Insitu != nil {
			onsite = "Non-insitu"
			if *p.Insitu {
				onsite = "Insitu"
			}
		}
		year := "Tidak tercatat"
		if p.Year != 0 {
			year = strconv.Itoa(p.Year)
		}
		addExplorationRow(data, "request:"+p.ID, p.SourceTable, p.SourceID, p.Registered, []any{p.Order, explorationLabName(p.Field), year, p.Customer, p.Address, province, onsite, p.Registered}, map[string]string{"ID Permohonan": p.ID, "Direktorat": p.Directorate})
	}
	return data
}

// The existing table filters, row selection and native exports apply to these
// sources too. Customer bins are formed before table search/facets, so selecting
// one customer never recomputes its annual tier from a partial certificate set.
func (api *spartaAPI) loadExplorationTable(r *http.Request) (*tableData, int, error) {
	if status, err := api.authorizeExploration(r); err != nil {
		return nil, status, err
	}
	q := r.URL.Query()
	if value := q.Get("value"); value != "" && value != "count" && value != "amount" {
		return nil, 400, errors.New("Nilai diagram tidak valid")
	}
	var data *tableData
	var status int
	var err error
	if q.Get("view") == "deadlines" {
		data, status, err = api.deadlineTable(r)
	} else if q.Get("view") == "delays" {
		data, status, err = api.delayedServiceTable(r)
	} else if q.Get("view") == "recap" {
		data, status, err = api.recapTable(r)
	} else if q.Get("view") == "survey" {
		data, status, err = api.surveyTable(r)
	} else {
		data, status, err = api.serviceTable(r)
	}
	if err != nil {
		return nil, status, err
	}
	if !isCustomerMetric(q.Get("metric")) {
		if err = filterTableCustomerType(data, q); err != nil {
			return nil, http.StatusBadRequest, err
		}
	}
	data.SourceTotal = len(data.Records)
	if q.Get("view") == "deadlines" && q.Get("direction") == "postponed" {
		data.PostponementExecutors = summarizePostponements(data).Executors
	}
	configureTablePeriod(data, q)
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if q.Get("category") != "" {
		return nil, 400, errors.New("Gunakan filter kolom untuk analisis ini")
	}
	if err = filterTableFacets(data, q); err != nil {
		return nil, 400, err
	}
	if err = selectPostponementEvents(data, q); err != nil {
		return nil, 400, err
	}
	filterTable(data, q.Get("q"), q.Get("from"), q.Get("to"))
	if err = selectTableRows(data, r); err != nil {
		return nil, 400, err
	}
	group := q.Get("group")
	if group == "" {
		group = data.Groups[0]
	}
	valid := false
	for _, g := range data.Groups {
		if group == g {
			valid = true
		}
	}
	if !valid {
		return nil, 400, errors.New("Kelompok diagram tidak valid")
	}
	data.Chart = buildTableChart(data, group)
	if err = configureTableChart(data, q); err != nil {
		return nil, 400, err
	}
	configureExplorationChart(data, q)
	configurePostponementChart(data, q)
	data.Metrics = tableInsightMetrics(data, q)
	if isCustomerMetric(q.Get("metric")) {
		data.CustomerReview = summarizeCustomers(data, q)
		data.Chart.ValueLabel = "Jumlah sertifikat"
		switch q.Get("metric") {
		case "customer-orders", "customer-locations":
			data.Chart.ValueLabel = "Jumlah permohonan"
		case "customer-frequency", "customer-contribution", "customer-billing":
			data.Chart.ValueLabel = "Jumlah nama per tahun"
		}
		if data.Chart.Currency {
			data.Chart.ValueLabel = "Tagihan tercatat (Rp)"
		}
	}
	if q.Get("view") == "services" && q.Get("metric") == "service-stages" {
		data.ServiceStageReview = summarizeServiceStages(data)
	}
	if q.Get("view") == "services" && q.Get("metric") == "service-standards" {
		data.ServiceStandardReview = summarizeServiceStandards(data)
	}
	if q.Get("view") == "services" && q.Get("metric") == backlogV2Metric {
		data.ServiceBacklogReview = summarizeServiceBacklog(data)
	}
	if data.ServiceOperationsReview != nil {
		data.ServiceOperationsReview = summarizeServiceOperations(data)
	}
	if q.Get("view") == "deadlines" && q.Get("direction") == "postponed" {
		data.PostponementReview = summarizePostponements(data)
	}
	data.Query = q
	if isServiceTiming(q) {
		configureServiceTimingYearComparison(data, q)
	} else {
		configureTableYearComparison(data, q)
	}
	return data, 200, nil
}

func configureExplorationChart(data *tableData, q url.Values) {
	configureTableMeaning(data, q)
	if isServiceTiming(q) {
		configureServiceTimingChart(data, q)
		return
	}
	if isOutcomeQuery(q) {
		configureOutcomeChart(data)
		return
	}
	if q.Get("view") == "survey" {
		configureSurveyChart(data, q.Get("metric"))
		return
	}
	// Target-change reasons can be hundreds of distinct source texts. Keep the
	// generic top-12 plus remainder presentation and retain all forming rows.
	if q.Get("view") == "deadlines" || q.Get("view") == "delays" {
		return
	}
	// Preserve the dashboard's tier order, empty bins and ranking limits. Data
	// keeps the complete cohort even when the diagram shows only a top list.
	values := map[string]float64{}
	available := map[string]bool{}
	for _, row := range data.Records {
		label := row.Groups[data.Chart.Group]
		if data.Chart.Type == "map" && label == "Belum terpetakan" {
			continue
		}
		if strings.TrimSpace(label) == "" {
			label = "Tidak tercatat"
		}
		value := 1.0
		if data.Chart.Currency {
			var ok bool
			value, ok = parseTableNumber(row.Cells[data.AmountCol])
			available[label] = available[label] || ok
		}
		values[label] += value
	}
	points := []tablePoint{}
	for label, value := range values {
		points = append(points, tablePoint{Label: label, Value: value, Color: "056992", Missing: data.Chart.Currency && !available[label]})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].Value == points[j].Value {
			return points[i].Label < points[j].Label
		}
		return points[i].Value > points[j].Value
	})
	var order []string
	metric, group := q.Get("metric"), data.Chart.Group
	customers := isCustomerMetric(metric)
	if customers {
		metric = strings.TrimPrefix(metric, customerMetricPrefix)
	}
	if (q.Get("view") == "recap" || customers) && group == "Kelompok Pelanggan" {
		bins := frequencyBins(q.Get("field"))
		if metric == "contribution" {
			bins = contributionBins(q.Get("field"))
		}
		for _, b := range bins {
			order = append(order, b.Label)
		}
	}
	if (q.Get("view") == "recap" || customers) && group == "Rentang Tagihan" {
		for _, b := range certificatePriceBins() {
			order = append(order, b.Label)
		}
	}
	if metric == "up" && group == "Tahun Sumber" {
		for year := range values {
			order = append(order, year)
		}
		sort.Strings(order)
	}
	if len(order) > 0 {
		points = []tablePoint{}
		known := map[string]bool{}
		for _, label := range order {
			_, present := values[label]
			points = append(points, tablePoint{Label: label, Value: values[label], Color: "056992", Missing: data.Chart.Currency && present && !available[label]})
			known[label] = true
		}
		extra := []string{}
		for label := range values {
			if !known[label] {
				extra = append(extra, label)
			}
		}
		sort.Strings(extra)
		for _, label := range extra {
			points = append(points, tablePoint{Label: label, Value: values[label], Color: "056992", Missing: data.Chart.Currency && !available[label]})
		}
	}
	limit := 0
	if metric == "government" && group == "Instansi" {
		limit = 12
	}
	if metric == "customers" && group == "Nama Pemilik" {
		limit = 10
	}
	if customers && group == "Nama Pemilik" && (metric == "billing" || metric == "certificates" || metric == "orders") {
		limit = 10
	}
	if metric == "requests" && group == "Alat / Skema" {
		limit = 12
	}
	if metric == "locations" && group == "Provinsi" && data.Chart.Type != "map" {
		limit = 10
	}
	if limit > 0 && len(points) > limit {
		if metric == "government" && group == "Instansi" || metric == "locations" && group == "Provinsi" {
			// These are distributions, so keep every source category represented.
			// Explicit customer/instrument rankings retain their existing limits.
			other := tablePoint{Label: fmt.Sprintf("Kelompok lain (%d)", len(points)-limit), Remainder: true, Color: "056992", Missing: data.Chart.Currency}
			for _, point := range points[limit:] {
				other.Value += point.Value
				other.Missing = other.Missing && point.Missing
			}
			points = append(points[:limit], other)
		} else {
			points = points[:limit]
		}
	}
	if data.Chart.Currency {
		for i := range points {
			points[i].Color = "DC5B41"
		}
	}
	data.Chart.Points = points
}
