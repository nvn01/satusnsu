package cmc

import (
	"fmt"
	"net/http"

	"github.com/xuri/excelize/v2"
)

func text(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
func integer(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}
func workbook(data result) (*excelize.File, error) {
	book := excelize.NewFile()
	if err := book.SetSheetName("Sheet1", "Pengajuan"); err != nil {
		return nil, err
	}
	if _, err := book.NewSheet("Riwayat"); err != nil {
		return nil, err
	}
	if _, err := book.NewSheet("Sumber belum lengkap"); err != nil {
		return nil, err
	}
	for _, sheet := range []string{"Jumlah CMC", "ID terbit KCDB"} {
		if _, err := book.NewSheet(sheet); err != nil {
			return nil, err
		}
	}
	headings := map[string][]any{
		"Jumlah CMC":           {"Laboratorium", "Tahun rekap", "Jumlah", "ID baris sumber", "Sel CMC Submission"},
		"ID terbit KCDB":       {"ID CMC lengkap", "Laboratorium", "Kemampuan", "Instrumen", "Batas bawah", "Batas atas", "Satuan", "Status KCDB", "Tanggal persetujuan", "Tanggal publikasi", "Snapshot diambil pada", "Sumber publik", "API sumber", "SHA256 snapshot"},
		"Pengajuan":            {"ID catatan stabil", "Laboratorium", "Judul sumber", "ID CMC lengkap", "Referensi lokal", "Jenis pengajuan", "Tahun pengajuan sumber", "Tanggal pengajuan lengkap", "Tanggal pengajuan literal", "Status sumber terakhir", "Teks status", "Tanggal kejadian status", "Observasi per", "Diverifikasi pada", "ID baris impor", "Referensi sumber"},
		"Riwayat":              {"ID catatan stabil", "ID CMC lengkap", "Nomor revisi catatan", "Status", "Teks sumber", "Menjadi status terakhir", "Tanggal kejadian", "Tanggal observasi sumber", "Dicatat pada", "Diverifikasi pada", "Metode verifikasi", "Aktor pencatatan", "Jenis sumber", "Referensi bukti", "SHA256 bukti", "Catatan", "Identitas sebelum", "Identitas sesudah"},
		"Sumber belum lengkap": {"ID sumber", "Laboratorium", "Baris CMC Submission", "Tahun blok sumber", "Tanggal literal", "Batas interpretasi"},
	}
	for sheet, header := range headings {
		if err := book.SetSheetRow(sheet, "A1", &header); err != nil {
			return nil, err
		}
	}
	labs := map[string]string{}
	for _, lab := range data.Laboratories {
		labs[lab.ID] = lab.Name
	}
	eventRow := 2
	for i, record := range data.Records {
		current := record.current()
		values := []any{record.ID, labs[record.LaboratoryID], record.Title, text(record.Identifier), text(record.LocalReference), record.SubmissionKind, integer(record.SubmissionYear), text(record.SubmittedAt), text(record.SubmissionDateText), current.Status, current.Text, text(current.OccurredAt), text(current.ObservedAsOf), text(current.VerifiedAt), text(record.SourceRowID), text(record.SourceReference)}
		if err := book.SetSheetRow("Pengajuan", fmt.Sprintf("A%d", i+2), &values); err != nil {
			return nil, err
		}
		for _, event := range record.Events {
			values := []any{record.ID, text(record.Identifier), event.Revision, event.Status, event.Text, event.SetsCurrent, text(event.OccurredAt), text(event.ObservedAsOf), event.RecordedAt, text(event.VerifiedAt), text(event.Verification), text(event.Actor), event.SourceKind, event.SourceReference, text(event.SourceChecksum), text(event.Notes), text(event.IdentifierBefore), text(event.IdentifierAfter)}
			if err := book.SetSheetRow("Riwayat", fmt.Sprintf("A%d", eventRow), &values); err != nil {
				return nil, err
			}
			eventRow++
		}
	}
	for i, item := range data.Incomplete {
		values := []any{item.SourceID, labs[item.LaboratoryID], item.Row, item.Year, text(item.DateText), "Judul/identitas/status belum diisi; tidak dihitung sebagai pengajuan"}
		if err := book.SetSheetRow("Sumber belum lengkap", fmt.Sprintf("A%d", i+2), &values); err != nil {
			return nil, err
		}
	}
	for i, item := range data.Stock {
		var value any
		if item.Value != nil {
			value = *item.Value
		}
		values := []any{labs[item.LaboratoryID], item.Year, value, item.SourceRowID, item.SourceCell}
		if err := book.SetSheetRow("Jumlah CMC", fmt.Sprintf("A%d", i+2), &values); err != nil {
			return nil, err
		}
	}
	for i, item := range data.Inventory {
		var lower, upper any
		unit := ""
		if item.Range != nil {
			if item.Range.Lower != nil {
				lower = *item.Range.Lower
			}
			if item.Range.Upper != nil {
				upper = *item.Range.Upper
			}
			unit = item.Range.Unit
		}
		values := []any{item.Identifier, labs[item.LaboratoryID], item.Title, text(item.Instrument), lower, upper, unit, item.Status, text(item.ApprovedOn), text(item.PublishedOn), item.ObservedAt, item.SourceURL, item.SourceAPI, item.Checksum}
		if err := book.SetSheetRow("ID terbit KCDB", fmt.Sprintf("A%d", i+2), &values); err != nil {
			return nil, err
		}
	}
	counts := map[string]int{"Pengajuan": len(data.Records) + 1, "Riwayat": eventRow - 1, "Sumber belum lengkap": len(data.Incomplete) + 1, "Jumlah CMC": len(data.Stock) + 1, "ID terbit KCDB": len(data.Inventory) + 1}
	for sheet, header := range headings {
		last, _ := excelize.ColumnNumberToName(len(header))
		if err := book.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", last, counts[sheet])); err != nil {
			return nil, err
		}
		if err := book.SetColWidth(sheet, "A", last, 24); err != nil {
			return nil, err
		}
		if err := book.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
			return nil, err
		}
	}
	if data.SubscopeNote != "" {
		if _, err := book.NewSheet("Cakupan sublingkup"); err != nil {
			return nil, err
		}
		values := []any{"Batas pembacaan", data.SubscopeNote}
		if err := book.SetSheetRow("Cakupan sublingkup", "A1", &values); err != nil {
			return nil, err
		}
		if err := book.SetColWidth("Cakupan sublingkup", "A", "B", 60); err != nil {
			return nil, err
		}
	}
	return book, nil
}
func (api *API) export(w http.ResponseWriter, r *http.Request) {
	data, err := api.load(r)
	if err != nil {
		respondError(w, err)
		return
	}
	book, err := workbook(data)
	if err != nil {
		respondError(w, err)
		return
	}
	defer book.Close()
	body, err := book.WriteToBuffer()
	if err != nil {
		respondError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="cmc-rekap-id-dan-riwayat.xlsx"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body.Bytes())
}
