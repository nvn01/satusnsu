package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"

	"github.com/xuri/excelize/v2"
)

type mrbAnalyticsSpec struct{ Sheet, Title, Query, Appendix string }
type mrbAnalyticsTable struct {
	Spec mrbAnalyticsSpec
	Data *tableData
}

// These supplement the Bu Dyah report without replacing its official reporting
// cohorts with SPARTA snapshots. The same adapters power menu drill-downs.
func mrbAnalyticsSpecs() []mrbAnalyticsSpec {
	result := []mrbAnalyticsSpec{}
	add := func(sheet, title, query, appendix string) {
		result = append(result, mrbAnalyticsSpec{sheet, title, query, appendix})
	}
	for _, item := range []struct{ metric, group, title string }{
		{"requests", "Jenis Layanan", "Jenis permohonan layanan"}, {"requests", "Bidang", "Permohonan per laboratorium"},
		{"requests", "Status Analitik", "Status permohonan"}, {"queue", "Bidang", "Antrean kalibrasi per lab"},
		{"queue", "Kelompok Umur", "Umur antrean kalibrasi"}, {"measurement", "Bidang", "Pasangan tanggal pengukuran valid"},
		{"locations", "Provinsi", "Permohonan pelanggan menurut provinsi"}, {"locations", "Penanda Insitu", "Penanda insitu pada permohonan"},
		{"up", "Tahun Sumber", "Pendaftaran uji profisiensi per tahun"},
	} {
		appendix := ""
		if item.metric == "requests" && item.group == "Jenis Layanan" {
			appendix = "Sumber Layanan"
		}
		if item.metric == "locations" && item.group == "Provinsi" {
			appendix = "Sumber Lokasi"
		}
		add("Layanan SPARTA", item.title, "view=services&year=0&metric="+item.metric+"&group="+url.QueryEscape(item.group), appendix)
	}
	add("Layanan SPARTA", "Status permohonan kalibrasi", "view=services&metric=requests&year=0&kind=kalibrasi&group=Status+Analitik", "")
	add("Layanan SPARTA", "Permohonan kalibrasi per lab", "view=services&metric=requests&year=0&kind=kalibrasi&group=Bidang", "")
	add("Layanan SPARTA", "Bahan uji / skema UP", "view=services&metric=requests&year=0&kind=uji_profisiensi&group=Alat+%2F+Skema", "")
	for _, item := range []struct{ id, title string }{
		{"sparta-months", "Sertifikat disahkan per bulan · 2026"}, {"sparta-divisions", "Sertifikat menurut bidang · 2026"},
		{"sparta-instruments", "Alat pelanggan terbanyak · 2026"}, {"sparta-status", "Status pada sertifikat · 2026"},
		{"sparta-duration", "Durasi daftar sampai pengesahan · 2026"}, {"sparta-target", "Pengesahan dibanding target snapshot · 2026"},
		{"sparta-survey", "Kelengkapan tanggal survei · bukan skor kepuasan"}, {"sparta-customers", "Kantor pelanggan terbanyak · 2026"},
	} {
		appendix := ""
		if item.id == "sparta-months" {
			appendix = "Sumber Sertifikat SPARTA"
		}
		add("Sertifikat SPARTA", item.title, "view=sparta&dimension=all&chartId="+item.id, appendix)
	}
	add("Sertifikat SPARTA", "Riwayat sertifikat database · seluruh tahun", "view=history&year=0&chartId=history-year", "")
	add("Survei SPARTA", "Isian survei menurut laboratorium · seluruh tahun", "view=survey&metric=responses&year=0&group=Bidang", "Sumber Survei")
	for _, form := range []struct{ key, label string }{{"p10", "P1–P10"}, {"p9", "P1–P9"}, {"p19", "P1–P19"}} {
		add("Survei SPARTA", "Nilai jawaban pada isian "+form.label+" · seluruh tahun", "view=survey&metric=answers&year=0&form="+form.key+"&group=Nilai+Jawaban", "")
	}
	for _, item := range []struct{ metric, group, title, value string }{
		{"frequency", "Kelompok Pelanggan", "Frekuensi layanan per pelanggan", "count"},
		{"contribution", "Kelompok Pelanggan", "Pelanggan menurut kontribusi tagihan", "count"},
		{"contribution", "Kelompok Pelanggan", "Tagihan menurut kelompok pelanggan", "amount"},
		{"price", "Rentang Tagihan", "Sertifikat menurut rentang tagihan", "count"},
		{"price", "Rentang Tagihan", "Nilai tagihan per rentang sertifikat", "amount"},
		{"government", "Instansi", "Layanan instansi pemerintah dan PTN", "count"},
		{"government", "Instansi", "Tagihan instansi pemerintah dan PTN", "amount"},
		{"customers", "Nama Pemilik", "Pelanggan dengan tagihan terbesar", "amount"},
	} {
		appendix := ""
		if item.metric == "price" && item.value == "count" {
			appendix = "Sumber Pelanggan"
		}
		add("Pelanggan SPARTA", item.title, "view=recap&snapshot=july&year=0&metric="+item.metric+"&group="+url.QueryEscape(item.group)+"&value="+item.value, appendix)
	}
	for _, kind := range []string{"pelaksana", "penyelia", "billing", "revisi"} {
		add("Aktivitas Layanan", activityKinds[kind].Label+" · terkait sertifikat 2026", "view=validated&quarter=0&kind="+kind+"&chartId=validated-quarters", "Sumber Aktivitas")
		add("Aktivitas Layanan", activityKinds[kind].Label+" · riwayat ekspor sumber", "view=activities&month=0&kind="+kind+"&chartId=activity-months", "Sumber Aktivitas")
	}
	add("Aktivitas Layanan", "Revisi sertifikat menurut laboratorium", "view=validated&quarter=0&kind=revisi&group=Bidang&chartType=bar", "")
	for _, group := range []string{"Bidang", "Alasan", "Arah Perubahan"} {
		appendix := ""
		if group == "Bidang" {
			appendix = "Rincian Tenggat"
		}
		add("Tracking Tenggat", "Perubahan tenggat selesai · "+group, "view=deadlines&year=0&kind=target_selesai&group="+url.QueryEscape(group), appendix)
	}
	for _, group := range []string{"Bidang", "Alasan"} {
		add("Tracking Tenggat", "Kejadian pengunduran target · "+group, "view=deadlines&year=0&kind=target_selesai&direction=postponed&group="+url.QueryEscape(group), "")
	}
	add("Tracking Tenggat", "Perubahan target terima alat", "view=deadlines&year=0&kind=target_terima_alat&group=Bidang", "Rincian Target Terima")
	for _, group := range []string{"Bidang", "Lama Keterlambatan"} {
		appendix := ""
		if group == "Bidang" {
			appendix = "Rincian Tenggat"
		}
		add("Tracking Tenggat", "Alat terlambat · "+group, "view=delays&year=0&group="+url.QueryEscape(group), appendix)
	}
	for _, item := range []struct{ title, query string }{
		{"Permohonan per laboratorium · 2026", "view=services&metric=requests&year=2026&group=Bidang"},
		{"Status permohonan terdaftar 2026", "view=services&metric=requests&year=2026&group=Status+Analitik"},
		{"Sertifikat database per laboratorium · 2026", "view=history&year=2026&group=Bidang"},
		{"Isian survei per laboratorium · 2026", "view=survey&metric=responses&year=2026&group=Bidang"},
		{"Nilai jawaban pada isian P1–P19 · 2026", "view=survey&metric=answers&form=p19&year=2026&group=Nilai+Jawaban"},
		{"Kejadian pengunduran target per laboratorium · 2026", "view=deadlines&kind=target_selesai&direction=postponed&year=2026&group=Bidang"},
		{"Alasan pengunduran target · 2026", "view=deadlines&kind=target_selesai&direction=postponed&year=2026&group=Alasan"},
		{"Alat melewati target terakhir · 2026", "view=delays&year=2026&group=Bidang"},
		{"Pendaftaran uji profisiensi · 2026", "view=services&metric=up&year=2026&group=Tahun+Sumber"},
	} {
		add("Rekap 2026 SPARTA", item.title, item.query, "")
	}
	return result
}

