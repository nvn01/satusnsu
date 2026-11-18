package portal

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestCommonOutcomeKeepsActualSourceAndLiteralStatus(t *testing.T) {
	request := outcomeFixture("new", "Order dibatalkan Pelanggan")
	request.SourceTable, request.LiteralStatus = "kalibrasi", "Pendaftaran dibatalkan pelanggan"
	request.AcceptanceReason, request.CancellationReason = "", ""
	data := buildRequestOutcomes([]requestOutcome{request}, "SNSU_MRB", 2026, "")
	if len(data.Records) != 1 || data.Records[0].SourceTable != "kalibrasi" || data.Records[0].Groups["Status utama sumber"] != request.LiteralStatus || data.Records[0].Groups["Field alasan utama"] != "Belum tersedia pada sumber yang dipublikasikan" {
		t.Fatal("common outcome invented historical provenance or lost its literal status", data.Records)
	}
	request.LiteralStatus = ""
	data = buildRequestOutcomes([]requestOutcome{request}, "SNSU_MRB", 2026, "")
	if data.Records[0].Groups["Status utama sumber"] != "" {
		t.Fatal("an unknown literal status was filled with a classification label")
	}
}

func TestOutcomeSourceNoteRemainsSeparateFromReasonsDatesAndActors(t *testing.T) {
	request := outcomeFixture("note", "Pendaftaran ditolak")
	request.SourceTable = "kalibrasi"
	request.SourceNote = "Sesuai lingkup\nCatatan umum, bukan sebab keputusan."
	data := buildRequestOutcomes([]requestOutcome{request}, "SNSU_MRB", 2026, "massa")
	row := data.Records[0]
	if row.Groups["Catatan sumber"] != request.SourceNote || row.Groups["Alasan utama"] != outcomeReasonUnknown || row.Groups["Aktor keputusan"] != outcomeActorUnknown || row.Groups["Tanggal pembatalan lab"] != "Belum tersedia" {
		t.Fatal("a general note became a reason, actor or event date", row)
	}
	data.Query = url.Values{"view": {"services"}, "metric": {"request-outcomes"}}
	data.Total = len(data.Records)
	data.Chart = buildTableChart(data, outcomeReasonGroup)
	configureOutcomeChart(data)
	book, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	rows, err := book.GetRows("Data")
	if err != nil || len(rows) != 2 {
		t.Fatal("source note export unavailable", err)
	}
	note, reason := "", ""
	for i, label := range rows[0] {
		if label == "Catatan sumber" {
			note = rows[1][i]
		}
		if label == "Alasan utama" {
			reason = rows[1][i]
		}
	}
	if note != request.SourceNote || reason != outcomeReasonUnknown {
		t.Fatal("export changed source-note semantics", note, reason)
	}
}

func TestRequestOutcomeWorkbookRecalculatesLiteralReasonCounts(t *testing.T) {
	multi := outcomeFixture("multi", "Order dibatalkan Lab")
	multi.CancellationReason = "Standar rusak sehingga lab tidak memiliki kemampuan"
	single := outcomeFixture("single", "Pendaftaran ditolak")
	single.AcceptanceReason = "Di luar rentang ukur"
	data := buildRequestOutcomes([]requestOutcome{multi, single}, "SNSU_MRB", 2026, "")
	data.Query = url.Values{"view": {"services"}, "metric": {"request-outcomes"}}
	data.Total = len(data.Records)
	data.Chart = buildTableChart(data, outcomeReasonGroup)
	configureOutcomeChart(data)
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	rows, err := workbook.GetRows("Data")
	if err != nil || len(rows) != 3 || rows[1][0] == rows[2][0] {
		t.Fatal("workbook expanded a multi-tag source registration")
	}
	for i, point := range data.Chart.Points {
		cell := fmt.Sprintf("B%d", i+2)
		formula, _ := workbook.GetCellFormula("Diagram", cell)
		value, err := workbook.CalcCellValue("Diagram", cell)
		if err != nil || value != fmt.Sprint(point.Value) || formula == "" {
			t.Fatalf("source-reason chart recalculation differs: %s %s %v want %v", formula, value, err, point.Value)
		}
	}
	// Editing literal reasons must change the dependent count, not cached values.
	if err := workbook.SetCellValue("Data", "G2", data.Chart.Points[0].Label); err != nil {
		t.Fatal(err)
	}
	if err := workbook.SetCellValue("Data", "G3", data.Chart.Points[0].Label); err != nil {
		t.Fatal(err)
	}
	if value, err := workbook.CalcCellValue("Diagram", "B2"); err != nil || value != "2" {
		t.Fatalf("membership formula is a frozen cached count: %s %v", value, err)
	}
	if note, err := workbook.GetCellValue("Catatan data", "B2"); err != nil || !strings.Contains(note, "Cutoff resmi sumber belum tersedia") || !strings.Contains(note, "Aktor keputusan belum tersedia") {
		t.Fatal("export lost source/cutoff/actor limitations")
	}
}

