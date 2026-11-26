package sistu

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

// RegisterMaintenanceRoutes extends the existing Sistu authorization boundary.
func (api *API) RegisterMaintenanceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/sistu/maintenance", api.maintenanceList)
	mux.HandleFunc("GET /api/sistu/maintenance/summary", api.maintenanceSummary)
	mux.HandleFunc("GET /api/sistu/maintenance/export", api.maintenanceExport)
	mux.HandleFunc("GET /api/sistu/maintenance/{id}", api.maintenanceDetail)
	mux.HandleFunc("POST /api/sistu/maintenance", api.maintenanceSave)
	mux.HandleFunc("PUT /api/sistu/maintenance/{id}", api.maintenanceSave)
	mux.HandleFunc("POST /api/sistu/maintenance/{id}/complete", api.completeRecalibration)
	mux.HandleFunc("GET /api/sistu/recalibration/overview", api.recalibrationOverview)
	mux.HandleFunc("POST /api/sistu/maintenance/import/preview", api.maintenanceImportPreview)
	mux.HandleFunc("POST /api/sistu/maintenance/import/apply", api.maintenanceImportApply)
	mux.HandleFunc("GET /api/sistu/recalibration-plans", api.maintenanceList)
}

const maintenanceRowsSQL = `SELECT jsonb_build_object('id',r.id,'versionId',v.id,'laboratoryId',r.laboratorium_id,'labName',l.nama,'kind',r.jenis,'sourceKey',r.kunci_sumber,'revision',r.revisi,'data',v.data,'hash',v.hash_isi,'recordedAt',v.dibuat_pada,'workflowEvidence',` + externalCalibrationEvidenceJSON + `,'completion',` + recalibrationCompletionJSON + `) FROM rencana_pemeliharaan_lab r JOIN laboratorium l ON l.id=r.laboratorium_id JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.laboratorium_id=ANY($1::uuid[]) ORDER BY v.dibuat_pada DESC,r.id LIMIT 5001`

