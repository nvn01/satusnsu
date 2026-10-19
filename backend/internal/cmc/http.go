package cmc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	db          *pgxpool.Pool
	application string
	cookie      string
}
type access struct {
	userID string
	origin string
	labs   []Lab
}
type apiError struct {
	status     int
	message    string
	existingID string
}

func (err apiError) Error() string          { return err.message }
func fail(status int, message string) error { return apiError{status: status, message: message} }
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func respondError(w http.ResponseWriter, err error) {
	var problem apiError
	if !errors.As(err, &problem) {
		problem = apiError{status: 503, message: "Data CMC belum dapat diproses. Coba lagi."}
	}
	body := map[string]string{"error": problem.message}
	if problem.existingID != "" {
		body["existingId"] = problem.existingID
	}
	respond(w, problem.status, body)
}

// Register uses the application's existing cookie, active grants and memberships.
// It does not create or broaden grants, and never trusts a lab from the client.
func Register(mux *http.ServeMux, db *pgxpool.Pool, application string) {
	api := &API{db: db, application: application, cookie: "satusnsu_main_session"}
	if application == "lab-massa" {
		api.cookie = "satusnsu_massa_session"
	} else if application != "main-portal" {
		panic("unsupported CMC application")
	}
	mux.HandleFunc("GET /api/cmc", api.list)
	mux.HandleFunc("GET /api/cmc/export", api.export)
	mux.HandleFunc("GET /api/cmc/{id}", api.detail)
	mux.HandleFunc("POST /api/cmc", api.create)
	mux.HandleFunc("POST /api/cmc/{id}/events", api.append)
}

type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (api *API) authorize(ctx context.Context, r *http.Request, db querier) (access, error) {
	authority := access{labs: []Lab{}}
	cookie, err := r.Cookie(api.cookie)
	if err != nil || len(cookie.Value) != 43 {
		return authority, fail(401, "Silakan masuk")
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	err = db.QueryRow(ctx, `SELECT u.id::text,COALESCE(a.url_dasar,'') FROM sesi_pengguna s
  JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id
  WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now()
  AND u.status_akun='ACTIVE' AND a.aktif AND a.kode=$2
  AND EXISTS(SELECT 1 FROM hak_akses g WHERE g.pengguna_id=u.id AND g.aplikasi_id=a.id
    AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()))`, hex.EncodeToString(digest[:]), api.application).Scan(&authority.userID, &authority.origin)
	if errors.Is(err, pgx.ErrNoRows) {
		return authority, fail(401, "Silakan masuk")
	}
	if err != nil {
		return authority, err
	}
	rows, err := db.Query(ctx, `SELECT l.id::text,l.kode,l.nama,l.kode_direktorat::text,
  bool_or(p.kode IN ('lab_staff','lab_head') AND m.pengguna_id IS NOT NULL) AS can_edit
  FROM laboratorium l JOIN aplikasi a ON a.kode=$2 AND a.aktif
  JOIN hak_akses g ON g.aplikasi_id=a.id AND g.pengguna_id=$1::uuid
    AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
  JOIN peran p ON p.id=g.peran_id
  LEFT JOIN keanggotaan_laboratorium m ON m.laboratorium_id=l.id AND m.pengguna_id=g.pengguna_id
    AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date) AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date)
  WHERE l.aktif AND (
    (a.kode='main-portal' AND (
      p.kode='snsu_deputy' OR p.kode IN ('snsu_mrb_director','director_viewer') AND l.kode_direktorat='SNSU_MRB'
      OR p.kode IN ('snsu_tk_director','snsu_tk_viewer') AND l.kode_direktorat='SNSU_TK'
      OR p.kode IN ('lab_staff','lab_head') AND m.pengguna_id IS NOT NULL))
    OR a.kode<>'main-portal' AND a.laboratorium_id=l.id AND m.pengguna_id IS NOT NULL)
  GROUP BY l.id,l.kode,l.nama,l.kode_direktorat ORDER BY l.nama`, authority.userID, api.application)
	if err != nil {
		return authority, err
	}
	defer rows.Close()
	for rows.Next() {
		var lab Lab
		if err = rows.Scan(&lab.ID, &lab.Code, &lab.Name, &lab.Directorate, &lab.CanEdit); err != nil {
			return authority, err
		}
		lab.Field = labField(lab.Code)
		authority.labs = append(authority.labs, lab)
	}
	if err = rows.Err(); err != nil {
		return authority, err
	}
	if len(authority.labs) == 0 {
		return authority, fail(403, "Akun belum memiliki akses CMC untuk laboratorium")
	}
	return authority, nil
}
func labField(code string) string {
	return map[string]string{"SNSU-MASSA": "massa", "SNSU-PANJANG": "panjang", "SNSU-AKUSTIK-VIBRASI": "akustik", "SNSU-RADIASI-PENGION": "radiasipengion", "SNSU-BIOLOGI": "biologi", "SNSU-SUHU": "suhu", "SNSU-KELISTRIKAN": "kelistrikan", "SNSU-FOTOMETRI-RADIOMETRI": "pr", "SNSU-WAKTU-FREKUENSI": "waktu&frekuensi", "SNSU-KIMIA": "metkim"}[code]
}
func (authority access) editable(id string) bool {
	for _, lab := range authority.labs {
		if lab.ID == id {
			return lab.CanEdit
		}
	}
	return false
}
func (authority access) writing(r *http.Request) error {
	// A custom header plus strict JSON prevents simple cross-site form requests.
	// The trusted application URL, not a forwarded Host supplied by a caller, is used.
	if r.Header.Get("X-SatuSNSU-Request") != "cmc" || strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" || authority.origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(authority.origin, "/") {
		return fail(403, "Asal permintaan CMC tidak sesuai aplikasi")
	}
	for _, lab := range authority.labs {
		if lab.CanEdit {
			return nil
		}
	}
	return fail(403, "Akun ini hanya dapat membaca CMC")
}
