package portal

import (
	"net/url"
	"sort"
	"strings"
)

type tablePeriod struct {
	Label         string   `json:"label"`
	Basis         string   `json:"basis"`
	Years         []string `json:"years"`
	FirstDate     string   `json:"firstDate,omitempty"`
	LastDate      string   `json:"lastDate,omitempty"`
	Cutoff        string   `json:"cutoff,omitempty"`
	SelectedYears []string `json:"selectedYears,omitempty"`
}

// Coverage is calculated before table filters and pagination. Recorded dates
// describe the imported cohort, not a claim that live SPARTA is up to date.
func configureTablePeriod(data *tableData, q url.Values) {
	prepareTableYearComparison(data, q)
	p := &tablePeriod{Basis: data.DateLabel}
	years := map[string]bool{}
	for _, row := range data.Records {
		p.observe(row, years)
	}
	p.describe(data, q, years)
}

func (p *tablePeriod) observe(row tableRow, years map[string]bool) {
	if day := tableDay(row.Date); day != "" {
		if p.FirstDate == "" || day < p.FirstDate {
			p.FirstDate = day
		}
		if day > p.LastDate {
			p.LastDate = day
		}
		years[day[:4]] = true
	}
	for _, label := range []string{"Tahun", "Tahun Sumber", "Tahun Survei"} {
		if y := row.Groups[label]; len(y) == 4 && y >= "1900" && y <= "2099" {
			years[y] = true
		}
	}
}

func (p *tablePeriod) describe(data *tableData, q url.Values, years map[string]bool) {
	list := []string{}
	for y := range years {
		list = append(list, y)
	}
	sort.Strings(list)
	p.Years = list
	year := q.Get("year")
	view, metric := q.Get("view"), q.Get("metric")
	switch {
	case view == "mrb" && (metric == "personnel" || metric == "gender" || metric == "education" || metric == "positions" || metric == "guidelines"):
		p.Label = "Stok pada laporan · tanggal pembaruan belum tersedia"
	case view == "mrb" && (metric == "cmc-count" || metric == "cmc-profile"):
		p.Label = "Stok CMC pada laporan"
	case view == "validated":
		if q.Get("kind") == "revisi" {
			p.Label = "Revisi menurut tanggal kejadian · pengesahan asal lintas tahun"
			p.Basis = "Tanggal aktivitas revisi; tanggal pengesahan sertifikat asal adalah dimensi terpisah"
			if year != "" && year != "0" {
				p.Label = "Revisi " + year + " · pengesahan asal lintas tahun"
			}
		} else {
			p.Label = "Kegiatan terkait sertifikat terbit 2026"
			if year != "" && year != "0" {
				p.Label = "Kejadian " + year + " · kohort sertifikat terbit 2026"
			}
		}
	case view == "sparta":
		p.Label = "Ekspor sertifikat 2026 · data parsial"
		if year != "" && year != "0" {
			p.Label = "Pengesahan " + year + " · kohort ekspor sertifikat 2026"
		}
	case year != "" && year != "0":
		p.Label = "Rekap " + year
		if year == "2026" {
			p.Label += " · periode berjalan"
		}
	default:
		p.Label = "Seluruh tahun yang tersedia"
	}
	if len(list) > 0 && view != "sparta" && !(len(list) == 1 && strings.HasSuffix(p.Label, list[0])) && (year == "" || year == "0" || strings.Contains(p.Label, "Stok CMC")) {
		p.Label += " · " + list[0]
		if len(list) > 1 {
			p.Label += "–" + list[len(list)-1]
		}
	}
	if view == "services" && metric == "queue" {
		p.Label = "Antrean pada snapshot · " + p.Label
		p.Basis = "Tahun pendaftaran; status mengikuti data tersimpan"
	}
	if view == "services" && metric == "operations" {
		p.Basis = "Tanggal tahap pada data layanan terpadu; satu order per tahap, bukan jumlah petugas. Tanggal kosong tidak dihitung sebagai kegiatan."
	}
	if view == "services" && metric == "service-standards" {
		p.Basis = "Tanggal pendaftaran SPARTA; target, realisasi dan status monitoring pada publikasi aktif. Cutoff bisnis belum terverifikasi."
		p.Label = "Tahun pendaftaran"
		if year != "" && year != "0" {
			p.Label += " " + year
		}
	}
	if isServiceTiming(q) {
		p.Label = serviceTimingYearBasis(q.Get("timing"))
		if year != "" && year != "0" {
			p.Label += " " + year
		}
		p.Basis = serviceTimingYearBasis(q.Get("timing")) + "; tanggal literal layanan terpadu. Hari kalender, bukan SLA resmi. Cutoff bisnis belum terverifikasi; bukan data live atau tahun penuh."
	}
	if view == "services" && metric == backlogV2Metric {
		p.Label = "Pendaftaran SPARTA"
		if year != "" && year != "0" {
			p.Label += " " + year
		}
		p.Basis = "Tahun tanggal daftar. Status mengikuti publikasi aktif yang aktif."
		if review := data.ServiceBacklogReview; review != nil && review.Source != nil {
			p.Cutoff = backlogDay(review.Source.DeclaredCutoff)
		}
	}
	if isOutcomeQuery(q) {
		p.Label = "Snapshot · tahun pendaftaran"
		if year != "" && year != "0" {
			p.Label += " " + year
		} else if len(list) > 0 {
			p.Label += " " + strings.Join([]string{list[0], list[len(list)-1]}, "–")
		}
		p.Basis = "Tanggal daftar; status pada snapshot. Cutoff resmi belum tersedia, bukan tahun lengkap."
	}
	if view == "deadlines" || view == "delays" {
		basis := "tahun tanggal perubahan"
		if view == "delays" {
			basis = "tahun pengesahan terakhir"
		}
		p.Label = "Snapshot tersimpan · " + basis
		if year != "" && year != "0" {
			p.Label += " " + year
		} else if len(list) > 0 {
			p.Label += " " + list[0]
			if len(list) > 1 {
				p.Label += "–" + list[len(list)-1]
			}
		}
		p.Basis = data.DateLabel + "; hari kalender. Cutoff resmi belum tersedia, bukan data live atau tahun penuh."
	}
	if view == "mrb" && (metric == "pnbp" || metric == "pnbp-monthly" || metric == "pnbp-quarterly") && years["2026"] {
		p.Basis = "Laporan PNBP 2026 sampai 6 Agustus; bukan tahun penuh"
	}
	if view == "mrb" && metric == "pnbp-quarterly" {
		p.Cutoff = "2026-08-06"
		p.Basis = "Sel laporan bulanan MRB; laporan 2026 sampai 6 Agustus. Sel kosong dan teks minus belum terkonfirmasi; jumlah parsial bukan realisasi triwulan lengkap."
	}
	if view == "mrb" && isPNBPMetric(metric) && (data.ReportingDirectorate == "SNSU_TK" || data.ReportingDirectorate == "SNSU") {
		p.Cutoff = ""
		p.Basis = pnbpReportingNote(data.ReportingDirectorate)
	}
	if view == "mrb" && (metric == "maintenance" || metric == "maintenance-estimates" || metric == "budget") {
		p.Basis = "Rekap tahunan; rincian bulanan dan cutoff resmi belum tersedia"
	}
	data.Period = p
	if raw := q.Get("years"); raw != "" && raw != "0" {
		p.SelectedYears = strings.Split(raw, ",")
		sort.Strings(p.SelectedYears)
		p.Label = "Tahun terpilih · " + strings.Join(p.SelectedYears, ", ")
	}
}

