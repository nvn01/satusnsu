package portal

import (
	"net/url"
	"strings"
)

// Order prefixes are visible source data. Older numeric/missing order numbers
// are unknown, never assumed to be internal because they do not start with E.
func tableOrderKind(order string) string {
	switch order = strings.ToUpper(strings.TrimSpace(order)); {
	case strings.HasPrefix(order, "E-"):
		return "Eksternal (E)"
	case strings.HasPrefix(order, "I-"):
		return "Internal (I)"
	default:
		return "Belum terklasifikasi"
	}
}

// Profiles describe useful decisions for the opened analysis. Identifiers and
// free text remain searchable; dates have the dedicated date-range control.
// The active chart dimensions stay filterable for chart clicks and exports.
func configureTableFilters(data *tableData, q url.Values) {
	data.Query = q
	view, metric := q.Get("view"), q.Get("metric")
	labels := []string{}
	numeric := []string{}
	switch view {
	case "cmc":
		labels = []string{"Laboratorium", "Status", "Tahun"}
	case "budget-outputs":
		labels = []string{"Rincian Output", "Tahun"}
		numeric = []string{"Pagu (Rp)", "Blokir (Rp)", "Serapan (%)"}
	case "survey":
		labels = []string{"Jenis Order", "Bidang", "Tahun Survei", "Pola Isian"}
		if metric == "answers" || metric == "scores" {
			labels = append([]string{"Pertanyaan", "Nilai Jawaban"}, labels...)
		}
		if metric == "comments" || metric == "topics" {
			labels = []string{"Bidang", "Jenis Order", "Tahun Survei"}
			if metric == "topics" {
				labels = append([]string{"Topik"}, labels...)
			}
		}
	case "deadlines":
		labels = []string{"Jenis Order", "Arah Perubahan", "Bidang", "Alasan"}
		if q.Get("direction") == "postponed" {
			labels = append(labels, "Alasan sumber", "Kelengkapan Alasan", "Pengukuran vs Target Lama", "Waktu Perubahan", "Pelaksana tercatat pada alat", "Penyelia tercatat pada alat", postponementPersonGroup, postponementStageGroup)
		}
		numeric = []string{"Selisih Target (hari)"}
	case "delays":
		labels = []string{"Jenis Order", "Bidang", "Lama Keterlambatan", "Pola tanggal snapshot", "Alat", "Pelanggan"}
		numeric = []string{"Keterlambatan (hari)"}
	case "services":
		labels = []string{"Jenis Order", "Bidang", "Jenis Layanan", "Status Analitik", "Alat / Skema", "Tahun Sumber"}
		if metric == "requests" {
			labels = append(labels, "Merek", "Model")
		}
		switch metric {
		case backlogV2Metric:
			labels = []string{backlogStatusGroup, "Kode Status", "Status SPARTA", backlogAgeGroup}
			numeric = []string{backlogAgeColumn}
		case "service-standards":
			labels = []string{"Bidang", "Tahap terlambat", "Hasil target akhir", "Kelengkapan monitoring review", "Status SPARTA"}
			for _, label := range serviceStandardLabels {
				labels = append(labels, "Status "+label)
			}
		case "service-stages":
			labels = []string{"Jenis Order", "Bidang", "Kelengkapan tanggal", "Status SPARTA", "Pelanggan", "Alat"}
			numeric = []string{"Durasi (hari kalender)"}
		case serviceTimingMetric:
			labels = []string{"Jenis Order", "Bidang", timingQualityGroup, timingDurationGroup, timingTargetGroup, "Status SPARTA", "Pelanggan", "Alat", "Cakupan pembaruan"}
			numeric = []string{"Durasi (hari kalender)"}
		case "request-outcomes":
			labels = []string{"Bidang", outcomeStatusGroup, outcomeReasonGroup, "Alasan utama", "Kelengkapan alasan", "Konflik status", "Tahun Pendaftaran"}
		case "queue":
			labels = []string{"Jenis Order", "Bidang", "Kelompok Umur", "Alat / Skema", "Tahun Sumber"}
			numeric = []string{"Umur Permohonan (hari)"}
		case "measurement":
			labels = []string{"Jenis Order", "Bidang", "Alat / Skema", "Tahun Sumber"}
			numeric = []string{"Lama Pengukuran (hari)"}
		case "locations":
			labels = []string{"Jenis Order", "Bidang", "Provinsi", "Penanda Insitu", "Tahun Sumber"}
		case "materials":
			labels = []string{"Bidang", "Produk BA", "Pelanggan", "Status SPARTA", "Tahun Sumber"}
			numeric = []string{"Nilai Tagihan", "Jumlah", "Nilai"}
		}
	case "recap":
		labels = []string{"Kelompok Pelanggan", "Nama Pemilik", "Tahun", "Bidang", "Rentang Tagihan", "Instansi", "Kategori Instansi"}
		numeric = []string{"Jumlah Sertifikat", "Nilai Tagihan"}
	case "history":
		labels = []string{"Jenis Order", "Jenis Pelanggan", "Bidang", "Nama Pemilik", "Tahun"}
	case "sparta":
		labels = []string{"Jenis Order", "Jenis Pelanggan", "Bidang", "Kantor Pelanggan", "Alat Pelanggan", "Status SPARTA"}
		switch q.Get("chartId") {
		case "sparta-duration":
			labels = append(labels, "Rentang durasi")
			numeric = []string{"Durasi (hari)"}
		case "sparta-target":
			labels = append([]string{"Kepatuhan target"}, labels...)
		case "sparta-survey":
			labels = append([]string{"Kelengkapan survei"}, labels...)
		case "sparta-instruments":
			labels = append(labels, "Merek", "Model")
		}
	case "activities", "validated":
		labels = []string{"Jenis Order", "Bidang", "Nama Petugas", "Nama Pelaksana", "Nama Penyelia", "Alasan", "Alasan Perubahan", "Arah Perubahan", "Status", "Disetujui Direktur"}
		if view == "validated" && q.Get("kind") == "revisi" {
			labels = append(labels, "Tahun Pengesahan Asal")
		}
		if q.Get("kind") == "billing" {
			numeric = []string{"Nilai Tagihan", "Harga Final"}
		}
	case "mrq":
		labels = []string{"Jenis Order", "Sublingkup", "Jenis data", "Jenis Pelanggan", "Pelanggan", "Layanan / Alat", "Nama Petugas", "Status", "Provinsi", "Penanda Insitu"}
		if metric == "pnbp" {
			numeric = []string{"Nilai Tagihan", "Harga Final"}
		}
	case "mrb":
		labels = []string{"Laboratorium", "Tahun Sumber", "Kategori", "Seri", "Status / Keterangan"}
		if metric == "maintenance-estimates" {
			labels = append(labels, maintenanceStatusGroup, maintenanceEstimateGroup)
		}
		switch metric {
		case "personnel", "gender", "cmc-profile", "cmc-count", "guidelines", "papers":
			// These categories already represent the laboratory or team.
			if q.Get("group") == "Laboratorium" {
				labels = withoutTableLabel(labels, "Kategori")
			} else {
				labels = withoutTableLabel(labels, "Laboratorium")
			}
		}
		if q.Get("group") != "Tahun Sumber" && (sameTableValues(data, "Kategori", "Tahun Sumber") || sameTableValues(data, "Seri", "Tahun Sumber")) {
			labels = withoutTableLabel(labels, "Tahun Sumber")
		}
	default:
		return
	}
	if tableHasOrderColumn(data) {
		for i := range data.Records {
			addOrderGroup(data, &data.Records[i])
		}
	}
	// Metadata makes an all-unknown source filterable too, without inventing an
	// order column on customer-year aggregates or supplementary report rows.
	for _, column := range data.Columns {
		if column.Label == "No. Order" && !containsTableLabel(data.Groups, "Jenis Order") {
			data.Groups = append(data.Groups, "Jenis Order")
			break
		}
	}
	for _, group := range []string{q.Get("group")} {
		if containsTableLabel(data.Groups, group) && !containsTableLabel(labels, group) {
			labels = append(labels, group)
		}
	}
	if contract, ok, _ := resolveDashboardChart(q); ok {
		for _, group := range []string{contract.Group, contract.SeriesGroup} {
			if group != "" && !containsTableLabel(labels, group) {
				labels = append(labels, group)
			}
		}
	}
	if q.Get("compareYears") == "1" {
		// These dimensions are prepared from the already authorized rows. A
		// source without a recorded year or date must not acquire an empty alias.
		available := map[string]bool{}
		for _, row := range data.Records {
			for _, field := range row.Details {
				available[field.Label] = true
			}
		}
		for _, label := range []string{"Tahun perbandingan", "Bulan kalender"} {
			if available[label] && !containsTableLabel(labels, label) {
				labels = append(labels, label)
			}
		}
	}
	data.FacetLabels, data.NumericLabels = labels, numeric
}

