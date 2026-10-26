package cmc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

type incomplete struct {
	SourceID     string  `json:"sourceId"`
	LaboratoryID string  `json:"laboratoryId"`
	Row          int     `json:"row"`
	Year         int     `json:"year"`
	DateText     *string `json:"dateText"`
}
type result struct {
	Records        []Record       `json:"records"`
	Total          int            `json:"total"`
	ScopeTotal     int            `json:"scopeTotal"`
	Page           int            `json:"page"`
	PageSize       int            `json:"pageSize"`
	Counts         map[string]int `json:"counts"`
	Verified       int            `json:"verified"`
	WithIdentifier int            `json:"withIdentifier"`
	Laboratories   []Lab          `json:"laboratories"`
	Years          []int          `json:"years"`
	Incomplete     []incomplete   `json:"incomplete"`
	Stock          []Stock        `json:"stock"`
	Inventory      []PublishedCMC `json:"inventory"`
	InventoryAsOf  *string        `json:"inventoryAsOf"`
	SubscopeNote   string         `json:"subscopeNote,omitempty"`
}
type filters struct {
	year        int
	lab         string
	status      string
	search      string
	page        int
	directorate string
}

func parseFilters(r *http.Request, authority access) (filters, error) {
	q := r.URL.Query()
	filter := filters{lab: q.Get("lab"), status: q.Get("status"), search: strings.ToLower(strings.TrimSpace(q.Get("q"))), page: 1, directorate: q.Get("directorate")}
	if year := q.Get("year"); year != "" && year != "0" {
		parsed, err := strconv.Atoi(year)
		if err != nil || parsed < 1950 || parsed > 2100 {
			return filter, fail(400, "Tahun pengajuan tidak valid")
		}
		filter.year = parsed
	}
	if page := q.Get("page"); page != "" {
		parsed, err := strconv.Atoi(page)
		if err != nil || parsed < 1 || parsed > 100000 {
			return filter, fail(400, "Halaman tidak valid")
		}
		filter.page = parsed
	}
	if filter.status != "" && !validStatus(filter.status) || !cleanText(filter.search, 200) {
		return filter, fail(400, "Filter CMC tidak valid")
	}
	if filter.directorate != "" && filter.directorate != "mrb" && filter.directorate != "tk" {
		return filter, fail(400, "Direktorat tidak valid")
	}
	if filter.directorate != "" {
		allowed := false
		for _, lab := range authority.labs {
			if lab.Directorate == "SNSU_"+strings.ToUpper(filter.directorate) {
				allowed = true
			}
		}
		if !allowed {
			return filter, fail(403, "Direktorat di luar akses akun")
		}
	}
	if filter.lab != "" {
		allowed := false
		for _, lab := range authority.labs {
			if lab.ID == filter.lab || lab.Field == filter.lab {
				filter.lab = lab.ID
				allowed = true
				break
			}
		}
		if !allowed {
			return filter, fail(403, "Laboratorium di luar akses akun")
		}
	}
	return filter, nil
}
func (api *API) records(ctx context.Context, authority access) ([]Record, error) {
	ids := []string{}
	for _, lab := range authority.labs {
		ids = append(ids, lab.ID)
	}
	rows, err := api.db.Query(ctx, `SELECT c.id::text,c.laboratorium_id::text,c.judul,c.kode_kemampuan,c.referensi_pengajuan_lokal,
  c.jenis_pengajuan,c.tahun_pengajuan,c.diajukan_pada::text,c.teks_tanggal_pengajuan,c.revisi_catatan,
  c.baris_impor_id::text,c.referensi_sumber,COALESCE(r.data_mentah,'{}'::jsonb),
  COALESCE((SELECT jsonb_agg(jsonb_build_object(
   'id',e.id::text,'revision',e.revisi,'status',e.kode_status,'text',e.teks_status,'setsCurrent',e.menjadi_status_terakhir,
   'occurredAt',e.tanggal_kejadian::text,'observedAsOf',e.tanggal_observasi_sumber::text,'recordedAt',e.dicatat_pada,
   'verifiedAt',e.diverifikasi_pada,'verification',e.metode_verifikasi,'actor',u.nama_tampilan,
   'sourceKind',e.jenis_sumber,'sourceReference',e.referensi_sumber,'sourceChecksum',e.checksum_sumber,'notes',e.catatan,
   'identifierBefore',e.identitas_sebelum,'identifierAfter',e.identitas_sesudah
  ) ORDER BY e.revisi) FROM riwayat_status_cmc e LEFT JOIN pengguna u ON u.id=e.aktor_id WHERE e.kemampuan_cmc_id=c.id),'[]'::jsonb)
  FROM kemampuan_cmc c LEFT JOIN baris_impor r ON r.id=c.baris_impor_id
  WHERE c.laboratorium_id=ANY($1::uuid[]) ORDER BY c.tahun_pengajuan DESC NULLS LAST,c.judul,c.id LIMIT 10001`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := []Record{}
	for rows.Next() {
		var record Record
		var raw, events []byte
		if err = rows.Scan(&record.ID, &record.LaboratoryID, &record.Title, &record.Identifier, &record.LocalReference, &record.SubmissionKind, &record.SubmissionYear, &record.SubmittedAt, &record.SubmissionDateText, &record.Revision, &record.SourceRowID, &record.SourceReference, &raw, &events); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &record.Raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(events, &record.Events); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(records) > 10000 {
		return nil, fail(503, "Register CMC memerlukan penyesuaian kapasitas. Tidak ada baris yang dipotong diam-diam.")
	}
	return records, nil
}
func (api *API) incompleteRows(ctx context.Context, authority access) ([]incomplete, error) {
	rows, err := api.db.Query(ctx, `SELECT r.id::text,r.nomor_baris_sumber,r.data_mentah->>'B',r.data_mentah->>'D'
  FROM baris_impor r JOIN batch_impor b ON b.id=r.batch_impor_id
  WHERE b.status='APPLIED' AND b.checksum_berkas='e2fa7bf2fbb0d656c9f588544dae022af8c4f4dbc3beb676c9c78c703f381f36'
  AND r.lembar_sumber='CMC Submission' AND r.nomor_baris_sumber BETWEEN 15 AND 19
  AND COALESCE(trim(r.data_mentah->>'C'),'')='' ORDER BY r.nomor_baris_sumber`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []incomplete{}
	for rows.Next() {
		var item incomplete
		var code string
		if err = rows.Scan(&item.SourceID, &item.Row, &code, &item.DateText); err != nil {
			return nil, err
		}
		item.Year = 2026
		field := map[string]string{"M": "massa", "P": "panjang", "AV": "akustik"}[code]
		for _, lab := range authority.labs {
			if lab.Field == field {
				item.LaboratoryID = lab.ID
				items = append(items, item)
			}
		}
	}
	return items, rows.Err()
}
func selectRecords(records []Record, labs []Lab, filter filters) result {
	output := result{Records: []Record{}, Counts: map[string]int{}, Page: filter.page, PageSize: 50, Laboratories: labs, Years: []int{}, Incomplete: []incomplete{}}
	knownYears := map[int]bool{}
	labByID := map[string]Lab{}
	for _, lab := range labs {
		labByID[lab.ID] = lab
	}
	for _, record := range records {
		if record.SubmissionYear != nil {
			knownYears[*record.SubmissionYear] = true
		}
		if filter.lab != "" && record.LaboratoryID != filter.lab || filter.year != 0 && (record.SubmissionYear == nil || *record.SubmissionYear != filter.year) || filter.directorate != "" && labByID[record.LaboratoryID].Directorate != "SNSU_"+strings.ToUpper(filter.directorate) {
			continue
		}
		text := record.Title
		if record.Identifier != nil {
			text += " " + *record.Identifier
		}
		if record.LocalReference != nil {
			text += " " + *record.LocalReference
		}
		if filter.search != "" && !strings.Contains(strings.ToLower(text), filter.search) {
			continue
		}
		latest := record.current()
		output.Counts[latest.Status]++
		output.ScopeTotal++
		if filter.status != "" && filter.status != latest.Status {
			continue
		}
		output.Total++
		if latest.VerifiedAt != nil {
			output.Verified++
		}
		if record.Identifier != nil {
			output.WithIdentifier++
		}
		output.Records = append(output.Records, record)
	}
	// Deterministic descending years without relying on map iteration.
	for year := 2100; year >= 1950; year-- {
		if knownYears[year] {
			output.Years = append(output.Years, year)
		}
	}
	return output
}
func (api *API) load(r *http.Request) (result, error) {
	authority, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		return result{}, err
	}
	filter, err := parseFilters(r, authority)
	if err != nil {
		return result{}, err
	}
	records, err := api.records(r.Context(), authority)
	if err != nil {
		return result{}, err
	}
	selected := r.URL.Query().Get("subscope") != "" || r.URL.Query().Get("measurement") != ""
	if selected {
		ids := []string{}
		for _, lab := range authority.labs {
			if (filter.lab == "" || filter.lab == lab.ID) && (filter.directorate == "" || lab.Directorate == "SNSU_"+strings.ToUpper(filter.directorate)) {
				ids = append(ids, lab.ID)
			}
		}
		resolver, e := subscope.LoadResolver(r.Context(), api.db, ids, r.URL.Query().Get("subscope"), r.URL.Query().Get("measurement"))
		if e != nil {
			if errors.Is(e, subscope.ErrInvalidSelection) {
				return result{}, fail(400, e.Error())
			}
			return result{}, e
		}
		filtered := []Record{}
		for _, record := range records {
			if resolver.Match("CMC", record.ID) {
				filtered = append(filtered, record)
			}
		}
		records = filtered
	}
	output := selectRecords(records, authority.labs, filter)
	output.Stock, err = api.stock(r.Context(), authority, filter)
	if err != nil {
		return result{}, err
	}
	output.Inventory, output.InventoryAsOf, err = api.inventory(r.Context(), authority, filter)
	if err != nil {
		return result{}, err
	}
	if selected {
		// Historical lab stock cannot be allocated to a sublingkup. Published
		// identifiers can be retained only through an exact mapped submission ID.
		output.Stock = []Stock{}
		identifiers := map[string]bool{}
		for _, record := range output.Records {
			if record.Identifier != nil {
				identifiers[*record.Identifier] = true
			}
		}
		inventory := []PublishedCMC{}
		for _, record := range output.Inventory {
			if identifiers[record.Identifier] {
				inventory = append(inventory, record)
			}
		}
		output.Inventory = inventory
		output.SubscopeNote = "Pengajuan mengikuti pemetaan sublingkup yang tercatat. Rekap jumlah CMC historis per lab belum dapat dibagi ke sublingkup; ID publik ditampilkan hanya bila cocok tepat dengan pengajuan yang dipetakan."
		return output, nil
	}
	incompleteRows, err := api.incompleteRows(r.Context(), authority)
	if err != nil {
		return result{}, err
	}
	for _, item := range incompleteRows {
		if (filter.lab == "" || filter.lab == item.LaboratoryID) && (filter.year == 0 || filter.year == item.Year) {
			allowed := true
			if filter.directorate != "" {
				allowed = false
				for _, lab := range authority.labs {
					if lab.ID == item.LaboratoryID && lab.Directorate == "SNSU_"+strings.ToUpper(filter.directorate) {
						allowed = true
					}
				}
			}
			if allowed {
				output.Incomplete = append(output.Incomplete, item)
			}
		}
	}
	return output, nil
}
func (api *API) list(w http.ResponseWriter, r *http.Request) {
	data, err := api.load(r)
	if err != nil {
		respondError(w, err)
		return
	}
	start := (data.Page - 1) * data.PageSize
	if start > len(data.Records) {
		start = len(data.Records)
	}
	end := start + data.PageSize
	if end > len(data.Records) {
		end = len(data.Records)
	}
	data.Records = data.Records[start:end]
	respond(w, 200, data)
}

// Director insights use the complete scoped register; list pagination stays intact
// for the existing operational CMC workspace.
func (api *API) insights(w http.ResponseWriter, r *http.Request) {
	data, err := api.load(r)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, data)
}
func (api *API) detail(w http.ResponseWriter, r *http.Request) {
	if !uuidPattern.MatchString(r.PathValue("id")) {
		respondError(w, fail(400, "Identitas catatan tidak valid"))
		return
	}
	authority, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		respondError(w, err)
		return
	}
	records, err := api.records(r.Context(), authority)
	if err != nil {
		respondError(w, err)
		return
	}
	for _, record := range records {
		if record.ID == r.PathValue("id") {
			related := []Record{}
			if record.Identifier != nil {
				base, _ := identityParts(*record.Identifier)
				for _, other := range records {
					if other.ID != record.ID && other.Identifier != nil {
						otherBase, _ := identityParts(*other.Identifier)
						if base != "" && base == otherBase {
							related = append(related, other)
						}
					}
				}
			}
			respond(w, 200, map[string]any{"record": record, "related": related, "canEdit": authority.editable(record.LaboratoryID)})
			return
		}
	}
	respondError(w, fail(404, "Catatan CMC tidak ditemukan dalam akses akun"))
}
