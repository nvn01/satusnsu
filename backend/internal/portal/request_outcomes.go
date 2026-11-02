package portal

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

const outcomeReasonGroup = "Kelompok alasan sementara"
const outcomeStatusGroup = "Status sumber"
const outcomeActorUnknown = "Belum tersedia di sumber"
const outcomeReasonUnknown = "Alasan belum tersedia"

type requestOutcome struct {
	ID, SourceID, Field, Directorate, Order, Instrument, Parameter string
	Status, AnalyticalStatus, DetailStatus, AcceptanceCode         string
	Registered, Confirmation, LabCancelled, CustomerCancelled      string
	AcceptanceReason, CancellationReason, Certificate              string
	SourceFile, SourceCutoff                                       string
	Deleted, PublishedCertificate                                  bool
}

type requestOutcomeContext struct {
	Population int      `json:"population"`
	Years      []int    `json:"years"`
	Labs       []string `json:"labs"`
}

// Rules screen the CURRENT primary reason only. They do not assign an official
// business cause, infer an actor, or mutate the source status. A row can match
// several groups; the unique-registration denominator never sums their counts.
var outcomeReasonRules = []struct {
	label   string
	pattern *regexp.Regexp
}{
	{"Kapabilitas / rentang", regexp.MustCompile(`(?is)\b(belum|tidak) (mempunyai|memiliki) kemampuan\b|di\s*luar (rentang|jangkauan|kemampuan|lingkup)|belum mampu|tidak (mempunyai|memiliki) standar`)},
	{"Alat / standar sementara", regexp.MustCompile(`(?is)(standar|standard).{0,80}(rekalibrasi|re[- ]?kalibrasi|perbaikan|rusak|tidak tersedia|belum tersedia)|(rekalibrasi|re[- ]?kalibrasi|perbaikan|rusak).{0,80}(standar|standard)`)},
	{"Kapasitas / kuota", regexp.MustCompile(`(?is)\bkuota\b|\bkapasitas\b|\bantrian\b|\bantrean\b|keterbatasan (sdm|personel)|(layanan|kalibrasi|penerimaan order).{0,70}\b(penuh|full)\b|lab.{0,35}mengikuti kegiatan ilc`)},
	{"Administratif / duplikasi / spam", regexp.MustCompile(`(?is)duplik|double|doble|\bganda\b|\bspam\b|salah (input|isi)|kesalahan.{0,25}(input|pengisian)|(ganti|diganti).{0,25}nomor|nomor.{0,25}(baru|ganti)|(1|satu)\s*(nomor\s*)?(pendaftaran|order|nominal|no pendaftaran).{0,70}(1|satu)\s*(nomor|optical|nominal|order|chamber|no pendaftaran)|beban dwt.{0,100}1 nomor order|order per detektor|pendaftaran ulang dengan memilih|masuk ke order baru`)},
	{"Alasan pelanggan", regexp.MustCompile(`(?is)(batal|dibatalkan).{0,35}pelanggan|pelanggan.{0,35}(batal|tidak jadi)|tidak jadi kalibrasi`)},
	{"Metode / kondisi UUT", regexp.MustCompile(`(?is)non[ -]?(reflect|reflekt|reflet)|tidak (reflektif|memantulkan)|(uut|artefak|alat pelanggan).{0,60}(rusak|tidak berfungsi)|tidak lolos uji fungsi|artefak.{0,80}(tidak stabil|mpe)`)},
	{"Alat tidak datang", regexp.MustCompile(`(?is)alat.{0,35}(tidak datang|batal datang|belum (diterima|datang))|alat.{0,35}tidak.{0,25}(dikirim|diserahkan)`)},
	{"Jadwal / kebijakan lain", regexp.MustCompile(`(?is)reschedul|dijadwalkan|jadwal|pandemi|perubahan organisasi`)},
	{"Kebijakan lingkup / prioritas", regexp.MustCompile(`(?is)(bisa|dapat) dilayani di lab kalibrasi|dikerjakan oleh lk|kelas (akurasi )?rendah|layanan kalibrasi.{0,70}(tidak tersedia|dihentikan)`)},
}

func outcomeText(value string) string {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "", "null", "none", "-", "n/a", "0":
		return ""
	}
	return value
}

