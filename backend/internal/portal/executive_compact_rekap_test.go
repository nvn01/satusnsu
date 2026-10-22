package portal

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExecutiveCompactRekapPreservesMetricsScopeAndPresentation(t *testing.T) {
	const sheet = "Rekap Terpadu"
	items := []reportCertificate{}
	for _, year := range []int{2022, 2026} {
		for i, entry := range []struct {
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
				"nomor_sertifikat":   fmt.Sprintf("S.%02d-%d", year%100, i+1),
				"tanggal_pengesahan": "2026-01-05", "kode_direktorat": entry.dir,
				"bidang_pengukuran": entry.field, "kode_relasi_pelanggan": "E",
				"kode_kategori_pemilik": entry.category, "nama_pemilik": entry.owner,
				"kode_lab_kalibrasi": entry.lk, "harga_tagihan_rupiah": entry.amount,
			}, Source: map[string]any{}})
		}
	}
	mainMetrics := []string{"Pelanggan eksternal unik", "Sertifikat eksternal", "Proporsi sertifikat", "Tagihan eksternal (Rp)", "Proporsi tagihan", "Rata-rata tagihan (Rp)", "Pelanggan LK", "Sertifikat LK", "Tagihan LK (Rp)"}
	summaryMetrics := []string{"Pemerintah/nonpemerintah · sertifikat", "Pemerintah/nonpemerintah · proporsi sertifikat", "Pemerintah/nonpemerintah · tagihan (Rp)", "Pemerintah/nonpemerintah · proporsi tagihan"}
	for _, scope := range []string{"", "SNSU_MRB", "SNSU_TK"} {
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
			raw := func(sheet, address string) string {
				t.Helper()
				value, err := w.GetCellValue(sheet, address, excelize.Options{RawCellValue: true})
				if err != nil {
					t.Fatal(err)
				}
				return value
			}
			sameStyle := func(target, source string) {
				t.Helper()
				got, err := w.GetCellStyle(sheet, target)
				if err != nil {
					t.Fatal(err)
				}
				want, err := w.GetCellStyle("Jenis Pelanggan", source)
				if err != nil || got != want {
					t.Fatalf("compact style %s differs from existing table %s: %d != %d (%v)", target, source, got, want, err)
				}
			}
			detailRows, err := w.GetRows("Jenis Pelanggan")
			if err != nil {
				t.Fatal(err)
			}
			detailTitles := map[string]int{}
			for i, row := range detailRows {
				if len(row) > 1 {
					detailTitles[row[1]] = i + 1
				}
			}
			// The matrix and the retained detailed tables must agree for every
			// class, year and metric, including blank ratios and explicit zero.
			compareBlock := func(unit string, first, labelColumn, valueColumn, count int, metrics []string) {
				t.Helper()
				for metric, title := range metrics {
					start, exists := detailTitles[unit+" · "+title]
					if !exists {
						t.Fatalf("missing detailed metric: %s / %s", unit, title)
					}
					sameStyle(fmt.Sprintf("%s5", mrbColName(valueColumn+5*metric)), fmt.Sprintf("B%d", start))
					for offset := 0; offset < count; offset++ {
						if labelColumn == 51 {
							height, err := w.GetRowHeight(sheet, first+offset)
							if err != nil || height < 17 {
								t.Fatalf("secondary data row %d is clipped by primary spacing: %v %v", first+offset, height, err)
							}
						}
						label := fmt.Sprintf("%s%d", mrbColName(labelColumn), first+offset)
						sameStyle(label, fmt.Sprintf("B%d", start+2+offset))
						if raw(sheet, label) != raw("Jenis Pelanggan", fmt.Sprintf("B%d", start+2+offset)) {
							t.Fatalf("customer class changed: %s / %s", unit, label)
						}
						for year := 0; year < 5; year++ {
							target := fmt.Sprintf("%s%d", mrbColName(valueColumn+5*metric+year), first+offset)
							source := fmt.Sprintf("%s%d", mrbColName(3+year), start+2+offset)
							sameStyle(target, source)
							if got, want := raw(sheet, target), raw("Jenis Pelanggan", source); got != want {
								t.Fatalf("%s / %s / %d: compact %s=%q, detailed %s=%q", unit, title, 2022+year, target, got, source, want)
							}
						}
					}
				}
			}
			if w.GetSheetName(1) != sheet || raw(sheet, "B2") != "REKAP TERPADU · "+aggregateExecutive(scoped, nil, 2026, scope, "").Scope {
				t.Fatal("compact recap name, title or position changed")
			}
			matrixRows, err := w.GetRows(sheet)
			if err != nil {
				t.Fatal(err)
			}
			units := map[string]int{}
			for i, row := range matrixRows {
				if i >= 6 && len(row) > 1 && row[1] != "" {
					units[row[1]] = i + 1
					compareBlock(row[1], i+1, 3, 4, 8, mainMetrics)
				}
				if i >= 6 && len(row) > 49 && row[49] != "" {
					compareBlock(row[49], i+1, 51, 52, 3, summaryMetrics)
				}
			}
			wantUnits := 12
			if scope == "SNSU_MRB" {
				wantUnits = 5
				if units["SNSU"] != 0 || units["TK"] != 0 || units["Kimia"] != 0 {
					t.Fatal("TK or combined unit leaked into MRB recap", units)
				}
			} else if scope == "SNSU_TK" {
				wantUnits = 6
				if units["SNSU"] != 0 || units["MRB"] != 0 || units["Massa"] != 0 {
					t.Fatal("MRB or combined unit leaked into TK recap", units)
				}
			}
			if len(units) != wantUnits || units["Biologi"] != 0 || len(matrixRows) > 103 {
				t.Fatal("wrong or unnecessarily repeated unit blocks", units, len(matrixRows))
			}
			if start := units["TK"]; start > 0 {
				if raw(sheet, fmt.Sprintf("M%d", start+7)) != "3" || raw(sheet, fmt.Sprintf("W%d", start+7)) != "3400000" {
					t.Fatal("TK corrected totals including Kimia were not retained")
				}
			}
			for _, unit := range []string{"Kimia", "Radiasi Pengion"} {
				if start := units[unit]; start > 0 {
					if raw(sheet, fmt.Sprintf("R%d", start)) != "0.5" || raw(sheet, fmt.Sprintf("AB%d", start)) != "0.25" {
						t.Fatal("own-lab denominators were not retained", unit)
					}
					if raw(sheet, fmt.Sprintf("O%d", start)) != "" || raw(sheet, fmt.Sprintf("J%d", start)) != "0" {
						t.Fatal("blank ratio and explicit zero count were conflated", unit)
					}
				}
			}
			panes, err := w.GetPanes(sheet)
			if err != nil || !panes.Freeze || panes.XSplit != 3 || panes.YSplit != 6 || panes.TopLeftCell != "D7" {
				t.Fatalf("matrix labels/years do not remain visible: %+v %v", panes, err)
			}
			if w.GetSheetName(w.GetActiveSheetIndex()) != "Ringkasan" {
				t.Fatal("adding the compact recap changed the existing opening sheet")
			}
			sameStyle("B2", "B2")
			sameStyle("B3", "B3")
			for _, col := range []string{"D", "H", "AV", "AZ", "BS"} {
				// Header years must not inherit the number format's separators.
				column, _ := excelize.ColumnNameToNumber(col)
				first := 4
				if column >= 52 {
					first = 52
				}
				want := strconv.Itoa(2022 + (column-first)%5)
				if got, _ := w.GetCellValue(sheet, col+"6"); got != want {
					t.Fatalf("year header %s=%q, want %s", col, got, want)
				}
			}
			layout, err := w.GetPageLayout(sheet)
			if err != nil || layout.Orientation == nil || *layout.Orientation != "landscape" || layout.AdjustTo == nil || *layout.AdjustTo != 100 || layout.FitToWidth == nil || *layout.FitToWidth != 0 {
				t.Fatalf("wide recap shrinks to unreadable one-page output: %+v %v", layout, err)
			}
			foundTitles := false
			for _, name := range w.GetDefinedName() {
				if name.Scope == sheet && name.Name == "_xlnm.Print_Titles" {
					foundTitles = strings.Contains(name.RefersTo, "$5:$6") && strings.Contains(name.RefersTo, "$B:$C")
				}
			}
			if !foundTitles {
				t.Fatal("print pages lose unit labels or year headers")
			}
		})
	}
}
