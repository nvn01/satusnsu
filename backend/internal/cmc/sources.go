package cmc

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
)

// Stock is an annual workbook observation, never a reconstructed submission count.
type Stock struct {
	LaboratoryID string   `json:"laboratoryId"`
	Year         int      `json:"year"`
	Value        *float64 `json:"value"`
	SourceRowID  string   `json:"sourceRowId"`
	SourceCell   string   `json:"sourceCell"`
}
type CmcRange struct {
	Lower *float64 `json:"lowerLimit"`
	Upper *float64 `json:"upperLimit"`
	Unit  string   `json:"unit"`
}

// PublishedCMC is a public snapshot, not an invented local submission/history.
type PublishedCMC struct {
	Identifier   string    `json:"identifier"`
	LaboratoryID string    `json:"laboratoryId"`
	LabCode      string    `json:"labCode"`
	Area         string    `json:"area"`
	Title        string    `json:"title"`
	Instrument   *string   `json:"instrument"`
	Range        *CmcRange `json:"range"`
	ApprovedOn   *string   `json:"approvedOn"`
	PublishedOn  *string   `json:"publishedOn"`
	Status       string    `json:"status"`
	SourceURL    string    `json:"sourceUrl"`
	SourceAPI    string    `json:"sourceApi"`
	ObservedAt   string    `json:"observedAt"`
	Checksum     string    `json:"checksum"`
}

func sourceLab(labs []Lab, filter filters, code string) *Lab {
	for _, lab := range labs {
		if lab.Code == code && (filter.lab == "" || filter.lab == lab.ID) && (filter.directorate == "" || lab.Directorate == "SNSU_"+strings.ToUpper(filter.directorate)) {
			return &lab
		}
	}
	return nil
}
func (api *API) stock(ctx context.Context, authority access, filter filters) ([]Stock, error) {
	rows, err := api.db.Query(ctx, `SELECT r.id::text,r.nomor_baris_sumber,r.data_mentah->>'I',r.data_mentah->>'J',r.data_mentah->>'K'
 FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
 WHERE b.status='APPLIED' AND b.checksum_berkas='e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36'
 AND r.lembar_sumber='CMC Submission' AND r.nomor_baris_sumber BETWEEN 5 AND 13 ORDER BY r.nomor_baris_sumber`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	output := []Stock{}
	codes := map[string]string{"MRQ": "SNSU-MASSA", "L": "SNSU-PANJANG", "AUV": "SNSU-AKUSTIK-VIBRASI", "RI": "SNSU-RADIASI-PENGION", "QM": "SNSU-KIMIA", "EM": "SNSU-KELISTRIKAN", "T": "SNSU-SUHU", "TF": "SNSU-WAKTU-FREKUENSI", "PR": "SNSU-FOTOMETRI-RADIOMETRI"}
	for rows.Next() {
		var id, code string
		var row int
		var first, last *string
		if err = rows.Scan(&id, &row, &code, &first, &last); err != nil {
			return nil, err
		}
		lab := sourceLab(authority.labs, filter, codes[code])
		if lab == nil {
			continue
		}
		for i, raw := range []*string{first, last} {
			year := 2025 + i
			if filter.year != 0 && year != filter.year {
				continue
			}
			var value *float64
			if raw != nil && strings.TrimSpace(*raw) != "" {
				n, e := strconv.ParseFloat(*raw, 64)
				if e != nil || n < 0 {
					return nil, fail(503, "Angka rekap CMC perlu dicocokkan dengan sumber")
				}
				value = &n
			}
			output = append(output, Stock{lab.ID, year, value, id, string(rune('J'+i)) + strconv.Itoa(row)})
		}
	}
	return output, rows.Err()
}
func (api *API) inventory(ctx context.Context, authority access, filter filters) ([]PublishedCMC, *string, error) {
	// An import's own source date, not the request time, identifies the snapshot.
	rows, err := api.db.Query(ctx, `SELECT r.data_ternormalisasi,b.tanggal_data_sumber::text
 FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
 WHERE b.id=(SELECT id FROM batch_impor WHERE sistem_sumber='KCDB' AND status='APPLIED' ORDER BY tanggal_data_sumber DESC,diunggah_pada DESC,id LIMIT 1)
 AND r.jenis_entitas_tujuan='CMC_KCDB' ORDER BY r.entitas_tujuan_id`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	output := []PublishedCMC{}
	var asOf *string
	seen := map[string]bool{}
	for rows.Next() {
		var body []byte
		var observed *string
		var item PublishedCMC
		if err = rows.Scan(&body, &observed); err != nil {
			return nil, nil, err
		}
		if err = json.Unmarshal(body, &item); err != nil {
			return nil, nil, err
		}
		asOf = observed
		lab := sourceLab(authority.labs, filter, item.LabCode)
		if lab == nil {
			continue
		}
		if seen[item.Identifier] || item.Status != "PUBLISHED" {
			return nil, nil, fail(503, "Daftar ID KCDB perlu dicocokkan dengan sumber")
		}
		seen[item.Identifier] = true
		item.LaboratoryID = lab.ID
		output = append(output, item)
	}
	return output, asOf, rows.Err()
}
