package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

type spartaAPI struct {
	db          *pgxpool.Pool
	application string
	cookieName  string
	division    string
}

type signedInUser struct {
	ID          string `json:"-"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	JobTitle    string `json:"jobTitle"`
}

var sourceSheets = []string{
	"Daftar Order", "Daftar Pelaksana", "Daftar Penyelia", "Billing",
	"Perubahan Target Selesai", "Perubahan Target Terima Alat", "Revisi Sertifikat",
}

func registerSpartaRoutes(mux *http.ServeMux, service string, db *pgxpool.Pool) {
	api := &spartaAPI{db: db, application: "main-portal", cookieName: "satusnsu_main_session"}
	if service == "lab-massa-api" {
		api.application = "lab-massa"
		api.cookieName = "satusnsu_massa_session"
		api.division = "massa"
	}
	mux.HandleFunc("POST /api/auth/login", api.login)
	mux.HandleFunc("POST /api/auth/logout", api.logout)
	mux.HandleFunc("GET /api/auth/me", api.me)
	mux.HandleFunc("GET /api/sparta/summary", api.summary)
	mux.HandleFunc("GET /api/sparta/records", api.records)
	mux.HandleFunc("GET /api/certificates/history", api.certificateHistory)
	mux.HandleFunc("GET /api/certificates/summary", api.certificateSummary)
	mux.HandleFunc("GET /api/certificates/records", api.certificateRecords)
	mux.HandleFunc("GET /api/analytics/registrations", api.registrationSummary)
	mux.HandleFunc("GET /api/analytics/registrations/records", api.registrationRecords)
}

func verifyArgon2ID(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory, iterations, parallelism uint32
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false
	}
	if memory < 8 || memory > 262144 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 16 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) < 16 || len(expected) > 64 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, uint8(parallelism), uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func (api *spartaAPI) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if json.NewDecoder(r.Body).Decode(&input) != nil || len(input.Username) > 64 || len(input.Password) > 256 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Permintaan tidak valid"})
		return
	}
	var user signedInUser
	var hash, status, applicationID string
	var lockedUntil *time.Time
	err := api.db.QueryRow(r.Context(), `
        SELECT u.id::text, u.username, u.display_name, COALESCE(u.job_title, ''),
               COALESCE(u.password_hash, ''), u.account_status::text, u.locked_until, a.id::text
        FROM users u JOIN access_grants g ON g.user_id=u.id
        JOIN applications a ON a.id=g.application_id
        WHERE u.username=$1 AND a.code=$2 AND a.is_active=true AND g.is_active=true
          AND g.valid_from<=now() AND (g.valid_until IS NULL OR g.valid_until>now())
        LIMIT 1`, strings.TrimSpace(input.Username), api.application).
		Scan(&user.ID, &user.Username, &user.DisplayName, &user.JobTitle, &hash, &status, &lockedUntil, &applicationID)
	if err != nil || status != "ACTIVE" || (lockedUntil != nil && lockedUntil.After(time.Now())) || !verifyArgon2ID(hash, input.Password) {
		if err == nil && status == "ACTIVE" && (lockedUntil == nil || lockedUntil.Before(time.Now())) {
			_, _ = api.db.Exec(r.Context(), `UPDATE users SET failed_login_count=failed_login_count+1,
                locked_until=CASE WHEN failed_login_count+1>=5 THEN now()+interval '15 minutes' ELSE NULL END
                WHERE id=$1::uuid`, user.ID)
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Akun, sandi, atau akses aplikasi tidak cocok"})
		return
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		writeJSON(w, 500, map[string]string{"error": "Gagal membuat sesi"})
		return
	}
	value := base64.RawURLEncoding.EncodeToString(token)
	digest := sha256.Sum256([]byte(value))
	expires := time.Now().Add(12 * time.Hour)
	tx, err := api.db.Begin(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Gagal membuat sesi"})
		return
	}
	defer tx.Rollback(r.Context())
	_, err = tx.Exec(r.Context(), `INSERT INTO refresh_sessions (user_id,application_id,token_hash,expires_at)
        VALUES ($1::uuid,$2::uuid,$3,$4)`, user.ID, applicationID, hex.EncodeToString(digest[:]), expires)
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE users SET failed_login_count=0,locked_until=NULL,last_login_at=now() WHERE id=$1::uuid`, user.ID)
	}
	if err != nil || tx.Commit(r.Context()) != nil {
		writeJSON(w, 500, map[string]string{"error": "Gagal membuat sesi"})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: api.cookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: expires})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, user)
}

