package portal

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/cmc"
)

var cmcStatusNames = map[string]string{"PUBLISHED": "Published", "UNDER_REVIEW": "Under review", "REVISION_REQUESTED": "Diminta revisi", "RMO_SUBMITTED": "Diajukan ke RMO", "TCQS_SUBMITTED": "Dokumen ke TCQS", "JCRB_REVIEW": "Review JCRB", "WITHDRAWN": "Ditarik", "UNKNOWN": "Belum diketahui"}

func cmcValue[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}
func cmcText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func cmcHistoryDetails(record cmc.Record) map[string]string {
	raw, _ := json.Marshal(record.Raw)
	history, _ := json.Marshal(record.Events)
	extras := map[string]string{"ID pengajuan": record.ID, "Referensi pengajuan": cmcText(record.SourceReference), "Referensi lokal": cmcText(record.LocalReference), "Tanggal pengajuan literal": cmcText(record.SubmissionDateText), "Jenis pengajuan": record.SubmissionKind, "ID baris sumber": cmcText(record.SourceRowID), "Revisi catatan": strconv.Itoa(record.Revision), "Data sumber asli": string(raw), "Riwayat lengkap (JSON)": string(history)}
	for i, event := range record.Events {
		date := cmcText(event.OccurredAt)
		if date == "" && event.ObservedAsOf != nil {
			date = "Teramati " + *event.ObservedAsOf
		}
		text := strings.Join([]string{cmcStatusNames[event.Status], date, event.Text, event.SourceKind, event.SourceReference, cmcText(event.Actor), cmcText(event.Verification), cmcText(event.VerifiedAt), cmcText(event.Notes)}, " · ")
		if event.SetsCurrent {
			text += " · status terakhir"
		}
		extras[fmt.Sprintf("Riwayat %02d", i+1)] = text
	}
	return extras
}

func (api *spartaAPI) loadCmcSourceTable(r *http.Request) (*tableData, int, error) {
	metric := r.URL.Query().Get("metric")
	if metric != "inventory" && metric != "submissions" {
		return nil, 400, errors.New("Jenis data CMC tidak valid")
	}
	request := r.Clone(r.Context())
	copyURL := *r.URL
	request.URL = &copyURL
	query := request.URL.Query()
	query.Del("q")
	query.Del("status")
	query.Del("page")
	if query.Get("field") != "" {
		query.Set("lab", query.Get("field"))
	}
	// Published IDs describe the current public snapshot. Loading all local
	// submission years preserves exact-ID history links, not invented histories.
	if metric == "inventory" {
		query.Set("year", "0")
	}
	request.URL.RawQuery = query.Encode()
	projection, status, err := cmc.ReadProjection(api.db, request)
	if err != nil {
		return nil, status, err
	}
	return finishDirectorSourceTable(cmcSourceTable(projection, metric), r)
}

func cmcSourceTable(projection cmc.Projection, metric string) *tableData {
	labs := map[string]string{}
	for _, lab := range projection.Laboratories {
		labs[lab.ID] = strings.TrimPrefix(lab.Name, "Laboratorium SNSU ")
	}
	var data *tableData
	if metric == "inventory" {
		data = newExplorationTable("ID CMC terbit di KCDB", "Tanggal publikasi KCDB", []tableColumn{{"ID CMC lengkap", "text"}, {"Kemampuan", "text"}, {"Laboratorium", "text"}, {"Status", "text"}, {"Tanggal Publikasi", "date"}}, []string{"Laboratorium", "Status"})
		data.DateCol = 4
		for _, item := range projection.Inventory {
			extras := map[string]string{"Instrumen": cmcText(item.Instrument), "Tanggal persetujuan": cmcText(item.ApprovedOn), "Snapshot diambil": item.ObservedAt, "Sumber KCDB": item.SourceURL, "API sumber": item.SourceAPI, "SHA256 snapshot": item.Checksum}
			if item.Range != nil {
				extras["Batas bawah"] = textValue(cmcValue(item.Range.Lower))
				extras["Batas atas"] = textValue(cmcValue(item.Range.Upper))
				extras["Satuan sumber"] = item.Range.Unit
			}
			for _, record := range projection.Records {
				if record.Identifier != nil && *record.Identifier == item.Identifier && record.LaboratoryID == item.LaboratoryID {
					for key, value := range cmcHistoryDetails(record) {
						extras[key] = value
					}
					extras["ID pengajuan terkait"] = record.ID
				}
			}
			addExplorationRow(data, item.Identifier, "KCDB · snapshot publik", item.Identifier, cmcText(item.PublishedOn), []any{item.Identifier, item.Title, labs[item.LaboratoryID], "Published", cmcValue(item.PublishedOn)}, extras)
		}
		data.SourceLabel = "KCDB BIPM · snapshot publik tersimpan"
		data.GrainNote = "Satu baris per ID resmi lengkap beserta versi. Tanggal publikasi bukan tanggal pengajuan. Snapshot saat ini tidak merekonstruksi stok tahun lampau; riwayat lokal hanya ditautkan pada ID dan lab yang sama persis."
	} else {
		data = newExplorationTable("Pengajuan CMC", "Tanggal pengajuan lengkap", []tableColumn{{"Judul / Subjek", "text"}, {"ID CMC lengkap", "text"}, {"Laboratorium", "text"}, {"Status", "text"}, {"Tahun", "text"}, {"Tanggal Pengajuan", "date"}}, []string{"Status", "Laboratorium", "Tahun"})
		data.DateCol = 5
		for _, record := range projection.Records {
			latest := record.CurrentStatus()
			addExplorationRow(data, record.ID, "Register pengajuan CMC", record.ID, cmcText(record.SubmittedAt), []any{record.Title, cmcValue(record.Identifier), labs[record.LaboratoryID], cmcStatusNames[latest.Status], cmcValue(record.SubmissionYear), cmcValue(record.SubmittedAt)}, cmcHistoryDetails(record))
		}
		data.SourceLabel = "Rekap pengajuan dan riwayat status CMC"
		data.GrainNote = "Satu baris per identitas pengajuan, bukan jumlah observasi status. Jenis pengajuan Revisi berbeda dari status Diminta revisi. Lima slot tanpa judul tidak dihitung sebagai pengajuan."
	}
	return data
}

