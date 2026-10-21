package portal

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestRequestOutcomeWorkbookRecalculatesOverlappingMembership(t *testing.T) {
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
		if err != nil || value != fmt.Sprint(point.Value) || !strings.HasPrefix(formula, "SUM(") {
			t.Fatalf("overlapping chart recalculation differs: %s %s %v want %v", formula, value, err, point.Value)
		}
	}
	// Editing one row's group membership must change the dependent count.
	if err := workbook.SetCellValue("Data", "G2", "Alat / standar sementara"); err != nil {
		t.Fatal(err)
	}
	if value, err := workbook.CalcCellValue("Diagram", "B2"); err != nil || value != "1" {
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
	if !strings.Contains(data.Records[1].Groups["Catatan penerimaan sebelumnya"], "kemampuan") || len(data.Records[1].MultiGroups[outcomeReasonGroup]) != 1 || data.Records[1].MultiGroups[outcomeReasonGroup][0] != "Administratif / duplikasi / spam" {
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

func TestRequestOutcomeMultilineOverlapAndFiltersKeepUniqueRows(t *testing.T) {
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
	if len(data.Records[0].MultiGroups[outcomeReasonGroup]) != 2 {
		t.Fatalf("multiline technical evidence/overlap lost: %+v", data.Records[0].MultiGroups)
	}
	for _, label := range []string{"Kapabilitas / rentang", "Alat / standar sementara"} {
		if err := filterTableFacets(data, url.Values{"filters": {`{"Kelompok alasan sementara":["` + label + `"]}`}}); err != nil {
			t.Fatal(err)
		}
		if label == "Alat / standar sementara" && len(data.Records) != 1 {
			t.Fatal("multi-tag filter did not select its forming source registration")
		}
	}
	data = build()
	if err := filterTableFacets(data, url.Values{"filters": {`{"Kelompok alasan sementara":["Kapabilitas / rentang","Alat / standar sementara"]}`}}); err != nil || len(data.Records) != 2 {
		t.Fatalf("OR over tags duplicated a registration: %v", err)
	}
	data.Chart = buildTableChart(data, outcomeReasonGroup)
	configureOutcomeChart(data)
	if data.Chart.RecordCount != 2 || !data.Chart.Overlapping || chartCanShowComposition(data.Chart) {
		t.Fatal("overlapping causes became a composition/denominator")
	}
	if err := configureTableChart(data, url.Values{"view": {"services"}, "metric": {"request-outcomes"}, "chartType": {"pie"}}); err == nil {
		t.Fatal("overlapping classification accepted pie")
	}
	if len(outcomeMetrics(data)) == 0 || outcomeMetrics(data)[0].Value != 2 {
		t.Fatal("metrics summed tags instead of registrations")
	}
	columns, exported := tableExportRows(data)
	if len(exported) != 2 || !strings.Contains(textValue(exported[0][6]), "; ") || len(columns) <= len(data.Columns) {
		t.Fatal("export lost unique rows, overlap labels or provenance")
	}
}

func TestRequestOutcomeUnknownDatesConflictsAndNonOutcomeRegression(t *testing.T) {
	for _, reason := range []string{"", "NULL", "none", "-", "n/a", "0"} {
		if tags := outcomeReasonTags(reason); len(tags) != 1 || tags[0] != outcomeReasonUnknown {
			t.Fatalf("placeholder became a cause: %q", reason)
		}
	}
	for _, reason := range []string{"Sistem mengalami kerusakan", "Bukan karena standar rusak", "Kuota tidak penuh"} {
		if got := outcomeReasonTags(reason); len(got) != 1 || got[0] != "Belum jelas" {
			t.Fatalf("ambiguous/negated cause was asserted: %q %v", reason, got)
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