// Load independent cohorts with two workers. The export still has one global
// slot; this leaves database capacity for ordinary dashboard requests. Results
// and repeated cohorts retain their original report order and request scope.
func loadMRBAnalyticsCohorts(ctx context.Context, specs []mrbAnalyticsSpec, load func(context.Context, mrbAnalyticsSpec) (*tableData, error)) ([]*tableData, error) {
	type cohort struct {
		spec    mrbAnalyticsSpec
		indices []int
	}
	jobs := []cohort{}
	byKey := map[string]int{}
	for i, spec := range specs {
		query, err := url.ParseQuery(spec.Query)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", spec.Title, err)
		}
		view := query.Get("view")
		key := fmt.Sprintf("spec:%d", i)
		if view == "services" || view == "recap" || view == "deadlines" || view == "delays" {
			query.Del("group")
			query.Del("chartType")
			key = query.Encode()
		}
		if existing, ok := byKey[key]; ok {
			jobs[existing].indices = append(jobs[existing].indices, i)
		} else {
			byKey[key] = len(jobs)
			jobs = append(jobs, cohort{spec, []int{i}})
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]*tableData, len(specs))
	pending := make(chan cohort, len(jobs))
	for _, job := range jobs {
		pending <- job
	}
	close(pending)
	var workers sync.WaitGroup
	var firstError error
	var errorLock sync.Mutex
	for range min(2, len(jobs)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for job := range pending {
				if ctx.Err() != nil {
					return
				}
				data, err := load(ctx, job.spec)
				if err == nil && data == nil {
					err = fmt.Errorf("data sumber tidak tersedia")
				}
				if err != nil {
					errorLock.Lock()
					if firstError == nil {
						firstError = fmt.Errorf("%s: %w", job.spec.Title, err)
					}
					errorLock.Unlock()
					cancel()
					return
				}
				for _, index := range job.indices {
					results[index] = data
				}
			}
		}()
	}
	workers.Wait()
	if firstError != nil {
		return nil, firstError
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (api *spartaAPI) fetchMRBAnalytics(r *http.Request) ([]mrbAnalyticsTable, error) {
	specs := mrbAnalyticsSpecs()
	loaded, err := loadMRBAnalyticsCohorts(r.Context(), specs, func(ctx context.Context, spec mrbAnalyticsSpec) (*tableData, error) {
		request := r.Clone(context.WithValue(ctx, directorateScopeKey{}, "SNSU_MRB"))
		u := *r.URL
		request.URL = &u
		query, err := url.ParseQuery(spec.Query)
		if err != nil {
			return nil, err
		}
		query.Set("directorate", "mrb")
		request.URL.RawQuery = query.Encode()
		data, _, err := api.loadTable(request)
		return data, err
	})
	if err != nil {
		return nil, err
	}
	result := make([]mrbAnalyticsTable, 0, len(specs))
	seen := map[*tableData]bool{}
	for i, spec := range specs {
		data := loaded[i]
		if seen[data] {
			copyData := *data
			data = &copyData
			query, _ := url.ParseQuery(spec.Query)
			query.Set("directorate", "mrb")
			data.Chart = buildTableChart(data, query.Get("group"))
			err = configureTableChart(data, query)
			if err == nil {
				configureExplorationChart(data, query)
			}
			data.Query = query
		}
		seen[loaded[i]] = true
		if err != nil {
			return nil, fmt.Errorf("%s: %w", spec.Title, err)
		}
		result = append(result, mrbAnalyticsTable{spec, data})
	}
	return result, nil
}

func (b *mrbReport) analyticsExtras(tables []mrbAnalyticsTable) {
	appendices := map[string][]mrbAnalyticsTable{}
	ensure := func(sheet string) {
		if index, _ := b.w.GetSheetIndex(sheet); index < 0 {
			_, err := b.w.NewSheet(sheet)
			b.check(err)
		}
		b.cell(sheet, "B2", strings.ToUpper(sheet)+" · MRB")
		b.cell(sheet, "B3", "Data SPARTA • periode dan cara hitung dijelaskan pada setiap tabel • isian kosong berarti data belum tersedia")
	}
	for _, item := range tables {
		ensure(item.Spec.Sheet)
		data := item.Data
		configureTableMeaning(data, data.Query)
		headers := []string{data.Chart.GroupLabel}
		widths := []float64{62}
		series := data.Chart.Series
		if len(series) == 0 {
			headers = append(headers, data.Chart.ValueLabel)
			widths = append(widths, 24)
		} else {
			for _, s := range series {
				headers = append(headers, s.Label)
				widths = append(widths, 24)
			}
		}
		rows := [][]any{}
		longLabels := false
		for _, point := range data.Chart.Points {
			if len([]rune(point.Label)) > 42 {
				longLabels = true
			}
		}
		if longLabels {
			headers = append(headers, "Kategori lengkap (teks sumber)")
			widths = append(widths, 80)
		}
		for i, point := range data.Chart.Points {
			label := point.Label
			if runes := []rune(label); len(runes) > 42 {
				label = string(runes[:41]) + "…"
			}
			values := []any{label}
			if len(series) == 0 {
				var v any = point.Value
				if point.Missing {
					v = nil
				}
				values = append(values, v)
			} else {
				for _, s := range series {
					var v any = s.Values[i]
					if i < len(s.Missing) && s.Missing[i] {
						v = nil
					}
					values = append(values, v)
				}
			}
			if longLabels {
				values = append(values, point.Label)
			}
			rows = append(rows, values)
		}
		if len(rows) == 0 {
			rows = append(rows, []any{"Belum ada catatan untuk bagian ini", nil})
		}
		start, end := b.table(item.Spec.Sheet, item.Spec.Title, headers, widths, rows)
		if data.Chart.Currency {
			for col := 3; col < 3+max(1, len(series)); col++ {
				b.money(item.Spec.Sheet, start, end, col)
			}
		}
		note := fmt.Sprintf("%d catatan yang dihitung. %s", len(data.Records), data.GrainNote)
		if data.GrainNote == "" {
			note = fmt.Sprintf("%d catatan yang dihitung. Periode dan kelompok data mengikuti judul tabel.", len(data.Records))
		}
		if data.Period != nil {
			note += " " + data.Period.Label + ". " + data.Period.Basis + "."
			if data.Period.LastDate != "" {
				note += " Tanggal terakhir pada kelompok data: " + data.Period.LastDate + "."
			}
		}
		b.reportNote(item.Spec.Sheet, note)
		if len(data.Chart.Points) > 0 {
			b.analyticsChart(item.Spec.Sheet, item.Spec.Title, data.Chart, start, end)
		}
		if item.Spec.Appendix != "" {
			appendices[item.Spec.Appendix] = append(appendices[item.Spec.Appendix], item)
		}
	}
	keys := []string{}
	for key := range appendices {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, sheet := range keys {
		_, err := b.w.NewSheet(sheet)
		b.check(err)
		b.analyticsSource(sheet, appendices[sheet])
	}
}

func (b *mrbReport) analyticsSource(sheet string, items []mrbAnalyticsTable) {
	type sourceSection struct {
		item mrbAnalyticsTable
		cols []tableColumn
		rows [][]any
	}
	sections := []sourceSection{}
	widths := []float64{}
	lastRow := 5
	for _, item := range items {
		cols, rows := tableExportRows(item.Data)
		sections = append(sections, sourceSection{item, cols, rows})
		for len(widths) < len(cols) {
			widths = append(widths, 0)
		}
		for i, col := range cols {
			widths[i] = max(widths[i], mrbSourceColumnWidth(col))
		}
		lastRow += len(rows) + 5
	}
	b.widths[sheet] = widths
	end := mrbColName(len(widths) + 1)
	grid, zoom := true, 90.0
	b.check(b.w.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: &grid, ZoomScale: &zoom}))
	orientation, size, fitWidth, fitHeight := "landscape", 8, 1, 0
	b.check(b.w.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orientation, Size: &size, FitToWidth: &fitWidth, FitToHeight: &fitHeight}))
	b.check(b.w.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$B$2:$%s$%d", sheet, end, lastRow), Scope: sheet}))
	b.check(b.w.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{OddHeader: "&LRekap Capaian SNSU MRB&REdisi database", OddFooter: "&L&A&RHalaman &P / &N"}))
	stream, err := b.w.NewStreamWriter(sheet)
	b.check(err)
	if err != nil {
		return
	}
	// Stream widths and merges must be written before the first row; formatting
	// the normal worksheet after Flush does not update the stream XML.
	b.check(stream.SetColWidth(1, 1, 3))
	for i, width := range widths {
		b.check(stream.SetColWidth(i+2, i+2, width))
	}
	b.check(stream.MergeCell("B2", end+"2"))
	b.check(stream.MergeCell("B3", end+"3"))
	if b.streamed == nil {
		b.streamed = map[string]bool{}
	}
	b.streamed[sheet] = true
	nowrap := sheet == "Sumber Layanan"
	if nowrap && b.styles["source-nowrap"] == 0 {
		style, styleErr := b.w.GetStyle(b.styles["body"])
		b.check(styleErr)
		if styleErr != nil {
			return
		}
		style.Alignment.WrapText = false
		style.Alignment.Vertical = "center"
		id, styleErr := b.w.NewStyle(style)
		b.check(styleErr)
		b.styles["source-nowrap"] = id
	}
	write := func(row int, values []any, height float64) {
		b.check(stream.SetRow(fmt.Sprintf("B%d", row), values, excelize.RowOpts{Height: height}))
	}
	write(2, []any{excelize.Cell{StyleID: b.styles["title"], Value: strings.ToUpper(sheet) + " · MRB"}}, 23)
	write(3, []any{excelize.Cell{StyleID: b.styles["note"], Value: "Rincian data untuk grafik. Setiap bagian memiliki periode dan cara hitung sendiri. Isian kosong berarti datanya belum tersedia."}}, 26)
	r := 5
	for _, section := range sections {
		item, cols, rows := section.item, section.cols, section.rows
		sectionEnd := mrbColName(len(cols) + 1)
		b.check(stream.MergeCell(fmt.Sprintf("B%d", r), fmt.Sprintf("%s%d", sectionEnd, r)))
		write(r, []any{excelize.Cell{StyleID: b.styles["section"], Value: item.Spec.Title}}, 25)
		if sheet == "Sumber Aktivitas" {
			b.check(stream.MergeCell(fmt.Sprintf("B%d", r+1), fmt.Sprintf("%s%d", sectionEnd, r+1)))
			note := "Riwayat ekspor SPARTA; tidak dijumlahkan dengan bagian kegiatan yang terhubung ke sertifikat."
			if item.Data.Query.Get("view") == "validated" {
				note = "Kegiatan bertanggal yang terhubung ke sertifikat terbit 2026; satu sertifikat dapat memiliki beberapa kegiatan."
			}
			write(r+1, []any{excelize.Cell{StyleID: b.styles["note"], Value: note}}, 25)
			r++
		}
		headers := []any{}
		for _, col := range cols {
			headers = append(headers, excelize.Cell{StyleID: b.styles["header"], Value: col.Label})
		}
		write(r+1, headers, 44)
		for i, values := range rows {
			cells := []any{}
			for c, v := range values {
				style := b.styles["body"]
				if nowrap {
					style = b.styles["source-nowrap"]
				}
				if format := mrbNumberStyle(cols[c].Label, v); format != "" {
					style = b.styles[format]
				}
				if cols[c].Type == "currency" {
					style = b.styles["money"]
				}
				cells = append(cells, excelize.Cell{StyleID: style, Value: v})
			}
			height := max(28, mrbRowHeight(values, widths))
			if nowrap {
				height = 22
			}
			write(r+2+i, cells, height)
		}
		r += len(rows) + 4
	}
	b.check(stream.Flush())
	b.next[sheet] = r
}

