package portal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Coverage is separate from the value: a known partial sum must not acquire
// the meaning of a complete quarter, and a missing cell must not become zero.
type quarterCoverage struct {
	Label           string   `json:"label"`
	Year            string   `json:"year"`
	Status          string   `json:"status"`
	Value           *float64 `json:"value"`
	ReportedCells   *int     `json:"reportedCells,omitempty"`
	TotalCells      *int     `json:"totalCells,omitempty"`
	Cutoff          string   `json:"cutoff,omitempty"`
	ObservedThrough string   `json:"observedThrough,omitempty"`
}

type certificateYearCoverage struct{ Cutoff, ObservedThrough string }

func (api *spartaAPI) certificateQuarterCoverage(ctx context.Context, field string) (map[string]certificateYearCoverage, error) {
	return cachedReportSource(ctx, "certificate-quarter-coverage:"+field, func() (map[string]certificateYearCoverage, error) {
		rows, err := api.db.Query(ctx, `SELECT extract(year FROM f.tanggal_pengesahan)::int,
            max(f.tanggal_data_sumber),max(f.tanggal_pengesahan)::text
            FROM fakta_sertifikat f WHERE f.tanggal_pengesahan IS NOT NULL AND ($2='' OR f.bidang_pengukuran=$2) AND `+certificateScopeSQL("f", 1)+` GROUP BY 1`, directorateScope(ctx), field)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := map[string]certificateYearCoverage{}
		for rows.Next() {
			var year int
			var cutoff *time.Time
			var observed string
			if err = rows.Scan(&year, &cutoff, &observed); err != nil {
				return nil, err
			}
			coverage := certificateYearCoverage{ObservedThrough: tableDay(observed)}
			if cutoff != nil {
				coverage.Cutoff = cutoff.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02")
			}
			out[strconv.Itoa(year)] = coverage
		}
		return out, rows.Err()
	})
}

func quarterYears(data *tableData, q url.Values) []string {
	if year := q.Get("year"); year != "" && year != "0" {
		return []string{year}
	}
	if years := q.Get("years"); years != "" && years != "0" {
		return strings.Split(years, ",")
	}
	seen := map[string]bool{}
	for _, row := range data.Records {
		if year := tableReportingYear(row, q); year != 0 {
			seen[strconv.Itoa(year)] = true
		}
	}
	years := []string{}
	for year := range seen {
		years = append(years, year)
	}
	sort.Strings(years)
	return years
}

func quarterBounds(year string, quarter int) (string, string) {
	y, _ := strconv.Atoi(year)
	start := time.Date(y, time.Month(3*(quarter-1)+1), 1, 0, 0, 0, 0, time.UTC)
	return start.Format("2006-01-02"), start.AddDate(0, 3, -1).Format("2006-01-02")
}

func selectedQuarter(q url.Values, group string, quarter int) bool {
	if raw := q.Get("quarter"); raw != "" && raw != "0" && raw != strconv.Itoa(quarter) {
		return false
	}
	filters := map[string][]string{}
	_ = json.Unmarshal([]byte(q.Get("filters")), &filters)
	if len(filters[group]) == 0 {
		return true
	}
	return containsTableLabel(filters[group], fmt.Sprintf("TW %d", quarter))
}