func tableFacetTitle(q url.Values, label string) string {
	if q.Get("view") != "mrb" {
		return ""
	}
	if q.Get("metric") == "pnbp-quarterly" {
		if label == "Kategori" {
			return "Triwulan"
		}
		if label == "Seri" {
			return "Tahun"
		}
	}
	if label == "Kategori" {
		return map[string]string{"personnel": "Tim", "gender": "Tim", "education": "Pendidikan terakhir", "positions": "Jabatan fungsional", "training": "Program kompetensi", "ilc": "Jenis perbandingan", "guidelines": "Laboratorium", "papers": "Laboratorium", "cmc-profile": "Laboratorium", "cmc-count": "Laboratorium", "certificates": "Tahun", "development": "Tahun", "recalibration": "Tahun", "maintenance": "Tahun", "pnbp": "Tahun", "budget": "Tahun", "pnbp-monthly": "Bulan", "sni": "Tahun penetapan", "iku": "Indikator", "maintenance-estimates": "Pekerjaan pemeliharaan"}[q.Get("metric")]
	}
	if label == "Seri" {
		return map[string]string{"gender": "Gender", "development": "Status pengembangan", "recalibration": "Tahap rekalibrasi", "maintenance": "Status pemeliharaan", "pnbp": "Target / capaian", "budget": "Pagu / penggunaan", "cmc-profile": "Tahun", "pnbp-monthly": "Tahun", "papers": "Tahun", "certificates": "Laboratorium"}[q.Get("metric")]
	}
	return ""
}

func withoutTableLabel(labels []string, remove string) []string {
	result := []string{}
	for _, label := range labels {
		if label != remove {
			result = append(result, label)
		}
	}
	return result
}

func sameTableValues(data *tableData, first, second string) bool {
	if len(data.Records) == 0 {
		return false
	}
	for _, row := range data.Records {
		a, b := tableFacetValue(data, row, first), tableFacetValue(data, row, second)
		if a == "" || a != b {
			return false
		}
	}
	return true
}

func containsTableLabel(labels []string, label string) bool {
	for _, value := range labels {
		if value == label {
			return true
		}
	}
	return false
}

func tableHasOrderColumn(data *tableData) bool {
	for _, column := range data.Columns {
		if column.Label == "No. Order" {
			return true
		}
	}
	return false
}

func addOrderGroup(data *tableData, row *tableRow) {
	if row.Groups == nil {
		row.Groups = map[string]string{}
	}
	kind := tableOrderKind(tableFacetValue(data, *row, "No. Order"))
	if _, exists := row.Groups["Jenis Order"]; !exists {
		row.Details = append(row.Details, mrqField{Label: "Jenis Order", Value: kind})
	}
	row.Groups["Jenis Order"] = kind
}
