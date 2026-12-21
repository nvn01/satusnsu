package portal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

type tableFacetOption struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type tableFacet struct {
	Label        string             `json:"label"`
	DisplayLabel string             `json:"displayLabel,omitempty"`
	Options      []tableFacetOption `json:"options"`
}

type tableNumericFilter struct {
	Label string  `json:"label"`
	Type  string  `json:"type"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
}

type tableBounds struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// Only meaningful categories are offered: identifiers remain in global search.
// Values come from normalized columns/details in the authorized source.
var tableFacetLabels = []string{
	"Bidang", "Sublingkup", "Jenis data", "Jenis Pelanggan", "Status", "Status SPARTA",
	"Status Sumber SPARTA", "Kepatuhan target", "Kelengkapan survei", "Penanda Insitu",
	"Provinsi", "Direktorat", "Kantor Pelanggan", "Pelanggan", "Nama Pemilik",
	"Alat Pelanggan", "Layanan / Alat", "Nama Petugas", "Nama Pelaksana", "Nama Penyelia",
	"Merek", "Model", "Merek / Model", "Disetujui Direktur", "Alasan", "Alasan Perubahan",
	"Jenis Layanan", "Tahun Sumber", "Status Analitik", "Kelompok Umur", "Alat / Skema",
	"Kelompok Pelanggan", "Rentang Tagihan", "Instansi", "Kategori Instansi", "Produk BA",
	"Bulan", "Triwulan", "Tahun",
	"Tahun perbandingan", "Bulan kalender", "Tahun Pengesahan Asal", "Kaitan tarif", "Satuan",
}

func tableFacetValue(data *tableData, row tableRow, label string) string {
	for i, column := range data.Columns {
		if column.Label == label && i < len(row.Cells) {
			return strings.TrimSpace(textValue(row.Cells[i]))
		}
	}
	for _, field := range row.Details {
		if field.Label == label {
			return strings.TrimSpace(field.Value)
		}
	}
	return row.Groups[label]
}

func tableFacetValues(data *tableData, row tableRow, label string) []string {
	if values, ok := row.MultiGroups[label]; ok {
		return values
	}
	return []string{tableFacetValue(data, row, label)}
}

// Shared chart-click filters include empty calendar months and duration bands,
// so zero bars can open an empty table and still offer the complete source.
func buildSpartaChartFacets(data *tableData) {
	months := []string{}
	for month := 1; month <= 12; month++ {
		months = append(months, fmt.Sprintf("2026-%02d", month))
	}
	for _, spec := range []struct {
		label  string
		values []string
	}{{"Bulan", months}, {"Rentang durasi", []string{"0–30 hari", "31–60 hari", "61–90 hari", "91–180 hari", ">180 hari"}}} {
		if data.FacetLabels != nil && !containsTableLabel(data.FacetLabels, spec.label) {
			continue
		}
		counts := map[string]int{}
		for _, row := range data.Records {
			counts[row.Groups[spec.label]]++
		}
		facet := tableFacet{Label: spec.label, Options: []tableFacetOption{}}
		for _, value := range spec.values {
			facet.Options = append(facet.Options, tableFacetOption{Value: value, Count: counts[value]})
		}
		for i, existing := range data.Facets {
			if existing.Label == spec.label {
				data.Facets = append(data.Facets[:i], data.Facets[i+1:]...)
				break
			}
		}
		data.Facets = append(data.Facets, facet)
	}
}

// Build options once before any table filter or paging. Counts describe the
// complete opened source, so combinations can be changed even after zero hits.
func buildTableFilterOptions(data *tableData) {
	data.Facets, data.NumericFilters = []tableFacet{}, []tableNumericFilter{}
	available := map[string]bool{}
	for index, column := range data.Columns {
		if column.Type == "text" {
			available[column.Label] = true
		}
		if column.Type != "number" && column.Type != "currency" {
			continue
		}
		if data.NumericLabels != nil && !containsTableLabel(data.NumericLabels, column.Label) {
			continue
		}
		i := len(data.NumericFilters)
		found := false
		for _, row := range data.Records {
			if index >= len(row.Cells) || row.Cells[index] == nil || textValue(row.Cells[index]) == "" {
				continue
			}
			value, available := parseTableNumber(row.Cells[index])
			if !available {
				continue
			}
			if !found {
				data.NumericFilters = append(data.NumericFilters, tableNumericFilter{Label: column.Label, Type: column.Type, Min: value, Max: value})
				found = true
			} else {
				data.NumericFilters[i].Min = min(data.NumericFilters[i].Min, value)
				data.NumericFilters[i].Max = max(data.NumericFilters[i].Max, value)
			}
		}
	}
	for _, row := range data.Records {
		for _, field := range row.Details {
			available[field.Label] = true
		}
	}
	for _, group := range data.Groups {
		available[group] = true
	}
	labels := tableFacetLabels
	if data.FacetLabels != nil {
		labels = data.FacetLabels
	}
	for _, label := range labels {
		if !available[label] {
			continue
		}
		counts := map[string]int{}
		for _, row := range data.Records {
			for _, value := range tableFacetValues(data, row, label) {
				counts[value]++
			}
		}
		appendTableFacet(data, label, counts)
	}
}

func appendTableFacet(data *tableData, label string, counts map[string]int) {
	// Keep contradictory advanced customer choices valid (zero results),
	// instead of turning their intersection with the quick filter into an
	// invalid request. Counts still describe only this customer cohort.
	if data.Query.Get("customerType") != "" {
		classes := map[string][]string{
			"Jenis Order":     {"Eksternal (E)", "Internal (I)", "Belum terklasifikasi"},
			"Jenis Pelanggan": {"Eksternal", "Internal/antar lab", "Tidak diketahui"},
		}
		for _, class := range classes[label] {
			if _, exists := counts[class]; !exists {
				counts[class] = 0
			}
		}
	}
	if data.Query.Get("compareYears") == "1" {
		if label == "Bulan kalender" {
			for _, month := range dashboardMonthNames {
				if _, exists := counts[month]; !exists {
					counts[month] = 0
				}
			}
		}
		if label == "Tahun perbandingan" {
			years, _ := reportingperiod.Parse(data.Query.Get("years"))
			for _, year := range years {
				key := strconv.Itoa(year)
				if _, exists := counts[key]; !exists {
					counts[key] = 0
				}
			}
		}
	}
	// Calendar marks can include zero months or quarters. Their filters are
	// still valid and select an empty table within the opened source.
	if label == "Bulan" {
		if data.Chart.MonthOfYear {
			for _, month := range dashboardMonthNames {
				if _, exists := counts[month]; !exists {
					counts[month] = 0
				}
			}
		}
		for value := range counts {
			if len(value) == 7 && value[4] == '-' {
				for month := 1; month <= 12; month++ {
					key := fmt.Sprintf("%s-%02d", value[:4], month)
					if _, exists := counts[key]; !exists {
						counts[key] = 0
					}
				}
			}
		}
	}
	if label == "Triwulan" {
		for quarter := 1; quarter <= 4; quarter++ {
			key := fmt.Sprintf("TW %d", quarter)
			if _, exists := counts[key]; !exists {
				counts[key] = 0
			}
		}
	}
	options := []tableFacetOption{}
	for value, count := range counts {
		options = append(options, tableFacetOption{Value: value, Count: count})
	}
	sort.Slice(options, func(i, j int) bool { return options[i].Value < options[j].Value })
	data.Facets = append(data.Facets, tableFacet{Label: label, DisplayLabel: tableFacetTitle(data.Query, label), Options: options})
}

func filterTableFacets(data *tableData, query url.Values) error {
	if err := filterTableYears(data, query); err != nil {
		return err
	}
	if len(query.Get("filters")) > 32768 || len(query.Get("bounds")) > 8192 {
		return errors.New("Pilihan filter terlalu banyak")
	}
	choices := map[string][]string{}
	bounds := map[string]tableBounds{}
	if raw := query.Get("filters"); raw != "" {
		var fields map[string][]json.RawMessage
		if json.Unmarshal([]byte(raw), &fields) != nil || fields == nil || len(fields) > len(data.Facets) {
			return errors.New("Pilihan filter tidak valid")
		}
		for label, values := range fields {
			choices[label] = []string{}
			for _, rawValue := range values {
				var value string
				if !strings.HasPrefix(strings.TrimSpace(string(rawValue)), `"`) || json.Unmarshal(rawValue, &value) != nil {
					return errors.New("Pilihan filter tidak valid")
				}
				choices[label] = append(choices[label], value)
			}
		}
	}
	if raw := query.Get("bounds"); raw != "" {
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&bounds) != nil || bounds == nil || len(bounds) > len(data.NumericFilters) || decoder.Decode(new(any)) != io.EOF {
			return errors.New("Batas nilai tidak valid")
		}
	}
	if len(choices) == 0 && len(bounds) == 0 {
		return nil
	}
	allowed := make(map[string]map[string]bool, len(choices))
	for _, facet := range data.Facets {
		if _, requested := choices[facet.Label]; !requested {
			continue
		}
		allowed[facet.Label] = make(map[string]bool, len(facet.Options))
		for _, option := range facet.Options {
			allowed[facet.Label][option.Value] = true
		}
	}
	selected := map[string]map[string]bool{}
	for label, values := range choices {
		if allowed[label] == nil || len(values) == 0 || len(values) > 100 {
			return errors.New("Pilihan filter tidak valid")
		}
		selected[label] = map[string]bool{}
		for _, value := range values {
			if !allowed[label][value] || selected[label][value] {
				return errors.New("Pilihan filter tidak valid")
			}
			selected[label][value] = true
		}
	}
	numeric := map[string]int{}
	for label, bound := range bounds {
		allowedNumber := false
		for _, filter := range data.NumericFilters {
			if filter.Label == label {
				allowedNumber = true
			}
		}
		column := -1
		for i, candidate := range data.Columns {
			if candidate.Label == label && (candidate.Type == "currency" || candidate.Type == "number") {
				column = i
			}
		}
		if !allowedNumber || column < 0 || bound.Min == nil && bound.Max == nil || bound.Min != nil && (math.IsNaN(*bound.Min) || math.IsInf(*bound.Min, 0)) || bound.Max != nil && (math.IsNaN(*bound.Max) || math.IsInf(*bound.Max, 0)) || bound.Min != nil && bound.Max != nil && *bound.Min > *bound.Max {
			return errors.New("Batas nilai tidak valid")
		}
		numeric[label] = column
	}
	rows := make([]tableRow, 0, len(data.Records))
