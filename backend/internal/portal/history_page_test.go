package portal

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"testing"
)

func TestHistoryPageAcrossFormerCeiling(t *testing.T) {
	for _, total := range []int{99999, 100000, 100001} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			r := httptest.NewRequest("GET", "/?view=history&year=0&chartId=history-year&pageSize=10&page=10001", nil)
			q := r.URL.Query()
			data, normalize := tableNormalizer("history", q, nil)
			p := newHistoryPage(r, data, dashboardChartContracts["history-year"])
			for n := 1; n <= total; n++ {
				c := certificateRecord{Certificate: strconv.Itoa(n), Authorized: "2026-02-15", Field: "massa", Relation: "E"}
				p.accept(normalize(c.fields()))
			}
			if len(data.Records) != 0 || len(p.window) > 10 || len(p.last) > 10 {
				t.Fatal("page retained full detail rows")
			}
			got, code, err := p.finish()
			if err != nil || code != http.StatusOK {
				t.Fatal(code, err)
			}
			if got.SourceTotal != total || got.Total != total || got.Page != (total+9)/10 ||
				len(got.Records) != (total-1)%10+1 || got.Records[len(got.Records)-1].SourceID != strconv.Itoa(total) ||
				len(got.Chart.Points) != 1 || got.Chart.Points[0].Value != float64(total) || got.Metrics[0].Value != float64(total) {
				t.Fatal("window, chart or totals lost records", got.Total, got.Page, len(got.Records), got.Chart)
			}
		})
	}
}

func TestHistoryPageMatchesCompleteExport(t *testing.T) {
	for _, extra := range []url.Values{
		{"page": {"2"}, "chartId": {"history-year"}},
		{"q": {"ORD-1"}, "group": {"Bulan"}},
		{"q": {"ORD-1"}, "chartId": {"history-year"}, "customerType": {"external"}},
		{"customerType": {"external"}, "year": {"2026"}, "group": {"Jenis Pelanggan"}},
		{"category": {"Massa"}, "years": {"2025,2026"}, "group": {"Tahun"}},
		{"from": {"2025-01-01"}, "to": {"2025-12-31"}, "group": {"Triwulan"}},
		{"filters": {`{"Bidang":["Massa"]}`}, "page": {"9999"}},
		{"q": {"no-match"}},
	} {
		q := url.Values{"view": {"history"}, "year": {"0"}, "pageSize": {"5"}}
		for key, value := range extra {
			q[key] = value
		}
		t.Run(extra.Encode(), func(t *testing.T) {
			r := httptest.NewRequest("GET", "/?"+q.Encode(), nil)
			contract, hasContract, err := resolveDashboardChart(q)
			if err != nil {
				t.Fatal(err)
			}
			data, normalize := tableNormalizer("history", q, nil)
			p := newHistoryPage(r, data, contract)
			source := tableSourceResponse{}
			for i := 0; i < 31; i++ {
				c := certificateRecord{
					Certificate: strconv.Itoa(i), Order: fmt.Sprintf("ORD-%d", i),
					Field: []string{"massa", "panjang"}[i%2], Relation: []string{"", "E", "I"}[i%3],
					Authorized: []string{"", "2026-06-07", "2025-02-10", "2026-01-01"}[i%4],
				}
				encoded, _ := json.Marshal(c)
				var fields map[string]any
				if err := json.Unmarshal(encoded, &fields); err != nil || !reflect.DeepEqual(fields, c.fields()) {
					t.Fatal("source fields changed", err)
				}
				source.Records = append(source.Records, fields)
				p.accept(normalize(c.fields()))
			}
			got, _, err := p.finish()
			if err != nil {
				t.Fatal(err)
			}
			if baseRequest, filtered := presentationSourceRequest(r); filtered {
				baseQuery := baseRequest.URL.Query()
				base, normalize := tableNormalizer("history", baseQuery, nil)
				plain := newHistoryPage(baseRequest, base, contract)
				for _, row := range source.Records {
					plain.accept(normalize(row))
				}
				expected, _, err := plain.finish()
				if err != nil || !reflect.DeepEqual(got.PresentationSource, &expected.Chart) {
					t.Fatal("unfiltered chart changed during the single-pass search", err)
				}
				got.PresentationSource = nil
			}
			all := normalizeTable("history", q, source)
			if err := filterTableCustomerType(all, q); err != nil {
				t.Fatal(err)
			}
			all.SourceTotal = len(all.Records)
			configureTablePeriod(all, q)
			configureTableFilters(all, q)
			buildTableFilterOptions(all)
			if err := filterTableCategory(all, q.Get("category")); err != nil {
				t.Fatal(err)
			}
			if err := filterTableFacets(all, q); err != nil {
				t.Fatal(err)
			}
			filterTable(all, q.Get("q"), q.Get("from"), q.Get("to"))
			group := q.Get("group")
			if hasContract {
				group = contract.Group
			}
			if group == "" {
				group = all.Groups[0]
			}
			all.Chart = buildTableChart(all, group)
			if hasContract {
				applyDashboardChart(all, q, contract)
			} else if err := configureTableChart(all, q); err != nil {
				t.Fatal(err)
			}
			all.Metrics = tableInsightMetrics(all, q)
			paginateTable(all, r)
			if !reflect.DeepEqual(got, all) {
				a, b := reflect.ValueOf(got).Elem(), reflect.ValueOf(all).Elem()
				for i := 0; i < a.NumField(); i++ {
					if !reflect.DeepEqual(a.Field(i).Interface(), b.Field(i).Interface()) {
						t.Errorf("different %s: %v vs %v", a.Type().Field(i).Name, a.Field(i), b.Field(i))
					}
				}
			}
		})
	}
}

func TestTableScanCannotBeRequestedAsPublicPage(t *testing.T) {
	var public *tableScan
	if public.limit(10) != 10 || (&tableScan{}).limit(10) != nil {
		t.Fatal("only internal table scans may bypass public page limits")
	}
}
