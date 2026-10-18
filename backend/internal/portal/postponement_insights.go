package portal

import (
	"sort"
	"time"
)

type postponementMonthCount struct {
	Month  string `json:"month"`
	Events int    `json:"events"`
}

type postponementExtensionBin struct {
	Label  string `json:"label"`
	Events int    `json:"events"`
}

// The caller supplies the complete filtered event cohort, before table paging.
// Extension is a change of target in calendar days, not elapsed service time.
func addPostponementInsights(review *postponementReview, data *tableData) {
	review.Monthly = []postponementMonthCount{}
	review.ExtensionBins = []postponementExtensionBin{{Label: "1–7"}, {Label: "8–14"}, {Label: "15–30"}, {Label: "31–60"}, {Label: "61–90"}, {Label: ">90"}}
	daysColumn := -1
	for i, column := range data.Columns {
		if column.Label == "Selisih Target (hari)" {
			daysColumn = i
		}
	}
	months := map[string]int{}
	var first, last time.Time
	values := []float64{}
	for _, row := range data.Records {
		if day, ok := reviewTargetDay(row.Date); ok {
			months[day.Format("2006-01")]++
			if first.IsZero() || day.Before(first) {
				first = day
			}
			if last.IsZero() || day.After(last) {
				last = day
			}
		} else {
			review.UndatedEvents++
		}
		if daysColumn < 0 || daysColumn >= len(row.Cells) {
			continue
		}
		days, valid := parseTableNumber(row.Cells[daysColumn])
		if !valid || days <= 0 {
			continue
		}
		values = append(values, days)
		bin := 5
		for i, ceiling := range []float64{7, 14, 30, 60, 90} {
			if days <= ceiling {
				bin = i
				break
			}
		}
		review.ExtensionBins[bin].Events++
	}
	if !first.IsZero() {
		review.FirstDate, review.LastDate = first.Format("2006-01-02"), last.Format("2006-01-02")
		review.LastMonthPartial = last.AddDate(0, 0, 1).Month() == last.Month()
		// Preserve time spacing within the observed range; never add future months.
		for month := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, time.UTC); month.Format("2006-01") <= last.Format("2006-01"); month = month.AddDate(0, 1, 0) {
			review.Monthly = append(review.Monthly, postponementMonthCount{month.Format("2006-01"), months[month.Format("2006-01")]})
		}
	}
	review.ExtensionEvents = len(values)
	if len(values) > 0 {
		sort.Float64s(values)
		middle := len(values) / 2
		median := values[middle]
		if len(values)%2 == 0 {
			median = (values[middle-1] + values[middle]) / 2
		}
		review.MedianExtensionDays = &median
	}
}
