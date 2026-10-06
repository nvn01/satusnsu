package portal

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestExportNamesIdentifyDataAndScope(t *testing.T) {
	now := time.Date(2026, 10, 5, 18, 30, 0, 0, time.UTC)
	data := &tableData{Title: "Rekap MRB", Chart: tableChart{Title: "Jabatan fungsional"}, Query: url.Values{"view": {"mrb"}, "exportScope": {"all"}}}
	if name := tableExportFilename(data, "xlsx", now); name != "satu-snsu-jabatan-fungsional-seluruh-data-2026-10-06.xlsx" {
		t.Fatal(name)
	}
	data.Chart.Title = "Tagihan pelanggan"
	data.Query = url.Values{"year": {"2026"}, "field": {"massa"}, "snapshot": {"july"}, "exportScope": {"selected"}}
	name := tableExportFilename(data, "csv", now)
	for _, part := range []string{"tagihan-pelanggan", "2026-lab-massa", "snapshot-juli-2026", "baris-terpilih", "2026-10-06.csv"} {
		if !strings.Contains(name, part) {
			t.Fatalf("missing %s in %s", part, name)
		}
	}
	data.Query.Set("exportScope", "filtered")
	if !strings.Contains(tableExportFilename(data, "png", now), "hasil-filter") {
		t.Fatal("PNG scope missing")
	}
}

func TestExportNamesSafeAndBounded(t *testing.T) {
	name := datedExportFilename("../Judul \"\r\n berkas: <|>? * /", []string{"snapshot-terbaru"}, "csv", time.Unix(0, 0))
	if strings.ContainsAny(name, "\r\n/\\\"<>|?*: ") || !strings.HasPrefix(name, "satu-snsu-judul-berkas-") {
		t.Fatal(name)
	}
	name = datedExportFilename(strings.Repeat("Judul ", 100), []string{strings.Repeat("Lab ", 100), strings.Repeat("Scope ", 100), strings.Repeat("Snapshot ", 100)}, "xlsx", time.Unix(0, 0))
	if len(name) > 191 || !strings.HasSuffix(name, "1970-01-01.xlsx") {
		t.Fatal(name)
	}
	names := reportExportNames(time.Unix(0, 0))
	for _, key := range []string{"mrb", "certificates", "all"} {
		if !strings.Contains(names[key], "database-lengkap-1970-01-01") {
			t.Fatal(names)
		}
	}
}
