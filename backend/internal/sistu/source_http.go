package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type DocumentSource struct {
	ID           string `json:"id"`
	LaboratoryID string `json:"laboratoryId"`
	Provider     string `json:"provider"`
	Name         string `json:"name"`
	RootID       string `json:"rootId"`
	Active       bool   `json:"active"`
	Revision     int    `json:"revision"`
	CheckedAt    string `json:"checkedAt"`
	Status       string `json:"status"`
	Message      string `json:"message"`
	Files        int    `json:"files"`
	Stored       int    `json:"stored"`
	AutoCheckEnabled bool `json:"autoCheckEnabled"`
	AutoCheckMinutes int `json:"autoCheckMinutes"`
	NextCheckAt string `json:"nextCheckAt"`
	CheckStartedAt string `json:"checkStartedAt"`
	ConsecutiveFailures int `json:"consecutiveFailures"`
}
type SourceFile struct {
	ID              string `json:"id"`
	SourceID        string `json:"sourceId"`
	LaboratoryID    string `json:"laboratoryId"`
	FileID          string `json:"fileId"`
	Path            string `json:"path"`
	Name            string `json:"name"`
	MediaType       string `json:"mediaType"`
	SourceVersion   string `json:"sourceVersion"`
	CapturedVersion string `json:"capturedVersion"`
	ModifiedAt      string `json:"modifiedAt"`
	Size            *int64 `json:"size"`
	Status          string `json:"status"`
	Note            string `json:"note"`
	DocumentID      string `json:"documentId"`
	VersionID       string `json:"versionId"`
	Checksum        string `json:"checksum"`
	CapturedAt      string `json:"capturedAt"`
}
type SourceInput struct {
	Common
	Name     string `json:"name"`
	Provider string `json:"provider"`
	RootID   string `json:"rootId"`
	Active   bool   `json:"active"`
}

const sourceSelect = `SELECT jsonb_build_object('id',s.id,'laboratoryId',s.laboratorium_id,'provider',s.jenis,'name',s.nama,'rootId',COALESCE(s.folder_induk,''),'active',s.aktif,'revision',s.revisi,'checkedAt',COALESCE(s.diperiksa_pada::text,''),'status',s.status_pemeriksaan,'message',COALESCE(s.pesan_pemeriksaan,''),'autoCheckEnabled',s.pemeriksaan_otomatis,'autoCheckMinutes',s.interval_pemeriksaan_menit,'nextCheckAt',COALESCE(s.pemeriksaan_berikutnya::text,''),'checkStartedAt',COALESCE(s.pemeriksaan_dimulai_pada::text,''),'consecutiveFailures',s.kegagalan_beruntun,'files',(SELECT count(*) FROM berkas_sumber_sistu f WHERE f.sumber_id=s.id),'stored',(SELECT count(*) FROM berkas_sumber_sistu f WHERE f.sumber_id=s.id AND f.versi_dokumen_id IS NOT NULL)) FROM sumber_dokumen_sistu s WHERE s.laboratorium_id=ANY($1::uuid[])`
const sourceFileSelect = `SELECT jsonb_build_object('id',f.id,'sourceId',f.sumber_id,'laboratoryId',f.laboratorium_id,'fileId',f.id_berkas_sumber,'path',f.jalur,'name',f.nama_berkas,'mediaType',f.jenis_media,'sourceVersion',f.versi_sumber,'capturedVersion',COALESCE(f.versi_diambil,''),'modifiedAt',COALESCE(f.diubah_di_sumber::text,''),'size',f.ukuran_bita,'status',f.status,'note',COALESCE(f.catatan,''),'documentId',COALESCE(f.dokumen_id::text,''),'versionId',COALESCE(f.versi_dokumen_id::text,''),'checksum',COALESCE(f.checksum_sha256,''),'capturedAt',COALESCE(f.diambil_pada::text,'')) FROM berkas_sumber_sistu f WHERE f.laboratorium_id=ANY($1::uuid[]) AND f.sumber_id=$2::uuid`

