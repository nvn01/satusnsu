package sistu

import (
	"net/http/httptest"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestSistuExportDeclaresAllRowsAndColumns(t *testing.T) {
	w := httptest.NewRecorder()
	headers := []string{"Kode", "Nama"}
	rows := [][]string{{"0001", ""}, {"0002", "=1+1"}}
	if err := exportBook(w, "Judul", "data.xlsx", headers, rows,
		exportSheet{"Riwayat", []string{"Kode"}, [][]string{{"0002"}}},
		exportSheet{"Kosong", headers, nil}); err != nil {
		t.Fatal(err)
	}
	saved, err := excelize.OpenReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	for sheet, want := range map[string]string{"Data": "A1:B3", "Keterangan": "A1:A4", "Riwayat": "A1:A2", "Kosong": "A1:B1"} {
		if got, err := saved.GetSheetDimension(sheet); err != nil || got != want {
			t.Errorf("%s bounds: %q, %v, want %s", sheet, got, err, want)
		}
	}
	for cell, want := range map[string]string{"A2": "0001", "B2": "", "B3": "=1+1"} {
		if got, err := saved.GetCellValue("Data", cell); err != nil || got != want {
			t.Errorf("%s value: %q, %v", cell, got, err)
		}
	}
	if f, err := saved.GetCellFormula("Data", "B3"); err != nil || f != "" {
		t.Fatal("source text became a formula", f, err)
	}
}
