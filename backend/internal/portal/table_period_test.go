package portal

import (
	"net/url"
	"strings"
	"testing"
)

func TestPeriodKeepsCohortDatesBeforeFilterAndDoesNotImplyLiveYTD(t *testing.T) {
	data := buildDeadlineTable([]deadlineEvent{{ID: "a", RequestID: "r", Day: "2020-09-10"}, {ID: "b", RequestID: "r", Day: "2026-09-15"}}, "target_selesai")
	q := url.Values{"view": {"deadlines"}, "year": {"0"}}
	configureTablePeriod(data, q)
	filterTable(data, "", "2026-01-01", "")
	if !strings.Contains(data.Period.Label, "2020–2026") || data.Period.FirstDate != "2020-09-10" || data.Period.LastDate != "2026-09-15" {
		t.Fatal("filters changed source coverage")
	}
	data.Chart = buildTableChart(data, "Bidang")
	configureTableMeaning(data, q)
	if data.Chart.ValueLabel != "Jumlah kejadian perubahan target" {
		t.Fatal("events presented as duration or tools")
	}
	current := buildDeadlineTable([]deadlineEvent{{Day: "2026-09-15"}}, "target_selesai")
	configureTablePeriod(current, url.Values{"view": {"deadlines"}, "year": {"2026"}})
	if current.Period.Label != "Snapshot tersimpan · tahun tanggal perubahan 2026" || current.Period.LastDate != "2026-09-15" || !strings.Contains(current.Period.Basis, "Cutoff resmi belum tersedia") {
		t.Fatal("snapshot coverage became a live-year claim")
	}
	stock := newExplorationTable("SDM", "Periode sumber", nil, nil)
	configureTablePeriod(stock, url.Values{"view": {"mrb"}, "metric": {"personnel"}})
	if !strings.Contains(stock.Period.Label, "tanggal pembaruan belum tersedia") {
		t.Fatal("undated stock called YTD")
	}
}

func TestUPYearsOnlyShowRecordedYears(t *testing.T) {
	data := newExplorationTable("Pendaftaran UP", "Tanggal daftar", []tableColumn{{"Tahun Sumber", "text"}}, []string{"Tahun Sumber"})
	addExplorationRow(data, "first", "source", "1", "2023-01-01", []any{"2023"}, nil)
	addExplorationRow(data, "next", "source", "2", "2026-01-01", []any{"2026"}, nil)
	data.Chart = buildTableChart(data, "Tahun Sumber")
	configureExplorationChart(data, url.Values{"view": {"services"}, "metric": {"up"}, "year": {"0"}})
	if len(data.Chart.Points) != 2 || data.Chart.Points[0].Label != "2023" || data.Chart.Points[1].Label != "2026" {
		t.Fatal("unrecorded years became zero-valued observations")
	}
}
