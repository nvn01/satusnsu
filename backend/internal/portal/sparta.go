package portal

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
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nvn01/satusnsu/backend/internal/adminops"
	"github.com/nvn01/satusnsu/backend/internal/akip"
	"github.com/nvn01/satusnsu/backend/internal/cmc"
	"github.com/nvn01/satusnsu/backend/internal/manualup"
	"github.com/nvn01/satusnsu/backend/internal/sistu"
	"golang.org/x/crypto/argon2"
)

type spartaAPI struct {
	db          *pgxpool.Pool
	application string
	cookieName  string
	division    string
}

type signedInUser struct {
	ID               string              `json:"-"`
	Username         string              `json:"username"`
	DisplayName      string              `json:"displayName"`
	JobTitle         string              `json:"jobTitle"`
	Role             string              `json:"role"`
	Roles            []portalRole        `json:"roles"`
	Profile          string              `json:"profile"`
	Laboratories     []accountLaboratory `json:"laboratories,omitempty"`
	SessionExpiresAt time.Time           `json:"-"`
}

type accountLaboratory struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func (api *spartaAPI) loadLaboratories(ctx context.Context, user *signedInUser) error {
	if user.Profile != "lab" && user.Profile != "up" {
		return nil
	}
	rows, err := api.db.Query(ctx, `SELECT l.id::text,l.kode,l.nama FROM keanggotaan_laboratorium m
JOIN laboratorium l ON l.id=m.laboratorium_id WHERE m.pengguna_id=$1::uuid AND l.aktif AND($2::text<>'up' OR l.kode IN('SNSU-KIMIA','SNSU-BIOLOGI'))
AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date)
AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) ORDER BY l.nama`, user.ID, user.Profile)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var lab accountLaboratory
		if err = rows.Scan(&lab.ID, &lab.Code, &lab.Name); err != nil {
			return err
		}
		user.Laboratories = append(user.Laboratories, lab)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if len(user.Laboratories) == 0 {
		return errors.New("no current laboratory membership")
	}
	return nil
}

