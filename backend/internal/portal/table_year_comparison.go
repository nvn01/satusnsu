package portal

import (
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

func validateTableYears(q url.Values) error {
	if _, err := reportingperiod.Parse(q.Get("years")); err != nil {
		return err
	}
	if q.Get("years") != "" && q.Get("year") != "0" {
		return errors.New("Pilihan tahun membutuhkan cakupan seluruh tahun sumber")
	}
	return nil
}

// Customer tiers are annual source cohorts, not the year of their latest
// certificate. Other selectors use their recorded year before falling back to
// the appropriate source date. Undated rows never acquire an invented year.
func tableReportingYear(row tableRow, q url.Values) int {
	labels := []string{"Tahun Sumber", "Tahun", "Tahun Survei"}
	if q.Get("view") == "recap" {
		labels = []string{"Tahun"}
	}
	for _, label := range labels {
		if raw := row.Groups[label]; len(raw) == 4 {
			if year, err := strconv.Atoi(raw); err == nil {
				return year
			}
		}
	}
	if day := tableDay(row.Date); day != "" {
		year, _ := strconv.Atoi(day[:4])
		return year
	}
	return 0
}

func filterTableYears(data *tableData, q url.Values) error {
	if err := validateTableYears(q); err != nil {
		return err
	}
	if q.Get("years") == "" {
		return nil
	}
	years, _ := reportingperiod.Parse(q.Get("years"))
	if len(years) == 0 {
		return nil
	}
	rows := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		if reportingperiod.Contains(years, tableReportingYear(row, q)) {
			rows = append(rows, row)
		}
	}
	data.Records = rows
	return nil
}

func prepareTableYearComparison(data *tableData, q url.Values) {
	if q.Get("compareYears") != "1" {
		return
	}
	for i := range data.Records {
		row := &data.Records[i]
		year := tableReportingYear(*row, q)
		if row.Groups == nil {
			row.Groups = map[string]string{}
		}
		if year != 0 {
			row.Groups["Tahun perbandingan"] = strconv.Itoa(year)
			row.Details = append(row.Details, mrqField{Label: "Tahun perbandingan", Value: strconv.Itoa(year)})
		}
		if day := tableDay(row.Date); day != "" {
			month, _ := strconv.Atoi(day[5:7])
			row.Groups["Bulan kalender"] = dashboardMonthNames[month-1]
			row.Details = append(row.Details, mrqField{Label: "Bulan kalender", Value: dashboardMonthNames[month-1]})
		}
	}
}

func configureTableYearComparison(data *tableData, q url.Values) {
	if q.Get("compareYears") != "1" || len(data.Records) == 0 {
		return
	}
	group := data.Chart.Group
	if group == "Tahun" || group == "Tahun Sumber" {
		data.Chart.Type = "column"
		sort.Slice(data.Chart.Points, func(i, j int) bool { return data.Chart.Points[i].Label < data.Chart.Points[j].Label })
		return
	}
	// Preserve source-defined ratios and multi-dimensional status contracts.
	if data.Chart.Percentage || data.Chart.Overlapping || data.Chart.SeriesGroup != "" || data.Chart.Type == "likert" {
		return
	}
	years, _ := reportingperiod.Parse(q.Get("years"))
	seen := map[int]bool{}
	for _, row := range data.Records {
		if y := tableReportingYear(row, q); y != 0 {
			seen[y] = true
		}
	}
	if len(years) == 0 {
		for y := range seen {
			years = append(years, y)
		}
		sort.Ints(years)
	}
	if len(years) < 2 {
		return
	}
	points := append([]tablePoint{}, data.Chart.Points...)
	month := group == "Bulan"
	if month {
		points = []tablePoint{}
		for _, label := range dashboardMonthNames {
			points = append(points, tablePoint{Label: label})
		}
	}
	index, remainder := map[string]int{}, -1
	for i, p := range points {
		if p.Remainder {
			remainder = i
		} else {
			index[p.Label] = i
		}
	}
	series := []tableSeries{}
	colors := []string{"056992", "dc5b41", "547d70", "7273a5", "b77b18", "8299a8"}
	for yi, year := range years {
		s := tableSeries{Label: strconv.Itoa(year), Color: colors[yi%len(colors)], Values: make([]float64, len(points)), Missing: make([]bool, len(points))}
		known := make([]bool, len(points))
		present := make([]bool, len(points))
		for _, row := range data.Records {
			if tableReportingYear(row, q) != year {
				continue
			}
			label := row.Groups[group]
			if strings.TrimSpace(label) == "" || label == "–" {
				label = "Tidak tercatat"
			}
			if month {
				day := tableDay(row.Date)
				if day == "" {
					continue
				}
				n, _ := strconv.Atoi(day[5:7])
				label = dashboardMonthNames[n-1]
			}
			i, ok := index[label]
			if !ok {
				i = remainder
			}
			if i < 0 {
				continue
			}
			value := 1.0
			if data.WeightCol != nil {
				value = tableNumber(row.Cells[*data.WeightCol])
			}
			available := true
			if data.Chart.Currency {
				value, available = parseTableNumber(row.Cells[data.AmountCol])
			}
			known[i] = known[i] || available
			present[i] = true
			s.Values[i] += value
		}
		for i := range points {
			s.Missing[i] = !seen[year] || data.Chart.Currency && present[i] && !known[i]
			if month && data.Period != nil {
				cutoff := data.Period.Cutoff
				if cutoff == "" {
					cutoff = data.Period.LastDate
				}
				if len(cutoff) >= 7 && strconv.Itoa(year) == cutoff[:4] {
					last, _ := strconv.Atoi(cutoff[5:7])
					if i+1 > last && s.Values[i] == 0 {
						s.Missing[i] = true
					}
				}
			}
		}
		series = append(series, s)
	}
	for i := range points {
		points[i].Value = 0
		points[i].Missing = true
		for _, s := range series {
			points[i].Value += s.Values[i]
			if !s.Missing[i] {
				points[i].Missing = false
			}
		}
	}
	data.Chart.Points, data.Chart.Series, data.Chart.SeriesGroup = points, series, "Tahun perbandingan"
	if month {
		data.Chart.Group = "Bulan kalender"
		data.Chart.GroupLabel = "Bulan"
	}
	data.Chart.Type = "grouped-column"
	if month {
		data.Chart.Type = "line"
	} else if len(points) > 6 || len(years) > 3 {
		data.Chart.Type = "heatmap"
	}
}
