package portal

import (
	"errors"
	"net/url"
	"strings"
)

// customerType is a source-cohort filter. Unlike a table click/search, it must
// survive full exports and the presentation-source request and run before any
// period, facet, metric or chart is calculated.
func validateCustomerTypeFilter(q url.Values) error {
	values, supplied := q["customerType"]
	if !supplied {
		return nil
	}
	if len(values) != 1 {
		return errors.New("Pilihan jenis pelanggan tidak valid")
	}
	switch values[0] {
	case "":
		return nil
	case "external", "internal", "unknown":
	default:
		return errors.New("Pilihan jenis pelanggan tidak valid")
	}
	switch q.Get("view") {
	case "history", "sparta", "validated", "recap", "deadlines", "delays", "survey":
		return nil
	case "activities":
		if kind := q.Get("kind"); kind == "pelaksana" || kind == "penyelia" || kind == "billing" {
			return nil
		}
	case "mrq":
		if q.Get("metric") != "comparison" {
			return nil
		}
	case "services":
		if metric := q.Get("metric"); metric != "materials" && metric != "service-standards" && metric != backlogV2Metric {
			return nil
		}
	}
	return errors.New("Sumber ini belum mendukung pilihan jenis pelanggan")
}

func customerRelationType(value string) string {
	switch strings.TrimSpace(value) {
	case "Eksternal":
		return "external"
	case "Internal/antar lab":
		return "internal"
	default:
		return "unknown"
	}
}

func tableCustomerType(data *tableData, row tableRow, q url.Values) string {
	// Both named recap snapshots are explicitly restricted to customer code E
	// at source, including their customer-year aggregates without order cells.
	if q.Get("view") == "recap" {
		return "external"
	}
	if isOutcomeQuery(q) || q.Get("view") == "services" && q.Get("metric") == "service-parameters" || q.Get("view") == "history" || q.Get("view") == "sparta" || q.Get("view") == "mrq" && q.Get("metric") == "certificates" {
		return customerRelationType(tableFacetValue(data, row, "Jenis Pelanggan"))
	}
	return orderCustomerType(tableFacetValue(data, row, "No. Order"))
}

func orderCustomerType(order string) string {
	switch tableOrderKind(order) {
	case "Eksternal (E)":
		return "external"
	case "Internal (I)":
		return "internal"
	default:
		return "unknown"
	}
}

func selectOutcomeCustomerType(items []requestOutcome, q url.Values) []requestOutcome {
	if choice := q.Get("customerType"); choice != "" {
		selected := make([]requestOutcome, 0, len(items))
		for _, item := range items {
			if outcomeCustomerType(item) == choice {
				selected = append(selected, item)
			}
		}
		return selected
	}
	return items
}

func outcomeCustomerType(item requestOutcome) string {
	if item.CustomerType != "" {
		return item.CustomerType
	}
	return orderCustomerType(item.Order)
}

func filterTableCustomerType(data *tableData, q url.Values) error {
	if err := validateCustomerTypeFilter(q); err != nil {
		return err
	}
	choice := q.Get("customerType")
	if choice == "" {
		return nil
	}
	rows := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		if tableCustomerType(data, row, q) == choice {
			rows = append(rows, row)
		}
	}
	data.Records = rows
	data.Total = len(rows)
	return nil
}

// Publication cutoff applies to every customer cohort. Its observed-through
// date describes the filtered cohort, not a record belonging to another type.
func customerTypeQuarterCoverage(data *tableData, q url.Values, coverage map[string]certificateYearCoverage) map[string]certificateYearCoverage {
	if q.Get("customerType") == "" {
		return coverage
	}
	out := make(map[string]certificateYearCoverage, len(coverage))
	for year, item := range coverage {
		out[year] = certificateYearCoverage{Cutoff: item.Cutoff}
	}
	for _, row := range data.Records {
		if day := tableDay(row.Date); day != "" {
			item := out[day[:4]]
			if day > item.ObservedThrough {
				item.ObservedThrough = day
				out[day[:4]] = item
			}
		}
	}
	return out
}
