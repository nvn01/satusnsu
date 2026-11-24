package portal

import (
	"errors"
	"net/url"
)

var tableDonutColors = []string{"056992", "4F86A6", "7DA0B6", "A9BECB", "D8DEE3", "E5B8A4", "DF8C6D", "DC5B41"}

// The dashboard supplies a presentation contract; titles never choose a chart.
// Values still come exclusively from the complete, filtered source selection.
func configureTableChart(data *tableData, query url.Values) error {
	kind := query.Get("chartType")
	if kind == "" {
		kind = data.Chart.Type
	}
	if (data.Chart.Group == postponementPersonGroup || data.Chart.Group == postponementStageGroup) && kind != "bar" {
		return errors.New("Pengunduran per pelaksana dan indikasi tahap memakai batang horizontal; relasi orang tidak aditif")
	}
	if isOutcomeQuery(query) && kind != "bar" && kind != "column" {
		return errors.New("Analisis pendaftaran memakai batang atau kolom berdasarkan status atau alasan sumber")
	}
	switch kind {
	case "target":
		if !isServiceTiming(query) || query.Get("timing") != "target" {
			return errors.New("Diagram target membutuhkan perbandingan tanggal pengesahan dan target selesai")
		}
	case "likert":
		if query.Get("view") != "survey" || query.Get("metric") != "scores" || data.Chart.Group != "Pertanyaan" {
			return errors.New("Skor survei membutuhkan jawaban per pertanyaan dalam satu pola isian")
		}
	case "bar", "column", "doughnut", "pie":
	case "line":
		if query.Get("view") != "mrb" && !(query.Get("view") == "history" && (data.Chart.Group == "Bulan" || data.Chart.Group == "Triwulan" || data.Chart.Group == "Tahun")) {
			return errors.New("Diagram garis membutuhkan rekap MRB atau riwayat sertifikat menurut waktu")
		}
	case "grouped-column", "bullet", "dot", "heatmap":
		if query.Get("view") != "mrb" {
			return errors.New("Diagram membutuhkan sumber rekap MRB")
		}
	case "stacked-column":
		if query.Get("view") != "mrb" {
			return errors.New("Diagram membutuhkan sumber rekap MRB")
		}
	case "map":
		if data.Chart.Group != "Provinsi" {
			return errors.New("Peta membutuhkan kelompok provinsi")
		}
	case "stacked-bar":
		if query.Get("view") != "mrq" || query.Get("metric") != "certificates" || data.Chart.Group != "Sublingkup" {
			return errors.New("Diagram bertumpuk membutuhkan sertifikat per sublingkup")
		}
	case "summary-table":
		if query.Get("view") != "mrq" || query.Get("metric") != "pnbp" || data.Chart.Group != "Sublingkup" || !data.Chart.Currency {
			return errors.New("Ringkasan PNBP membutuhkan tagihan per sublingkup")
		}
	default:
		return errors.New("Jenis diagram tidak valid")
	}
	data.Chart.Type = kind
	if query.Get("view") == "mrq" && data.Chart.Group == "Sublingkup" && (kind == "doughnut" || kind == "pie" || kind == "stacked-bar" || kind == "summary-table") {
		original := data.Chart.Points
		values := map[string]tablePoint{}
		for _, point := range data.Chart.Points {
			values[point.Label] = point
		}
		data.Chart.Points = []tablePoint{}
		ordered := map[string]bool{}
		for _, scope := range mrqScopeOrder {
			ordered[scope] = true
			point, exists := values[scope]
			if !exists {
				point = tablePoint{Label: scope}
			}
			if (kind == "stacked-bar" && data.Total > 0 && (query.Get("scope") == "" || query.Get("scope") == scope)) || (exists && point.Value > 0) {
				data.Chart.Points = append(data.Chart.Points, point)
			}
		}
		for _, point := range original {
			if !ordered[point.Label] {
				data.Chart.Points = append(data.Chart.Points, point)
			}
		}
	}
	if kind == "doughnut" || kind == "pie" {
		for index := range data.Chart.Points {
			data.Chart.Points[index].Color = tableDonutColors[index%len(tableDonutColors)]
		}
	}
	if kind == "summary-table" {
		data.Chart.Title = "Grand Total (Rp.)"
		data.Chart.RecordCount = data.Total
	}
	if kind == "stacked-bar" {
		data.Chart.Title = "Internal vs Eksternal"
		data.Chart.SeriesGroup = "Jenis Pelanggan"
		for index, label := range []string{"Eksternal", "Internal/antar lab", "Tidak diketahui"} {
			series := tableSeries{Label: label, Color: []string{"056992", "7DA0B6", "DC5B41"}[index], Values: make([]float64, len(data.Chart.Points))}
			for pointIndex, point := range data.Chart.Points {
				for _, row := range data.Records {
					if row.Groups[data.Chart.Group] == point.Label && row.Groups[data.Chart.SeriesGroup] == label {
						series.Values[pointIndex]++
					}
				}
			}
			data.Chart.Series = append(data.Chart.Series, series)
		}
	}
	return nil
}
