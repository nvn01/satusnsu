package portal

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestExplorationDistributionsRetainRemainderAndEverySourceRow(t *testing.T) {
	for _, tc := range []struct {
		name, view, metric, group string
		categories, limit         int
		currency                  bool
	}{
		{"provinces", "services", "locations", "Provinsi", 28, 10, false},
		{"government-count", "recap", "government", "Instansi", 35, 12, false},
		{"government-money", "recap", "government", "Instansi", 35, 12, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := &tableData{AmountCol: -1}
			if tc.currency {
				data.AmountCol = 0
			}
			total, remainder := 0.0, 0.0
			for i := 1; i <= tc.categories; i++ {
				label := fmt.Sprintf("Kelompok %02d", i)
				if tc.metric == "locations" && i == 1 {
					label = "Belum terpetakan"
				}
				for j := 0; j < i; j++ {
					value := 1.0
					if tc.currency {
						value = float64(i) * 1000.25
					}
					data.Records = append(data.Records, tableRow{Cells: []any{value}, Groups: map[string]string{tc.group: label}})
					total += value
					if i <= tc.categories-tc.limit {
						remainder += value
					}
				}
			}
			data.Chart = buildTableChart(data, tc.group)
			query := url.Values{"view": {tc.view}, "metric": {tc.metric}}
			configureExplorationChart(data, query)
			if len(data.Chart.Points) != tc.limit+1 {
				t.Fatalf("distribution dropped the remainder: %+v", data.Chart.Points)
			}
			other := data.Chart.Points[tc.limit]
			if !other.Remainder || other.Value != remainder || other.Label != fmt.Sprintf("Kelompok lain (%d)", tc.categories-tc.limit) {
				t.Fatalf("wrong remainder: %+v; want value %v", other, remainder)
			}
			plotted := 0.0
			for _, point := range data.Chart.Points {
				plotted += point.Value
			}
			if plotted != total || len(data.Records) != tc.categories*(tc.categories+1)/2 {
				t.Fatalf("chart/source totals changed: %v / %v, rows %d", plotted, total, len(data.Records))
			}
			if tc.currency && other.Color != "DC5B41" || !tc.currency && other.Color != "056992" {
				t.Fatalf("existing color changed: %+v", other)
			}
			if notes := strings.Join(tableChartCoverageNotes(data), " "); !strings.Contains(notes, other.Label) || !strings.Contains(notes, "seluruh kelompok") {
				t.Fatalf("remainder coverage is unexplained: %q", notes)
			}
			// Rebuilding a cached cohort must not accumulate extra remainder rows.
			configureExplorationChart(data, query)
			if len(data.Chart.Points) != tc.limit+1 || data.Chart.Points[tc.limit].Value != remainder {
				t.Fatal("repeated presentation changed the distribution")
			}
		})
	}
}

func TestGovernmentRemainderDistinguishesUnknownMoneyFromKnownZero(t *testing.T) {
	for _, knownZero := range []bool{false, true} {
		data := &tableData{AmountCol: 0}
		for i := 1; i <= 12; i++ {
			data.Records = append(data.Records, tableRow{Cells: []any{float64(i)}, Groups: map[string]string{"Instansi": fmt.Sprintf("Instansi %02d", i)}})
		}
		data.Records = append(data.Records,
			tableRow{Cells: []any{nil}, Groups: map[string]string{"Instansi": "Belum diisi"}},
			tableRow{Cells: []any{"invalid"}, Groups: map[string]string{"Instansi": "Tidak valid"}},
		)
		if knownZero {
			data.Records = append(data.Records, tableRow{Cells: []any{float64(0)}, Groups: map[string]string{"Instansi": "Nol tercatat"}})
		}
		data.Chart = buildTableChart(data, "Instansi")
		configureExplorationChart(data, url.Values{"view": {"recap"}, "metric": {"government"}})
		other := data.Chart.Points[12]
		if other.Value != 0 || other.Missing == knownZero {
			t.Fatalf("remainder availability lost (known zero=%v): %+v", knownZero, other)
		}
		if notes := strings.Join(tableChartCoverageNotes(data), " "); !strings.Contains(notes, "2 catatan memiliki nilai uang belum tersedia/invalid") {
			t.Fatal("partial monetary coverage was hidden", notes)
		}
	}
}

