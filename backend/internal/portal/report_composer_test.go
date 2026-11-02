package portal

import (
	"archive/zip"
	"bytes"
	"context"
	"github.com/xuri/excelize/v2"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestReportComposerSelectionCannotWidenOrIgnoreScope(t *testing.T) {
	for _, tc := range []struct {
		query, scope string
		status       int
	}{
		{"year=2026&sections=certificates,laboratories&field=massa&subscope=gaya-torsi&measurement=torsi", "SNSU_MRB", 200},
		{"year=2026&sections=budget&field=massa", "SNSU_MRB", 400},
		{"year=2026&sections=budget", "SNSU_TK", 403},
		{"year=2026&sections=maintenance&field=suhu", "", 403},
		{"year=2026&sections=pnbp", "SNSU_TK", 200},
		{"year=2026&sections=rejections&field=massa&subscope=gaya-torsi", "SNSU_MRB", 400},
		{"year=2026&sections=certificates&field=suhu", "SNSU_MRB", 403},
		{"year=2026&sections=certificates&subscope=gaya-torsi", "SNSU_MRB", 400},
		{"year=2026&sections=certificates&field=massa&measurement=torsi", "SNSU_MRB", 400},
		{"year=2025,2026&sections=certificates", "", 400},
		{"year=2026&sections=certificates&view=mrb", "", 400},
		{"year=2026&year=2025&sections=certificates", "", 400},
		{"year=2026&sections=certificates,certificates", "", 400},
		{"year=2026&sections=sistu-documents", "", 400},
		{"year=2026&sections=certificates,laboratories,operations,rejections,proficiency,revisions,surveys,locations,pnbp", "", 400},
		{"year=2026&sections=", "", 400},
	} {
		q, _ := url.ParseQuery(tc.query)
		_, status, err := reportComposerChoice(q, tc.scope, true)
		if status != tc.status || (err == nil) != (status == 200) {
			t.Fatalf("%s scope%s:status%d err%v", tc.query, tc.scope, status, err)
		}
	}
	q, _ := url.ParseQuery("year=2026&sections=certificates,laboratories&field=massa&subscope=gaya-torsi&measurement=torsi")
	choice, _, _ := reportComposerChoice(q, "SNSU_MRB", true)
	query, err := reportComposerQuery(choice, choice.Sections[0], choice.Sections[0].Queries[0])
	if err != nil || query.Get("field") != "massa" || query.Get("subscope") != "gaya-torsi" || query.Get("measurement") != "torsi" || query.Get("year") != "2026" || query.Get("directorate") != "mrb" {
		t.Fatal("selected context lost", query, err)
	}
}

func TestReportComposerRejectsOperationalProfilesWithoutDatabaseReads(t *testing.T) {
	api := &spartaAPI{application: "main-portal"}
	for _, profile := range []string{"lab", "service", "cooperation", "akip", "admin"} {
		r := httptest.NewRequest("GET", "/api/reports/composer?year=2026", nil)
		r = r.WithContext(context.WithValue(r.Context(), portalUserKey{}, signedInUser{Profile: profile}))
		_, status, err := api.reportComposerAccess(r)
		if status != 403 || err == nil {
			t.Fatalf("%s unexpectedly allowed: %d %v", profile, status, err)
		}
	}
	_, status, err := api.reportComposerAccess(httptest.NewRequest("GET", "/api/reports/composer", nil))
	if status != 401 || err == nil {
		t.Fatal("anonymous report catalogue allowed", status, err)
	}
}

func TestReportComposerWorkbookRetainsSourceRowsMissingAndNumericZero(t *testing.T) {
	zero, amount := 0.0, 25.0
	known, total := 1, 3
	data := &tableData{Title: "PNBP", SourceLabel: "Sel laporan tersimpan", GrainNote: "Jumlah parsial; bukan tahun lengkap", DateLabel: "Bulan laporan", Columns: []tableColumn{{Label: "Nilai", Type: "currency"}, {Label: "Catatan", Type: "text"}}, Records: []tableRow{{ID: "one", Cells: []any{0, "=HYPERLINK(\"https://example.invalid\",\"sumber\")"}, SourceTable: "baris_impor", SourceID: "source-1"}, {ID: "two", Cells: []any{nil, "Rp -"}, SourceTable: "baris_impor", SourceID: "source-2"}}, Chart: tableChart{Title: "PNBP per triwulan", Group: "Triwulan", GroupLabel: "Triwulan", ValueLabel: "Rupiah", Type: "column", Currency: true, Points: []tablePoint{{Label: "TW 1", Value: 0}, {Label: "TW 2", Value: 25}, {Label: "TW 3", Missing: true}, {Label: "TW 4", Missing: true}}}, QuarterCoverage: []quarterCoverage{{Label: "TW 1", Year: "2026", Status: "partial", Value: &zero, ReportedCells: &known, TotalCells: &total}, {Label: "TW 2", Year: "2026", Status: "partial", Value: &amount}, {Label: "TW 3", Year: "2026", Status: "missing"}, {Label: "TW 4", Year: "2026", Status: "missing"}}, Period: &tablePeriod{Label: "2026", Basis: "Laporan parsial", Cutoff: "2026-08-06"}}
	book, err := reportComposerWorkbook(reportComposerSelection{Year: "2026", Scope: "SNSU_MRB"}, []reportComposerPart{{Section: reportComposerSection{Title: "PNBP"}, Data: data}}, time.Date(2026, 11, 2, 1, 2, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	for _, tc := range []struct{ sheet, cell, want string }{{"01 Data", "A2", "0"}, {"01 Data", "A3", ""}, {"01 Data", "D2", "source-1"}, {"01 Diagram", "B2", "0"}, {"01 Diagram", "B4", ""}, {"01 Cakupan", "C2", "0"}, {"01 Cakupan", "C4", ""}, {"01 Cakupan", "D4", "Belum tersedia"}, {"Daftar laporan", "H13", "2026-08-06"}} {
		value, err := book.GetCellValue(tc.sheet, tc.cell, excelize.Options{RawCellValue: true})
		if err != nil || value != tc.want {
			t.Fatalf("%s!%s=%q want%q err%v", tc.sheet, tc.cell, value, tc.want, err)
		}
	}
	if formula, _ := book.GetCellFormula("01 Data", "B2"); formula != "" {
		t.Fatal("source text became an executable formula")
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		t.Fatal(err)
	}
	native := 0
	for _, file := range archive.File {
		if strings.HasPrefix(file.Name, "xl/charts/chart") && strings.HasSuffix(file.Name, ".xml") {
			native++
		}
	}
	if native != 1 {
		t.Fatal("combined workbook lost its editable native chart", native)
	}
}
