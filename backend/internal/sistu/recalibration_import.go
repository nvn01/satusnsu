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
	case "m", "mrq", "massa", "massadanturunannya":
		return "SNSU-MASSA"
	case "p", "l", "panjang":
		return "SNSU-PANJANG"
	case "av", "auv", "akustikvibrasi", "akustikdanvibrasi":
		return "SNSU-AKUSTIK-VIBRASI"
	case "rp", "ri", "radiasipengion":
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
func maintenanceParseSheets(sheets []maintenanceSourceSheet, kind, filename string, labs []Lab) ([]maintenanceCandidate, int) {
	output := []maintenanceCandidate{}
	excluded := 0
	for _, sheet := range sheets {
		if kind == "MAINTENANCE" && sheet.Name != "Pemeliharaan SARPRAS" || kind == "RECALIBRATION_PLAN" && sheet.Name != "Rekal" && sheet.Name != "Rekal_MRB" && sheet.Name != "Rekal_TK" {
			continue
		}
		year := 0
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
			if strings.HasPrefix(strings.ToUpper(maintenanceCell(row, 0)), "TA ") {
				year = maintenanceSourceYear(maintenanceCell(row, 0))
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
				v.Notes = maintenanceCell(row, 5)
			} else {
				v.Manufacturer, v.Specification = maintenanceCell(row, 3), maintenanceCell(row, 4)
				v.Period, v.Provider = maintenanceCell(row, 6), maintenanceCell(row, 8)
				v.CurrencyText, v.ForeignFeeText = maintenanceCell(row, 9), maintenanceCell(row, 10)
				v.CostRupiah = maintenanceRupiah(maintenanceCell(row, 11))
				v.Notes = strings.Join([]string{maintenanceCell(row, 5), maintenanceCell(row, 7), maintenanceCell(row, 12), maintenanceCell(row, 13), maintenanceCell(row, 14)}, "\n")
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
func maintenanceWorkbook(content []byte) ([]maintenanceSourceSheet, error) {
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
	defer w.Close()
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
func (api *API) maintenanceSource(r *http.Request, input maintenanceImportInput, a access) ([]maintenanceCandidate, string, int, error) {
	if input.Kind != "MAINTENANCE" && input.Kind != "RECALIBRATION_PLAN" {
		return nil, "", 0, fail(400, "Jenis impor tidak valid")
	}
	var sheets []maintenanceSourceSheet
	var err error
	checksum := ""
	if input.UseStored {
		if len(input.Content) > 0 {
			return nil, "", 0, fail(400, "Pilih satu sumber impor")
		}
		rows, e := api.db.Query(r.Context(), `SELECT r.lembar_sumber,r.nomor_baris_sumber,r.data_mentah,b.checksum_berkas FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id WHERE b.nama_berkas_asli='REKAP CAPAIAN SNSU MRB_awal.xlsx' AND b.status='APPLIED' AND r.lembar_sumber IN ('Pemeliharaan SARPRAS','Rekal') ORDER BY r.lembar_sumber,r.nomor_baris_sumber`)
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
			cells := map[string]any{}
			if e = json.Unmarshal(raw, &cells); e != nil {
				return nil, "", 0, e
			}
			for col := 0; col < 16; col++ {
				if val, ok := cells[string(rune('A'+col))]; ok {
					sheet.Rows[row-1][col] = fmt.Sprint(val)
				}
			}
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
		sheets, err = maintenanceWorkbook(input.Content)
		if err != nil {
			return nil, "", 0, err
		}
		sum := sha256.Sum256(input.Content)
		checksum = hex.EncodeToString(sum[:])
	}
	candidates, excluded := maintenanceParseSheets(sheets, input.Kind, input.FileName, a.labs)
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
	existing, err := loadRows[maintenanceRecord](r.Context(), api.db, maintenanceRowsSQL, a.ids())
	if err != nil {
		return nil, "", 0, err
	}
	byKey := map[string]maintenanceRecord{}
	for _, item := range existing {
		byKey[item.LaboratoryID+":"+item.Kind+":"+item.SourceKey] = item
	}
	for i := range candidates {
		c := &candidates[i]
		c.Data.SourceChecksum = checksum
		if before, ok := byKey[c.LaboratoryID+":"+c.Kind+":"+c.SourceKey]; ok {
			c.ID, c.Revision = before.ID, before.Revision
			b := before.Data
			c.Before = &b
			c.Data.AssetID = before.Data.AssetID
			c.Data.State = before.Data.State
			if c.Status == "NEW" {
				if maintenanceBusinessHash(c.Data) == before.Hash {
					c.Status = "SAME"
				} else {
					c.Status = "CHANGED"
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
	items, hash, excluded, err := api.maintenanceSource(r, input, a)
	if err != nil {
		respondError(w, err)
		return
	}
	counts := map[string]int{}
	for _, c := range items {
		counts[c.Status]++
	}
	respond(w, 200, map[string]any{"items": items, "checksum": hash, "counts": counts, "excludedRows": excluded, "notes": []string{"Preview belum mengubah register atau riwayat kalibrasi alat.", "Status sumber dilaporkan pada catatan; hasil impor dimulai sebagai REPORTED untuk ditinjau PIC.", "Baris tanpa biaya tetap kosong, nilai nol eksplisit tetap nol. Biaya sumber bertajuk estimasi tidak menjadi realisasi."}})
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
	candidates, checksum, _, err := api.maintenanceSource(r, input, a)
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
