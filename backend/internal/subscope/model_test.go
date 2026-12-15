package subscope

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestSelectionRejectsForeignAndMismatchedMeasurement(t *testing.T) {
	options := []Option{{LaboratoryID: "lab-a", Code: "volume-densitas", Name: "Volume & Densitas", Measurements: []Measurement{{Code: "volume", Name: "Volume"}, {Code: "densitas", Name: "Densitas"}}}}
	for _, selection := range []Selection{{Subscope: "foreign"}, {Measurement: "volume"}, {Subscope: "volume-densitas", Measurement: "tekanan"}} {
		if ValidateSelection(options, selection) == nil {
			t.Fatalf("selection should not fall back to all: %+v", selection)
		}
	}
	if err := ValidateSelection(options, Selection{Subscope: "volume-densitas", Measurement: "volume"}); err != nil {
		t.Fatal(err)
	}
}

func TestFilterIDsKeepsSharedIdentityUniqueAndExplicitUnknown(t *testing.T) {
	r := &Resolver{Selection: Selection{Subscope: "massa"}, allowed: map[string]map[string]bool{"ASSET": {"a": true}}}
	if !r.Match("ASSET", "a") || r.Match("ASSET", "b") {
		t.Fatal("filter accepted unmapped source identity")
	}
	if !(&Resolver{Selection: Selection{}}).Match("ASSET", "b") {
		t.Fatal("empty selection must preserve all source identities")
	}
}

func TestFilterIDsKeepsUnrestrictedAndEmptySelectionsDistinct(t *testing.T) {
	r := &Resolver{allowed: map[string]map[string]bool{"ASSET": {"a": true}}}
	if r.FilterIDs("ASSET") != nil {
		t.Fatal("no selection should have no SQL restriction")
	}
	r.Selection.Subscope = "massa"
	if ids := r.FilterIDs("ASSET"); len(ids) != 1 || ids[0] != "a" {
		t.Fatal("asset selection lost")
	}
	if ids := r.FilterIDs("DOCUMENT"); ids == nil || len(ids) != 0 {
		t.Fatal("empty document selection must restrict all rows")
	}
}

func TestAggregateWorkbookContainsOnlyProjectionAndDefinitions(t *testing.T) {
	s := Empty()
	s.Rows = []Row{{LaboratoryID: "lab-a", LaboratoryName: "Laboratorium Massa", Code: "massa", Name: "Massa", Capabilities: Capabilities{Scopes: 2, ScopeDrafts: 2}, Support: Support{Assets: 1}}}
	s.Notes = []string{"Draf bukan pengesahan kemampuan."}
	s.Periods.ObservedAt = "2026-10-26T05:00:00Z"
	data, err := Workbook(s)
	if err != nil {
		t.Fatal(err)
	}
	w, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, name := range []string{"Ringkasan Sublingkup", "Cakupan Data", "Definisi"} {
		if i, err := w.GetSheetIndex(name); err != nil || i < 0 {
			t.Fatal("missing aggregate sheet", name, err)
		}
	}
	rows, _ := w.GetRows("Ringkasan Sublingkup")
	if len(rows) < 4 {
		t.Fatal("workbook dropped projection")
	}
	definitions, _ := w.GetRows("Definisi")
	seenObserved, seenUnknown := false, false
	for _, row := range definitions {
		if len(row) < 2 {
			continue
		}
		if row[0] == "Waktu pengambilan rekap" {
			seenObserved = row[1] == s.Periods.ObservedAt
		}
		if row[0] == "Cutoff sumber" {
			seenUnknown = row[1] != ""
		}
	}
	if !seenObserved || !seenUnknown {
		t.Fatal("cutoff and observation time were conflated", definitions)
	}
}

func TestAggregateWorkbookSerializesUsedRanges(t *testing.T) {
	populated := Empty()
	populated.Rows = []Row{{LaboratoryName: "Laboratorium Massa", Code: "massa", Name: "Massa"}, {LaboratoryName: "Laboratorium Massa", Code: "tekanan", Name: "Tekanan"}}
	populated.Coverage = []Coverage{{Kind: "ASSET", Total: 2, Mapped: 1, Unmapped: 1}, {Kind: "DOCUMENT", Total: 1, Mapped: 1}}
	populated.Notes = []string{"Kondisi kosong tetap tidak diketahui.", "Tagihan bersama tidak dibagi tanpa bukti."}
	for _, tt := range []struct {
		name       string
		summary    Summary
		dimensions map[string]string
		rows       map[string]int
	}{
		{
			name:       "populated",
			summary:    populated,
			dimensions: map[string]string{"Ringkasan Sublingkup": "A1:AB5", "Cakupan Data": "A1:G5", "Definisi": "A1:B17"},
			rows:       map[string]int{"Ringkasan Sublingkup": 5, "Cakupan Data": 5, "Definisi": 17},
		},
		{
			name:       "empty",
			summary:    Empty(),
			dimensions: map[string]string{"Ringkasan Sublingkup": "A1:AB3", "Cakupan Data": "A1:G3", "Definisi": "A1:B15"},
			rows:       map[string]int{"Ringkasan Sublingkup": 3, "Cakupan Data": 3, "Definisi": 15},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, mode := range []string{"standalone", "append"} {
				t.Run(mode, func(t *testing.T) {
					var data []byte
					var err error
					if mode == "append" {
						base := excelize.NewFile()
						defer base.Close()
						if err = base.SetCellValue("Sheet1", "C7", "Existing report"); err != nil {
							t.Fatal(err)
						}
						buf, writeErr := base.WriteToBuffer()
						if writeErr != nil {
							t.Fatal(writeErr)
						}
						data, err = AppendWorkbook(buf.Bytes(), tt.summary)
					} else {
						data, err = Workbook(tt.summary)
					}
					if err != nil {
						t.Fatal(err)
					}
					w, err := excelize.OpenReader(bytes.NewReader(data))
					if err != nil {
						t.Fatal(err)
					}
					defer w.Close()
					for sheet, want := range tt.dimensions {
						got, err := w.GetSheetDimension(sheet)
						if err != nil || got != want {
							t.Errorf("%s serialized dimension = %q, want %q: %v", sheet, got, want, err)
						}
						rows, err := w.GetRows(sheet)
						if err != nil || len(rows) != tt.rows[sheet] {
							t.Errorf("%s retained %d rows, want %d: %v", sheet, len(rows), tt.rows[sheet], err)
						}
					}
					if mode == "append" {
						value, err := w.GetCellValue("Sheet1", "C7")
						if err != nil || value != "Existing report" {
							t.Fatalf("existing report was changed: %q, %v", value, err)
						}
					}
				})
			}
		})
	}
}
