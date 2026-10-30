package portal

import (
	"fmt"
	"mime"
	"net/http"
	"sort"

	"github.com/xuri/excelize/v2"
)

func (api *spartaAPI) customerCMCExport(w http.ResponseWriter, r *http.Request) {
	_, labs, err := api.customerCMCAccess(r)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	items, catalog, err := api.customerCMCLoad(r, labs)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	categories := []string{"VERIFIED", "PARTIAL", "INSUFFICIENT", "CONFIRMED_GAP", "UNREVIEWED", "STALE"}
	labels := map[string]string{"VERIFIED": "Tercakup terverifikasi", "PARTIAL": "Sebagian tercakup", "INSUFFICIENT": "Belum dapat dinilai", "CONFIRMED_GAP": "Celah terkonfirmasi", "UNREVIEWED": "Belum ditinjau", "STALE": "Sumber berubah; tinjau ulang"}
	counts := map[string]int{}
	groups := map[string]map[string]int{}
	names := map[string][]string{}
	reviewed := 0
	for _, item := range items {
		counts[item.Category]++
		if item.Category != "UNREVIEWED" && item.Category != "STALE" {
			reviewed++
		}
		key := item.Source.LaboratoryID + ":" + item.Source.Subscope
		if groups[key] == nil {
			groups[key] = map[string]int{}
			names[key] = []string{item.Source.LabName, item.Source.Subscope}
		}
		groups[key][item.Category]++
	}
	book := excelize.NewFile()
	defer book.Close()
	if err = book.SetSheetName("Sheet1", "Ringkasan"); err != nil {
		customerCMCErr(w, err)
		return
	}
	if _, err = book.NewSheet("Sublingkup"); err != nil {
		customerCMCErr(w, err)
		return
	}
	if _, err = book.NewSheet("Keterangan"); err != nil {
		customerCMCErr(w, err)
		return
	}
	if _, err = book.NewSheet("Pencocokan Awal"); err != nil {
		customerCMCErr(w, err)
		return
	}
	write := func(sheet string, row int, values []any) error {
		cell := fmt.Sprintf("A%d", row)
		return book.SetSheetRow(sheet, cell, &values)
	}
	if err = write("Ringkasan", 1, []any{"Kategori", "Permohonan"}); err != nil {
		customerCMCErr(w, err)
		return
	}
	for i, key := range categories {
		if err = write("Ringkasan", i+2, []any{labels[key], counts[key]}); err != nil {
			customerCMCErr(w, err)
			return
		}
	}
	if err = write("Sublingkup", 1, []any{"Lab", "Sublingkup", "Terverifikasi", "Sebagian", "Belum dapat dinilai", "Celah terkonfirmasi", "Belum ditinjau", "Sumber berubah"}); err != nil {
		customerCMCErr(w, err)
		return
	}
	keys := []string{}
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for i, key := range keys {
		row := []any{names[key][0], names[key][1]}
		for _, category := range categories {
			row = append(row, groups[key][category])
		}
		if err = write("Sublingkup", i+2, row); err != nil {
			customerCMCErr(w, err)
			return
		}
	}
	retrieval := customerCMCCandidateSummary(items)
	if err = write("Pencocokan Awal", 1, []any{"Lab", "Besaran dari sumber", "Permohonan", "Ada kandidat sebesaran", "Belum ada pada snapshot", "Snapshot CMC lab belum tersedia", "Besaran perlu dipetakan", "Tanggal perlu dilengkapi"}); err != nil {
		customerCMCErr(w, err)
		return
	}
	for i, group := range retrieval.ByQuantity {
		if err = write("Pencocokan Awal", i+2, []any{group.LabName, group.Label, group.Total, group.Counts["CANDIDATES"], group.Counts["NO_CANDIDATE"], group.Counts["NO_CATALOG"], group.Counts["UNCLASSIFIED"], group.Counts["DATE_UNKNOWN"]}); err != nil {
			customerCMCErr(w, err)
			return
		}
	}
	notes := []string{
		fmt.Sprintf("Jumlah permohonan unik: %d; sudah direview pada sumber yang sama: %d; CMC published pada lingkup snapshot: %d.", len(items), reviewed, len(catalog)),
		"Periode menggunakan tanggal daftar permohonan kalibrasi, bukan tanggal review. Ekspor mengikuti cakupan akun dan filter.",
		"Terverifikasi dibaca terhadap permohonan yang sudah direview; belum ditinjau dan sumber berubah tetap bagian dari seluruh permohonan.",
		"Tidak ada pasangan otomatis bukan bukti ketidakmampuan lab. Penilaian rentang, satuan, kondisi, ketidakpastian dan pengakuan memerlukan review teknis.",
		"Perubahan sumber permohonan atau katalog CMC mengharuskan tinjauan ulang. Snapshot KCDB tidak membuktikan inventaris semua direktorat lengkap.",
		retrieval.Basis,
		"Kandidat hanya memakai lab, besaran dari teks parameter/nama katalog, dan tanggal publikasi tidak setelah tanggal layanan. Kesetaraan alat, rentang, satuan, metode, kondisi dan ketidakpastian belum dinilai. Tidak ada kandidat bukan celah terkonfirmasi.",
	}
	for i, note := range notes {
		if err = book.SetCellStr("Keterangan", fmt.Sprintf("A%d", i+1), note); err != nil {
			customerCMCErr(w, err)
			return
		}
	}
	_ = book.SetColWidth("Ringkasan", "A", "A", 38)
	_ = book.SetColWidth("Ringkasan", "B", "B", 18)
	_ = book.SetColWidth("Sublingkup", "A", "B", 30)
	_ = book.SetColWidth("Sublingkup", "C", "H", 22)
	_ = book.SetColWidth("Keterangan", "A", "A", 115)
	_ = book.SetColWidth("Pencocokan Awal", "A", "B", 32)
	_ = book.SetColWidth("Pencocokan Awal", "C", "H", 25)
	buffer, err := book.WriteToBuffer()
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "cakupan-layanan-cmc.xlsx"}))
	_, _ = w.Write(buffer.Bytes())
}
