package portal

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// The workbook is generated from the database observations used by the API.
// It does not open a source XLSX, reuse external chart caches or embed personnel
// source files. Every exported value has a database row and source coordinate.
func mrbWorkbook(data mrbPerformanceData) (*excelize.File, int, error) {
	w := excelize.NewFile()
	var first error
	check := func(e error) {
		if e != nil && first == nil {
			first = e
		}
	}
	check(w.SetSheetName("Sheet1", "Dashboard"))
	for _, name := range []string{"Grafik", "Data", "Definisi"} {
		_, e := w.NewSheet(name)
		check(e)
	}
	font := excelize.Font{Family: "Calibri", Size: 11, Color: "173D52"}
	borders := []excelize.Border{{Type: "top", Color: "D5DDE7", Style: 1}, {Type: "bottom", Color: "D5DDE7", Style: 1}, {Type: "left", Color: "D5DDE7", Style: 1}, {Type: "right", Color: "D5DDE7", Style: 1}}
	header, e := w.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11, Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"056992"}}, Border: borders})
	check(e)
	base, e := w.NewStyle(&excelize.Style{Font: &font, Border: borders})
	check(e)
	check(w.SetCellValue("Dashboard", "A1", "REKAP CAPAIAN SNSU MRB · database cloud"))
	check(w.SetCellStyle("Dashboard", "A1", "Y1", header))
	check(w.SetColWidth("Dashboard", "A", "Y", 8))
	check(w.SetCellValue("Dashboard", "A2", "Periode dan definisi berbeda per indikator. Lihat Definisi dan Data untuk asal setiap nilai."))
	dataHeaders := []any{"Indikator", "Kategori", "Seri", "Tahun Sumber", "Laboratorium", "Nilai", "Satuan", "Status / Keterangan", "Judul / Subjek", "ID Baris Database", "Lembar Sumber", "Baris Sumber", "Sel Sumber"}
	check(w.SetSheetRow("Data", "A1", &dataHeaders))
	check(w.SetCellStyle("Data", "A1", "M1", header))
	check(w.SetColWidth("Data", "A", "M", 22))
	definitionHeaders := []any{"Indikator", "Jenis visual dashboard", "Definisi / batasan", "Asal data"}
	check(w.SetSheetRow("Definisi", "A1", &definitionHeaders))
	check(w.SetCellStyle("Definisi", "A1", "D1", header))
	check(w.SetColWidth("Definisi", "A", "A", 55))
	check(w.SetColWidth("Definisi", "B", "B", 22))
	check(w.SetColWidth("Definisi", "C", "C", 120))
	check(w.SetColWidth("Definisi", "D", "D", 75))
	numeric := map[string][]*float64{}
	labels := map[string][]string{}
	dataRow, graphRow, chartNumber := 2, 1, 0
	for i, p := range data.Charts {
		defs := []any{p.Title, p.Type, p.Note, p.SourceLabel}
		check(w.SetSheetRow("Definisi", fmt.Sprintf("A%d", i+2), &defs))
		for _, o := range p.Observations {
			var value any
			if o.Value != nil {
				value = *o.Value
			}
			r := []any{p.Title, o.Category, o.Series, o.Year, o.Lab, value, o.Unit, o.Status, o.Subject, o.Source.ID, o.Sheet, o.Row, o.Cell}
			check(w.SetSheetRow("Data", fmt.Sprintf("A%d", dataRow), &r))
			check(w.SetCellStyle("Data", fmt.Sprintf("A%d", dataRow), fmt.Sprintf("M%d", dataRow), base))
			dataRow++
		}
		check(w.SetCellValue("Grafik", fmt.Sprintf("A%d", graphRow), p.Title))
		check(w.SetCellStyle("Grafik", fmt.Sprintf("A%d", graphRow), fmt.Sprintf("G%d", graphRow), header))
		graphRow++
		start, end := graphRow+1, graphRow+len(p.Categories)
		check(w.SetCellValue("Grafik", fmt.Sprintf("A%d", graphRow), "Kategori"))
		for j, s := range p.Series {
			col := mrbColName(j + 2)
			check(w.SetCellValue("Grafik", fmt.Sprintf("%s%d", col, graphRow), s.Label))
			labels[fmt.Sprintf("'Grafik'!$%s$%d", col, graphRow)] = []string{s.Label}
			numeric[fmt.Sprintf("'Grafik'!$%s$%d:$%s$%d", col, start, col, end)] = s.Values
		}
		categoryRef := fmt.Sprintf("'Grafik'!$A$%d:$A$%d", start, end)
		labels[categoryRef] = p.Categories
		for c, cat := range p.Categories {
			check(w.SetCellValue("Grafik", fmt.Sprintf("A%d", start+c), cat))
			for j, s := range p.Series {
				if s.Values[c] != nil {
					check(w.SetCellValue("Grafik", fmt.Sprintf("%s%d", mrbColName(j+2), start+c), *s.Values[c]))
				}
			}
		}
		anchorCol := 1
		if i%2 == 1 {
			anchorCol = 14
		}
		anchorRow := 4 + (i/2)*28
		anchor := fmt.Sprintf("%s%d", mrbColName(anchorCol), anchorRow)
		if p.Type == "heatmap" {
			// Native spreadsheet matrix with conditional formatting is the export
			// counterpart of the interactive heatmap; no misleading chart substitute.
			check(w.SetCellValue("Dashboard", anchor, p.Title))
			for j, s := range p.Series {
				check(w.SetCellValue("Dashboard", fmt.Sprintf("%s%d", mrbColName(anchorCol+j+1), anchorRow+1), s.Label))
			}
			for c, cat := range p.Categories {
				check(w.SetCellValue("Dashboard", fmt.Sprintf("%s%d", mrbColName(anchorCol), anchorRow+c+2), cat))
				for j, s := range p.Series {
					if s.Values[c] != nil {
						check(w.SetCellValue("Dashboard", fmt.Sprintf("%s%d", mrbColName(anchorCol+j+1), anchorRow+c+2), *s.Values[c]))
					}
				}
			}
			check(w.SetColWidth("Dashboard", mrbColName(anchorCol), mrbColName(anchorCol), 27))
			check(w.SetConditionalFormat("Dashboard", fmt.Sprintf("%s%d:%s%d", mrbColName(anchorCol+1), anchorRow+2, mrbColName(anchorCol+len(p.Series)), anchorRow+len(p.Categories)+1), []excelize.ConditionalFormatOptions{{Type: "2_color_scale", Criteria: "=", MinType: "min", MaxType: "max", MinColor: "EDF5FA", MaxColor: "82BBD0"}}))
		} else {
			kind := excelize.Col
			switch p.Type {
			case "pie":
				kind = excelize.Pie
			case "line":
				kind = excelize.Line
			case "stacked-column":
				kind = excelize.ColStacked
			case "bullet", "dot":
				kind = excelize.Bar
			}
			series := []excelize.ChartSeries{}
			for j, s := range p.Series {
				col := mrbColName(j + 2)
				series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'Grafik'!$%s$%d", col, graphRow), Categories: categoryRef, Values: fmt.Sprintf("'Grafik'!$%s$%d:$%s$%d", col, start, col, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{s.Color}}})
			}
			zero := 0.0
			overlap := 0
			if p.Type == "stacked-column" {
				overlap = 100
			}
			format := "#,##0"
			if p.Unit == "IDR" {
				format = `"Rp" 0,," jt"`
			}
			if p.Unit == "% target" {
				format = `0.0"%"`
			}
			vary := p.Type == "pie"
			check(w.AddChart("Dashboard", anchor, &excelize.Chart{Type: kind, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: p.Title}}}, Legend: excelize.ChartLegend{Position: "bottom"}, Dimension: excelize.ChartDimension{Width: 720, Height: 440}, XAxis: excelize.ChartAxis{Font: font}, YAxis: excelize.ChartAxis{Font: font, Minimum: &zero, NumFmt: excelize.ChartNumFmt{CustomNumFmt: format}}, PlotArea: excelize.ChartPlotArea{ShowPercent: p.Type == "pie"}, VaryColors: &vary, Overlap: &overlap}))
			chartNumber++
		}
		graphRow = end + 3
	}
	for j, note := range data.Unavailable {
		r := []any{"Nontersedia", "", note}
		check(w.SetSheetRow("Definisi", fmt.Sprintf("A%d", len(data.Charts)+j+3), &r))
	}
	check(w.SetCellValue("Definisi", fmt.Sprintf("A%d", len(data.Charts)+len(data.Unavailable)+4), fmt.Sprint(data.Source["cutoff"])))
	check(w.SetColWidth("Grafik", "A", "A", 60))
	check(w.SetColWidth("Grafik", "B", "G", 22))
	if first != nil {
		w.Close()
		return nil, 0, first
	}
	cached, err := cacheMrbWorkbook(w, numeric, labels, chartNumber)
	return cached, dataRow - 2, err
}
func cacheMrbWorkbook(w *excelize.File, numeric map[string][]*float64, labels map[string][]string, expected int) (*excelize.File, error) {
	defer w.Close()
	buffer, err := w.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	z, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	count := 0
	for _, entry := range z.File {
		r, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(entry.Name, "xl/charts/chart") && strings.HasSuffix(entry.Name, ".xml") {
			count++
			content, err = rewriteTableXML(content, func(start xml.StartElement, d *xml.Decoder, _ int64) ([]byte, error) {
				if start.Name.Local != "numRef" && start.Name.Local != "strRef" {
					return nil, nil
				}
				var ref struct {
					Formula string `xml:"f"`
				}
				if e := d.DecodeElement(&ref, &start); e != nil {
					return nil, e
				}
				var b bytes.Buffer
				if start.Name.Local == "numRef" {
					values, ok := numeric[ref.Formula]
					if !ok {
						return nil, fmt.Errorf("unknown MRB chart reference: %s", ref.Formula)
					}
					b.WriteString("<numRef><f>")
					xml.EscapeText(&b, []byte(ref.Formula))
					fmt.Fprintf(&b, `</f><numCache><formatCode>General</formatCode><ptCount val="%d"/>`, len(values))
					for i, v := range values {
						if v != nil {
							fmt.Fprintf(&b, `<pt idx="%d"><v>%s</v></pt>`, i, strconv.FormatFloat(*v, 'f', -1, 64))
						}
					}
					b.WriteString("</numCache></numRef>")
				} else {
					values, ok := labels[ref.Formula]
					if !ok {
						return nil, fmt.Errorf("unknown MRB category reference: %s", ref.Formula)
					}
					b.WriteString("<strRef><f>")
					xml.EscapeText(&b, []byte(ref.Formula))
					fmt.Fprintf(&b, `</f><strCache><ptCount val="%d"/>`, len(values))
					for i, v := range values {
						fmt.Fprintf(&b, `<pt idx="%d"><v>`, i)
						xml.EscapeText(&b, []byte(v))
						b.WriteString("</v></pt>")
					}
					b.WriteString("</strCache></strRef>")
				}
				return b.Bytes(), nil
			})
			if err != nil {
				return nil, err
			}
		}
		part, err := writer.CreateHeader(&entry.FileHeader)
		if err != nil {
			return nil, err
		}
		if _, err = part.Write(content); err != nil {
			return nil, err
		}
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	if count != expected {
		return nil, fmt.Errorf("MRB export chart count %d expected %d", count, expected)
	}
	return excelize.OpenReader(bytes.NewReader(out.Bytes()))
}

var reportExportLimit = make(chan struct{}, 1)

func (api *spartaAPI) mrbExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	kind := r.URL.Query().Get("workbook")
	if kind == "" {
		kind = "mrb"
	}
	if kind != "mrb" && kind != "certificates" && kind != "all" {
		writeJSON(w, 400, map[string]string{"error": "Pilihan workbook tidak valid"})
		return
	}
	select {
	case reportExportLimit <- struct{}{}:
		defer func() { <-reportExportLimit }()
	default:
		w.Header().Set("Retry-After", "5")
		writeJSON(w, 429, map[string]string{"error": "Ekspor sedang disiapkan. Coba lagi sesaat."})
		return
	}
	// Full template families take longer than ordinary JSON requests. Extend
	// only this authenticated, concurrency-limited response, not the whole API.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(90 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeJSON(w, 503, map[string]string{"error": "Ekspor belum dapat disiapkan"})
		return
	}
	started := time.Now()
	r = r.WithContext(withReportSourceCache(r.Context()))
	items, err := api.fetchReportCertificates(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data sertifikat belum dapat dimuat"})
		return
	}
	certificatesLoaded := time.Now()
	var book mrbBook
	var data mrbPerformanceData
	var analytics []mrbAnalyticsTable
	if kind != "certificates" {
		book, _, err = api.fetchMrbBook(r.Context())
		if err == nil {
			data, err = api.fetchMrbPerformance(r.Context())
		}
		if err == nil {
			analytics, err = api.fetchMRBAnalytics(r)
		}
		if err != nil {
			writeJSON(w, 503, map[string]string{"error": "Sumber rekap MRB belum dapat dimuat"})
			return
		}
	}
	sourcesLoaded := time.Now()
	kinds := []string{kind}
	if kind == "all" {
		kinds = []string{"mrb", "certificates"}
	}
	files := map[string][]byte{}
	for _, selection := range kinds {
		var content []byte
		var err error
		if selection == "mrb" {
			content, err = standardMRBReportBytes(book, data, items, analytics)
		} else {
			var file *excelize.File
			file, err = formattedReport(selection, book, data, items)
			if err == nil {
				buffer, writeErr := file.WriteToBuffer()
				file.Close()
				err = writeErr
				if err == nil {
					content = buffer.Bytes()
				}
			}
		}
		if err != nil {
			log.Printf("report export %s: %v", selection, err)
			writeJSON(w, 503, map[string]string{"error": "Ekspor rekap belum tersedia"})
			return
		}
		if selection == "mrb" {
			content, err = api.appendSubscopeReport(r, content, time.Now().Year(), "SNSU_MRB")
			if err != nil {
				log.Printf("report subscope appendix: %v", err)
				writeJSON(w, 503, map[string]string{"error": "Lampiran sublingkup belum dapat disiapkan"})
				return
			}
		}
		files[selection] = content
	}
	w.Header().Set("Server-Timing", fmt.Sprintf("certificates;dur=%.1f, sources;dur=%.1f, workbook;dur=%.1f", float64(certificatesLoaded.Sub(started))/float64(time.Millisecond), float64(sourcesLoaded.Sub(certificatesLoaded))/float64(time.Millisecond), float64(time.Since(sourcesLoaded))/float64(time.Millisecond)))
	names := reportExportNames(time.Now())
	rowCount := len(items)
	if kind == "mrb" {
		rowCount = 0
		for _, item := range items {
			if reportCertificateDirectorate(item) == "SNSU_MRB" {
				rowCount++
			}
		}
	}
	w.Header().Set("X-Export-Rows", strconv.Itoa(rowCount))
	if kind == "all" {
		var output bytes.Buffer
		writer := zip.NewWriter(&output)
		for _, selection := range kinds {
			part, err := writer.Create(names[selection])
			if err != nil {
				writeJSON(w, 503, map[string]string{"error": "Ekspor belum tersedia"})
				return
			}
			if _, err = part.Write(files[selection]); err != nil {
				writeJSON(w, 503, map[string]string{"error": "Ekspor belum tersedia"})
				return
			}
		}
		if err = writer.Close(); err != nil {
			writeJSON(w, 503, map[string]string{"error": "Ekspor belum tersedia"})
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+names["all"]+`"`)
		w.Write(output.Bytes())
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+names[kind]+`"`)
	w.Write(files[kind])
}
