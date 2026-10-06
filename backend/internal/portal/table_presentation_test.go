package portal

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestPresentationChoicesRetainAuthorizedCohortAndIgnorePointPaging(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/table-view?view=mrb&directorate=mrb&field=panjang&year=2025&metric=gender&group=Kategori&filters=%7B%7D&q=test&from=2025-01-01&presentation=stacked-bar&page=2", nil)
	r = r.WithContext(context.WithValue(r.Context(), tableSelectionKey{}, &tableSelection{Mode: "include", IDs: []string{"x"}}))
	source, filtered := presentationSourceRequest(r)
	if !filtered || source.URL.Query().Get("q") != "" || source.URL.Query().Get("filters") != "" || source.URL.Query().Get("from") != "" {
		t.Fatal("point filter affected diagram choices")
	}
	for _, key := range []string{"view", "directorate", "field", "year", "metric", "group", "presentation"} {
		if source.URL.Query().Get(key) != r.URL.Query().Get(key) {
			t.Fatalf("lost source cohort %s", key)
		}
	}
	if selected, _ := source.Context().Value(tableSelectionKey{}).(*tableSelection); selected != nil {
		t.Fatal("export selection narrowed diagram choices")
	}
	if r.URL.Query().Get("q") != "test" {
		t.Fatal("presentation source mutated table request")
	}
}

func TestPresentationKeepsSeriesGrainAndMissingValues(t *testing.T) {
	has := func(chart tableChart, kind string) bool {
		seen := map[string]bool{}
		for _, option := range chartPresentations(chart) {
			if seen[option.Value] || option.Label == "" {
				t.Fatal("duplicate/unlabelled presentation")
			}
			seen[option.Value] = true
		}
		return seen[kind]
	}
	complete := tableChart{Type: "grouped-column", Series: []tableSeries{{Values: []float64{1, 2}}}}
	if has(complete, "doughnut") || !has(complete, "heatmap") || !has(complete, "stacked-bar") {
		t.Fatal("series collapsed or valid series view missing")
	}
	absent := tableChart{Type: "grouped-column", Series: []tableSeries{{Values: []float64{1, 0}, Missing: []bool{false, true}}}}
	if has(absent, "stacked-bar") || has(absent, "grouped-bar") || has(absent, "stacked-column") || !has(absent, "line") {
		t.Fatal("missing series turned into zero bars")
	}
	single := tableChart{Type: "column", Points: []tablePoint{{Label: "2026", Missing: true}}}
	if has(single, "doughnut") || has(single, "bar") || !has(single, "line") {
		t.Fatal("missing totals offered as complete distribution")
	}
	if has(tableChart{Type: "bullet"}, "column") {
		t.Fatal("target ratio flattened into count")
	}
}