func outcomeDate(value string) string {
	value = strings.TrimSpace(value)
	for _, layout := range []string{"2006-01-02", "02-01-2006"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.Format("2006-01-02")
		}
	}
	return ""
}

func outcomeStatus(value string) string {
	status := outcomeText(value)
	switch status {
	case "Pendaftaran ditolak", "Order dibatalkan Lab", "Order dibatalkan Pelanggan", "Order dibatalkan":
		return status
	}
	return ""
}

func outcomeReasonTags(reason string) []string {
	if outcomeText(reason) == "" {
		return []string{outcomeReasonUnknown}
	}
	labels := []string{}
	// Preserve negated statements and vague 'system damage' for human review.
	lower := strings.ToLower(reason)
	if strings.Contains(lower, "tidak ada keterbatasan") || strings.Contains(lower, "bukan karena") || strings.Contains(lower, "tidak penuh") {
		return []string{"Belum jelas"}
	}
	for _, rule := range outcomeReasonRules {
		if rule.pattern.MatchString(reason) {
			labels = append(labels, rule.label)
		}
	}
	if len(labels) == 0 {
		labels = append(labels, "Belum jelas")
	}
	return labels
}

func outcomeConflicts(p requestOutcome) string {
	flags := []string{}
	status := outcomeStatus(p.Status)
	if strings.Contains(status, "dibatalkan") && (outcomeText(p.Certificate) != "" || p.PublishedCertificate || p.AnalyticalStatus == "bersertifikat") {
		flags = append(flags, "Pembatalan dan sertifikat sama-sama tercatat")
	}
	if status != "Pendaftaran ditolak" && (p.AcceptanceCode == "tolakorder" || strings.Contains(strings.ToLower(p.DetailStatus), "tolak")) {
		flags = append(flags, "Status utama berbeda dari penanda penolakan")
	}
	if len(flags) == 0 {
		return "Tidak ada konflik terdeteksi"
	}
	return strings.Join(flags, "; ")
}

func (api *spartaAPI) fetchRequestOutcomes(ctx context.Context) ([]requestOutcome, error) {
	return cachedReportSource(ctx, "request-outcomes", func() ([]requestOutcome, error) {
		rows, err := api.db.Query(ctx, `SELECT p.id::text,p.id_sumber,COALESCE(p.bidang_sumber,''),COALESCE(l.kode_direktorat::text,''),
 COALESCE(p.nomor_pesanan,''),COALESCE(p.nama_alat,''),COALESCE(p.parameter,''),COALESCE(p.status_sumber,''),COALESCE(p.status_analitik,''),
 COALESCE(r.data_mentah->>'attr_status_detail',''),COALESCE(r.data_mentah->>'attr_konfirmasi_penerimaan',''),COALESCE(p.tanggal_daftar::text,''),
 COALESCE(r.data_mentah->>'attr_konfirmasi',''),COALESCE(r.data_mentah->>'attr_tglbatalorderlab',''),COALESCE(r.data_mentah->>'attr_batal',''),
 COALESCE(r.data_mentah->>'attr_konfirmasi_penerimaan_alasan',''),COALESCE(r.data_mentah->>'attr_keterangan_batal',''),COALESCE(p.nomor_sertifikat_sumber,''),
 b.nama_berkas_asli,COALESCE(b.tanggal_data_sumber::text,''),EXISTS(SELECT 1 FROM fakta_sertifikat f WHERE f.permohonan_id=p.id)
 FROM sparta_permohonan_aktif p JOIN batch_impor b ON b.id=p.batch_impor_id
 LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
 LEFT JOIN baris_impor r ON r.batch_impor_id=p.batch_impor_id AND r.lembar_sumber=p.tabel_sumber
 AND r.nomor_baris_sumber=p.id_sumber::int AND r.data_mentah->>'id_pendaftarankalibrasi'=p.id_sumber
 WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi' AND p.tabel_sumber='tb_pendaftarankalibrasi'
 AND NOT p.dihapus_di_sumber AND COALESCE(r.data_mentah->>'attr_hapus','')<>'hapus'
 AND ($1='' OR l.kode_direktorat::text=$1) ORDER BY p.id_sumber::bigint`, directorateScope(ctx))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		items := []requestOutcome{}
		for rows.Next() {
			var p requestOutcome
			if err := rows.Scan(&p.ID, &p.SourceID, &p.Field, &p.Directorate, &p.Order, &p.Instrument, &p.Parameter, &p.Status, &p.AnalyticalStatus, &p.DetailStatus, &p.AcceptanceCode, &p.Registered, &p.Confirmation, &p.LabCancelled, &p.CustomerCancelled, &p.AcceptanceReason, &p.CancellationReason, &p.Certificate, &p.SourceFile, &p.SourceCutoff, &p.PublishedCertificate); err != nil {
				return nil, err
			}
			items = append(items, p)
		}
		return items, rows.Err()
	})
}

