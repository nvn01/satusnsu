package portal

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func customerCertificateData(view string) *tableData {
	return normalizeTable(view, url.Values{}, tableSourceResponse{Total: 4, Records: []map[string]any{
		// Relation and prefix deliberately conflict: certificates follow the
		// recorded relation, while request/event rows follow their order code.
		{"certificate": "S.26-1", "order": "I-26-1", "relation": "E", "field": "massa", "division": "massa", "authorized": "2026-01-02"},
		{"certificate": "S.26-2", "order": "E-26-2", "relation": "IL", "field": "massa", "division": "massa", "authorized": "2026-04-02"},
		{"certificate": "S.26-3", "order": "12345", "relation": "", "field": "massa", "division": "massa", "authorized": "2026-07-02"},
		{"certificate": "S.26-4", "order": "E-26-4", "relation": "AL", "field": "panjang", "division": "panjang", "authorized": "2026-08-02"},
	}})
}

func TestCustomerTypeValidationRejectsInvalidOrUnsupportedBeforeDatabase(t *testing.T) {
	api := &spartaAPI{}
	for _, query := range []string{
		"view=history&customerType=all", "view=history&customerType=EXTERNAL",
		"view=history&customerType=external&customerType=internal", "view=history&customerType=%20",
		"view=mrb&metric=pnbp-quarterly&customerType=external", "view=cmc&customerType=unknown",
		"view=services&metric=materials&customerType=internal", "view=mrq&metric=comparison&customerType=external",
		"view=activities&kind=target-selesai&customerType=external", "view=activities&kind=revisi&customerType=external",
	} {
		_, status, err := api.loadTable(httptest.NewRequest("GET", "/?"+query, nil))
		if status != 400 || err == nil {
			t.Fatalf("%s: status=%d err=%v", query, status, err)
		}
	}
	for _, query := range []url.Values{
		{"view": {"mrb"}}, {"view": {"mrb"}, "customerType": {""}},
		{"view": {"activities"}, "kind": {"billing"}, "customerType": {"internal"}},
		{"view": {"services"}, "metric": {"up"}, "customerType": {"unknown"}},
	} {
		if err := validateCustomerTypeFilter(query); err != nil {
			t.Fatalf("valid source rejected: %v: %v", query, err)
		}
	}
}

func TestCustomerCertificateCohortUsesRecordedRelationAndPreservesUnknown(t *testing.T) {
	for _, view := range []string{"history", "sparta"} {
		for choice, want := range map[string]int{"": 4, "external": 1, "internal": 2, "unknown": 1} {
			data := customerCertificateData(view)
			q := url.Values{"view": {view}, "customerType": {choice}}
			if err := filterTableCustomerType(data, q); err != nil {
				t.Fatal(err)
			}
			configureTablePeriod(data, q)
			configureTableFilters(data, q)
			buildTableFilterOptions(data)
			filterTable(data, "", "", "")
			data.Chart = buildTableChart(data, "Bidang")
			data.Metrics = tableInsightMetrics(data, q)
			if data.Total != want || data.Metrics[0].Value != float64(want) {
				t.Fatalf("%s/%s count or metric incorrect: %+v", view, choice, data.Metrics)
			}
			var total float64
			for _, point := range data.Chart.Points {
				total += point.Value
			}
			if total != float64(want) {
				t.Fatalf("%s/%s chart count=%v", view, choice, total)
			}
			if choice == "unknown" && data.Records[0].Cells[0] != "S.26-3" {
				t.Fatal("unclassified certificate was inferred from an order prefix")
			}
		}
	}
}

func TestCustomerRequestCohortUsesOnlyRecognizedOrderPrefixes(t *testing.T) {
	items := []explorationRequest{{ID: "one", Order: "E-26-1"}, {ID: "two", Order: "I-26-2"}, {ID: "three", Order: "12345"}, {ID: "four", Order: ""}}
	for choice, want := range map[string]int{"": 4, "external": 1, "internal": 1, "unknown": 2} {
		q := url.Values{"view": {"services"}, "metric": {"requests"}, "customerType": {choice}}
		data := buildServiceRequestTable(items, "2026-01-01", "requests", "SNSU")
		if err := filterTableCustomerType(data, q); err != nil {
			t.Fatal(err)
		}
		if len(data.Records) != want {
			t.Fatalf("%s: got %d, want %d", choice, len(data.Records), want)
		}
	}
}

func TestCustomerQuickAndAdvancedTypesIntersectWithoutResetting(t *testing.T) {
	q := url.Values{"view": {"history"}, "customerType": {"external"}, "filters": {`{"Jenis Pelanggan":["Internal/antar lab"]}`}}
	data := customerCertificateData("history")
	if err := filterTableCustomerType(data, q); err != nil {
		t.Fatal(err)
	}
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	for _, facet := range data.Facets {
		if facet.Label == "Jenis Pelanggan" {
			for _, option := range facet.Options {
				if option.Value == "Internal/antar lab" && option.Count != 0 {
					t.Fatal("facet counts leaked another customer cohort")
				}
			}
		}
	}
	if err := filterTableFacets(data, q); err != nil {
		t.Fatal(err)
	}
	if len(data.Records) != 0 {
		t.Fatal("advanced customer type replaced rather than intersected the quick filter")
	}
}

