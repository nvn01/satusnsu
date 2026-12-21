package portal

import (
	"net/url"
	"sort"
	"strings"
)

func tableInsightMetrics(data *tableData, q url.Values) []tableMetric {
	if isServiceTiming(q) {
		return serviceTimingMetrics(data, q)
	}
	if isCustomerMetric(q.Get("metric")) {
		return customerTableMetrics(data, q)
	}
	if isOutcomeQuery(q) {
		return outcomeMetrics(data)
	}
	view, metric := q.Get("view"), q.Get("metric")
	metrics := []tableMetric{}
	add := func(label string, value float64) { metrics = append(metrics, tableMetric{Label: label, Value: value}) }
	rows := func(label, value string) float64 {
		n := 0.0
		for _, row := range data.Records {
			if tableFacetValue(data, row, label) == value {
				n++
			}
		}
		return n
	}
	addOrders := func(unique bool) {
		if !containsTableLabel(data.Groups, "Jenis Order") {
			return
		}
		for _, kind := range []string{"Eksternal (E)", "Internal (I)", "Belum terklasifikasi"} {
			n := 0.0
			orders := map[string]bool{}
			for _, row := range data.Records {
				if tableFacetValue(data, row, "Jenis Order") != kind {
					continue
				}
				n++
				if order := strings.TrimSpace(tableFacetValue(data, row, "No. Order")); order != "" && order != "–" {
					orders[strings.ToUpper(order)] = true
				}
			}
			label := "Permohonan " + strings.ToLower(kind[:1]) + kind[1:]
			if unique {
				n = float64(len(orders))
				label = "Order " + strings.ToLower(kind[:1]) + kind[1:]
			}
			if kind == "Belum terklasifikasi" && n == 0 {
				continue
			}
			add(label, n)
		}
	}
	addMedian := func(label, column string) {
		values := insightNumbers(data, column)
		if len(values) == 0 {
			return
		}
		sort.Float64s(values)
		n := len(values)
		median := values[n/2]
		if n%2 == 0 {
			median = (values[n/2-1] + values[n/2]) / 2
		}
		metrics = append(metrics, tableMetric{Label: label, Value: median, Unit: "hari"})
	}
	addAmount := func(column string) {
		values := insightNumbers(data, column)
		if len(values) == 0 {
			return
		}
		sum := 0.0
		for _, value := range values {
			sum += value
		}
		metrics = append(metrics, tableMetric{Label: "Nilai tagihan", Value: sum, Unit: "IDR"})
	}
	switch view {
	case "survey":
		if metric == "comments" || metric == "topics" {
			add("Masukan berbeda", float64(insightDistinct(data, "ID Masukan")))
			add("Isian dengan komentar", float64(insightDistinct(data, "ID Survei")))
			addOrders(true)
			add("Laboratorium", float64(insightDistinct(data, "Bidang")))
			break
		}
		add("Isian survei", float64(insightDistinct(data, "ID Survei")))
		if metric == "scores" {
			valid, missing, invalid := 0, 0, 0
			for _, score := range data.Chart.Scores {
				valid += score.Valid
				missing += score.Missing
				invalid += score.Invalid
			}
			add("Jawaban valid 1–4", float64(valid))
			add("Jawaban kosong", float64(missing))
			add("Jawaban di luar skala", float64(invalid))
			break
		}
		addOrders(true)
		if metric == "answers" {
			answerLabel := map[string]string{"p9": "Jawaban P1–P9", "p10": "Jawaban P1–P10", "p19": "Jawaban P1–P19"}[q.Get("form")]
			if answerLabel == "" {
				answerLabel = "Jawaban P1–P9"
			}
			add(answerLabel, float64(len(data.Records)))
			add("Jawaban nilai 1–2", rows("Nilai Jawaban", "1")+rows("Nilai Jawaban", "2"))
			add("Jawaban nilai 3–4", rows("Nilai Jawaban", "3")+rows("Nilai Jawaban", "4"))
			if n := float64(len(data.Records)) - rows("Nilai Jawaban", "1") - rows("Nilai Jawaban", "2") - rows("Nilai Jawaban", "3") - rows("Nilai Jawaban", "4"); n > 0 {
				add("Jawaban lain / belum diisi", n)
			}
		}
	case "deadlines":
		if q.Get("direction") == "postponed" {
			add("Kejadian pengunduran target", float64(len(data.Records)))
			add("Alat terdampak", float64(insightDistinct(data, "ID Permohonan")))
			add("Alasan belum rinci", rows("Kelengkapan Alasan", "Alasan belum rinci"))
			add("Alasan umum", rows("Kelengkapan Alasan", "Alasan umum"))
			break
		}
		add("Kejadian perubahan tenggat", float64(len(data.Records)))
		addOrders(true)
		add("Alat terdampak", float64(insightDistinct(data, "ID Permohonan")))
		add("Perubahan dimundurkan", rows("Arah Perubahan", "Dimundurkan"))
		add("Perubahan dimajukan", rows("Arah Perubahan", "Dimajukan"))
	case "delays":
		add("Alat terlambat", float64(len(data.Records)))
		addOrders(true)
		addMedian("Median keterlambatan", "Keterlambatan (hari)")
		late := 0.0
		for _, n := range insightNumbers(data, "Keterlambatan (hari)") {
			if n > 30 {
				late++
			}
		}
		add("Terlambat lebih dari 30 hari", late)
	case "services":
		if metric == backlogV2Metric {
			add("Pendaftaran V2", float64(len(data.Records)))
			add(backlogProcess, rows(backlogStatusGroup, backlogProcess))
			add(backlogSigned, rows(backlogStatusGroup, backlogSigned))
			addMedian("Median umur", backlogAgeColumn)
			return metrics
		}
		if metric == "service-standards" {
			review := summarizeServiceStandards(data)
			add("Order sesuai filter", float64(review.Orders))
			add("Memiliki tahap terlambat", float64(review.Delay.LateOrders))
			add("Memiliki perubahan target", float64(review.Delay.TargetChangedOrders))
			return metrics
		}
		label := map[string]string{"queue": "Alat dalam antrean", "measurement": "Alat dengan tanggal pengukuran", "locations": "Permohonan kalibrasi", "up": "Pendaftaran uji profisiensi", "materials": "Rincian pesanan bahan acuan"}[metric]
		if label == "" {
			label = "Permohonan layanan"
		}
		add(label, float64(len(data.Records)))
		if metric != "materials" {
			addOrders(false)
		}
		switch metric {
		case "queue":
			old := 0.0
			for _, n := range insightNumbers(data, "Umur Permohonan (hari)") {
				if n > 90 {
					old++
				}
			}
			add("Menunggu lebih dari 90 hari", old)
		case "measurement":
			addMedian("Median lama pengukuran", "Lama Pengukuran (hari)")
		case "locations":
			add("Permohonan insitu", rows("Penanda Insitu", "Insitu"))
			add("Lokasi belum terpetakan", rows("Provinsi", "Belum terpetakan"))
		case "requests", "":
			add("Masih diproses", rows("Status Analitik", requestStatusNames["diproses"]))
			add("Bersertifikat", rows("Status Analitik", requestStatusNames["bersertifikat"]))
		case "materials":
			addAmount("Nilai Tagihan")
		}
	case "recap":
		if metric == "frequency" || metric == "contribution" || metric == "customers" {
			add("Pelanggan per tahun", float64(len(data.Records)))
			total, repeated := 0.0, 0.0
			for _, n := range insightNumbers(data, "Jumlah Sertifikat") {
				total += n
				if n >= 2 {
					repeated++
				}
			}
			add("Sertifikat tercakup", total)
			add("Pelanggan berulang per tahun", repeated)
		} else {
			add("Sertifikat eksternal", float64(len(data.Records)))
			add("Nama pelanggan", float64(insightDistinct(data, "Nama Pemilik")))
		}
		addAmount("Nilai Tagihan")
	case "history":
		relations := map[string]int{}
		for _, row := range data.Records {
			relations[tableFacetValue(data, row, "Jenis Pelanggan")]++
		}
		return historyMetrics(len(data.Records), relations)
	case "sparta":
		add("Sertifikat disahkan", float64(len(data.Records)))
		addOrders(true)
		switch q.Get("chartId") {
		case "sparta-duration":
			addMedian("Median daftar sampai pengesahan", "Durasi (hari)")
		case "sparta-target":
			add("Sertifikat sesuai target", rows("Kepatuhan target", "Sesuai target"))
			add("Sertifikat melewati target", rows("Kepatuhan target", "Melewati target"))
		case "sparta-survey":
			add("Survei terisi", rows("Kelengkapan survei", "Terisi"))
			add("Survei belum terisi", rows("Kelengkapan survei", "Belum terisi"))
		default:
			add("Kantor pelanggan", float64(insightDistinct(data, "Kantor Pelanggan")))
		}
	case "activities", "validated", "mrq":
		label := map[string]string{"pelaksana": "Kegiatan pelaksana", "penyelia": "Kegiatan penyelia", "revisi": "Revisi sertifikat", "billing": "Catatan penagihan"}[q.Get("kind")]
		if label == "" {
			label = map[string]string{"requests": "Permohonan alat", "certificates": "Sertifikat disahkan", "pnbp": "Tagihan bertanggal bayar", "executor": "Kegiatan pelaksana", "supervisor": "Kegiatan penyelia"}[metric]
		}
		if label == "" {
			label = "Kegiatan layanan"
		}
		add(label, float64(len(data.Records)))
		if view == "validated" && q.Get("kind") == "revisi" {
			add("Sertifikat unik direvisi", float64(insightDistinct(data, "No. Sertifikat")))
			add("Pengesahan asal belum diketahui", rows("Tahun Pengesahan Asal", "Belum diketahui"))
		}
		addOrders(true)
		for _, col := range []string{"Nama Petugas", "Nama Pelaksana", "Nama Penyelia"} {
			if n := insightDistinct(data, col); n > 0 {
				add("Petugas", float64(n))
				break
			}
		}
		for _, column := range data.Columns {
			if column.Type == "currency" {
				addAmount(column.Label)
				break
			}
		}
	default:
		return tableMetrics(data)
	}
	return metrics
}

