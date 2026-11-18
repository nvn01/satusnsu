package portal

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

const outcomeReasonGroup = "Alasan sumber"
const outcomeStatusGroup = "Status sumber"
const outcomeActorUnknown = "Belum tersedia di sumber"
const outcomeReasonUnknown = "Alasan belum tersedia"

type requestOutcome struct {
	ID, SourceID, Field, Directorate, Order, Instrument, Parameter string
	Status, AnalyticalStatus, DetailStatus, AcceptanceCode         string
	Registered, Confirmation, LabCancelled, CustomerCancelled      string
	AcceptanceReason, CancellationReason, Certificate              string
	SourceFile, SourceCutoff                                       string
	SourceTable, LiteralStatus                                     string
	CustomerType, CustomerClassification, InternalFlag, SourceNote string
	Deleted, PublishedCertificate                                  bool
}

type requestOutcomeContext struct {
	Population int      `json:"population"`
	Years      []int    `json:"years"`
	Labs       []string `json:"labs"`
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
	return []string{outcomeText(reason)}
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
		rows, err := api.db.Query(ctx, `SELECT p.id::text,COALESCE(binding.source_key,p.id_sumber),COALESCE(p.bidang_sumber,''),COALESCE(l.kode_direktorat::text,''),
 COALESCE(p.nomor_pesanan,''),COALESCE(p.nama_alat,''),COALESCE(p.parameter,''),
 CASE p.kode_status_sumber WHEN '2' THEN 'Order dibatalkan Pelanggan' WHEN '4' THEN 'Pendaftaran ditolak' WHEN '14' THEN 'Order dibatalkan Lab' ELSE COALESCE(p.status_sumber,'') END,COALESCE(p.status_analitik,''),
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_status_detail','') ELSE '' END,
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_konfirmasi_penerimaan','') ELSE '' END,COALESCE(p.tanggal_daftar::text,''),
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_konfirmasi','') ELSE COALESCE(p.tanggal_konfirmasi_pendaftaran::text,'') END,
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_tglbatalorderlab','') ELSE '' END,
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_batal','') ELSE '' END,
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_konfirmasi_penerimaan_alasan','') ELSE '' END,
 CASE WHEN p.kode_status_sumber IS NULL THEN COALESCE(r.data_mentah->>'attr_keterangan_batal','') ELSE '' END,COALESCE(p.nomor_sertifikat_sumber,''),
 COALESCE(current_batch.nama_berkas_asli,b.nama_berkas_asli,''),
 CASE WHEN binding.permohonan_id IS NOT NULL THEN COALESCE(publication.declared_source_date::text,'') ELSE COALESCE(b.tanggal_data_sumber::text,'') END,
 EXISTS(SELECT 1 FROM fakta_sertifikat f WHERE f.permohonan_id=p.id),COALESCE(binding.source_table,p.tabel_sumber,''),COALESCE(p.status_sumber,''),
 CASE WHEN l.kode='SNSU-MASSA' THEN CASE p.relasi_pelanggan_terpadu WHEN 'E' THEN 'external' WHEN 'I' THEN 'internal' WHEN 'IL' THEN 'internal' WHEN 'AL' THEN 'internal' ELSE 'unknown' END ELSE '' END,
 CASE WHEN l.kode='SNSU-MASSA' THEN COALESCE(p.asal_klasifikasi_pelanggan,'') ELSE 'Nomor order sumber' END,COALESCE(p.penanda_internal_sumber,''),
 COALESCE(current_row.data_mentah->>'catatan_tambahan','')
 FROM sparta_pelanggan_aktif p JOIN batch_impor b ON b.id=p.batch_impor_id
 LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
 LEFT JOIN baris_impor r ON r.batch_impor_id=p.batch_impor_id AND r.lembar_sumber=p.tabel_sumber
 AND r.nomor_baris_sumber=CASE WHEN p.id_sumber~'^[0-9]+$' THEN p.id_sumber::int END AND r.data_mentah->>'id_pendaftarankalibrasi'=p.id_sumber
 LEFT JOIN sparta_aktif active ON active.singleton
 LEFT JOIN sparta_publikasi publication ON publication.id=active.publication_id
 LEFT JOIN sparta_proyeksi_order binding ON binding.publication_id=COALESCE(publication.evidence_origin_id,publication.id) AND binding.permohonan_id=p.id
 LEFT JOIN baris_impor current_row ON current_row.id=binding.source_row_id
 LEFT JOIN batch_impor current_batch ON current_batch.id=current_row.batch_impor_id
 WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi'
 AND NOT p.dihapus_di_sumber AND COALESCE(r.data_mentah->>'attr_hapus','')<>'hapus'
 AND ($1='' OR l.kode_direktorat::text=$1) ORDER BY length(p.id_sumber),p.id_sumber`, directorateScope(ctx))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		items := []requestOutcome{}
		for rows.Next() {
			var p requestOutcome
			if err := rows.Scan(&p.ID, &p.SourceID, &p.Field, &p.Directorate, &p.Order, &p.Instrument, &p.Parameter, &p.Status, &p.AnalyticalStatus, &p.DetailStatus, &p.AcceptanceCode, &p.Registered, &p.Confirmation, &p.LabCancelled, &p.CustomerCancelled, &p.AcceptanceReason, &p.CancellationReason, &p.Certificate, &p.SourceFile, &p.SourceCutoff, &p.PublishedCertificate, &p.SourceTable, &p.LiteralStatus, &p.CustomerType, &p.CustomerClassification, &p.InternalFlag, &p.SourceNote); err != nil {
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
	data.GrainNote = "Satu baris adalah satu ID pendaftaran kalibrasi, bukan nomor order unik. Alasan mengikuti teks pada parameter sumber tanpa klasifikasi sebab dari kata kunci. Catatan sumber ditampilkan terpisah, bukan otomatis alasan atau tanggal keputusan. Tahun dan rentang tanggal mengikuti pendaftaran; tanggal konfirmasi bukan tanggal keputusan. Cutoff resmi sumber belum tersedia, sehingga cakupan tahun tidak dinyatakan lengkap. Aktor keputusan belum tersedia di sumber; staf, penyelia dan pengirim pesan bukan bukti penolak."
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
		if p.SourceTable == "kalibrasi" {
			reasonField = "Belum tersedia pada sumber yang dipublikasikan"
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
		sourceTable, literalStatus := p.SourceTable, p.LiteralStatus
		if sourceTable == "" {
			sourceTable = "tb_pendaftarankalibrasi"
		}
		if literalStatus == "" && p.SourceTable == "" {
			literalStatus = p.Status
		}
		addExplorationRow(data, "request-outcome:"+p.ID, sourceTable, p.SourceID, registered, []any{p.SourceID, p.Order, explorationLabName(p.Field), p.Instrument, status, shownReason, strings.Join(tags, "; "), registered, outcomeActorUnknown, outcomeConflicts(p)}, map[string]string{
			"ID Permohonan": p.ID, "ID sumber": p.SourceID, "Direktorat": p.Directorate, "Tahun Pendaftaran": yearLabel, "Parameter": p.Parameter,
			"Status utama sumber": literalStatus, "Status detail sumber": p.DetailStatus, "Kode penerimaan sumber": p.AcceptanceCode, "Status analitik tersimpan": p.AnalyticalStatus,
			"Tanggal konfirmasi sumber": displayDate(p.Confirmation), "Tanggal pembatalan lab": displayDate(p.LabCancelled), "Tanggal pembatalan pelanggan (sumber)": displayDate(p.CustomerCancelled),
			"Catatan penerimaan sebelumnya": outcomeText(p.AcceptanceReason), "Catatan pembatalan sumber": outcomeText(p.CancellationReason), "Field alasan utama": reasonField,
			"Nomor sertifikat sumber": p.Certificate, "Fakta sertifikat terbit tercatat": strconv.FormatBool(p.PublishedCertificate), "Berkas sumber": p.SourceFile, "Cutoff resmi sumber": cutoff,
			"Kelengkapan alasan":    map[bool]string{true: "Alasan tersedia", false: outcomeReasonUnknown}[reason != ""],
			"Catatan sumber":        p.SourceNote,
			"Jenis Pelanggan":       map[string]string{"external": "Eksternal", "internal": "Internal/antar lab", "unknown": "Tidak diketahui"}[outcomeCustomerType(p)],
			"Sumber Asal Pelanggan": p.CustomerClassification, "Penanda Internal (sumber)": p.InternalFlag,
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
	resolver, err := api.serviceSubscopeResolver(r, field)
	if errors.Is(err, subscope.ErrInvalidSelection) {
		return nil, 400, err
	}
	if err != nil {
		return nil, 503, errors.New("Pemetaan sublingkup belum dapat dimuat")
	}
	items, err := api.fetchRequestOutcomes(r.Context())
	if err != nil {
		return nil, 503, errors.New("Sumber penolakan dan pembatalan belum dapat dimuat")
	}
	if resolver != nil {
		filtered := []requestOutcome{}
		for _, item := range items {
			if resolver.Match("REQUEST", item.ID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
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
	data.Chart.Overlapping = false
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
