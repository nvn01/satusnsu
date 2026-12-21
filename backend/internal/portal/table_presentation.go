package portal

import (
	"context"
	"errors"
	"net/http"
)

// Table point filters remove observations, not available diagram choices. Base
// presentations on the same authorized source cohort before extra table filters.
func presentationSourceRequest(r *http.Request) (*http.Request, bool) {
	q := r.URL.Query()
	filtered := false
	for _, key := range []string{"q", "executorName", "executorId", "stage", "from", "to", "category", "filters", "bounds"} {
		filtered = filtered || q.Get(key) != ""
		q.Del(key)
	}
	selection, _ := r.Context().Value(tableSelectionKey{}).(*tableSelection)
	filtered = filtered || selection != nil
	clone := r.Clone(context.WithValue(r.Context(), tableSelectionKey{}, (*tableSelection)(nil)))
	copyURL := *r.URL
	clone.URL = &copyURL
	clone.URL.RawQuery = q.Encode()
	return clone, filtered
}

type tablePresentation struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func chartPresentations(chart tableChart) []tablePresentation {
	labels := map[string]string{"bar": "Batang horizontal", "column": "Kolom", "pie": "Pie", "doughnut": "Donat", "line": "Garis", "grouped-column": "Kolom berkelompok", "stacked-column": "Kolom bertumpuk", "heatmap": "Matriks", "map": "Peta", "dot": "Titik biaya", "bullet": "Capaian terhadap target", "target": "Ketepatan terhadap target", "progress": "Kelengkapan", "stacked-bar": "Batang bertumpuk", "grouped-bar": "Batang berkelompok", "summary-table": "Tabel ringkasan"}
	types := []string{chart.Type}
	labels["likert"] = "Skor dan sebaran 1–4"
	missing := false
	for _, point := range chart.Points {
		missing = missing || point.Missing
	}
	for _, series := range chart.Series {
		for _, absent := range series.Missing {
			missing = missing || absent
		}
	}
	switch chart.Type {
	case "map":
		types = append(types, "bar", "column")
	case "bar", "column", "pie", "doughnut", "line", "grouped-column", "stacked-column", "heatmap", "grouped-bar", "stacked-bar":
		if len(chart.Series) > 0 {
			types = append(types, "grouped-column", "line", "heatmap")
			if !missing {
				types = append(types, "stacked-column", "grouped-bar", "stacked-bar")
			}
		} else {
			if missing {
				types = append(types, "column", "line")
			} else {
				types = append(types, "bar", "column")
				if chartCanShowComposition(chart) {
					types = append(types, "pie", "doughnut")
				}
			}
		}
	}
	result := []tablePresentation{}
	seen := map[string]bool{}
	for _, kind := range types {
		if !seen[kind] {
			seen[kind] = true
			result = append(result, tablePresentation{kind, labels[kind]})
		}
	}
	return result
}

func (api *spartaAPI) loadPresentedTable(r *http.Request) (*tableData, int, error) {
	return api.presentTable(r, false)
}

func (api *spartaAPI) presentTable(r *http.Request, paged bool) (*tableData, int, error) {
	data, status, err := api.readTable(r, paged)
	if err != nil {
		return nil, status, err
	}
	source := data
	if data.PresentationSource != nil {
		overview := *data
		overview.Chart = *data.PresentationSource
		source = &overview
		data.PresentationSource = nil
	} else if request, filtered := presentationSourceRequest(r); filtered {
		source, status, err = api.readTable(request, true)
		if err != nil {
			return nil, status, err
		}
	}
	configureTableVisual(data, r.URL.Query())
	if source != data {
		configureTableVisual(source, r.URL.Query())
		// A point filter must not change the identity color of surviving slices.
		for i := range data.Chart.Points {
			for _, point := range source.Chart.Points {
				if point.Label == data.Chart.Points[i].Label {
					data.Chart.Points[i].Color = point.Color
				}
			}
		}
	}
	data.NativeChartType = source.Chart.Type
	configureTableMeaning(data, r.URL.Query())
	data.Presentations = chartPresentations(source.Chart)
	if isOutcomeQuery(r.URL.Query()) {
		data.Presentations = []tablePresentation{{"bar", "Batang horizontal"}, {"column", "Kolom"}}
	}
	if source.Chart.Group == postponementPersonGroup || source.Chart.Group == postponementStageGroup {
		data.Presentations = []tablePresentation{{"bar", "Batang horizontal"}}
	}
	if !chartHasTimeAxis(source.Chart, r.URL.Query()) {
		options := make([]tablePresentation, 0, len(data.Presentations))
		for _, option := range data.Presentations {
			if option.Value != "line" {
				options = append(options, option)
			}
		}
		data.Presentations = options
	}
	if kind := r.URL.Query().Get("presentation"); kind != "" {
		valid := false
		for _, option := range data.Presentations {
			valid = valid || option.Value == kind
		}
		if !valid {
			return nil, http.StatusBadRequest, errors.New("Bentuk diagram tidak sesuai data")
		}
		if (kind == "pie" || kind == "doughnut") && source.Chart.Type != "pie" && source.Chart.Type != "doughnut" {
			for i := range data.Chart.Points {
				for index, point := range source.Chart.Points {
					if point.Label == data.Chart.Points[i].Label {
						data.Chart.Points[i].Color = chartCompositionColors[index%len(chartCompositionColors)]
					}
				}
			}
		}
		data.Chart.Type = kind
	}
	return data, status, nil
}
