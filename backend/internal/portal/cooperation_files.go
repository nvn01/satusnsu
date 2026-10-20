package portal

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
)

func coopFileType(name string, content []byte) (string, error) {
	if len(content) == 0 || len(content) > 8*1024*1024 {
		return "", coopProblem(400, "Ukuran berkas harus antara 1 byte dan 8 MB")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if len(name) > 240 || strings.ContainsAny(name, "\x00\r\n/\\") || strings.TrimSpace(name) == "" {
		return "", coopProblem(400, "Nama berkas tidak valid")
	}
	switch ext {
	case ".pdf":
		if bytes.HasPrefix(content, []byte("%PDF-")) {
			return "application/pdf", nil
		}
	case ".png":
		if http.DetectContentType(content) == "image/png" {
			return "image/png", nil
		}
	case ".jpg", ".jpeg":
		if http.DetectContentType(content) == "image/jpeg" {
			return "image/jpeg", nil
		}
	case ".xlsx", ".docx":
		archive, e := zip.NewReader(bytes.NewReader(content), int64(len(content)))
		if e == nil {
			hasTypes, hasMain := false, false
			var uncompressed uint64
			for _, f := range archive.File {
				if f.UncompressedSize64 > 64*1024*1024-uncompressed {
					return "", coopProblem(400, "Isi berkas setelah dibuka melebihi 64 MiB")
				}
				uncompressed += f.UncompressedSize64
				if f.Name == "[Content_Types].xml" {
					hasTypes = true
				}
				if ext == ".xlsx" && f.Name == "xl/workbook.xml" || ext == ".docx" && f.Name == "word/document.xml" {
					hasMain = true
				}
				if strings.HasSuffix(strings.ToLower(f.Name), "vbaproject.bin") {
					return "", coopProblem(400, "Berkas dengan macro tidak didukung")
				}
			}
			if hasTypes && hasMain {
				if ext == ".xlsx" {
					return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
				}
				return "application/vnd.openxmlformats-officedocument.wordprocessingml.document", nil
			}
		}
	}
	return "", coopProblem(400, "Gunakan PDF, PNG, JPEG, XLSX atau DOCX yang sesuai dengan isi berkas")
}
func (api *spartaAPI) cooperationUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	if e = api.coopOrigin(r); e != nil {
		coopError(w, e)
		return
	}
	var input struct {
		Name    string `json:"name"`
		Scope   string `json:"scope"`
		Content string `json:"content"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 12*1024*1024)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		coopError(w, coopProblem(400, "Unggahan tidak valid atau melebihi 8 MB"))
		return
	}
	if !coopContains([]string{"SNSU_MRB", "SNSU_TK", "SNSU"}, input.Scope) || a.scope != "" && a.scope != input.Scope {
		coopError(w, coopProblem(403, "Cakupan unggahan di luar akses pengelola"))
		return
	}
	content, e := base64.StdEncoding.Strict().DecodeString(input.Content)
	if e != nil {
		coopError(w, coopProblem(400, "Isi berkas tidak valid"))
		return
	}
	media, e := coopFileType(input.Name, content)
	if e != nil {
		coopError(w, e)
		return
	}
	sum := sha256.Sum256(content)
	checksum := hex.EncodeToString(sum[:])
	tx, e := api.db.Begin(r.Context())
	if e != nil {
		coopError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	if e = api.coopLockActor(r, tx, a); e != nil {
		coopError(w, e)
		return
	}
	_, e = tx.Exec(r.Context(), `INSERT INTO berkas_kerja_sama(cakupan,checksum_sha256,nama_berkas,jenis_media,isi) VALUES($1,$2,$3,$4,$5) ON CONFLICT(cakupan,checksum_sha256) DO NOTHING`, input.Scope, checksum, input.Name, media, content)
	if e != nil {
		coopError(w, e)
		return
	}
	var p coopProof
	e = tx.QueryRow(r.Context(), `SELECT id::text,nama_berkas,checksum_sha256 FROM berkas_kerja_sama WHERE cakupan=$1 AND checksum_sha256=$2`, input.Scope, checksum).Scan(&p.ID, &p.Name, &p.Checksum)
	if e != nil {
		coopError(w, e)
		return
	}
	if e = tx.Commit(r.Context()); e != nil {
		coopError(w, e)
		return
	}
	writeJSON(w, 201, p)
}
func (api *spartaAPI) cooperationFiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	scope := r.URL.Query().Get("scope")
	if scope != "" && !coopContains([]string{"SNSU_MRB", "SNSU_TK", "SNSU"}, scope) {
		coopError(w, coopProblem(400, "Cakupan tidak valid"))
		return
	}
	if a.scope != "" {
		if scope != "" && scope != a.scope {
			coopError(w, coopProblem(403, "Cakupan di luar akses pengelola"))
			return
		}
		scope = a.scope
	}
	rows, e := api.db.Query(r.Context(), `SELECT id::text,nama_berkas,checksum_sha256 FROM berkas_kerja_sama WHERE ($1='' OR cakupan=$1) ORDER BY dibuat_pada DESC,id`, scope)
	if e != nil {
		coopError(w, e)
		return
	}
	defer rows.Close()
	items := []coopProof{}
	for rows.Next() {
		var p coopProof
		if e = rows.Scan(&p.ID, &p.Name, &p.Checksum); e != nil {
			coopError(w, e)
			return
		}
		items = append(items, p)
	}
	if e = rows.Err(); e != nil {
		coopError(w, e)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (api *spartaAPI) cooperationDownload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, e := api.coopAuthorize(r, true)
	if e != nil {
		coopError(w, e)
		return
	}
	id := r.PathValue("id")
	if !coopID.MatchString(id) {
		coopError(w, coopProblem(400, "Identitas berkas tidak valid"))
		return
	}
	var name, media string
	var content []byte
	e = api.db.QueryRow(r.Context(), `SELECT nama_berkas,jenis_media,isi FROM berkas_kerja_sama WHERE id=$1::uuid AND ($2='' OR cakupan=$2)`, id, a.scope).Scan(&name, &media, &content)
	if errors.Is(e, pgx.ErrNoRows) {
		coopError(w, coopProblem(404, "Berkas tidak tersedia pada cakupan ini"))
		return
	}
	if e != nil {
		coopError(w, e)
		return
	}
	w.Header().Set("Content-Type", media)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.WriteHeader(200)
	_, _ = w.Write(content)
}
