package portal

import (
	"sort"
	"strconv"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

type executivePeriodData struct {
	executiveData
	Years         []int           `json:"years"`
	SelectedYears []int           `json:"selectedYears"`
	Comparison    []executiveData `json:"comparison"`
}

func aggregateExecutivePeriod(items []reportCertificate, requests []explorationRequest, raw, scope, reference string) (executivePeriodData, error) {
	selection, err := reportingperiod.Parse(raw)
	if err != nil {
		return executivePeriodData{}, err
	}
	years := map[int]bool{}
	selectedItems, selectedRequests := []reportCertificate{}, []explorationRequest{}
	for _, item := range items {
		if scope != "" && reportCertificateDirectorate(item) != scope {
			continue
		}
		date := textValue(item.Fact["tanggal_pengesahan"])
		if len(date) < 10 {
			continue
		}
		year, _ := strconv.Atoi(date[:4])
		if year == 0 {
			continue
		}
		years[year] = true
		if reportingperiod.Contains(selection, year) {
			selectedItems = append(selectedItems, item)
		}
	}
	for _, request := range requests {
		if scope != "" && request.Directorate != scope {
			continue
		}
		if request.Year != 0 {
			years[request.Year] = true
		}
		if reportingperiod.Contains(selection, request.Year) {
			selectedRequests = append(selectedRequests, request)
		}
	}
	available := []int{}
	for year := range years {
		available = append(available, year)
	}
	sort.Ints(available)
	if len(selection) == 0 {
		selection = append([]int{}, available...)
	}
	d := executivePeriodData{executiveData: aggregateExecutive(selectedItems, selectedRequests, 0, scope, reference), Years: available, SelectedYears: selection, Comparison: []executiveData{}}
	// This is a union of source identities, not the sum of yearly customer totals.
	for _, year := range selection {
		d.Comparison = append(d.Comparison, aggregateExecutive(items, requests, year, scope, reference))
	}
	if raw == "0" || raw == "" {
		undated := []explorationRequest{}
		for _, request := range selectedRequests {
			if request.Year == 0 {
				undated = append(undated, request)
			}
		}
		if len(undated) > 0 {
			d.Comparison = append(d.Comparison, aggregateExecutive(nil, undated, 0, scope, reference))
		}
	}
	if len(selection) == 1 && raw != "0" && raw != "" {
		d.Year = selection[0]
	}
	return d, nil
}