rowLoop:
	for _, row := range data.Records {
		for label, values := range selected {
			matched := false
			for _, value := range tableFacetValues(data, row, label) {
				matched = matched || values[value]
			}
			if !matched {
				continue rowLoop
			}
		}
		for label, column := range numeric {
			if column >= len(row.Cells) || row.Cells[column] == nil || textValue(row.Cells[column]) == "" {
				continue rowLoop
			}
			value, available := parseTableNumber(row.Cells[column])
			if !available {
				continue rowLoop
			}
			bound := bounds[label]
			if bound.Min != nil && value < *bound.Min || bound.Max != nil && value > *bound.Max {
				continue rowLoop
			}
		}
		rows = append(rows, row)
	}
	data.Records = rows
	return nil
}

type tableCategoryFilter struct {
	Label   string   `json:"label"`
	Options []string `json:"options"`
}

// Category options come from the complete authorized source, before search,
// dates, selection or pagination. Match the column value, never a tool name.
func filterTableCategory(data *tableData, category string) error {
	column := -1
	for i, candidate := range data.Columns {
		if candidate.Label == "Bidang" || candidate.Label == "Sublingkup" {
			column = i
			break
		}
	}
	if column < 0 {
		if category != "" {
			return errors.New("Tabel ini tidak memiliki filter bidang atau sublingkup")
		}
		return nil
	}
	options := map[string]bool{}
	for _, row := range data.Records {
		if column < len(row.Cells) {
			if value := strings.TrimSpace(textValue(row.Cells[column])); value != "" {
				options[value] = true
			}
		}
	}
	data.CategoryFilter = &tableCategoryFilter{Label: data.Columns[column].Label, Options: []string{}}
	for value := range options {
		data.CategoryFilter.Options = append(data.CategoryFilter.Options, value)
	}
	sort.Strings(data.CategoryFilter.Options)
	if category == "" {
		return nil
	}
	if !options[category] {
		return errors.New("Pilihan bidang atau sublingkup tidak valid")
	}
	filtered := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		if column < len(row.Cells) && strings.TrimSpace(textValue(row.Cells[column])) == category {
			filtered = append(filtered, row)
		}
	}
	data.Records = filtered
	return nil
}
