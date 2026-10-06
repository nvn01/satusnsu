package portal

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Stable government rows and the four side-by-side blocks follow the supplied
// Rekap2. Extra agencies remain available in the dashboard and forming Data.
var recapAgencyRows = []string{"Kemenperind", "Kemdag", "Kemenkes", "BRIN", "Kem ESDM", "KLH", "BMKG", "BPOM", "Kemhub", "Kemnaker", "Kem PUPR", "Kem Kominfo", "POLRI", "TNI", "BI", "KLHK", "Kementan", "BATAN", "KKP", "Kota Tangerang", "Prov Jateng", "Prov Kalsel", "Prov DKI Jakarta", "Prov Bali", "Prov Jatim", "Prov Kaltim", "Prov Sumut", "Prov Kalbar", "Kab Malang", "Prov Lampung", "Prov Jabar", "Prov Riau", "Prov Sumsel", "Prov Sultra", "Prov Sulsel", "Kab Banjar", "Kab Bandung", "UGM", "Unbraw", "UI", "PENS", "IPB", "UHO", "PPNS", "ITB", "PKTJ"}

func excelRecapWorkbook(items []recapCertificate, source explorationSource) (*excelize.File, error) {
	wb := excelize.NewFile()
	var failure error
	check := func(err error) {
		if err != nil && failure == nil {
			failure = err
		}
	}
	check(wb.SetSheetName("Sheet1", "Rekap2"))
	for _, name := range []string{"Data", "Pelanggan", "Definisi", "Diagram"} {
		_, err := wb.NewSheet(name)
		check(err)
	}
	caches := map[string]map[string]tableFormulaCache{"xl/worksheets/sheet1.xml": {}, "xl/worksheets/sheet3.xml": {}, "xl/worksheets/sheet5.xml": {}}
	set := func(sheet, cell string, value any) { check(wb.SetCellValue(sheet, cell, value)) }
	formula := func(sheet, cell, expression string, value float64) {
		check(wb.SetCellFormula(sheet, cell, expression))
		path := "xl/worksheets/sheet1.xml"
		if sheet == "Pelanggan" {
			path = "xl/worksheets/sheet3.xml"
		}
		if sheet == "Diagram" {
			path = "xl/worksheets/sheet5.xml"
		}
		caches[path][cell] = tableFormulaCache{Value: strconv.FormatFloat(value, 'f', -1, 64), Numeric: true}
	}
	address := func(col, row int) string {
		cell, err := excelize.CoordinatesToCellName(col, row)
		check(err)
		return cell
	}
	for i, label := range []string{"No. Sertifikat", "Tahun Nomor Sertifikat", "Bidang SNSU", "Kunci Nama Pelanggan", "Nama Pemilik", "Singkatan K/L/D", "Kategori Instansi", "Nilai Tagihan (Rp)", "No. Order", "ID / Baris Sumber", "Tanggal Pengesahan"} {
		set("Data", address(i+1, 1), label)
	}
	for i, c := range items {
		var amount any
		if c.Amount != nil {
			amount = *c.Amount
		}
		values := []any{c.Certificate, c.Year, c.Field, strings.ToLower(c.Owner), c.Owner, c.Agency, c.Category, amount, c.Order, c.ID, c.Date}
		for j, value := range values {
			set("Data", address(j+1, i+2), value)
		}
	}
	last := max(2, len(items)+1)
	rng := func(col string) string { return fmt.Sprintf("Data!$%s$2:$%s$%d", col, col, last) }
	scopes := append([]string{""}, explorationFields[:9]...)
	allCustomers := []recapCustomer{}
	for _, field := range scopes {
		allCustomers = append(allCustomers, recapCustomers(selectRecap(items, 0, field), field)...)
	}
	for i, label := range []string{"Tahun", "Bidang (kosong = SNSU)", "Nama Pemilik", "Kunci Nama Pelanggan", "Jumlah Sertifikat", "Nilai Tagihan (Rp)"} {
		set("Pelanggan", address(i+1, 1), label)
	}
	for i, g := range allCustomers {
		row := i + 2
		for j, value := range []any{g.Year, g.Field, g.Owner, strings.ToLower(g.Owner)} {
			set("Pelanggan", address(j+1, row), value)
		}
		criteria := fmt.Sprintf(`%s,A%d,%s,D%d`, rng("B"), row, rng("D"), row)
		if g.Field != "" {
			criteria += fmt.Sprintf(`,%s,B%d`, rng("C"), row)
		}
		formula("Pelanggan", fmt.Sprintf("E%d", row), "COUNTIFS("+criteria+")", float64(g.Count))
		formula("Pelanggan", fmt.Sprintf("F%d", row), "SUMIFS("+rng("H")+","+criteria+")", g.Amount)
	}
	clast := max(2, len(allCustomers)+1)
	crng := func(col string) string { return fmt.Sprintf("Pelanggan!$%s$2:$%s$%d", col, col, clast) }
	set("Rekap2", "B1", source.Label+" · Eksternal (E) · tagihan sertifikat · 2021–2026")
	check(wb.MergeCell("Rekap2", "B1", "BF1"))
	for _, block := range []struct {
		first, end int
		title      string
	}{{2, 16, "Instansi pemerintah / PTN"}, {18, 26, "Frekuensi pelanggan (sertifikat/tahun)"}, {28, 42, "Kontribusi tagihan per pelanggan/tahun"}, {44, 58, "Rentang tagihan per sertifikat"}} {
		set("Rekap2", address(block.first, 2), block.title)
		check(wb.MergeCell("Rekap2", address(block.first, 2), address(block.end, 2)))
	}
	for col, label := range map[int]string{2: "Kategori", 3: "Instansi", 4: "Unit kerja unik 2020–2026", 18: "Kode bidang", 19: "Lab", 20: "Frekuensi", 28: "Kode bidang", 29: "Lab", 30: "Tagihan/tahun", 44: "Kode bidang", 45: "Lab", 46: "Tagihan/sertifikat"} {
		set("Rekap2", address(col, 3), label)
	}
	for i, year := range []int{2021, 2022, 2023, 2024, 2025, 2026} {
		for _, start := range []int{5, 21, 31, 47} {
			set("Rekap2", address(start+i, 3), year)
		}
		for _, start := range []int{11, 37, 53} {
			set("Rekap2", address(start+i, 3), fmt.Sprintf("Tagihan %d (Rp)", year))
		}
	}
	for i, agency := range recapAgencyRows {
		row := i + 4
		category := "Pemerintah Pusat"
		if i >= 19 {
			category = "Pemerintah Daerah"
		}
		if i >= 37 {
			category = "Perguruan Tinggi Negeri"
		}
		set("Rekap2", address(2, row), category)
		set("Rekap2", address(3, row), agency)
		owners := map[string]bool{}
		for _, c := range items {
			if c.Year >= 2020 && c.Year <= 2026 && strings.EqualFold(c.Agency, agency) {
				owners[strings.ToLower(c.Owner)] = true
			}
		}
		set("Rekap2", address(4, row), len(owners))
		for i, year := range []int{2021, 2022, 2023, 2024, 2025, 2026} {
			count := 0
			amount := 0.0
			for _, c := range selectRecap(items, year, "") {
				if strings.EqualFold(c.Agency, agency) {
					count++
					if c.Amount != nil {
						amount += *c.Amount
					}
				}
			}
			criteria := fmt.Sprintf(`%s,%d,%s,$C%d`, rng("B"), year, rng("F"), row)
			formula("Rekap2", address(5+i, row), "COUNTIFS("+criteria+")", float64(count))
			formula("Rekap2", address(11+i, row), "SUMIFS("+rng("H")+","+criteria+")", amount)
		}
	}
	for scopeIndex, field := range scopes {
		frequencyRow, contributionRow, priceRow := 4, 4, 4
		if scopeIndex > 0 {
			frequencyRow = 17 + 5*(scopeIndex-1)
			contributionRow = 11 + 5*(scopeIndex-1)
			priceRow = 10 + 6*(scopeIndex-1)
		}
		for _, block := range []struct {
			start, col int
			metric     string
			bins       []recapBin
		}{{frequencyRow, 18, "frequency", frequencyBins(field)}, {contributionRow, 28, "contribution", contributionBins(field)}, {priceRow, 44, "price", certificatePriceBins()}} {
			for b, bin := range block.bins {
				row := block.start + b
				set("Rekap2", address(block.col, row), field)
				set("Rekap2", address(block.col+1, row), explorationFieldNames[field])
				set("Rekap2", address(block.col+2, row), bin.Label)
				for i, year := range []int{2021, 2022, 2023, 2024, 2025, 2026} {
					calculated := populateRecapBins(selectRecap(items, year, field), field, block.metric)[b]
					criteria := fmt.Sprintf(`%s,%d,%s,"%s"`, crng("A"), year, crng("B"), field)
					valueRange := crng("E")
					sumRange := crng("F")
					if block.metric == "contribution" {
						valueRange = crng("F")
					}
					if block.metric == "price" {
						criteria = fmt.Sprintf(`%s,%d`, rng("B"), year)
						if field != "" {
							criteria += fmt.Sprintf(`,%s,"%s"`, rng("C"), field)
						}
						valueRange = rng("H")
						sumRange = rng("H")
					}
					criteria += fmt.Sprintf(`,%s,">%s"`, valueRange, strconv.FormatFloat(bin.Low, 'f', -1, 64))
					if bin.High > 0 {
						criteria += fmt.Sprintf(`,%s,"<=%s"`, valueRange, strconv.FormatFloat(bin.High, 'f', -1, 64))
					}
					if block.metric == "price" {
						criteria += fmt.Sprintf(`,%s,"<>"`, valueRange)
					}
					formula("Rekap2", address(block.col+3+i, row), "COUNTIFS("+criteria+")", float64(calculated.Count))
					if block.metric != "frequency" {
						formula("Rekap2", address(block.col+9+i, row), "SUMIFS("+sumRange+","+criteria+")", calculated.Amount)
					}
				}
			}
		}
	}
	for row, n := 11, 5; n >= 1; row, n = row+1, n-1 {
		set("Rekap2", address(19, row), "SNSU · détail 1–5")
		set("Rekap2", address(20, row), n)
		for i, year := range []int{2021, 2022, 2023, 2024, 2025, 2026} {
			count := 0
			for _, g := range recapCustomers(selectRecap(items, year, ""), "") {
				if g.Count == n {
					count++
				}
			}
			formula("Rekap2", address(21+i, row), fmt.Sprintf(`COUNTIFS(%s,%d,%s,"",%s,%d)`, crng("A"), year, crng("B"), crng("E"), n), float64(count))
		}
	}
	for _, span := range [][2]string{{"B4", "B22"}, {"B23", "B40"}, {"B41", "B49"}, {"S4", "S15"}, {"AC4", "AC10"}, {"AS4", "AS9"}} {
		check(wb.MergeCell("Rekap2", span[0], span[1]))
	}
	for i := 0; i < 9; i++ {
		for _, span := range []struct {
			col         string
			start, size int
		}{{"S", 17 + 5*i, 5}, {"AC", 11 + 5*i, 5}, {"AS", 10 + 6*i, 6}} {
			check(wb.MergeCell("Rekap2", fmt.Sprintf("%s%d", span.col, span.start), fmt.Sprintf("%s%d", span.col, span.start+span.size-1)))
		}
	}
	definitions := append([]string{"Sumber: " + source.Label, "Cutoff: " + source.Cutoff, "Ruang lingkup ekspor: semua lab, seluruh tahun 2021–2026. Kolom unit kerja unik juga meliputi 2020 seperti rumus sumber.", "Rekap2 mempertahankan empat blok dan 46 baris instansi sumber. Instansi lain tetap ada di Data dan dashboard.", "Data = sertifikat eksternal sumber; Pelanggan = satu nama per tahun dan lingkup. Rumus Excel mengacu ke dua lembar ini.", "Tiga sel sumber AE9, AK9, AK14 (2021) menggunakan >5.000.001. Ekspor memakai >5.000.000 untuk partisi tanpa celah.", "Jumlah pelanggan memakai nama tidak peka huruf besar/kecil, tetap mempertahankan spasi dan unit kerja berbeda."}, source.Notes...)
	for i, note := range definitions {
		set("Definisi", fmt.Sprintf("A%d", i+1), note)
	}
	set("Diagram", "A1", "Tahun")
	set("Diagram", "B1", "Sertifikat eksternal")
	chart := tableChart{Title: "Sertifikat eksternal per tahun · " + source.Label, Type: "column", Group: "Tahun", ValueLabel: "Sertifikat", Points: []tablePoint{}}
	for i, year := range []int{2021, 2022, 2023, 2024, 2025, 2026} {
		set("Diagram", fmt.Sprintf("A%d", i+2), year)
		n := len(selectRecap(items, year, ""))
		formula("Diagram", fmt.Sprintf("B%d", i+2), fmt.Sprintf(`COUNTIF(%s,A%d)`, rng("B"), i+2), float64(n))
		chart.Points = append(chart.Points, tablePoint{Label: strconv.Itoa(year), Value: float64(n), Color: "056992"})
	}
	check(wb.AddChart("Diagram", "D2", &excelize.Chart{Type: excelize.Col, Series: []excelize.ChartSeries{{Name: "'Diagram'!$B$1", Categories: "'Diagram'!$A$2:$A$7", Values: "'Diagram'!$B$2:$B$7"}}, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: chart.Title}}}}))
	head, err := wb.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"056992"}, Pattern: 1}, Alignment: &excelize.Alignment{WrapText: true}, Border: []excelize.Border{{Type: "bottom", Color: "BCC8D2", Style: 1}}})
	check(err)
	currency := "#,##0"
	num, err := wb.NewStyle(&excelize.Style{CustomNumFmt: &currency})
	check(err)
	for _, sheet := range []string{"Rekap2", "Data", "Pelanggan"} {
		check(wb.SetColWidth(sheet, "A", "BF", 16))
		if sheet == "Rekap2" {
			check(wb.SetCellStyle(sheet, "B2", "BF3", head))
			check(wb.SetCellStyle(sheet, "D4", "BF63", num))
			check(wb.SetColWidth(sheet, "C", "C", 24))
			check(wb.SetColWidth(sheet, "S", "T", 25))
			check(wb.SetColWidth(sheet, "AC", "AD", 25))
			check(wb.SetColWidth(sheet, "AS", "AT", 25))
			check(wb.SetRowHeight(sheet, 3, 42))
			check(wb.SetPanes(sheet, &excelize.Panes{Freeze: true, XSplit: 4, YSplit: 3, TopLeftCell: "E4", ActivePane: "bottomRight"}))
		} else {
			lastCol := "K"
			if sheet == "Pelanggan" {
				lastCol = "F"
			}
			check(wb.SetCellStyle(sheet, "A1", lastCol+"1", head))
			check(wb.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}))
			check(wb.SetColWidth(sheet, "C", "E", 30))
		}
	}
	check(wb.SetColWidth("Definisi", "A", "A", 140))
	auto := "auto"
	check(wb.SetCalcProps(&excelize.CalcPropsOptions{CalcMode: &auto}))
	if failure != nil {
		wb.Close()
		return nil, failure
	}
	return cacheTableWorkbook(wb, caches, chart)
}

func (api *spartaAPI) recapExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	q := r.URL.Query()
	mode := q.Get("snapshot")
	if (mode != "" && mode != "july" && mode != "latest") || q.Get("year") != "" || q.Get("field") != "" {
		writeJSON(w, 400, map[string]string{"error": "Ekspor Rekap2 lengkap memakai satu snapshot, semua lab dan tahun 2021–2026"})
		return
	}
	items, source, err := api.fetchRecap(r.Context(), mode)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber rekap belum dapat dimuat"})
		return
	}
	wb, err := excelRecapWorkbook(items, source)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Ekspor Rekap2 belum berhasil"})
		return
	}
	defer wb.Close()
	buffer, err := wb.WriteToBuffer()
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Ekspor Rekap2 belum berhasil"})
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := datedExportFilename("Rekap2 pelanggan dan tagihan sertifikat 2021-2026", []string{recapSnapshotFilename(source.Mode), "lengkap"}, "xlsx", time.Now())
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Export-Rows", strconv.Itoa(len(items)))
	w.Write(buffer.Bytes())
}
