package portal

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestReportFormulaDatabaseAggregates(t *testing.T) {
	book := map[string]map[string]*reportCell{"Olahan": {}, "Rekap": {}}
	for i, row := range [][]any{{"A", "E", "S.26-1", 6000000.0}, {"A", "E", "S.26-2", 1000000.0}, {"B", "E", "S.26-3", 5000000.0}, {"C", "IL", "S.26-4", nil}} {
		for j, v := range row {
			setReportCell(book, "Olahan", mrbColName(j+1)+string(rune('2'+i)), v, "")
		}
	}
	formulas := map[string]struct {
		formula string
		want    float64
	}{
		"A1": {`COUNTIFS(Olahan!$B$2:$B$5,"E",Olahan!$C$2:$C$5,"S.26*")`, 3},
		"A2": {`SUMIFS(Olahan!$D$2:$D$5,Olahan!$B$2:$B$5,"E")`, 12000000},
		"A3": {`ROWS(_xlfn.UNIQUE(_xlfn._xlws.FILTER(Olahan!$A$2:$A$5,Olahan!$B$2:$B$5="E","")))`, 2},
		"A4": {`_xlfn.LET(_xlpm.u,SUMIFS(Olahan!$D$2:$D$5,Olahan!$B$2:$B$5,"E",Olahan!$A$2:$A$5,_xlfn.UNIQUE(Olahan!$A$2:$A$5)),SUMPRODUCT(--(_xlpm.u>5000000)))`, 1},
		"A5": {`SUM(COUNTIFS(Olahan!$B$2:$B$5,{"E";"IL"}))`, 4},
		"A6": {`IFERROR(ROWS(UNIQUE(FILTER(Olahan!A2:A5,Olahan!B2:B5="missing"))),0)`, 0},
		"A7": {`IF(A1=0,0,A2/A1)`, 4000000},
		"A8": {`COUNTIFS(Olahan!$D$2:$D$5,">4000000 ",Olahan!$D$2:$D$5,"<=5000000")`, 1},
	}
	for c, x := range formulas {
		setReportCell(book, "Rekap", c, nil, x.formula)
	}
	e := newReportEvaluator(book)
	for c, x := range formulas {
		v, err := e.cell("Rekap", c)
		if err != nil || v.num() != x.want {
			t.Errorf("%s: %v %v, want %v", c, v, err, x.want)
		}
	}
	setReportCell(book, "Rekap", "B1", nil, `WEBSERVICE("https://example.com")`)
	if _, err := e.cell("Rekap", "B1"); err == nil {
		t.Fatal("external function accepted")
	}
}
func TestReportFormatIsScrubbed(t *testing.T) {
	for _, kind := range []string{"mrb", "certificates"} {
		format, book, b, err := loadReportFormat(kind)
		if err != nil {
			t.Fatal(err)
		}
		want := 32
		if kind == "certificates" {
			want = 8
		}
		if len(format.Sheets) != want {
			t.Fatalf("%s sheets=%d", kind, len(format.Sheets))
		}
		z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatal(err)
		}
		stylesPart, err := z.Open("xl/styles.xml")
		if err != nil {
			t.Fatal(err)
		}
		var styles struct {
			Cells struct {
				XFs []struct{} `xml:"xf"`
			} `xml:"cellXfs"`
		}
		err = xml.NewDecoder(stylesPart).Decode(&styles)
		stylesPart.Close()
		if err != nil || len(styles.Cells.XFs) == 0 {
			t.Fatalf("%s style table: %v", kind, err)
		}
		for sheet, cells := range book {
			for cell, value := range cells {
				if value.Style < 0 || value.Style >= len(styles.Cells.XFs) {
					t.Fatalf("%s %s!%s references absent style %d", kind, sheet, cell, value.Style)
				}
			}
		}
		for _, f := range z.File {
			if strings.Contains(f.Name, "pivotCache") || strings.Contains(f.Name, "/media/") || strings.Contains(f.Name, "externalLink") {
				t.Fatalf("private/stale part %s", f.Name)
			}
			r, _ := f.Open()
			data, _ := io.ReadAll(r)
			r.Close()
			if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") && bytes.Contains(data, []byte("<v>")) {
				t.Fatalf("record left in template %s", f.Name)
			}
		}
		if kind == "certificates" {
			for c, v := range book["Olahan"] {
				if !strings.HasSuffix(c, "1") && (v.Value != nil || v.Formula != "") {
					t.Fatalf("source detail leaked: %s", c)
				}
			}
		}
	}
}

// Optional read-only database evidence stays outside this production repo.
// The ordinary unit suite uses synthetic data; this check validates the entire
// template family against a captured production database and writes previews.
func TestReportDatabaseQA(t *testing.T) {
	root := os.Getenv("SATUSNSU_REPORT_QA")
	if root == "" {
		t.Skip("read-only database capture not requested")
	}
	raw, err := os.ReadFile(filepath.Join(root, "database-sources.json"))
	if err != nil {
		t.Fatal(err)
	}
	var input struct {
		Facts []reportCertificate `json:"facts"`
		MRB   []struct {
			Sheet string         `json:"sheet"`
			Row   int            `json:"row"`
			Cells map[string]any `json:"cells"`
		} `json:"mrb"`
	}
	if err = json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	source := mrbBook{}
	for _, r := range input.MRB {
		if source[r.Sheet] == nil {
			source[r.Sheet] = map[int]mrbSourceRow{}
		}
		source[r.Sheet][r.Row] = mrbSourceRow{Sheet: r.Sheet, Row: r.Row, Cells: r.Cells}
	}
	data := buildMrbPerformance(source, len(input.MRB))
	for _, kind := range []string{"mrb", "certificates"} {
		w, err := formattedReport(kind, source, data, input.Facts)
		if err != nil {
			t.Fatal(kind, err)
		}
		buffer, err := w.WriteToBuffer()
		w.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(root, "database-"+kind+".xlsx"), buffer.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		check, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		if kind == "certificates" {
			rows, err := check.GetRows("Olahan")
			if err != nil || len(rows) != len(input.Facts)+1 {
				t.Fatalf("Olahan=%d want=%d: %v", len(rows), len(input.Facts)+1, err)
			}
			v, err := check.GetCellValue("Rekap1", "O5", excelize.Options{RawCellValue: true})
			t.Log("2026 external certificates", v, err)
		} else {
			v, err := check.GetCellValue("SDM", "G13", excelize.Options{RawCellValue: true})
			if err != nil || v != "40" {
				t.Fatal("education total", v, err)
			}
		}
		check.Close()
		t.Log(kind, "bytes", len(buffer.Bytes()))
	}
}
