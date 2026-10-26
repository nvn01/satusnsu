package portal

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

func executiveWorkbook(items []reportCertificate, requests []explorationRequest, data executiveData) (*excelize.File, error) {
	content, err := executiveWorkbookBytes(items, requests, data)
	if err != nil {
		return nil, err
	}
	return excelize.OpenReader(bytes.NewReader(content))
}

func (api *spartaAPI) executiveExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	year, err := executiveYear(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "Tahun tidak valid"})
		return
	}
	select {
	case reportExportLimit <- struct{}{}:
		defer func() { <-reportExportLimit }()
	default:
		w.Header().Set("Retry-After", "5")
		writeJSON(w, 429, map[string]string{"error": "Ekspor sedang disiapkan. Coba lagi sesaat."})
		return
	}
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(90 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeJSON(w, 503, map[string]string{"error": "Ekspor belum dapat disiapkan"})
		return
	}
	items, err := api.fetchReportCertificates(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber sertifikat belum tersedia"})
		return
	}
	requests, reference, err := api.fetchServiceRequests(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Sumber permohonan belum tersedia"})
		return
	}
	data := aggregateExecutive(items, requests, year, directorateScope(r.Context()), reference)
	content, err := executiveWorkbookBytes(items, requests, data)
	if err == nil {
		content, err = api.appendSubscopeReport(r, content, year, directorateScope(r.Context()))
	}
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Rekap belum dapat disiapkan"})
		return
	}
	scope := strings.TrimPrefix(directorateScope(r.Context()), "SNSU_")
	if scope == "" {
		scope = "Deputi-SNSU"
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="Rekap-%s-%d.xlsx"`, scope, year))
	w.Header().Set("X-Export-Rows", strconv.Itoa(len(items)))
	w.Write(content)
}
