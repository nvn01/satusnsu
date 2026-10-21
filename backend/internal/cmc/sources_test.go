package cmc

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	"testing"
)

func TestSourceScopeCannotPromoteACodeOrDirectorate(t *testing.T) {
	labs := []Lab{{ID: "mass", Code: "SNSU-MASSA", Directorate: "SNSU_MRB"}, {ID: "length", Code: "SNSU-PANJANG", Directorate: "SNSU_MRB"}, {ID: "electrical", Code: "SNSU-KELISTRIKAN", Directorate: "SNSU_TK"}}
	if sourceLab(labs, filters{directorate: "mrb"}, "SNSU-KELISTRIKAN") != nil || sourceLab(labs, filters{lab: "mass"}, "SNSU-PANJANG") != nil || sourceLab(labs, filters{}, "invented") != nil {
		t.Fatal("source code bypasses scope")
	}
	if sourceLab(labs, filters{lab: "mass", directorate: "mrb"}, "SNSU-MASSA") == nil {
		t.Fatal("authorized source lost")
	}
}
func TestWorkbookRetainsZeroBlanksAndRealUsedRanges(t *testing.T) {
	zero := 0.0
	data := result{Laboratories: []Lab{{ID: "lab", Name: "Radiasi"}}, Stock: []Stock{{LaboratoryID: "lab", Year: 2025, Value: &zero, SourceCell: "J9"}, {LaboratoryID: "lab", Year: 2026, Value: nil, SourceCell: "K9"}}}
	book, err := workbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	for sheet, dimension := range map[string]string{"Pengajuan": "A1:P1", "Riwayat": "A1:R1", "Sumber belum lengkap": "A1:F1", "Jumlah CMC": "A1:E3", "ID terbit KCDB": "A1:N1"} {
		actual, e := saved.GetSheetDimension(sheet)
		if e != nil || actual != dimension {
			t.Fatalf("%s dimension %s, want %s", sheet, actual, dimension)
		}
	}
	value, _ := saved.GetCellValue("Jumlah CMC", "C2")
	if value != "0" {
		t.Fatal("zero lost")
	}
	value, _ = saved.GetCellValue("Jumlah CMC", "C3")
	if value != "" {
		t.Fatal("unknown became zero")
	}
}