func mrbSourceColumnWidth(col tableColumn) float64 {
	label := strings.ToLower(col.Label)
	switch {
	case label == "alasan" || strings.Contains(label, "alamat") || label == "parameter":
		return 65
	case strings.Contains(label, "nama") || strings.Contains(label, "pelanggan") || strings.Contains(label, "pemilik") || strings.Contains(label, "petugas"):
		return 38
	case strings.Contains(label, "alat") || strings.Contains(label, "layanan katalog"):
		return 36
	case strings.Contains(label, "id permohonan") || strings.Contains(label, "id aktivitas"):
		return 39
	case col.Type == "date":
		return 16
	case col.Type == "number" || col.Type == "currency":
		return 20
	case strings.Contains(label, "tahun"):
		return 12
	case label == "no. order":
		return 20
	case strings.Contains(label, "sertifikat"):
		return 30
	default:
		return 26
	}
}

func (b *mrbReport) reportNote(sheet, note string) {
	r := b.next[sheet] - 1
	end := mrbColName(len(b.widths[sheet]) + 1)
	b.cell(sheet, fmt.Sprintf("B%d", r), note)
	b.check(b.w.MergeCell(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("%s%d", end, r)))
	b.style(sheet, r, 2, len(b.widths[sheet])+1, "note")
	width := 0.0
	for _, value := range b.widths[sheet] {
		width += value
	}
	b.check(b.w.SetRowHeight(sheet, r, mrbRowHeight([]any{note}, []float64{width})))
}

