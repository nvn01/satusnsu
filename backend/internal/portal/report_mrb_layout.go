package portal

import (
	"fmt"
	"math"
	"strings"

	"github.com/xuri/excelize/v2"
)

type mrbReportChart struct {
	sheet  string
	anchor string
	chart  excelize.Chart
}

func mrbChartRows(chart *excelize.Chart) int {
	// Excelize v2.11 anchors drawings using 24 pixels for each 20-point row.
	return max(20, int(math.Ceil(float64(chart.Dimension.Height)/24)))
}

func (b *mrbReport) placeCharts(sheet string) int {
	lastColumn := 0
	for _, pending := range b.drawings {
		if pending.sheet != sheet {
			continue
		}
		column, _, err := excelize.CellNameToCoordinates(pending.anchor)
		b.check(err)
		if err != nil {
			continue
		}
		remaining := int(pending.chart.Dimension.Width) + pending.chart.Format.OffsetX
		for remaining > 0 {
			name := mrbColName(column)
			width, err := b.w.GetColWidth(sheet, name)
			b.check(err)
			if err != nil {
				break
			}
			// Make even default-width columns explicit before anchoring. This
			// matches Excelize v2.11's eight-pixels-per-width-unit conversion.
			b.check(b.w.SetColWidth(sheet, name, name, width))
			remaining -= max(1, int(width*8+0.5))
			lastColumn = max(lastColumn, column)
			column++
		}
		b.check(b.w.AddChart(sheet, pending.anchor, &pending.chart))
	}
	return lastColumn
}

func mrbCertificateSourceWidth(column string) float64 {
	label := strings.TrimPrefix(strings.TrimPrefix(column, "DB · "), "Sumber · ")
	label = strings.ToLower(strings.ReplaceAll(label, "_", " "))
	if strings.Contains(label, "tanggal") || strings.HasSuffix(label, " at") {
		return 28
	}
	return mrbSourceColumnWidth(tableColumn{Label: label, Type: "text"})
}

// Wide source appendices are read at their native scale across pages, instead
// of reducing every database column to fit on a single sheet of paper.
func (b *mrbReport) sourcePageLayout(sheet, end string, lastRow, headerRow int) {
	// The stream writer captures worksheet metadata before writing its rows.
	b.check(b.w.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", end, lastRow)))
	grid, zoom := true, 90.0
	b.check(b.w.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: &grid, ZoomScale: &zoom}))
	orientation, size, width, height := "landscape", 8, 0, 0
	fit, scale := false, uint(100)
	b.check(b.w.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orientation, Size: &size, FitToWidth: &width, FitToHeight: &height, AdjustTo: &scale}))
	b.check(b.w.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}))
	b.check(b.w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$B$2:$%s$%d", sheet, end, lastRow), Scope: sheet}))
	if headerRow > 0 {
		b.check(b.w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!$%d:$%d", sheet, headerRow, headerRow), Scope: sheet}))
	}
	b.check(b.w.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{OddHeader: "&LRekap Capaian SNSU MRB&REdisi database", OddFooter: "&L&A&RHalaman &P / &N"}))
}