func (api *API) registerDocumentSourceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/sistu/document-sources", api.documentSources)
	mux.HandleFunc("POST /api/sistu/document-sources", api.saveDocumentSource)
	mux.HandleFunc("PUT /api/sistu/document-sources/{source}", api.saveDocumentSource)
	mux.HandleFunc("PUT /api/sistu/document-sources/{source}/schedule", api.sourceOperation(api.saveDocumentSourceSchedule))
	mux.HandleFunc("GET /api/sistu/document-sources/{source}/files", api.documentSourceFiles)
	mux.HandleFunc("POST /api/sistu/document-sources/{source}/refresh", api.sourceOperation(api.refreshDocumentSource))
	mux.HandleFunc("POST /api/sistu/document-sources/{source}/upload", api.sourceOperation(api.uploadDocumentSource))
	mux.HandleFunc("POST /api/sistu/document-sources/{source}/files/{file}/capture", api.sourceOperation(api.captureDocumentSource))
	mux.HandleFunc("GET /api/sistu/document-ingestion", api.documentIngestions)
	mux.HandleFunc("GET /api/sistu/document-ingestion/{preview}", api.sourceOperation(api.documentIngestionDetail))
	mux.HandleFunc("POST /api/sistu/document-ingestion/preview", api.sourceOperation(api.previewDocumentIngestion))
	mux.HandleFunc("POST /api/sistu/document-ingestion/{preview}/review", api.sourceOperation(api.reviewDocumentIngestion))
}

func sourcePathID(r *http.Request, key string) (string, error) {
	id := r.PathValue(key)
	if !uuidPattern.MatchString(id) {
		return "", fail(400, "Identitas sumber tidak valid")
	}
	return id, nil
}
func (api *API) sourceRecord(r *http.Request, db querier, a access) (DocumentSource, error) {
	id, err := sourcePathID(r, "source")
	if err != nil {
		return DocumentSource{}, err
	}
	items, err := loadRows[DocumentSource](r.Context(), db, sourceSelect+` AND s.id=$2::uuid`, a.ids(), id)
	if err != nil {
		return DocumentSource{}, err
	}
	if len(items) != 1 {
		return DocumentSource{}, fail(404, "Sumber tidak tersedia dalam lab Anda")
	}
	return items[0], nil
}

