package portal

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
)

const chartDanger = "C43D3D"
const chartWarning = "B77916"
const chartUnknown = "80919F"
const chartCancelled = "C86A3B"

var chartCompositionColors = []string{"056992", "547D70", "7273A5", "B77916", "80919F"}

func chartStageColor(label string) string {
	switch label {
	case "Selesai tercatat":
		return "547D70"
	case "Alat diterima":
		return "7273A5"
	case "Pengiriman":
		return chartWarning
	case "Status belum diisi":
		return chartUnknown
	default:
		return "056992"
	}
}

func chartCanShowComposition(chart tableChart) bool {
	if len(chart.Series) != 0 || len(chart.Points) == 0 || len(chart.Points) > 5 || chart.Percentage || chart.Overlapping {
		return false
	}
	total := 0.0
	for _, point := range chart.Points {
		if point.Missing || point.Remainder || point.Value < 0 {
			return false
		}
		total += point.Value
	}
	return total > 0
}

// These are presentation cues, not new SLA definitions or changes to source
// classifications. A postponed target is an event to review, not a failed SLA.
func configureTableVisual(data *tableData, q url.Values) {
	chart := &data.Chart
	view, metric, group := q.Get("view"), q.Get("metric"), chart.Group
	// Status series partition the actual records of one source year. Across
	// years, keep the original stacks instead of collapsing periods into a pie.
	stages := view == "mrb" && (metric == "development" || metric == "recalibration" || metric == "maintenance")
	if stages {
		for i := range chart.Series {
			chart.Series[i].Color = chartStageColor(chart.Series[i].Label)
		}
		if group == "Kategori" && q.Get("year") != "" && q.Get("year") != "0" && len(chart.Points) == 1 && len(data.Records) > 0 {
			status := buildTableChart(data, "Seri")
			if chartCanShowComposition(status) {
				status.Type, status.Title, status.ValueLabel, status.GroupLabel = "pie", chart.Title, chart.ValueLabel, "Status catatan"
				if metric == "maintenance" {
					status.Type = "bar"
				}
				data.Chart = status
				chart, group = &data.Chart, "Seri"
			}
		}
	}
	annual := metric == "pnbp" || metric == "budget" || metric == "certificates" || metric == "sni" || metric == "training"
	if view == "mrb" && group == "Kategori" && annual && (len(chart.Points) >= 3 || metric == "training" && len(chart.Points) >= 2) && chartHasTimeAxis(*chart, q) {
		chart.Type = "line"
		sortChartPoints(chart, func(label string) string { return label })
	}
	if view == "mrb" && metric == "budget" && group == "Kategori" && (q.Get("chartType") == "" || q.Get("chartType") == "grouped-column") {
		chart.Type = "grouped-column"
	}
	if view == "history" && group == "Tahun" || view == "services" && (group == "Tahun Sumber" || group == "Bulan") {
		if chartHasTimeAxis(*chart, q) && len(chart.Points) > 1 {
			chart.Type = "line"
			sortChartPoints(chart, func(label string) string { return label })
		}
	}
	if view == "sparta" && q.Get("chartId") == "sparta-months" {
		chart.Type = "line"
		configureDashboardChartCoverage(data, dashboardChartContracts["sparta-months"])
	}
	if view == "validated" && group == "Triwulan" && len(chart.Points) > 1 && chartHasTimeAxis(*chart, q) {
		chart.Type = "line"
		sortChartPoints(chart, func(label string) string { return label })
	}
	composition := view == "services" && (metric == "requests" && (group == "Jenis Layanan" || group == "Status Analitik") || metric == "locations" && group == "Penanda Insitu") || view == "recap" && metric == "frequency" && group == "Kelompok Pelanggan"
	if composition && chartCanShowComposition(*chart) && !chart.Currency {
		chart.Type = "pie"
	}
	if chart.Type == "doughnut" && chartCanShowComposition(*chart) {
		chart.Type = "pie"
	}
	if view == "services" && (metric == "queue" || metric == backlogV2Metric) && group == backlogAgeGroup {
		sortChartPoints(chart, ageChartOrder)
	}
	for i := range chart.Points {
		point := &chart.Points[i]
		if view == "deadlines" && q.Get("direction") == "postponed" && (group == postponementPersonGroup || group == postponementStageGroup) {
			// Director charts describe associations/date indications, not blame or
			// an official late-status warning. Keep unknown date evidence neutral.
			continue
		}
		if chart.Type == "pie" || chart.Type == "doughnut" {
			point.Color = chartCompositionColors[i%len(chartCompositionColors)]
		}
		if stages && group == "Seri" {
			point.Color = chartStageColor(point.Label)
		}
		if view == "delays" {
			point.Color, point.Attention = chartDanger, "danger"
		} else if view == "deadlines" {
			if q.Get("direction") == "postponed" || group == "Arah Perubahan" && point.Label == "Dimundurkan" {
				point.Color, point.Attention = chartWarning, "warning"
			} else {
				point.Color = "056992"
			}
		} else if view == "services" && metric == "requests" && group == "Status Analitik" {
			switch point.Label {
			case "Dibatalkan":
				point.Color, point.Attention = chartCancelled, "danger"
			case "Ditolak":
				point.Color, point.Attention = chartDanger, "danger"
			case "Masih diproses":
				point.Color, point.Attention = chartWarning, "warning"
			case "Tidak tercatat":
				point.Color, point.Attention = chartUnknown, "unknown"
			default:
				point.Color = "056992"
			}
		} else if view == "services" && metric == "queue" && group == "Kelompok Umur" {
			switch ageChartOrder(point.Label) {
			case "4":
				point.Color, point.Attention = chartDanger, "danger"
			case "3":
				point.Color, point.Attention = chartWarning, "warning"
			case "9":
				point.Color, point.Attention = chartUnknown, "unknown"
			default:
				point.Color = "056992"
			}
		} else if view == "sparta" && q.Get("chartId") == "sparta-divisions" {
			point.Color = "056992"
		}
	}
	if view == "sparta" && q.Get("chartId") == "sparta-target" {
		for i := range chart.Series {
			if chart.Series[i].Label == "Melewati target" {
				chart.Series[i].Color = chartDanger
			}
		}
	}
}

