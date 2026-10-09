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
	case "deadlines":
		labels = []string{"Jenis Order", "Arah Perubahan", "Bidang", "Alasan"}
		numeric = []string{"Selisih Target (hari)"}
	case "delays":
		labels = []string{"Jenis Order", "Bidang", "Lama Keterlambatan", "Alat", "Pelanggan"}
		numeric = []string{"Keterlambatan (hari)"}
	case "services":
		labels = []string{"Jenis Order", "Bidang", "Jenis Layanan", "Status Analitik", "Alat / Skema", "Tahun Sumber"}
		switch metric {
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
		labels = []string{"Jenis Order", "Bidang", "Kantor Pelanggan", "Alat Pelanggan", "Status SPARTA"}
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
	default:
		return
	}
	for i := range data.Records {
		row := &data.Records[i]
		order := tableFacetValue(data, *row, "No. Order")
		if row.Groups == nil {
			row.Groups = map[string]string{}
		}
		for _, column := range data.Columns {
			if column.Label == "No. Order" {
				if _, exists := row.Groups["Jenis Order"]; !exists {
					row.Details = append(row.Details, mrqField{Label: "Jenis Order", Value: tableOrderKind(order)})
				}
				row.Groups["Jenis Order"] = tableOrderKind(order)
				break
			}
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
	data.FacetLabels, data.NumericLabels = labels, numeric
}

func tableFacetTitle(q url.Values, label string) string {
	if q.Get("view") != "mrb" {
		return ""
	}
	if label == "Kategori" {
		return map[string]string{"personnel": "Tim", "gender": "Tim", "education": "Pendidikan terakhir", "positions": "Jabatan fungsional", "training": "Program kompetensi", "ilc": "Jenis perbandingan", "guidelines": "Laboratorium pada grafik", "papers": "Laboratorium pada grafik", "sni": "Tahun penetapan", "iku": "Indikator", "maintenance-estimates": "Pekerjaan pemeliharaan"}[q.Get("metric")]
	}
	if label == "Seri" {
		return map[string]string{"gender": "Gender", "development": "Status pengembangan", "recalibration": "Tahap rekalibrasi", "maintenance": "Status pemeliharaan", "pnbp": "Target / capaian", "budget": "Pagu / penggunaan"}[q.Get("metric")]
	}
	return ""
}

func containsTableLabel(labels []string, label string) bool {
	for _, value := range labels {
		if value == label {
			return true
		}
	}
	return false
}
