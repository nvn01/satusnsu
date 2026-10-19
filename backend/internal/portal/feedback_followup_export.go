package portal

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/xuri/excelize/v2"
)

func feedbackWorkbook(items []feedbackItem, history map[string][]feedbackEvent, filter string) (*excelize.File, error) {
	f := excelize.NewFile()
	fail := func(err error) (*excelize.File, error) { f.Close(); return nil, err }
	if err := f.SetSheetName("Sheet1", "Masukan"); err != nil {
		return fail(err)
	}
	for _, s := range []string{"Riwayat", "Sumber", "Definisi"} {
		if _, err := f.NewSheet(s); err != nil {
			return fail(err)
		}
	}
	put := func(sheet string, row int, values []string) error {
		for col, v := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			if err := f.SetCellStr(sheet, cell, v); err != nil {
				return err
			}
		}
		return nil
	}
	headers := map[string][]string{
		"Masukan":  {"Kunci masukan", "Tahun sumber", "Tanggal survei", "Laboratorium", "Registrasi", "Order", "Masukan asli", "Status catatan", "PIC terakhir", "Tanggapan", "Tindakan", "Rujukan bukti", "Catatan", "Tanggal kejadian", "Waktu pencatatan", "Aktor", "Revisi"},
		"Riwayat":  {"Kunci masukan", "Revisi", "Status", "Tanggapan", "Tindakan", "Rujukan bukti", "Catatan", "Tanggal kejadian", "Waktu pencatatan", "Aktor", "PIC", "ID peristiwa"},
		"Sumber":   {"Kunci masukan", "Sistem", "Tabel", "ID umpan balik sumber", "ID baris impor saat ini"},
		"Definisi": {"Keterangan", "Isi"},
	}
	for sheet, h := range headers {
		if err := put(sheet, 1, h); err != nil {
			return fail(err)
		}
		if err := f.SetColWidth(sheet, "A", "Q", 24); err != nil {
			return fail(err)
		}
		if err := f.SetPanes(sheet, &excelize.Panes{Freeze: true, Split: false, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
			return fail(err)
		}
	}
	rowHistory, rowSource := 2, 2
	for i, v := range items {
		e := feedbackEvent{}
		if v.Latest != nil {
			e = *v.Latest
		}
		row := []string{v.Key, v.Year, v.Date, v.Lab, v.Registration, v.Order, v.Comment, feedbackStatusLabel(v.Status), e.Assignee.Name, e.Response, e.Action, e.Evidence, e.Notes, e.OccurredOn, e.RecordedAt, e.Actor.Name, strconv.Itoa(v.Revision)}
		if err := put("Masukan", i+2, row); err != nil {
			return fail(err)
		}
		for _, h := range history[v.CaseID] {
			if err := put("Riwayat", rowHistory, []string{v.Key, strconv.Itoa(h.Revision), feedbackStatusLabel(h.Status), h.Response, h.Action, h.Evidence, h.Notes, h.OccurredOn, h.RecordedAt, h.Actor.Name, h.Assignee.Name, h.ID}); err != nil {
				return fail(err)
			}
			rowHistory++
		}
		for _, s := range v.Sources {
			if err := put("Sumber", rowSource, []string{v.Key, "SPARTA", "tb_umpanbalik", s.ID, s.RowID}); err != nil {
				return fail(err)
			}
			rowSource++
		}
	}
	definitions := [][]string{
		{"Filter", filter}, {"Jumlah masukan", strconv.Itoa(len(items))}, {"Grain", "Satu masukan per direktorat, laboratorium, order, tahun dan teks yang sama. Baris asal tetap ditautkan."},
		{"Belum ada catatan", "Sumber survei tidak memuat riwayat tindak lanjut. Ini bukan bukti belum ditanggapi."},
		{"Tanggapan dan tindakan", "Sudah ditanggapi berbeda dari tindakan selesai. Selesai memerlukan tindakan dan rujukan bukti; tidak memerlukan tindakan harus disertai alasan."},
		{"Waktu", "Tanggal kejadian boleh kosong. Waktu pencatatan adalah waktu server dan tidak menggantikan tanggal kejadian."},
		{"Cakupan", "Hanya masukan terhubung dalam cakupan akun dan snapshot SPARTA terakhir. Tidak mencakup kanal WhatsApp/email."},
		{"Riwayat", "Catatan tambahan tidak menimpa atau menghapus peristiwa sebelumnya. Nama aktor/PIC mengikuti akun saat ekspor."},
	}
	for i, r := range definitions {
		if err := put("Definisi", i+2, r); err != nil {
			return fail(err)
		}
	}
	return f, nil
}
func (api *spartaAPI) feedbackExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, items, err := api.feedbackRead(r)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	filter, err := parseFeedbackFilter(r.URL.Query())
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	if filter.field != "" && !feedbackFieldAllowed(a, filter.field) {
		feedbackRespondError(w, feedbackFail(403, "Laboratorium di luar akses akun"))
		return
	}
	items = filterFeedback(items, filter, true)
	ids := []string{}
	for _, v := range items {
		if v.CaseID != "" {
			ids = append(ids, v.CaseID)
		}
	}
	history, err := loadFeedbackEvents(r.Context(), api.db, ids, false)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	f, err := feedbackWorkbook(items, history, fmt.Sprintf("tahun=%s; laboratorium=%s; status=%s; pencarian=%s", filter.year, filter.field, filter.status, filter.query))
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	defer f.Close()
	buffer, err := f.WriteToBuffer()
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="tindak-lanjut-masukan.xlsx"`)
	w.WriteHeader(200)
	_, _ = w.Write(buffer.Bytes())
}