func outcomeFixture(id, status string) requestOutcome {
	return requestOutcome{ID: id, SourceID: "source-" + id, Directorate: "SNSU_MRB", Field: "massa", Registered: "2026-02-03", Status: status, Order: "SAME-ORDER", Instrument: "Fixture instrument", SourceFile: "fixture.sql"}
}

func TestRequestOutcomeGrainScopeAndSourceReasons(t *testing.T) {
	rejected := outcomeFixture("r", "Pendaftaran ditolak")
	rejected.AcceptanceReason = "Belum mempunyai kemampuan"
	cancelled := outcomeFixture("c", "Order dibatalkan Lab")
	cancelled.AcceptanceReason = "Belum mempunyai kemampuan"
	cancelled.CancellationReason = "Duplikasi Order"
	customer := outcomeFixture("u", "Order dibatalkan Pelanggan")
	customer.CancellationReason = "NULL"
	deleted := outcomeFixture("d", "Pendaftaran ditolak")
	deleted.Deleted = true
	foreign := outcomeFixture("f", "Pendaftaran ditolak")
	foreign.Directorate = "SNSU_TK"
	foreign.Field = "suhu"
	old := outcomeFixture("o", "Pendaftaran ditolak")
	old.Registered = "2025-04-01"
	processing := outcomeFixture("p", "Pendaftaran diterima")
	items := []requestOutcome{rejected, cancelled, customer, deleted, foreign, old, processing, rejected}
	data := buildRequestOutcomes(items, "SNSU_MRB", 2026, "")
	if len(data.Records) != 3 || data.OutcomeContext.Population != 4 {
		t.Fatalf("source IDs were duplicated or scope/year/deleted rows leaked: %+v", data.OutcomeContext)
	}
	if data.Records[0].Cells[5] != "Belum mempunyai kemampuan" || data.Records[1].Cells[5] != "Duplikasi Order" || data.Records[2].Cells[5] != outcomeReasonUnknown {
		t.Fatalf("primary reason followed wrong status or fabricated missing: %+v", data.Records)
	}
	if !strings.Contains(data.Records[1].Groups["Catatan penerimaan sebelumnya"], "kemampuan") || len(data.Records[1].MultiGroups[outcomeReasonGroup]) != 1 || data.Records[1].MultiGroups[outcomeReasonGroup][0] != "Duplikasi Order" {
		t.Fatal("an old acceptance reason became the current cancellation classification")
	}
	for _, row := range data.Records {
		if row.Cells[8] != outcomeActorUnknown {
			t.Fatal("a decision actor was inferred")
		}
	}
	if len(buildRequestOutcomes(items, "SNSU_MRB", 2026, "panjang").Records) != 0 {
		t.Fatal("laboratory filter widened the cohort")
	}
	if len(buildRequestOutcomes(items, "SNSU_TK", 2026, "").Records) != 1 {
		t.Fatal("TK selection was mixed with MRB")
	}
	if len(buildRequestOutcomes(items, "SNSU_MRB", 0, "").Records) != 4 {
		t.Fatal("all-years filter lost source year")
	}
}

func TestRequestOutcomeSelectedYearsKeepPopulationInScope(t *testing.T) {
	items := []requestOutcome{}
	for _, year := range []int{2023, 2025, 2026} {
		for _, status := range []string{"Pendaftaran ditolak", "Pendaftaran diterima"} {
			row := outcomeFixture(fmt.Sprintf("%d-%s", year, status), status)
			row.Registered = fmt.Sprintf("%d-02-03", year)
			items = append(items, row)
		}
	}
	unknown := outcomeFixture("unknown", "Pendaftaran ditolak")
	unknown.Registered = ""
	foreign := outcomeFixture("foreign", "Pendaftaran diterima")
	foreign.Directorate = "SNSU_TK"
	otherLab := outcomeFixture("other-lab", "Pendaftaran diterima")
	otherLab.Field = "panjang"
	items = append(items, unknown, foreign, otherLab, items[0])
	selected := buildRequestOutcomesForYears(items, "SNSU_MRB", []int{2023, 2026}, "massa")
	if selected.OutcomeContext.Population != 4 || len(selected.Records) != 2 {
		t.Fatalf("selected denominator included another year, scope, lab or duplicate: %+v", selected.OutcomeContext)
	}
	if len(selected.OutcomeContext.Years) != 3 {
		t.Fatal("source-year discovery was narrowed to selected years")
	}
	all := buildRequestOutcomesForYears(items, "SNSU_MRB", nil, "massa")
	if all.OutcomeContext.Population != 7 || len(all.Records) != 4 {
		t.Fatal("all-years lost undated source registrations", all.OutcomeContext)
	}
}

