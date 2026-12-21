package portal

import (
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

const serviceTimingMetric = "service-timing"
const timingQualityGroup = "Kelengkapan tanggal"
const timingDurationGroup = "Rentang durasi"
const timingTargetGroup = "Hasil target akhir"
const timingValid = "Pasangan tanggal valid"
const timingMissing = "Tanggal belum lengkap"
const timingInvalid = "Tanggal tidak valid"
const timingReversed = "Urutan tanggal terbalik"
const timingWithin = "Sesuai target"
const timingLate = "Melewati target"

var serviceTimingBins = []string{"0–30 hari", "31–60 hari", "61–90 hari", "91–180 hari", ">180 hari"}

type serviceTimingRequest struct {
	ID, SourceID, SourceTable, Order, Field, Instrument, Customer, Status string
	Registered, Authorized, Target, Started, Finished                     string
	PublicationID, RegistrationRowID, ProcessRowID, UpdatedAt             string
	Current                                                               bool
}

// Coverage describes the same filtered canonical requests as Data and export,
// before pagination. Unknown intervals never become zero-day observations.
type serviceTimingReview struct {
	Requests     int      `json:"requests"`
	Valid        int      `json:"valid"`
	Missing      int      `json:"missing"`
	Invalid      int      `json:"invalid"`
	Within       int      `json:"within"`
	Late         int      `json:"late"`
	Timing       string   `json:"timing"`
	YearBasis    string   `json:"yearBasis"`
	Unit         string   `json:"unit"`
	DurationUnit string   `json:"durationUnit"`
	Median       *float64 `json:"medianDays,omitempty"`
}

func isServiceTiming(q url.Values) bool {
	return q.Get("view") == "services" && q.Get("metric") == serviceTimingMetric
}

func serviceTimingMode(q url.Values) (string, error) {
	mode := q.Get("timing")
	if mode != "duration" && mode != "target" && mode != "measurement" {
		return "", errors.New("Analisis tanggal layanan tidak valid")
	}
	if q.Get("customerType") != "" {
		return "", errors.New("Analisis tanggal layanan belum mendukung filter asal pelanggan")
	}
	if q.Get("value") == "amount" || q.Get("kind") != "" && q.Get("kind") != "kalibrasi" {
		return "", errors.New("Analisis tanggal menghitung permohonan kalibrasi")
	}
	return mode, nil
}

func serviceTimingYearBasis(mode string) string {
	if mode == "measurement" {
		return "Tahun pendaftaran"
	}
	return "Tahun pengesahan"
}

// The canonical request is the identity. The active publication supplies V2
// literal dates, including invalid/empty values, without filling them from V1.
// Unmatched historical requests retain their own source dates. No certificate
// fact join can duplicate a request or exclude a V2-only authorization.
// Project the five effective literals before sorting/transport. Full source
// JSON would widen every row and require three Go decodes per request identity.
const serviceTimingSQL = `WITH source AS MATERIALIZED (
 SELECT active.publication_id,evidence.id AS evidence_id,evidence.v2_batch_id
 FROM sparta_aktif active JOIN sparta_publikasi publication ON publication.id=active.publication_id
 JOIN sparta_publikasi evidence ON evidence.id=COALESCE(publication.evidence_origin_id,publication.id)
 WHERE active.singleton
), active_dates AS MATERIALIZED (
 SELECT binding.permohonan_id,(SELECT publication_id::text FROM source) AS publication_id,
  registration.data_mentah->>'tgl_pendaftaran' AS registered,
  process.data_mentah->>'tgl_pengesahan' AS authorized,
  process.data_mentah->>'tgl_target_selesai' AS target,
  process.data_mentah->>'tgl_ukur_mulai' AS started,
  process.data_mentah->>'tgl_ukur_selesai' AS finished,binding.source_row_id::text AS registration_row_id,
  process.id::text AS process_row_id
 FROM sparta_proyeksi_order binding
 JOIN baris_impor registration ON registration.id=binding.source_row_id
 LEFT JOIN baris_impor process ON process.batch_impor_id=(SELECT v2_batch_id FROM source)
  AND process.lembar_sumber='kalibrasi_pelaksanaan' AND process.id_sumber_teks=binding.source_key
 WHERE binding.publication_id=(SELECT evidence_id FROM source)
)
SELECT p.id::text AS request_id,p.id_sumber,COALESCE(p.tabel_sumber,''),
 COALESCE(p.nomor_pesanan,''),COALESCE(NULLIF(p.bidang_sumber,''),k.bidang_sumber,''),
 COALESCE(p.nama_alat,''),COALESCE(p.nama_pemilik,''),COALESCE(p.status_sumber,''),
 CASE WHEN active_dates.permohonan_id IS NOT NULL THEN COALESCE(active_dates.registered,'')
  WHEN legacy.data_mentah ? 'attr_tanggal_daftar' THEN COALESCE(legacy.data_mentah->>'attr_tanggal_daftar','')
  ELSE COALESCE(p.tanggal_daftar::text,'') END AS registered,
 CASE WHEN active_dates.permohonan_id IS NOT NULL THEN COALESCE(active_dates.authorized,'')
  WHEN legacy.data_mentah ? 'attr_pengesahan' THEN COALESCE(legacy.data_mentah->>'attr_pengesahan','')
  ELSE COALESCE(p.tanggal_pengesahan_sumber::text,'') END AS authorized,
 CASE WHEN active_dates.permohonan_id IS NOT NULL THEN COALESCE(active_dates.target,'')
  WHEN legacy.data_mentah ? 'attr_target' THEN COALESCE(legacy.data_mentah->>'attr_target','')
  ELSE COALESCE(p.target_selesai::text,'') END,
 CASE WHEN active_dates.permohonan_id IS NOT NULL THEN COALESCE(active_dates.started,'')
  WHEN legacy.data_mentah ? 'attr_mulai_pengukuran' THEN COALESCE(legacy.data_mentah->>'attr_mulai_pengukuran','')
  ELSE COALESCE(p.tanggal_mulai_pengukuran::text,'') END,
 CASE WHEN active_dates.permohonan_id IS NOT NULL THEN COALESCE(active_dates.finished,'')
  WHEN legacy.data_mentah ? 'attr_selesai_pengukuran' THEN COALESCE(legacy.data_mentah->>'attr_selesai_pengukuran','')
  ELSE COALESCE(p.tanggal_selesai_pengukuran::text,'') END,
 p.diperbarui_pada::text,COALESCE(active_dates.publication_id,''),
 COALESCE(active_dates.registration_row_id,legacy_key.id::text,legacy_row.id::text,''),COALESCE(active_dates.process_row_id,'')
 FROM sparta_permohonan_aktif p
 LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
 JOIN laboratorium l ON l.id=COALESCE(p.laboratorium_id,k.laboratorium_id)
 LEFT JOIN active_dates ON active_dates.permohonan_id=p.id
 LEFT JOIN baris_impor legacy_key ON active_dates.permohonan_id IS NULL
  AND legacy_key.batch_impor_id=p.batch_impor_id AND legacy_key.lembar_sumber=p.tabel_sumber
  AND legacy_key.id_sumber_teks=p.id_sumber
 LEFT JOIN baris_impor legacy_row ON active_dates.permohonan_id IS NULL AND legacy_key.id IS NULL
  AND legacy_row.batch_impor_id=p.batch_impor_id AND legacy_row.lembar_sumber=p.tabel_sumber
  AND legacy_row.nomor_baris_sumber=CASE WHEN p.id_sumber~'^[0-9]{1,9}$' THEN p.id_sumber::int END
  AND legacy_row.data_mentah->>'id_pendaftarankalibrasi'=p.id_sumber
 CROSS JOIN LATERAL (SELECT COALESCE(legacy_key.data_mentah,legacy_row.data_mentah,'{}'::jsonb) AS data_mentah) legacy
 WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
  AND ($1='' OR l.kode_direktorat::text=$1) AND ($2='' OR l.kode=$2)
 ORDER BY p.id`

func (api *spartaAPI) serviceTimingTable(r *http.Request) (*tableData, int, error) {
	mode, err := serviceTimingMode(r.URL.Query())
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	items, status, err := api.readServiceTiming(r, field, mode, year)
	if err != nil {
		return nil, status, err
	}
	return buildServiceTimingTable(items, mode, year), http.StatusOK, nil
}

// Collapse duplicate identities before narrowing the cohort. Either supported
// date spelling contains the four-digit year. Keep parsing, date validity and
// the choice of registration vs authorization in the shared Go calculation.
const scopedTimingSQL = `SELECT * FROM (
 SELECT DISTINCT ON (request_id) * FROM (` + serviceTimingSQL + `) scoped ORDER BY request_id
) canonical
WHERE $3::text = ''
   OR ($4::text <> 'measurement' AND strpos(authorized, $3) > 0)
   OR ($4 IN ('measurement', 'overview') AND strpos(registered, $3) > 0)
ORDER BY request_id`

func (api *spartaAPI) readServiceTiming(r *http.Request, field, mode string, year int) ([]serviceTimingRequest, int, error) {
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, http.StatusBadRequest, err
		}
		return nil, http.StatusServiceUnavailable, errors.New("Pemetaan sublingkup layanan belum dapat dimuat")
	}
	filterYear := ""
	if year != 0 {
		filterYear = strconv.Itoa(year)
	}
	rows, err := api.db.Query(r.Context(), scopedTimingSQL, directorateScope(r.Context()), serviceLaboratoryCodes[field], filterYear, mode)
	if err != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Tanggal layanan terpadu belum dapat dimuat")
	}
	defer rows.Close()
	items := []serviceTimingRequest{}
	for rows.Next() {
		var item serviceTimingRequest
		if err = rows.Scan(&item.ID, &item.SourceID, &item.SourceTable, &item.Order, &item.Field, &item.Instrument,
			&item.Customer, &item.Status, &item.Registered, &item.Authorized, &item.Target, &item.Started, &item.Finished,
			&item.UpdatedAt, &item.PublicationID, &item.RegistrationRowID, &item.ProcessRowID); err != nil {
			return nil, http.StatusServiceUnavailable, errors.New("Tanggal layanan terpadu belum dapat dibaca")
		}
		item.Current = item.PublicationID != ""
		item.Field = sourceField(item.Field)
		if (field == "" || item.Field == field) && resolver.Match("REQUEST", item.ID) {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, http.StatusServiceUnavailable, errors.New("Tanggal layanan terpadu belum dapat dibaca")
	}
	return items, http.StatusOK, nil
}

