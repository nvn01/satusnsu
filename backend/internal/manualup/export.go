package manualup

import (
	"net/http"

	"github.com/xuri/excelize/v2"
)

func (api *API) export(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	rows, _, e := api.readRecords(r, a, 5000)
	if e != nil {
		respondError(w, e)
		return
	}
	book := excelize.NewFile()
	defer book.Close()
	sheet := "UP manual"
	if e = book.SetSheetName("Sheet1", sheet); e != nil {
		respondError(w, e)
		return
	}
	headers := []any{"ID", "Laboratorium", "Identitas sumber", "Tahun pencatatan", "Nomor order", "Skema", "Pelanggan", "Jenis pelanggan", "Tanggal daftar", "Nomor sertifikat", "Tanggal pengesahan", "Tagihan rupiah", "Tanggal bayar sumber", "Referensi", "URL sumber", "Catatan", "Ditarik", "Versi", "Tinjauan", "Konflik identitas", "Kontribusi ditinjau tersedia"}
	if e = book.SetSheetRow(sheet, "A1", &headers); e != nil {
		respondError(w, e)
		return
	}
	for index, row := range rows {
		var billed any
		if row.Data.BilledRupiah != nil {
			billed = *row.Data.BilledRupiah
		}
		values := []any{row.ID, row.Laboratory, row.SourceKey, row.Data.SourceYear, row.Data.OrderNumber, row.Data.Scheme, row.Data.Customer, row.Data.CustomerKind, row.Data.RegisteredAt, row.Data.CertificateNumber, row.Data.AuthorizedAt, billed, row.Data.PaidAt, row.Data.SourceReference, row.Data.SourceURL, row.Data.Notes, row.Data.Withdrawn, row.Revision, row.State, row.Conflicts, row.Included}
		cell, _ := excelize.CoordinatesToCellName(1, index+2)
		if e = book.SetSheetRow(sheet, cell, &values); e != nil {
			respondError(w, e)
			return
		}
	}
	if _, e = book.NewSheet("Cara membaca"); e != nil {
		respondError(w, e)
		return
	}
	for index, note := range append([]string{"Filter dan akses sama dengan register. Ekspor dapat memuat draf untuk editor/reviewer; direktur dan deputi hanya versi yang sudah ditinjau.", "Tagihan bukan realisasi PNBP. Tanggal kosong tetap tidak diketahui. Identitas sumber dan riwayat disimpan terpisah dari SPARTA."}, notices...) {
		cell, _ := excelize.CoordinatesToCellName(1, index+1)
		if e = book.SetCellStr("Cara membaca", cell, note); e != nil {
			respondError(w, e)
			return
		}
	}
	body, e := book.WriteToBuffer()
	if e != nil {
		respondError(w, e)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="UP-manual.xlsx"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(body.Bytes())
}
