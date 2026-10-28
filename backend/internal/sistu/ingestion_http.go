package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (api *API) documentIngestions(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	rows, err := api.db.Query(r.Context(), `SELECT id::text,hasil-'items'-'text'-'environment',status,dibuat_pada::text,hasil_penerapan FROM ekstraksi_dokumen_sistu WHERE laboratorium_id=ANY($1::uuid[]) ORDER BY dibuat_pada DESC,id LIMIT 50`, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	defer rows.Close()
	items := []IngestionPreview{}
	for rows.Next() {
		var p IngestionPreview
		var raw, result []byte
		if err = rows.Scan(&p.ID, &raw, &p.Status, &p.CreatedAt, &result); err != nil {
			respondError(w, err)
			return
		}
		id, status, at := p.ID, p.Status, p.CreatedAt
		if json.Unmarshal(raw, &p) != nil {
			respondError(w, fail(503, "Preview tersimpan belum dapat dibaca"))
			return
		}
		p.ID = id
		p.Status = status
		p.CreatedAt = at
		if len(result) > 0 {
			_ = json.Unmarshal(result, &p.Result)
		}
		items = append(items, p)
	}
	if err = rows.Err(); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"items": items})
}

func (api *API) documentIngestionDetail(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := sourcePathID(r, "preview")
	if err != nil {
		respondError(w, err)
		return
	}
	var p IngestionPreview
	var raw, result []byte
	err = api.db.QueryRow(r.Context(), `SELECT hasil,status,dibuat_pada::text,hasil_penerapan FROM ekstraksi_dokumen_sistu WHERE id=$1::uuid AND laboratorium_id=ANY($2::uuid[])`, id, ids).Scan(&raw, &p.Status, &p.CreatedAt, &result)
	if errors.Is(err, pgx.ErrNoRows) {
		err = fail(404, "Preview tidak tersedia dalam lab ini")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	status, at := p.Status, p.CreatedAt
	if json.Unmarshal(raw, &p) != nil {
		respondError(w, fail(503, "Preview tersimpan tidak valid"))
		return
	}
	if err = api.sourceVersionAccessible(r.Context(), p.VersionID); err != nil {
		respondError(w, err)
		return
	}
	p.ID = id
	p.Status = status
	p.CreatedAt = at
	if len(result) > 0 {
		_ = json.Unmarshal(result, &p.Result)
	}
	respond(w, 200, p)
}

func (api *API) previewDocumentIngestion(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v struct {
		Common
		IngestionConfig
	}
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.Common.validate(); err != nil {
		respondError(w, err)
		return
	}
	if !uuidPattern.MatchString(v.VersionID) || !slices.Contains([]string{"INVENTORY", "ENVIRONMENT", "METADATA"}, v.Kind) || !text(v.Sheet, 160, false) || v.HeaderRow < 0 || v.HeaderRow > 1000 || v.EndRow < 0 || v.EndRow > 20000 || v.EndRow > 0 && v.EndRow <= v.HeaderRow || !text(v.Room, 240, false) || !text(v.ValueColumn, 3, false) {
		respondError(w, fail(400, "Jenis ekstraksi, versi atau pemetaan belum sesuai"))
		return
	}
	a, _, err := api.scope(r)
	if err == nil {
		err = a.writing(r, v.LaboratoryID)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	var data []byte
	var name, doc, source string
	err = api.db.QueryRow(r.Context(), `SELECT c.isi,COALESCE(v.nama_berkas,a.nama_berkas),d.id::text,v.referensi_sumber FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id JOIN lampiran a ON a.id=v.lampiran_id JOIN isi_berkas_sistu c ON c.lampiran_id=a.id WHERE v.id=$1::uuid AND d.laboratorium_id=$2::uuid AND d.status_rekaman<>'ARCHIVED'`, v.VersionID, v.LaboratoryID).Scan(&data, &name, &doc, &source)
	if errors.Is(err, pgx.ErrNoRows) {
		err = fail(409, "Isi versi dokumen belum tersedia. Ambil atau unggah berkas terlebih dahulu.")
	}
	if err == nil {
		err = api.sourceVersionAccessible(r.Context(), v.VersionID)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	p := IngestionPreview{Kind: v.Kind, VersionID: v.VersionID, LaboratoryID: v.LaboratoryID, DocumentID: doc, Source: source, Config: v.IngestionConfig, Status: "PREVIEW", Items: []InventoryCandidate{}, Warnings: []string{"Hasil ekstraksi adalah kandidat draf. PIC meninjau identitas, periode dan sumber sebelum diterapkan."}}
	if v.Kind == "METADATA" {
		p.Text, p.Warnings, err = extractSourceText(r.Context(), name, data)
	} else {
		if strings.ToLower(path.Ext(name)) != ".xlsx" {
			respondError(w, fail(400, "Impor terstruktur saat ini memakai XLSX. Berkas lama tetap disimpan sebagai bukti."))
			return
		}
		var sheet string
		var rows [][]string
		sheet, rows, err = workbookRows(data, v.Sheet)
		p.Config.Sheet = sheet
		if err == nil && v.EndRow > 0 {
			if v.EndRow > len(rows) {
				err = fail(400, "Baris terakhir melebihi isi sheet sumber")
			} else {
				rows = rows[:v.EndRow]
			}
		}
		if err == nil && v.Kind == "INVENTORY" {
			p.Items, err = inventoryCandidates(sheet, rows, v.HeaderRow)
			if err == nil {
				err = api.compareInventory(r.Context(), api.db, v.LaboratoryID, p.Items)
			}
		}
		if err == nil && v.Kind == "ENVIRONMENT" {
			p.Environment, err = environmentCandidate(v.IngestionConfig, sheet, rows, v.LaboratoryID, doc, source)
			p.Warnings = append(p.Warnings, "Pengamatan disimpan menurut urutan sumber. Timestamp dan batas mutu tidak diterka.")
		}
	}
	if err != nil {
		respondError(w, err)
		return
	}
	tx, a, err := api.writeTransaction(r, v.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	err = tx.QueryRow(r.Context(), `INSERT INTO ekstraksi_dokumen_sistu(laboratorium_id,versi_dokumen_id,jenis,konfigurasi,hasil,dibuat_oleh) VALUES($1::uuid,$2::uuid,$3,$4::jsonb,$5::jsonb,$6::uuid) RETURNING id::text,dibuat_pada::text`, v.LaboratoryID, v.VersionID, v.Kind, jsonBytes(p.Config), jsonBytes(p), a.userID).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, p)
}

func (api *API) compareInventory(ctx context.Context, db querier, lab string, items []InventoryCandidate) error {
	assets, err := loadRows[Asset](ctx, db, assetsQuery, []string{lab})
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for i := range items {
		v := &items[i]
		if v.Status == "INVALID" {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(v.Serial) + "|" + strings.TrimSpace(v.Manufacturer))
		if seen[key] {
			v.Status = "CONFLICT"
			v.Issue = "Nomor seri yang sama berulang pada preview; tinjau fungsi/identitas alat"
			continue
		}
		seen[key] = true
		matches := []Asset{}
		for _, a := range assets {
			if strings.EqualFold(strings.TrimSpace(a.Serial), v.Serial) && (v.Manufacturer == "" || a.Manufacturer == "" || strings.EqualFold(a.Manufacturer, v.Manufacturer)) {
				matches = append(matches, a)
			}
		}
		if len(matches) > 1 {
			v.Status = "CONFLICT"
			v.Issue = "Nomor seri cocok ke beberapa rekaman alat; pemetaan manual diperlukan"
			continue
		}
		if len(matches) == 0 {
			continue
		}
		a := matches[0]
		if a.State == "ARCHIVED" {
			v.Status = "CONFLICT"
			v.Issue = "Identitas cocok ke alat arsip; tinjau status terlebih dahulu"
			continue
		}
		v.ExistingID = a.ID
		v.ExistingRevision = a.Revision
		v.Before = map[string]string{"name": a.Name, "serial": a.Serial, "manufacturer": a.Manufacturer, "model": a.Model, "assetCode": a.AssetCode, "range": a.Range, "unit": a.Unit, "location": a.Location, "dueText": a.SourceScheduleText}
		v.Status = "SAME"
		for key, value := range map[string]string{"name": v.Name, "serial": v.Serial, "manufacturer": v.Manufacturer, "model": v.Model, "assetCode": v.AssetCode, "range": v.Range, "unit": v.Unit, "location": v.Location, "dueText": v.DueText} {
			if value != "" && value != v.Before[key] {
				v.Status = "CHANGED"
			}
		}
	}
	return nil
}

func (api *API) reviewDocumentIngestion(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := sourcePathID(r, "preview")
	if err != nil {
		respondError(w, err)
		return
	}
	var v struct {
		Common
		Decision     string `json:"decision"`
		SelectedRows []int  `json:"selectedRows"`
		AllowUpdates bool   `json:"allowUpdates"`
		Reason       string `json:"reason"`
	}
	if err = decode(w, r, &v); err == nil {
		err = v.Common.validate()
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if !slices.Contains([]string{"APPLY", "REJECT"}, v.Decision) || !text(v.Reason, 2000, true) || len(v.SelectedRows) > 2000 {
		respondError(w, fail(400, "Pilih keputusan dan cantumkan catatan review"))
		return
	}
	tx, a, err := api.writeTransaction(r, v.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var raw, result []byte
	var status, request, reviewer, reviewHash string
	hash := requestHash(r.URL.Path, v)
	err = tx.QueryRow(r.Context(), `SELECT hasil,status,COALESCE(id_permintaan::text,''),COALESCE(ditinjau_oleh::text,''),hasil_penerapan,COALESCE(hash_tinjauan,'') FROM ekstraksi_dokumen_sistu WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, id, v.LaboratoryID).Scan(&raw, &status, &request, &reviewer, &result, &reviewHash)
	if errors.Is(err, pgx.ErrNoRows) {
		err = fail(404, "Preview tidak tersedia dalam lab ini")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if status != "PREVIEW" {
		if request == v.RequestID && reviewer == a.userID && reviewHash == hash {
			var prior any
			_ = json.Unmarshal(result, &prior)
			respond(w, 200, prior)
			return
		}
		respondError(w, fail(409, "Preview sudah direview. Buat preview baru untuk perubahan berikutnya."))
		return
	}
	var p IngestionPreview
	if json.Unmarshal(raw, &p) != nil || p.LaboratoryID != v.LaboratoryID {
		respondError(w, fail(503, "Preview tersimpan tidak valid"))
		return
	}
	if err = api.sourceVersionAccessible(r.Context(), p.VersionID); err != nil {
		respondError(w, err)
		return
	}
	var documentLab string
	err = tx.QueryRow(r.Context(), `SELECT d.laboratorium_id::text FROM versi_dokumen_laboratorium x JOIN dokumen_laboratorium d ON d.id=x.dokumen_id WHERE x.id=$1::uuid AND d.status_rekaman<>'ARCHIVED' FOR SHARE OF d`, p.VersionID).Scan(&documentLab)
	if err != nil || documentLab != v.LaboratoryID {
		respondError(w, fail(409, "Dokumen sumber tidak lagi tersedia untuk diterapkan"))
		return
	}
	changes := map[string]any{"id": id, "status": "REJECTED", "created": 0, "updated": 0, "same": 0, "ids": []string{}}
	if v.Decision == "APPLY" {
		changes["status"] = "APPLIED"
		switch p.Kind {
		case "INVENTORY":
			if len(v.SelectedRows) == 0 {
				respondError(w, fail(400, "Pilih baris yang sudah direview"))
				return
			}
			chosen := map[int]bool{}
			for _, row := range v.SelectedRows {
				if chosen[row] {
					respondError(w, fail(400, "Pilihan baris berulang"))
					return
				}
				chosen[row] = true
			}
			ids := []string{}
			for _, candidate := range p.Items {
				if !chosen[candidate.Row] {
					continue
				}
				delete(chosen, candidate.Row)
				if candidate.Status == "INVALID" || candidate.Status == "CONFLICT" {
					respondError(w, fail(409, "Baris konflik/tidak valid tidak dapat diterapkan"))
					return
				}
				if candidate.Status == "CHANGED" && !v.AllowUpdates {
					respondError(w, fail(409, "Perubahan alat lama memerlukan persetujuan pembaruan"))
					return
				}
				assetID, kind, e := applyInventoryCandidate(r, tx, a, p, candidate)
				if e != nil {
					respondError(w, e)
					return
				}
				ids = append(ids, assetID)
				changes[kind] = changes[kind].(int) + 1
			}
			if len(chosen) > 0 {
				respondError(w, fail(400, "Pilihan baris tidak ada pada preview"))
				return
			}
			changes["ids"] = ids
		case "ENVIRONMENT":
			if p.Environment == nil {
				respondError(w, fail(409, "Preview pengamatan belum lengkap"))
				return
			}
			env := *p.Environment
			env.Common = Common{LaboratoryID: v.LaboratoryID, RequestID: v.RequestID}
			if err = env.validate(); err != nil {
				respondError(w, err)
				return
			}
			var envID string
			var same bool
			envID, same, err = applyEnvironmentCandidate(r, tx, a, env)
			if err != nil {
				respondError(w, err)
				return
			}
			if same {
				changes["same"] = 1
			} else {
				changes["created"] = 1
			}
			changes["ids"] = []string{envID}
		case "METADATA":
			changes["note"] = "Teks kandidat telah direview; dokumen tetap draf dan tidak menjadi pengesahan teknis otomatis."
		default:
			respondError(w, fail(400, "Jenis preview tidak didukung"))
			return
		}
	}
	_, err = tx.Exec(r.Context(), `UPDATE ekstraksi_dokumen_sistu SET status=$2,ditinjau_oleh=$3::uuid,ditinjau_pada=now(),id_permintaan=$4::uuid,hasil_penerapan=$5::jsonb,alasan_tinjauan=$6,hash_tinjauan=$7 WHERE id=$1::uuid`, id, changes["status"], a.userID, v.RequestID, jsonBytes(changes), v.Reason, hash)
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sumber_sistu(laboratorium_id,ekstraksi_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,'EXTRACTION_REVIEWED',$4::jsonb)`, v.LaboratoryID, id, a.userID, jsonBytes(map[string]any{"decision": v.Decision, "reason": v.Reason, "changes": changes}))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, changes)
}

func newIngestionRequest(r *http.Request, tx pgx.Tx) (string, error) {
	var id string
	err := tx.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&id)
	return id, err
}
func keepSourceValue(next, prior string) string {
	if next == "" {
		return prior
	}
	return next
}

func applyInventoryCandidate(r *http.Request, tx pgx.Tx, a access, p IngestionPreview, c InventoryCandidate) (string, string, error) {
	id := c.ExistingID
	kind := "created"
	revision := 0
	_, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,9))`, p.LaboratoryID+":"+strings.ToLower(c.Serial))
	if err != nil {
		return "", "", err
	}
	input := AssetInput{Common: Common{LaboratoryID: p.LaboratoryID}, Name: c.Name, Serial: c.Serial, Manufacturer: c.Manufacturer, Model: c.Model, AssetCode: c.AssetCode, Range: c.Range, Unit: c.Unit, Location: c.Location, State: "DRAFT", Source: p.Source + " · " + c.Cell, Fields: []string{}, Notes: "Hasil impor direview PIC; kondisi alat tidak ditetapkan otomatis."}
	if id != "" {
		assets, err := loadRows[Asset](r.Context(), tx, strings.Replace(assetsQuery, "WHERE a.laboratorium_id=ANY($1::uuid[])", "WHERE a.laboratorium_id=ANY($1::uuid[]) AND a.id=$2::uuid", 1), []string{p.LaboratoryID}, id)
		if err != nil {
			return "", "", err
		}
		if len(assets) != 1 {
			return "", "", fail(409, "Alat tujuan tidak lagi tersedia")
		}
		old := assets[0]
		if err = tx.QueryRow(r.Context(), `SELECT revisi FROM alat_laboratorium WHERE id=$1::uuid FOR UPDATE`, id).Scan(&revision); err != nil {
			return "", "", err
		}
		if revision != c.ExistingRevision || old.State == "ARCHIVED" {
			return "", "", fail(409, "Alat berubah setelah preview. Buat preview baru.")
		}
		if c.Status == "SAME" {
			return id, "same", nil
		}
		kind = "updated"
		input.Manufacturer = keepSourceValue(input.Manufacturer, old.Manufacturer)
		input.Model = keepSourceValue(input.Model, old.Model)
		input.AssetCode = keepSourceValue(input.AssetCode, old.AssetCode)
		input.Range = keepSourceValue(input.Range, old.Range)
		input.Unit = keepSourceValue(input.Unit, old.Unit)
		input.Location = keepSourceValue(input.Location, old.Location)
		input.Fields = old.Fields
		input.Condition = old.Condition
		input.Notes = old.Notes
	}
	input.RequestID, err = newIngestionRequest(r, tx)
	if err != nil {
		return "", "", err
	}
	input.Revision = revision
	if input.AssetCode == "" {
		input.AssetCode = "IMP-" + strings.ToUpper(checksum([]byte(p.LaboratoryID + ":" + c.Serial + ":" + c.Manufacturer))[:16])
	}
	if err = input.validate(); err != nil {
		return "", "", err
	}
	if err = duplicateAsset(r, tx, input, id); err != nil {
		return "", "", err
	}
	if id == "" {
		err = tx.QueryRow(r.Context(), `INSERT INTO alat_laboratorium(laboratorium_id,kode_alat,nama,pabrikan,model,nomor_seri,rentang_pengukuran,satuan,lokasi,status_rekaman,revisi,lingkup_penggunaan,referensi_sumber,catatan,metadata) VALUES($1::uuid,$2,$3,$4,$5,$6,$7,$8,$9,'DRAFT',1,$10::text[],$11,$12,jsonb_build_object('jadwalSumber',$13::text)) RETURNING id::text`, p.LaboratoryID, input.AssetCode, input.Name, nullable(input.Manufacturer), nullable(input.Model), input.Serial, nullable(input.Range), nullable(input.Unit), nullable(input.Location), input.Fields, input.Source, nullable(input.Notes), c.DueText).Scan(&id)
	} else {
		_, err = tx.Exec(r.Context(), `UPDATE alat_laboratorium SET kode_alat=$2,nama=$3,pabrikan=$4,model=$5,nomor_seri=$6,rentang_pengukuran=$7,satuan=$8,lokasi=$9,status_rekaman='DRAFT',revisi=revisi+1,referensi_sumber=$10,metadata=CASE WHEN $11::text='' THEN metadata ELSE jsonb_set(COALESCE(metadata,'{}'::jsonb),'{jadwalSumber}',to_jsonb($11::text),true) END,diperbarui_pada=now() WHERE id=$1::uuid`, id, input.AssetCode, input.Name, nullable(input.Manufacturer), nullable(input.Model), input.Serial, nullable(input.Range), nullable(input.Unit), nullable(input.Location), input.Source, c.DueText)
	}
	if err == nil && (c.DueAt != "" || c.DueYear != 0) {
		_, err = tx.Exec(r.Context(), `INSERT INTO kalibrasi_alat(alat_laboratorium_id,jatuh_tempo_berikutnya,tahun_jatuh_tempo,teks_jadwal_sumber,referensi_sumber,catatan) VALUES($1::uuid,$2::date,$3,$4,$5,'Jadwal dari inventaris yang direview; tanggal pelaksanaan kalibrasi belum dinyatakan oleh impor ini')`, id, nullable(c.DueAt), yearValue(c.DueYear), c.DueText, input.Source)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO dokumen_alat(alat_id,dokumen_id) VALUES($1::uuid,$2::uuid) ON CONFLICT DO NOTHING`, id, p.DocumentID)
	}
	event := "ASSET_CREATED"
	if kind == "updated" {
		event = "ASSET_UPDATED"
	}
	if err == nil {
		err = appendEvent(r, tx, a, input.Common, id, event, false, requestHash("document-ingestion", map[string]any{"versionId": p.VersionID, "cell": c.Cell, "candidate": c}), map[string]any{"versionId": p.VersionID, "cell": c.Cell, "candidate": c})
	}
	return id, kind, err
}

