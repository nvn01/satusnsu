package portal

import (
	"net/http"
	"net/url"
)

// A turnaround overview shares one authorized read and publication across
// its three cards. Details and exports keep their own full table contract.
type timingCard struct {
	Chart  tableChart           `json:"chart"`
	Period *tablePeriod         `json:"period"`
	Total  int                  `json:"total"`
	Review *serviceTimingReview `json:"serviceTimingReview"`
}

func validTimingOverview(q url.Values) bool {
	if !isServiceTiming(q) || validateTableYears(q) != nil {
		return false
	}
	for key, values := range q {
		if len(values) != 1 {
			return false
		}
		switch key {
		case "projection", "view", "metric", "directorate", "field", "subscope", "measurement", "year", "years", "compareYears":
		default:
			return false
		}
	}
	return true
}

func (api *spartaAPI) serviceTimingOverview(w http.ResponseWriter, r *http.Request) {
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	q := r.URL.Query()
	year, field, err := explorationFilter(q, 2017, true)
	if r.Method != http.MethodGet || err != nil || !validTimingOverview(q) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Permintaan ringkasan tanggal layanan tidak valid"})
		return
	}
	items, status, err := api.readServiceTiming(r, field, "overview", year)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	cards := make(map[string]timingCard, 3)
	for _, mode := range []string{"duration", "target", "measurement"} {
		card, err := buildTimingCard(r.URL.Query(), items, mode, year)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		cards[mode] = card
	}
	writeJSON(w, http.StatusOK, cards)
}

func buildTimingCard(q url.Values, items []serviceTimingRequest, mode string, year int) (timingCard, error) {
	data := serviceTimingRows(items, mode, year, true)
	group := data.Groups[0]
	q.Set("timing", mode)
	q.Set("group", group)
	q.Set("chartType", "bar")
	if mode == "target" {
		q.Set("chartType", "target")
	}
	data.SourceTotal = len(data.Records)
	configureTablePeriod(data, q)
	if err := filterTableYears(data, q); err != nil {
		return timingCard{}, err
	}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, group)
	if err := configureTableChart(data, q); err != nil {
		return timingCard{}, err
	}
	configureExplorationChart(data, q)
	configureServiceTimingYearComparison(data, q)
	configureTableVisual(data, q)
	return timingCard{Chart: data.Chart, Period: data.Period, Total: data.Total, Review: data.ServiceTimingReview}, nil
}
