package akip

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct{ db *pgxpool.Pool }
type Access struct {
	CanRead       bool     `json:"canRead"`
	CanEdit       bool     `json:"canEdit"`
	CanReview     bool     `json:"canReview"`
	CanPublish    bool     `json:"canPublish"`
	AggregateOnly bool     `json:"aggregateOnly"`
	Scopes        []string `json:"scopes"`
}
type actor struct {
	Access
	ID, Origin string
}
type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}
type problem struct {
	status  int
	message string
}

func (p problem) Error() string             { return p.message }
func fail(status int, message string) error { return problem{status, message} }
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func respondError(w http.ResponseWriter, e error) {
	var p problem
	if !errors.As(e, &p) {
		var db *pgconn.PgError
		if errors.As(e, &db) && (db.Code == "23505" || db.Code == "40001" || db.Code == "40P01") {
			p = problem{409, "Data telah berubah atau identitas sudah dipakai. Muat ulang sebelum melanjutkan."}
		} else {
			p = problem{503, "Data AKIP belum dapat diproses. Coba lagi."}
		}
	}
	respond(w, p.status, map[string]string{"error": p.message})
}
func accessForRoles(roles []string) Access {
	a := Access{Scopes: []string{}}
	allowed := map[string]bool{}
	for _, role := range roles {
		switch role {
		case "akip_operator":
			a.CanEdit = true
		case "akip_reviewer":
			a.CanEdit = true
			a.CanReview = true
			a.CanPublish = true
		case "snsu_deputy":
			allowed["MRB"] = true
			allowed["TK"] = true
			allowed["SNSU"] = true
		case "snsu_mrb_director", "director_viewer":
			allowed["MRB"] = true
		case "snsu_tk_director", "snsu_tk_viewer":
			allowed["TK"] = true
		}
	}
	if a.CanEdit {
		allowed["MRB"] = true
		allowed["TK"] = true
		allowed["SNSU"] = true
	}
	for _, s := range []string{"MRB", "TK", "SNSU"} {
		if allowed[s] {
			a.Scopes = append(a.Scopes, s)
		}
	}
	a.CanRead = len(a.Scopes) > 0
	a.AggregateOnly = !a.CanEdit && !a.CanReview
	return a
}
func (a actor) allows(scope string) bool {
	for _, s := range a.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}
func (api *API) authorize(ctx context.Context, r *http.Request, q queryer, lock bool) (actor, error) {
	a := actor{}
	cookie, e := r.Cookie("satusnsu_main_session")
	if e != nil || len(cookie.Value) != 43 {
		return a, fail(401, "Silakan masuk")
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	sql := `SELECT u.id::text,COALESCE(a.url_dasar,''),p.kode FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.pengguna_id=u.id AND g.aplikasi_id=a.id JOIN peran p ON p.id=g.peran_id WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND(g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())`
	if lock {
		sql += ` FOR SHARE OF s,u,a,g`
	}
	rows, e := q.Query(ctx, sql, hex.EncodeToString(hash[:]))
	if e != nil {
		return a, e
	}
	defer rows.Close()
	roles := []string{}
	for rows.Next() {
		var role string
		if e = rows.Scan(&a.ID, &a.Origin, &role); e != nil {
			return a, e
		}
		roles = append(roles, role)
	}
	if e = rows.Err(); e != nil {
		return a, e
	}
	if a.ID == "" {
		return a, fail(401, "Sesi tidak aktif")
	}
	a.Access = accessForRoles(roles)
	if !a.CanRead {
		return a, fail(403, "Akun belum memiliki akses AKIP")
	}
	return a, nil
}
func (a actor) writing(r *http.Request, review bool, multipart bool) error {
	if review && !a.CanReview || !review && !a.CanEdit {
		return fail(403, "Peran AKIP yang diperlukan belum diberikan")
	}
	typ := strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0])
	expected := "application/json"
	if multipart {
		expected = "multipart/form-data"
	}
	if a.Origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(a.Origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "akip" || typ != expected {
		return fail(403, "Asal atau jenis permintaan tidak sesuai aplikasi")
	}
	return nil
}
func (api *API) transaction(r *http.Request, review, multipart bool) (pgx.Tx, actor, error) {
	tx, e := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if e != nil {
		return nil, actor{}, e
	}
	a, e := api.authorize(r.Context(), r, tx, true)
	if e == nil {
		e = a.writing(r, review, multipart)
	}
	if e != nil {
		tx.Rollback(r.Context())
		return nil, a, e
	}
	return tx, a, nil
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 150000)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		return fail(400, "Isian AKIP tidak valid")
	}
	return nil
}
func pagination(r *http.Request) (int, int, error) {
	p := 1
	if x := r.URL.Query().Get("page"); x != "" {
		n, e := strconv.Atoi(x)
		if e != nil || n < 1 || n > 100000 {
			return 0, 0, fail(400, "Halaman tidak valid")
		}
		p = n
	}
	return p, 50, nil
}
func filter(r *http.Request, a actor) (int, string, []string, error) {
	year := 2026
	if x := r.URL.Query().Get("year"); x != "" {
		n, e := strconv.Atoi(x)
		if e != nil {
			return 0, "", nil, fail(400, "Tahun tidak valid")
		}
		year = n
	}
	period := r.URL.Query().Get("period")
	if !validPeriod(year, period) {
		return 0, "", nil, fail(400, "Periode tidak valid")
	}
	scopes := a.Scopes
	if s := r.URL.Query().Get("scope"); s != "" {
		if !a.allows(s) {
			return 0, "", nil, fail(403, "Cakupan di luar akses akun")
		}
		scopes = []string{s}
	}
	return year, period, scopes, nil
}
func Register(mux *http.ServeMux, db *pgxpool.Pool, application string) {
	if application != "main-portal" {
		panic("AKIP requires main portal")
	}
	api := &API{db: db}
	mux.HandleFunc("GET /api/akip/access", api.access)
	mux.HandleFunc("GET /api/akip/summary", api.summary)
	mux.HandleFunc("GET /api/akip/workbench", api.workbench)
	mux.HandleFunc("GET /api/akip/records", api.records)
	mux.HandleFunc("GET /api/akip/records/{id}", api.detail)
	mux.HandleFunc("POST /api/akip/records", api.save)
	mux.HandleFunc("POST /api/akip/records/{id}/versions", api.save)
	mux.HandleFunc("POST /api/akip/versions/{id}/review", api.review)
	mux.HandleFunc("POST /api/akip/versions/{id}/submit", api.submit)
	mux.HandleFunc("POST /api/akip/versions/{id}/publish", api.publish)
	mux.HandleFunc("GET /api/akip/imports", api.imports)
	mux.HandleFunc("POST /api/akip/imports", api.upload)
	mux.HandleFunc("GET /api/akip/imports/{id}", api.preview)
	mux.HandleFunc("GET /api/akip/imports/{id}/file", api.sourceFile)
	mux.HandleFunc("POST /api/akip/imports/{id}/apply", api.apply)
	mux.HandleFunc("GET /api/akip/export", api.export)
	mux.HandleFunc("GET /api/akip/attachments", api.attachments)
	mux.HandleFunc("POST /api/akip/attachments", api.uploadAttachment)
	mux.HandleFunc("GET /api/akip/attachments/{id}/file", api.attachmentFile)
}
