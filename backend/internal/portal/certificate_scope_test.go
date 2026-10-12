package portal

import (
	"encoding/json"
	"testing"
)

func TestResolvedCertificateScopePreservesSourceAndReportIsolation(t *testing.T) {
	items := []reportCertificate{
		{Fact: map[string]any{"nomor_sertifikat": "SYNTHETIC-MRB", "kode_direktorat": "SNSU_MRB", "tanggal_pengesahan": "2026-07-01"}},
		{Fact: map[string]any{"nomor_sertifikat": "SYNTHETIC-LINKED", "kode_direktorat": nil, "tanggal_pengesahan": "2026-08-01"}, Directorate: "SNSU_MRB"},
		{Fact: map[string]any{"nomor_sertifikat": "SYNTHETIC-TK", "kode_direktorat": nil, "tanggal_pengesahan": "2026-08-01"}, Directorate: "SNSU_TK"},
		{Fact: map[string]any{"nomor_sertifikat": "SYNTHETIC-UNRESOLVED", "kode_direktorat": nil, "tanggal_pengesahan": "2026-08-01"}},
		{Fact: map[string]any{"nomor_sertifikat": "SYNTHETIC-EXPLICIT", "kode_direktorat": "SNSU_TK", "tanggal_pengesahan": "2026-08-01"}, Directorate: "SNSU_MRB"},
	}
	before, _ := json.Marshal(items)
	workbook, err := standardMRBReport(mrbBook{}, mrbPerformanceData{}, items)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	rows, err := workbook.GetRows("Sumber Sertifikat")
	if err != nil || len(rows) != 7 {
		t.Fatalf("MRB report included the wrong certificate cohort: %d rows, %v", len(rows), err)
	}
	numberColumn, directorateColumn := -1, -1
	for i, column := range rows[4] {
		if column == "DB · nomor_sertifikat" {
			numberColumn = i
		}
		if column == "DB · kode_direktorat" {
			directorateColumn = i
		}
	}
	if numberColumn < 0 || directorateColumn < 0 || rows[5][numberColumn] != "SYNTHETIC-MRB" || rows[6][numberColumn] != "SYNTHETIC-LINKED" || rows[6][directorateColumn] != "" {
		t.Fatalf("resolved scope overwrote source or dropped linked certificate: %v", rows)
	}
	after, _ := json.Marshal(items)
	if string(before) != string(after) {
		t.Fatal("report scope mutated the original facts")
	}
	if reportCertificateDirectorate(items[4]) != "SNSU_TK" {
		t.Fatal("inferred scope replaced explicit published classification")
	}
	data := aggregateExecutive(items, nil, 2026, "SNSU_MRB", "")
	if data.Certificates != 2 {
		t.Fatalf("executive summary disagrees with the MRB certificate cohort: %+v", data)
	}
}
