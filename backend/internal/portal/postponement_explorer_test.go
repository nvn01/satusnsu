package portal

import (
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func postponementFixture() *tableData {
	data := newExplorationTable("Target", "Perubahan", []tableColumn{{"Pelaksana tercatat pada alat", "text"}, {"Selisih Target (hari)", "number"}, {"Alasan", "text"}}, []string{"Pelaksana tercatat pada alat"})
	for _, row := range []struct {
		id, day, executor, reason string
		days                      any
	}{
		{"b", "2026-01-02", "Maharani Ratna Palupi", "Laporan", 9},
		{"a", "2026-01-02", "Maharani Ratna Palupi", "Laporan", 9},
		{"c", "2026-02-01", "Ocka Hedrony", "Laporan", 3},
		{"d", "", "", "Maharani dan Ocka disebut dalam alasan", nil},
		{"e", "2025-12-01", "Ahmad Badrus Soleh, Arif Rahman Hakim", "Laporan", 15},
	} {
		addExplorationRow(data, row.id, "aktivitas_layanan", row.id, row.day, []any{row.executor, row.days, row.reason}, nil)
	}
	data.SourceTotal = len(data.Records)
	return data
}

func eventQuery(values url.Values) url.Values {
	values.Set("view", "deadlines")
	values.Set("direction", "postponed")
	return values
}

func TestPostponementNameSearchMatchesExecutorsOnly(t *testing.T) {
	for name, expected := range map[string][]string{
		" RATNA maha ": {"b", "a"}, "ock": {"c"}, "arif hak": {"e"}, "not-recorded": {},
	} {
		data := postponementFixture()
		if err := selectPostponementEvents(data, eventQuery(url.Values{"executorName": {name}})); err != nil {
			t.Fatal(err)
		}
		filterTable(data, "", "", "")
		ids := []string{}
		for _, row := range data.Records {
			ids = append(ids, row.ID)
		}
		if !reflect.DeepEqual(ids, expected) || data.Total != len(expected) || data.SourceTotal != 5 {
			t.Fatalf("%s matched unrelated fields or changed grain: %v", name, ids)
		}
	}
}

func TestPostponementSortingKeepsMissingLastAndStablePageBoundaries(t *testing.T) {
	for order, expected := range map[string][]string{
		"newest": {"c", "a", "b", "e", "d"}, "oldest": {"e", "a", "b", "c", "d"},
		"days-desc": {"e", "a", "b", "c", "d"}, "days-asc": {"c", "a", "b", "e", "d"},
		"name-asc": {"e", "a", "b", "c", "d"}, "name-desc": {"c", "a", "b", "e", "d"},
	} {
		for _, reverse := range []bool{false, true} {
			data := postponementFixture()
			if reverse {
				for i, j := 0, len(data.Records)-1; i < j; i, j = i+1, j-1 {
					data.Records[i], data.Records[j] = data.Records[j], data.Records[i]
				}
			}
			if err := selectPostponementEvents(data, eventQuery(url.Values{"eventSort": {order}})); err != nil {
				t.Fatal(err)
			}
			ids := []string{}
			for _, row := range data.Records {
				ids = append(ids, row.ID)
			}
			if !reflect.DeepEqual(ids, expected) {
				t.Fatalf("%s is not stable before paging: %v", order, ids)
			}
		}
	}
}

func TestPostponementSelectionRejectsInvalidValuesBeforeMutatingRows(t *testing.T) {
	for _, q := range []url.Values{
		eventQuery(url.Values{"eventSort": {"unknown"}}),
		eventQuery(url.Values{"executorName": {strings.Repeat("x", 121)}}),
		{"view": {"services"}, "eventSort": {"newest"}},
	} {
		data := postponementFixture()
		if err := selectPostponementEvents(data, q); err == nil || len(data.Records) != 5 || data.Records[0].ID != "b" {
			t.Fatal("invalid filter accepted or changed rows")
		}
	}
}

func TestPostponementAllExportAndPresentationBypassNameFilter(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/table-view?view=deadlines&direction=postponed&year=2026&executorName=Ratna&eventSort=days-desc&exportScope=all", nil)
	prepared, _, err := prepareTableRequest(httptest.NewRecorder(), r, false)
	if err != nil || prepared.URL.Query().Get("executorName") != "" || prepared.URL.Query().Get("eventSort") != "days-desc" {
		t.Fatal("all export silently narrowed by the carried name search")
	}
	source, filtered := presentationSourceRequest(r)
	if !filtered || source.URL.Query().Get("executorName") != "" || source.URL.Query().Get("year") != "2026" || r.URL.Query().Get("executorName") != "Ratna" {
		t.Fatal("diagram choices or source request changed")
	}
}