func configureTableMeaning(data *tableData, q url.Values) {
	if data.Chart.Currency {
		return
	}
	label := ""
	switch q.Get("view") {
	case "history", "sparta":
		label = "Jumlah sertifikat"
	case "deadlines":
		label = "Jumlah kejadian perubahan target"
		if q.Get("direction") == "postponed" {
			label = "Jumlah kejadian pengunduran target"
		}
	case "delays":
		label = "Jumlah alat terlambat"
	case "survey":
		label = "Jumlah isian survei"
		if q.Get("metric") == "scores" {
			label = "Rata-rata skor (1–4)"
		}
		if q.Get("metric") == "answers" {
			label = "Jumlah jawaban"
		}
	case "services":
		label = "Jumlah permohonan layanan"
		switch q.Get("metric") {
		case serviceTimingMetric:
			label = "Order"
		case "service-standards":
			label = "Jumlah order"
		case backlogV2Metric:
			label = "Jumlah pendaftaran"
		case "up":
			label = "Jumlah pendaftaran UP"
		case "queue":
			label = "Jumlah alat dalam antrean"
		case "measurement":
			label = "Jumlah alat dengan tanggal pengukuran"
		case "locations":
			label = "Jumlah permohonan kalibrasi"
		case "request-outcomes":
			label = "Jumlah pendaftaran"
		case "materials":
			label = "Jumlah rincian pesanan bahan acuan"
		}
	case "recap":
		label = "Jumlah sertifikat"
		if q.Get("metric") == "frequency" || q.Get("metric") == "contribution" || q.Get("metric") == "customers" {
			label = "Jumlah pelanggan per tahun"
		}
	case "activities", "validated":
		label = "Jumlah catatan kegiatan"
		if isServiceRevisionSource(q) {
			label = "Jumlah kejadian revisi"
		}
	}
	if label != "" {
		data.Chart.ValueLabel = label
	}
}
