package sistu

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"strconv"
	"strings"
)

const sourceUploadLimit = 18 * 1024 * 1024

type sourceUploadInput struct {
	Common
	FileName    string `json:"fileName"`
	Content     []byte `json:"content"`
	ArchiveMode string `json:"archiveMode"`
}

// Multipart is admitted only on the registered source-upload endpoint. The
// normal same-origin/header, current-manager and transaction checks still run.
func sourceMultipartUpload(r *http.Request) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && media == "multipart/form-data" && r.Method == http.MethodPost && r.Pattern == "POST /api/sistu/document-sources/{source}/upload"
}

func decodeSourceUpload(w http.ResponseWriter, r *http.Request, v *sourceUploadInput) error {
	if !sourceMultipartUpload(r) {
		if err := decode(w, r, v); err != nil {
			return err
		}
		if len(v.Content) > 8*1024*1024 {
			return fail(413, "Unggahan JSON dibatasi 8 MB. Gunakan unggahan berkas untuk berkas sampai 16 MB.")
		}
		return nil
	}
	_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if params["boundary"] == "" {
		return fail(400, "Batas formulir unggahan tidak tersedia")
	}
	r.Body = http.MaxBytesReader(w, r.Body, sourceUploadLimit)
	reader := multipart.NewReader(r.Body, params["boundary"])
	fields := map[string]string{}
	fileName, hasFile, parts := "", false, 0
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fail(400, "Formulir unggahan tidak lengkap atau melebihi batas")
		}
		parts++
		if parts > 7 {
			_ = part.Close()
			return fail(400, "Formulir hanya menerima satu berkas dan identitas unggahan")
		}
		key := part.FormName()
		if part.FileName() != "" {
			if key != "file" || hasFile {
				_ = part.Close()
				return fail(400, "Pilih tepat satu berkas untuk diunggah")
			}
			hasFile, fileName = true, part.FileName()
			v.Content, err = io.ReadAll(io.LimitReader(part, sourceFileLimit+1))
			_ = part.Close()
			if err != nil || len(v.Content) > sourceFileLimit {
				return fail(413, "Berkas unggahan melebihi batas 16 MB")
			}
			continue
		}
		if key != "laboratoryId" && key != "requestId" && key != "revision" && key != "fileName" && key != "archiveMode" {
			_ = part.Close()
			return fail(400, "Isian formulir unggahan tidak dikenali")
		}
		if _, exists := fields[key]; exists {
			_ = part.Close()
			return fail(400, "Isian formulir unggahan berulang")
		}
		value, err := io.ReadAll(io.LimitReader(part, 4097))
		_ = part.Close()
		if err != nil || len(value) > 4096 {
			return fail(400, "Identitas unggahan terlalu panjang")
		}
		fields[key] = string(value)
	}
	if !hasFile || len(v.Content) == 0 {
		return fail(400, "Pilih satu berkas yang berisi data")
	}
	revision, err := strconv.Atoi(fields["revision"])
	if err != nil {
		return fail(400, "Revisi sumber unggahan tidak valid")
	}
	v.Common = Common{LaboratoryID: fields["laboratoryId"], RequestID: fields["requestId"], Revision: revision}
	v.FileName, v.ArchiveMode = fileName, fields["archiveMode"]
	if fields["fileName"] != "" {
		v.FileName = fields["fileName"]
	}
	return nil
}

// These additional formats are immutable download-only evidence. They are not
// executed, rendered as HTML, or admitted to structured workbook extraction.
func sourceFileType(name string, data []byte) (string, error) {
	if encryptedOfficeSource(name, data) {
		if len(data) > sourceFileLimit || !text(name, 180, true) || strings.ContainsAny(name, "/\\\r\n") {
			return "", fail(400, "Berkas arsip terenkripsi harus bernama jelas dan berukuran paling banyak 16 MB")
		}
		// Retain the original encrypted envelope for download. It is neither
		// a readable XLSX nor eligible for automatic structured extraction.
		return "application/octet-stream", nil
	}
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".xlsm":
		if _, err := fileTypeWithLimit(strings.TrimSuffix(name, path.Ext(name))+".xlsx", data, sourceFileLimit); err != nil {
			return "", err
		}
		return "application/vnd.ms-excel.sheet.macroEnabled.12", nil
	case ".ppt":
		if _, err := fileTypeWithLimit(strings.TrimSuffix(name, path.Ext(name))+".doc", data, sourceFileLimit); err != nil {
			return "", err
		}
		return "application/vnd.ms-powerpoint", nil
	case ".zip":
		if len(data) == 0 || len(data) > sourceFileLimit || !text(name, 180, true) || strings.ContainsAny(name, "/\\\r\n") {
			return "", fail(400, "Arsip asli harus bernama jelas dan berukuran paling banyak 16 MB")
		}
		archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return "", fail(400, "Arsip ZIP asli tidak dapat dibaca")
		}
		if len(archive.File) > sourceArchiveEntries {
			return "", fail(413, "ZIP dibatasi 100 entri dan total isi 32 MB")
		}
		var expanded uint64
		for _, entry := range archive.File {
			if entry.FileInfo().IsDir() {
				continue
			}
			if _, err := safeSourcePath(entry.Name); err != nil {
				return "", err
			}
			expanded += entry.UncompressedSize64
			if entry.UncompressedSize64 > sourceFileLimit || expanded > 32*1024*1024 {
				return "", fail(413, "ZIP dibatasi berkas 16 MB dan total isi 32 MB")
			}
		}
		return "application/zip", nil
	default:
		return fileTypeWithLimit(name, data, sourceFileLimit)
	}
}

func encryptedOfficeSource(name string, data []byte) bool {
	if strings.ToLower(path.Ext(name)) != ".xlsx" || len(data) < 512 || !bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
		return false
	}
	for _, name := range []string{"EncryptionInfo", "EncryptedPackage"} {
		marker := make([]byte, (len(name)+1)*2)
		for i := range name {
			marker[i*2] = name[i]
		}
		if !bytes.Contains(data, marker) {
			return false
		}
	}
	return true
}
