package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"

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
		add("Aktivitas Layanan", activityKinds[kind].Label+" · riwayat ekspor sumber", "view=activities&month=0&kind="+kind+"&chartId=activity-months", "Sumber Riwayat Aktivitas")
	}
	add("Aktivitas Layanan", "Revisi sertifikat menurut laboratorium", "view=validated&quarter=0&kind=revisi&group=Bidang&chartType=bar", "")
	for _, group := range []string{"Bidang", "Alasan", "Arah Perubahan", "Status Sertifikat", "Ketepatan Target"} {
		appendix := ""
		if group == "Bidang" {
			appendix = "Rincian Tenggat"
		}
		add("Tracking Tenggat", "Perubahan tenggat selesai · "+group, "view=deadlines&year=0&kind=target_selesai&group="+url.QueryEscape(group), appendix)
	}
	add("Tracking Tenggat", "Perubahan target terima alat", "view=deadlines&year=0&kind=target_terima_alat&group=Bidang", "Rincian Target Terima")
	return result
}

func (api *spartaAPI) fetchMRBAnalytics(r *http.Request) ([]mrbAnalyticsTable, error) {
	result := []mrbAnalyticsTable{}
	cohorts := map[string]*tableData{}
	for _, spec := range mrbAnalyticsSpecs() {
		request := r.Clone(context.WithValue(r.Context(), directorateScopeKey{}, "SNSU_MRB"))
		u := *r.URL
		request.URL = &u
		query, err := url.ParseQuery(spec.Query)
		if err != nil {
			return nil, err
		}
		query.Set("directorate", "mrb")
		request.URL.RawQuery = query.Encode()
		var data *tableData
		base, _ := url.ParseQuery(query.Encode())
		base.Del("group")
		base.Del("chartType")
		key := base.Encode()
		if cached := cohorts[key]; cached != nil {
			copyData := *cached
			data = &copyData
			data.Chart = buildTableChart(data, query.Get("group"))
			err = configureTableChart(data, query)
			if err == nil {
				configureExplorationChart(data, query)
			}
			data.Query = query
		} else {
			data, _, err = api.loadTable(request)
			if err == nil && (query.Get("view") == "services" || query.Get("view") == "recap" || query.Get("view") == "deadlines") {
				cohorts[key] = data
			}
		}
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
		b.cell(sheet, "B3", "SPARTA • periode dan grain mengikuti tiap tabel • kosong bukan nol")
	}
	for _, item := range tables {
		ensure(item.Spec.Sheet)
		data := item.Data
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
			rows = append(rows, []any{"Belum ada catatan pada kohort ini", nil})
		}
		start, end := b.table(item.Spec.Sheet, item.Spec.Title, headers, widths, rows)
		if data.Chart.Currency {
			for col := 3; col < 3+max(1, len(series)); col++ {
				b.money(item.Spec.Sheet, start, end, col)
			}
		}
		note := fmt.Sprintf("%d baris pembentuk • %s", len(data.Records), data.GrainNote)
		if note == fmt.Sprintf("%d baris pembentuk • ", len(data.Records)) {
			note = fmt.Sprintf("%d baris pembentuk pada sumber; periode dan grain mengikuti judul tabel.", len(data.Records))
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
		ensure(sheet)
		b.analyticsSource(sheet, appendices[sheet])
	}
	b.coverageMenu()
}

