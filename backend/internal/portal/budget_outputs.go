package portal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/xuri/excelize/v2"
)

const budgetOutputChecksum = "2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a"

// Percentages and text are observations from the image, not calculated rates.
// In particular RO3 has a reported 0% output, but no actual output count.
type budgetOutputValues struct {
	SchemaVersion     int      `json:"schemaVersion"`
	Kind              string   `json:"kind"`
	Directorate       string   `json:"directorate"`
	Year              int      `json:"year"`
	RONumber          int      `json:"roNumber"`
	Label             string   `json:"label"`
	OfficialCode      *string  `json:"officialCode"`
	Pagu              *int64   `json:"pagu"`
	Blocked           *int64   `json:"blocked"`
	TargetCount       *int64   `json:"targetCount"`
	OutputUnit        string   `json:"outputUnit"`
	AbsorptionPercent *float64 `json:"absorptionPercent"`
	ActualCount       *int64   `json:"actualCount"`
	OutputPercent     *float64 `json:"outputPercent"`
	Cutoff            *string  `json:"cutoff"`
	AbsorptionBase    *string  `json:"absorptionDenominator"`
	YearBasis         string   `json:"yearBasis"`
	SourceKind        string   `json:"sourceKind"`
	SourceLabel       string   `json:"sourceLabel"`
	MessageDate       string   `json:"forwardedMessageDate"`
	ImageSHA256       string   `json:"imageSha256"`
}

type budgetOutputRow struct {
	budgetOutputValues
	ID      string            `json:"id"`
	BatchID string            `json:"batchId"`
	File    string            `json:"file"`
	Sheet   string            `json:"sheet"`
	Row     int               `json:"row"`
	Raw     map[string]string `json:"raw"`
}

type budgetOutputs struct {
	Rows []budgetOutputRow `json:"rows"`
}

func parseBudgetOutput(raw, normalized []byte) (budgetOutputRow, error) {
	var row budgetOutputRow
	if err := json.Unmarshal(normalized, &row.budgetOutputValues); err != nil {
		return row, err
	}
	if err := json.Unmarshal(raw, &row.Raw); err != nil {
		return row, err
	}
	if row.SchemaVersion != 1 || row.Kind != "budget-output" || row.Directorate != "SNSU_MRB" ||
		row.Year < 2020 || row.Year > 2029 || row.RONumber < 1 || row.Label == "" ||
		row.Pagu == nil || row.TargetCount == nil || row.OutputUnit == "" ||
		row.AbsorptionPercent == nil || row.OutputPercent == nil ||
		row.SourceKind != "user-supplied-image" || row.ImageSHA256 != budgetOutputChecksum ||
		row.SourceLabel == "" || row.YearBasis == "" {
		return row, errors.New("Snapshot RO tidak valid")
	}
	for _, key := range []string{"Rincian Output", "Pagu (Rp)", "Blokir (Rp)", "Target Output", "Serapan", "Realisasi Output"} {
		if row.Raw[key] == "" {
			return row, errors.New("Literal sumber RO tidak lengkap")
		}
	}
	return row, nil
}

func (api *spartaAPI) fetchBudgetOutputs(ctx context.Context, year string) (budgetOutputs, error) {
	data := budgetOutputs{Rows: []budgetOutputRow{}}
	rows, err := api.db.Query(ctx, `SELECT r.id::text,b.id::text,b.nama_berkas_asli,r.lembar_sumber,r.nomor_baris_sumber,r.data_mentah,r.data_ternormalisasi
		FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
		WHERE b.sistem_sumber='MRB_RO_IMAGE' AND b.checksum_berkas=$1 AND b.status='APPLIED'
		  AND ($2='' OR $2='0' OR r.data_ternormalisasi->>'year'=$2)
		ORDER BY r.nomor_baris_sumber,r.id`, budgetOutputChecksum, year)
	if err != nil {
		return data, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var id, batch, file, sheet string
		var sourceRow int
		var raw, normalized []byte
		if err = rows.Scan(&id, &batch, &file, &sheet, &sourceRow, &raw, &normalized); err != nil {
			return data, err
		}
		row, parseErr := parseBudgetOutput(raw, normalized)
		if parseErr != nil {
			return data, parseErr
		}
		key := fmt.Sprintf("%d:%d", row.Year, row.RONumber)
		if seen[key] {
			return data, errors.New("Snapshot RO ganda; perlu rekonsiliasi")
		}
		seen[key] = true
		row.ID, row.BatchID, row.File, row.Sheet, row.Row = id, batch, file, sheet, sourceRow
		data.Rows = append(data.Rows, row)
	}
	return data, rows.Err()
}

