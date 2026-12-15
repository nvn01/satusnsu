package sistu

import (
	"fmt"
	"mime"
	"net/http"

	"github.com/xuri/excelize/v2"
)

type exportSheet struct {
	name    string
	headers []string
	rows    [][]string
}

func (sheet exportSheet) write(book *excelize.File, style int, width float64) error {
	last, err := excelize.ColumnNumberToName(len(sheet.headers))
	if err != nil {
		return err
	}
	write := func(row int, values []string) error {
		for i, value := range values {
			cell, err := excelize.CoordinatesToCellName(i+1, row)
			if err != nil {
				return err
			}
			if err := book.SetCellStr(sheet.name, cell, value); err != nil {
				return err
			}
		}
		return nil
	}
	if err := write(1, sheet.headers); err != nil {
		return err
	}
	if err := book.SetCellStyle(sheet.name, "A1", last+"1", style); err != nil {
		return err
	}
	for i, row := range sheet.rows {
		if err := write(i+2, row); err != nil {
			return err
		}
	}
	if err := book.SetColWidth(sheet.name, "A", last, width); err != nil {
		return err
	}
	if err := book.SetPanes(sheet.name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	// Streaming readers stop at the declared range, even when more rows exist.
	bounds := fmt.Sprintf("A1:%s%d", last, len(sheet.rows)+1)
	if err := book.SetSheetDimension(sheet.name, bounds); err != nil {
		return err
	}
	if len(sheet.rows) > 0 {
		return book.AutoFilter(sheet.name, bounds, nil)
	}
	return nil
}

func exportBook(w http.ResponseWriter, title, name string, headers []string, rows [][]string, extra ...exportSheet) error {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "Data"); err != nil {
		return err
	}
	style, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"183E57"}, Pattern: 1},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})
	if err != nil {
		return err
	}
	data := exportSheet{name: "Data", headers: headers, rows: rows}
	if err := data.write(book, style, 24); err != nil {
		return err
	}
	if _, err := book.NewSheet("Keterangan"); err != nil {
		return err
	}
	notes := []string{
		title,
		"Ekspor mengikuti filter dan cakupan akun. Jadwal bertahun saja tetap bertahun.",
		"Draf sumber dan kondisi tercatat bukan pengesahan kelayakan. Status dokumen bukan keputusan akreditasi.",
		"Catatan terakhir adalah yang paling akhir dicatat. Seluruh riwayat tersedia pada rincian.",
	}
	for i, text := range notes {
		if err := book.SetCellStr("Keterangan", fmt.Sprintf("A%d", i+1), text); err != nil {
			return err
		}
	}
	if err := book.SetSheetDimension("Keterangan", fmt.Sprintf("A1:A%d", len(notes))); err != nil {
		return err
	}
	if err := book.SetColWidth("Keterangan", "A", "A", 110); err != nil {
		return err
	}
	for _, sheet := range extra {
		if _, err := book.NewSheet(sheet.name); err != nil {
			return err
		}
		if err := sheet.write(book, style, 26); err != nil {
			return err
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(buffer.Bytes())
	return err
}