func insightNumbers(data *tableData, label string) []float64 {
	values := []float64{}
	for i, col := range data.Columns {
		if col.Label != label {
			continue
		}
		for _, row := range data.Records {
			if i < len(row.Cells) && row.Cells[i] != nil && textValue(row.Cells[i]) != "" {
				values = append(values, tableNumber(row.Cells[i]))
			}
		}
	}
	return values
}

func insightDistinct(data *tableData, label string) int {
	values := map[string]bool{}
	for _, row := range data.Records {
		if value := tableFacetValue(data, row, label); value != "" && value != "–" && value != "Tidak tercatat" {
			values[value] = true
		}
	}
	return len(values)
}

func mrbInsightMetrics(data *tableData, plot *mrbPlot) []tableMetric {
	series, years := map[string]float64{}, map[string]float64{}
	missing := 0.0
	for _, row := range data.Records {
		if row.Cells[4] == nil {
			missing++
			continue
		}
		n := tableNumber(row.Cells[4])
		series[row.Groups["Seri"]] += n
		years[row.Groups["Tahun Sumber"]] += n
	}
	metrics := []tableMetric{}
	add := func(label string, n float64, unit string) {
		metrics = append(metrics, tableMetric{Label: label, Value: n, Unit: unit})
	}
	switch plot.ID {
	case "iku":
		add("Indikator", float64(insightDistinct(data, "Kategori")), "")
		met, below := 0.0, 0.0
		for _, n := range insightNumbers(data, "Nilai") {
			if n >= 100 {
				met++
			} else {
				below++
			}
		}
		add("Indikator-periode mencapai target", met, "")
		add("Indikator-periode di bawah target", below, "")
		add("Indikator-periode belum diisi", missing, "")
	case "pnbp", "budget":
		// The latest selected year is useful; adding targets and achievements
		// together or treating a multi-year sum as an annual budget is not.
		latest := ""
		for _, row := range data.Records {
			if y := row.Groups["Tahun Sumber"]; y > latest {
				latest = y
			}
		}
		values, present := map[string]float64{}, map[string]bool{}
		for _, row := range data.Records {
			if row.Groups["Tahun Sumber"] == latest && row.Cells[4] != nil {
				s := row.Groups["Seri"]
				values[s] += tableNumber(row.Cells[4])
				present[s] = true
			}
		}
		labels := []string{"Target", "Capaian"}
		if plot.ID == "budget" {
			labels = []string{"Pagu", "Penggunaan"}
		}
		for _, label := range labels {
			if present[label] {
				add(label+" "+latest, values[label], "IDR")
			}
		}
	case "cmc-profile", "pnbp-monthly", "pnbp-quarterly":
		labels := []string{}
		for label := range years {
			labels = append(labels, label)
		}
		sort.Strings(labels)
		for _, year := range labels {
			label := "CMC " + year
			if plot.ID == "pnbp-monthly" || plot.ID == "pnbp-quarterly" {
				label = "PNBP diketahui " + year + " (dapat parsial)"
			}
			add(label, years[year], plot.Unit)
		}
	case "maintenance-estimates":
		add("Pekerjaan pemeliharaan", float64(len(data.Records)), "")
		if known := float64(len(data.Records)) - missing; known > 0 {
			total := 0.0
			for _, n := range series {
				total += n
			}
			add("Estimasi diketahui", total, "IDR")
		} else {
			// No observations is not an observed Rp 0. Keep the distinction on
			// filtered detail pages and in the export's summary as well.
			add("Estimasi terisi", 0, "")
		}
		if n := insightDistinct(data, "Laboratorium"); n > 1 {
			add("Kelompok pada sumber", float64(n), "")
		}
	default:
		total := 0.0
		for _, n := range series {
			total += n
		}
		labels := map[string]string{"personnel": "Jumlah personel", "gender": "Jumlah personel", "education": "Personel menurut pendidikan", "positions": "Personel dalam rincian jabatan", "training": "Program kompetensi", "certificates": "Sertifikat dilaporkan", "cmc-count": "CMC dilaporkan", "ilc": "Partisipasi ILC", "development": "Topik pengembangan", "recalibration": "Alat pada kegiatan rekalibrasi", "guidelines": "Panduan diterbitkan", "papers": "Judul karya ilmiah", "sni": "Dukungan SNI", "maintenance": "Pekerjaan pemeliharaan", "maintenance-estimates": "Estimasi biaya"}
		add(labels[plot.ID], total, plot.Unit)
		if plot.ID == "gender" || plot.ID == "development" || plot.ID == "recalibration" || plot.ID == "maintenance" {
			labels := []string{}
			for label := range series {
				labels = append(labels, label)
			}
			sort.Strings(labels)
			for _, label := range labels {
				if len(metrics) < 5 {
					add(label, series[label], plot.Unit)
				}
			}
		}
		if n := insightDistinct(data, "Laboratorium"); n > 1 {
			add("Tim/laboratorium tercakup", float64(n), "")
		}
	}
	if missing > 0 && plot.ID != "iku" && len(metrics) < 6 {
		add("Nilai belum diisi", missing, "")
	}
	return metrics
}

func historyMetrics(total int, relations map[string]int) []tableMetric {
	metrics := []tableMetric{
		{Label: "Sertifikat disahkan", Value: float64(total)},
		{Label: "Sertifikat eksternal", Value: float64(relations["Eksternal"])},
		{Label: "Sertifikat internal/antar lab", Value: float64(relations["Internal/antar lab"])},
	}
	if n := relations["Tidak diketahui"]; n > 0 {
		metrics = append(metrics, tableMetric{Label: "Jenis pelanggan belum diketahui", Value: float64(n)})
	}
	return metrics
}