func (api *spartaAPI) loadBudgetOutputs(r *http.Request) (budgetOutputs, int, error) {
	if status, err := api.authorizeExploration(r); err != nil {
		return budgetOutputs{}, status, err
	}
	if year := r.URL.Query().Get("year"); year != "" && year != "0" {
		n, err := strconv.Atoi(year)
		if err != nil || n < 2020 || n > 2029 {
			return budgetOutputs{}, 400, errors.New("Tahun RO tidak valid")
		}
	}
	data, err := api.fetchBudgetOutputs(r.Context(), r.URL.Query().Get("year"))
	if err != nil {
		return data, 503, errors.New("Snapshot RO belum dapat dimuat")
	}
	return data, 200, nil
}

func (api *spartaAPI) budgetOutputSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	data, status, err := api.loadBudgetOutputs(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, data)
}

// Numeric observations, blanks and source literals are exported separately.
func budgetOutputWorkbook(data budgetOutputs) (*excelize.File, error) {
	book := excelize.NewFile()
	sheet := "Serapan dan Output RO"
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}
	header := []any{"Tahun", "RO (nomor pada gambar)", "Rincian Output", "Pagu (Rp)", "Blokir (Rp)", "Target Output (jumlah)", "Satuan Output", "Serapan (%) dilaporkan", "Realisasi Output (jumlah)", "Realisasi Output (%) dilaporkan", "Target Output (literal)", "Realisasi Output (literal)", "Blokir (literal)", "Serapan (literal)", "ID Baris Impor", "ID Batch", "Berkas", "Baris pada Gambar", "SHA256 Gambar", "Provenance", "Dasar Tahun", "Cutoff", "Pembagi Serapan", "Kode RO Resmi"}
	if err := book.SetSheetRow(sheet, "A1", &header); err != nil {
		return nil, err
	}
	for i, row := range data.Rows {
		values := []any{row.Year, row.RONumber, row.Raw["Rincian Output"], nullableOutputInteger(row.Pagu), nullableOutputInteger(row.Blocked), nullableOutputInteger(row.TargetCount), row.OutputUnit, nullableOutputFloat(row.AbsorptionPercent), nullableOutputInteger(row.ActualCount), nullableOutputFloat(row.OutputPercent), row.Raw["Target Output"], row.Raw["Realisasi Output"], row.Raw["Blokir (Rp)"], row.Raw["Serapan"], row.ID, row.BatchID, row.File, row.Row, row.ImageSHA256, row.SourceLabel, row.YearBasis, nullableOutputText(row.Cutoff), nullableOutputText(row.AbsorptionBase), nullableOutputText(row.OfficialCode)}
		if err := book.SetSheetRow(sheet, fmt.Sprintf("A%d", i+2), &values); err != nil {
			return nil, err
		}
	}
	if _, err := book.NewSheet("Keterangan"); err != nil {
		return nil, err
	}
	notes := [][]any{
		{"Sumber", "Gambar tabel Bu Dyah melalui Pak Ian, pesan 15 Oktober 2026; tersimpan sebagai snapshot di database."},
		{"Tahun", "2026 dikonfirmasi pengguna. Tanggal pesan bukan cutoff data."},
		{"Nilai kosong", "Blokir RO3 berupa –; jumlah realisasi RO3 tidak disebutkan. Keduanya tetap kosong, bukan nol."},
		{"Persentase", "Mengikuti angka yang dilaporkan pada gambar, termasuk pembulatannya. Pembagi serapan belum dipastikan."},
		{"Cakupan", "Snapshot tiga RO, terpisah dari rekap anggaran/pemasukan PNBP. Bukan total seluruh anggaran direktorat."},
		{"Relasi", "Nomor RO pada gambar bukan kode RO resmi. Belum ditautkan dengan Maintenance atau Certificate Issued."},
	}
	for i, row := range notes {
		if err := book.SetSheetRow("Keterangan", fmt.Sprintf("A%d", i+1), &row); err != nil {
			return nil, err
		}
	}
	if err := book.SetColWidth(sheet, "A", "B", 15); err != nil {
		return nil, err
	}
	if err := book.SetColWidth(sheet, "C", "C", 60); err != nil {
		return nil, err
	}
	if err := book.SetColWidth(sheet, "D", "N", 23); err != nil {
		return nil, err
	}
	if err := book.SetColWidth(sheet, "O", "X", 30); err != nil {
		return nil, err
	}
	if err := book.SetColWidth("Keterangan", "A", "A", 21); err != nil {
		return nil, err
	}
	if err := book.SetColWidth("Keterangan", "B", "B", 110); err != nil {
		return nil, err
	}
	return book, nil
}

func nullableOutputInteger(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableOutputFloat(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableOutputText(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func (api *spartaAPI) budgetOutputExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	data, status, err := api.loadBudgetOutputs(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	book, err := budgetOutputWorkbook(data)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Ekspor RO belum dapat dibuat"})
		return
	}
	defer book.Close()
	buffer, err := book.WriteToBuffer()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Ekspor RO belum dapat dibuat"})
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="serapan-output-ro.xlsx"`)
	w.WriteHeader(200)
	_, _ = w.Write(buffer.Bytes())
}
