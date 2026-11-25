package sistu

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type maintenanceImportInput struct {
	Common
	Kind             string                    `json:"kind"`
	FileName         string                    `json:"fileName"`
	Content          []byte                    `json:"content"`
	UseStored        bool                      `json:"useStored"`
	Reviewed         bool                      `json:"reviewed"`
	ExpectedChecksum string                    `json:"expectedChecksum"`
	Choices          []maintenanceImportChoice `json:"choices"`
}
type maintenanceImportChoice struct {
	SourceKey string `json:"sourceKey"`
	Revision  int    `json:"revision"`
}
type maintenanceCandidate struct {
	SourceKey    string           `json:"sourceKey"`
	Sheet        string           `json:"sheet"`
	Row          int              `json:"row"`
	Kind         string           `json:"kind"`
	LaboratoryID string           `json:"laboratoryId"`
	LabName      string           `json:"labName"`
	Data         maintenanceData  `json:"data"`
	Before       *maintenanceData `json:"before,omitempty"`
	Revision     int              `json:"revision"`
	ID           string           `json:"id"`
	Status       string           `json:"status"`
	Issues       []string         `json:"issues"`
}
type maintenanceSourceSheet struct {
	Name  string
	Rows  [][]string
	Years map[int]int
}

func maintenanceLabKey(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(s), ""))
	s = strings.NewReplacer("snsu-", "", "snsu", "", "lab.", "", "lab", "", "-", "", "&", "dan", "/", "").Replace(s)
	switch s {
	case "m", "mrq", "massa", "massadanturunannya", "massa,serpong", "massadanturunannya,serpong":
		return "SNSU-MASSA"
	case "p", "l", "panjang", "panjang,serpong", "panjang430":
		return "SNSU-PANJANG"
	case "av", "auv", "akustik", "akustikvibrasi", "akustikdanvibrasi", "akustikvibrasi,serpong", "akustikdanvibrasi,serpong":
		return "SNSU-AKUSTIK-VIBRASI"
	case "rp", "ri", "radiasipengion", "radiasipengion,mampang":
		return "SNSU-RADIASI-PENGION"
	case "b", "biologi":
		return "SNSU-BIOLOGI"
	case "k", "qm", "kimia", "metkim":
		return "SNSU-KIMIA"
	case "em", "kelistrikan", "listrik":
		return "SNSU-KELISTRIKAN"
	case "t", "suhu":
		return "SNSU-SUHU"
	case "tf", "waktufrekuensi", "waktudanfrekuensi":
		return "SNSU-WAKTU-FREKUENSI"
	case "pr", "fr", "fotometriradiometri", "fotometridanradiometri":
		return "SNSU-FOTOMETRI-RADIOMETRI"
	}
	return ""
}
func maintenanceCell(row []string, i int) string {
	if i < len(row) {
		return strings.TrimSpace(row[i])
	}
	return ""
}

func maintenanceSourceNotes(row []string, columns map[int]string) string {
	parts := []string{}
	// Iterate by source column so review text and business hashes stay stable.
	for i := 0; i < len(row); i++ {
		if label, ok := columns[i]; ok && maintenanceCell(row, i) != "" {
			parts = append(parts, label+": "+maintenanceCell(row, i))
		}
	}
	return strings.Join(parts, "\n")
}

func maintenanceStoredRow(raw []byte) ([]string, error) {
	cells := map[string]any{}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	// The old ledger contains numeric cells. Decoding as float64 and formatting
	// with fmt.Sprint turns e.g. 86891050 into scientific notation, which is not
	// an Indonesian monetary format and would silently hide a known estimate.
	decoder.UseNumber()
	if err := decoder.Decode(&cells); err != nil {
		return nil, err
	}
	row := make([]string, 16)
	for col := range row {
		if value, ok := cells[string(rune('A'+col))]; ok && value != nil {
			row[col] = fmt.Sprint(value)
		}
	}
	return row, nil
}

