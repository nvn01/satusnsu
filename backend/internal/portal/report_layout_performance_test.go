package portal

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestMRBIKUGroupsBothYearsWithoutRepeatingSourceOrdinals(t *testing.T) {
	w := excelize.NewFile()
	defer w.Close()
	for _, sheet := range []string{"Renstra & IKU", "Dukungan SNI"} {
		if _, err := w.NewSheet(sheet); err != nil {
			t.Fatal(err)
		}
	}
	source := map[string]map[string]*reportCell{mrbIKUSheet: {}}
	for n := 1; n <= 6; n++ {
		row := n + 58
		for col, value := range map[string]any{"B": fmt.Sprintf("%d. Sasaran %d", n, n), "C": fmt.Sprintf("%d. Indikator kinerja %d", n, n), "D": "Target 2025", "E": "Realisasi 2025", "F": float64(0), "G": "Target 2026"} {
			cell := fmt.Sprintf("%s%d", col, row)
			source[mrbIKUSheet][cell] = &reportCell{Cell: cell, Value: value}
		}
	}
	source[mrbIKUSheet]["B63"].Value = "2. Sasaran kedua"
	b := &mrbReport{w: w, read: newReportEvaluator(source), values: map[string]map[string]*reportCell{}, next: map[string]int{}, widths: map[string][]float64{}, styles: map[string]int{}}
	b.makeStyles()
	b.planning()
	if b.err != nil {
		t.Fatal(b.err)
	}
	merges, err := w.GetMergeCells("Renstra & IKU")
	if err != nil {
		t.Fatal(err)
	}
	merged := map[string]bool{}
	for _, merge := range merges {
		merged[merge.GetStartAxis()+":"+merge.GetEndAxis()] = true
	}
	for n := 1; n <= 6; n++ {
		row := 13 + (n-1)*2
		for _, col := range []string{"B", "C"} {
			rangeName := fmt.Sprintf("%s%d:%s%d", col, row, col, row+1)
			if !merged[rangeName] || b.values["Renstra & IKU"][fmt.Sprintf("%s%d", col, row+1)].Value != nil {
				t.Fatalf("repeated identity instead of a merged IKU: %s", rangeName)
			}
		}
		for cell, want := range map[string]string{fmt.Sprintf("C%d", row): fmt.Sprintf("Indikator kinerja %d", n), fmt.Sprintf("D%d", row): "2025", fmt.Sprintf("D%d", row+1): "2026", fmt.Sprintf("E%d", row): "Target 2025", fmt.Sprintf("E%d", row+1): "Target 2026", fmt.Sprintf("F%d", row+1): "", fmt.Sprintf("G%d", row): "0"} {
			got, err := w.GetCellValue("Renstra & IKU", cell, excelize.Options{RawCellValue: true})
			if err != nil || got != want {
				t.Fatalf("%s=%q want=%q err=%v", cell, got, want, err)
			}
		}
		styleID, _ := w.GetCellStyle("Renstra & IKU", fmt.Sprintf("C%d", row))
		style, _ := w.GetStyle(styleID)
		if style.Font.Family != "Calibri" || style.Font.Size != 11 || style.Alignment.Vertical != "center" || !style.Alignment.WrapText || style.Fill.Color[0] != "FCFAF6" {
			t.Fatalf("merged labels lost the existing report theme: %+v", style)
		}
	}
	if source[mrbIKUSheet]["C59"].Value != "1. Indikator kinerja 1" {
		t.Fatal("report formatting changed the original source")
	}
	for _, tc := range []struct {
		value   any
		ordinal int
		want    any
	}{{"1. Indikator", 1, "Indikator"}, {"2) Sasaran", 2, "Sasaran"}, {"1.5 tahun", 1, "1.5 tahun"}, {"20. Sasaran", 2, "20. Sasaran"}, {nil, 1, nil}} {
		if got := mrbReportLabel(tc.value, tc.ordinal); got != tc.want {
			t.Fatalf("label=%v want=%v", got, tc.want)
		}
	}
}

func TestReportCachePassPreservesCompressedSourceAndCachesFormulaAndChart(t *testing.T) {
	var input bytes.Buffer
	writer := zip.NewWriter(&input)
	parts := map[string]string{
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="B1" t="str"><f>1+1</f><v></v></c></row></sheetData></worksheet>`,
		"xl/charts/chart1.xml":     `<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart"><c:numRef><c:f>'Summary'!$B$1:$B$3</c:f></c:numRef></c:chartSpace>`,
		"xl/worksheets/source.xml": strings.Repeat("unchanged source rows and styles\n", 10000),
	}
	for name, content := range parts {
		part, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(part, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := cacheReportArchive(input.Bytes(), map[string]map[string]tableFormulaCache{"xl/worksheets/sheet1.xml": {"B1": {Value: "2", Numeric: true}}}, func(sheet, cell string) (string, error) {
		if sheet != "Summary" {
			t.Fatalf("unexpected chart sheet %q", sheet)
		}
		return map[string]string{"B1": "2", "B2": "0", "B3": ""}[cell], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := zip.NewReader(bytes.NewReader(input.Bytes()), int64(input.Len()))
	after, err := zip.NewReader(bytes.NewReader(output), int64(len(output)))
	if err != nil || len(before.File) != len(after.File) {
		t.Fatalf("archive structure changed: %v", err)
	}
	for i, entry := range after.File {
		reader, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		switch entry.Name {
		case "xl/worksheets/source.xml":
			left, _ := before.File[i].OpenRaw()
			right, _ := entry.OpenRaw()
			leftBytes, _ := io.ReadAll(left)
			rightBytes, _ := io.ReadAll(right)
			if !bytes.Equal(leftBytes, rightBytes) || string(content) != parts[entry.Name] {
				t.Fatal("source archive was recompressed or changed")
			}
		case "xl/worksheets/sheet1.xml":
			if !bytes.Contains(content, []byte(`<f>1+1</f><v>2</v>`)) || !bytes.Contains(content, []byte(`t="n"`)) {
				t.Fatalf("formula lost its typed cached value: %s", content)
			}
		case "xl/charts/chart1.xml":
			if !bytes.Contains(content, []byte(`<c:ptCount val="3"/>`)) || !bytes.Contains(content, []byte(`<c:pt idx="1"><c:v>0</c:v></c:pt>`)) || bytes.Contains(content, []byte(`<c:pt idx="2">`)) {
				t.Fatalf("zero or missing chart point changed: %s", content)
			}
		}
	}
}