func registerSpartaRoutes(mux *http.ServeMux, service string, db *pgxpool.Pool) *adminops.Handler {
	api := &spartaAPI{db: db, application: "main-portal", cookieName: "satusnsu_main_session"}
	operations := adminops.New(db, adminops.Config{Authorize: api.authorizeAdminData, AuthorizeFrontend: api.authorizeFrontendObservation, VerifyPublication: api.verifyAdminSourcePublication})
	operations.Register(mux)
	cmc.Register(mux, db, api.application)
	sistu.Register(mux, db, api.application)
	akip.Register(mux, db, api.application)
	manualup.Register(mux, db, api.application)
	mux.HandleFunc("GET /api/reports/composer", api.scoped(api.reportComposerCatalogue))
	mux.HandleFunc("GET /api/reports/composer/export", api.scoped(api.reportComposerExport))
	api.registerCustomerCMCRoutes(mux)
	mux.HandleFunc("GET /api/cooperation/summary", api.cooperationSummary)
	mux.HandleFunc("GET /api/cooperation/records", api.cooperationList)
	mux.HandleFunc("GET /api/cooperation/export", api.cooperationExport)
	mux.HandleFunc("GET /api/cooperation/records/{id}", api.cooperationDetail)
	mux.HandleFunc("POST /api/cooperation/records", api.cooperationSave)
	mux.HandleFunc("POST /api/cooperation/records/{id}/versions", api.cooperationSave)
	mux.HandleFunc("GET /api/cooperation/files", api.cooperationFiles)
	mux.HandleFunc("POST /api/cooperation/files", api.cooperationUpload)
	mux.HandleFunc("GET /api/cooperation/files/{id}", api.cooperationDownload)
	mux.HandleFunc("POST /api/auth/login", api.login)
	mux.HandleFunc("POST /api/auth/logout", api.logout)
	mux.HandleFunc("GET /api/auth/me", api.me)
	mux.HandleFunc("POST /api/auth/context", api.changePortalContext)
	mux.HandleFunc("GET /api/feedback-followup", api.feedbackList)
	mux.HandleFunc("GET /api/feedback-followup/export", api.feedbackExport)
	mux.HandleFunc("GET /api/feedback-followup/{key}", api.feedbackDetail)
	mux.HandleFunc("POST /api/feedback-followup/{key}/events", api.feedbackAppend)
	mux.HandleFunc("GET /api/sparta/summary", api.scoped(api.summary))
	mux.HandleFunc("GET /api/sparta/insights", api.scoped(api.insights))
	mux.HandleFunc("GET /api/sparta/insight-records", api.scoped(api.insightRecords))
	mux.HandleFunc("GET /api/sparta/activities", api.scoped(api.activities))
	mux.HandleFunc("GET /api/certificates/history", api.scoped(api.certificateHistory))
	mux.HandleFunc("GET /api/certificates/records", api.scoped(api.certificateRecords))
	mux.HandleFunc("GET /api/sparta/activity-records", api.scoped(api.activityRecords))
	mux.HandleFunc("GET /api/analytics/service-activity", api.scoped(api.validatedActivities))
	mux.HandleFunc("GET /api/analytics/service-activity/records", api.scoped(api.validatedActivityRecords))
	mux.HandleFunc("GET /api/analytics/registrations", api.scoped(api.registrationSummary))
	mux.HandleFunc("GET /api/analytics/registrations/records", api.scoped(api.registrationRecords))
	mux.HandleFunc("GET /api/analytics/mrq-dashboard", api.scoped(api.mrqDashboard))
	mux.HandleFunc("GET /api/analytics/mrq-dashboard/records", api.scoped(api.mrqDashboardRecords))
	mux.HandleFunc("GET /api/analytics/certificate-recap", api.scoped(api.certificateRecap))
	mux.HandleFunc("GET /api/analytics/certificate-recap/export", api.scoped(api.recapExport))
	mux.HandleFunc("GET /api/analytics/services", api.scoped(api.serviceExploration))
	mux.HandleFunc("GET /api/analytics/mrb-performance", api.scoped(api.mrbPerformance))
	mux.HandleFunc("GET /api/analytics/recalibration-calendar", api.scoped(api.recalibrationCalendar))
	mux.HandleFunc("GET /api/analytics/mrb-performance/export", api.scoped(api.mrbExport))
	mux.HandleFunc("GET /api/analytics/budget-outputs", api.scoped(api.budgetOutputSummary))
	mux.HandleFunc("GET /api/analytics/budget-outputs/export", api.scoped(api.budgetOutputExport))
	mux.HandleFunc("GET /api/analytics/executive", api.scoped(api.executiveSummary))
	mux.HandleFunc("GET /api/analytics/executive/export", api.scoped(api.executiveExport))
	mux.HandleFunc("GET /api/table-view", api.scoped(api.tableView))
	mux.HandleFunc("POST /api/table-view", api.scoped(api.tableView))
	mux.HandleFunc("GET /api/table-view/export", api.scoped(api.tableExport))
	mux.HandleFunc("POST /api/table-view/export", api.scoped(api.tableExport))
	return operations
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
        SELECT u.id::text, u.nama_pengguna, u.nama_tampilan, COALESCE(u.jabatan, ''),
               COALESCE(u.hash_kata_sandi, ''), u.status_akun::text, u.terkunci_sampai, a.id::text, p.kode
        FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id
        JOIN aplikasi a ON a.id=g.aplikasi_id
        JOIN peran p ON p.id=g.peran_id
        WHERE u.nama_pengguna=$1 AND a.kode=$2 AND a.aktif=true AND g.aktif=true
          AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
        ORDER BY CASE p.kode WHEN 'admin_data_technical' THEN -2 WHEN 'admin_data_manager' THEN -1 WHEN 'snsu_deputy' THEN 0 WHEN 'snsu_mrb_director' THEN 1
          WHEN 'snsu_tk_director' THEN 1 WHEN 'snsu_tk_viewer' THEN 2 WHEN 'director_viewer' THEN 3 WHEN 'service_followup_mrb' THEN 4 ELSE 9 END,p.kode
        LIMIT 1`, strings.TrimSpace(input.Username), api.application).
		Scan(&user.ID, &user.Username, &user.DisplayName, &user.JobTitle, &hash, &status, &lockedUntil, &applicationID, &user.Role)
	if err != nil || status != "ACTIVE" || (lockedUntil != nil && lockedUntil.After(time.Now())) || !verifyArgon2ID(hash, input.Password) {
		if err == nil && status == "ACTIVE" && (lockedUntil == nil || lockedUntil.Before(time.Now())) {
			_, _ = api.db.Exec(r.Context(), `UPDATE pengguna SET jumlah_gagal_masuk=jumlah_gagal_masuk+1,
                terkunci_sampai=CASE WHEN jumlah_gagal_masuk+1>=5 THEN now()+interval '15 minutes' ELSE NULL END
                WHERE id=$1::uuid`, user.ID)
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Akun, sandi, atau akses aplikasi tidak cocok"})
		return
	}
	if api.loadPortalRoles(r.Context(), &user, "") != nil || api.loadLaboratories(r.Context(), &user) != nil {
		writeJSON(w, 403, map[string]string{"error": "Akses atau keanggotaan laboratorium belum tersedia"})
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
	_, err = tx.Exec(r.Context(), `INSERT INTO sesi_pengguna (pengguna_id,aplikasi_id,hash_token,kedaluwarsa_pada)
        VALUES ($1::uuid,$2::uuid,$3,$4)`, user.ID, applicationID, hex.EncodeToString(digest[:]), expires)
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE pengguna SET jumlah_gagal_masuk=0,terkunci_sampai=NULL,terakhir_masuk_pada=now() WHERE id=$1::uuid`, user.ID)
	}
	if err != nil || tx.Commit(r.Context()) != nil {
		writeJSON(w, 500, map[string]string{"error": "Gagal membuat sesi"})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: api.cookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: expires})
	http.SetCookie(w, &http.Cookie{Name: portalContextCookie, Value: user.Role, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: expires})
	user.Profile = portalProfile(user.Role)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, user)
}