func maintenanceParseSheets(sheets []maintenanceSourceSheet, kind, filename string, labs []Lab) ([]maintenanceCandidate, int) {
	output := []maintenanceCandidate{}
	excluded := 0
	for _, sheet := range sheets {
		if kind == "MAINTENANCE" && sheet.Name != "Pemeliharaan SARPRAS" || kind == "RECALIBRATION_PLAN" && sheet.Name != "Rekal" && sheet.Name != "Rekal_MRB" && sheet.Name != "Rekal_TK" {
			continue
		}
		year := 0
		costKind := "UNKNOWN"
		for i, row := range sheet.Rows {
			if i > 2000 {
				break
			}
			if kind == "MAINTENANCE" {
				if n, e := strconv.Atoi(maintenanceCell(row, 1)); e == nil && n >= 1900 && n <= 2200 {
					year = n
					continue
				}
			}
			title := strings.ToUpper(maintenanceCell(row, 0))
			if strings.HasPrefix(title, "TA ") || strings.HasPrefix(title, "PERENCANAAN REKAL ") {
				year = maintenanceSourceYear(maintenanceCell(row, 0))
				continue
			}
			if kind == "RECALIBRATION_PLAN" && strings.EqualFold(maintenanceCell(row, 1), "Lab") && strings.EqualFold(maintenanceCell(row, 2), "Standard") {
				costKind = "UNKNOWN"
				header := strings.ToLower(maintenanceCell(row, 11))
				if strings.Contains(header, "estimasi") {
					costKind = "ESTIMATE"
				} else if strings.Contains(header, "realisasi") {
					costKind = "REALIZATION"
				}
				continue
			}
			labCell, nameCol := 1, 2
			if kind == "MAINTENANCE" {
				labCell, nameCol = 2, 3
			}
			name := maintenanceCell(row, nameCol)
			labCode := maintenanceLabKey(maintenanceCell(row, labCell))
			if name == "" || labCode == "" {
				continue
			}
			var lab *Lab
			for j := range labs {
				if labs[j].Code == labCode && labs[j].CanEdit {
					lab = &labs[j]
					break
				}
			}
			if lab == nil {
				excluded++
				continue
			}
			v := maintenanceData{Name: name, Year: year, State: "REPORTED", CostKind: "ESTIMATE", Source: fmt.Sprintf("%s / %s!%d", filename, sheet.Name, i+1), SourceSheet: sheet.Name, SourceRow: i + 1}
			if kind == "MAINTENANCE" {
				v.CostRupiah = maintenanceRupiah(maintenanceCell(row, 4))
				v.Notes = maintenanceSourceNotes(row, map[int]string{2: "Lab pada sumber", 4: "Estimasi biaya pada sumber", 5: "Keterangan", 6: "Catatan tambahan"})
			} else {
				v.CostKind = costKind
				v.Manufacturer, v.Specification = maintenanceCell(row, 3), maintenanceCell(row, 4)
				v.Period, v.Provider = maintenanceCell(row, 6), maintenanceCell(row, 8)
				v.CurrencyText, v.ForeignFeeText = maintenanceCell(row, 9), maintenanceCell(row, 10)
				v.CostRupiah = maintenanceRupiah(maintenanceCell(row, 11))
				v.Notes = maintenanceSourceNotes(row, map[int]string{1: "Lab pada sumber", 5: "Tujuan/alasan", 7: "Status sumber", 11: "Nilai IDR pada sumber", 12: "Kolom M pada sumber", 13: "Kolom N pada sumber", 14: "Kolom O pada sumber"})
				y := maintenanceSourceYear(v.Period)
				if y == 0 {
					y = sheet.Years[i+1]
				}
				if y != 0 {
					v.Year, v.DueYear = y, y
				}
			}
			issues := []string{}
			if v.Year == 0 {
				issues = append(issues, "Tahun kegiatan belum ditentukan oleh sumber; jangan menganggap tahun nama file sebagai periode.")
			}
			if kind == "RECALIBRATION_PLAN" && v.Period == "" {
				issues = append(issues, "Jadwal belum terisi; perlu tinjauan PIC.")
			}
			if kind == "RECALIBRATION_PLAN" && v.CostRupiah != nil && v.CostKind == "UNKNOWN" {
				issues = append(issues, "Kolom IDR belum membedakan estimasi dan realisasi; jenis biaya perlu ditinjau terhadap bukti.")
			}
			if v.CostRupiah == nil && maintenanceCell(row, map[bool]int{true: 4, false: 11}[kind == "MAINTENANCE"]) != "" {
				issues = append(issues, "Nilai biaya belum dapat dibaca sebagai rupiah bulat; periksa sumber.")
			}
			status := "NEW"
			if v.validate(kind) != nil {
				status = "INVALID"
				issues = append(issues, "Isian sumber melampaui batas atau format register.")
			}
			output = append(output, maintenanceCandidate{SourceKey: maintenanceSourceKey(kind, lab.Code, v), Sheet: sheet.Name, Row: i + 1, Kind: kind, LaboratoryID: lab.ID, LabName: lab.Name, Data: v, Status: status, Issues: issues})
		}
	}
	seen := map[string]int{}
	for i := range output {
		key := output[i].LaboratoryID + output[i].SourceKey
		if j, ok := seen[key]; ok {
			output[i].Status = "CONFLICT"
			output[j].Status = "CONFLICT"
			output[i].Issues = append(output[i].Issues, "Identitas sumber muncul lebih dari sekali; tinjau sebagai satu atau beberapa kegiatan.")
		} else {
			seen[key] = i
		}
	}
	return output, excluded
}
func openMaintenanceWorkbook(content []byte) (*excelize.File, error) {
	if len(content) == 0 || len(content) > 8*1024*1024 {
		return nil, fail(400, "Unggah XLSX paling besar 8 MiB")
	}
	z, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, fail(400, "Berkas harus berupa XLSX tanpa enkripsi")
	}
	var expanded uint64
	if len(z.File) > 3000 {
		return nil, fail(400, "Struktur workbook terlalu besar")
	}
	for _, f := range z.File {
		expanded += f.UncompressedSize64
		if expanded > 128*1024*1024 || f.UncompressedSize64 > 64*1024*1024 {
			return nil, fail(400, "Ukuran isi workbook melebihi batas")
		}
	}
	w, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		return nil, fail(400, "Workbook belum dapat dibaca")
	}
	return w, nil
}