func (api *API) maintenanceExport(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[maintenanceRecord](r.Context(), api.db, maintenanceRowsSQL, ids)
	if err == nil && len(items) > 5000 {
		err = fail(400, "Persempit cakupan sebelum mengekspor")
	}
	if err == nil {
		items, err = maintenanceFilter(r, items)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	rows, detail, evidenceRows := [][]string{}, [][]string{}, [][]string{}
	detailHeaders := []string{"ID", "Jenis", "Revisi", "Nama", "Tahun sumber", "Periode sumber", "Jatuh tempo tanggal", "Jatuh tempo tahun", "Status", "Jenis biaya", "Biaya Rp", "Penyedia", "ID alat", "Sumber", "Catatan"}
	recalibration := r.URL.Query().Get("kind") == "RECALIBRATION_PLAN"
	if recalibration {
		detailHeaders = append(detailHeaders, "Bulan jadwal", "Tanggal realisasi", "Spesifikasi", "Merek", "Nomor seri", "Interval (tahun)", "Jumlah baris alat", "Sel sumber")
		detailHeaders = append(detailHeaders, externalCalibrationExportHeaders...)
	}
	yearText := func(y int) string {
		if y == 0 {
			return ""
		}
		return strconv.Itoa(y)
	}
	for i, item := range items {
		v := item.Data
		amount := ""
		if v.CostRupiah != nil {
			amount = strconv.FormatInt(*v.CostRupiah, 10)
		}
		rows = append(rows, []string{strconv.Itoa(i + 1), item.LabName, v.Name, amount})
		line := []string{item.ID, item.Kind, strconv.Itoa(item.Revision), v.Name, yearText(v.Year), v.Period, v.DueAt, yearText(v.DueYear), v.State, v.CostKind, amount, v.Provider, v.AssetID, v.Source, v.Notes}
		if recalibration {
			month, serial, interval, members, cell := "", "", "", "", ""
			if d := v.Recalibration; d != nil {
				month, serial, interval = yearText(d.Month), d.Serial, yearText(d.IntervalYears)
				members = yearText(max(1, len(d.Members)))
				if d.Source != nil {
					cell = d.Source.Cell
					if d.Source.Range != "" {
						cell = d.Source.Range
					}
				}
			}
			line = append(line, month, v.At, v.Specification, v.Manufacturer, serial, interval, members, cell)
			line = append(line, externalCalibrationExport(v)...)
			for _, proof := range item.WorkflowEvidence {
				evidenceRows = append(evidenceRows, []string{item.ID, item.VersionID, strconv.Itoa(item.Revision), proof.Purpose, proof.DocumentVersionID, proof.Target.ParentID, proof.Target.Title, proof.Target.Label, proof.Target.Checksum, proof.Target.Source, proof.Target.SourceURL, strconv.FormatBool(proof.Target.HasFile), proof.Section})
			}
		}
		detail = append(detail, line)
	}
	sheets := []exportSheet{{"Rincian", detailHeaders, detail}}
	if recalibration {
		sheets = append(sheets, exportSheet{"Bukti proses", []string{"ID rencana", "ID versi rencana", "Revisi", "Kegunaan", "ID versi dokumen", "ID dokumen", "Judul saat ditautkan", "Label versi", "SHA256", "Sumber", "URL sumber", "Berkas tersimpan", "Bagian"}, evidenceRows})
	}
	if err = exportBook(w, "Pemeliharaan dan rencana rekalibrasi; nilai sumber dipertahankan. Biaya proses terpisah; total pengiriman/aktual hanya dihitung jika komponennya lengkap. Tahap dan tanggal kosong tidak disimpulkan dari sumber atau penyedia. Bukti dipatok ke versi dokumen, bukan pernyataan keabsahan sertifikat.", "pemeliharaan-rekalibrasi-sistu.xlsx", []string{"No", "Lab", "Pemeliharaan / standar", "Biaya (Rp)"}, rows, sheets...); err != nil {
		respondError(w, err)
	}
}
func maintenanceFilter(r *http.Request, items []maintenanceRecord) ([]maintenanceRecord, error) {
	kind := r.URL.Query().Get("kind")
	if strings.Contains(r.URL.Path, "recalibration-plans") {
		kind = "RECALIBRATION_PLAN"
	}
	if kind != "" && kind != "MAINTENANCE" && kind != "RECALIBRATION_PLAN" {
		return nil, fail(400, "Jenis rekaman tidak valid")
	}
	years, err := reportingperiod.Parse(r.URL.Query().Get("year"))
	if err != nil {
		return nil, fail(400, "Pilihan tahun tidak valid")
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if len(q) > 200 {
		return nil, fail(400, "Pencarian terlalu panjang")
	}
	result := []maintenanceRecord{}
	for _, item := range items {
		if kind != "" && kind != item.Kind || !reportingperiod.Contains(years, item.Data.Year) || item.Data.State == "ARCHIVED" && r.URL.Query().Get("archived") != "1" {
			continue
		}
		if q != "" {
			search := item.Data.Name + " " + item.Data.Source + " " + item.Data.Notes
			if d := item.Data.Recalibration; d != nil {
				search += " " + d.Serial + " " + item.Data.Provider
				for _, member := range d.Members {
					search += " " + member.Name + " " + member.Serial
				}
			}
			if !strings.Contains(strings.ToLower(search), q) {
				continue
			}
		}
		result = append(result, item)
	}
	return result, nil
}
func (api *API) maintenanceList(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[maintenanceRecord](r.Context(), api.db, maintenanceRowsSQL, ids)
	if err == nil && len(items) > 5000 {
		err = fail(400, "Persempit cakupan lab sebelum membuka register")
	}
	if err == nil {
		items, err = maintenanceFilter(r, items)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	assets, err := loadRows[Asset](r.Context(), api.db, assetsQuery, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"items": items, "labs": a.labs, "assets": assets, "canEdit": true, "notes": []string{"Biaya estimasi, realisasi dan nilai yang belum diketahui dibaca terpisah.", "Rencana rekalibrasi tidak mengubah riwayat sertifikat kalibrasi alat. Tahun atau rentang bulan tetap sesuai ketelitian sumber."}})
}
func (api *API) maintenanceSummary(w http.ResponseWriter, r *http.Request) {
	request := r.Clone(r.Context())
	u := *r.URL
	request.URL = &u
	q := request.URL.Query()
	if code := maintenanceLabKey(q.Get("lab")); code != "" {
		q.Set("lab", code)
	}
	request.URL.RawQuery = q.Encode()
	a, ids, _, err := api.aggregateScope(request)
	if err != nil {
		respondError(w, err)
		return
	}
	years, err := reportingperiod.Parse(r.URL.Query().Get("year"))
	if err != nil {
		respondError(w, fail(400, "Pilihan tahun tidak valid"))
		return
	}
	// Only aggregates cross the director boundary; no descriptions or sources.
	rows, err := api.db.Query(r.Context(), `SELECT r.laboratorium_id::text,r.jenis,COALESCE(v.data->>'year','0'),v.data->>'state',v.data->>'costKind',count(*),count(NULLIF(v.data->>'costRupiah','')),sum(NULLIF(v.data->>'costRupiah','')::bigint) FROM rencana_pemeliharaan_lab r JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.laboratorium_id=ANY($1::uuid[]) AND v.data->>'state'<>'ARCHIVED' AND (cardinality($2::int[])=0 OR COALESCE(NULLIF(v.data->>'year','')::int,0)=ANY($2::int[])) GROUP BY 1,2,3,4,5 ORDER BY 1,2,3`, ids, years)
	if err != nil {
		respondError(w, err)
		return
	}
	defer rows.Close()
	result := []map[string]any{}
	for rows.Next() {
		var lab, kind, year, state, cost string
		var count, known int
		var total *int64
		if err = rows.Scan(&lab, &kind, &year, &state, &cost, &count, &known, &total); err != nil {
			respondError(w, err)
			return
		}
		result = append(result, map[string]any{"laboratoryId": lab, "kind": kind, "year": year, "state": state, "costKind": cost, "count": count, "knownCost": known, "amountRupiah": total})
	}
	if err = rows.Err(); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"rows": result, "labs": a.labs, "selectedYears": years, "unit": "rekaman unik menurut jenis, tahun dan kategori biaya", "subscopeBasis": "Seluruh sublingkup dalam lab yang dipilih; rencana belum dipetakan ke rincian sublingkup."})
}
func (api *API) maintenanceDetail(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[maintenanceRecord](r.Context(), api.db, maintenanceRowsSQL, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	var item *maintenanceRecord
	for i := range items {
		if items[i].ID == id {
			item = &items[i]
			break
		}
	}
	if item == nil {
		respondError(w, fail(404, "Rekaman tidak tersedia dalam lab Anda"))
		return
	}
	history, err := loadRows[map[string]any](r.Context(), api.db, `SELECT jsonb_build_object('versionId',v.id,'revision',v.urutan,'data',v.data,'reason',v.alasan,'recordedAt',v.dibuat_pada,'workflowEvidence',`+externalCalibrationEvidenceJSON+`) FROM versi_rencana_pemeliharaan_lab v WHERE rekaman_id=$1::uuid ORDER BY urutan DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"item": item, "history": history})
}
func (api *API) maintenanceSave(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var input maintenanceInput
	if err := decode(w, r, &input); err != nil {
		respondError(w, err)
		return
	}
	if err := input.validate(); err != nil {
		respondError(w, err)
		return
	}
	id := r.PathValue("id")
	if id != "" && !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas tidak valid"))
		return
	}
	if id == "" && (strings.HasPrefix(input.SourceKey, "calendar:") || input.Data.Recalibration != nil && input.Data.Recalibration.Source != nil) {
		respondError(w, fail(400, "Sel sumber Excel hanya dapat ditetapkan melalui impor"))
		return
	}
	tx, a, err := api.writeTransaction(r, input.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if input.Kind == "RECALIBRATION_PLAN" {
		if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,75))`, input.LaboratoryID); err != nil {
			respondError(w, err)
			return
		}
	}
	id, revision, replayed, err := maintenanceStore(r, tx, a, input, id)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"id": id, "revision": revision, "replayed": replayed})
}
func maintenanceStore(r *http.Request, tx pgx.Tx, a access, input maintenanceInput, id string) (string, int, bool, error) {
	hash := requestHash("maintenance:"+id, input)
	if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,73))`, input.RequestID); err != nil {
		return "", 0, false, err
	}
	var priorID, priorActor, priorHash string
	var priorRevision int
	err := tx.QueryRow(r.Context(), `SELECT rekaman_id::text,aktor_id::text,hash_permintaan,urutan FROM versi_rencana_pemeliharaan_lab WHERE id_permintaan=$1::uuid`, input.RequestID).Scan(&priorID, &priorActor, &priorHash, &priorRevision)
	if err == nil {
		if priorHash != hash || priorActor != a.userID || id != "" && priorID != id {
			return "", 0, false, fail(409, "Kunci permintaan telah digunakan untuk perubahan lain")
		}
		return priorID, priorRevision, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", 0, false, err
	}
	if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,74))`, input.LaboratoryID+":"+input.Kind+":"+input.SourceKey); err != nil {
		return "", 0, false, err
	}
	var current int
	var lab, kind, key string
	if id != "" {
		err = tx.QueryRow(r.Context(), `SELECT laboratorium_id::text,jenis,kunci_sumber,revisi FROM rencana_pemeliharaan_lab WHERE id=$1::uuid FOR UPDATE`, id).Scan(&lab, &kind, &key, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", 0, false, fail(404, "Rekaman tidak tersedia")
		}
		if err != nil {
			return "", 0, false, err
		}
		if lab != input.LaboratoryID || kind != input.Kind || key != input.SourceKey {
			return "", 0, false, fail(409, "Lab, jenis dan identitas sumber tidak dapat diubah")
		}
	} else {
		err = tx.QueryRow(r.Context(), `SELECT id::text,revisi FROM rencana_pemeliharaan_lab WHERE laboratorium_id=$1::uuid AND jenis=$2 AND kunci_sumber=$3 FOR UPDATE`, input.LaboratoryID, input.Kind, input.SourceKey).Scan(&id, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			if input.Revision != 0 {
				return "", 0, false, fail(409, "Rekaman sumber belum tersedia")
			}
			err = tx.QueryRow(r.Context(), `INSERT INTO rencana_pemeliharaan_lab(laboratorium_id,jenis,kunci_sumber) VALUES($1::uuid,$2,$3) RETURNING id::text`, input.LaboratoryID, input.Kind, input.SourceKey).Scan(&id)
		}
		if err != nil {
			return "", 0, false, err
		}
	}
	if current != input.Revision {
		return "", 0, false, fail(409, "Rekaman telah berubah. Muat ulang preview sebelum menyimpan.")
	}
	if current > 0 {
		var completed bool
		if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM penyelesaian_rekalibrasi WHERE rencana_id=$1::uuid)`, id).Scan(&completed); err != nil {
			return "", 0, false, err
		}
		if completed {
			return "", 0, false, fail(409, "Rencana telah diselesaikan dan dipatok ke riwayat kalibrasi. Riwayat ini tidak dapat diubah.")
		}
	}
	if input.Kind == "RECALIBRATION_PLAN" && current > 0 {
		var prior maintenanceData
		err = tx.QueryRow(r.Context(), `SELECT data FROM versi_rencana_pemeliharaan_lab WHERE rekaman_id=$1::uuid AND urutan=$2`, id, current).Scan(&prior)
		if err != nil {
			return "", 0, false, err
		}
		previous, edited := prior.Recalibration, input.Data.Recalibration
		if previous != nil && edited == nil {
			return "", 0, false, fail(409, "Muat ulang formulir untuk mempertahankan rincian jadwal")
		}
		if previous != nil && previous.Source != nil {
			if edited.Source == nil || *previous.Source != *edited.Source ||
				prior.SourceChecksum != input.Data.SourceChecksum || prior.SourceSheet != input.Data.SourceSheet || prior.SourceRow != input.Data.SourceRow {
				return "", 0, false, fail(409, "Identitas sel sumber Excel tidak dapat diubah")
			}
		} else if edited != nil && edited.Source != nil {
			return "", 0, false, fail(400, "Sel sumber Excel hanya dapat ditetapkan melalui impor")
		}
		input.Data, err = preserveOmittedMemberLinks(prior, input.Data)
		if err != nil {
			return "", 0, false, err
		}
		if input.Data.ExternalCalibration == nil {
			input.Data.ExternalCalibration = prior.ExternalCalibration
		}
	}
	if input.Data.ExternalCalibration != nil {
		lab, _ := a.lab(input.LaboratoryID)
		if lab.Code != "SNSU-MASSA" {
			return "", 0, false, fail(403, "Proses kalibrasi eksternal tersedia untuk pilot Lab Massa")
		}
	}
	if input.Data.Recalibration != nil {
		lab, _ := a.lab(input.LaboratoryID)
		if lab.Directorate != "SNSU_MRB" {
			return "", 0, false, fail(403, "Kalender rekalibrasi tersedia untuk lab MRB")
		}
	}
	if err = validateMaintenanceAssetLinks(r, tx, input.LaboratoryID, input.Data); err != nil {
		return "", 0, false, err
	}
	evidence, err := resolveExternalCalibrationEvidence(r, tx, input.LaboratoryID, id, current, input.Data.ExternalCalibration)
	if err != nil {
		return "", 0, false, err
	}
	raw, _ := json.Marshal(input.Data)
	var versionID string
	err = tx.QueryRow(r.Context(), `INSERT INTO versi_rencana_pemeliharaan_lab(rekaman_id,urutan,alat_id,data,hash_isi,alasan,aktor_id,id_permintaan,hash_permintaan) VALUES($1::uuid,$2,NULLIF($3,'')::uuid,$4::jsonb,$5,$6,$7::uuid,$8::uuid,$9) RETURNING id::text`, id, current+1, input.Data.AssetID, raw, maintenanceBusinessHash(input.Data), input.Reason, a.userID, input.RequestID, hash).Scan(&versionID)
	if err == nil {
		err = storeMaintenanceMemberLinks(r, tx, versionID, input.Data)
	}
	if err == nil {
		err = storeExternalCalibrationEvidence(r, tx, versionID, evidence)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE rencana_pemeliharaan_lab SET revisi=$2 WHERE id=$1::uuid`, id, current+1)
	}
	return id, current + 1, false, err
}
