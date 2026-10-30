package sistu

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const sourceFileLimit = 16 * 1024 * 1024
const sourceEntryLimit = 5000
const sourceArchiveEntries = 100

var driveIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{10,160}$`)

func driveIDValid(id string) bool { return driveIDPattern.MatchString(id) }

type driveFile struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	MimeType     string   `json:"mimeType"`
	Version      string   `json:"version"`
	ModifiedTime string   `json:"modifiedTime"`
	Size         string   `json:"size"`
	Trashed      bool     `json:"trashed"`
	Parents      []string `json:"parents"`
	Capabilities struct {
		CanDownload bool `json:"canDownload"`
	} `json:"capabilities"`
	ShortcutDetails struct {
		TargetID string `json:"targetId"`
	} `json:"shortcutDetails"`
	Path    string `json:"-"`
	Status  string `json:"-"`
	Content []byte `json:"-"`
}

var sourceHTTPClient = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return errors.New("redirect not allowed") }}
var sourceTokenCache struct {
	sync.Mutex
	token, configHash string
	until             time.Time
}

func driveAuthMode() string {
	if os.Getenv("SISTU_DRIVE_SERVICE_ACCOUNT_JSON") != "" {
		return "SERVICE_ACCOUNT"
	}
	if os.Getenv("SISTU_DRIVE_REFRESH_TOKEN") != "" && os.Getenv("SISTU_DRIVE_CLIENT_ID") != "" && os.Getenv("SISTU_DRIVE_CLIENT_SECRET") != "" {
		return "OAUTH_REFRESH"
	}
	if os.Getenv("SISTU_DRIVE_ACCESS_TOKEN") != "" {
		return "ACCESS_TOKEN"
	}
	return "NOT_CONFIGURED"
}

// OAuth read access may cover more files than this application is permitted to
// expose. The server-owned lab/root allowlist remains authoritative.
func driveRoots(labID string) []string {
	var roots map[string][]string
	if json.Unmarshal([]byte(os.Getenv("SISTU_DRIVE_ALLOWED_ROOTS")), &roots) != nil {
		return []string{}
	}
	allowed := []string{}
	for _, root := range roots[labID] {
		if driveIDValid(root) {
			allowed = append(allowed, root)
		}
	}
	return allowed
}
func driveRootAllowed(labID, rootID string) bool {
	for _, root := range driveRoots(labID) {
		if root == rootID {
			return true
		}
	}
	return false
}

func driveToken(ctx context.Context) (string, error) {
	mode := driveAuthMode()
	if mode == "NOT_CONFIGURED" {
		return "", fail(409, "Koneksi baca Drive institusi belum dikonfigurasi di server. Impor berkas manual tetap tersedia.")
	}
	if mode == "ACCESS_TOKEN" {
		return strings.TrimSpace(os.Getenv("SISTU_DRIVE_ACCESS_TOKEN")), nil
	}
	configHash := checksum([]byte(os.Getenv("SISTU_DRIVE_SERVICE_ACCOUNT_JSON") + os.Getenv("SISTU_DRIVE_REFRESH_TOKEN") + os.Getenv("SISTU_DRIVE_CLIENT_ID") + os.Getenv("SISTU_DRIVE_CLIENT_SECRET")))
	sourceTokenCache.Lock()
	defer sourceTokenCache.Unlock()
	if sourceTokenCache.configHash == configHash && time.Now().Add(time.Minute).Before(sourceTokenCache.until) {
		return sourceTokenCache.token, nil
	}
	form := url.Values{}
	if mode == "OAUTH_REFRESH" {
		form.Set("grant_type", "refresh_token")
		form.Set("refresh_token", os.Getenv("SISTU_DRIVE_REFRESH_TOKEN"))
		form.Set("client_id", os.Getenv("SISTU_DRIVE_CLIENT_ID"))
		form.Set("client_secret", os.Getenv("SISTU_DRIVE_CLIENT_SECRET"))
	} else {
		var conf struct {
			ClientEmail string `json:"client_email"`
			PrivateKey  string `json:"private_key"`
			TokenURI    string `json:"token_uri"`
		}
		if json.Unmarshal([]byte(os.Getenv("SISTU_DRIVE_SERVICE_ACCOUNT_JSON")), &conf) != nil || conf.ClientEmail == "" || conf.TokenURI != "" && conf.TokenURI != "https://oauth2.googleapis.com/token" {
			return "", fail(503, "Konfigurasi akun sumber Drive tidak valid")
		}
		block, _ := pem.Decode([]byte(conf.PrivateKey))
		if block == nil {
			return "", fail(503, "Konfigurasi akun sumber Drive tidak valid")
		}
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return "", fail(503, "Konfigurasi akun sumber Drive tidak valid")
		}
		key, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return "", fail(503, "Konfigurasi akun sumber Drive tidak valid")
		}
		header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
		now := time.Now().Unix()
		claims, _ := json.Marshal(map[string]any{"iss": conf.ClientEmail, "scope": "https://www.googleapis.com/auth/drive.readonly", "aud": "https://oauth2.googleapis.com/token", "iat": now, "exp": now + 3600})
		unsigned := header + "." + base64.RawURLEncoding.EncodeToString(claims)
		sum := sha256.Sum256([]byte(unsigned))
		signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
		if err != nil {
			return "", fail(503, "Koneksi Drive belum tersedia")
		}
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
		form.Set("assertion", unsigned+"."+base64.RawURLEncoding.EncodeToString(signature))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := sourceHTTPClient.Do(req)
	if err != nil {
		return "", fail(503, "Koneksi autentikasi Drive belum tersedia")
	}
	defer res.Body.Close()
	var token struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 64*1024)).Decode(&token) != nil || token.AccessToken == "" {
		return "", fail(503, "Akun sumber Drive belum dapat diotorisasi")
	}
	if token.ExpiresIn <= 0 || token.ExpiresIn > 3600 {
		token.ExpiresIn = 300
	}
	sourceTokenCache.token = token.AccessToken
	sourceTokenCache.configHash = configHash
	sourceTokenCache.until = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	return token.AccessToken, nil
}

func driveRequest(ctx context.Context, path string, query url.Values, limit int64) ([]byte, error) {
	token, err := driveToken(ctx)
	if err != nil {
		return nil, err
	}
	u := "https://www.googleapis.com/drive/v3/" + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := sourceHTTPClient.Do(req)
	if err != nil {
		return nil, fail(503, "Drive belum dapat dihubungi")
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return nil, fail(403, "Akun sumber tidak dapat membaca folder atau berkas Drive ini")
	}
	if res.StatusCode == 404 {
		return nil, fail(404, "Sumber Drive tidak ditemukan atau aksesnya dicabut")
	}
	if res.StatusCode != 200 {
		return nil, fail(503, "Drive menolak pengambilan sumber; coba lagi setelah akses dipastikan")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, fail(503, "Unduhan sumber belum lengkap")
	}
	if int64(len(data)) > limit {
		return nil, fail(413, "Berkas atau indeks sumber melebihi batas yang didukung")
	}
	return data, nil
}

const driveFields = "id,name,mimeType,version,modifiedTime,size,trashed,parents,capabilities(canDownload),shortcutDetails(targetId)"

func getDriveFile(ctx context.Context, id string) (driveFile, error) {
	var file driveFile
	if !driveIDValid(id) {
		return file, fail(400, "Identitas berkas Drive tidak valid")
	}
	raw, err := driveRequest(ctx, "files/"+id, url.Values{"fields": {driveFields}, "supportsAllDrives": {"true"}}, 256*1024)
	if err != nil {
		return file, err
	}
	if json.Unmarshal(raw, &file) != nil || file.ID != id {
		return file, fail(503, "Metadata sumber Drive tidak valid")
	}
	return file, nil
}

func inventoryDrive(ctx context.Context, root string) ([]driveFile, error) {
	folder, err := getDriveFile(ctx, root)
	if err != nil {
		return nil, err
	}
	if folder.MimeType != "application/vnd.google-apps.folder" || folder.Trashed {
		return nil, fail(400, "Sumber harus berupa folder Drive aktif")
	}
	type entry struct {
		id, path string
		depth    int
	}
	queue := []entry{{root, folder.Name, 0}}
	seen := map[string]bool{}
	out := []driveFile{}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if seen[current.id] {
			continue
		}
		seen[current.id] = true
		if len(seen) > 400 || current.depth > 25 {
			return nil, fail(413, "Folder terlalu luas; gunakan folder sumber yang lebih khusus")
		}
		page := ""
		for {
			q := url.Values{"q": {"'" + current.id + "' in parents and trashed = false"}, "fields": {"nextPageToken,files(" + driveFields + ")"}, "pageSize": {"1000"}, "supportsAllDrives": {"true"}, "includeItemsFromAllDrives": {"true"}}
			if page != "" {
				q.Set("pageToken", page)
			}
			raw, err := driveRequest(ctx, "files", q, 4*1024*1024)
			if err != nil {
				return nil, err
			}
			var body struct {
				NextPageToken string      `json:"nextPageToken"`
				Files         []driveFile `json:"files"`
			}
			if json.Unmarshal(raw, &body) != nil {
				return nil, fail(503, "Daftar berkas Drive tidak dapat dibaca")
			}
			for _, f := range body.Files {
				if !driveIDValid(f.ID) || len(f.Name) > 1000 {
					return nil, fail(503, "Identitas sumber tidak valid")
				}
				f.Path = current.path + "/" + f.Name
				if !text(f.Path, 2000, true) {
					return nil, fail(413, "Jalur sumber terlalu panjang; pilih subfolder sumber yang lebih khusus")
				}
				if f.MimeType == "application/vnd.google-apps.folder" {
					queue = append(queue, entry{f.ID, f.Path, current.depth + 1})
					continue
				}
				f.Status = "AVAILABLE"
				if f.MimeType == "application/vnd.google-apps.shortcut" {
					f.Status = "SHORTCUT"
				} else if !f.Capabilities.CanDownload {
					f.Status = "DOWNLOAD_DENIED"
				}
				out = append(out, f)
				if len(out) > sourceEntryLimit {
					return nil, fail(413, "Sumber melebihi 5.000 berkas; gunakan subfolder yang lebih khusus")
				}
			}
			page = body.NextPageToken
			if page == "" {
				break
			}
			if len(page) > 4096 {
				return nil, fail(503, "Halaman sumber tidak valid")
			}
		}
	}
	return out, nil
}

func driveFileContent(ctx context.Context, f driveFile) ([]byte, string, error) {
	if f.Trashed || !f.Capabilities.CanDownload {
		return nil, "", fail(403, "Berkas tidak dapat diunduh dari sumber")
	}
	if n, _ := strconv.ParseInt(f.Size, 10, 64); n > sourceFileLimit {
		return nil, "", fail(413, "Berkas melebihi 16 MB; gunakan tautan sumber atau berkas terpilih yang lebih kecil")
	}
	name := f.Name
	path := "files/" + f.ID
	q := url.Values{"alt": {"media"}, "supportsAllDrives": {"true"}}
	switch f.MimeType {
	case "application/vnd.google-apps.spreadsheet":
		path += "/export"
		q = url.Values{"mimeType": {"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}}
		name += ".xlsx"
	case "application/vnd.google-apps.document":
		path += "/export"
		q = url.Values{"mimeType": {"application/vnd.openxmlformats-officedocument.wordprocessingml.document"}}
		name += ".docx"
	case "application/vnd.google-apps.shortcut":
		return nil, "", fail(409, "Shortcut perlu dikonfigurasi sebagai sumber tersendiri agar cakupannya jelas")
	}
	data, err := driveRequest(ctx, path, q, sourceFileLimit)
	if err != nil {
		return nil, "", err
	}
	if _, err = sourceFileType(name, data); err != nil {
		return nil, "", err
	}
	after, err := getDriveFile(ctx, f.ID)
	if err != nil {
		return nil, "", err
	}
	if after.Version != f.Version || after.ModifiedTime != f.ModifiedTime || after.Trashed {
		return nil, "", fail(409, "Berkas berubah selama pengambilan; periksa ulang sumber sebelum mencoba lagi")
	}
	return data, name, nil
}

func driveURLID(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Host != "drive.google.com" && u.Host != "docs.google.com") {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i, p := range parts {
		if p == "d" && i+1 < len(parts) && driveIDValid(parts[i+1]) {
			return parts[i+1]
		}
	}
	if id := u.Query().Get("id"); driveIDValid(id) {
		return id
	}
	return ""
}

// A stored catalogue is not an authorization lease. Every protected read of a
// captured Drive version checks the current root, file permissions and ancestry.
// This uses the fixed Google API endpoint, never a URL from a document record.
func authorizeCapturedDriveVersion(ctx context.Context, labID, rootID, fileID string) error {
	if !driveRootAllowed(labID, rootID) || !driveIDValid(fileID) {
		return fail(403, "Folder sumber tidak lagi diizinkan untuk laboratorium ini")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	root, err := getDriveFile(ctx, rootID)
	if err != nil {
		return capturedDriveError(err)
	}
	if root.Trashed || root.MimeType != "application/vnd.google-apps.folder" {
		return fail(403, "Folder sumber tidak lagi tersedia sebagai folder yang diizinkan")
	}
	file, err := getDriveFile(ctx, fileID)
	if err != nil {
		return capturedDriveError(err)
	}
	if !capturedDriveFileAllowed(file) {
		return fail(403, "Berkas sumber tidak lagi mengizinkan pengunduhan format ini")
	}
	type ancestor struct {
		id    string
		depth int
	}
	queue := []ancestor{}
	for _, parent := range file.Parents {
		queue = append(queue, ancestor{parent, 0})
	}
	seen := map[string]bool{}
	within := false
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if seen[current.id] {
			continue
		}
		seen[current.id] = true
		if len(seen) > 50 || current.depth > 25 {
			return fail(403, "Hubungan folder sumber tidak dapat dipastikan dalam batas pemeriksaan")
		}
		if current.id == rootID {
			within = true
			break
		}
		if !driveIDValid(current.id) {
			return fail(403, "Hubungan folder sumber tidak valid")
		}
		parent, err := getDriveFile(ctx, current.id)
		if err != nil {
			return capturedDriveError(err)
		}
		if parent.Trashed || parent.MimeType != "application/vnd.google-apps.folder" {
			return fail(403, "Jalur sumber tidak lagi berada pada folder lab yang diizinkan")
		}
		for _, id := range parent.Parents {
			queue = append(queue, ancestor{id, current.depth + 1})
		}
	}
	if !within {
		return fail(403, "Berkas telah pindah keluar dari folder sumber yang diizinkan")
	}
	// Recheck the file after walking its parents to detect a concurrent move or
	// download-permission change during this authorization decision.
	after, err := getDriveFile(ctx, fileID)
	if err != nil {
		return capturedDriveError(err)
	}
	if !capturedDriveFileAllowed(after) || after.Version != file.Version || !sameSourceParents(after.Parents, file.Parents) {
		return fail(403, "Akses atau lokasi sumber berubah selama pemeriksaan; periksa ulang sumber")
	}
	if !driveRootAllowed(labID, rootID) {
		return fail(403, "Folder sumber tidak lagi diizinkan untuk laboratorium ini")
	}
	return nil
}

func capturedDriveFileAllowed(file driveFile) bool {
	if file.Trashed || !file.Capabilities.CanDownload || file.MimeType == "application/vnd.google-apps.shortcut" || file.MimeType == "application/vnd.google-apps.folder" {
		return false
	}
	switch file.MimeType {
	case "application/vnd.google-apps.spreadsheet", "application/vnd.google-apps.document", "application/pdf", "image/png", "image/jpeg", "application/msword", "application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return true
	case "application/octet-stream":
		name := strings.ToLower(file.Name)
		for _, ext := range []string{".pdf", ".png", ".jpg", ".jpeg", ".doc", ".docx", ".xls", ".xlsx"} {
			if strings.HasSuffix(name, ext) {
				return true
			}
		}
	}
	return false
}
func sameSourceParents(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]int{}
	for _, id := range a {
		seen[id]++
	}
	for _, id := range b {
		seen[id]--
		if seen[id] < 0 {
			return false
		}
	}
	return true
}
func capturedDriveError(err error) error {
	var p problem
	if errors.As(err, &p) && (p.status == 401 || p.status == 403 || p.status == 404) {
		return fail(403, "Akses sumber Drive tidak lagi dapat dibuktikan; salinan bukti belum dapat dibuka")
	}
	return fail(503, "Izin sumber Drive belum dapat diperiksa; coba lagi setelah koneksi sumber tersedia")
}

func driveSourceMessage(err error) string {
	var p problem
	if errors.As(err, &p) {
		return p.message
	}
	return fmt.Sprint("Sumber belum dapat diproses; data sebelumnya dipertahankan")
}