func configureCertificateQuarterChart(data *tableData, q url.Values, coverage map[string]certificateYearCoverage) {
	data.QuarterCoverage = nil
	data.Chart.Points, data.Chart.Series = []tablePoint{}, nil
	data.Chart.Title, data.Chart.Type, data.Chart.Group = "Sertifikat per triwulan", "column", "Triwulan"
	data.Chart.GroupLabel, data.Chart.ValueLabel = "Triwulan", "Jumlah sertifikat"
	for i := range data.Records {
		row := &data.Records[i]
		if day := tableDay(row.Date); day != "" {
			row.Groups["Tahun"] = day[:4]
			row.Details = append(row.Details, mrqField{Label: "Tahun", Value: day[:4]})
		}
	}
	years := quarterYears(data, q)
	quarters := []int{}
	for quarter := 1; quarter <= 4; quarter++ {
		if selectedQuarter(q, "Triwulan", quarter) {
			quarters = append(quarters, quarter)
			data.Chart.Points = append(data.Chart.Points, tablePoint{Label: fmt.Sprintf("TW %d", quarter), Missing: true, Color: "056992"})
		}
	}
	for yi, year := range years {
		s := tableSeries{Label: year, Color: mrbPalette[yi%len(mrbPalette)], Values: make([]float64, len(quarters)), Missing: make([]bool, len(quarters))}
		for i, quarter := range quarters {
			start, end := quarterBounds(year, quarter)
			seen := map[string]bool{}
			for _, row := range data.Records {
				if day := tableDay(row.Date); day >= start && day <= end && len(row.Cells) > 0 {
					seen[textValue(row.Cells[0])] = true
				}
			}
			c := coverage[year]
			value := float64(len(seen))
			item := quarterCoverage{Label: fmt.Sprintf("TW %d", quarter), Year: year, Cutoff: c.Cutoff, ObservedThrough: c.ObservedThrough, Status: "missing"}
			if value > 0 || c.Cutoff != "" && c.Cutoff >= end {
				item.Value = mrbPointer(value)
				item.Status = "partial"
				if c.Cutoff != "" && c.Cutoff >= end {
					item.Status = "reported"
				}
			}
			s.Values[i], s.Missing[i] = value, item.Value == nil
			if item.Value != nil {
				data.Chart.Points[i].Value += value
				data.Chart.Points[i].Missing = false
			}
			if item.Status == "partial" {
				data.Chart.Points[i].Attention = "partial"
			}
			data.QuarterCoverage = append(data.QuarterCoverage, item)
		}
		if len(years) > 1 {
			data.Chart.Series = append(data.Chart.Series, s)
		}
	}
	if len(years) > 1 {
		data.Chart.SeriesGroup = "Tahun"
		data.Chart.Type = "grouped-column"
	}
	data.GrainNote += " Triwulan mengikuti tanggal pengesahan, bukan tahun nomor sertifikat atau tanggal revisi. Tahun dipisahkan; jumlah parsial bukan bukti satu triwulan lengkap. Tanpa bukti cakupan, slot tanpa catatan tetap kosong."
}

var pnbpQuarterReference = regexp.MustCompile(`(?i)\$?[A-Z]{1,3}\$?[1-9][0-9]*`)

func pnbpQuarterCell(book mrbBook, row int, col string) *float64 {
	// Text dashes have no documented numeric definition in this source. Keep
	// them visible in forming rows; do not inherit the legacy annual parser's
	// dash-to-zero convention as evidence that a quarterly cell was reported.
	raw := strings.TrimSpace(textValue(book["PNBP Per Lab"][row].Cells[col]))
	if raw == "" || raw == "-" || strings.Join(strings.Fields(raw), " ") == "Rp -" {
		return nil
	}
	// The pinned source contains one constant arithmetic formula (E32). A
	// formula referencing another cell needs its own availability evidence;
	// SUM over empty future cells is not a reported zero.
	if strings.HasPrefix(raw, "=") && pnbpQuarterReference.MatchString(raw) {
		return nil
	}
	return book.number("PNBP Per Lab", fmt.Sprintf("%s%d", col, row))
}

