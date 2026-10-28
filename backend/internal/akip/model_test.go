package akip

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func ptr(v float64) *float64 { return &v }

func TestIndicatorVerifiedValueAndSourceCacheAreDifferent(t *testing.T) {
	d := Data{Title: "Ketepatan waktu", Code: "IKU-3", Unit: "%", Target: ptr(95), ReportedValue: ptr(74.445), SourceReference: "PK!F5"}
	if err := d.validate("INDICATOR", false); err != nil {
		t.Fatal(err)
	}
	if err := d.validate("INDICATOR", true); err == nil {
		t.Fatal("cached source without verified definition/value was publishable")
	}
	d.DefinitionConfirmed = true
	d.Value = ptr(99.232)
	d.SourceCutoff = "2026-09-30"
	d.Definition = "Tepat waktu / layanan selesai"
	d.Basis = "AUTHORIZATION_VS_APPROVED_TARGET"
	if err := d.validate("INDICATOR", true); err != nil {
		t.Fatal(err)
	}
	if *d.ReportedValue != 74.445 {
		t.Fatal("verification overwrote source report")
	}
}

func TestCategoricalLevelDoesNotBecomePercentage(t *testing.T) {
	d := Data{Title: "Maturitas SPIP", Code: "IKU-4", Unit: "Level", TargetText: "Level 4", TextValue: "Level 3", Definition: "Level menurut penilaian resmi", DefinitionConfirmed: true, SourceReference: "Laporan SPIP", SourceCutoff: "2026-09-30"}
	if err := d.validate("INDICATOR", true); err != nil {
		t.Fatal(err)
	}
	if achievement(d) != nil {
		t.Fatal("categorical level gained numeric achievement")
	}
	d.Value = ptr(3)
	if err := d.validate("INDICATOR", false); err == nil {
		t.Fatal("numeric and categorical values accepted together")
	}
	d.Value = nil
	d.Target = ptr(95)
	d.TargetText = ""
	if err := d.validate("INDICATOR", true); err == nil {
		t.Fatal("numeric indicator accepted a categorical realization")
	}
}

func TestMissingTargetAndZeroAreDistinct(t *testing.T) {
	d := Data{Value: ptr(0)}
	if achievement(d) != nil {
		t.Fatal("missing denominator became zero achievement")
	}
	d.Target = ptr(5)
	if got := achievement(d); got == nil || *got != 0 {
		t.Fatal("explicit zero was lost")
	}
	d.Target = ptr(0)
	if achievement(d) != nil {
		t.Fatal("division by zero was allowed")
	}
}

func TestScopeAndPeriodValidation(t *testing.T) {
	for _, s := range []string{"MRB", "TK", "SNSU"} {
		if !validScope(s) {
			t.Fatal(s)
		}
	}
	if validScope("UNKNOWN") {
		t.Fatal("invalid scope")
	}
	if validPeriod(2026, "2026-13") || validPeriod(2026, "2025-09") {
		t.Fatal("invalid month/year accepted")
	}
	if !validPeriod(2026, "") || !validPeriod(2026, "2026-09") {
		t.Fatal("valid period rejected")
	}
}

func TestSourceKeysIgnoreSpreadsheetRowPosition(t *testing.T) {
	d := Data{Title: "Kegiatan", Code: "EVENT-001", Fields: []Field{{Name: "event", Value: "Kegiatan", Cell: "E5"}}}
	first := businessKey("EVENT", "MRB", 2026, "2026-09", d)
	d.Fields[0].Cell = "E10"
	if first != businessKey("EVENT", "MRB", 2026, "2026-09", d) {
		t.Fatal("moving source row changed identity")
	}
	d.Code = "EVENT-002"
	if first == businessKey("EVENT", "MRB", 2026, "2026-09", d) {
		t.Fatal("distinct source identity conflated")
	}
}

func TestMonthlyRowsNeverBecomeNewSPARTAFacts(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "PK")
	f.NewSheet("IKU 1")
	f.NewSheet("September")
	f.SetCellValue("PK", "B1", "INDIKATOR KINERJA")
	f.SetCellValue("PK", "B3", "Layanan tersedia")
	f.SetCellValue("PK", "C3", 7)
	f.SetCellValue("PK", "D3", 3)
	f.SetCellValue("PK", "G3", "CMC")
	for cell, value := range map[string]any{"F4": "No. Registrasi", "G4": "No. Order", "AJ4": "No. Sertifikat", "F309": 21077, "G309": "I-26-09-143", "P309": "massa", "AI309": "2026-09-29", "AJ309": "S.26-1918"} {
		f.SetCellValue("September", cell, value)
	}
	var b bytes.Buffer
	if err := f.Write(&b); err != nil {
		t.Fatal(err)
	}
	rows, _, err := parseWorkbook(b.Bytes(), 2026, "2026-09", "SNSU")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		if r.Sheet == "September" && r.Row == 309 {
			found = true
			if r.Kind != "SERVICE_RECONCILIATION" || r.Status != "CONFLICT" {
				t.Fatalf("unsafe monthly candidate: %+v", r)
			}
		}
	}
	if !found {
		t.Fatal("last source row beyond old formula range was lost")
	}
}

