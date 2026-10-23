package adminops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
)

func safeFilename(s string) string {
	s = filepath.Base(strings.ReplaceAll(s, "\\", "/"))
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	if len(s) > 255 {
		return ""
	}
	return s
}
func (h *Handler) upload(w http.ResponseWriter, r *http.Request, actor Actor) {
	select {
	case h.uploadSlots <- struct{}{}:
		defer func() { <-h.uploadSlots }()
	default:
		fail(w, 429, "UPLOAD_BUSY", "Unggahan lain sedang diterima. Coba kembali setelah selesai.")
		return
	}
	reservation, err := h.db.Acquire(r.Context())
	if err != nil {
		fail(w, 503, "UPLOAD_UNAVAILABLE", "Penerimaan unggahan belum tersedia")
		return
	}
	var reserved bool
	err = reservation.QueryRow(r.Context(), `SELECT pg_try_advisory_lock(42190623)`).Scan(&reserved)
	if err != nil || !reserved {
		reservation.Release()
		fail(w, 429, "UPLOAD_BUSY", "Unggahan lain sedang diterima. Coba kembali setelah selesai.")
		return
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, unlockErr := reservation.Exec(unlockCtx, `SELECT pg_advisory_unlock(42190623)`); unlockErr != nil {
			_ = reservation.Conn().Close(unlockCtx)
		}
		reservation.Release()
	}()
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(time.Now().Add(h.cfg.UploadTimeout))
	_ = controller.SetWriteDeadline(time.Now().Add(h.cfg.UploadTimeout))
	if err := os.MkdirAll(h.cfg.StorageDir, 0700); err != nil {
		fail(w, 503, "STORAGE_UNAVAILABLE", "Penyimpanan privat belum tersedia")
		return
	}
	if err := os.Chmod(h.cfg.StorageDir, 0700); err != nil {
		fail(w, 503, "STORAGE_UNAVAILABLE", "Izin penyimpanan privat tidak tersedia")
		return
	}
	// Bound accumulated staging space as well as each individual upload. A full
	// directory does not affect existing business requests or source datasets.
	entries, err := os.ReadDir(h.cfg.StorageDir)
	if err != nil {
		fail(w, 503, "STORAGE_UNAVAILABLE", "Penyimpanan privat belum tersedia")
		return
	}
	var used int64
	for _, e := range entries {
		if info, eErr := e.Info(); eErr == nil && !info.IsDir() {
			used += info.Size()
		}
	}
	settings, settingsErr := h.settings(r.Context(), h.db)
	if settingsErr != nil {
		fail(w, 503, "SETTINGS_UNAVAILABLE", "Batas unggah belum dapat diperiksa")
		return
	}
	free, spaceErr := availableStorageBytes(h.cfg.StorageDir)
	if spaceErr != nil || free < settings.MaxUploadBytes+(256<<20) {
		fail(w, 507, "STORAGE_CAPACITY_LOW", "Ruang penyimpanan belum cukup untuk menerima file. Periksa kapasitas pada Sistem.")
		return
	}
	if used+settings.MaxUploadBytes > settings.StorageQuotaBytes || len(entries) >= settings.MaxFiles {
		fail(w, 507, "STORAGE_QUOTA", "Kuota penyimpanan pemeriksaan penuh. Hubungi pengelola teknis.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, settings.MaxUploadBytes+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		fail(w, 400, "INVALID_MULTIPART", "Gunakan unggahan satu file SQL")
		return
	}
	part, err := mr.NextPart()
	if err != nil || part.FormName() != "file" {
		fail(w, 400, "FILE_REQUIRED", "Pilih satu file SQL pada kolom file")
		return
	}
	defer part.Close()
	name := safeFilename(part.FileName())
	if name == "" || !strings.HasSuffix(strings.ToLower(name), ".sql") {
		fail(w, 400, "SQL_FILE_REQUIRED", "Hanya file .sql yang didukung")
		return
	}
	id := newID()
	temp := filepath.Join(h.cfg.StorageDir, id+".part")
	key := id + ".sql"
	file, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		fail(w, 503, "STORAGE_UNAVAILABLE", "File belum dapat disimpan")
		return
	}
	finalPath, _ := h.privatePath(key)
	keep, committed, commitAttempted := false, false, false
	restoredPath := ""
	// A connection failure during COMMIT has an unknown outcome. Keep verified
	// files in that case: removing them could invalidate an accepted durable job.
	defer func() {
		_ = file.Close()
		_ = os.Remove(temp)
		if !keep && (!commitAttempted || committed) {
			_ = os.Remove(finalPath)
		}
		if !committed && !commitAttempted && restoredPath != "" {
			_ = os.Remove(restoredPath)
		}
	}()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(part, settings.MaxUploadBytes+1))
	if err != nil {
		var limitErr *http.MaxBytesError
		if errors.As(err, &limitErr) {
			fail(w, 413, "FILE_TOO_LARGE", "File melebihi batas unggahan")
		} else {
			fail(w, 400, "UPLOAD_INTERRUPTED", "Unggahan terputus. File belum masuk antrean.")
		}
		return
	}
	if size > settings.MaxUploadBytes {
		fail(w, 413, "FILE_TOO_LARGE", "File melebihi batas unggahan")
		return
	}
	if size == 0 {
		fail(w, 400, "EMPTY_FILE", "File kosong tidak dapat diperiksa")
		return
	}
	if _, err = mr.NextPart(); err != io.EOF {
		fail(w, 400, "ONE_FILE_ONLY", "Unggah tepat satu file tanpa bagian tambahan")
		return
	}
	syncErr := file.Sync()
	closeErr := file.Close()
	if syncErr != nil || closeErr != nil || os.Rename(temp, finalPath) != nil {
		fail(w, 503, "STORAGE_UNAVAILABLE", "File belum berhasil disimpan lengkap")
		return
	}
	checksum := hex.EncodeToString(hash.Sum(nil))
	tx, err := h.db.Begin(r.Context())
	if err != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Penyimpanan riwayat belum tersedia; pekerjaan belum dibuat")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, actor) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Sesi atau akses Admin Data sudah tidak berlaku; file belum masuk antrean")
		return
	}
	var savedID string
	err = tx.QueryRow(r.Context(), `INSERT INTO operasi_data_pekerjaan (id,source_sha256,adapter_version,operation_type,storage_key,filename,size_bytes,state,phase,creator_id,execution_actor_id,progress_total,progress_unit)
VALUES($1::uuid,$2,$3,'inspect_sparta',$4,$5,$6,'QUEUED','uploaded',$7::uuid,$7::uuid,$6,'bytes')
ON CONFLICT(operation_type,adapter_version,source_sha256) DO NOTHING RETURNING id::text`, id, checksum, adapterVersion, key, name, size, actor.ID).Scan(&savedID)
	duplicate := err == pgx.ErrNoRows
	eventState, eventPhase, eventMessage := "QUEUED", "uploaded", "File diterima untuk pemeriksaan statis"
	if duplicate {
		var originalKey string
		err = tx.QueryRow(r.Context(), `SELECT id::text,storage_key,state,phase FROM operasi_data_pekerjaan WHERE operation_type='inspect_sparta' AND adapter_version=$1 AND source_sha256=$2 FOR UPDATE`, adapterVersion, checksum).Scan(&savedID, &originalKey, &eventState, &eventPhase)
		eventMessage = "File sama sudah tercatat; hasil dibuka kembali"
		if err == nil {
			originalPath, pathErr := h.privatePath(originalKey)
			if pathErr != nil {
				err = pathErr
			} else if _, statErr := os.Stat(originalPath); os.IsNotExist(statErr) {
				err = os.Link(finalPath, originalPath)
				if err == nil {
					restoredPath = originalPath
				}
			} else if statErr != nil {
				err = statErr
			}
		}
		if restoredPath != "" {
			eventMessage = "File sumber tersedia kembali; hasil pemeriksaan sebelumnya dipertahankan"
		}
	}
	if err != nil {
		fail(w, 503, "JOB_UNAVAILABLE", "Pekerjaan belum dapat disimpan")
		return
	}
	action := "admin_data.upload"
	if duplicate {
		action = "admin_data.duplicate"
	}
	if err = audit(r.Context(), tx, actor.ID, action, savedID, map[string]any{"checksum": checksum, "sizeBytes": size, "fileRestored": restoredPath != ""}); err == nil {
		err = addEvent(r.Context(), tx, savedID, actor.ID, action, eventState, eventPhase, eventMessage, map[string]any{"duplicate": duplicate, "fileRestored": restoredPath != ""})
	}
	if err != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Riwayat gagal disimpan; pekerjaan belum dibuat")
		return
	}
	commitAttempted = true
	if tx.Commit(r.Context()) != nil {
		fail(w, 503, "JOB_COMMIT_UNKNOWN", "Hasil penerimaan belum dapat dipastikan. Muat ulang riwayat atau unggah file yang sama untuk memeriksa statusnya.")
		return
	}
	keep = !duplicate
	committed = true
	job, err := h.getJob(r.Context(), savedID)
	if err != nil {
		fail(w, 503, "JOB_READ_FAILED", "Pekerjaan diterima. Muat ulang riwayat untuk melihat hasilnya.")
		h.signal()
		return
	}
	h.signal()
	respond(w, http.StatusAccepted, map[string]any{"job": job, "duplicate": duplicate})
}