func (api *spartaAPI) loadBudgetSourceTable(r *http.Request) (*tableData, int, error) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, 403, errors.New("Sumber RO MRB tidak tersedia pada cakupan TK")
	}
	outputs, status, err := api.loadBudgetOutputs(r)
	if err != nil {
		return nil, status, err
	}
	return finishDirectorSourceTable(budgetSourceTable(outputs), r)
}

func budgetSourceTable(outputs budgetOutputs) *tableData {
	data := newExplorationTable("Serapan dan output per Rincian Output", "Tahun laporan", []tableColumn{{"Rincian Output", "text"}, {"Tahun", "text"}, {"Pagu (Rp)", "currency"}, {"Blokir (Rp)", "currency"}, {"Target Output", "text"}, {"Serapan (%)", "number"}, {"Realisasi Output", "text"}}, []string{"Rincian Output", "Tahun"})
	data.AmountCol = 2
	for _, row := range outputs.Rows {
		raw, _ := json.Marshal(row)
		addExplorationRow(data, row.ID, "baris_impor · MRB_RO_IMAGE", row.ID, "", []any{fmt.Sprintf("RO %d · %s", row.RONumber, row.Label), strconv.Itoa(row.Year), cmcValue(row.Pagu), cmcValue(row.Blocked), row.Raw["Target Output"], cmcValue(row.AbsorptionPercent), row.Raw["Realisasi Output"]}, map[string]string{"Sumber": row.SourceLabel, "Sel / baris sumber": strconv.Itoa(row.Row), "SHA256 gambar": row.ImageSHA256, "Cutoff": cmcText(row.Cutoff), "Blokir literal sumber": row.Raw["Blokir (Rp)"], "Data sumber lengkap (JSON)": string(raw), "Catatan": "Persentase sesuai sumber; blokir kosong bukan nol. Nominal penggunaan dari persentase bukan realisasi pembayaran."})
	}
	data.SourceLabel = "Rekap Bu Dyah melalui Pak Ian · gambar RO"
	data.GrainNote = "Satu baris per RO dan tahun sumber. Kode resmi/relasi pemeliharaan dan sertifikat belum dipetakan. Tanggal pesan bukan cutoff data."
	return data
}

func finishDirectorSourceTable(data *tableData, r *http.Request) (*tableData, int, error) {
	q := r.URL.Query()
	data.SourceTotal = len(data.Records)
	configureTablePeriod(data, q)
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, q); err != nil {
		return nil, 400, err
	}
	filterTable(data, q.Get("q"), q.Get("from"), q.Get("to"))
	if err := selectTableRows(data, r); err != nil {
		return nil, 400, err
	}
	group := q.Get("group")
	if group == "" {
		group = data.Groups[0]
	}
	valid := false
	for _, candidate := range data.Groups {
		if group == candidate {
			valid = true
		}
	}
	if !valid {
		return nil, 400, errors.New("Kelompok diagram tidak valid")
	}
	data.Chart = buildTableChart(data, group)
	if q.Get("view") == "budget-outputs" {
		data.Chart.ValueLabel = "Pagu (Rp)"
		data.Chart.Title = "Pagu per " + group
	}
	if err := configureTableChart(data, q); err != nil {
		return nil, 400, err
	}
	data.Metrics = tableInsightMetrics(data, q)
	if q.Get("view") == "budget-outputs" {
		data.Metrics = []tableMetric{{Label: "Rincian Output", Value: float64(len(data.Records))}}
	}
	data.Query = q
	if q.Get("view") == "cmc" && q.Get("metric") == "inventory" {
		data.Period.Label = "Snapshot KCDB tersimpan"
		data.Period.Basis = "Tanggal publikasi ID; snapshot tidak menjadi riwayat stok tahunan"
	}
	return data, 200, nil
}