func buildMrbPNBPQuarterly(book mrbBook) mrbPlot {
	plot := mrbNewPlot("pnbp-quarterly", "PNBP pelaporan MRB per triwulan · 2025–2026", "grouped-column", "Penjumlahan sel laporan bulanan per laboratorium, bukan pembagian target tahunan atau tagihan SPARTA. Sel kosong dan teks tanda minus tidak dianggap nol. Nilai yang terisi sebagian tetap parsial; laporan 2026 sampai 6 Agustus.", "IDR")
	plot.GrainNote = "Satu baris adalah satu sel laboratorium-bulan pada PNBP Per Lab. Sel sumber dan rumus asli dipertahankan; tahun dipisahkan."
	for month := 0; month < 12; month++ {
		for yi, start := range []int{6, 28} {
			row := start + month
			year := strconv.Itoa(2025 + yi)
			for li, col := range []string{"C", "D", "E", "F", "G"} {
				status := "Nilai dilaporkan"
				value := pnbpQuarterCell(book, row, col)
				if value == nil {
					status = "Sel kosong / nilai belum terkonfirmasi"
				}
				plot.add(book, "PNBP Per Lab", row, col, fmt.Sprintf("TW %d", month/3+1), year, year, []string{"Akustik dan Vibrasi", "Massa", "Panjang", "Biologi", "Radiasi Pengion"}[li], "IDR", value, status, mrbString(book["PNBP Per Lab"][row], "B"))
			}
		}
	}
	mrbFinishPlot(&plot)
	return plot
}

func pnbpQuarterLabCount(q url.Values) int {
	if q.Get("field") != "" {
		return 1
	}
	filters := map[string][]string{}
	_ = json.Unmarshal([]byte(q.Get("filters")), &filters)
	if labs := filters["Laboratorium"]; len(labs) > 0 && len(labs) < 5 {
		return len(labs)
	}
	return 5
}

func configurePNBPQuarterChart(data *tableData, q url.Values, labCount int) {
	data.QuarterCoverage = nil
	data.Chart.Points, data.Chart.Series = []tablePoint{}, nil
	data.Chart.Type, data.Chart.Group, data.Chart.SeriesGroup = "column", "Kategori", ""
	data.Chart.GroupLabel, data.Chart.ValueLabel = "Triwulan", "IDR"
	years := quarterYears(data, q)
	quarters := []int{}
	for quarter := 1; quarter <= 4; quarter++ {
		if selectedQuarter(q, "Kategori", quarter) {
			quarters = append(quarters, quarter)
			data.Chart.Points = append(data.Chart.Points, tablePoint{Label: fmt.Sprintf("TW %d", quarter), Missing: true, Color: "056992"})
		}
	}
	for yi, year := range years {
		series := tableSeries{Label: year, Color: mrbPalette[yi%len(mrbPalette)], Values: make([]float64, len(quarters)), Missing: make([]bool, len(quarters))}
		for i, quarter := range quarters {
			label := fmt.Sprintf("TW %d", quarter)
			known, total := 0, labCount*3
			sum := 0.0
			for _, row := range data.Records {
				if row.Groups["Tahun Sumber"] == year && row.Groups["Kategori"] == label && len(row.Cells) > 4 && row.Cells[4] != nil {
					known++
					sum += tableNumber(row.Cells[4])
				}
			}
			item := quarterCoverage{Label: label, Year: year, Status: "missing", ReportedCells: &known, TotalCells: &total, Cutoff: "2026-08-06"}
			_, end := quarterBounds(year, quarter)
			if known > 0 {
				item.Value = mrbPointer(sum)
				item.Status = "partial"
				if known == total && end <= item.Cutoff {
					item.Status = "reported"
				}
			}
			series.Values[i], series.Missing[i] = sum, known == 0
			if known > 0 {
				data.Chart.Points[i].Value += sum
				data.Chart.Points[i].Missing = false
			}
			if item.Status == "partial" {
				data.Chart.Points[i].Attention = "partial"
			}
			data.QuarterCoverage = append(data.QuarterCoverage, item)
		}
		if len(years) > 1 {
			data.Chart.Series = append(data.Chart.Series, series)
		}
	}
	if len(years) > 1 {
		data.Chart.SeriesGroup = "Seri"
		data.Chart.Type = "grouped-column"
	}
}