func (api *spartaAPI) currentUser(ctx context.Context, r *http.Request) (signedInUser, error) {
	if user, ok := ctx.Value(portalUserKey{}).(signedInUser); ok {
		return user, nil
	}
	var user signedInUser
	cookie, err := r.Cookie(api.cookieName)
	if err != nil || len(cookie.Value) != 43 {
		return user, errors.New("missing session")
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	err = api.db.QueryRow(ctx, `
        SELECT u.id::text,u.nama_pengguna,u.nama_tampilan,COALESCE(u.jabatan,''),
          LEAST(s.kedaluwarsa_pada,COALESCE(g.berlaku_sampai,s.kedaluwarsa_pada)),p.kode
        FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id
        JOIN aplikasi a ON a.id=s.aplikasi_id
        JOIN hak_akses g ON g.aplikasi_id=a.id AND g.pengguna_id=u.id
        JOIN peran p ON p.id=g.peran_id
        WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now()
          AND a.kode=$2 AND a.aktif=true AND u.status_akun='ACTIVE'
          AND g.aktif=true AND g.berlaku_mulai<=now()
          AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
        ORDER BY CASE p.kode WHEN 'admin_data_technical' THEN -2 WHEN 'admin_data_manager' THEN -1 WHEN 'snsu_deputy' THEN 0 WHEN 'snsu_mrb_director' THEN 1
          WHEN 'snsu_tk_director' THEN 1 WHEN 'snsu_tk_viewer' THEN 2 WHEN 'director_viewer' THEN 3 WHEN 'service_followup_mrb' THEN 4 ELSE 9 END,p.kode LIMIT 1`,
		hex.EncodeToString(digest[:]), api.application).
		Scan(&user.ID, &user.Username, &user.DisplayName, &user.JobTitle, &user.SessionExpiresAt, &user.Role)
	if err == nil {
		requested := ""
		if selection, cookieError := r.Cookie(portalContextCookie); cookieError == nil {
			requested = selection.Value
		}
		err = api.loadPortalRoles(ctx, &user, requested)
		if err == nil {
			err = api.loadLaboratories(ctx, &user)
		}
	}
	return user, err
}

func (api *spartaAPI) me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	writeJSON(w, 200, struct {
		signedInUser
		SessionExpiresAt time.Time `json:"sessionExpiresAt"`
	}{user, user.SessionExpiresAt})
}

func (api *spartaAPI) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(api.cookieName); err == nil {
		digest := sha256.Sum256([]byte(cookie.Value))
		if _, err := api.db.Exec(r.Context(), `UPDATE sesi_pengguna SET dicabut_pada=now() WHERE hash_token=$1`, hex.EncodeToString(digest[:])); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Gagal keluar. Coba lagi."})
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: api.cookieName, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	http.SetCookie(w, &http.Cookie{Name: portalContextCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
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
        SELECT EXTRACT(MONTH FROM tanggal_pengesahan)::int, count(*)::int
        FROM fakta_sertifikat f
        WHERE tanggal_pengesahan>=DATE '2026-01-01' AND tanggal_pengesahan<=$1::date
          AND ($2='' OR bidang_pengukuran=$2) AND `+certificateScopeSQL("f", 3)+`
		GROUP BY 1 ORDER BY 1`, through, division, directorateScope(r.Context()))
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
		byDivision, err := api.db.Query(r.Context(), `SELECT COALESCE(bidang_pengukuran,''),count(*)::int FROM fakta_sertifikat f
            WHERE tanggal_pengesahan>=DATE '2026-01-01' AND tanggal_pengesahan<=$1::date
              AND `+certificateScopeSQL("f", 2)+` GROUP BY 1 ORDER BY 1`, through, directorateScope(r.Context()))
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
	_ = api.db.QueryRow(r.Context(), `SELECT max(tanggal_data_sumber) FROM batch_impor WHERE sistem_sumber='SPARTA' AND status='APPLIED'`).Scan(&sourceAsOf)
	writeJSON(w, 200, map[string]any{"year": 2026, "through": through, "division": division, "total": total, "monthly": monthly, "byDivision": divisions, "sourceAsOf": sourceAsOf})
}