func applyEnvironmentCandidate(r *http.Request, tx pgx.Tx, a access, v EnvironmentInput) (string, bool, error) {
	_, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,12))`, v.LaboratoryID+":"+strings.ToLower(v.Room)+":"+v.Parameter+":"+v.Unit)
	if err != nil {
		return "", false, err
	}
	existing, err := existingEnvironment(r.Context(), tx, v)
	if err != nil {
		return "", false, err
	}
	if existing != "" {
		return existing, true, nil
	}
	var id string
	key := seriesKey(v)
	err = tx.QueryRow(r.Context(), `INSERT INTO seri_lingkungan(laboratorium_id,ruang,parameter,satuan,tahun,bulan,ketelitian_waktu,referensi_sumber,kunci_rekaman_sumber,dokumen_id,status_rekaman,revisi,catatan) VALUES($1::uuid,$2,$3,$4,$5,$6,'ORDER',$7,$8,$9::uuid,'DRAFT',1,$10) RETURNING id::text`, v.LaboratoryID, v.Room, v.Parameter, v.Unit, v.Year, yearValue(v.Month), v.Source, key, v.DocumentID, v.Notes).Scan(&id)
	if err == nil {
		var uuid pgtype.UUID
		_ = uuid.Scan(id)
		rows := make([][]any, 0, len(v.Points))
		for i, p := range v.Points {
			rows = append(rows, []any{uuid, i + 1, p.Label, p.Value, p.Cell})
		}
		_, err = tx.CopyFrom(r.Context(), pgx.Identifier{"pengamatan_lingkungan"}, []string{"seri_id", "urutan", "label_sumber", "nilai", "sel_sumber"}, pgx.CopyFromRows(rows))
	}
	if err == nil {
		snapshot := v
		snapshot.Points = nil
		err = eventM2(r, tx, a, v.Common, id, "ENVIRONMENT_IMPORTED", "seri_lingkungan_id", requestHash("document-ingestion", key), map[string]any{"metadata": snapshot, "count": len(v.Points), "contentHash": key})
	}
	return id, false, err
}

func sourcePreviewSummary(p IngestionPreview) string {
	return fmt.Sprintf("%s · %d baris", p.Kind, len(p.Items))
}