func ageChartOrder(label string) string {
	label = strings.NewReplacer("–", "-", "—", "-").Replace(label)
	for i, prefix := range []string{"0-30", "31-60", "61-90", "91-180", ">180"} {
		if strings.HasPrefix(label, prefix) {
			return strconv.Itoa(i)
		}
	}
	return "9"
}

func sortChartPoints(chart *tableChart, key func(string) string) {
	order := make([]int, len(chart.Points))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return key(chart.Points[order[i]].Label) < key(chart.Points[order[j]].Label) })
	points := append([]tablePoint(nil), chart.Points...)
	for i, old := range order {
		chart.Points[i] = points[old]
	}
	for s := range chart.Series {
		values := append([]float64(nil), chart.Series[s].Values...)
		missing := append([]bool(nil), chart.Series[s].Missing...)
		for i, old := range order {
			chart.Series[s].Values[i] = values[old]
			if len(missing) > old {
				chart.Series[s].Missing[i] = missing[old]
			}
		}
	}
}

func chartHasTimeAxis(chart tableChart, q url.Values) bool {
	if q.Get("view") == "mrb" && chart.Group == "Kategori" {
		switch q.Get("metric") {
		case "pnbp-monthly", "pnbp-quarterly":
			return true
		case "pnbp", "budget", "certificates", "sni", "training":
			for _, p := range chart.Points {
				if year, err := strconv.Atoi(p.Label); err != nil || year < 2000 || year > 2100 {
					return false
				}
			}
			return len(chart.Points) > 1
		}
	}
	switch chart.Group {
	case "Tahun", "Tahun Sumber", "Bulan", "Triwulan":
		for _, p := range chart.Points {
			if p.Remainder || p.Label == "Tanpa tanggal" || p.Label == "Tidak tercatat" || p.Label == "Lintas periode" {
				return false
			}
		}
		return true
	}
	return false
}

// ILC observations count documented participation, not measurement results.
// Each cell can drill down using the original kind and laboratory columns.
func configureILCComparison(data *tableData) {
	if data.Chart.Group != "Kategori" {
		return
	}
	data.Chart.GroupLabel = "Jenis perbandingan"
	data.Chart.SeriesGroup = "Laboratorium"
	data.Chart.Series = nil
	labs := []string{}
	for _, row := range data.Records {
		lab := row.Groups["Laboratorium"]
		if lab != "" && !containsTableLabel(labs, lab) {
			labs = append(labs, lab)
		}
	}
	sort.Strings(labs)
	colors := []string{"056992", "4F86A6", "547D70", "7273A5", "91AABD"}
	for i, lab := range labs {
		series := tableSeries{Label: lab, Color: colors[i%len(colors)], Values: make([]float64, len(data.Chart.Points))}
		for c, point := range data.Chart.Points {
			for _, row := range data.Records {
				if row.Groups["Kategori"] == point.Label && row.Groups["Laboratorium"] == lab && row.Cells[4] != nil {
					series.Values[c] += tableNumber(row.Cells[4])
				}
			}
		}
		data.Chart.Series = append(data.Chart.Series, series)
	}
}
