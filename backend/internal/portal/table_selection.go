package portal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

// Bound client-supplied IDs independently of the number of matching rows.
const maxSelectionIDs = 100000

type tableSelectionKey struct{}

// Exclude mode represents all matching rows except the explicitly unchecked
// IDs, so selecting every result does not send the entire dataset to the client.
type tableSelection struct {
	Mode string   `json:"mode"`
	IDs  []string `json:"ids"`
}

type tableRequestBody struct {
	Selection  *tableSelection `json:"selection,omitempty"`
	ChartImage []byte          `json:"chartImage,omitempty"`
}

func prepareTableRequest(w http.ResponseWriter, r *http.Request, allowImage bool) (*http.Request, []byte, error) {
	query := r.URL.Query()
	scope := query.Get("exportScope")
	if scope != "" && scope != "all" && scope != "filtered" && scope != "selected" {
		return nil, nil, errors.New("Pilihan ekspor tidak valid")
	}
	var body tableRequestBody
	if r.Method == http.MethodPost {
		contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			return nil, nil, errors.New("Permintaan ekspor tidak valid")
		}
		switch contentType {
		case "application/json":
			r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF {
				return nil, nil, errors.New("Permintaan ekspor tidak valid atau terlalu besar")
			}
		case "image/png":
			if !allowImage {
				return nil, nil, errors.New("Gambar ekspor tidak valid")
			}
			r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
			body.ChartImage, err = io.ReadAll(r.Body)
			if err != nil || len(body.ChartImage) == 0 {
				return nil, nil, errors.New("Gambar ekspor tidak valid atau terlalu besar")
			}
		default:
			return nil, nil, errors.New("Permintaan ekspor tidak valid")
		}
	}
	if (!allowImage && len(body.ChartImage) > 0) || len(body.ChartImage) > 8<<20 {
		return nil, nil, errors.New("Gambar ekspor tidak valid atau terlalu besar")
	}
	if scope == "selected" {
		if body.Selection == nil {
			return nil, nil, errors.New("Pilih baris yang ingin diekspor")
		}
		selection := body.Selection
		if selection.Mode != "include" && selection.Mode != "exclude" || len(selection.IDs) > maxSelectionIDs || selection.Mode == "include" && len(selection.IDs) == 0 {
			return nil, nil, errors.New("Pilihan baris tidak valid")
		}
		seen := map[string]bool{}
		for _, id := range selection.IDs {
			if id == "" || len(id) > 200 || seen[id] {
				return nil, nil, errors.New("Pilihan baris tidak valid")
			}
			seen[id] = true
		}
	} else if body.Selection != nil {
		return nil, nil, errors.New("Pilihan baris membutuhkan ekspor terpilih")
	}
	if scope == "all" {
		// Retain the dashboard/source filters that define the opened table.
		// Only the additional table search, category and date limits are bypassed.
		query.Del("q")
		query.Del("executorName")
		query.Del("executorId")
		query.Del("stage")
		query.Del("from")
		query.Del("to")
		query.Del("category")
		query.Del("filters")
		query.Del("bounds")
	}
	request := r.Clone(context.WithValue(r.Context(), tableSelectionKey{}, body.Selection))
	copyURL := *r.URL
	request.URL = &copyURL
	request.URL.RawQuery = query.Encode()
	return request, body.ChartImage, nil
}

func selectTableRows(data *tableData, r *http.Request) error {
	selection, _ := r.Context().Value(tableSelectionKey{}).(*tableSelection)
	if selection == nil {
		return nil
	}
	requested := map[string]bool{}
	for _, id := range selection.IDs {
		requested[id] = true
	}
	found := map[string]bool{}
	rows := make([]tableRow, 0, len(data.Records))
	undated := 0
	for _, row := range data.Records {
		matched := requested[row.ID]
		if matched {
			found[row.ID] = true
		}
		if matched == (selection.Mode == "include") {
			rows = append(rows, row)
			if row.Date == "" {
				undated++
			}
		}
	}
	// IDs must belong to the authorized source and current table filter result.
	// Never silently drop stale IDs or export rows from another source table.
	if len(found) != len(requested) {
		return errors.New("Pilihan baris sudah berubah. Muat ulang tabel dan pilih kembali")
	}
	data.Records, data.Total, data.Undated = rows, len(rows), undated
	return nil
}
