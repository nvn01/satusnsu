package portal

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
)

type dashboardChartContract struct {
	View, Metric, Group, Type, Title, Color string
	Limit                                   int
	Order                                   []string
	Period                                  string
	SeriesGroup                             string
	SeriesLabels, SeriesColors              []string
	Percentage                              bool
}

// Every dashboard export names its source presentation, including its grain.
// The contract controls presentation only; values are aggregated from source rows.
var dashboardChartContracts = map[string]dashboardChartContract{
	"history-year":        {View: "history", Group: "Tahun", Type: "column", Title: "Sertifikat menurut tahun", Color: "119CD9"},
	"history-quarters":    {View: "history", Group: "Triwulan", Type: "column", Title: "Sertifikat per triwulan", Color: "056992", Period: "quarter"},
	"mrq-pnbp":            {View: "mrq", Metric: "pnbp", Group: "Sublingkup", Type: "doughnut", Title: "PNBP MRQ", Order: mrqScopeOrder},
	"mrq-order":           {View: "mrq", Metric: "requests", Group: "Status", Type: "doughnut", Title: "Order MRQ"},
	"mrq-requests-scope":  {View: "mrq", Metric: "requests", Group: "Sublingkup", Type: "bar", Title: "Permohonan per Sublingkup", Color: "056992", Order: mrqScopeOrder},
	"mrq-pnbp-scope":      {View: "mrq", Metric: "pnbp", Group: "Sublingkup", Type: "bar", Title: "PNBP per Sublingkup", Color: "DC5B41", Order: mrqScopeOrder},
	"mrq-grand-total":     {View: "mrq", Metric: "pnbp", Group: "Sublingkup", Type: "summary-table", Title: "Grand Total (Rp.)", Order: mrqScopeOrder},
	"mrq-insitu":          {View: "mrq", Metric: "insitu", Group: "Sublingkup", Type: "bar", Title: "Insitu", Color: "E09132", Order: mrqScopeOrder},
	"mrq-certificates":    {View: "mrq", Metric: "certificates", Group: "Sublingkup", Type: "bar", Title: "Jumlah Sertifikat", Color: "056992", Order: mrqScopeOrder},
	"mrq-customer-split":  {View: "mrq", Metric: "certificates", Group: "Sublingkup", Type: "stacked-bar", Title: "Internal vs Eksternal", Order: mrqScopeOrder, SeriesGroup: "Jenis Pelanggan", SeriesLabels: []string{"Eksternal", "Internal/antar lab", "Tidak diketahui"}, SeriesColors: []string{"056992", "7DA0B6", "DC5B41"}},
	"mrq-request-months":  {View: "mrq", Metric: "requests", Group: "Bulan", Type: "column", Title: "Daftar per Bulan", Color: "119CD9", Period: "month"},
	"mrq-comparison":      {View: "mrq", Metric: "comparison", Group: "Sublingkup", Type: "grouped-bar", Title: "Daftar vs. Sertifikat", Order: mrqScopeOrder, SeriesGroup: "Jenis data", SeriesLabels: []string{"Daftar (Permohonan)", "Sertifikat Disahkan"}, SeriesColors: []string{"056992", "DC5B41"}},
	"mrq-cert-months":     {View: "mrq", Metric: "certificates", Group: "Bulan", Type: "column", Title: "Jumlah Sertifikat per Bulan", Color: "056992", Period: "month"},
	"mrq-scope-months":    {View: "mrq", Metric: "certificates", Group: "Bulan", Type: "stacked-column", Title: "Jumlah Sertifikat per Bulan (Pembagian Sublingkup)", Period: "month", SeriesGroup: "Sublingkup", SeriesLabels: mrqScopeOrder, SeriesColors: tableDonutColors},
	"mrq-paid-customers":  {View: "mrq", Metric: "pnbp", Group: "Pelanggan", Type: "bar", Title: "Tagihan pelanggan eksternal terbesar", Color: "056992", Limit: 10},
	"mrq-order-customers": {View: "mrq", Metric: "requests", Group: "Pelanggan", Type: "bar", Title: "Permohonan pelanggan eksternal terbanyak", Color: "DC5B41", Limit: 10},
	"mrq-provinces":       {View: "mrq", Metric: "requests", Group: "Provinsi", Type: "bar", Title: "Order Per Provinsi Se-Indonesia", Color: "DC5B41"},
	"mrq-province-map":    {View: "mrq", Metric: "requests", Group: "Provinsi", Type: "map", Title: "Peta Order Per Provinsi"},
	"mrq-executor":        {View: "mrq", Metric: "executor", Group: "Nama Petugas", Type: "bar", Title: "Pelaksanaan", Color: "056992"},
	"mrq-supervisor":      {View: "mrq", Metric: "supervisor", Group: "Nama Petugas", Type: "bar", Title: "Penyeliaan", Color: "4F86A6"},
	"sparta-months":       {View: "sparta", Group: "Bulan", Type: "column", Title: "Sertifikat per bulan", Color: "056992", Period: "month"},
	"sparta-divisions":    {View: "sparta", Group: "Bidang", Type: "bar", Title: "Menurut bidang SNSU", Color: "DC5B41"},
	"sparta-instruments":  {View: "sparta", Group: "Alat Pelanggan", Type: "bar", Title: "Alat pelanggan terbanyak", Color: "056992", Limit: 8},
	"sparta-customers":    {View: "sparta", Group: "Kantor Pelanggan", Type: "bar", Title: "Kantor pelanggan eksternal terbanyak", Color: "4F86A6", Limit: 8},
	"sparta-duration":     {View: "sparta", Group: "Rentang durasi", Type: "bar", Title: "Durasi penyelesaian", Color: "E09132", Order: []string{"0–30 hari", "31–60 hari", "61–90 hari", "91–180 hari", ">180 hari"}},
	"sparta-status":       {View: "sparta", Group: "Status SPARTA", Type: "bar", Title: "Status pada sertifikat", Color: "056992"},
	"sparta-target":       {View: "sparta", Group: "Bidang", Type: "target", Title: "Target selesai pada ekspor", SeriesGroup: "Kepatuhan target", SeriesLabels: []string{"Sesuai target", "Melewati target"}, SeriesColors: []string{"056992", "DC5B41"}, Percentage: true},
	"sparta-survey":       {View: "sparta", Group: "Ringkasan", Type: "progress", Title: "Tanggal survei terisi", Order: []string{"Tanggal survei"}, SeriesGroup: "Kelengkapan survei", SeriesLabels: []string{"Terisi", "Belum terisi"}, SeriesColors: []string{"119CD9", "D8DEE3"}},
}

