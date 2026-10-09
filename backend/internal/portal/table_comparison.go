package portal

import (
	"context"
	"net/http"
	"sort"
)

// Registration-year requests and authorization-year certificates are distinct
// cohorts, never a join on order names or a certificate count on request rows.
func (api *spartaAPI) loadComparisonTable(r *http.Request) (*tableData, int, error) {
	data := &tableData{Title: "Daftar vs. Sertifikat", DateLabel: "Tanggal acuan", AmountCol: -1, DateCol: 6,
		Columns: []tableColumn{{"Jenis data", "text"}, {"No. Order", "text"}, {"No. Sertifikat", "text"}, {"Sublingkup", "text"}, {"Layanan / Alat", "text"}, {"Pelanggan", "text"}, {"Tanggal Acuan", "date"}},
		Groups:  []string{"Sublingkup", "Bulan", "Triwulan", "Jenis data", "Pelanggan"}, Records: []tableRow{}}
	for index, metric := range []string{"requests", "certificates"} {
		request := r.Clone(context.WithValue(r.Context(), tableSelectionKey{}, (*tableSelection)(nil)))
		copyURL := *r.URL
		request.URL = &copyURL
		query := request.URL.Query()
		query.Set("metric", metric)
		query.Del("chartId")
		query.Del("q")
		query.Del("from")
		query.Del("to")
		query.Del("category")
		query.Del("filters")
		query.Del("bounds")
		query.Set("chartType", "bar")
		query.Set("group", "Sublingkup")
		request.URL.RawQuery = query.Encode()
		cohort, status, err := api.loadTable(request)
		if err != nil {
			return nil, status, err
		}
		label := []string{"Daftar (Permohonan)", "Sertifikat Disahkan"}[index]
		for _, row := range cohort.Records {
			values := map[string]any{}
			for i, column := range cohort.Columns {
				values[column.Label] = row.Cells[i]
			}
			row.ID = metric + ":" + row.ID
			row.Groups["Jenis data"] = label
			row.Cells = []any{label, values["No. Order"], values["No. Sertifikat"], values["Sublingkup"], values["Layanan / Alat"], values["Pelanggan"], row.Date}
			data.Records = append(data.Records, row)
		}
	}
	sort.SliceStable(data.Records, func(i, j int) bool { return data.Records[i].Date > data.Records[j].Date })
	data.SourceTotal = len(data.Records)
	configureTableFilters(data, r.URL.Query())
	buildTableFilterOptions(data)
	if err := filterTableCategory(data, r.URL.Query().Get("category")); err != nil {
		return nil, 400, err
	}
	if err := filterTableFacets(data, r.URL.Query()); err != nil {
		return nil, 400, err
	}
	filterTable(data, r.URL.Query().Get("q"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err := selectTableRows(data, r); err != nil {
		return nil, 400, err
	}
	data.Query = r.URL.Query()
	data.Chart = buildTableChart(data, "Sublingkup")
	contract, _, _ := resolveDashboardChart(data.Query)
	applyDashboardChart(data, data.Query, contract)
	counts := map[string]float64{}
	for _, row := range data.Records {
		counts[row.Groups["Jenis data"]]++
	}
	data.Metrics = []tableMetric{{Label: "Permohonan terdaftar", Value: counts["Daftar (Permohonan)"]}, {Label: "Sertifikat disahkan", Value: counts["Sertifikat Disahkan"]}, {Label: "Sublingkup", Value: float64(len(data.Chart.Points))}, {Label: "Baris sumber", Value: float64(data.Total)}}
	return data, http.StatusOK, nil
}