func TestRequestOutcomeMultilineLiteralReasonsAndFiltersKeepUniqueRows(t *testing.T) {
	row := outcomeFixture("multi", "Order dibatalkan Lab")
	row.CancellationReason = "Standar (CMM)\nyang dimiliki lab rusak parah, sehingga lab tidak memiliki kemampuan"
	other := outcomeFixture("other", "Pendaftaran ditolak")
	other.AcceptanceReason = "Di luar rentang ukur"
	build := func() *tableData {
		d := buildRequestOutcomes([]requestOutcome{row, other}, "SNSU_MRB", 2026, "")
		configureTableFilters(d, url.Values{"view": {"services"}, "metric": {"request-outcomes"}, "group": {outcomeReasonGroup}})
		buildTableFilterOptions(d)
		return d
	}
	data := build()
	if len(data.Records[0].MultiGroups[outcomeReasonGroup]) != 1 || data.Records[0].MultiGroups[outcomeReasonGroup][0] != row.CancellationReason {
		t.Fatalf("multiline reason was classified into invented causes: %+v", data.Records[0].MultiGroups)
	}
	if err := filterTableFacets(data, url.Values{"filters": {`{"Alasan sumber":["Di luar rentang ukur"]}`}}); err != nil || len(data.Records) != 1 || data.Records[0].ID != "request-outcome:other" {
		t.Fatalf("literal source-reason filter changed the registration cohort: %v %+v", err, data.Records)
	}
	data = build()
	data.Chart = buildTableChart(data, outcomeReasonGroup)
	configureOutcomeChart(data)
	if data.Chart.RecordCount != 2 || data.Chart.Overlapping || len(data.Chart.Points) != 2 {
		t.Fatal("literal reasons duplicated the denominator")
	}
	if err := configureTableChart(data, url.Values{"view": {"services"}, "metric": {"request-outcomes"}, "chartType": {"pie"}}); err == nil {
		t.Fatal("overlapping classification accepted pie")
	}
	if len(outcomeMetrics(data)) == 0 || outcomeMetrics(data)[0].Value != 2 {
		t.Fatal("metrics summed tags instead of registrations")
	}
	columns, exported := tableExportRows(data)
	if len(exported) != 2 || textValue(exported[0][6]) != row.CancellationReason || len(columns) <= len(data.Columns) {
		t.Fatal("export lost unique rows, literal reason or provenance")
	}
}

func TestRequestOutcomeUnknownDatesConflictsAndNonOutcomeRegression(t *testing.T) {
	for _, reason := range []string{"", "NULL", "none", "-", "n/a", "0"} {
		if tags := outcomeReasonTags(reason); len(tags) != 1 || tags[0] != outcomeReasonUnknown {
			t.Fatalf("placeholder became a cause: %q", reason)
		}
	}
	for _, reason := range []string{"Sistem mengalami kerusakan", "Bukan karena standar rusak", "Kuota tidak penuh"} {
		if got := outcomeReasonTags(reason); len(got) != 1 || got[0] != reason {
			t.Fatalf("source reason was replaced by an inferred category: %q %v", reason, got)
		}
	}
	if outcomeDate("25-09-2026") != "2026-09-25" || outcomeDate("2026-09-25") != "2026-09-25" || outcomeDate("31-02-2026") != "" {
		t.Fatal("confirmation date format or invalid date was misread")
	}
	p := outcomeFixture("c", "Order dibatalkan Lab")
	p.Certificate = "fixture-cert"
	p.AnalyticalStatus = "bersertifikat"
	p.AcceptanceCode = "tolakorder"
	if !strings.Contains(outcomeConflicts(p), "sertifikat") || !strings.Contains(outcomeConflicts(p), "penanda penolakan") || p.Status != "Order dibatalkan Lab" {
		t.Fatal("conflicts were erased by a precedence rewrite")
	}
	if _, status, err := resolvePortalScope("mrb", url.Values{"directorate": {"tk"}}); err == nil || status != 403 {
		t.Fatal("directorate RBAC widened the source")
	}
	if _, status, err := resolvePortalScope("mrb", url.Values{"field": {"suhu"}}); err == nil || status != 403 {
		t.Fatal("laboratory RBAC widened the source")
	}
	ordinary := newExplorationTable("Fixture", "Date", []tableColumn{{"Bidang", "text"}}, []string{"Bidang"})
	addExplorationRow(ordinary, "1", "fixture", "1", "", []any{"Massa"}, nil)
	addExplorationRow(ordinary, "2", "fixture", "2", "", []any{"Panjang"}, nil)
	buildTableFilterOptions(ordinary)
	if err := filterTableFacets(ordinary, url.Values{"filters": {`{"Bidang":["Massa"]}`}}); err != nil || len(ordinary.Records) != 1 || ordinary.Records[0].ID != "1" {
		t.Fatal("ordinary single-valued facets regressed")
	}
}