func resolveDashboardChart(query url.Values) (dashboardChartContract, bool, error) {
	id := query.Get("chartId")
	if id == "" {
		return dashboardChartContract{}, false, nil
	}
	contract, ok := dashboardChartContracts[id]
	if id == "activity-months" || id == "validated-quarters" {
		colors := map[string]string{"billing": "119CD9", "pelaksana": "056992", "penyelia": "4F86A6", "target-selesai": "DC5B41", "target-terima": "E09132", "target_selesai": "DC5B41", "target_terima": "E09132", "revisi": "7DA0B6", "tagihan": "119CD9"}
		contract = dashboardChartContract{View: "activities", Group: "Bulan", Type: "column", Period: "month-of-year", Color: colors[query.Get("kind")]}
		if id == "validated-quarters" {
			contract.View, contract.Group, contract.Period = "validated", "Triwulan", "quarter"
		}
		ok = contract.Color != ""
	}
	if !ok || contract.View != query.Get("view") || contract.Metric != "" && contract.Metric != query.Get("metric") {
		return dashboardChartContract{}, false, errors.New("Diagram tidak sesuai sumber tabel")
	}
	return contract, true, nil
}

var dashboardMonthNames = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

func normalizeDashboardChartPeriod(data *tableData, contract dashboardChartContract) {
	data.Chart.MonthOfYear = contract.Period == "month-of-year"
	if data.Chart.MonthOfYear {
		// The source-history dashboard groups calendar months across the snapshot,
		// including older events. Their full source dates remain visible in Data.
		for _, row := range data.Records {
			if day := tableDay(row.Date); day != "" {
				row.Groups[contract.Group] = dashboardMonthNames[int((day[5]-'0')*10+day[6]-'0')-1]
			}
		}
	}
}

func applyDashboardChart(data *tableData, query url.Values, contract dashboardChartContract) {
	normalizeDashboardChartPeriod(data, contract)
	data.Chart.Currency = contract.Metric == "pnbp"
	if !data.Chart.Currency {
		data.Chart.ValueLabel = "Jumlah baris"
	}
	// Rebuild without generic top-12/remainder truncation so a ranked export has
	// the same category limit as its dashboard, while Data retains every row.
	values := map[string]float64{}
	for _, row := range data.Records {
		label := row.Groups[contract.Group]
		// Unmapped addresses remain in Data and its coverage count, not the map.
		if contract.Group == "Provinsi" && label == "Belum terpetakan" {
			continue
		}
		if label == "" || label == "–" {
			label = "Tidak tercatat"
		}
		value := 1.0
		if data.Chart.Currency && data.AmountCol >= 0 {
			value = tableNumber(row.Cells[data.AmountCol])
		}
		values[label] += value
	}
	applyDashboardValues(data, query, contract, values)
}

