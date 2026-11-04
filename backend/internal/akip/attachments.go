package akip

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

const attachmentLimit = 8 * 1024 * 1024

type Attachment struct {
	ID         string `json:"id"`
	Scope      string `json:"scope"`
	Year       int    `json:"year"`
	Title      string `json:"title"`
	FileName   string `json:"fileName"`
	MediaType  string `json:"mediaType"`
	Checksum   string `json:"checksum"`
	Size       int    `json:"size"`
	RecordedAt string `json:"recordedAt"`
}

// Evidence bytes never share the public/static filesystem. Downloads always
// authorize the current session and force an attachment disposition.
func attachmentType(name string, content []byte) (string, error) {
	if strings.TrimSpace(name) == "" || len([]rune(name)) > 180 || strings.ContainsAny(name, "/\\\r\n\x00") || len(content) == 0 || len(content) > attachmentLimit {
		return "", fail(400, "Pilih berkas bernama jelas, tidak kosong, maksimal 8 MiB")
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".pdf":
		if bytes.HasPrefix(content, []byte("%PDF-")) {
			return "application/pdf", nil
		}
	case ".png", ".jpg", ".jpeg":
		typ := http.DetectContentType(content)
		if ext == ".png" && typ == "image/png" || ext != ".png" && typ == "image/jpeg" {
			return typ, nil
		}
	case ".doc", ".xls":
		if bytes.HasPrefix(content, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
			return map[string]string{".doc": "application/msword", ".xls": "application/vnd.ms-excel"}[ext], nil
		}
	case ".docx", ".xlsx":
		z, e := zip.NewReader(bytes.NewReader(content), int64(len(content)))
		if e == nil && len(z.File) <= 10000 {
			expected := map[string]string{".docx": "word/document.xml", ".xlsx": "xl/workbook.xml"}[ext]
			found, types := false, false
			for _, f := range z.File {
				found = found || f.Name == expected
				types = types || f.Name == "[Content_Types].xml"
			}
			if found && types {
				return map[string]string{".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}[ext], nil
			}
		}
	}
	return "", fail(400, "Gunakan PDF, PNG, JPG, Word atau Excel dengan isi yang sesuai jenis berkas")
}

func validateAttachments(ctx context.Context, tx pgx.Tx, scope string, proofs []Evidence) error {
	for _, proof := range proofs {
		if proof.AttachmentID == "" {
			continue
		}
		if !uuidPattern.MatchString(proof.AttachmentID) {
			return fail(400, "Identitas berkas tidak valid")
		}
		var allowed bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM akip_berkas WHERE id=$1::uuid AND cakupan=$2)`, proof.AttachmentID, scope).Scan(&allowed); e != nil {
			return e
		}
		if !allowed {
			return fail(400, "Berkas bukti tidak tersedia pada organisasi rekaman ini")
		}
	}
	return nil
}

func (api *API) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	tx, a, e := api.transaction(r, false, true)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, attachmentLimit+65536)
	if e = r.ParseMultipartForm(attachmentLimit + 65536); e != nil {
		respondError(w, fail(400, "Unggahan tidak valid atau melampaui 8 MiB"))
		return
	}
	defer r.MultipartForm.RemoveAll()
	for key, values := range r.MultipartForm.Value {
		if len(values) != 1 || key != "requestId" && key != "scope" && key != "year" && key != "title" {
			respondError(w, fail(400, "Metadata unggahan tidak valid"))
			return
		}
	}
	if len(r.MultipartForm.File) != 1 || len(r.MultipartForm.File["file"]) != 1 {
		respondError(w, fail(400, "Pilih satu berkas bukti"))
		return
	}
	requestID, scope, title := r.FormValue("requestId"), r.FormValue("scope"), strings.TrimSpace(r.FormValue("title"))
	year, parseErr := strconv.Atoi(r.FormValue("year"))
	if !uuidPattern.MatchString(requestID) || !validScope(scope) || !a.allows(scope) || parseErr != nil || !validPeriod(year, "") || title == "" || len([]rune(title)) > 240 || strings.ContainsRune(title, 0) {
		respondError(w, fail(400, "Judul, organisasi, tahun atau identitas unggahan tidak valid"))
		return
	}
	fh := r.MultipartForm.File["file"][0]
	file, e := fh.Open()
	if e != nil {
		respondError(w, fail(400, "Berkas belum dapat dibaca"))
		return
	}
	defer file.Close()
	content, e := io.ReadAll(io.LimitReader(file, attachmentLimit+1))
	if e != nil {
		respondError(w, fail(400, "Berkas belum dapat dibaca"))
		return
	}
	typ, e := attachmentType(fh.Filename, content)
	if e != nil {
		respondError(w, e)
		return
	}
	sum := sha256.Sum256(content)
	checksum := hex.EncodeToString(sum[:])
	hash := digest([]any{scope, year, title, fh.Filename, checksum})
	old, found, e := replay(r.Context(), tx, requestID, a.ID, "FILE_UPLOAD", hash)
	if e != nil {
		respondError(w, e)
		return
	}
	if found {
		respond(w, 200, old)
		return
	}
	// Serialize content deduplication without modifying an existing file/title.
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,73029))`, scope+strconv.Itoa(year)+checksum); e != nil {
		respondError(w, e)
		return
	}
	var id string
	e = tx.QueryRow(r.Context(), `SELECT id::text FROM akip_berkas WHERE cakupan=$1 AND tahun=$2 AND checksum_sha256=$3`, scope, year, checksum).Scan(&id)
	duplicate := e == nil
	if errors.Is(e, pgx.ErrNoRows) {
		e = tx.QueryRow(r.Context(), `INSERT INTO akip_berkas(cakupan,tahun,judul,nama_berkas,jenis_media,checksum_sha256,ukuran_bita,isi,aktor_id)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9::uuid)RETURNING id::text`, scope, year, title, fh.Filename, typ, checksum, len(content), content, a.ID).Scan(&id)
	}
	if e != nil {
		respondError(w, e)
		return
	}
	var item Attachment
	e = tx.QueryRow(r.Context(), `SELECT id::text,cakupan,tahun,judul,nama_berkas,jenis_media,checksum_sha256,ukuran_bita,to_char(dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF') FROM akip_berkas WHERE id=$1::uuid`, id).Scan(&item.ID, &item.Scope, &item.Year, &item.Title, &item.FileName, &item.MediaType, &item.Checksum, &item.Size, &item.RecordedAt)
	if e != nil {
		respondError(w, e)
		return
	}
	result := map[string]any{"id": id, "attachment": item, "duplicate": duplicate, "replayed": false}
	if e = remember(r.Context(), tx, requestID, a.ID, "FILE_UPLOAD", hash, "", "", "", result); e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}