func TestCustomerRecapRemainsExplicitlyExternalEvenWithoutOrderPrefix(t *testing.T) {
	amount := 10.0
	items := []recapCertificate{{ID: "a", Certificate: "S.26-1", Order: "12345", Owner: "Customer", Field: "massa", Year: 2026, Amount: &amount}}
	for _, metric := range []string{"price", "frequency", "contribution", "customers"} {
		for choice, want := range map[string]int{"external": 1, "internal": 0, "unknown": 0} {
			data, err := buildRecapTable(items, explorationSource{Mode: "latest"}, "recap", "massa", metric, "")
			if err != nil {
				t.Fatal(err)
			}
			if err := filterTableCustomerType(data, url.Values{"view": {"recap"}, "metric": {metric}, "customerType": {choice}}); err != nil {
				t.Fatal(err)
			}
			if len(data.Records) != want {
				t.Fatalf("%s/%s: %d", metric, choice, len(data.Records))
			}
		}
	}
}

func TestCustomerCohortSurvivesPresentationAndFullExport(t *testing.T) {
	r := httptest.NewRequest("GET", "/?view=history&year=2026&customerType=internal&q=x&filters=extra&exportScope=all", nil)
	source, filtered := presentationSourceRequest(r)
	if !filtered || source.URL.Query().Get("customerType") != "internal" || source.URL.Query().Get("q") != "" {
		t.Fatal("presentation source lost customer cohort")
	}
	export, _, err := prepareTableRequest(httptest.NewRecorder(), r, false)
	if err != nil || export.URL.Query().Get("customerType") != "internal" || export.URL.Query().Get("filters") != "" {
		t.Fatalf("full export lost customer cohort: %v", err)
	}
	data := customerCertificateData("history")
	if err := filterTableCustomerType(data, export.URL.Query()); err != nil {
		t.Fatal(err)
	}
	data.Chart = buildTableChart(data, "Bidang")
	data.Page, data.PageSize = 3, 1
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"S.26-1", "S.26-3"} {
		if strings.Contains(string(output), value) {
			t.Fatal("export included a certificate outside the active cohort")
		}
	}
	for _, value := range []string{"S.26-2", "S.26-4"} {
		if !strings.Contains(string(output), value) {
			t.Fatal("export was limited to pagination rather than the entire active cohort")
		}
	}
}

func TestCustomerQuarterCoverageUsesFilteredObservationsKeepsPublicationCutoff(t *testing.T) {
	q := url.Values{"view": {"history"}, "customerType": {"external"}, "year": {"2026"}}
	data := customerCertificateData("history")
	if err := filterTableCustomerType(data, q); err != nil {
		t.Fatal(err)
	}
	coverage := map[string]certificateYearCoverage{"2026": {Cutoff: "2026-08-06", ObservedThrough: "2026-08-02"}}
	selected := customerTypeQuarterCoverage(data, q, coverage)
	if selected["2026"].ObservedThrough != "2026-01-02" || selected["2026"].Cutoff != "2026-08-06" || coverage["2026"].ObservedThrough != "2026-08-02" {
		t.Fatal("coverage either leaked another cohort's last observation or mutated the cached source")
	}
	configureCertificateQuarterChart(data, q, selected)
	if data.QuarterCoverage[0].Value == nil || *data.QuarterCoverage[0].Value != 1 || data.QuarterCoverage[1].Value == nil || *data.QuarterCoverage[1].Value != 0 || data.QuarterCoverage[2].Value != nil || data.QuarterCoverage[3].Value != nil {
		t.Fatalf("quarter values/zero/missing changed: %+v", data.QuarterCoverage)
	}
}

func TestCustomerOutcomesPopulationIsFilteredBeforeStatusSelection(t *testing.T) {
	items := []requestOutcome{
		{ID: "1", Order: "E-26-1", Registered: "2026-01-01", Status: "Pendaftaran ditolak"},
		{ID: "2", Order: "E-26-2", Registered: "2026-01-01", Status: "Selesai"},
		{ID: "3", Order: "I-26-3", Registered: "2026-01-01", Status: "Pendaftaran ditolak"},
	}
	q := url.Values{"view": {"services"}, "metric": {"request-outcomes"}, "customerType": {"external"}}
	data := buildRequestOutcomesForYears(selectOutcomeCustomerType(items, q), "", []int{2026}, "")
	if data.OutcomeContext.Population != 2 || len(data.Records) != 1 {
		t.Fatalf("outcome denominator includes a different customer type: %+v", data.OutcomeContext)
	}
	if items[2].Order != "I-26-3" {
		t.Fatal("source records mutated")
	}
}

func TestOutcomeCanonicalCustomerTypeSurvivesBothFilterPasses(t *testing.T) {
	items := []requestOutcome{
		{ID: "external-no-order", Registered: "2026-01-01", Status: "Pendaftaran ditolak", CustomerType: "external"},
		{ID: "external-processing", Registered: "2026-01-01", Status: "Selesai", CustomerType: "external"},
		{ID: "internal-no-order", Registered: "2026-01-01", Status: "Pendaftaran ditolak", CustomerType: "internal"},
		{ID: "unknown-explicit", Order: "E-26-1", Registered: "2026-01-01", Status: "Pendaftaran ditolak", CustomerType: "unknown"},
		{ID: "other-lab-legacy", Order: "I-26-1", Registered: "2026-01-01", Status: "Pendaftaran ditolak"},
	}
	for _, fixture := range []struct {
		choice              string
		population, records int
	}{{"external", 2, 1}, {"internal", 2, 2}, {"unknown", 1, 1}} {
		q := url.Values{"view": {"services"}, "metric": {"request-outcomes"}, "customerType": {fixture.choice}}
		data := buildRequestOutcomesForYears(selectOutcomeCustomerType(items, q), "", []int{2026}, "")
		if err := filterTableCustomerType(data, q); err != nil || data.OutcomeContext.Population != fixture.population || len(data.Records) != fixture.records {
			t.Fatal("canonical classification lost before aggregation or at the export filter", fixture, err, data.OutcomeContext, data.Records)
		}
	}
}
