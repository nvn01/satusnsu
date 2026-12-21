package portal

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

// History drill-downs need summaries for every matching certificate, but
// details for one page only. Keep the requested window and the running last
// page so an out-of-range bookmark can clamp without a second database read.
// Distinct facets and identity occurrence counts still span the source.
type historyPage struct {
	data      *tableData
	contract  dashboardChartContract
	group     string
	search    string
	years     []int
	requested int
	window    []tableRow
	last      []tableRow
	period    tablePeriod
	reported  map[string]bool
	facets    map[string]map[string]int
	choices   map[string][]string
	relations map[string]int
	counts    map[string]float64
	reference map[string]float64
	source    url.Values
}

func newHistoryPage(r *http.Request, data *tableData, contract dashboardChartContract) *historyPage {
	q := r.URL.Query()
	selection, _ := r.Context().Value(tableSelectionKey{}).(*tableSelection)
	// These operations require the original records for cross-year aliases,
	// per-quarter coverage or an explicit set of export identities.
	if selection != nil || q.Get("compareYears") == "1" || q.Get("bounds") != "" ||
		q.Get("chartId") != "" && q.Get("chartId") != "history-year" ||
		isCustomerMetric(q.Get("metric")) || isOutcomeQuery(q) {
		return nil
	}
	var choices map[string][]string
	if raw := q.Get("filters"); raw != "" && (len(raw) > 32768 || json.Unmarshal([]byte(raw), &choices) != nil) {
		return nil // shared validator returns the original error
	}
	years, err := reportingperiod.Parse(q.Get("years"))
	if err != nil {
		return nil
	}
	configureTableFilters(data, q)
	group := q.Get("group")
	if contract.Group != "" {
		group = contract.Group
	}
	if group == "" {
		group = data.Groups[0]
	}
	requested, _ := strconv.Atoi(q.Get("page"))
	data.PageSize = recordPageSize(r)
	facets := make(map[string]map[string]int)
	for _, label := range data.FacetLabels {
		facets[label] = map[string]int{}
	}
	p := &historyPage{
		data: data, group: group, contract: contract, choices: choices,
		search: strings.ToLower(strings.TrimSpace(q.Get("q"))), years: years,
		requested: max(1, requested), period: tablePeriod{Basis: data.DateLabel},
		reported: map[string]bool{}, facets: facets, relations: map[string]int{},
		counts: map[string]float64{}, last: make([]tableRow, 0, data.PageSize),
	}
	if request, filtered := presentationSourceRequest(r); filtered {
		p.reference = make(map[string]float64)
		p.source = request.URL.Query()
	}
	return p
}

func (p *historyPage) accept(row tableRow) {
	data, q := p.data, p.data.Query
	if cohort := q.Get("customerType"); cohort != "" && tableCustomerType(data, row, q) != cohort {
		return
	}
	addOrderGroup(data, &row)
	data.SourceTotal++
	p.period.observe(row, p.reported)
	for label, counts := range p.facets {
		counts[tableFacetValue(data, row, label)]++
	}
	if len(p.years) > 0 && !reportingperiod.Contains(p.years, tableReportingYear(row, q)) {
		return
	}
	// Preserve the selected years and customer scope for the unfiltered
	// chart. A search must not rescan all certificates just to retain colors.
	if p.reference != nil {
		countChartRow(data, p.group, row, p.reference)
	}
	if category := q.Get("category"); category != "" && category != tableFacetValue(data, row, "Bidang") {
		return
	}
	for label, allowed := range p.choices {
		if !containsTableLabel(allowed, tableFacetValue(data, row, label)) {
			return
		}
	}
	if !matchesTableRow(row, p.search, q.Get("from"), q.Get("to")) {
		return
	}
	countChartRow(data, p.group, row, p.counts)
	p.relations[tableFacetValue(data, row, "Jenis Pelanggan")]++
	if row.Date == "" {
		data.Undated++
	}
	if data.Total%data.PageSize == 0 {
		if data.Total/data.PageSize == p.requested-1 {
			p.window = make([]tableRow, 0, data.PageSize)
		}
		p.last = p.last[:0]
	}
	if data.Total/data.PageSize == p.requested-1 {
		p.window = append(p.window, row)
	}
	p.last = append(p.last, row)
	data.Total++
}

func (p *historyPage) finish() (*tableData, int, error) {
	data, q := p.data, p.data.Query
	p.period.describe(data, q, p.reported)
	data.Facets, data.NumericFilters = []tableFacet{}, []tableNumericFilter{}
	for _, label := range data.FacetLabels {
		appendTableFacet(data, label, p.facets[label])
	}
	data.CategoryFilter = &tableCategoryFilter{Label: "Bidang", Options: []string{}}
	for field := range p.facets["Bidang"] {
		if field != "" {
			data.CategoryFilter.Options = append(data.CategoryFilter.Options, field)
		}
	}
	sort.Strings(data.CategoryFilter.Options)
	if category := q.Get("category"); category != "" && p.facets["Bidang"][category] == 0 {
		return nil, http.StatusBadRequest, errors.New("Pilihan bidang atau sublingkup tidak valid")
	}
	// Validate against the complete source options even for an empty page.
	// The window is attached only after validation, so it cannot be filtered twice.
	if err := filterTableFacets(data, q); err != nil {
		return nil, http.StatusBadRequest, err
	}
	if !containsTableLabel(data.Groups, p.group) {
		return nil, http.StatusBadRequest, errors.New("Kelompok diagram tidak valid")
	}
	chart, err := p.chart(q, p.counts)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	data.Chart = chart
	if p.reference != nil {
		source, err := p.chart(p.source, p.reference)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		data.PresentationSource = &source
	}
	data.Metrics = historyMetrics(data.Total, p.relations)
	data.Page = min(p.requested, max(1, (data.Total+data.PageSize-1)/data.PageSize))
	data.Records = p.last
	if p.window != nil {
		data.Records = p.window
	}
	return data, http.StatusOK, nil
}

func (p *historyPage) chart(q url.Values, counts map[string]float64) (tableChart, error) {
	view := *p.data
	view.Chart = chartFromCounts(&view, p.group, counts)
	if p.contract.Group != "" {
		applyDashboardValues(&view, q, p.contract, counts)
	} else if err := configureTableChart(&view, q); err != nil {
		return tableChart{}, err
	}
	return view.Chart, nil
}