func serviceTimingPair(item serviceTimingRequest, mode string) (*float64, string, string) {
	from, to := item.Registered, item.Authorized
	if mode == "measurement" {
		from, to = item.Started, item.Finished
	}
	if mode != "target" {
		days, quality := servicePhaseDuration(from, to)
		return days, quality, ""
	}
	// Target comparison allows dates before registration: this observation only
	// compares the two recorded dates, without inferring an SLA or a cause.
	a, b := sourcePhaseDay(item.Target), sourcePhaseDay(item.Authorized)
	if a == "" || b == "" {
		for _, raw := range []string{item.Target, item.Authorized} {
			if outcomeText(raw) != "" && raw != "0000-00-00" && sourcePhaseDay(raw) == "" {
				return nil, timingInvalid, ""
			}
		}
		return nil, timingMissing, ""
	}
	status := timingWithin
	if b > a {
		status = timingLate
	}
	return nil, timingValid, status
}

func serviceTimingBucket(days float64) string {
	for i, limit := range []float64{30, 60, 90, 180} {
		if days <= limit {
			return serviceTimingBins[i]
		}
	}
	return serviceTimingBins[4]
}

func buildServiceTimingTable(items []serviceTimingRequest, mode string, year int) *tableData {
	return serviceTimingRows(items, mode, year, false)
}

