package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

const calibrationJSON = `jsonb_build_object('id',c.id,'function',COALESCE(c.fungsi_pengukuran,''),'calibrationType',COALESCE(c.jenis_kalibrasi,'UNKNOWN'),'calibratedAt',COALESCE(c.dikalibrasi_pada::text,''),'calibratedYear',COALESCE(c.tahun_kalibrasi,0),'dueAt',COALESCE(c.jatuh_tempo_berikutnya::text,''),'dueYear',COALESCE(c.tahun_jatuh_tempo,0),'dueText',COALESCE(c.teks_jadwal_sumber,''),'certificate',COALESCE(c.nomor_sertifikat,''),'provider',COALESCE(c.penyedia,''),'result',COALESCE(c.ringkasan_hasil,''),'source',COALESCE(c.referensi_sumber,''),'notes',COALESCE(c.catatan,''),'recordedAt',c.dibuat_pada)`
const versionJSON = `jsonb_build_object('id',v.id,'sequence',v.urutan,'label',COALESCE(v.label_versi,''),'issuedAt',COALESCE(v.tanggal_dokumen::text,''),'issuedYear',COALESCE(v.tahun_dokumen,0),'sourceUrl',COALESCE(v.url_sumber,''),'source',v.referensi_sumber,'checksum',COALESCE(v.checksum_sha256,''),'fileName',COALESCE(v.nama_berkas,''),'hasFile',v.lampiran_id IS NOT NULL,'recordedAt',v.dibuat_pada)`
// All projections start inside the authorized lab set. Detail and linked-record
// reads add predicates before ordering or building JSON for unrelated records.
const assetSelect = `SELECT jsonb_build_object('id',a.id,'laboratoryId',a.laboratorium_id,'labName',l.nama,'assetCode',a.kode_alat,'name',a.nama,'manufacturer',COALESCE(a.pabrikan,''),'model',COALESCE(a.model,''),'serial',COALESCE(a.nomor_seri,''),'category',COALESCE(a.kategori,''),'range',COALESCE(a.rentang_pengukuran,''),'unit',COALESCE(a.satuan,''),'location',COALESCE(a.lokasi,''),'condition',COALESCE(a.status::text,''),'state',a.status_rekaman,'revision',a.revisi,'fields',a.lingkup_penggunaan,'source',COALESCE(a.referensi_sumber,''),'sourceScheduleText',COALESCE(a.metadata->>'jadwalSumber',''),'notes',COALESCE(a.catatan,''),'updatedAt',a.diperbarui_pada,'schedules',COALESCE((SELECT jsonb_agg(` + calibrationJSON + ` ORDER BY COALESCE(c.fungsi_pengukuran,'')) FROM (SELECT DISTINCT ON (COALESCE(fungsi_pengukuran,'')) * FROM kalibrasi_alat WHERE alat_laboratorium_id=a.id ORDER BY COALESCE(fungsi_pengukuran,''),dibuat_pada DESC,id DESC) c),'[]'::jsonb),'latest',(SELECT ` + calibrationJSON + ` FROM kalibrasi_alat c WHERE c.alat_laboratorium_id=a.id ORDER BY c.dibuat_pada DESC,c.id DESC LIMIT 1)) FROM alat_laboratorium a JOIN laboratorium l ON l.id=a.laboratorium_id WHERE a.laboratorium_id=ANY($1::uuid[])`
const assetOrder = ` ORDER BY a.nama,a.kode_alat,a.id`
const assetsQuery = assetSelect + assetOrder
const scopedAssets = assetSelect + ` AND ($2::uuid[] IS NULL OR a.id=ANY($2))` + assetOrder
const assetByID = assetSelect + ` AND a.id=$2::uuid`

