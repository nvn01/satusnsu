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

// These are presentation cues, not new SLA definitions or changes to source
// classifications. A postponed target is an event to review, not a failed SLA.
func configureTableVisual(data *tableData, q url.Values) {
	chart := &data.Chart
	view, metric, group := q.Get("view"), q.Get("metric"), chart.Group
	if view == "history" && group == "Tahun" || view == "services" && (group == "Tahun Sumber" || group == "Bulan") {
		if chartHasTimeAxis(*chart, q) && len(chart.Points) > 1 {
			chart.Type = "line"
			sortChartPoints(chart, func(label string) string { return label })
		}
	}
	if view == "sparta" && q.Get("chartId") == "sparta-months" {
		chart.Type = "line"
		// Zero-filled calendar slots beyond the last observed certificate are
		// outside this partial export. Do not imply a collapse in production.
		if data.Period != nil && len(data.Period.LastDate) >= 7 {
			lastMonth := data.Period.LastDate[:7]
			for i := range chart.Points {
				if chart.Points[i].Label > lastMonth && chart.Points[i].Value == 0 {
					chart.Points[i].Missing = true
				}
			}
		}
	}
	composition := view == "services" && (metric == "requests" && (group == "Jenis Layanan" || group == "Status Analitik") || metric == "locations" && group == "Penanda Insitu") || view == "recap" && metric == "frequency" && group == "Kelompok Pelanggan"
	if composition && len(chart.Points) > 1 && len(chart.Points) <= 5 && !chart.Currency && len(chart.Series) == 0 {
		chart.Type = "doughnut"
	}
	if view == "services" && metric == "queue" && group == "Kelompok Umur" {
		sortChartPoints(chart, ageChartOrder)
	}
	palette := []string{"056992", "4F86A6", "547D70", "7273A5", "91AABD"}
	for i := range chart.Points {
		point := &chart.Points[i]
		if chart.Type == "doughnut" {
			point.Color = palette[i%len(palette)]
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
			case "Dibatalkan", "Ditolak":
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
	if q.Get("view") == "mrb" && q.Get("metric") == "pnbp-monthly" && chart.Group == "Kategori" {
		return true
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