func serviceTimingRows(items []serviceTimingRequest, mode string, year int, preview bool) *tableData {
	titles := map[string]string{"duration": "Durasi daftar sampai pengesahan", "target": "Pengesahan dibanding target selesai tersimpan", "measurement": "Observasi tanggal pengukuran"}
	dateLabel, dateCol, primary := "Tanggal Pengesahan", 6, "Bidang"
	if mode == "duration" {
		primary = timingDurationGroup
	}
	if mode == "measurement" {
		dateLabel, dateCol = "Tanggal Pendaftaran", 5
	}
	groups := []string{primary, timingQualityGroup, "Status SPARTA", "Bulan"}
	if primary != "Bidang" {
		groups = append(groups, "Bidang")
	}
	if mode == "target" {
		groups = append(groups, timingTargetGroup)
	}
	data := newExplorationTable(titles[mode], dateLabel, []tableColumn{
		{"No. Order", "text"}, {"Bidang", "text"}, {"Alat", "text"}, {"Pelanggan", "text"}, {"Status SPARTA", "text"},
		{"Tanggal Pendaftaran", "date"}, {"Tanggal Pengesahan", "date"}, {"Target Selesai", "date"},
		{"Mulai Pengukuran", "date"}, {"Selesai Pengukuran", "date"}, {"Durasi (hari kalender)", "number"},
		{timingDurationGroup, "text"}, {timingQualityGroup, "text"}, {timingTargetGroup, "text"},
	}, groups)
	data.DateCol, data.SourceLabel = dateCol, "SPARTA · data layanan terpadu"
	data.GrainNote = "Satu baris adalah satu permohonan kalibrasi dengan identitas kanonis, bukan sertifikat atau alat fisik unik. Pasangan sumber terverifikasi memakai identitas yang sama; nomor order kosong dan riwayat yang tersimpan tetap disertakan. "
	data.GrainNote += serviceTimingYearBasis(mode) + ". Tahun tidak diterka dari tanggal lain atau tahun berkas; pilihan tahun mengecualikan tanggal kohort yang belum valid. "
	data.GrainNote += "Tanggal publikasi aktif dipakai tanpa mengisi tanggal kosong dari sumber lama. Selisih memakai hari kalender, bukan hari kerja, SLA resmi atau sebab keterlambatan. Tanggal kosong, invalid dan terbalik tetap di Data/Rincian/ekspor, tidak menjadi nol pada grafik; pasangan tanggal sama menghasilkan nol hari yang valid. Cutoff bisnis belum terverifikasi; ini data tersimpan, bukan pembaruan langsung atau cakupan tahun penuh."
	if mode == "target" {
		data.GrainNote += " Target selesai adalah batas pengesahan yang tersimpan. Persentase memakai pasangan target dan pengesahan valid saja; target atau pengesahan yang belum tersedia/invalid dikecualikan dari denominator."
	}
	yearText := strconv.Itoa(year)
	seen := map[string]bool{}
	for _, item := range items {
		if seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		day := sourcePhaseDay(item.Authorized)
		if mode == "measurement" {
			day = sourcePhaseDay(item.Registered)
		}
		if year != 0 && (day == "" || day[:4] != yearText) {
			continue
		}
		days, quality, targetStatus := serviceTimingPair(item, mode)
		var duration any
		bucket := "Belum dapat dinilai"
		if days != nil {
			duration, bucket = *days, serviceTimingBucket(*days)
		}
		if preview {
			// The overview needs only the cohort date, duration and group
			// labels. Never build the expandable record or evidence details.
			cells := make([]any, 11)
			cells[10] = duration
			data.Records = append(data.Records, tableRow{
				Date: day, Cells: cells,
				Groups: map[string]string{
					"Bidang": explorationLabName(item.Field), timingDurationGroup: bucket,
					timingQualityGroup: quality, timingTargetGroup: targetStatus,
				},
			})
			continue
		}
		coverage := "Riwayat tersimpan"
		if item.Current {
			coverage = "Tercakup publikasi aktif"
		}
		extras := map[string]string{"ID Permohonan": item.ID, "Cakupan pembaruan": coverage, "ID Publikasi": item.PublicationID,
			"ID Baris Pendaftaran": item.RegistrationRowID, "ID Baris Proses": item.ProcessRowID, "Data permohonan diperbarui": item.UpdatedAt,
			"Dasar tahun": serviceTimingYearBasis(mode), "Satuan selisih": "Hari kalender; bukan SLA resmi"}
		addExplorationRow(data, "timing-request:"+item.ID, item.SourceTable, item.SourceID, day, []any{
			item.Order, explorationLabName(item.Field), item.Instrument, item.Customer, item.Status,
			item.Registered, item.Authorized, item.Target, item.Started, item.Finished, duration, bucket, quality, targetStatus,
		}, extras)
	}
	return data
}

