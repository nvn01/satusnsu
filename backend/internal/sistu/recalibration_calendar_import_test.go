package sistu

import (
	"os"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestCalendarWorkbookKeepsMergedSlotsAndSourceValues(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	sheet := recalibrationCalendarSheet
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(book.SetSheetName("Sheet1", sheet))
	for cell, value := range map[string]any{
		"A3": "Laboratorium", "B3": "Alat / Standar", "E3": "No. Seri", "H3": 2026, "I3": 2027,
		"A5": "Massa", "B5": "Standar beban", "C5": "1 kN", "E5": "001", "F5": 5, "H5": 0,
		"B6": "Standar beban", "C6": "2 kN", "E6": "002", "B7": "Pembanding", "I7": "Rp8.500.000", "B8": "Tanpa slot",
		"A9": "Panjang", "B9": "Interferometer", "H9": 123,
		"A10": "Estimasi Biaya per Tahun*", "K12": "Realisasi", "K13": "Rencana", "K14": "Proses",
	} {
		check(book.SetCellValue(sheet, cell, value))
	}
	check(book.MergeCell(sheet, "A5", "A8"))
	check(book.MergeCell(sheet, "H5", "H6"))
	check(book.SetCellFormula(sheet, "H7", "2*3"))
	for color, cells := range map[string][]string{
		"00FF00": {"J12", "H5"},
		"FF0000": {"J13", "I5", "H7", "H9"},
		"FFFF00": {"J14", "I7"},
	} {
		style, err := book.NewStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}})
		check(err)
		for _, cell := range cells {
			check(book.SetCellStyle(sheet, cell, cell, style))
		}
	}
	raw, err := book.WriteToBuffer()
	check(err)
	read, err := openMaintenanceWorkbook(raw.Bytes())
	check(err)
	defer read.Close()
	items, excluded, err := parseRecalibrationCalendar(read, "rekal.xlsx", strings.Repeat("a", 64),
		[]Lab{{ID: "mass", Code: "SNSU-MASSA", Directorate: "SNSU_MRB", CanEdit: true}})
	check(err)
	if len(items) != 4 || excluded != 1 {
		t.Fatalf("items=%d excluded=%d", len(items), excluded)
	}
	slots := map[string]maintenanceData{}
	for _, item := range items {
		if item.Status != "NEW" || item.Data.At != "" || item.Data.DueAt != "" || item.Data.CostKind != "ESTIMATE" {
			t.Fatal(item)
		}
		slots[item.Data.Recalibration.Source.Cell] = item.Data
	}
	group := slots["H5"]
	if group.CostRupiah == nil || *group.CostRupiah != 0 || group.State != "REPORTED" ||
		len(group.Recalibration.Members) != 2 || group.Recalibration.Members[1].Serial != "002" || group.Recalibration.Source.Range != "H5:H6" {
		t.Fatal("merged reported slot lost its group or zero amount", group)
	}
	if blank := slots["I5"]; blank.CostRupiah != nil || blank.State != "PLANNED" || blank.DueYear != 2027 {
		t.Fatal("red blank is a plan with an unknown amount", blank)
	}
	if formula := slots["H7"].Recalibration.Source.Formula; formula != "2*3" {
		t.Fatal("source formula missing", formula)
	}
	if progress := slots["I7"]; progress.CostRupiah == nil || *progress.CostRupiah != 8500000 || progress.State != "IN_PROGRESS" {
		t.Fatal("text amount or source stage lost", progress)
	}
}

func TestMRBRecalibrationSourceSnapshot(t *testing.T) {
	path := os.Getenv("MRB_RECALIBRATION_SOURCE_XLSX")
	if path == "" {
		t.Skip("optional source workbook on an authorized isolated runner")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	book, err := openMaintenanceWorkbook(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	labs := []Lab{}
	for _, code := range []string{"SNSU-MASSA", "SNSU-PANJANG", "SNSU-RADIASI-PENGION", "SNSU-AKUSTIK-VIBRASI"} {
		labs = append(labs, Lab{ID: code, Code: code, Directorate: "SNSU_MRB", CanEdit: true})
	}
	items, excluded, err := parseRecalibrationCalendar(book, "rekal.xlsx", strings.Repeat("a", 64), labs)
	if err != nil || len(items) != 70 || excluded != 0 {
		t.Fatalf("items=%d excluded=%d err=%v", len(items), excluded, err)
	}
	groups, empty, zero, formulas := 0, 0, 0, 0
	for _, item := range items {
		data, source := item.Data, item.Data.Recalibration.Source
		if item.Status != "NEW" || data.DueYear < 2023 || data.DueYear > 2030 || data.DueAt != "" || data.At != "" {
			t.Fatalf("invalid candidate or fabricated date at %s", source.Cell)
		}
		if len(data.Recalibration.Members) > 1 {
			groups++
		}
		if source.Value == "" && source.Formula == "" && data.State == "PLANNED" {
			empty++
		}
		if data.CostRupiah != nil && *data.CostRupiah == 0 {
			zero++
		}
		if source.Formula != "" {
			formulas++
		}
	}
	if groups != 5 || empty != 4 || zero != 10 || formulas != 5 {
		t.Fatalf("groups=%d blank plans=%d zero=%d formulas=%d", groups, empty, zero, formulas)
	}
}
