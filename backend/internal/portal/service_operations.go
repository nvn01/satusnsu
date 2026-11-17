package portal

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

type serviceOperationsReview struct {
	Orders             int `json:"orders"`
	CurrentSnapshot    int `json:"currentSnapshot"`
	HistoricalOnly     int `json:"historicalOnly"`
	WithoutOrderNumber int `json:"withoutOrderNumber"`
}

// Run after year, lab, customer, subscope, facets and search, before pagination.
func summarizeServiceOperations(data *tableData) *serviceOperationsReview {
	review := &serviceOperationsReview{Orders: len(data.Records)}
	for _, row := range data.Records {
		if row.Groups["Cakupan pembaruan"] == "Tercakup backup terbaru" {
			review.CurrentSnapshot++
		} else {
			review.HistoricalOnly++
		}
		if row.Groups["No. Order"] == "" {
			review.WithoutOrderNumber++
		}
	}
	return review
}

func operationDay(p explorationRequest, phase string) (string, string) {
	switch phase {
	case "measurement-start":
		return p.Started, "Mulai pengukuran"
	case "measurement-finish":
		return p.Finished, "Selesai pengukuran"
	case "report":
		return p.Reported, "Selesai laporan"
	case "supervision":
		return p.Supervised, "Penyeliaan"
	case "authorization":
		return p.CertificateDate, "Pengesahan"
	case "handover":
		return p.HandedOver, "Serah alat"
	}
	return "", ""
}

func (api *spartaAPI) serviceOperationTable(r *http.Request, year int, field string) (*tableData, int, error) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, 403, errors.New("Operasional Massa berada di luar cakupan TK")
	}
	if field != "massa" {
		return nil, 400, errors.New("Pilih Lab Massa untuk tahapan operasional")
	}
	if kind := r.URL.Query().Get("kind"); kind != "" && kind != "kalibrasi" {
		return nil, 400, errors.New("Tahapan operasional memerlukan order kalibrasi")
	}
	phase := r.URL.Query().Get("phase")
	if _, label := operationDay(explorationRequest{}, phase); label == "" {
		return nil, 400, errors.New("Tahap operasional tidak valid")
	}
	if value := r.URL.Query().Get("value"); value != "" && value != "count" {
		return nil, 400, errors.New("Tahapan operasional menghitung order")
	}
	items, _, err := api.fetchServiceRequests(r.Context())
	if err != nil {
		return nil, 503, errors.New("Data operasional belum dapat dimuat")
	}
	items = selectServiceRequests(items, 0, field, "kalibrasi")
	items, err = api.selectServiceSubscope(r, items, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan sublingkup belum dapat dimuat")
	}
	return buildServiceOperationTable(items, year, phase), 200, nil
}

func buildServiceOperationTable(items []explorationRequest, year int, phase string) *tableData {
	_, label := operationDay(explorationRequest{}, phase)
	data := newExplorationTable(label+" per bulan · Massa", "Tanggal "+label, []tableColumn{
		{"No. Order", "text"}, {"Alat / Skema", "text"}, {"Bidang", "text"}, {"Status SPARTA", "text"},
		{"Tanggal Daftar", "date"}, {"Tanggal Tahap", "date"},
	}, []string{"Bulan", "Bidang", "Status SPARTA"})
	data.DateCol = 5
	data.SourceLabel = "SPARTA · data layanan terpadu"
	data.GrainNote = "Satu baris adalah satu order dengan tanggal tahap tercatat. Tahun dan bulan mengikuti tanggal tahap, termasuk order yang didaftarkan pada tahun lain. Tanggal kosong/tidak valid tidak dihitung sebagai kegiatan. Grafik ini menghitung order, bukan penugasan atau jumlah petugas."
	for _, p := range items {
		raw, _ := operationDay(p, phase)
		day := tableDay(raw)
		if day == "" || year != 0 && day[:4] != strconv.Itoa(year) {
			continue
		}
		addExplorationRow(data, "operation:"+phase+":"+p.ID, p.SourceTable, p.SourceID, day,
			[]any{p.Order, p.Instrument, explorationLabName(p.Field), p.Status, p.Registered, day},
			map[string]string{"ID Permohonan": p.ID, "Tahap": label, "Tanggal Tahap": day})
	}
	return data
}
