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

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

const calibrationJSON = `jsonb_build_object('id',c.id,'function',COALESCE(c.fungsi_pengukuran,''),'calibrationType',COALESCE(c.jenis_kalibrasi,'UNKNOWN'),'calibratedAt',COALESCE(c.dikalibrasi_pada::text,''),'calibratedYear',COALESCE(c.tahun_kalibrasi,0),'dueAt',COALESCE(c.jatuh_tempo_berikutnya::text,''),'dueYear',COALESCE(c.tahun_jatuh_tempo,0),'dueText',COALESCE(c.teks_jadwal_sumber,''),'certificate',COALESCE(c.nomor_sertifikat,''),'provider',COALESCE(c.penyedia,''),'result',COALESCE(c.ringkasan_hasil,''),'source',COALESCE(c.referensi_sumber,''),'notes',COALESCE(c.catatan,''),'recordedAt',c.dibuat_pada)`
const versionJSON = `jsonb_build_object('id',v.id,'sequence',v.urutan,'label',COALESCE(v.label_versi,''),'issuedAt',COALESCE(v.tanggal_dokumen::text,''),'issuedYear',COALESCE(v.tahun_dokumen,0),'sourceUrl',COALESCE(v.url_sumber,''),'source',v.referensi_sumber,'checksum',COALESCE(v.checksum_sha256,''),'fileName',COALESCE(v.nama_berkas,''),'hasFile',v.lampiran_id IS NOT NULL,'recordedAt',v.dibuat_pada)`
const assetsQuery = `SELECT jsonb_build_object('id',a.id,'laboratoryId',a.laboratorium_id,'labName',l.nama,'assetCode',a.kode_alat,'name',a.nama,'manufacturer',COALESCE(a.pabrikan,''),'model',COALESCE(a.model,''),'serial',COALESCE(a.nomor_seri,''),'category',COALESCE(a.kategori,''),'range',COALESCE(a.rentang_pengukuran,''),'unit',COALESCE(a.satuan,''),'location',COALESCE(a.lokasi,''),'condition',COALESCE(a.status::text,''),'state',a.status_rekaman,'revision',a.revisi,'fields',a.lingkup_penggunaan,'source',COALESCE(a.referensi_sumber,''),'sourceScheduleText',COALESCE(a.metadata->>'jadwalSumber',''),'notes',COALESCE(a.catatan,''),'updatedAt',a.diperbarui_pada,'schedules',COALESCE((SELECT jsonb_agg(` + calibrationJSON + ` ORDER BY COALESCE(c.fungsi_pengukuran,'')) FROM (SELECT DISTINCT ON (COALESCE(fungsi_pengukuran,'')) * FROM kalibrasi_alat WHERE alat_laboratorium_id=a.id ORDER BY COALESCE(fungsi_pengukuran,''),dibuat_pada DESC,id DESC) c),'[]'::jsonb),'latest',(SELECT ` + calibrationJSON + ` FROM kalibrasi_alat c WHERE c.alat_laboratorium_id=a.id ORDER BY c.dibuat_pada DESC,c.id DESC LIMIT 1)) FROM alat_laboratorium a JOIN laboratorium l ON l.id=a.laboratorium_id WHERE a.laboratorium_id=ANY($1::uuid[]) ORDER BY a.nama,a.kode_alat`
const documentsQuery = `SELECT jsonb_build_object('id',d.id,'laboratoryId',d.laboratorium_id,'labName',l.nama,'title',d.judul,'code',COALESCE(d.kode_dokumen,''),'kind',d.jenis,'state',d.status_rekaman,'revision',d.revisi,'fields',d.lingkup_penggunaan,'notes',COALESCE(d.catatan,''),'updatedAt',d.diperbarui_pada,'assetCount',(SELECT count(*) FROM dokumen_alat ad WHERE ad.dokumen_id=d.id),'latest',(SELECT ` + versionJSON + ` FROM versi_dokumen_laboratorium v WHERE v.dokumen_id=d.id ORDER BY v.urutan DESC LIMIT 1)) FROM dokumen_laboratorium d JOIN laboratorium l ON l.id=d.laboratorium_id WHERE d.laboratorium_id=ANY($1::uuid[]) ORDER BY d.judul,d.id`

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
func findAsset(items []Asset, id string) (Asset, error) {
	for _, v := range items {
		if v.ID == id {
			return v, nil
		}
	}
	return Asset{}, fail(404, "Alat tidak ditemukan dalam akses akun")
}
func findDocument(items []Document, id string) (Document, error) {
	for _, v := range items {
		if v.ID == id {
			return v, nil
		}
	}
	return Document{}, fail(404, "Dokumen tidak ditemukan dalam akses akun")
}
func (api *API) overview(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	assets, err := loadRows[Asset](r.Context(), api.db, assetsQuery, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	documents, err := loadRows[Document](r.Context(), api.db, documentsQuery, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	assets, err = filterCanonical(api, r, ids, assets, "ASSET", func(a Asset) string { return a.ID })
	if err == nil {
		documents, err = filterCanonical(api, r, ids, documents, "DOCUMENT", func(d Document) string { return d.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"laboratories": a.labs, "assets": assets, "documents": documents})
}
func filteredAssets(items []Asset, r *http.Request) ([]Asset, error) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	state, field, due := r.URL.Query().Get("state"), r.URL.Query().Get("field"), r.URL.Query().Get("due")
	if len(q) > 200 || state != "" && !slices.Contains(states, state) || len(field) > 80 || !slices.Contains([]string{"", "exact", "year", "unknown"}, due) {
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
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	state, field, kind := r.URL.Query().Get("state"), r.URL.Query().Get("field"), r.URL.Query().Get("kind")
	if len(q) > 200 || state != "" && !slices.Contains(states, state) || kind != "" && !slices.Contains(kinds, kind) || len(field) > 80 {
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
	items, err := loadRows[Asset](r.Context(), api.db, assetsQuery, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	item, err := findAsset(items, id)
	if err != nil {
		respondError(w, err)
		return
	}
	calibrations, err := loadRows[Calibration](r.Context(), api.db, `SELECT `+calibrationJSON+` FROM kalibrasi_alat c WHERE c.alat_laboratorium_id=$1::uuid ORDER BY c.dibuat_pada DESC,c.id DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	documents, err := loadRows[Document](r.Context(), api.db, strings.Replace(documentsQuery, "WHERE d.laboratorium_id=ANY($1::uuid[])", "WHERE d.laboratorium_id=ANY($1::uuid[]) AND EXISTS(SELECT 1 FROM dokumen_alat ad WHERE ad.dokumen_id=d.id AND ad.alat_id=$2::uuid)", 1), ids, id)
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
	items, err := loadRows[Document](r.Context(), api.db, documentsQuery, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	item, err := findDocument(items, id)
	if err != nil {
		respondError(w, err)
		return
	}
	versions, err := loadRows[Version](r.Context(), api.db, `SELECT `+versionJSON+` FROM versi_dokumen_laboratorium v WHERE v.dokumen_id=$1::uuid ORDER BY v.urutan DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	assets, err := loadRows[Asset](r.Context(), api.db, strings.Replace(assetsQuery, "WHERE a.laboratorium_id=ANY($1::uuid[])", "WHERE a.laboratorium_id=ANY($1::uuid[]) AND EXISTS(SELECT 1 FROM dokumen_alat ad WHERE ad.alat_id=a.id AND ad.dokumen_id=$2::uuid)", 1), ids, id)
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