func (api *spartaAPI) currentUser(ctx context.Context, r *http.Request) (signedInUser, error) {
	var user signedInUser
	cookie, err := r.Cookie(api.cookieName)
	if err != nil || len(cookie.Value) != 43 {
		return user, errors.New("missing session")
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	err = api.db.QueryRow(ctx, `
        SELECT u.id::text,u.username,u.display_name,COALESCE(u.job_title,'')
        FROM refresh_sessions s JOIN users u ON u.id=s.user_id
        JOIN applications a ON a.id=s.application_id
        JOIN access_grants g ON g.application_id=a.id AND g.user_id=u.id
        WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now()
          AND a.code=$2 AND a.is_active=true AND u.account_status='ACTIVE'
          AND g.is_active=true AND g.valid_from<=now()
          AND (g.valid_until IS NULL OR g.valid_until>now()) LIMIT 1`,
		hex.EncodeToString(digest[:]), api.application).
		Scan(&user.ID, &user.Username, &user.DisplayName, &user.JobTitle)
	return user, err
}

func (api *spartaAPI) me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	writeJSON(w, 200, user)
}

func (api *spartaAPI) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(api.cookieName); err == nil {
		digest := sha256.Sum256([]byte(cookie.Value))
		if _, err := api.db.Exec(r.Context(), `UPDATE refresh_sessions SET revoked_at=now() WHERE token_hash=$1`, hex.EncodeToString(digest[:])); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Gagal keluar. Coba lagi."})
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: api.cookieName, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"status": "signed_out"})
}