func TestFormulaOnlyFutureMonthDoesNotCreateZeroService(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "PK")
	f.NewSheet("IKU 1")
	f.NewSheet("Oktober")
	f.SetCellValue("PK", "B1", "INDIKATOR KINERJA")
	f.SetCellFormula("Oktober", "AX5", `IF(AW5<=AV5,"Tepat Waktu","Terlambat")`)
	var b bytes.Buffer
	f.Write(&b)
	rows, _, err := parseWorkbook(b.Bytes(), 2026, "2026-10", "SNSU")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Sheet == "Oktober" {
			t.Fatal("formula-only future month created a source service")
		}
	}
}

func TestZipBombAndUnknownTemplateRejected(t *testing.T) {
	if _, _, err := parseWorkbook([]byte("not a workbook"), 2026, "", "SNSU"); err == nil {
		t.Fatal("invalid archive accepted")
	}
	f := excelize.NewFile()
	defer f.Close()
	f.SetCellValue("Sheet1", "A1", "random")
	var b bytes.Buffer
	f.Write(&b)
	if _, _, err := parseWorkbook(b.Bytes(), 2026, "", "SNSU"); err == nil {
		t.Fatal("unknown template accepted")
	}
}

func TestPercentageNumberFormatIsNotLost(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetCellValue("Sheet1", "A1", 0.95)
	style, e := f.NewStyle(&excelize.Style{NumFmt: 10})
	if e != nil {
		t.Fatal(e)
	}
	f.SetCellStyle("Sheet1", "A1", "A1", style)
	if n := numberCell(f, "Sheet1", "A1", "%"); n == nil || *n != 95 {
		t.Fatal("formatted 95 percent was read as 0.95 percent", n)
	}
	if n := numberCell(f, "Sheet1", "A1", "ratio"); n == nil || *n != 0.95 {
		t.Fatal("non-percent metric was rescaled", n)
	}
	if percentageFormat(`0.00"%"`) || percentageFormat(`0.00\%`) || !percentageFormat(`0.00%`) {
		t.Fatal("literal percent sign mistaken for percentage scaling")
	}
}

func TestPermissionComesFromExplicitAKIPGrant(t *testing.T) {
	a := accessForRoles([]string{"administrator", "admin_data_technical", "cooperation_snsu"})
	if a.CanRead || a.CanEdit || a.CanReview {
		t.Fatal("unrelated historical roles gained AKIP privileges")
	}
	a = accessForRoles([]string{"akip_operator", "akip_reviewer"})
	if !a.CanEdit || !a.CanReview || !a.CanPublish || a.AggregateOnly {
		t.Fatal("multiple explicit grants were not combined")
	}
	a = accessForRoles([]string{"snsu_mrb_director"})
	if !a.CanRead || !a.AggregateOnly || len(a.Scopes) != 1 || a.Scopes[0] != "MRB" {
		t.Fatal("MRB director scope escaped")
	}
}

func TestReimportUnchangedSourceDoesNotEraseReviewerChanges(t *testing.T) {
	source := Data{Title: "Indicator", Code: "IKU-1", Unit: "CMC", Target: ptr(3), ReportedValue: ptr(1), Fields: []Field{{Name: "source", Value: "1", Cell: "F3"}}}
	verified := source
	verified.Target = ptr(4)
	verified.Value = ptr(2)
	verified.DefinitionConfirmed = true
	verified.Definition = "Confirmed by owner"
	verified.Notes = "Review context"
	candidate := ImportRow{Status: "NEW", After: &source}
	got := compareCandidate(candidate, Record{ID: "record", Revision: 2, Data: verified, SourceBaseline: &source})
	if got.Status != "SAME" || got.Before == nil || got.Before.Target == nil || *got.Before.Target != 4 {
		t.Fatal("unchanged source overwrote or invalidated the reviewed version", got)
	}
}

func TestPublishedRODoesNotSumPercentagesOrMixedStages(t *testing.T) {
	records := []Record{{Kind: "RO_FINANCE", Scope: "MRB", Period: "2026-09", Data: Data{ROCode: "RO1", Unit: "%", Planned: ptr(5), Realized: ptr(4)}}, {Kind: "RO_FINANCE", Scope: "MRB", Period: "2026-09", Data: Data{ROCode: "RO1", Unit: "IDR", Status: "SPP", Realized: ptr(100)}}, {Kind: "RO_FINANCE", Scope: "MRB", Period: "2026-09", Data: Data{ROCode: "RO1", Unit: "IDR", Status: "SP2D", Realized: ptr(80)}}}
	rows := publishedRO(records)
	if len(rows) != 3 {
		t.Fatal("financial stages were mixed")
	}
	if rows[0]["realized"] != nil || rows[1]["realized"] != float64(100) || rows[2]["realized"] != float64(80) {
		t.Fatal(rows)
	}
}
