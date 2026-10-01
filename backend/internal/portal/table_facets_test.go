package portal

import (
	"encoding/csv"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func facetFixture() *tableData {
	data := normalizeTable("sparta", url.Values{}, tableSourceResponse{Records: []map[string]any{
		{"certificate": "A", "division": "panjang", "customer": "Lab A", "instrument": "Caliper", "brand": "A*", "durationDays": 10, "authorized": "2026-09-07"},
		{"certificate": "B", "division": "panjang", "customer": "Lab B", "instrument": "Gauge", "brand": "A?", "durationDays": 20, "authorized": "2026-09-08"},
		{"certificate": "C", "division": "suhu", "customer": "Lab A", "instrument": "Caliper", "brand": "A*", "durationDays": 30, "authorized": "2026-09-08"},
		{"certificate": "D", "division": "massa", "customer": "Lab C", "instrument": "Balance", "durationDays": nil, "authorized": ""},
	}})
	data.SourceTotal = len(data.Records)
	buildTableFilterOptions(data)
	return data
}

func TestMultiFacetUnionIntersectionAndCompleteExport(t *testing.T) {
	data := facetFixture()
	opts, _ := json.Marshal(data.Facets)
	if err := filterTableFacets(data, url.Values{"filters": {`{"Bidang":["Panjang","Suhu"],"Kantor Pelanggan":["Lab A"]}`}}); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "2026-09-07", "2026-09-08")
	data.Page, data.PageSize = 2, 1
	if data.Total != 2 || data.SourceTotal != 4 || data.Records[0].Cells[0] != "A" || data.Records[1].Cells[0] != "C" {
		t.Fatal("OR within a facet and AND across facets/dates must retain complete source rows")
	}
	data.Chart = buildTableChart(data, "Bidang")
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(output), "\xef\xbb\xbf"))).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != "A" || rows[2][0] != "C" {
		t.Fatal("multi-filter export must include all matching pages", err)
	}
	filterTable(data, "__no_match__", "", "")
	after, _ := json.Marshal(data.Facets)
	if data.Total != 0 || string(opts) != string(after) {
		t.Fatal("options and source counts must survive zero results")
	}
}

func TestDetailsFacetsUseLiteralValuesAndNumericLimitsExcludeMissing(t *testing.T) {
	data := facetFixture()
	outside := data.Records[0].ID
	if err := filterTableFacets(data, url.Values{"filters": {`{"Merek":["A*"]}`}, "bounds": {`{"Durasi (hari)":{"min":30,"max":30}}`}}); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "", "")
	if data.Total != 1 || data.Records[0].Cells[0] != "C" {
		t.Fatal("details must match literally, combined with inclusive numeric limits")
	}
	if err := selectTableRows(data, selectionRequest("include", outside)); err == nil {
		t.Fatal("stale selections must not escape facets or numeric limits")
	}
	data = facetFixture()
	if err := filterTableFacets(data, url.Values{"bounds": {`{"Durasi (hari)":{"min":0}}`}}); err != nil {
		t.Fatal(err)
	}
	if len(data.Records) != 3 {
		t.Fatal("an unknown value must not be treated as zero")
	}
	data = facetFixture()
	if err := filterTableFacets(data, url.Values{"filters": {`{"Merek":[""]}`}}); err != nil || len(data.Records) != 1 || data.Records[0].Cells[0] != "D" {
		t.Fatal("missing source categories should remain explicitly selectable", err)
	}
}

func TestFacetValidationFailsWithoutDroppingRows(t *testing.T) {
	for _, query := range []url.Values{
		{"filters": {`{"No. Order":["X"]}`}}, {"filters": {`{"Bidang":["Panj"]}`}},
		{"filters": {`{"Bidang":["Panjang","Panjang"]}`}}, {"filters": {`{"Bidang":[]}`}},
		{"filters": {`null`}}, {"filters": {`[]`}}, {"filters": {strings.Repeat("x", 32769)}},
		{"filters": {`{"Merek":[null]}`}}, {"filters": {`{"Merek":[12]}`}},
		{"bounds": {`{"Durasi (hari)":{"min":30,"max":20}}`}}, {"bounds": {`{"Bidang":{"min":1}}`}},
		{"bounds": {`{"Durasi (hari)":{}}`}}, {"bounds": {`{"Durasi (hari)":{"min":1,"other":2}}`}},
		{"bounds": {`{"Durasi (hari)":{"min":1}} trailing`}}, {"bounds": {`null`}},
	} {
		data := facetFixture()
		if err := filterTableFacets(data, query); err == nil || len(data.Records) != 4 {
			t.Fatalf("invalid filters must be rejected before modifying source rows: %v %v", query, err)
		}
	}
}

func TestMergedCohortFacetFiltersRetainSourceIdentity(t *testing.T) {
	data := &tableData{Columns: []tableColumn{{"Jenis data", "text"}, {"Sublingkup", "text"}}, Records: []tableRow{
		{ID: "requests:1", Cells: []any{"Daftar (Permohonan)", "Massa"}},
		{ID: "certificates:1", Cells: []any{"Sertifikat Disahkan", "Massa"}},
		{ID: "certificates:2", Cells: []any{"Sertifikat Disahkan", "Gaya"}},
	}}
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, url.Values{"filters": {`{"Sublingkup":["Massa"],"Jenis data":["Sertifikat Disahkan"]}`}}); err != nil {
		t.Fatal(err)
	}
	if len(data.Records) != 1 || data.Records[0].ID != "certificates:1" {
		t.Fatal("comparison filters must act on both normalized cohorts once")
	}
}