const documentSelect = `SELECT jsonb_build_object('id',d.id,'laboratoryId',d.laboratorium_id,'labName',l.nama,'title',d.judul,'code',COALESCE(d.kode_dokumen,''),'kind',d.jenis,'state',d.status_rekaman,'revision',d.revisi,'fields',d.lingkup_penggunaan,'notes',COALESCE(d.catatan,''),'updatedAt',d.diperbarui_pada,'assetCount',(SELECT count(*) FROM dokumen_alat ad WHERE ad.dokumen_id=d.id),'latest',(SELECT ` + versionJSON + ` FROM versi_dokumen_laboratorium v WHERE v.dokumen_id=d.id ORDER BY v.urutan DESC LIMIT 1)) FROM dokumen_laboratorium d JOIN laboratorium l ON l.id=d.laboratorium_id WHERE d.laboratorium_id=ANY($1::uuid[])`
const documentOrder = ` ORDER BY d.judul,d.id`
const documentsQuery = documentSelect + documentOrder
const scopedDocuments = documentSelect + ` AND ($2::uuid[] IS NULL OR d.id=ANY($2))` + documentOrder
const documentByID = documentSelect + ` AND d.id=$2::uuid`

func loadRows[T any](ctx context.Context, db querier, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		var v T
		if err = json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (api *API) scope(r *http.Request) (access, []string, error) {
	a, err := api.authorize(r.Context(), r, api.db)
	if err != nil {
		return a, nil, err
	}
	// Directors use the aggregate endpoint. Operational records and evidence
	// are scoped to current laboratory managers, including on direct URLs.
	a.labs = slices.DeleteFunc(a.labs, func(l Lab) bool { return !l.CanEdit })
	if len(a.labs) == 0 {
		return a, nil, fail(403, "Akun ini melihat rekap Sistu; rincian dikelola PIC laboratorium")
	}
	ids, err := a.filter(r)
	return a, ids, err
}
// loadScopedRecord is for primary-key lookups only. An inaccessible record
// and a missing record must remain indistinguishable.
func loadScopedRecord[T any](ctx context.Context, db querier, query string, labs []string, id, missing string) (T, error) {
	var item T
	var raw []byte
	err := db.QueryRow(ctx, query, labs, id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, fail(404, missing)
	}
	if err != nil {
		return item, err
	}
	err = json.Unmarshal(raw, &item)
	return item, err
}

// A register needs field choices from both catalogs but full rows only from
// the displayed one. Archived entries remain available to the state filter.
const assetFields = `SELECT ARRAY(SELECT DISTINCT unnest(lingkup_penggunaan) FROM alat_laboratorium
 WHERE laboratorium_id=ANY($1::uuid[]) AND ($2::uuid[] IS NULL OR id=ANY($2)))`
const documentFields = `SELECT ARRAY(SELECT DISTINCT unnest(lingkup_penggunaan) FROM dokumen_laboratorium
 WHERE laboratorium_id=ANY($1::uuid[]) AND ($2::uuid[] IS NULL OR id=ANY($2)))`

// Linking uses the latest version for search and disambiguation only. Leave
// file metadata, URLs, notes and history on the detail and download routes.
const documentOptions = `SELECT jsonb_build_object('id',d.id,'laboratoryId',d.laboratorium_id,
 'title',d.judul,'code',COALESCE(d.kode_dokumen,''),'state',d.status_rekaman,
 'latest',(SELECT jsonb_build_object('id',v.id,'issuedAt',COALESCE(v.tanggal_dokumen::text,''),
 'issuedYear',COALESCE(v.tahun_dokumen,0),'source',v.referensi_sumber)
 FROM versi_dokumen_laboratorium v WHERE v.dokumen_id=d.id ORDER BY v.urutan DESC LIMIT 1))
 FROM dokumen_laboratorium d WHERE d.laboratorium_id=ANY($1::uuid[])
 AND d.status_rekaman<>'ARCHIVED' AND ($2::uuid[] IS NULL OR d.id=ANY($2))` + documentOrder

func (api *API) overview(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	// Older clients request the complete catalog. A workspace that only needs
	// membership or one register can skip building the other JSON projections.
	catalog := r.URL.Query().Get("catalog")
	switch catalog {
	case "", "access", "assets", "documents", "document-options":
	default:
		respondError(w, fail(400, "Pilihan katalog tidak valid"))
		return
	}
	resolver, err := api.selectedSubscope(r, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	requested, err := requestedRegisterPage(r.URL.Query())
	if err != nil {
		respondError(w, err)
		return
	}
	if requested > 0 {
		page, err := loadRegisterPage(r, api.db, catalog, requested, a.labs, ids, resolver.FilterIDs("ASSET"), resolver.FilterIDs("DOCUMENT"))
		if err != nil {
			respondError(w, err)
			return
		}
		respond(w, 200, page)
		return
	}
	if catalog == "document-options" {
		options, err := loadRows[json.RawMessage](r.Context(), api.db, documentOptions, ids, resolver.FilterIDs("DOCUMENT"))
		if err != nil {
			respondError(w, err)
			return
		}
		respond(w, 200, map[string]any{"laboratories": a.labs, "documents": options, "assets": []Asset{}})
		return
	}
	assets := []Asset{}
	documents := []Document{}
	if catalog == "" || catalog == "assets" {
		assets, err = loadRows[Asset](r.Context(), api.db, scopedAssets, ids, resolver.FilterIDs("ASSET"))
		if err != nil {
			respondError(w, err)
			return
		}
	}
	if catalog == "" || catalog == "documents" {
		documents, err = loadRows[Document](r.Context(), api.db, scopedDocuments, ids, resolver.FilterIDs("DOCUMENT"))
		if err != nil {
			respondError(w, err)
			return
		}
	}
	result := map[string]any{"laboratories": a.labs, "assets": assets, "documents": documents}
	if r.URL.Query().Get("includeRelatedFields") == "1" && (catalog == "assets" || catalog == "documents") {
		query, kind := documentFields, "DOCUMENT"
		if catalog == "documents" {
			query, kind = assetFields, "ASSET"
		}
		var fields []string
		if err := api.db.QueryRow(r.Context(), query, ids, resolver.FilterIDs(kind)).Scan(&fields); err != nil {
			respondError(w, err)
			return
		}
		result["relatedFields"] = fields
	}
	respond(w, 200, result)
}
func filteredAssets(items []Asset, r *http.Request) ([]Asset, error) {
	query := r.URL.Query()
	q := strings.ToLower(strings.TrimSpace(query.Get("q")))
	state, field, due := query.Get("state"), query.Get("field"), query.Get("due")
	if utf8.RuneCountInString(q) > 200 || state != "" && !slices.Contains(states, state) || utf8.RuneCountInString(field) > 80 || !slices.Contains([]string{"", "exact", "year", "unknown"}, due) {
		return nil, fail(400, "Filter tidak valid")
	}
	out := []Asset{}
	for _, v := range items {
		if state == "" && v.State == "ARCHIVED" || state != "" && v.State != state || field != "" && !slices.Contains(v.Fields, field) {
			continue
		}
		searchable := []string{v.Name, v.AssetCode, v.Serial, v.Manufacturer, v.Model, v.Location}
		if v.Serial != "" {
			searchable = append(searchable, "SN"+v.Serial, "SN "+v.Serial)
		}
		if q != "" && !strings.Contains(strings.ToLower(strings.Join(searchable, " ")), q) {
			continue
		}
		matched := due == ""
		schedules := assetSchedules(v)
		if len(schedules) == 0 && due == "unknown" {
			matched = true
		}
		for _, c := range schedules {
			precision := "unknown"
			if c.DueAt != "" {
				precision = "exact"
			} else if c.DueYear != 0 {
				precision = "year"
			}
			if precision == due {
				matched = true
			}
		}
		if !matched {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}
func filteredDocuments(items []Document, r *http.Request) ([]Document, error) {
	query := r.URL.Query()
	q := strings.ToLower(strings.TrimSpace(query.Get("q")))
	state, field, kind := query.Get("state"), query.Get("field"), query.Get("kind")
	if utf8.RuneCountInString(q) > 200 || state != "" && !slices.Contains(states, state) || kind != "" && !slices.Contains(kinds, kind) || utf8.RuneCountInString(field) > 80 {
		return nil, fail(400, "Filter tidak valid")
	}
	out := []Document{}
	for _, v := range items {
		if state == "" && v.State == "ARCHIVED" || state != "" && v.State != state || field != "" && !slices.Contains(v.Fields, field) || kind != "" && v.Kind != kind {
			continue
		}
		searchable := []string{v.Title, v.Code, v.Notes}
		if v.Latest != nil {
			searchable = append(searchable, v.Latest.FileName, v.Latest.Source)
		}
		if q != "" && !strings.Contains(strings.ToLower(strings.Join(searchable, " ")), q) {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}
func assetSchedules(v Asset) []Calibration {
	if len(v.Schedules) > 0 {
		return v.Schedules
	}
	if v.Latest != nil {
		return []Calibration{*v.Latest}
	}
	return []Calibration{}
}
func paginate[T any](items []T, page int) ([]T, int) {
	pages := max(1, (len(items)+19)/20)
	start := min((page-1)*20, len(items))
	return items[start:min(start+20, len(items))], pages
}
func (api *API) listAssets(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Asset](r.Context(), api.db, assetsQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "ASSET", func(a Asset) string { return a.ID })
	}
	if err == nil {
		items, err = filteredAssets(items, r)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	page := pageNumber(r)
	part, pages := paginate(items, page)
	respond(w, 200, map[string]any{"laboratories": a.labs, "items": part, "page": page, "pages": pages, "total": len(items)})
}
func (api *API) listDocuments(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Document](r.Context(), api.db, documentsQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "DOCUMENT", func(d Document) string { return d.ID })
	}
	if err == nil {
		items, err = filteredDocuments(items, r)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	page := pageNumber(r)
	part, pages := paginate(items, page)
	respond(w, 200, map[string]any{"laboratories": a.labs, "items": part, "page": page, "pages": pages, "total": len(items)})
}
func loadHistory(ctx context.Context, db querier, id string, document bool) ([]Event, error) {
	column := "alat_id"
	if document {
		column = "dokumen_id"
	}
	return loadRows[Event](ctx, db, `SELECT jsonb_build_object('id',e.id,'revision',e.revisi,'kind',e.jenis,'actor',COALESCE(u.nama_tampilan,'Impor sumber'),'recordedAt',e.dicatat_pada,'snapshot',e.rekaman) FROM riwayat_sistu e LEFT JOIN pengguna u ON u.id=e.aktor_id WHERE e.`+column+`=$1::uuid ORDER BY e.revisi DESC`, id)
}
func (api *API) assetDetail(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	item, err := loadScopedRecord[Asset](r.Context(), api.db, assetByID, ids, id, "Alat tidak ditemukan dalam akses akun")
	if err != nil {
		respondError(w, err)
		return
	}
	calibrations, err := loadRows[Calibration](r.Context(), api.db, `SELECT `+calibrationJSON+` FROM kalibrasi_alat c WHERE c.alat_laboratorium_id=$1::uuid ORDER BY c.dibuat_pada DESC,c.id DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	documents, err := loadRows[Document](r.Context(), api.db, documentSelect+` AND EXISTS(SELECT 1 FROM dokumen_alat ad WHERE ad.dokumen_id=d.id AND ad.alat_id=$2::uuid)`+documentOrder, ids, id)
	if err != nil {
		respondError(w, err)
		return
	}
	history, err := loadHistory(r.Context(), api.db, id, false)
	if err != nil {
		respondError(w, err)
		return
	}
	plans, err := loadRows[maintenanceRecord](r.Context(), api.db, assetRelatedPlansSQL, item.LaboratoryID, id)
	if err != nil {
		respondError(w, err)
		return
	}
	lab, _ := a.lab(item.LaboratoryID)
	respond(w, 200, map[string]any{"item": item, "calibrations": calibrations, "documents": documents, "history": history, "relatedPlans": plans, "canEdit": lab.CanEdit})
}
func (api *API) documentDetail(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	item, err := loadScopedRecord[Document](r.Context(), api.db, documentByID, ids, id, "Dokumen tidak ditemukan dalam akses akun")
	if err != nil {
		respondError(w, err)
		return
	}
	versions, err := loadRows[Version](r.Context(), api.db, `SELECT `+versionJSON+` FROM versi_dokumen_laboratorium v WHERE v.dokumen_id=$1::uuid ORDER BY v.urutan DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	assets, err := loadRows[Asset](r.Context(), api.db, assetSelect+` AND EXISTS(SELECT 1 FROM dokumen_alat ad WHERE ad.alat_id=a.id AND ad.dokumen_id=$2::uuid)`+assetOrder, ids, id)
	if err != nil {
		respondError(w, err)
		return
	}
	history, err := loadHistory(r.Context(), api.db, id, true)
	if err != nil {
		respondError(w, err)
		return
	}
	lab, _ := a.lab(item.LaboratoryID)
	respond(w, 200, map[string]any{"item": item, "versions": versions, "assets": assets, "history": history, "canEdit": lab.CanEdit})
}
func (api *API) download(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	version := r.PathValue("version")
	if err != nil || !uuidPattern.MatchString(version) {
		respondError(w, fail(400, "Identitas versi tidak valid"))
		return
	}
	if err = api.sourceVersionAccessible(r.Context(), version); err != nil {
		respondError(w, err)
		return
	}
	var name, media string
	var data []byte
	err = api.db.QueryRow(r.Context(), `SELECT a.nama_berkas,COALESCE(a.jenis_media,'application/octet-stream'),b.isi FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id JOIN lampiran a ON a.id=v.lampiran_id JOIN isi_berkas_sistu b ON b.lampiran_id=a.id WHERE d.id=$1::uuid AND v.id=$2::uuid AND d.laboratorium_id=ANY($3::uuid[])`, id, version, ids).Scan(&name, &media, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(w, fail(404, "Berkas tidak tersedia dalam akses akun"))
		return
	}
	if err != nil {
		respondError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", media)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.WriteHeader(200)
	_, _ = w.Write(data)
}

type exportSheet struct {
	name    string
	headers []string
	rows    [][]string
}

func exportBook(w http.ResponseWriter, title, name string, headers []string, rows [][]string, extra ...exportSheet) error {
	book := excelize.NewFile()
	defer book.Close()
	_ = book.SetSheetName("Sheet1", "Data")
	style, _ := book.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"183E57"}, Pattern: 1}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"}})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = book.SetCellStr("Data", cell, h)
		_ = book.SetCellStyle("Data", cell, cell, style)
	}
	for r, row := range rows {
		for c, value := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = book.SetCellStr("Data", cell, value)
		}
	}
	last, _ := excelize.ColumnNumberToName(len(headers))
	_ = book.SetColWidth("Data", "A", last, 24)
	_ = book.SetPanes("Data", &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	if len(rows) > 0 {
		_ = book.AutoFilter("Data", fmt.Sprintf("A1:%s%d", last, len(rows)+1), nil)
	}
	_, _ = book.NewSheet("Keterangan")
	for i, text := range []string{title, "Ekspor mengikuti filter dan cakupan akun. Jadwal bertahun saja tetap bertahun.", "Draf sumber dan kondisi tercatat bukan pengesahan kelayakan. Status dokumen bukan keputusan akreditasi.", "Catatan terakhir adalah yang paling akhir dicatat. Seluruh riwayat tersedia pada rincian."} {
		_ = book.SetCellStr("Keterangan", fmt.Sprintf("A%d", i+1), text)
	}
	_ = book.SetColWidth("Keterangan", "A", "A", 110)
	for _, sheet := range extra {
		if _, err := book.NewSheet(sheet.name); err != nil {
			return err
		}
		for i, h := range sheet.headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			_ = book.SetCellStr(sheet.name, cell, h)
			_ = book.SetCellStyle(sheet.name, cell, cell, style)
		}
		for r, row := range sheet.rows {
			for c, value := range row {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
				_ = book.SetCellStr(sheet.name, cell, value)
			}
		}
		end, _ := excelize.ColumnNumberToName(len(sheet.headers))
		_ = book.SetColWidth(sheet.name, "A", end, 26)
		_ = book.SetPanes(sheet.name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
		if len(sheet.rows) > 0 {
			_ = book.AutoFilter(sheet.name, "A1:"+end+strconv.Itoa(len(sheet.rows)+1), nil)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(buffer.Bytes())
	return err
}
func (api *API) exportAssets(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Asset](r.Context(), api.db, assetsQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "ASSET", func(a Asset) string { return a.ID })
	}
	if err == nil {
		items, err = filteredAssets(items, r)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	rows := [][]string{}
	for _, a := range items {
		due, calibration, certificate := "Belum tercatat", "Belum tercatat", ""
		dueParts, calParts, certParts, typeParts := []string{}, []string{}, []string{}, []string{}
		for _, c := range assetSchedules(a) {
			prefix := ""
			if c.Function != "" {
				prefix = c.Function + ": "
			}
			d := describeDate(c.DueAt, c.DueYear)
			if c.DueAt == "" && c.DueYear == 0 && c.DueText != "" {
				d = c.DueText
			}
			dueParts = append(dueParts, prefix+d)
			calParts = append(calParts, prefix+describeDate(c.CalibratedAt, c.CalibratedYear))
			typeParts = append(typeParts, prefix+c.CalibrationType)
			if c.Certificate != "" {
				certParts = append(certParts, prefix+c.Certificate)
			}
		}
		if len(dueParts) > 0 {
			due = strings.Join(dueParts, "\n")
			calibration = strings.Join(calParts, "\n")
			certificate = strings.Join(certParts, "\n")
		} else if a.SourceScheduleText != "" {
			due = a.SourceScheduleText
		}
		rows = append(rows, []string{a.AssetCode, a.Name, a.Manufacturer, a.Model, a.Serial, a.Range, a.Unit, a.Location, strings.Join(a.Fields, "; "), a.Condition, a.State, calibration, due, certificate, a.Source, a.Notes, a.LabName, strings.Join(typeParts, "\n")})
	}
	if err = exportBook(w, "Peralatan laboratorium; jenis kalibrasi UNKNOWN tidak disimpulkan dari nama penyedia atau sumber.", "peralatan-sistu.xlsx", []string{"Kode alat", "Nama", "Pabrikan", "Model", "Serial", "Rentang", "Satuan", "Lokasi", "Lingkup", "Kondisi tercatat", "Status rekaman", "Kalibrasi terakhir dicatat", "Jadwal berikutnya", "Sertifikat", "Sumber", "Catatan", "Laboratorium", "Jenis kalibrasi terakhir dicatat"}, rows); err != nil {
		return
	}
}
func (api *API) exportDocuments(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Document](r.Context(), api.db, documentsQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "DOCUMENT", func(d Document) string { return d.ID })
	}
	if err == nil {
		items, err = filteredDocuments(items, r)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	rows := [][]string{}
	for _, d := range items {
		label, date, source, url, hash := "", "Belum tercatat", "", "", ""
		if d.Latest != nil {
			label = d.Latest.Label
			date = describeDate(d.Latest.IssuedAt, d.Latest.IssuedYear)
			source = d.Latest.Source
			url = d.Latest.SourceURL
			hash = d.Latest.Checksum
		}
		rows = append(rows, []string{d.Title, d.Code, d.Kind, d.State, label, date, strings.Join(d.Fields, "; "), source, url, hash, d.Notes, d.LabName})
	}
	if err = exportBook(w, "Dokumen laboratorium", "dokumen-sistu.xlsx", []string{"Judul", "Kode", "Jenis", "Status rekaman", "Versi sumber", "Tanggal/tahun sumber", "Lingkup", "Referensi sumber", "Tautan sumber", "SHA256", "Catatan", "Laboratorium"}, rows); err != nil {
		return
	}
}