func buildRequestOutcomes(items []requestOutcome, scope string, year int, field string) *tableData {
	years := []int{}
	if year != 0 {
		years = append(years, year)
	}
	return buildRequestOutcomesForYears(items, scope, years, field)
}

func buildRequestOutcomesForYears(items []requestOutcome, scope string, selectedYears []int, field string) *tableData {
	data := newExplorationTable("Penolakan dan pembatalan kalibrasi", "Tanggal daftar", []tableColumn{
		{"ID Pendaftaran", "text"}, {"No. Order", "text"}, {"Bidang", "text"}, {"Alat / Skema", "text"}, {outcomeStatusGroup, "text"}, {"Alasan utama", "text"}, {outcomeReasonGroup, "text"}, {"Tanggal Daftar", "date"}, {"Aktor keputusan", "text"}, {"Konflik status", "text"},
	}, []string{outcomeStatusGroup, outcomeReasonGroup, "Bidang", "Tahun Pendaftaran"})
	data.DateCol = 7
	data.SourceLabel = "Snapshot SPARTA tersimpan · bukan pembaruan langsung"
	data.GrainNote = "Satu baris adalah satu ID pendaftaran kalibrasi, bukan nomor order unik. Kelompok alasan masih sementara dan dapat bertumpang tindih; periksa alasan asli. Cutoff resmi sumber belum tersedia, sehingga cakupan tahun tidak dinyatakan lengkap. Aktor keputusan belum tersedia di sumber; staf, penyelia dan pengirim pesan bukan bukti penolak."
	context := &requestOutcomeContext{Years: []int{}, Labs: []string{}}
	years, labs, seen := map[int]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range items {
		if p.Deleted || scope != "" && p.Directorate != scope || seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		registered := outcomeDate(p.Registered)
		registeredYear := 0
		if registered != "" {
			registeredYear, _ = strconv.Atoi(registered[:4])
			years[registeredYear] = true
		}
		if p.Field != "" {
			labs[p.Field] = true
		}
		if field != "" && p.Field != field || !reportingperiod.Contains(selectedYears, registeredYear) {
			continue
		}
		context.Population++
		status := outcomeStatus(p.Status)
		if status == "" {
			continue
		}
		reason, reasonField := outcomeText(p.CancellationReason), "attr_keterangan_batal"
		if status == "Pendaftaran ditolak" {
			reason, reasonField = outcomeText(p.AcceptanceReason), "attr_konfirmasi_penerimaan_alasan"
		}
		tags := outcomeReasonTags(reason)
		shownReason := reason
		if shownReason == "" {
			shownReason = outcomeReasonUnknown
		}
		yearLabel := "Belum tersedia"
		if registeredYear != 0 {
			yearLabel = strconv.Itoa(registeredYear)
		}
		cutoff := tableDay(p.SourceCutoff)
		if cutoff == "" {
			cutoff = "Belum tersedia; tanggal kejadian terakhir bukan cutoff resmi"
		}
		displayDate := func(raw string) string {
			if date := outcomeDate(raw); date != "" {
				return date
			}
			if outcomeText(raw) != "" {
				return raw + " (format belum terbaca)"
			}
			return "Belum tersedia"
		}
		addExplorationRow(data, "request-outcome:"+p.ID, "tb_pendaftarankalibrasi", p.SourceID, registered, []any{p.SourceID, p.Order, explorationLabName(p.Field), p.Instrument, status, shownReason, strings.Join(tags, "; "), registered, outcomeActorUnknown, outcomeConflicts(p)}, map[string]string{
			"ID Permohonan": p.ID, "ID sumber": p.SourceID, "Direktorat": p.Directorate, "Tahun Pendaftaran": yearLabel, "Parameter": p.Parameter,
			"Status detail sumber": p.DetailStatus, "Kode penerimaan sumber": p.AcceptanceCode, "Status analitik tersimpan": p.AnalyticalStatus,
			"Tanggal konfirmasi sumber": displayDate(p.Confirmation), "Tanggal pembatalan lab": displayDate(p.LabCancelled), "Tanggal pembatalan pelanggan (sumber)": displayDate(p.CustomerCancelled),
			"Catatan penerimaan sebelumnya": outcomeText(p.AcceptanceReason), "Catatan pembatalan sumber": outcomeText(p.CancellationReason), "Field alasan utama": reasonField,
			"Nomor sertifikat sumber": p.Certificate, "Fakta sertifikat terbit tercatat": strconv.FormatBool(p.PublishedCertificate), "Berkas sumber": p.SourceFile, "Cutoff resmi sumber": cutoff,
			"Kelengkapan alasan": map[bool]string{true: "Alasan tersedia", false: outcomeReasonUnknown}[reason != ""],
		})
		data.Records[len(data.Records)-1].MultiGroups = map[string][]string{outcomeReasonGroup: tags}
	}
	for y := range years {
		context.Years = append(context.Years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(context.Years)))
	for lab := range labs {
		context.Labs = append(context.Labs, lab)
	}
	sort.Strings(context.Labs)
	data.OutcomeContext = context
	return data
}