func TestCalendarCoverageUsesCutoffAndKeepsObservedZeros(t *testing.T) {
	for _, id := range []string{"sparta-months", "validated-quarters"} {
		t.Run(id, func(t *testing.T) {
			view := "sparta"
			if id == "validated-quarters" {
				view = "validated"
			}
			query := url.Values{"view": {view}, "chartId": {id}, "kind": {"pelaksana"}}
			contract, _, err := resolveDashboardChart(query)
			if err != nil {
				t.Fatal(err)
			}
			data := &tableData{AmountCol: -1, Query: query, Period: &tablePeriod{LastDate: "2026-01-15", Cutoff: "2026-09-18"}, Records: []tableRow{
				{Date: "2026-01-15", Groups: map[string]string{"Bulan": "2026-01", "Triwulan": "TW 1", "Bidang": "Massa"}},
			}}
			data.Chart = buildTableChart(data, contract.Group)
			// Exercise the source/export path without configureTableVisual.
			applyDashboardChart(data, query, contract)
			covered := 9
			if id == "validated-quarters" {
				covered = 3
			}
			for i, point := range data.Chart.Points {
				if point.Missing != (i >= covered) || i > 0 && point.Value != 0 {
					t.Fatalf("cutoff or quiet observed period lost: %+v", point)
				}
			}
			if data.Chart.Points[0].Value != 1 {
				t.Fatal("observed activity changed")
			}
			data.Period.Cutoff = "2026-12-31"
			configureDashboardChartCoverage(data, contract)
			for _, point := range data.Chart.Points {
				if point.Missing {
					t.Fatal("full-year coverage retained a stale missing flag")
				}
			}
		})
	}
}

func TestCalendarCoverageKeepsStackedSeriesInSync(t *testing.T) {
	data := &tableData{Period: &tablePeriod{Cutoff: "2026-09-18"}, Chart: tableChart{
		Points: []tablePoint{{Label: "2026-09"}, {Label: "2026-10"}},
		Series: []tableSeries{{Values: []float64{0, 0}}, {Values: []float64{0, 0}}},
	}}
	configureDashboardChartCoverage(data, dashboardChartContracts["sparta-months"])
	for _, series := range data.Chart.Series {
		if len(series.Missing) != 2 || series.Missing[0] || !series.Missing[1] {
			t.Fatal("series would export future blanks as zeros", series)
		}
	}
	// Source observations must never be hidden, even if metadata is inconsistent.
	data.Chart.Series[0].Values[1] = 2
	configureDashboardChartCoverage(data, dashboardChartContracts["sparta-months"])
	if data.Chart.Points[1].Missing || data.Chart.Series[0].Missing[1] {
		t.Fatal("an actual source value was hidden by the cutoff")
	}
}

func TestCalendarCoverageDoesNotInferSnapshotFromLatestEvent(t *testing.T) {
	contract, _, _ := resolveDashboardChart(url.Values{"view": {"validated"}, "chartId": {"validated-quarters"}, "kind": {"revisi"}})
	data := &tableData{Period: &tablePeriod{LastDate: "2026-01-15"}, Chart: tableChart{Points: []tablePoint{{Label: "TW 4"}}}}
	configureDashboardChartCoverage(data, contract)
	if data.Chart.Points[0].Missing {
		t.Fatal("last event is not evidence that the source excludes later quarters")
	}
}

func TestActivityHistoryRetainsOlderMonthsAndExplainsUndatedRows(t *testing.T) {
	query := url.Values{"view": {"activities"}, "chartId": {"activity-months"}, "kind": {"pelaksana"}}
	contract, _, _ := resolveDashboardChart(query)
	data := &tableData{AmountCol: -1, Query: query, Period: &tablePeriod{FirstDate: "2025-12-05", LastDate: "2026-09-18", Cutoff: "2026-09-18"}, Records: []tableRow{
		{ID: "older", Date: "2025-12-05", Groups: map[string]string{"Bulan": "2025-12"}},
		{ID: "current", Date: "2026-09-18", Groups: map[string]string{"Bulan": "2026-09"}},
		{ID: "undated", Groups: map[string]string{"Bulan": "Tanpa tanggal"}},
	}}
	data.Chart = buildTableChart(data, "Bulan")
	applyDashboardChart(data, query, contract)
	plotted := 0.0
	for _, point := range data.Chart.Points {
		plotted += point.Value
		if point.Missing || point.Label == "Tanpa tanggal" {
			t.Fatal("history months became future periods or acquired an invented date", point)
		}
	}
	if plotted != 2 || len(data.Records) != 3 || data.Chart.Points[11].Value != 1 || data.Records[0].Date != "2025-12-05" || data.Records[2].Date != "" {
		t.Fatal("historical or undated source record changed")
	}
	notes := strings.Join(tableChartCoverageNotes(data), " ")
	if !strings.Contains(notes, "1 catatan belum bertanggal; tidak diplot") {
		t.Fatalf("undated chart gap is unexplained: %q", notes)
	}
}
