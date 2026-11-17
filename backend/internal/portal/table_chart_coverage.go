package portal

import (
	"fmt"
	"strconv"
	"strings"
)

// Calendar blanks are data semantics shared by the table and report exporters.
// A source cutoff takes precedence over the last event: a quiet observed period
// remains zero even when its last event occurred before the snapshot cutoff.
func configureDashboardChartCoverage(data *tableData, contract dashboardChartContract) {
	if data.Period == nil || !(contract.View == "sparta" && contract.Period == "month" || contract.View == "validated" && contract.Period == "quarter") {
		return
	}
	cutoff := tableDay(data.Period.Cutoff)
	if cutoff == "" {
		// Preserve the existing certificate preview's last-observation fallback.
		// Validated events need their source cutoff, not their last event date.
		if contract.View != "sparta" {
			return
		}
		cutoff = tableDay(data.Period.LastDate)
	}
	if cutoff == "" {
		return
	}
	for i := range data.Chart.Points {
		point := &data.Chart.Points[i]
		var periodStart string
		switch contract.Period {
		case "month":
			if len(point.Label) == 7 {
				periodStart = tableDay(point.Label + "-01")
			}
		case "quarter":
			quarter, err := strconv.Atoi(strings.TrimPrefix(point.Label, "TW "))
			if err == nil && quarter >= 1 && quarter <= 4 {
				// The source event period is 2026. Revisions can reference an
				// original certificate authorized in an earlier/unknown year.
				periodStart = fmt.Sprintf("2026-%02d-01", 3*(quarter-1)+1)
			}
		}
		if periodStart == "" {
			continue
		}
		missing := periodStart > cutoff && point.Value == 0
		for _, series := range data.Chart.Series {
			if i < len(series.Values) && series.Values[i] != 0 {
				missing = false
			}
		}
		point.Missing = missing
		for s := range data.Chart.Series {
			series := &data.Chart.Series[s]
			if len(series.Missing) < len(data.Chart.Points) {
				flags := make([]bool, len(data.Chart.Points))
				copy(flags, series.Missing)
				series.Missing = flags
			}
			series.Missing[i] = missing
		}
	}
}

// Notes are derived without mutating GrainNote, which can be shared by several
// chart presentations of one cached cohort.
func tableChartCoverageNotes(data *tableData) []string {
	notes := []string{}
	for i, point := range data.Chart.Points {
		if point.Remainder {
			notes = append(notes, fmt.Sprintf("Diagram menampilkan %d kelompok terbesar dan %s; total mencakup seluruh kelompok.", i, point.Label))
			break
		}
	}
	if data.Chart.Currency && data.AmountCol >= 0 {
		unavailable := 0
		for _, row := range data.Records {
			if data.AmountCol >= len(row.Cells) {
				unavailable++
				continue
			}
			if _, ok := parseTableNumber(row.Cells[data.AmountCol]); !ok {
				unavailable++
			}
		}
		if unavailable > 0 {
			notes = append(notes, fmt.Sprintf("%d catatan memiliki nilai uang belum tersedia/invalid; total rupiah hanya menjumlahkan nilai yang diketahui.", unavailable))
		}
	}
	contract, ok, err := resolveDashboardChart(data.Query)
	if err != nil || !ok || contract.Period == "" {
		return notes
	}
	undated := 0
	for _, row := range data.Records {
		if tableDay(row.Date) == "" {
			undated++
		}
	}
	if undated > 0 {
		notes = append(notes, fmt.Sprintf("%d catatan belum bertanggal; tidak diplot pada sumbu waktu dan tetap disertakan dalam rincian sumber.", undated))
	}
	if data.Period != nil && tableDay(data.Period.Cutoff) != "" {
		notes = append(notes, "Cutoff sumber: "+data.Period.Cutoff+".")
	}
	for _, point := range data.Chart.Points {
		if point.Missing {
			if isServiceRevisionSource(data.Query) {
				notes = append(notes, "Triwulan tanpa catatan revisi ditampilkan kosong. Cakupan periode lengkap belum dikonfirmasi.")
			} else {
				notes = append(notes, "Slot kalender setelah batas cakupan data ditampilkan kosong; nol tetap dipakai untuk periode tercakup tanpa catatan.")
			}
			break
		}
	}
	return notes
}
