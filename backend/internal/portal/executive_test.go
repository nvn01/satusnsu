package portal

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func executiveFixture() []reportCertificate {
	result := []reportCertificate{}
	for i, row := range []struct {
		dir, field, owner string
		amount            any
	}{{"SNSU_MRB", "massa", "Shared Office", 1000000.0}, {"SNSU_TK", "suhu", "shared office", 2000000.0}, {"", "suhu", "Other Office", nil}} {
		result = append(result, reportCertificate{Fact: map[string]any{"nomor_sertifikat": []string{"S.26-1", "S.26-2", "S.26-3"}[i], "tanggal_pengesahan": "2026-01-05", "bidang_pengukuran": row.field, "kode_direktorat": row.dir, "kode_relasi_pelanggan": "E", "nama_pemilik": row.owner, "harga_tagihan_rupiah": row.amount}, Source: map[string]any{}})
	}
	return result
}
func TestExecutiveDeduplicatesCustomersAndPreservesUnknownCoverage(t *testing.T) {
	requests := []explorationRequest{{Year: 2026, Directorate: "SNSU_MRB", Kind: "kalibrasi", AnalyticalStatus: "diproses"}, {Year: 2025, Directorate: "SNSU_TK", Kind: "kalibrasi"}}
	d := aggregateExecutive(executiveFixture(), requests, 2026, "", "2026-09-23")
	if d.Certificates != 3 || d.Customers != 2 || d.Unmapped != 1 || d.MissingAmount != 1 || d.Amount != 3000000 || d.Requests != 1 || d.Queue != 1 {
		t.Fatalf("incorrect cohort: %+v", d)
	}
	if len(d.Directorates) != 3 || d.Directorates[0].Customers+d.Directorates[1].Customers+d.Directorates[2].Customers == d.Customers {
		t.Fatal("combined customers were summed instead of deduplicated")
	}
	tk := aggregateExecutive(executiveFixture(), requests, 2026, "SNSU_TK", "")
	if tk.Certificates != 1 || tk.Customers != 1 || tk.Unmapped != 0 || tk.Amount != 2000000 || tk.Requests != 0 {
		t.Fatalf("TK cohort leaked: %+v", tk)
	}
}
func TestExecutiveWorkbookRetainsTemplateAndTypedFormulaCaches(t *testing.T) {
	items := executiveFixture()
	requests := []explorationRequest{{ID: "fixture-1", Year: 2026, Directorate: "SNSU_MRB", Field: "massa", Kind: "kalibrasi", AnalyticalStatus: "diproses"}}
	d := aggregateExecutive(items, requests, 2026, "", "2026-09-23")
	w, err := executiveWorkbook(items, requests, d)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if strings.Join(w.GetSheetList(), "|") != "Ringkasan|Olahan|Rekap1|Rekap2|Rekap3|Rekap4|Rekap7|Catatan|LK KAN|Sumber Database|Alur Layanan|Sumber Permohonan" {
		t.Fatal(w.GetSheetList())
	}
	for cell, want := range map[string]string{"B6": "2026", "C6": "1", "D6": "1", "E6": "1", "F6": "3", "C25": "1", "D25": "1", "E25": "1", "F25": "3"} {
		got, err := w.GetCellValue("Ringkasan", cell, excelize.Options{RawCellValue: true})
		if err != nil || got != want {
			t.Fatalf("%s=%q expected %q %v", cell, got, want, err)
		}
	}
	f, err := w.GetCellFormula("Ringkasan", "C6")
	if err != nil || !strings.Contains(f, "COUNTIFS(Olahan!") {
		t.Fatal("formula disconnected", f, err)
	}
	if v, _ := w.GetCellValue("Ringkasan", "C36"); v != "" {
		t.Fatal("future month fabricated as zero")
	}
	buffer, err := w.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "report.xlsx")
	if err := os.WriteFile(path, buffer.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	charts := 0
	typedSummary := false
	for _, entry := range z.File {
		for id, name := range w.GetSheetMap() {
			if name == "Ringkasan" && entry.Name == fmt.Sprintf("xl/worksheets/sheet%d.xml", id) {
				r, _ := entry.Open()
				raw, _ := io.ReadAll(r)
				r.Close()
				typedSummary = strings.Contains(string(raw), `r="C6"`) && strings.Contains(string(raw), `t="n"><f>COUNTIFS`)
			}
		}
		if strings.HasPrefix(entry.Name, "xl/charts/chart") && strings.HasSuffix(entry.Name, ".xml") {
			charts++
			r, _ := entry.Open()
			raw, _ := io.ReadAll(r)
			r.Close()
			if strings.Contains(string(raw), "<c:ptCount val=\"0\"") {
				t.Fatal("empty chart cache", entry.Name)
			}
		}
	}
	if charts != 8 {
		t.Fatalf("charts=%d", charts)
	}
	if !typedSummary {
		t.Fatal("summary formulas must have native numeric caches")
	}
}
func TestExecutiveDatabaseQA(t *testing.T) {
	path := os.Getenv("SATUSNSU_EXECUTIVE_QA")
	if path == "" {
		t.Skip("read-only database capture not requested")
	}
	var input struct {
		Facts    []reportCertificate  `json:"facts"`
		Requests []explorationRequest `json:"requests"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	d := aggregateExecutive(input.Facts, input.Requests, 2026, "", "2026-09-23")
	for _, scope := range []string{"", "SNSU_TK"} {
		items := []reportCertificate{}
		requests := []explorationRequest{}
		for _, item := range input.Facts {
			if scope == "" || textValue(item.Fact["kode_direktorat"]) == scope {
				items = append(items, item)
			}
		}
		for _, p := range input.Requests {
			if scope == "" || p.Directorate == scope {
				requests = append(requests, p)
			}
		}
		scoped := aggregateExecutive(items, requests, 2026, scope, "2026-09-23")
		w, err := executiveWorkbook(items, requests, scoped)
		if err != nil {
			t.Fatal(err)
		}
		name := "deputy-before-release.xlsx"
		if scope != "" {
			name = "tk-before-release.xlsx"
		}
		if err = w.SaveAs(filepath.Join(filepath.Dir(path), name)); err != nil {
			t.Fatal(err)
		}
		w.Close()
	}
	t.Logf("published=%d selected2026=%d uniqueCustomers=%d unmapped2026=%d requests2026=%d", len(input.Facts), d.Certificates, d.Customers, d.Unmapped, d.Requests)
}