func summarizeServiceTiming(data *tableData, mode string) *serviceTimingReview {
	review := &serviceTimingReview{Requests: len(data.Records), Timing: mode, YearBasis: serviceTimingYearBasis(mode), Unit: "order", DurationUnit: "hari kalender"}
	days := []float64{}
	for _, row := range data.Records {
		switch row.Groups[timingQualityGroup] {
		case timingValid:
			review.Valid++
			if value, ok := parseTableNumber(row.Cells[10]); ok {
				days = append(days, value)
			}
		case timingMissing:
			review.Missing++
		default:
			review.Invalid++
		}
		if row.Groups[timingTargetGroup] == timingWithin {
			review.Within++
		} else if row.Groups[timingTargetGroup] == timingLate {
			review.Late++
		}
	}
	if len(days) > 0 {
		sort.Float64s(days)
		median := days[len(days)/2]
		if len(days)%2 == 0 {
			median = (median + days[len(days)/2-1]) / 2
		}
		review.Median = &median
	}
	return review
}

func configureServiceTimingChart(data *tableData, q url.Values) {
	mode, _ := serviceTimingMode(q)
	review := summarizeServiceTiming(data, mode)
	data.ServiceTimingReview = review
	data.Chart.Title, data.Chart.ValueLabel, data.Chart.RecordUnit = data.Title, "Order", "order"
	values, within, late, candidates := map[string]float64{}, map[string]float64{}, map[string]float64{}, map[string]bool{}
	qualityChart := data.Chart.Group == timingQualityGroup
	for _, row := range data.Records {
		label := row.Groups[data.Chart.Group]
		if label == "" {
			label = "Belum tercatat"
		}
		candidates[label] = true
		if row.Groups[timingQualityGroup] != timingValid && !qualityChart {
			continue
		}
		values[label]++
		if row.Groups[timingTargetGroup] == timingWithin {
			within[label]++
		} else if row.Groups[timingTargetGroup] == timingLate {
			late[label]++
		}
	}
	labels := []string{}
	if mode == "duration" && data.Chart.Group == timingDurationGroup {
		labels = append(labels, serviceTimingBins...)
	} else {
		for label := range candidates {
			labels = append(labels, label)
		}
		sort.Slice(labels, func(i, j int) bool {
			if values[labels[i]] == values[labels[j]] {
				return labels[i] < labels[j]
			}
			return values[labels[i]] > values[labels[j]]
		})
	}
	data.Chart.Points, data.Chart.Series = []tablePoint{}, nil
	for _, label := range labels {
		missing := values[label] == 0 && !qualityChart && (candidates[label] || review.Valid == 0)
		data.Chart.Points = append(data.Chart.Points, tablePoint{Label: label, Value: values[label], Color: "056992", Missing: missing})
	}
	if mode == "target" && !qualityChart {
		data.Chart.Type, data.Chart.Percentage, data.Chart.SeriesGroup = "target", true, timingTargetGroup
		for index, label := range []string{timingWithin, timingLate} {
			series := tableSeries{Label: label, Color: []string{"056992", "DC5B41"}[index], Values: []float64{}, Missing: []bool{}}
			for i, point := range data.Chart.Points {
				count := within[point.Label]
				if label == timingLate {
					count = late[point.Label]
				}
				series.Values = append(series.Values, count)
				series.Missing = append(series.Missing, point.Missing)
				data.Chart.Points[i].Value = within[point.Label] + late[point.Label]
			}
			data.Chart.Series = append(data.Chart.Series, series)
		}
	} else if data.Chart.Type == "target" {
		data.Chart.Type = "bar"
	}
}

func serviceTimingMetrics(data *tableData, q url.Values) []tableMetric {
	review := summarizeServiceTiming(data, q.Get("timing"))
	metrics := []tableMetric{{Label: "Permohonan sesuai kohort", Value: float64(review.Requests)}, {Label: "Pasangan tanggal valid", Value: float64(review.Valid)}, {Label: "Tanggal belum lengkap", Value: float64(review.Missing)}, {Label: "Tanggal invalid / terbalik", Value: float64(review.Invalid)}}
	if q.Get("timing") == "target" {
		metrics = append(metrics, tableMetric{Label: timingWithin, Value: float64(review.Within)}, tableMetric{Label: timingLate, Value: float64(review.Late)})
	}
	return metrics
}

// Keep date-quality rows in Data, but never let the generic year comparison
// add them back into a chart whose observations require a valid date pair.
func configureServiceTimingYearComparison(data *tableData, q url.Values) {
	comparison := *data
	comparison.Records = []tableRow{}
	for _, row := range data.Records {
		if row.Groups[timingQualityGroup] == timingValid || data.Chart.Group == timingQualityGroup {
			comparison.Records = append(comparison.Records, row)
		}
	}
	configureTableYearComparison(&comparison, q)
	data.Chart = comparison.Chart
}
