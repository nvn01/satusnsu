package portal

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExecutiveReportCorrectsSectorCohortsAndRatios(t *testing.T) {
	items := []reportCertificate{}
	for _, year := range []int{2022, 2026} {
		for i, item := range []struct {
			dir, field, category, owner, lk string
			amount                          float64
		}{
			{"SNSU_TK", "suhu", "PP", "Public office", "", 1800000},
			{"SNSU_TK", "metkim", "PP", "Public office", "LK123", 400000},
			{"SNSU_TK", "metkim", "SW", "Private office", "", 1200000},
			{"SNSU_MRB", "radiasipengion", "PP", "Public office", "", 200000},
			{"SNSU_MRB", "radiasipengion", "SW", "Private office", "", 600000},
		} {
			items = append(items, reportCertificate{Fact: map[string]any{
				"nomor_sertifikat": fmt.Sprintf("S.%02d-%d", year%100, i+1),
				// Report sectors retain certificate-number years even when the
				// approval year differs, unlike the dashboard headline cohort.
				"tanggal_pengesahan": "2026-01-05", "kode_direktorat": item.dir,
				"bidang_pengukuran": item.field, "kode_relasi_pelanggan": "E",
				"kode_kategori_pemilik": item.category, "nama_pemilik": item.owner,
				"kode_lab_kalibrasi": item.lk, "harga_tagihan_rupiah": item.amount,
			}, Source: map[string]any{}})
		}
	}
	items = append(items, reportCertificate{Fact: map[string]any{
		"nomor_sertifikat": "S.26-99", "tanggal_pengesahan": "2026-01-05",
		"kode_direktorat": "SNSU_TK", "bidang_pengukuran": "metkim",
		"kode_relasi_pelanggan": "IL", "kode_kategori_pemilik": "PP",
		"nama_pemilik": "Internal laboratory", "harga_tagihan_rupiah": 9000000.0,
	}, Source: map[string]any{}})
	for _, scope := range []string{"", "SNSU_TK", "SNSU_MRB"} {
		t.Run(scope, func(t *testing.T) {
			scoped := []reportCertificate{}
			for _, item := range items {
				if scope == "" || reportCertificateDirectorate(item) == scope {
					scoped = append(scoped, item)
				}
			}
			w, err := executiveWorkbook(scoped, nil, aggregateExecutive(scoped, nil, 2026, scope, ""))
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			rows, err := w.GetRows("Jenis Pelanggan")
			if err != nil {
				t.Fatal(err)
			}
			value := func(title, label string, year int) string {
				t.Helper()
				for i, row := range rows {
					if len(row) < 2 || row[1] != title {
						continue
					}
					for j := i + 2; j < len(rows) && len(rows[j]) > 1; j++ {
						if rows[j][1] == label {
							v, err := w.GetCellValue("Jenis Pelanggan", fmt.Sprintf("%s%d", mrbColName(3+year-2022), j+1), excelize.Options{RawCellValue: true})
							if err != nil {
								t.Fatal(err)
							}
							return v
						}
					}
				}
				t.Fatalf("missing sector table/row: %s / %s", title, label)
				return ""
			}
			want := func(title, label string, year int, expected float64) {
				t.Helper()
				got, err := strconv.ParseFloat(value(title, label, year), 64)
				if err != nil || math.Abs(got-expected) > 1e-8 {
					t.Fatalf("%s / %s / %d: got %v (%v), want %v", title, label, year, got, err, expected)
				}
			}
			for _, year := range []int{2022, 2026} {
				if scope != "SNSU_MRB" {
					want("TK · Sertifikat eksternal", "TOTAL", year, 3)
					want("TK · Tagihan eksternal (Rp)", "TOTAL", year, 3400000)
					want("TK · Pelanggan eksternal unik", "Pemerintah Pusat", year, 1)
					want("TK · Pelanggan eksternal unik", "Swasta", year, 1)
					want("TK · Sertifikat LK", "TOTAL", year, 1)
					want("TK · Pelanggan LK", "TOTAL", year, 1)
					want("TK · Tagihan LK (Rp)", "TOTAL", year, 400000)
					want("TK · Proporsi sertifikat", "Pemerintah Pusat", year, 2.0/3)
					want("TK · Rata-rata tagihan (Rp)", "TOTAL", year, 3400000.0/3)
					want("Kimia · Proporsi sertifikat", "Pemerintah Pusat", year, 0.5)
					want("Kimia · Proporsi tagihan", "Pemerintah Pusat", year, 0.25)
					want("Kimia · Proporsi sertifikat", "TOTAL", year, 1)
					want("Kimia · Proporsi tagihan", "TOTAL", year, 1)
					if value("Kimia · Proporsi sertifikat", "Pemerintah Pusat", 2023) != "" {
						t.Fatal("empty Kimia denominator became a zero ratio")
					}
				}
				if scope != "SNSU_TK" {
					want("Radiasi Pengion · Proporsi sertifikat", "Pemerintah Pusat", year, 0.5)
					want("Radiasi Pengion · Proporsi tagihan", "Pemerintah Pusat", year, 0.25)
					want("Radiasi Pengion · Proporsi sertifikat", "TOTAL", year, 1)
					want("Radiasi Pengion · Proporsi tagihan", "TOTAL", year, 1)
					if value("Radiasi Pengion · Proporsi tagihan", "Pemerintah Pusat", 2023) != "" {
						t.Fatal("empty Radiasi denominator became a zero ratio")
					}
				}
			}
			for _, row := range rows {
				if len(row) < 2 {
					continue
				}
				if scope == "SNSU_TK" && strings.HasPrefix(row[1], "Radiasi Pengion ·") || scope == "SNSU_MRB" && strings.HasPrefix(row[1], "Kimia ·") {
					t.Fatal("sector correction crossed the report scope", row[1])
				}
			}
		})
	}
}
