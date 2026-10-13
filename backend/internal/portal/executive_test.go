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
func TestExecutiveWorkbookOrganizesScopedReportsAndPreservesData(t *testing.T) {
	items := executiveFixture()
	requests := []explorationRequest{{ID: "fixture-1", Year: 2026, Directorate: "SNSU_MRB", Field: "massa", Kind: "kalibrasi", AnalyticalStatus: "diproses"}}
	for _, scope := range []string{"", "SNSU_TK"} {
		t.Run(scope, func(t *testing.T) {
			scoped := []reportCertificate{}
			scopedRequests := []explorationRequest{}
			for _, item := range items {
				if scope == "" || reportCertificateDirectorate(item) == scope {
					scoped = append(scoped, item)
				}
			}
			for _, request := range requests {
				if scope == "" || request.Directorate == scope {
					scopedRequests = append(scopedRequests, request)
				}
			}
			d := aggregateExecutive(scoped, scopedRequests, 2026, scope, "2026-09-23")
			w, err := executiveWorkbook(scoped, scopedRequests, d)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			wantSheets := append(append([]string{}, executiveReportSheets...), "Data Sertifikat", "Sumber Database", "Sumber Permohonan")
			if strings.Join(w.GetSheetList(), "|") != strings.Join(wantSheets, "|") {
				t.Fatal(w.GetSheetList())
			}
			for _, sheet := range executiveReportSheets {
				width, err := w.GetColWidth(sheet, "B")
				if err != nil || width < 12 {
					t.Fatalf("%s has unreadable labels: %v %v", sheet, width, err)
				}
				panes, err := w.GetPanes(sheet)
				if err != nil || !panes.Freeze {
					t.Fatalf("%s missing frozen headings", sheet)
				}
				merges, _ := w.GetMergeCells(sheet)
				if len(merges) == 0 {
					t.Fatalf("%s missing section headings", sheet)
				}
			}
			matrixWidth, _ := w.GetColWidth("Layanan Internal", "C")
			for _, column := range []string{"D", "E", "F", "G", "H", "I", "J", "K", "L"} {
				width, _ := w.GetColWidth("Layanan Internal", column)
				if width != matrixWidth {
					t.Fatal("matrix columns changed by legend", column, width, matrixWidth)
				}
			}
			// Verify primary data, blank amounts, and identities survive the reflow.
			for i, item := range scoped {
				got, _ := w.GetCellValue("Data Sertifikat", fmt.Sprintf("K%d", i+2))
				if got != textValue(item.Fact["nomor_sertifikat"]) {
					t.Fatal("certificate identity lost", got)
				}
				got, _ = w.GetCellValue("Data Sertifikat", fmt.Sprintf("O%d", i+2), excelize.Options{RawCellValue: true})
				if item.Fact["harga_tagihan_rupiah"] == nil && got != "" {
					t.Fatal("missing amount became zero", got)
				}
			}
			labRows, _ := w.GetRows("Layanan per Lab")
			if scope != "" {
				for _, row := range labRows {
					if len(row) > 1 && (row[1] == "Massa" || strings.HasPrefix(row[1], "MRB")) {
						t.Fatal("irrelevant MRB block in TK")
					}
				}
			}
			summary, _ := w.GetRows("Ringkasan")
			find := func(label string) int {
				for i, row := range summary {
					if len(row) > 1 && row[1] == label {
						return i + 1
					}
				}
				t.Fatalf("missing summary section %s", label)
				return 0
			}
			annual := find("Sertifikat menurut tahun pengesahan · semua relasi") + 2
			monthly := find("Sertifikat menurut bulan pengesahan") + 2
			want := "3"
			totalCol := "F"
			if scope != "" {
				want = "1"
				totalCol = "C"
			}
			for _, row := range []int{annual, monthly} {
				got, _ := w.GetCellValue("Ringkasan", fmt.Sprintf("%s%d", totalCol, row), excelize.Options{RawCellValue: true})
				if got != want {
					t.Fatalf("summary total %d: %s != %s", row, got, want)
				}
			}
			f, _ := w.GetCellFormula("Ringkasan", fmt.Sprintf("C%d", annual))
			if !strings.Contains(f, "COUNTIFS('Data Sertifikat'!") {
				t.Fatal("summary formula disconnected", f)
			}
			if got, _ := w.GetCellValue("Ringkasan", fmt.Sprintf("C%d", monthly+11)); got != "" {
				t.Fatal("future month fabricated as zero")
			}
			// The snapshot metric still uses certificate-number years, distinct
			// from the summary's approval-date cohort.
			certSection := 0
			for i, row := range labRows {
				if len(row) > 1 && row[1] == "Sertifikat eksternal" {
					certSection = i + 3
					break
				}
			}
			got, _ := w.GetCellValue("Layanan per Lab", fmt.Sprintf("G%d", certSection), excelize.Options{RawCellValue: true})
			if got != want {
				t.Fatalf("reference cohort changed: %s != %s", got, want)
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
			for _, entry := range z.File {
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
		})
	}
}

// More annual rows must never run into a hard-coded summary or chart anchor.
func TestExecutiveReportSeparatesYearsChartsAndFollowingTables(t *testing.T) {
	items := executiveFixture()[:1]
	for year := 2010; year < 2026; year++ {
		items = append(items, reportCertificate{Fact: map[string]any{"nomor_sertifikat": fmt.Sprintf("S.%02d-1", year%100), "tanggal_pengesahan": fmt.Sprintf("%d-01-05", year), "bidang_pengukuran": "massa", "kode_direktorat": "SNSU_MRB", "kode_relasi_pelanggan": "E", "nama_pemilik": "Example", "harga_tagihan_rupiah": 1000.0}})
	}
	d := aggregateExecutive(items, nil, 2026, "", "")
	w, err := executiveWorkbook(items, nil, d)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	rows, _ := w.GetRows("Ringkasan")
	found := map[string]int{}
	for i, row := range rows {
		if len(row) > 1 {
			found[row[1]] = i + 1
		}
	}
	if found["2026"]-found["2010"] != 16 {
		t.Fatal("annual rows overlapped or missing")
	}
	if found["Sertifikat menurut bulan pengesahan"]-found["2026"] < 14 {
		t.Fatal("no chart space before monthly table")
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
