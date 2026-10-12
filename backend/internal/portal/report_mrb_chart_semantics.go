package portal

import (
	"fmt"
	"math"
	"strings"

	"github.com/xuri/excelize/v2"
)

func mrbSeriesUnavailable(series mrbSeries, categories int) bool {
	for i := 0; i < categories && i < len(series.Values); i++ {
		if series.Values[i] != nil {
			return false
		}
	}
	return true
}

func mrbIKUCoverageNote(plot mrbPlot) string {
	notes := []string{"100% berarti target tercapai; garis bantu menunjukkan kelipatan 100%."}
	for _, series := range plot.Series {
		if mrbSeriesUnavailable(series, len(plot.Categories)) {
			notes = append(notes, "Realisasi/capaian "+series.Label+" belum tersedia.")
			continue
		}
		missing := []string{}
		for i := range plot.Categories {
			if i >= len(series.Values) || series.Values[i] == nil {
				missing = append(missing, fmt.Sprintf("IKU %d", i+1))
			}
		}
		if len(missing) > 0 {
			notes = append(notes, strings.Join(missing, ", ")+" ("+series.Label+") belum tersedia.")
		}
	}
	notes = append(notes, "Kosong berarti belum tersedia, bukan nol; indikator dengan satuan berbeda tidak dirata-ratakan.")
	return strings.Join(notes, " ")
}

func configureMRBIKUChart(chart *excelize.Chart, plot mrbPlot) {
	// Excelize maps YAxis to the value axis, including horizontal bar charts.
	// Major gridlines at multiples of 100 provide a native target reference
	// without introducing a fabricated measurement series or changing the bars.
	maximum := 120.0
	for _, series := range plot.Series {
		for _, value := range series.Values {
			if value != nil {
				maximum = math.Max(maximum, math.Ceil(*value/20)*20)
			}
		}
	}
	chart.YAxis.Minimum = mrbPointer(0)
	chart.YAxis.Maximum = mrbPointer(maximum)
	chart.YAxis.MajorUnit = 100
	chart.YAxis.MajorGridLines = true
	chart.YAxis.NumFmt = excelize.ChartNumFmt{CustomNumFmt: `0"%"`}
	chart.ShowBlanksAs = "gap"
}