func maintenanceSheets(w *excelize.File) ([]maintenanceSourceSheet, error) {
	output := []maintenanceSourceSheet{}
	for _, name := range []string{"Pemeliharaan SARPRAS", "Rekal", "Rekal_MRB", "Rekal_TK"} {
		index, e := w.GetSheetIndex(name)
		if e != nil || index < 0 {
			continue
		}
		rows, e := w.GetRows(name)
		if e != nil {
			return nil, fail(400, "Sheet sumber tidak dapat dibaca")
		}
		if len(rows) > 2000 {
			return nil, fail(400, "Sheet sumber melebihi 2000 baris")
		}
		sheet := maintenanceSourceSheet{Name: name, Rows: rows, Years: map[int]int{}}
		for i := range rows {
			cell := fmt.Sprintf("G%d", i+1)
			raw, e := w.GetCellValue(name, cell, excelize.Options{RawCellValue: true})
			if e == nil {
				if number, e := strconv.ParseFloat(raw, 64); e == nil && number > 20000 && number < 110000 {
					if d, e := excelize.ExcelDateToTime(number, false); e == nil {
						sheet.Years[i+1] = d.Year()
					}
				}
			}
		}
		output = append(output, sheet)
	}
	return output, nil
}
func maintenanceSource(r *http.Request, db querier, input maintenanceImportInput, a access) ([]maintenanceCandidate, string, int, error) {
	if input.Kind != "MAINTENANCE" && input.Kind != "RECALIBRATION_PLAN" {
		return nil, "", 0, fail(400, "Jenis impor tidak valid")
	}
	var sheets []maintenanceSourceSheet
	var candidates []maintenanceCandidate
	excluded := 0
	checksum := ""
	if input.UseStored {
		if len(input.Content) > 0 {
			return nil, "", 0, fail(400, "Pilih satu sumber impor")
		}
		rows, e := db.Query(r.Context(), `SELECT r.lembar_sumber,r.nomor_baris_sumber,r.data_mentah,b.checksum_berkas FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id WHERE b.nama_berkas_asli='REKAP CAPAIAN SNSU MRB_awal.xlsx' AND b.status='APPLIED' AND r.lembar_sumber IN ('Pemeliharaan SARPRAS','Rekal') ORDER BY r.lembar_sumber,r.nomor_baris_sumber`)
		if e != nil {
			return nil, "", 0, e
		}
		defer rows.Close()
		byName := map[string]*maintenanceSourceSheet{}
		for rows.Next() {
			var name, hash string
			var row int
			var raw []byte
			if e = rows.Scan(&name, &row, &raw, &hash); e != nil {
				return nil, "", 0, e
			}
			if row < 1 || row > 2000 {
				continue
			}
			checksum = hash
			sheet := byName[name]
			if sheet == nil {
				sheet = &maintenanceSourceSheet{Name: name, Years: map[int]int{}}
				byName[name] = sheet
			}
			for len(sheet.Rows) < row {
				sheet.Rows = append(sheet.Rows, make([]string, 16))
			}
			parsed, parseErr := maintenanceStoredRow(raw)
			if parseErr != nil {
				return nil, "", 0, parseErr
			}
			sheet.Rows[row-1] = parsed
		}
		if e = rows.Err(); e != nil {
			return nil, "", 0, e
		}
		for _, name := range []string{"Pemeliharaan SARPRAS", "Rekal"} {
			if sheet := byName[name]; sheet != nil {
				sheets = append(sheets, *sheet)
			}
		}
		input.FileName = "REKAP CAPAIAN SNSU MRB_awal.xlsx"
	} else {
		if !strings.HasSuffix(strings.ToLower(input.FileName), ".xlsx") || !text(input.FileName, 240, true) {
			return nil, "", 0, fail(400, "Nama berkas harus berakhiran .xlsx")
		}
		book, err := openMaintenanceWorkbook(input.Content)
		if err != nil {
			return nil, "", 0, err
		}
		defer book.Close()
		sum := sha256.Sum256(input.Content)
		checksum = hex.EncodeToString(sum[:])
		calendarIndex, err := book.GetSheetIndex(recalibrationCalendarSheet)
		if err != nil {
			return nil, "", 0, err
		}
		if input.Kind == "RECALIBRATION_PLAN" && calendarIndex >= 0 {
			candidates, excluded, err = parseRecalibrationCalendar(book, input.FileName, checksum, a.labs)
		} else {
			sheets, err = maintenanceSheets(book)
		}
		if err != nil {
			return nil, "", 0, err
		}
	}
	if candidates == nil {
		candidates, excluded = maintenanceParseSheets(sheets, input.Kind, input.FileName, a.labs)
	}
	if input.LaboratoryID != "" {
		filtered := []maintenanceCandidate{}
		for _, c := range candidates {
			if c.LaboratoryID == input.LaboratoryID {
				filtered = append(filtered, c)
			} else {
				excluded++
			}
		}
		candidates = filtered
	}
	if len(candidates) == 0 {
		return nil, "", excluded, fail(400, "Belum ada baris yang dapat dipetakan ke lab dan template ini")
	}
	existing, err := loadRows[maintenanceRecord](r.Context(), db, maintenanceRowsSQL, []string{input.LaboratoryID})
	if err != nil {
		return nil, "", 0, err
	}
	if len(existing) > 5000 {
		return nil, "", 0, fail(400, "Register lab terlalu besar untuk direkonsiliasi sekaligus")
	}
	byKey := map[string]maintenanceRecord{}
	for _, item := range existing {
		byKey[item.LaboratoryID+":"+item.Kind+":"+item.SourceKey] = item
	}
	originals := map[string]maintenanceData{}
	if input.Kind == "RECALIBRATION_PLAN" && len(existing) > 0 {
		rows, err := loadRows[maintenanceRecord](r.Context(), db, `SELECT jsonb_build_object('id',r.id,'data',v.data) FROM rencana_pemeliharaan_lab r JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=1 WHERE r.laboratorium_id=$1::uuid AND r.jenis='RECALIBRATION_PLAN' AND v.data->'recalibration'->'source' IS NOT NULL`, input.LaboratoryID)
		if err != nil {
			return nil, "", 0, err
		}
		for _, row := range rows {
			originals[row.ID] = row.Data
		}
	}
	for i := range candidates {
		c := &candidates[i]
		c.Data.SourceChecksum = checksum
		isCalendar := c.Data.Recalibration != nil
		if before, ok := byKey[c.LaboratoryID+":"+c.Kind+":"+c.SourceKey]; ok {
			c.ID, c.Revision = before.ID, before.Revision
			b := before.Data
			c.Before = &b
			if isCalendar || before.Data.Recalibration != nil {
				if c.Status == "NEW" {
					c.Status = "SAME"
					c.Issues = append(c.Issues, "Jadwal sudah tercatat. Koreksi melalui register tetap dipakai.")
					c.Data = before.Data
				}
				continue
			}
			c.Data.AssetID = before.Data.AssetID
			c.Data.State = before.Data.State
			c.Data.ExternalCalibration = before.Data.ExternalCalibration
			if c.Status == "NEW" {
				if maintenanceBusinessHash(c.Data) == before.Hash {
					c.Status = "SAME"
				} else {
					c.Status = "CHANGED"
				}
			}
		}
		if isCalendar && c.Status == "NEW" {
			for _, prior := range existing {
				if prior.Kind == c.Kind && calendarOverlap(c.Data, prior.Data) {
					if original, ok := originals[prior.ID]; ok && unchangedCalendarSource(c.Data, original) {
						c.ID, c.Revision, c.Status = prior.ID, prior.Revision, "SAME"
						b := prior.Data
						c.Before, c.Data = &b, prior.Data
						c.Issues = append(c.Issues, "Sel dan rincian sumber tetap sama. Tautan serta koreksi PIC dipertahankan bersama provenans impor sebelumnya.")
						break
					}
					c.Status = "CONFLICT"
					c.Issues = append(c.Issues, fmt.Sprintf("Perlu rekonsiliasi dengan rekaman %q (revisi %d).", prior.Data.Name, prior.Revision))
					if hasMaintenanceAssetLinks(prior.Data) {
						c.Issues = append(c.Issues, "Sumber berubah; tautan alat yang ditinjau PIC tidak dipindahkan atau dilepaskan otomatis.")
					}
					break
				}
			}
		}
	}
	return candidates, checksum, excluded, nil
}
func (api *API) maintenanceImportPreview(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var input maintenanceImportInput
	if err := decode(w, r, &input); err != nil {
		respondError(w, err)
		return
	}
	a, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = a.writing(r, input.LaboratoryID); err != nil {
		respondError(w, err)
		return
	}
	items, hash, excluded, err := maintenanceSource(r, api.db, input, a)
	if err != nil {
		respondError(w, err)
		return
	}
	counts := map[string]int{}
	for _, c := range items {
		counts[c.Status]++
	}
	statusNote := "Status sumber dilaporkan pada catatan; hasil impor dimulai sebagai REPORTED untuk ditinjau PIC."
	if items[0].Sheet == recalibrationCalendarSheet {
		statusNote = "Rencana, proses, dan realisasi tercatat mengikuti legenda Excel. Nominal berasal dari estimasi sumber."
	}
	respond(w, 200, map[string]any{"items": items, "checksum": hash, "counts": counts, "excludedRows": excluded, "notes": []string{"Preview belum mengubah register atau riwayat kalibrasi alat.", statusNote, "Biaya kosong dan nol eksplisit dibedakan."}})
}
func (api *API) maintenanceImportApply(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var input maintenanceImportInput
	if err := decode(w, r, &input); err != nil {
		respondError(w, err)
		return
	}
	if !uuidPattern.MatchString(input.RequestID) || !input.Reviewed || len(input.Choices) == 0 || len(input.Choices) > 500 {
		respondError(w, fail(400, "Pilih dan tinjau baris sebelum menerapkan impor"))
		return
	}
	tx, a, err := api.writeTransaction(r, input.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if input.Kind == "RECALIBRATION_PLAN" {
		if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,75))`, input.LaboratoryID); err != nil {
			respondError(w, err)
			return
		}
	}
	candidates, checksum, _, err := maintenanceSource(r, tx, input, a)
	if err != nil {
		respondError(w, err)
		return
	}
	if checksum == "" || input.ExpectedChecksum != checksum {
		respondError(w, fail(409, "Sumber berbeda dari preview. Ulangi pemeriksaan berkas."))
		return
	}
	byKey := map[string]maintenanceCandidate{}
	for _, c := range candidates {
		byKey[c.SourceKey] = c
	}
	seen := map[string]bool{}
	applied, same := 0, 0
	for _, choice := range input.Choices {
		c, ok := byKey[choice.SourceKey]
		if !ok || seen[choice.SourceKey] || c.Status == "CONFLICT" || c.Status == "INVALID" {
			respondError(w, fail(409, "Pilihan tidak sama dengan preview sumber yang dapat diterapkan"))
			return
		}
		seen[choice.SourceKey] = true
		if c.LaboratoryID != input.LaboratoryID {
			respondError(w, fail(403, "Baris di luar lab yang dipilih"))
			return
		}
		if c.Status == "SAME" {
			same++
			continue
		}
		if c.Revision != choice.Revision {
			respondError(w, fail(409, "Register telah berubah. Ulangi preview sebelum menerapkan."))
			return
		}
		v := maintenanceInput{Common: Common{LaboratoryID: c.LaboratoryID, Revision: choice.Revision, RequestID: maintenanceRequestID(input.RequestID, c.SourceKey)}, Kind: c.Kind, SourceKey: c.SourceKey, Reason: "Impor sumber ditinjau PIC", Data: c.Data}
		if err = v.validate(); err != nil {
			respondError(w, err)
			return
		}
		_, _, _, err = maintenanceStore(r, tx, a, v, c.ID)
		if err != nil {
			respondError(w, err)
			return
		}
		applied++
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"applied": applied, "unchanged": same})
}