func (api *spartaAPI) requestOutcomeTable(r *http.Request) (*tableData, int, error) {
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		return nil, 400, err
	}
	selectedYears := []int{}
	if year != 0 {
		selectedYears = append(selectedYears, year)
	}
	if r.URL.Query().Get("years") != "" {
		selectedYears, err = reportingperiod.Parse(r.URL.Query().Get("years"))
		if err != nil {
			return nil, 400, err
		}
	}
	items, err := api.fetchRequestOutcomes(r.Context())
	if err != nil {
		return nil, 503, errors.New("Sumber penolakan dan pembatalan belum dapat dimuat")
	}
	return buildRequestOutcomesForYears(selectOutcomeCustomerType(items, r.URL.Query()), directorateScope(r.Context()), selectedYears, field), 200, nil
}

func configureOutcomeChart(data *tableData) {
	counts := map[string]float64{}
	for _, row := range data.Records {
		for _, label := range tableFacetValues(data, row, data.Chart.Group) {
			counts[label]++
		}
	}
	data.Chart.Points = []tablePoint{}
	for label, value := range counts {
		data.Chart.Points = append(data.Chart.Points, tablePoint{Label: label, Value: value, Color: "056992"})
	}
	sort.Slice(data.Chart.Points, func(i, j int) bool {
		if data.Chart.Points[i].Value == data.Chart.Points[j].Value {
			return data.Chart.Points[i].Label < data.Chart.Points[j].Label
		}
		return data.Chart.Points[i].Value > data.Chart.Points[j].Value
	})
	data.Chart.RequestOutcomes = true
	data.Chart.Overlapping = data.Chart.Group == outcomeReasonGroup
	data.Chart.ValueLabel = "Jumlah pendaftaran"
	data.Chart.RecordCount = len(data.Records)
}

func outcomeMetrics(data *tableData) []tableMetric {
	metrics := []tableMetric{{Label: "Pendaftaran hasil filter", Value: float64(len(data.Records))}}
	for _, status := range []string{"Pendaftaran ditolak", "Order dibatalkan Lab", "Order dibatalkan Pelanggan", "Order dibatalkan"} {
		n := 0
		for _, row := range data.Records {
			if row.Groups[outcomeStatusGroup] == status {
				n++
			}
		}
		if n > 0 {
			metrics = append(metrics, tableMetric{Label: status, Value: float64(n)})
		}
	}
	return metrics
}

// Kept alongside the read model for source-controlled review of its contract.
func isOutcomeQuery(q url.Values) bool {
	return q.Get("view") == "services" && q.Get("metric") == "request-outcomes"
}
