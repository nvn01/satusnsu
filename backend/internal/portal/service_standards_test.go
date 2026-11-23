package portal

import (
	"encoding/csv"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

type serviceStandardPilotFixture struct {
	Source    serviceStandardSource `json:"source"`
	Standards []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Days  *int   `json:"days"`
	} `json:"standards"`
	Orders   []serviceStandardOrder `json:"orders"`
	Expected struct {
		Orders         int                    `json:"orders"`
		CompleteReview int                    `json:"completeReview"`
		Stages         []serviceStandardStage `json:"stages"`
	} `json:"expected"`
}

func serviceStandardFixture(t *testing.T) (serviceStandardPilotFixture, []serviceStandardDefinition) {
	t.Helper()
	raw, err := os.ReadFile("testdata/service-standards-massa-pilot.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture serviceStandardPilotFixture
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	historyRaw, err := os.ReadFile("testdata/service-standard-target-history-pilot.json")
	if err != nil {
		t.Fatal(err)
	}
	var history map[string][]serviceStandardTargetChange
	if err = json.Unmarshal(historyRaw, &history); err != nil {
		t.Fatal(err)
	}
	for i := range fixture.Orders {
		fixture.Orders[i].Laboratory = "Massa"
		fixture.Orders[i].LaboratoryCode = "SNSU-MASSA"
		fixture.Orders[i].TargetChanges = history[fixture.Orders[i].SourceID]
	}
	definitions := []serviceStandardDefinition{}
	for _, stage := range fixture.Standards {
		index, _ := strconv.Atoi(stage.ID)
		definitions = append(definitions, serviceStandardDefinition{ID: stage.ID, Label: serviceStandardLabels[index-1], MasterLabel: stage.Label, Days: stage.Days})
	}
	return fixture, definitions
}

func standardFixtureTable(t *testing.T) (*tableData, serviceStandardPilotFixture) {
	t.Helper()
	fixture, definitions := serviceStandardFixture(t)
	data := buildServiceStandardTable(fixture.Orders, definitions, &fixture.Source, "pilot")
	data.Total, data.SourceTotal = len(data.Records), len(data.Records)
	data.Query = url.Values{"view": {"services"}, "metric": {"service-standards"}, "field": {"massa"}, "year": {"2026"}, "cohort": {"pilot"}}
	data.Chart = buildTableChart(data, "Kelengkapan monitoring review")
	data.Metrics = tableInsightMetrics(data, data.Query)
	data.ServiceStandardReview = summarizeServiceStandards(data)
	return data, fixture
}

func TestServiceStandardPilotMatchesOriginal27Orders(t *testing.T) {
	data, fixture := standardFixtureTable(t)
	review := data.ServiceStandardReview
	if len(data.Records) != 27 || review.Orders != fixture.Expected.Orders || review.CompleteReview != 10 || review.CompleteReview != fixture.Expected.CompleteReview {
		t.Fatal("pilot denominator or complete-review cohort changed", review)
	}
	for i, stage := range review.Stages {
		expected := fixture.Expected.Stages[i]
		if stage.ID != expected.ID || stage.Covered != expected.Covered || stage.Within != expected.Within || stage.Late != expected.Late || stage.Missing != expected.Missing || stage.Other != 0 || stage.Covered+stage.Missing != 27 {
			t.Fatal("source monitoring totals changed", stage, expected)
		}
	}
	if fixture.Source.Checksum != "4d6fc447df1a2ea7e28d194f10d8dd00aeda32aef5de74bd3214bcd33bcda9c3" || fixture.Source.PilotFrom != "2026-10-01" || fixture.Source.PilotThrough != "2026-11-06" {
		t.Fatal("pilot source lineage changed", fixture.Source)
	}
	if review.Stages[1].Days != nil || *review.Stages[2].Days != 2 || *review.Stages[3].Days != 1 || *review.Stages[4].Days != 1 {
		t.Fatal("master null or target units were replaced")
	}
}

func assertStandardSourceRows(t *testing.T, header []string, rows [][]string, fixture serviceStandardPilotFixture) {
	t.Helper()
	indices := map[string]int{}
	for index, label := range header {
		indices[label] = index
	}
	value := func(row []string, label string) string {
		t.Helper()
		index, ok := indices[label]
		if !ok {
			t.Fatal("missing source column", label)
		}
		if index >= len(row) {
			return ""
		}
		return row[index]
	}
	expected := map[string]serviceStandardOrder{}
	for _, order := range fixture.Orders {
		expected[order.SourceID] = order
	}
	if len(rows) != len(expected) {
		t.Fatal("export omitted or duplicated orders", len(rows), len(expected))
	}
	seen := map[string]bool{}
	for _, row := range rows {
		key := value(row, "ID kalibrasi sumber")
		order, ok := expected[key]
		if !ok || seen[key] {
			t.Fatal("export contains a foreign or duplicated identity", key)
		}
		seen[key] = true
		if value(row, "ID / Baris Sumber") != key || value(row, "Tabel Sumber") != "kalibrasi" || value(row, "Tanggal Daftar") != order.Registered {
			t.Fatal("export source identity or registration changed", key)
		}
		observed := map[string]serviceStandardObservation{}
		for _, observation := range order.Monitoring {
			observed[observation.Stage] = observation
		}
		for index, label := range serviceStandardLabels {
			observation, present := observed[strconv.Itoa(index+1)]
			status, target, actual, id := "Monitoring belum tercatat", "", "", ""
			if present {
				status, target, actual, id = observation.Status, strconv.Itoa(observation.Target), strconv.Itoa(observation.Realization), observation.SourceID
			}
			if value(row, "Status "+label) != status || value(row, label+" · target") != target || value(row, label+" · realisasi") != actual || value(row, label+" · ID monitoring") != id {
				t.Fatal("monitoring values or null/zero semantics changed", key, label)
			}
		}
		for _, milestone := range serviceStandardDates {
			if value(row, "Tanggal "+milestone.Label) != tableDay(order.Milestones[milestone.Field]) || value(row, milestone.Field+" (literal sumber)") != order.Milestones[milestone.Field] {
				t.Fatal("source milestone changed", key, milestone.Field)
			}
		}
		if value(row, "Riwayat target") != serviceStandardTargetHistory(order) || value(row, "Jumlah perubahan target") != strconv.Itoa(len(order.TargetChanges)) || value(row, "Hasil target akhir") != serviceStandardFinalResult(order) {
			t.Fatal("literal target history or final result differs", key)
		}
	}
}

func TestServiceStandardDetailsCSVAndExcelPreserveEveryPilotValue(t *testing.T) {
	data, fixture := standardFixtureTable(t)
	raw, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	csvRows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(raw), "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	assertStandardSourceRows(t, csvRows[0], csvRows[1:], fixture)
	for _, record := range data.Records {
		fields := map[string]string{}
		for _, detail := range record.Details {
			fields[detail.Label] = detail.Value
		}
		for index, column := range data.Columns {
			if fields[column.Label] != textValue(record.Cells[index]) {
				t.Fatal("detail and table disagree", record.SourceID, column.Label)
			}
		}
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	rows, err := workbook.GetRows("Data", excelize.Options{RawCellValue: true})
	if err != nil {
		t.Fatal(err)
	}
	for col, label := range rows[0] {
		for _, column := range data.Columns {
			if column.Label != label || column.Type != "date" {
				continue
			}
			for index := 1; index < len(rows); index++ {
				if col >= len(rows[index]) || rows[index][col] == "" {
					continue
				}
				serial, err := strconv.ParseFloat(rows[index][col], 64)
				if err != nil {
					t.Fatal("Excel source date is not a date", label, err)
				}
				parsed, err := excelize.ExcelDateToTime(serial, false)
				if err != nil {
					t.Fatal(err)
				}
				rows[index][col] = parsed.Format(time.DateOnly)
			}
		}
	}
	assertStandardSourceRows(t, rows[0], rows[1:], fixture)
}

func TestServiceStandardFiltersRecalculateCoverageAndKeepSnapshotPeriod(t *testing.T) {
	data, _ := standardFixtureTable(t)
	q := url.Values{"view": {"services"}, "metric": {"service-standards"}, "year": {"2026"}}
	configureTablePeriod(data, q)
	if data.Period.Cutoff != "" || !strings.Contains(data.Period.Basis, "belum terverifikasi") {
		t.Fatal("observed date became a business cutoff", data.Period)
	}
	filterTable(data, "24194", "", "")
	review := summarizeServiceStandards(data)
	if review.Orders != 1 || review.CompleteReview != 1 || review.Stages[2].Late != 1 || review.Stages[3].Late != 1 || review.Stages[4].Within != 1 {
		t.Fatal("search summarized a broader cohort", review)
	}
	filterTable(data, "not-a-source-order", "", "")
	review = summarizeServiceStandards(data)
	if review.Orders != 0 || review.CompleteReview != 0 || review.Stages[2].Covered != 0 {
		t.Fatal("empty selection kept old counts", review)
	}
}

func TestServiceStandardZeroMissingUnknownStatusAndTextKeys(t *testing.T) {
	fixture, definitions := serviceStandardFixture(t)
	orders := []serviceStandardOrder{
		{SourceID: "18446744073709551615", Registered: "2026-10-02", Order: "=PRIVATE-FORMULA", Monitoring: []serviceStandardObservation{{SourceID: "18446744073709551614", Stage: "3", Target: 2, Realization: 0, Status: "Lebih Cepat"}}},
		{SourceID: "24", Registered: "2026-10-03", Monitoring: []serviceStandardObservation{{SourceID: "25", Stage: "3", Target: 2, Realization: 0, Status: "Status sumber lain"}}},
		{SourceID: "26", Registered: "2026-10-04"},
	}
	data := buildServiceStandardTable(append(orders, orders[0]), definitions, &fixture.Source, "pilot")
	review := summarizeServiceStandards(data)
	if review.Orders != 3 || review.CompleteReview != 0 || review.NoMonitoring != 1 || review.Stages[2].Within != 1 || review.Stages[2].Other != 1 || review.Stages[2].Missing != 1 {
		t.Fatal("zero, unknown status, missing or duplicate identity changed", review)
	}
	raw, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "18446744073709551615") || !strings.Contains(string(raw), "18446744073709551614") || !strings.Contains(string(raw), "'=PRIVATE-FORMULA") {
		t.Fatal("text keys lost precision or spreadsheet formula became active")
	}
}

func TestServiceStandardRejectsUnsupportedCohortsBeforeDatabaseReads(t *testing.T) {
	for _, query := range []string{"field=kelistrikan", "field=massa&cohort=invalid", "field=massa&measurement=torsi", "field=massa&customerType=external"} {
		api := &spartaAPI{}
		_, status, err := api.serviceTable(httptest.NewRequest("GET", "/api/table-view?view=services&metric=service-standards&year=2026&"+query, nil))
		if status != 400 || err == nil {
			t.Fatal("invalid scope reached the database", query, status, err)
		}
	}
}

func TestServiceStandardScalarKeepsTypedSourceNumbersAndNull(t *testing.T) {
	for _, test := range []struct{ raw, want string }{{`16`, "16"}, {`"16"`, "16"}, {`18446744073709551615`, "18446744073709551615"}, {`null`, ""}, {`"2026-10-02"`, "2026-10-02"}} {
		got, err := serviceStandardScalar(json.RawMessage(test.raw))
		if err != nil || got != test.want {
			t.Fatal("typed source scalar changed", test.raw, got, err)
		}
	}
	if _, err := serviceStandardScalar(json.RawMessage(`{"id":16}`)); err == nil {
		t.Fatal("nested payload accepted as a scalar")
	}
}