func (api *API) attachments(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Berkas operasional memerlukan hak pengelola AKIP"))
		return
	}
	year, _, scopes, e := filter(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	if r.URL.Query().Get("allYears") == "1" {
		year = 0
	}
	page, size, e := pagination(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if e != nil || len(q) > 200 {
		respondError(w, fail(400, "Filter berkas tidak valid"))
		return
	}
	where := ` WHERE ($1::int=0 OR tahun=$1) AND cakupan=ANY($2::text[]) AND($3='' OR strpos(lower(judul||' '||nama_berkas),lower($3))>0)`
	var total int
	if e = api.db.QueryRow(r.Context(), `SELECT count(*) FROM akip_berkas`+where, year, scopes, q).Scan(&total); e != nil {
		respondError(w, e)
		return
	}
	rows, e := api.db.Query(r.Context(), `SELECT id::text,cakupan,tahun,judul,nama_berkas,jenis_media,checksum_sha256,ukuran_bita,to_char(dicatat_pada,'YYYY-MM-DD"T"HH24:MI:SSOF') FROM akip_berkas`+where+` ORDER BY dicatat_pada DESC,id LIMIT $4 OFFSET $5`, year, scopes, q, size, (page-1)*size)
	if e != nil {
		respondError(w, e)
		return
	}
	defer rows.Close()
	items := []Attachment{}
	for rows.Next() {
		var x Attachment
		if e = rows.Scan(&x.ID, &x.Scope, &x.Year, &x.Title, &x.FileName, &x.MediaType, &x.Checksum, &x.Size, &x.RecordedAt); e != nil {
			respondError(w, e)
			return
		}
		items = append(items, x)
	}
	if e = rows.Err(); e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"rows": items, "total": total, "page": page, "pageSize": size})
}

func (api *API) attachmentFile(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Berkas operasional memerlukan hak pengelola AKIP"))
		return
	}
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas berkas tidak valid"))
		return
	}
	var name, typ string
	var content []byte
	e = api.db.QueryRow(r.Context(), `SELECT nama_berkas,jenis_media,isi FROM akip_berkas WHERE id=$1::uuid AND cakupan=ANY($2::text[])`, id, a.Scopes).Scan(&name, &typ, &content)
	if errors.Is(e, pgx.ErrNoRows) {
		e = fail(404, "Berkas tidak tersedia pada akses akun")
	}
	if e != nil {
		respondError(w, e)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))
	_, _ = w.Write(content)
}