func (api *API) documentSources(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[DocumentSource](r.Context(), api.db, sourceSelect+` ORDER BY s.nama,s.id`, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	roots := map[string][]string{}
	for _, id := range ids {
		roots[id] = driveRoots(id)
	}
	_, pdfErr := exec.LookPath("pdftotext")
	respond(w, 200, map[string]any{"items": items, "laboratories": a.labs, "connection": map[string]any{"configured": driveAuthMode() != "NOT_CONFIGURED", "mode": driveAuthMode(), "autoCheckAvailable": driveAutoCheckAvailable(), "autoCheckMessage": driveAutoCheckMessage(), "allowedRoots": roots, "pdfTextAvailable": pdfErr == nil}, "limits": map[string]int{"fileBytes": sourceFileLimit, "archiveEntries": sourceArchiveEntries, "inventoryEntries": sourceEntryLimit}})
}

func (api *API) saveDocumentSource(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v SourceInput
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.Common.validate(); err != nil {
		respondError(w, err)
		return
	}
	v.Name = strings.TrimSpace(v.Name)
	v.RootID = strings.TrimSpace(v.RootID)
	if !text(v.Name, 160, true) || !slices.Contains([]string{"DRIVE", "MANUAL"}, v.Provider) || v.Provider == "DRIVE" && !driveIDValid(v.RootID) || v.Provider == "MANUAL" && v.RootID != "" {
		respondError(w, fail(400, "Nama, jenis atau folder sumber belum sesuai"))
		return
	}
	if v.Provider == "DRIVE" && !driveRootAllowed(v.LaboratoryID, v.RootID) {
		respondError(w, fail(403, "Folder ini belum diizinkan oleh pengelola sumber server untuk laboratorium tersebut"))
		return
	}
	tx, a, err := api.writeTransaction(r, v.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	id := r.PathValue("source")
	hash := requestHash(r.URL.Path, v)
	if id == "" {
		if v.Revision != 0 {
			respondError(w, fail(409, "Sumber baru dimulai dari revisi nol"))
			return
		}
		var oldID, oldHash, actor, lab string
		err = tx.QueryRow(r.Context(), `SELECT id::text,hash_permintaan,dibuat_oleh::text,laboratorium_id::text FROM sumber_dokumen_sistu WHERE id_permintaan=$1::uuid`, v.RequestID).Scan(&oldID, &oldHash, &actor, &lab)
		if err == nil {
			if oldHash != hash || actor != a.userID || lab != v.LaboratoryID {
				respondError(w, fail(409, "Kunci permintaan telah dipakai untuk sumber lain"))
				return
			}
			id = oldID
		} else if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(r.Context(), `INSERT INTO sumber_dokumen_sistu(laboratorium_id,jenis,nama,folder_induk,dibuat_oleh,id_permintaan,hash_permintaan) VALUES($1::uuid,$2,$3,$4,$5::uuid,$6::uuid,$7) RETURNING id::text`, v.LaboratoryID, v.Provider, v.Name, nullable(v.RootID), a.userID, v.RequestID, hash).Scan(&id)
		}
	} else {
		if !uuidPattern.MatchString(id) {
			respondError(w, fail(400, "Identitas sumber tidak valid"))
			return
		}
		var prior DocumentSource
		prior, err = api.sourceRecord(r, tx, a)
		if err == nil {
			actualLab, ok := a.lab(prior.LaboratoryID)
			if prior.LaboratoryID != v.LaboratoryID || !ok || !actualLab.CanEdit {
				err = fail(403, "Sumber hanya dapat diubah oleh pengelola lab pemiliknya")
			}
		}
		if err == nil && (prior.Revision != v.Revision || prior.Provider != v.Provider || prior.RootID != v.RootID) {
			err = fail(409, "Sumber berubah atau identitas folder tidak sama; muat ulang sebelum menyimpan")
		}
		if err == nil {
			var n int
			err = tx.QueryRow(r.Context(), `UPDATE sumber_dokumen_sistu SET nama=$2,aktif=$3,pemeriksaan_otomatis=CASE WHEN $3 THEN pemeriksaan_otomatis ELSE false END,pemeriksaan_berikutnya=CASE WHEN $3 THEN pemeriksaan_berikutnya ELSE NULL END,revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid AND revisi=$4 AND laboratorium_id=$5::uuid RETURNING revisi`, id, v.Name, v.Active, v.Revision, v.LaboratoryID).Scan(&n)
			if errors.Is(err, pgx.ErrNoRows) {
				err = fail(409, "Sumber telah berubah")
			}
		}
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sumber_sistu(laboratorium_id,sumber_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,'SOURCE_CONFIGURED',$4::jsonb)`, v.LaboratoryID, id, a.userID, jsonBytes(map[string]any{"name": v.Name, "provider": v.Provider, "rootId": v.RootID, "active": v.Active}))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[DocumentSource](r.Context(), api.db, sourceSelect+` AND s.id=$2::uuid`, []string{v.LaboratoryID}, id)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, items[0])
}

func jsonBytes(v any) []byte { raw, _ := json.Marshal(v); return raw }
func sourceMutation(w http.ResponseWriter, r *http.Request) (Common, error) {
	var c Common
	err := decode(w, r, &c)
	if err == nil {
		err = c.validate()
	}
	return c, err
}

func (api *API) documentSourceFiles(w http.ResponseWriter, r *http.Request) {
	a, _, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	s, err := api.sourceRecord(r, api.db, a)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[SourceFile](r.Context(), api.db, sourceFileSelect+` ORDER BY f.jalur,f.id LIMIT 5001`, a.ids(), s.ID)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"items": items, "source": s})
}

func sourceReady(s DocumentSource, c Common) error {
	if s.LaboratoryID != c.LaboratoryID {
		return fail(403, "Sumber bukan milik lab yang dipilih")
	}
	if !s.Active {
		return fail(409, "Sumber dinonaktifkan; periksa konfigurasi terlebih dahulu")
	}
	if s.Revision != c.Revision {
		return fail(409, "Daftar sumber berubah; muat ulang sebelum melanjutkan")
	}
	if s.Provider == "DRIVE" && !driveRootAllowed(s.LaboratoryID, s.RootID) {
		return fail(403, "Folder sumber tidak lagi diizinkan untuk lab ini")
	}
	return nil
}

func (api *API) refreshDocumentSource(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	c, err := sourceMutation(w, r)
	if err != nil {
		respondError(w, err)
		return
	}
	a, _, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	s, err := api.sourceRecord(r, api.db, a)
	if err == nil {
		err = sourceReady(s, c)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if s.Provider != "DRIVE" {
		respondError(w, fail(400, "Sumber manual diperbarui melalui impor berkas"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
	defer cancel()
	files, err := inventoryDrive(ctx, s.RootID)
	if err != nil {
		// Preserve prior content and history, but stop serving source-controlled
		// captures if the root has become inaccessible.
		status := "ERROR"
		var p problem
		if errors.As(err, &p) && (p.status == 403 || p.status == 404) {
			status = "ACCESS_DENIED"
		}
		tx, _, txErr := api.writeTransaction(r, c.LaboratoryID)
		if txErr == nil {
			defer tx.Rollback(r.Context())
			_, txErr = tx.Exec(r.Context(), `UPDATE sumber_dokumen_sistu SET status_pemeriksaan=$2,pesan_pemeriksaan=$3,diperiksa_pada=now() WHERE id=$1::uuid AND revisi=$4`, s.ID, status, driveSourceMessage(err), c.Revision)
			if txErr == nil {
				_ = tx.Commit(r.Context())
			}
		}
		respondError(w, err)
		return
	}
	tx, a, err := api.writeTransaction(r, c.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	s, err = api.lockSource(r, tx, a, c)
	if err != nil {
		respondError(w, err)
		return
	}
	counts, err := saveSourceInventory(r.Context(), tx, s, files, true)
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE sumber_dokumen_sistu SET status_pemeriksaan='READY',pesan_pemeriksaan=NULL,diperiksa_pada=now(),diperbarui_pada=now(),revisi=revisi+1 WHERE id=$1::uuid`, s.ID)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sumber_sistu(laboratorium_id,sumber_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,'INVENTORY_REFRESHED',$4::jsonb)`, s.LaboratoryID, s.ID, a.userID, jsonBytes(counts))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"counts": counts, "complete": true})
}

func (api *API) lockSource(r *http.Request, tx pgx.Tx, a access, c Common) (DocumentSource, error) {
	s, err := api.sourceRecord(r, tx, a)
	if err != nil {
		return s, err
	}
	var revision int
	err = tx.QueryRow(r.Context(), `SELECT revisi FROM sumber_dokumen_sistu WHERE id=$1::uuid FOR UPDATE`, s.ID).Scan(&revision)
	if err != nil {
		return s, err
	}
	s, err = api.sourceRecord(r, tx, a)
	if err == nil {
		err = sourceReady(s, c)
	}
	return s, err
}

func saveSourceInventory(ctx context.Context, tx pgx.Tx, s DocumentSource, files []driveFile, complete bool) (map[string]int, error) {
	counts := map[string]int{"new": 0, "changed": 0, "same": 0, "removed": 0}
	now := time.Now().UTC()
	seen := []string{}
	for _, f := range files {
		var beforeVersion, beforePath, beforeName, beforeStatus string
		err := tx.QueryRow(ctx, `SELECT versi_sumber,jalur,nama_berkas,status FROM berkas_sumber_sistu WHERE sumber_id=$1::uuid AND id_berkas_sumber=$2`, s.ID, f.ID).Scan(&beforeVersion, &beforePath, &beforeName, &beforeStatus)
		key := "same"
		if errors.Is(err, pgx.ErrNoRows) {
			key = "new"
		} else if err != nil {
			return nil, err
		} else if beforeVersion != f.Version || beforePath != f.Path || beforeName != f.Name || beforeStatus != f.Status {
			key = "changed"
		}
		counts[key]++
		seen = append(seen, f.ID)
		var modified any
		if f.ModifiedTime != "" {
			if t, e := time.Parse(time.RFC3339Nano, f.ModifiedTime); e == nil {
				modified = t
			}
		}
		var size any
		if n, e := strconv.ParseInt(f.Size, 10, 64); e == nil && n >= 0 {
			size = n
		}
		_, err = tx.Exec(ctx, `INSERT INTO berkas_sumber_sistu(sumber_id,laboratorium_id,id_berkas_sumber,jalur,nama_berkas,jenis_media,versi_sumber,diubah_di_sumber,ukuran_bita,status,isi_titipan,terlihat_pada) VALUES($1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT(sumber_id,id_berkas_sumber) DO UPDATE SET jalur=EXCLUDED.jalur,nama_berkas=EXCLUDED.nama_berkas,jenis_media=EXCLUDED.jenis_media,versi_sumber=EXCLUDED.versi_sumber,diubah_di_sumber=EXCLUDED.diubah_di_sumber,ukuran_bita=EXCLUDED.ukuran_bita,status=EXCLUDED.status,isi_titipan=COALESCE(EXCLUDED.isi_titipan,berkas_sumber_sistu.isi_titipan),terlihat_pada=EXCLUDED.terlihat_pada`, s.ID, s.LaboratoryID, f.ID, f.Path, f.Name, f.MimeType, f.Version, modified, size, f.Status, f.Content, now)
		if err != nil {
			return nil, err
		}
	}
	if complete {
		tag, err := tx.Exec(ctx, `UPDATE berkas_sumber_sistu SET status='REMOVED',catatan='Tidak ditemukan pada pemeriksaan lengkap terakhir; versi bukti tetap disimpan' WHERE sumber_id=$1::uuid AND NOT(id_berkas_sumber=ANY($2::text[])) AND status<>'REMOVED'`, s.ID, seen)
		if err != nil {
			return nil, err
		}
		counts["removed"] = int(tag.RowsAffected())
	}
	return counts, nil
}

func (api *API) uploadDocumentSource(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v sourceUploadInput
	if err := decodeSourceUpload(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.Common.validate(); err != nil {
		respondError(w, err)
		return
	}
	files, err := manualSourceFilesMode(v.FileName, v.Content, v.ArchiveMode)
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
	s, err := api.lockSource(r, tx, a, v.Common)
	if err != nil {
		respondError(w, err)
		return
	}
	if s.Provider != "MANUAL" {
		respondError(w, fail(400, "Unggahan manual menggunakan sumber MANUAL tersendiri"))
		return
	}
	counts, err := saveSourceInventory(r.Context(), tx, s, files, false)
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE sumber_dokumen_sistu SET status_pemeriksaan='READY',pesan_pemeriksaan=NULL,diperiksa_pada=now(),diperbarui_pada=now(),revisi=revisi+1 WHERE id=$1::uuid`, s.ID)
	}
	if err == nil {
		var count int
		var staged int64
		err = tx.QueryRow(r.Context(), `SELECT count(*),COALESCE(sum(octet_length(isi_titipan)),0) FROM berkas_sumber_sistu WHERE sumber_id=$1::uuid`, s.ID).Scan(&count, &staged)
		if err == nil && (count > sourceEntryLimit || staged > 64*1024*1024) {
			err = fail(413, "Sumber manual melebihi batas katalog atau titipan 64 MB; selesaikan pengambilan versi sebelum menambah berkas")
		}
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sumber_sistu(laboratorium_id,sumber_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,'MANUAL_FILES_STAGED',$4::jsonb)`, s.LaboratoryID, s.ID, a.userID, jsonBytes(counts))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"counts": counts, "complete": false})
}

func (api *API) captureDocumentSource(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v struct {
		Common
		DocumentID string `json:"documentId"`
	}
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.Common.validate(); err != nil {
		respondError(w, err)
		return
	}
	if !validDocumentID(v.DocumentID) {
		respondError(w, fail(400, "Identitas dokumen tidak valid"))
		return
	}
	a, _, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	s, err := api.sourceRecord(r, api.db, a)
	if err == nil {
		err = sourceReady(s, v.Common)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	fileID, err := sourcePathID(r, "file")
	if err != nil {
		respondError(w, err)
		return
	}
	rows, err := loadRows[SourceFile](r.Context(), api.db, sourceFileSelect+` AND f.id=$3::uuid`, []string{s.LaboratoryID}, s.ID, fileID)
	if err != nil {
		respondError(w, err)
		return
	}
	if len(rows) != 1 {
		respondError(w, fail(404, "Berkas sumber tidak ditemukan"))
		return
	}
	file := rows[0]
	if file.Status != "AVAILABLE" {
		respondError(w, fail(409, "Berkas belum dapat diambil: "+file.Status))
		return
	}
	var content []byte
	name := file.Name
	if s.Provider == "DRIVE" {
		// Validate current parent membership by enumerating the allowed root.
		ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
		defer cancel()
		all, e := inventoryDrive(ctx, s.RootID)
		if e != nil {
			respondError(w, e)
			return
		}
		var found *driveFile
		for i := range all {
			if all[i].ID == file.FileID {
				found = &all[i]
				break
			}
		}
		if found == nil {
			respondError(w, fail(403, "Berkas telah pindah keluar dari folder sumber yang diizinkan"))
			return
		}
		if found.Version != file.SourceVersion {
			respondError(w, fail(409, "Versi Drive telah berubah. Periksa perubahan sumber terlebih dahulu."))
			return
		}
		content, name, err = driveFileContent(ctx, *found)
	} else {
		err = api.db.QueryRow(r.Context(), `SELECT isi_titipan FROM berkas_sumber_sistu WHERE id=$1::uuid AND sumber_id=$2::uuid`, file.ID, s.ID).Scan(&content)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if len(content) == 0 && file.VersionID != "" {
		if v.DocumentID != "" && v.DocumentID != file.DocumentID {
			respondError(w, fail(409, "Berkas telah terhubung ke dokumen berbeda"))
			return
		}
		respond(w, 200, map[string]any{"documentId": file.DocumentID, "versionId": file.VersionID, "replayed": true})
		return
	}
	media, err := sourceFileType(name, content)
	if err != nil {
		respondError(w, err)
		return
	}
	sum := checksum(content)
	tx, a, err := api.writeTransaction(r, v.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	_, err = api.lockSource(r, tx, a, v.Common)
	if err != nil {
		respondError(w, err)
		return
	}
	var currentVersion string
	err = tx.QueryRow(r.Context(), `SELECT versi_sumber FROM berkas_sumber_sistu WHERE id=$1::uuid AND sumber_id=$2::uuid AND status='AVAILABLE' FOR UPDATE`, file.ID, s.ID).Scan(&currentVersion)
	if err != nil {
		respondError(w, fail(409, "Status berkas telah berubah"))
		return
	}
	if currentVersion != file.SourceVersion {
		respondError(w, fail(409, "Versi sumber berubah; muat ulang"))
		return
	}
	docID := file.DocumentID
	if v.DocumentID != "" {
		if docID != "" && docID != v.DocumentID {
			respondError(w, fail(409, "Berkas telah terhubung ke dokumen berbeda"))
			return
		}
		docID = v.DocumentID
	}
	if docID == "" && s.Provider == "DRIVE" {
		docID, err = sourceDocumentByDriveID(r, tx, s.LaboratoryID, file.FileID)
		if err != nil {
			respondError(w, err)
			return
		}
	}
	// Byte equality finds reusable evidence, never a person/asset identity.
	var sameDoc, sameVersion string
	err = tx.QueryRow(r.Context(), `SELECT d.id::text,x.id::text FROM dokumen_laboratorium d JOIN versi_dokumen_laboratorium x ON x.dokumen_id=d.id JOIN isi_berkas_sistu b ON b.lampiran_id=x.lampiran_id WHERE d.laboratorium_id=$1::uuid AND x.checksum_sha256=$2 ORDER BY x.urutan DESC LIMIT 1`, s.LaboratoryID, sum).Scan(&sameDoc, &sameVersion)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		respondError(w, err)
		return
	}
	err = nil
	if sameDoc != "" {
		if docID != "" && docID != sameDoc {
			respondError(w, problem{status: 409, message: "Berkas identik sudah terkait dokumen lain. Tinjau identitas sebelum menautkan.", existingID: sameDoc})
			return
		}
		docID = sameDoc
	}
	var revision int
	if docID == "" {
		err = tx.QueryRow(r.Context(), `INSERT INTO dokumen_laboratorium(laboratorium_id,judul,jenis,status_rekaman,revisi,lingkup_penggunaan,kunci_rekaman_sumber) VALUES($1::uuid,$2,'REFERENCE','DRAFT',0,ARRAY[]::text[],$3) RETURNING id::text`, s.LaboratoryID, truncateSourceText(name, 240), "source:"+s.ID+":"+file.FileID).Scan(&docID)
	}
	if err == nil {
		err = tx.QueryRow(r.Context(), `SELECT revisi FROM dokumen_laboratorium WHERE id=$1::uuid AND laboratorium_id=$2::uuid AND status_rekaman<>'ARCHIVED' FOR UPDATE`, docID, s.LaboratoryID).Scan(&revision)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		err = fail(404, "Dokumen tujuan tidak tersedia dalam lab")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	versionID := sameVersion
	if versionID == "" {
		label, sourceURL, reference, copiedFrom := "Sumber "+file.SourceVersion, "", file.Path, ""
		issuedAt, issuedYear := "", 0
		if s.Provider == "DRIVE" {
			sourceURL = "https://drive.google.com/file/d/" + file.FileID + "/view"
		} else {
			// A byte-identical, lab-owned archive copy may enrich the existing
			// catalogue version without asserting a current Drive revision or
			// replacing its historical source information with upload time.
			var priorID, priorLabel, priorURL, priorReference, priorIssuedAt string
			var priorIssuedYear int
			err = tx.QueryRow(r.Context(), `SELECT id::text,COALESCE(label_versi,''),COALESCE(url_sumber,''),referensi_sumber,COALESCE(tanggal_dokumen::text,''),COALESCE(tahun_dokumen,0) FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid AND checksum_sha256=$2 ORDER BY urutan DESC LIMIT 1`, docID, sum).Scan(&priorID, &priorLabel, &priorURL, &priorReference, &priorIssuedAt, &priorIssuedYear)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				respondError(w, err)
				return
			}
			err = nil
			if priorID != "" && driveURLID(priorURL) != "" {
				copiedFrom = priorID
				sourceURL = priorURL
				label = "Salinan " + priorLabel
				reference = "Salinan byte-identik versi katalog " + priorID + "; sumber: " + priorReference + "; unggahan: " + file.Path
				issuedAt, issuedYear = priorIssuedAt, priorIssuedYear
			}
		}
		var attachmentID string
		err = tx.QueryRow(r.Context(), `INSERT INTO lampiran(nama_berkas,jenis_media,kunci_penyimpanan,checksum_sha256,ukuran_bita) VALUES($1,$2,'db:sistu:'||gen_random_uuid()::text,$3,$4) RETURNING id::text`, name, media, sum, len(content)).Scan(&attachmentID)
		if err == nil {
			_, err = tx.Exec(r.Context(), `INSERT INTO isi_berkas_sistu(lampiran_id,isi) VALUES($1::uuid,$2)`, attachmentID, content)
		}
		if err == nil {
			err = tx.QueryRow(r.Context(), `INSERT INTO versi_dokumen_laboratorium(dokumen_id,urutan,label_versi,url_sumber,referensi_sumber,checksum_sha256,nama_berkas,lampiran_id,tanggal_dokumen,tahun_dokumen) SELECT $1::uuid,COALESCE(max(urutan),0)+1,$2,$3,$4,$5,$6,$7::uuid,$8::date,$9::int FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid RETURNING id::text`, docID, truncateSourceText(label, 120), nullable(sourceURL), reference, sum, name, attachmentID, nullable(issuedAt), yearValue(issuedYear)).Scan(&versionID)
		}
		if err == nil {
			_, err = tx.Exec(r.Context(), `UPDATE dokumen_laboratorium SET revisi=revisi+1,status_rekaman='DRAFT',diperbarui_pada=now() WHERE id=$1::uuid`, docID)
		}
		if err == nil {
			err = appendEvent(r, tx, a, Common{LaboratoryID: s.LaboratoryID, Revision: revision, RequestID: v.RequestID}, docID, "VERSION_ADDED", true, requestHash(r.URL.Path, map[string]string{"file": file.ID, "version": file.SourceVersion, "checksum": sum}), map[string]string{"sourceId": s.ID, "sourceFileId": file.ID, "sourceVersion": file.SourceVersion, "versionId": versionID, "checksum": sum, "copiedFromVersionId": copiedFrom})
		}
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE berkas_sumber_sistu SET dokumen_id=$2::uuid,versi_dokumen_id=$3::uuid,checksum_sha256=$4,versi_diambil=versi_sumber,isi_titipan=NULL,diambil_pada=now() WHERE id=$1::uuid`, file.ID, docID, versionID, sum)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO versi_berkas_sumber_sistu(berkas_id,versi_dokumen_id,versi_sumber,checksum_sha256) VALUES($1::uuid,$2::uuid,$3,$4) ON CONFLICT DO NOTHING`, file.ID, versionID, file.SourceVersion, sum)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sumber_sistu(laboratorium_id,sumber_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,'FILE_CAPTURED',$4::jsonb)`, s.LaboratoryID, s.ID, a.userID, jsonBytes(map[string]string{"fileId": file.ID, "documentId": docID, "versionId": versionID, "checksum": sum}))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"documentId": docID, "versionId": versionID, "replayed": sameVersion != ""})
}

