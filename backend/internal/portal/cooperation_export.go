package portal

import (
	"encoding/json"
	"mime"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

func (api *spartaAPI) cooperationExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		coopError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	all, e := coopReadRecords(r.Context(), tx, a.scope, false)
	if e != nil {
		coopError(w, e)
		return
	}
	items, e := coopFilter(all, r)
	if e != nil {
		coopError(w, e)
		return
	}
	f := excelize.NewFile()
	defer f.Close()
	if e = f.SetSheetName("Sheet1", "Rekaman"); e != nil {
		coopError(w, e)
		return
	}
	for _, s := range []string{"Riwayat", "Bukti", "Definisi"} {
		if _, e = f.NewSheet(s); e != nil {
			coopError(w, e)
			return
		}
	}
	put := func(sheet string, row int, values []string) error {
		for c, value := range values {
			cell, _ := excelize.CoordinatesToCellName(c+1, row)
			if err := f.SetCellStr(sheet, cell, value); err != nil {
				return err
			}
		}
		return nil
	}
	headers := []string{"ID rekaman", "Jenis", "Cakupan", "ID versi", "Revisi", "Judul", "Mitra", "Jenis kerja sama", "Nomor", "Nomor mitra", "Organisasi", "Komite/peran", "Nama sumber", "ID orang", "PIC", "Status", "Pencatatan", "Tanggal awal", "Tanggal akhir", "Jangka bulan", "Tahun sumber", "Tanggal konfirmasi", "Sumber", "Hasil", "Catatan", "Alasan perubahan", "Aktor", "Waktu pencatatan", "ID induk", "Identitas sumber"}
	if e = put("Rekaman", 1, headers); e != nil {
		coopError(w, e)
		return
	}
	if e = put("Riwayat", 1, headers); e != nil {
		coopError(w, e)
		return
	}
	if e = put("Bukti", 1, []string{"ID rekaman", "ID versi", "Revisi", "ID berkas", "Nama berkas", "SHA256", "Rujukan"}); e != nil {
		coopError(w, e)
		return
	}
	if e = put("Definisi", 1, []string{"Keterangan", "Isi"}); e != nil {
		coopError(w, e)
		return
	}
	values := func(v coopRecord, version coopVersion) []string {
		d := version.Data
		year, months := "", ""
		if d.Year != 0 {
			year = strconv.Itoa(d.Year)
		}
		if d.TermMonths != 0 {
			months = strconv.Itoa(d.TermMonths)
		}
		return []string{v.ID, v.Kind, v.Scope, version.ID, strconv.Itoa(version.Sequence), d.Title, d.Partner, d.Area, d.Number, d.PartnerNumber, d.Organization, d.Committee, d.Person, d.SubjectID, d.PIC, d.Status, d.State, d.StartsOn, d.EndsOn, months, year, d.ConfirmedOn, d.Source, d.Result, d.Notes, version.Reason, version.Actor, version.RecordedAt, version.ParentID, v.SourceKey}
	}
	rh, rp := 2, 2
	for i, item := range items {
		if e = put("Rekaman", i+2, values(item, item.Current)); e != nil {
			coopError(w, e)
			return
		}
		rows, err := tx.Query(r.Context(), `SELECT v.id::text,v.urutan,COALESCE(v.induk_id::text,''),v.data,v.alasan,COALESCE(u.nama_tampilan,'Impor sumber'),v.dicatat_pada::text FROM versi_kerja_sama v LEFT JOIN pengguna u ON u.id=v.aktor_id WHERE v.rekaman_id=$1::uuid ORDER BY v.urutan`, item.ID)
		if err != nil {
			coopError(w, err)
			return
		}
		history := []coopVersion{}
		for rows.Next() {
			v := coopVersion{}
			var data []byte
			if err = rows.Scan(&v.ID, &v.Sequence, &v.ParentID, &data, &v.Reason, &v.Actor, &v.RecordedAt); err != nil {
				rows.Close()
				coopError(w, err)
				return
			}
			if err = json.Unmarshal(data, &v.Data); err != nil {
				rows.Close()
				coopError(w, err)
				return
			}
			history = append(history, v)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			coopError(w, err)
			return
		}
		for _, v := range history {
			if e = put("Riwayat", rh, values(item, v)); e != nil {
				coopError(w, e)
				return
			}
			rh++
			rows, err = tx.Query(r.Context(), `SELECT f.id::text,f.nama_berkas,f.checksum_sha256,p.referensi FROM bukti_kerja_sama p JOIN berkas_kerja_sama f ON f.id=p.berkas_id WHERE p.versi_id=$1::uuid ORDER BY f.id`, v.ID)
			if err != nil {
				coopError(w, err)
				return
			}
			for rows.Next() {
				var id, name, sha, ref string
				if err = rows.Scan(&id, &name, &sha, &ref); err != nil {
					rows.Close()
					coopError(w, err)
					return
				}
				if e = put("Bukti", rp, []string{item.ID, v.ID, strconv.Itoa(v.Sequence), id, name, sha, ref}); e != nil {
					rows.Close()
					coopError(w, e)
					return
				}
				rp++
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				coopError(w, err)
				return
			}
		}
	}
	definitions := [][]string{{"Cakupan", a.scope}, {"Filter", r.URL.RawQuery}, {"Periode", "Filter tahun mengikuti tahun sumber/awal yang diketahui pada identitas terkini; seluruh versi identitas terpilih tetap diekspor."}, {"Versi", "Satu baris Rekaman per identitas terkini, termasuk arsip hanya jika dipilih. Riwayat dan Bukti mempertahankan versi serta SHA asli."}, {"Representasi", "Satu orang dapat mempunyai beberapa peran/komite. UNKNOWN bukan tidak aktif; tahun nama berkas bukan tanggal pengangkatan."}, {"Perjanjian", "SIGNED mengikuti dokumen yang dicatat, bukan jaminan status hukum aktif saat ini. MENTION hanya penyebutan mitra, bukan perjanjian lengkap."}, {"Kegiatan", "Klausul atau rencana belum membuktikan kegiatan telah dilaksanakan; COMPLETED memerlukan hasil, tanggal, PIC dan bukti."}, {"Tanggal kosong", "Ketelitian tanggal tidak ditambah. Jangka bulan bukan nominal anggaran. Metadata waktu aplikasi berbeda dari tanggal sumber."}}
	for i, d := range definitions {
		if e = put("Definisi", i+2, d); e != nil {
			coopError(w, e)
			return
		}
	}
	style, e := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"203F5D"}, Pattern: 1}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"}})
	if e != nil {
		coopError(w, e)
		return
	}
	for _, s := range []string{"Rekaman", "Riwayat", "Bukti", "Definisi"} {
		if e = f.SetCellStyle(s, "A1", "AD1", style); e != nil {
			coopError(w, e)
			return
		}
		if e = f.SetColWidth(s, "A", "AD", 22); e != nil {
			coopError(w, e)
			return
		}
		if e = f.SetPanes(s, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); e != nil {
			coopError(w, e)
			return
		}
	}
	// Streaming readers honor the worksheet's declared used range. Excelize's
	// default A1 dimension otherwise hides valid rows from those readers.
	for sheet, bounds := range map[string]string{
		"Rekaman":  "A1:AD" + strconv.Itoa(len(items)+1),
		"Riwayat":  "A1:AD" + strconv.Itoa(rh-1),
		"Bukti":    "A1:G" + strconv.Itoa(rp-1),
		"Definisi": "A1:B" + strconv.Itoa(len(definitions)+1),
	} {
		if e = f.SetSheetDimension(sheet, bounds); e != nil {
			coopError(w, e)
			return
		}
	}
	body, e := f.WriteToBuffer()
	if e != nil {
		coopError(w, e)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "kerja-sama-dan-representasi.xlsx"}))
	_, _ = w.Write(body.Bytes())
}
