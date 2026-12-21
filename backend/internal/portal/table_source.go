package portal

import (
	"errors"
	"net/http"
	"net/url"
)

// A public reader produces a bounded JSON page. An internal table scan consumes
// authorized source rows directly under the caller's publication and scope.
// Both paths run the same validation, source selection and access checks.
type recordReader func(*http.Request, *tableScan) (any, int, error)

func serveRecordPage(w http.ResponseWriter, r *http.Request, read recordReader) {
	w.Header().Set("Cache-Control", "no-store")
	body, status, err := read(r, nil)
	if err != nil {
		body = map[string]string{"error": err.Error()}
	}
	writeJSON(w, status, body)
}

type tableScan struct {
	query     url.Values
	data      *tableData
	normalize func(map[string]any) tableRow
	page      *historyPage
}

// PostgreSQL LIMIT NULL streams the full source in one statement. No URL
// parameter can request this mode from a public record endpoint.
func (s *tableScan) limit(size int) any {
	if s != nil {
		return nil
	}
	return size
}

func (s *tableScan) add(record map[string]any) {
	row := s.normalize(record)
	if s.page != nil {
		s.page.accept(row)
		return
	}
	s.data.Records = append(s.data.Records, row)
}

func (c certificateRecord) fields() map[string]any {
	return map[string]any{
		"certificate": c.Certificate, "order": c.Order, "field": c.Field,
		"directorate": c.Directorate, "relation": c.Relation,
		"owner": c.Owner, "authorized": c.Authorized,
	}
}

func (s *tableScan) mrqRecords(rows []mrqRecordRow, page, size int, columns []string, amount int64) any {
	if s == nil {
		return mrqPaginate(rows, page, size, columns, amount)
	}
	s.data, s.normalize = tableNormalizer("mrq", s.query, columns)
	for _, row := range rows {
		cells := make([]any, len(row.Cells))
		for i, value := range row.Cells {
			cells[i] = value
		}
		s.add(map[string]any{
			"id": row.ID, "sourceId": row.SourceID, "sourceTable": row.SourceTable,
			"cells": cells, "details": row.Details,
		})
	}
	return nil
}

func (api *spartaAPI) scanTableSource(r *http.Request, query url.Values, paged bool, contract dashboardChartContract) (*tableScan, int, error) {
	view := query.Get("view")
	var read recordReader
	var columns []string
	switch view {
	case "history":
		read = api.readCertificateRecords
		if isServiceCertificateSource(query) {
			read = api.readServiceCertificateRecords
		}
	case "sparta":
		read = api.readInsightRecords
	case "activities":
		read = api.readActivityRecords
		columns = activityDefinitions[query.Get("kind")].Columns
	case "validated":
		read = api.readValidatedActivityRecords
		if isServiceRevisionSource(query) {
			read = api.readServiceRevisionRecords
		}
	case "mrq":
		read = api.readMrqDashboardRecords
	default:
		return nil, http.StatusBadRequest, errors.New("Tabel tidak valid")
	}

	scan := &tableScan{query: query}
	if view != "mrq" {
		scan.data, scan.normalize = tableNormalizer(view, query, columns)
	}
	if paged && view == "history" {
		scan.page = newHistoryPage(r, scan.data, contract)
	}
	// The table matches all normalized fields, not just a public endpoint's
	// search columns. Apply search and pagination only after normalization.
	source := r.Clone(r.Context())
	q := source.URL.Query()
	q.Set("page", "1")
	q.Set("q", "")
	source.URL.RawQuery = q.Encode()
	_, status, err := read(source, scan)
	if err != nil {
		return nil, status, err
	}
	if scan.data == nil {
		return nil, http.StatusServiceUnavailable, errors.New("Data tabel belum tersedia")
	}
	return scan, http.StatusOK, nil
}