func truncateSourceText(v string, n int) string {
	r := []rune(v)
	if len(r) > n {
		return string(r[:n])
	}
	return v
}
func sourceDocumentByDriveID(r *http.Request, tx pgx.Tx, lab, id string) (string, error) {
	rows, err := tx.Query(r.Context(), `SELECT DISTINCT d.id::text,v.url_sumber FROM dokumen_laboratorium d JOIN versi_dokumen_laboratorium v ON v.dokumen_id=d.id WHERE d.laboratorium_id=$1::uuid AND v.url_sumber IS NOT NULL`, lab)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	found := ""
	for rows.Next() {
		var doc, url string
		if err = rows.Scan(&doc, &url); err != nil {
			return "", err
		}
		if driveURLID(url) == id {
			if found != "" && found != doc {
				return "", fail(409, "ID sumber terhubung ke beberapa dokumen; pilih identitas yang benar")
			}
			found = doc
		}
	}
	return found, rows.Err()
}

// Call before serving a source-controlled immutable document version. An
// inactive/revoked/out-of-root source does not grant indefinite cached access.
func (api *API) sourceVersionAccessible(ctx context.Context, versionID string) error {
	return sourceVersionAccessibleFrom(ctx, api.db, versionID)
}

// Reuse the caller's transaction when source access guards an audited write;
// acquiring a second pool connection while writers await its lock can stall.
func sourceVersionAccessibleFrom(ctx context.Context, db querier, versionID string) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	rows, err := db.Query(ctx, `SELECT s.id::text,s.jenis,s.laboratorium_id::text,COALESCE(s.folder_induk,''),s.aktif,s.status_pemeriksaan,f.status,f.id_berkas_sumber FROM versi_berkas_sumber_sistu v JOIN berkas_sumber_sistu f ON f.id=v.berkas_id JOIN sumber_dokumen_sistu s ON s.id=f.sumber_id WHERE v.versi_dokumen_id=$1::uuid`, versionID)
	if err != nil {
		return err
	}
	type sourceAccess struct {
		id, provider, lab, root, status, fileStatus, fileID string
		active                                              bool
	}
	links := []sourceAccess{}
	for rows.Next() {
		var link sourceAccess
		if err = rows.Scan(&link.id, &link.provider, &link.lab, &link.root, &link.active, &link.status, &link.fileStatus, &link.fileID); err != nil {
			rows.Close()
			return err
		}
		links = append(links, link)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	// Ordinary uploaded evidence has no external source authorization to lease.
	if len(links) == 0 {
		return nil
	}
	if len(links) > 64 {
		return fail(503, "Terlalu banyak relasi sumber untuk diperiksa sekaligus; minta pengelola meninjau pemetaan bukti")
	}
	protectedDrive := false
	for _, link := range links {
		if link.provider == "DRIVE" {
			protectedDrive = true
		}
	}
	verifiedDrive := 0
	var lastError error
	for _, link := range links {
		// A second manual catalogue link cannot weaken the external source
		// boundary on a version that was captured from Drive.
		if protectedDrive && link.provider != "DRIVE" {
			continue
		}
		if !link.active || link.status == "ACCESS_DENIED" || link.fileStatus != "AVAILABLE" {
			lastError = fail(403, "Akses sumber berkas telah berubah; minta pengelola memeriksa sumber")
			if protectedDrive {
				return lastError
			}
			continue
		}
		if link.provider == "DRIVE" {
			if err = authorizeCapturedDriveVersion(ctx, link.lab, link.root, link.fileID); err != nil {
				return err
			}
		}
		// Re-read local control after external checks: source disabling or an
		// inventory change during the remote request must also fail closed.
		var stillAllowed bool
		err = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sumber_dokumen_sistu s JOIN berkas_sumber_sistu f ON f.sumber_id=s.id WHERE s.id=$1::uuid AND s.laboratorium_id=$2::uuid AND s.aktif AND s.status_pemeriksaan<>'ACCESS_DENIED' AND f.id_berkas_sumber=$3 AND f.status='AVAILABLE')`, link.id, link.lab, link.fileID).Scan(&stillAllowed)
		if err != nil {
			return err
		}
		if stillAllowed {
			if !protectedDrive {
				return nil
			}
			verifiedDrive++
			continue
		}
		lastError = fail(403, "Status sumber berubah selama pemeriksaan")
		if protectedDrive {
			return lastError
		}
	}
	if verifiedDrive > 0 {
		return nil
	}
	if lastError != nil {
		return lastError
	}
	return fail(403, "Izin sumber berkas belum dapat dibuktikan")
}

func manualName(v string) string { return path.Base(strings.ReplaceAll(v, "\\", "/")) }
func sourceSize(v int) string    { return fmt.Sprint(v) }
