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