func (b *mrbReport) analyticsSource(sheet string, items []mrbAnalyticsTable) {
	stream, err := b.w.NewStreamWriter(sheet)
	b.check(err)
	if err != nil {
		return
	}
	write := func(row int, values []any, height float64) {
		b.check(stream.SetRow(fmt.Sprintf("B%d", row), values, excelize.RowOpts{Height: height}))
	}
	write(2, []any{excelize.Cell{StyleID: b.styles["title"], Value: strings.ToUpper(sheet) + " · MRB"}}, 23)
	write(3, []any{excelize.Cell{StyleID: b.styles["note"], Value: "Baris pembentuk dan identitas sumber • periode mengikuti setiap bagian • kosong bukan nol"}}, 26)
	r := 5
	for _, item := range items {
		cols, rows := tableExportRows(item.Data)
		widths := b.widths[sheet]
		for len(widths) < len(cols) {
			widths = append(widths, 24)
		}
		for i, col := range cols {
			if col.Label == "Alasan" || col.Label == "Alamat pelanggan (sumber)" {
				widths[i] = 60
			}
		}
		b.widths[sheet] = widths
		write(r, []any{excelize.Cell{StyleID: b.styles["section"], Value: item.Spec.Title}}, 23)
		headers := []any{}
		for _, col := range cols {
			headers = append(headers, excelize.Cell{StyleID: b.styles["header"], Value: col.Label})
		}
		write(r+1, headers, 42)
		for i, values := range rows {
			cells := []any{}
			for c, v := range values {
				style := b.styles["body"]
				if format := mrbNumberStyle(cols[c].Label, v); format != "" {
					style = b.styles[format]
				}
				if cols[c].Type == "currency" {
					style = b.styles["money"]
				}
				cells = append(cells, excelize.Cell{StyleID: style, Value: v})
			}
			write(r+2+i, cells, max(42, mrbRowHeight(values, widths)))
		}
		r += len(rows) + 4
	}
	b.check(stream.Flush())
	b.next[sheet] = r
	if len(items) == 1 && len(items[0].Data.Records) > 0 {
		b.check(b.w.AutoFilter(sheet, fmt.Sprintf("B6:%s%d", mrbColName(len(b.widths[sheet])+1), len(items[0].Data.Records)+6), nil))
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

func (b *mrbReport) coverageMenu() {
	sheet := "Cakupan Menu"
	_, err := b.w.NewSheet(sheet)
	b.check(err)
	b.cell(sheet, "B2", "CAKUPAN MENU DAN REKAP MRB")
	rows := [][]any{
		{"Scientific · CMC", "CMC Submission", "Stok dan profil per tahun; bukan pengajuan baru."},
		{"Scientific · Key Comparison", "ILC", "Catatan partisipasi dan status sumber."},
		{"Scientific · Peer Review", "Belum tersedia", "Tidak dibuat angka perkiraan."},
		{"Scientific · New Development", "Pengembangan", "Topik dan status rencana; bukan layanan pasti operasional."},
		{"Scientific · Recalibration", "Rekal", "Jadwal dan status sumber."},
		{"Scientific · SNSU Guideline", "Panduan SNSU", "Stok dan rencana review; bukan daftar seluruh berkas."},
		{"Scientific · Scientific Paper", "KTI", "Judul, penulis, tahun dan status."},
		{"Scientific · Dukungan SNI", "Dukungan SNI", "Rincian dukungan per lab."},
		{"QMS · Compliance", "Belum tersedia", "Belum ada hasil penilaian."},
		{"QMS · Human Resources", "SDM; Kompetensi SDM", "Snapshot sumber; cakupan rincian berbeda."},
		{"Services · Laboratorium", "Layanan SPARTA; Sertifikat SPARTA; Pelanggan SPARTA", "Per lab dapat difilter pada lampiran sumber. Olahan MRQ khusus Massa tetap tersedia melalui ekspor rincian pada halaman Laboratorium Massa."},
		{"Services · Certificate Issued", "Sertifikat; Rekap Rincian Sertifikat; Sertifikat SPARTA; Sumber Sertifikat", "Rekap pelaporan dan sertifikat database memiliki cutoff serta grain berbeda."},
		{"Services · Turnaround Time", "Sertifikat SPARTA; Tracking Tenggat; Rincian Tenggat", "Durasi dan pengesahan vs target snapshot; target lama–baru serta alasan perubahan. Bukan SLA resmi."},
		{"Services · Backlog Rate", "Layanan SPARTA; Sumber Layanan", "Jumlah dan umur antrean; denominator backlog rate resmi belum ada."},
		{"Services · Satisfaction Score", "Sertifikat SPARTA", "Tanggal survei tersedia; skor kepuasan belum tersedia."},
		{"Services · Certificate Accuracy", "Aktivitas Layanan; Sumber Aktivitas; Sumber Riwayat Aktivitas", "Revisi per lab dan triwulan; bukan persentase akurasi resmi."},
		{"Services · CRM", "Belum tersedia untuk MRB", "Certified Reference Material. Konfirmasi mentor: MRB/Biologi belum menjalankan CRM; layanan yang ada di TK/Kimia."},
		{"Services · Pelanggan & instansi", "Pelanggan SPARTA; Sumber Pelanggan; Sumber Lokasi", "Frekuensi, kontribusi tagihan, instansi dan provinsi. Peta adalah jumlah permohonan, bukan pelanggan unik."},
		{"Services · PT", "Layanan SPARTA; Sumber Layanan", "Pendaftaran dan bahan uji/skema; bukan jumlah peserta unik atau hasil uji."},
		{"Services · Operasional layanan", "Layanan SPARTA; Aktivitas Layanan; Sumber Layanan", "Permohonan dan aktivitas umum MRB. Rincian sublingkup Massa berada pada halaman lab."},
		{"Cooperation · Int'l Representation", "Belum tersedia", "Data perwakilan belum tersedia."},
		{"Cooperation · National Cooperation", "Cooperation", "Sumber baru menyebut Pusarpedal; rincian kegiatan belum tersedia."},
		{"Cooperation · Int'l Cooperation", "Cooperation", "Sumber baru menyebut UNIDO dan IAEA; rincian kegiatan belum tersedia."},
		{"Financial · Perjanjian Kinerja & IKU", "Renstra & IKU", "Target dan realisasi sumber; isian kosong tetap kosong."},
		{"Financial · Budget", "Rekap PNBP", "Anggaran bersumber PNBP; bukan keseluruhan anggaran direktorat."},
		{"Financial · PNBP", "Rekap PNBP; PNBP Per Lab", "Angka pelaporan; tagihan indikatif SPARTA tidak dianggap kas PNBP."},
		{"Financial · Grant", "Belum tersedia", "Data hibah belum tersedia."},
		{"Financial · Maintenance", "Pemeliharaan SARPRAS", "Status dan estimasi biaya; bukan realisasi pembayaran."},
	}
	b.table(sheet, "Pemetaan menu ke tabel laporan", []string{"Menu", "Sheet / status", "Cakupan dan batas data"}, []float64{38, 64, 80}, rows)
	b.cell(sheet, "B3", "Acuan Bu Dyah dipertahankan; tabel SPARTA melengkapi analisis menu. Ekspor rincian MRQ Massa tersedia terpisah di halaman lab.")
}
