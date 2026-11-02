package portal

import (
	"fmt"
	"strings"
)

type pnbpReportingLab struct {
	Column, Name string
}

func isPNBPMetric(metric string) bool {
	return metric == "pnbp" || metric == "pnbp-monthly" || metric == "pnbp-quarterly"
}

func pnbpReportingCode(scope string) string {
	if scope == "SNSU_MRB" || scope == "SNSU_TK" {
		return scope
	}
	return "SNSU"
}

func pnbpReportingLabel(scope string) string {
	switch scope {
	case "SNSU_MRB":
		return "SNSU MRB"
	case "SNSU_TK":
		return "SNSU TK"
	default:
		return "seluruh SNSU"
	}
}

func pnbpReportingLabs(scope string) []pnbpReportingLab {
	mrb := []pnbpReportingLab{{"C", "Akustik dan Vibrasi"}, {"D", "Massa"}, {"E", "Panjang"}, {"F", "Biologi"}, {"G", "Radiasi Pengion"}}
	tk := []pnbpReportingLab{{"I", "Kelistrikan"}, {"J", "Fotometri dan Radiometri"}, {"K", "Suhu"}, {"L", "Waktu dan Frekuensi"}, {"M", "Kimia"}}
	switch scope {
	case "SNSU_MRB":
		return mrb
	case "SNSU_TK":
		return tk
	default:
		return append(mrb, tk...)
	}
}

func pnbpReportingNote(scope string) string {
	note := "Nilai berasal dari sel laporan, bukan tagihan SPARTA atau pembagian target tahunan. Sel kosong dan teks minus belum terkonfirmasi, sedangkan angka nol tetap nol."
	if scope == "SNSU_MRB" {
		return note + " Laporan MRB2026 sampai6Agustus; nilai parsial bukan realisasi satu periode lengkap."
	}
	return note + " Cutoff resmi khusus TK belum tercatat. Catatan bersama pada Rekap PNBP!K17 berbunyi 'Per 6 Agustus', tanpa penetapan cutoff khusus TK. Rekap tahunan TK dan sel TOTAL samping berbeda dari penjumlahan bulanan; keduanya tetap dibedakan."
}

// Only the selected directorate's original monetary cells accompany a forming
// observation. A whole source row must not disclose the other directorate's
// finance values merely because both were placed in the same workbook row.
func pnbpSourceCells(source mrbSourceRow, scope string) map[string]any {
	allowed := map[string]bool{"A": true, "B": true}
	if source.Sheet == "PNBP Per Lab" {
		for _, lab := range pnbpReportingLabs(scope) {
			allowed[lab.Column] = true
		}
	} else if source.Sheet == "Rekap PNBP" {
		if scope != "SNSU_TK" {
			allowed["C"], allowed["D"] = true, true
		}
		if scope != "SNSU_MRB" {
			allowed["G"], allowed["H"] = true, true
		}
	}
	cells := map[string]any{}
	for col, value := range source.Cells {
		if allowed[col] {
			cells[col] = value
		}
	}
	return cells
}

func buildScopedPNBPPlot(book mrbBook, metric, scope string) mrbPlot {
	if metric == "pnbp" {
		return buildScopedPNBPAnnual(book, scope)
	}
	quarterly := metric == "pnbp-quarterly"
	period, chart := "bulan", "line"
	if quarterly {
		period, chart = "triwulan", "grouped-column"
	}
	plot := mrbNewPlot(metric, "PNBP pelaporan "+pnbpReportingLabel(scope)+" per "+period+" · 2025–2026", chart, pnbpReportingNote(scope), "IDR")
	plot.SourceLabel = "Rekap Excel pelaporan SNSU · " + pnbpReportingLabel(scope) + " · tersimpan di database"
	plot.GrainNote = "Satu baris adalah satu sel laboratorium-bulan pada PNBP Per Lab. Tahun, sel asli, nilai nol dan nilai belum tersedia dipertahankan."
	for month := 0; month < 12; month++ {
		for yi, start := range []int{6, 28} {
			row, year := start+month, fmt.Sprint(2025+yi)
			category := mrbString(book["PNBP Per Lab"][row], "B")
			if quarterly {
				category = fmt.Sprintf("TW %d", month/3+1)
			}
			for _, lab := range pnbpReportingLabs(scope) {
				status, value := "Nilai dilaporkan", pnbpQuarterCell(book, row, lab.Column)
				if value == nil {
					status = "Sel kosong / nilai belum terkonfirmasi"
				}
				plot.add(book, "PNBP Per Lab", row, lab.Column, category, year, year, lab.Name, "IDR", value, status, mrbString(book["PNBP Per Lab"][row], "B"))
			}
		}
	}
	mrbFinishPlot(&plot)
	return plot
}

func buildScopedPNBPAnnual(book mrbBook, scope string) mrbPlot {
	plot := mrbNewPlot("pnbp", "PNBP dilaporkan "+pnbpReportingLabel(scope)+" · target dan capaian", "grouped-column", pnbpReportingNote(scope)+" Angka tahunan mengikuti Rekap PNBP; penjumlahan bulan tidak menggantikan nilai tahunan yang berbeda atau belum diisi. Gabungan tahunan memerlukan kedua sel direktorat terisi.", "IDR")
	plot.SourceLabel = "Rekap Excel pelaporan SNSU · " + pnbpReportingLabel(scope) + " · tersimpan di database"
	plot.GrainNote = "Baris target/capaian tahunan memakai sel Rekap PNBP yang terpisah dari sel laboratorium-bulan. Gabungan hanya bernilai jika kedua direktorat menyediakan angka."
	for row := 7; row <= 11; row++ {
		year := mrbString(book["Rekap PNBP"][row], "B")
		for i, series := range []string{"Target", "Capaian"} {
			columns := []string{}
			if scope != "SNSU_TK" {
				columns = append(columns, []string{"C", "D"}[i])
			}
			if scope != "SNSU_MRB" {
				columns = append(columns, []string{"G", "H"}[i])
			}
			var value *float64
			sum, complete := 0.0, true
			cells := []string{}
			for _, col := range columns {
				ref := fmt.Sprintf("%s%d", col, row)
				cells = append(cells, ref)
				raw := strings.TrimSpace(textValue(book["Rekap PNBP"][row].Cells[col]))
				n := book.number("Rekap PNBP", ref)
				if raw == "" || raw == "-" || strings.Join(strings.Fields(raw), " ") == "Rp -" || n == nil {
					complete = false
					continue
				}
				sum += *n
			}
			status := "Nilai tahunan dilaporkan; berbeda grain dari rekap bulanan"
			if complete {
				value = mrbPointer(sum)
			} else {
				status = "Nilai tahunan belum lengkap; tidak diganti dari penjumlahan bulan"
			}
			source, ok := book["Rekap PNBP"][row]
			if ok {
				plot.Observations = append(plot.Observations, mrbObservation{ID: source.ID + ":pnbp:" + series + ":" + pnbpReportingCode(scope), Sheet: source.Sheet, Row: row, Cell: strings.Join(cells, " + "), Category: year, Series: series, Year: year, Lab: pnbpReportingLabel(scope), Value: value, Unit: "IDR", Status: status, Subject: "PNBP tahunan dilaporkan", Source: source})
			}
		}
	}
	mrbFinishPlot(&plot)
	return plot
}
