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

func TestComparisonExportNamePreservesSelectedYears(t *testing.T) {
	data := &tableData{Title: "Riwayat sertifikat seluruh tahun", Query: url.Values{
		"view": {"history"}, "year": {"0"}, "years": {"2023,2026"}, "compareYears": {"1"}, "exportScope": {"all"},
	}}
	name := tableExportFilename(data, "xlsx", time.Unix(0, 0))
	if !strings.Contains(name, "pilihan-2023-2026") || strings.Contains(name, "seluruh-tahun") {
		t.Fatal(name)
	}
	data.Query.Set("years", "0")
	name = tableExportFilename(data, "xlsx", time.Unix(0, 0))
	if strings.Contains(name, "pilihan-") || !strings.Contains(name, "seluruh-tahun") {
		t.Fatal(name)
	}
	data.Query.Set("years", "2023,2026")
	if err := filterTableYears(data, data.Query); err != nil || data.Title != "Riwayat sertifikat tahun terpilih" {
		t.Fatal(data.Title, err)
	}
}

func TestExplorationExportsDistinguishSharedSourceAndCountAmount(t *testing.T) {
	queries := []url.Values{
		{"view": {"services"}, "metric": {"requests"}, "group": {"Jenis Layanan"}},
		{"view": {"services"}, "metric": {"requests"}, "group": {"Bidang"}},
		{"view": {"services"}, "metric": {"requests"}, "group": {"Status Analitik"}, "kind": {"kalibrasi"}},
		{"view": {"services"}, "metric": {"queue"}, "group": {"Bidang"}},
		{"view": {"services"}, "metric": {"queue"}, "group": {"Kelompok Umur"}},
		{"view": {"services"}, "metric": {"up"}, "group": {"Tahun Sumber"}},
		{"view": {"services"}, "metric": {"requests"}, "group": {"Alat / Skema"}, "kind": {"uji_profisiensi"}},
		{"view": {"services"}, "metric": {"materials"}, "group": {"Produk BA"}},
		{"view": {"services"}, "metric": {"materials"}, "group": {"Produk BA"}, "value": {"amount"}},
		{"view": {"services"}, "metric": {"measurement"}, "group": {"Bidang"}},
		{"view": {"recap"}, "metric": {"frequency"}, "group": {"Kelompok Pelanggan"}},
		{"view": {"recap"}, "metric": {"contribution"}, "group": {"Kelompok Pelanggan"}},
		{"view": {"recap"}, "metric": {"contribution"}, "group": {"Kelompok Pelanggan"}, "value": {"amount"}},
		{"view": {"recap"}, "metric": {"price"}, "group": {"Rentang Tagihan"}},
		{"view": {"recap"}, "metric": {"price"}, "group": {"Rentang Tagihan"}, "value": {"amount"}},
		{"view": {"recap"}, "metric": {"government"}, "group": {"Instansi"}},
		{"view": {"recap"}, "metric": {"government"}, "group": {"Instansi"}, "value": {"amount"}},
		{"view": {"recap"}, "metric": {"customers"}, "group": {"Nama Pemilik"}, "value": {"amount"}},
	}
	seen := map[string]bool{}
	for _, query := range queries {
		query.Set("year", "2026")
		query.Set("exportScope", "all")
		data := &tableData{Title: "Tabel sumber yang sama", Chart: tableChart{Title: "Tabel sumber yang sama"}, Query: query}
		name := tableExportFilename(data, "csv", time.Unix(0, 0))
		if seen[name] || strings.Contains(name, "tabel-sumber-yang-sama") {
			t.Fatalf("analysis naming collision: %s (%v)", name, query)
		}
		seen[name] = true
	}
}