func (b *mrbReport) analyticsChart(sheet, title string, data tableChart, start, end int) {
	series := []excelize.ChartSeries{}
	count := max(1, len(data.Series))
	for i := 0; i < count; i++ {
		col := mrbColName(i + 3)
		series = append(series, excelize.ChartSeries{Name: fmt.Sprintf("'%s'!$%s$%d", sheet, col, start-1), Categories: fmt.Sprintf("'%s'!$B$%d:$B$%d", sheet, start, end), Values: fmt.Sprintf("'%s'!$%s$%d:$%s$%d", sheet, col, start, col, end), Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{tableDonutColors[i%len(tableDonutColors)]}}})
	}
	kind := excelize.Bar
	if data.Type == "column" {
		kind = excelize.Col
	}
	if data.Type == "target" {
		kind = excelize.BarPercentStacked
	}
	if data.Type == "progress" {
		kind = excelize.BarStacked
	}
	if data.Type == "doughnut" {
		kind = excelize.Doughnut
	}
	r := b.next[sheet]
	chart := excelize.Chart{Type: kind, Series: series, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: title, Font: &excelize.Font{Family: "Calibri", Size: 12, Bold: true, Color: "000000"}}}}, Legend: excelize.ChartLegend{Position: "bottom", Font: &excelize.Font{Family: "Calibri", Size: 10, Color: "000000"}}, Dimension: excelize.ChartDimension{Width: 760, Height: 360}, XAxis: excelize.ChartAxis{Font: excelize.Font{Family: "Calibri", Size: 10, Color: "000000"}}, YAxis: excelize.ChartAxis{Font: excelize.Font{Family: "Calibri", Size: 10, Color: "000000"}}}
	if count == 1 && kind != excelize.Doughnut {
		chart.Legend.Position = "none"
	}
	if kind == excelize.Bar && len(data.Points) > 8 {
		chart.Dimension.Height = 480
		chart.XAxis.Font.Size = 9
		chart.YAxis.TickLabelSkip = 1
	}
	b.chart(sheet, fmt.Sprintf("B%d", r), r, &chart)
	b.next[sheet] = r + 22
}