func applyDashboardValues(data *tableData, query url.Values, contract dashboardChartContract, values map[string]float64) {
	points := []tablePoint{}
	for label, value := range values {
		points = append(points, tablePoint{Label: label, Value: value, Color: contract.Color})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].Value == points[j].Value {
			return points[i].Label < points[j].Label
		}
		return points[i].Value > points[j].Value
	})
	order := contract.Order
	if contract.Period == "month-of-year" {
		order = []string{}
		for index, name := range dashboardMonthNames {
			if query.Get("month") == "" || query.Get("month") == "0" || query.Get("month") == fmt.Sprint(index+1) {
				order = append(order, name)
			}
		}
	}
	if contract.Period == "month" {
		order = []string{}
		monthFilter := query.Get("month")
		if query.Get("view") == "sparta" && query.Get("dimension") == "month" {
			monthFilter = query.Get("value")
		}
		for month := 1; month <= 12; month++ {
			if monthFilter == "" || monthFilter == "0" || monthFilter == fmt.Sprint(month) {
				order = append(order, fmt.Sprintf("2026-%02d", month))
			}
		}
	}
	if contract.Period == "quarter" {
		order = []string{}
		for quarter := 1; quarter <= 4; quarter++ {
			if query.Get("quarter") == "" || query.Get("quarter") == "0" || query.Get("quarter") == fmt.Sprint(quarter) {
				order = append(order, fmt.Sprintf("TW %d", quarter))
			}
		}
	}
	if len(order) > 0 {
		ordered := []tablePoint{}
		seen := map[string]bool{}
		choices := map[string][]string{}
		_ = json.Unmarshal([]byte(query.Get("filters")), &choices)
		for _, label := range order {
			seen[label] = true
			if selected := choices[contract.Group]; len(selected) > 0 {
				matched := false
				for _, value := range selected {
					matched = matched || label == value
				}
				if !matched {
					continue
				}
			}
			if query.Get("scope") != "" && contract.Group == "Sublingkup" && query.Get("scope") != label {
				continue
			}
			value := values[label]
			if contract.Type == "doughnut" || contract.Type == "summary-table" {
				if value == 0 {
					continue
				}
			}
			ordered = append(ordered, tablePoint{Label: label, Value: value, Color: contract.Color})
		}
		for _, point := range points {
			if !seen[point.Label] && point.Label != "Tanpa tanggal" {
				ordered = append(ordered, point)
			}
		}
		points = ordered
	}
	if contract.Limit > 0 && len(points) > contract.Limit {
		points = points[:contract.Limit]
	}
	data.Chart.Points, data.Chart.Type, data.Chart.Percentage = points, contract.Type, contract.Percentage
	if contract.Title != "" {
		data.Chart.Title = contract.Title
	}
	if query.Get("quarter") != "" && query.Get("quarter") != "0" && contract.View == "mrq" {
		data.Chart.Title += " TW" + query.Get("quarter")
	}
	if contract.Type == "doughnut" {
		for i := range data.Chart.Points {
			data.Chart.Points[i].Color = tableDonutColors[i%len(tableDonutColors)]
		}
	}
	if contract.Type == "summary-table" {
		data.Chart.RecordCount = data.Total
	}
	if contract.SeriesGroup != "" {
		data.Chart.SeriesGroup, data.Chart.Series = contract.SeriesGroup, []tableSeries{}
		for index, label := range contract.SeriesLabels {
			series := tableSeries{Label: label, Color: contract.SeriesColors[index], Values: make([]float64, len(points))}
			for pointIndex, point := range points {
				for _, row := range data.Records {
					if row.Groups[contract.Group] == point.Label && row.Groups[contract.SeriesGroup] == label {
						series.Values[pointIndex]++
					}
				}
			}
			data.Chart.Series = append(data.Chart.Series, series)
		}
		if contract.Type == "target" {
			// The dashboard percentage denominator is known targets only.
			for index := range data.Chart.Points {
				data.Chart.Points[index].Value = 0
				for _, series := range data.Chart.Series {
					data.Chart.Points[index].Value += series.Values[index]
				}
			}
		}
	}
	configureDashboardChartCoverage(data, contract)
}