func (api *spartaAPI) summary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, 401, map[string]string{"error": "Silakan masuk"})
		return
	}
	division := api.division
	if division == "" {
		division = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("division")))
	}
	if len(division) > 64 {
		writeJSON(w, 400, map[string]string{"error": "Bidang tidak valid"})
		return
	}
	through := r.URL.Query().Get("through")
	if through == "" {
		through = "2026-12-31"
	}
	cutoff, err := time.Parse("2006-01-02", through)
	if err != nil || cutoff.Year() != 2026 {
		writeJSON(w, 400, map[string]string{"error": "Tanggal tidak valid"})
		return
	}
	rows, err := api.db.Query(r.Context(), `
        SELECT EXTRACT(MONTH FROM authorized_on)::int, count(*)::int
        FROM sparta_certificate_facts
        WHERE authorized_on>=DATE '2026-01-01' AND authorized_on<=$1::date
          AND ($2='' OR source_division=$2)
        GROUP BY 1 ORDER BY 1`, through, division)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	monthly := make([]int, 12)
	for rows.Next() {
		var month, count int
		if rows.Scan(&month, &count) == nil && month >= 1 && month <= 12 {
			monthly[month-1] = count
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	total := 0
	for _, n := range monthly {
		total += n
	}
	divisions := map[string]int{}
	if division == "" {
		byDivision, err := api.db.Query(r.Context(), `SELECT source_division,count(*)::int FROM sparta_certificate_facts
            WHERE authorized_on>=DATE '2026-01-01' AND authorized_on<=$1::date GROUP BY 1 ORDER BY 1`, through)
		if err != nil {
			writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
			return
		}
		for byDivision.Next() {
			var name string
			var count int
			if byDivision.Scan(&name, &count) == nil {
				divisions[name] = count
			}
		}
		err = byDivision.Err()
		byDivision.Close()
		if err != nil {
			writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
			return
		}
	}
	var sourceAsOf *time.Time
	_ = api.db.QueryRow(r.Context(), `SELECT max(source_as_of) FROM import_batches WHERE source_system='SPARTA' AND status='APPLIED'`).Scan(&sourceAsOf)
	writeJSON(w, 200, map[string]any{"year": 2026, "through": through, "division": division, "total": total, "monthly": monthly, "byDivision": divisions, "sourceAsOf": sourceAsOf})
}

func (api *spartaAPI) records(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, 401, map[string]string{"error": "Silakan masuk"})
		return
	}
	sheet := r.URL.Query().Get("sheet")
	valid := false
	for _, name := range sourceSheets {
		if sheet == name {
			valid = true
			break
		}
	}
	if !valid {
		writeJSON(w, 400, map[string]string{"error": "Lembar tidak valid"})
		return
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > 10000 {
		page = 1
	}
	const pageSize = 25
	condition := `r.import_batch_id=(SELECT id FROM import_batches WHERE source_system='SPARTA' AND status='APPLIED'
        ORDER BY source_as_of DESC NULLS LAST, uploaded_at DESC LIMIT 1) AND r.source_sheet=$1`
	if api.division == "massa" {
		condition += ` AND EXISTS (SELECT 1 FROM sparta_certificate_facts f
            JOIN import_rows source_order ON source_order.id=f.import_row_id
            WHERE f.source_division='massa' AND (
              (r.source_sheet='Daftar Order' AND r.id=source_order.id)
              OR (r.source_sheet IN ('Daftar Pelaksana','Daftar Penyelia','Billing')
                  AND r.raw_data->>'No. Order'=f.order_number
                  AND (SELECT count(*) FROM sparta_certificate_facts candidate
                       WHERE candidate.order_number=f.order_number)=1)
              OR (r.source_sheet IN ('Perubahan Target Selesai','Perubahan Target Terima Alat')
                  AND r.raw_data->>'ID Pendaftarankalibrasi Detil'=f.source_detail_id)
              OR (r.source_sheet='Revisi Sertifikat'
                  AND (substring(COALESCE(r.raw_data->>'File Lama','') from 'S[.][0-9]{2}-[0-9]{4}') IS NULL
                    OR substring(COALESCE(r.raw_data->>'File Baru','') from 'S[.][0-9]{2}-[0-9]{4}') IS NULL
                    OR substring(COALESCE(r.raw_data->>'File Lama','') from 'S[.][0-9]{2}-[0-9]{4}')
                       = substring(COALESCE(r.raw_data->>'File Baru','') from 'S[.][0-9]{2}-[0-9]{4}'))
                  AND COALESCE(
                    substring(COALESCE(r.raw_data->>'File Lama','') from 'S[.][0-9]{2}-[0-9]{4}'),
                    substring(COALESCE(r.raw_data->>'File Baru','') from 'S[.][0-9]{2}-[0-9]{4}')
                  )=f.certificate_number)
            ))`
	}
	var total int
	if err := api.db.QueryRow(r.Context(), `SELECT count(*)::int FROM import_rows r WHERE `+condition, sheet).Scan(&total); err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	rows, err := api.db.Query(r.Context(), `SELECT r.source_row_number,r.raw_data FROM import_rows r WHERE `+condition+
		` ORDER BY r.source_row_number LIMIT $2 OFFSET $3`, sheet, pageSize, (page-1)*pageSize)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	type record struct {
		SourceRowNumber int             `json:"sourceRowNumber"`
		Fields          json.RawMessage `json:"fields"`
	}
	records := []record{}
	for rows.Next() {
		var item record
		if rows.Scan(&item.SourceRowNumber, &item.Fields) == nil {
			records = append(records, item)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data belum tersedia"})
		return
	}
	writeJSON(w, 200, map[string]any{"sheet": sheet, "page": page, "pageSize": pageSize, "total": total, "records": records})
}
