package manualup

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
type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}
type actor struct {
	ID, Origin   string
	Laboratories []Laboratory
}
type problem struct {
	status  int
	message string
}

func (p problem) Error() string             { return p.message }
func fail(status int, message string) error { return problem{status, message} }
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func respondError(w http.ResponseWriter, e error) {
	var p problem
	if !errors.As(e, &p) {
		var d *pgconn.PgError
		if errors.As(e, &d) && (d.Code == "23505" || d.Code == "40001" || d.Code == "40P01") {
			p = problem{409, "Data atau identitas sumber telah berubah. Muat ulang sebelum melanjutkan."}
		} else {
			p = problem{503, "Register UP manual belum dapat diproses. Coba lagi."}
		}
	}
	respond(w, p.status, map[string]string{"error": p.message})
}
func Register(mux *http.ServeMux, db *pgxpool.Pool, application string) {
	if application != "main-portal" {
		panic("Manual UP requires main portal")
	}
	api := &API{db: db}
	mux.HandleFunc("GET /api/manual-up/access", api.access)
	mux.HandleFunc("GET /api/manual-up/records", api.records)
	mux.HandleFunc("GET /api/manual-up/records/{id}", api.detail)
	mux.HandleFunc("POST /api/manual-up/records", api.save)
	mux.HandleFunc("POST /api/manual-up/records/{id}/versions", api.save)
	mux.HandleFunc("POST /api/manual-up/versions/{id}/review", api.review)
	mux.HandleFunc("GET /api/manual-up/summary", api.summary)
	mux.HandleFunc("GET /api/manual-up/export", api.export)
}
func (a actor) lab(id string) (Laboratory, bool) {
	for _, l := range a.Laboratories {
		if l.ID == id {
			return l, true
		}
	}
	return Laboratory{}, false
}
func (a actor) ids() (all, drafts []string) {
	all = []string{}
	drafts = []string{}
	for _, l := range a.Laboratories {
		all = append(all, l.ID)
		if l.CanEdit || l.CanReview {
			drafts = append(drafts, l.ID)
		}
	}
	return
}
func (api *API) authorize(ctx context.Context, r *http.Request, q queryer, lock bool) (actor, error) {
	a := actor{Laboratories: []Laboratory{}}
	cookie, e := r.Cookie("satusnsu_main_session")
	if e != nil || len(cookie.Value) != 43 {
		return a, fail(401, "Silakan masuk")
	}
	sum := sha256.Sum256([]byte(cookie.Value))
	sql := `SELECT u.id::text,COALESCE(a.url_dasar,''),p.kode FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.pengguna_id=u.id AND g.aplikasi_id=a.id JOIN peran p ON p.id=g.peran_id WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND(g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())`
	if lock {
		sql += ` FOR SHARE OF s,u,a,g`
	}
	rows, e := q.Query(ctx, sql, hex.EncodeToString(sum[:]))
	if e != nil {
		return a, e
	}
	edit, review, labEdit, labReview := false, false, false, false
	dirs := []string{}
	for rows.Next() {
		var role string
		if e = rows.Scan(&a.ID, &a.Origin, &role); e != nil {
			rows.Close()
			return a, e
		}
		switch role {
		case "akip_operator":
			edit = true
		case "akip_reviewer":
			edit = true
			review = true
		case "snsu_deputy":
			dirs = append(dirs, "SNSU_MRB", "SNSU_TK")
		case "snsu_mrb_director", "director_viewer":
			dirs = append(dirs, "SNSU_MRB")
		case "snsu_tk_director", "snsu_tk_viewer":
			dirs = append(dirs, "SNSU_TK")
		case "lab_staff", "lab_executor":
			labEdit = true
		case "lab_supervisor", "lab_head":
			labEdit = true
			labReview = true
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return a, e
	}
	if a.ID == "" {
		return a, fail(401, "Sesi tidak aktif")
	}
	if edit {
		dirs = []string{"SNSU_MRB", "SNSU_TK"}
	}
	sql = `SELECT l.id::text,l.kode,l.nama,l.kode_direktorat::text,($2 OR $3 AND m.pengguna_id IS NOT NULL),($4 OR $5 AND m.pengguna_id IS NOT NULL) FROM laboratorium l LEFT JOIN keanggotaan_laboratorium m ON m.laboratorium_id=l.id AND m.pengguna_id=$1::uuid AND(m.mulai_pada IS NULL OR m.mulai_pada<=current_date)AND(m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) WHERE l.aktif AND l.kode IN('SNSU-KIMIA','SNSU-BIOLOGI') AND(l.kode_direktorat::text=ANY($6::text[]) OR $3 AND m.pengguna_id IS NOT NULL) ORDER BY l.nama`
	rows, e = q.Query(ctx, sql, a.ID, edit, labEdit, review, labReview, dirs)
	if e != nil {
		return a, e
	}
	defer rows.Close()
	for rows.Next() {
		var l Laboratory
		if e = rows.Scan(&l.ID, &l.Code, &l.Name, &l.Directorate, &l.CanEdit, &l.CanReview); e != nil {
			return a, e
		}
		a.Laboratories = append(a.Laboratories, l)
	}
	if e = rows.Err(); e != nil {
		return a, e
	}
	if len(a.Laboratories) == 0 {
		return a, fail(403, "Akun belum memiliki akses UP Kimia atau Biologi")
	}
	return a, nil
}
func (a actor) writing(r *http.Request, laboratory string, review bool) error {
	l, ok := a.lab(laboratory)
	if !ok || review && !l.CanReview || !review && !l.CanEdit {
		return fail(403, "Peran atau laboratorium di luar akses akun")
	}
	if a.Origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(a.Origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "manual-up" || strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		return fail(403, "Asal atau jenis permintaan tidak sesuai aplikasi")
	}
	return nil
}
func decode(w http.ResponseWriter, r *http.Request, value any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 40000)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(value) != nil || d.Decode(new(any)) != io.EOF {
		return fail(400, "Isian UP manual tidak valid")
	}
	return nil
}
func filter(r *http.Request, a actor) (ids, drafts []string, year, page int, state, search string, err error) {
	ids, drafts = a.ids()
	page = 1
	if lab := r.URL.Query().Get("lab"); lab != "" {
		if _, ok := a.lab(lab); !ok {
			err = fail(403, "Laboratorium di luar akses akun")
			return
		}
		ids = []string{lab}
	}
	if y := r.URL.Query().Get("year"); y != "" && y != "0" {
		year, err = strconv.Atoi(y)
		if err != nil || year < 2000 || year > 2100 {
			err = fail(400, "Tahun pencatatan tidak valid")
			return
		}
	}
	if p := r.URL.Query().Get("page"); p != "" {
		page, err = strconv.Atoi(p)
		if err != nil || page < 1 || page > 100000 {
			err = fail(400, "Halaman tidak valid")
			return
		}
	}
	state = r.URL.Query().Get("state")
	if state != "" && state != "DRAFT" && state != "VERIFIED" && state != "REJECTED" {
		err = fail(400, "Status tinjauan tidak valid")
		return
	}
	search = strings.TrimSpace(r.URL.Query().Get("search"))
	if len(search) > 160 {
		err = fail(400, "Pencarian terlalu panjang")
	}
	return
}
func (api *API) access(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	all, _ := a.ids()
	rows, e := api.db.Query(r.Context(), `SELECT DISTINCT (v.data->>'sourceYear')::int FROM manual_up_rekaman r JOIN manual_up_versi v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.laboratorium_id=ANY($1::uuid[]) ORDER BY 1 DESC`, all)
	if e != nil {
		respondError(w, e)
		return
	}
	defer rows.Close()
	years := []int{}
	for rows.Next() {
		var y int
		if e = rows.Scan(&y); e != nil {
			respondError(w, e)
			return
		}
		years = append(years, y)
	}
	if e = rows.Err(); e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"laboratories": a.Laboratories, "years": years, "notices": notices})
}

var notices = []string{"Satu rekaman adalah satu transaksi/order individual UP Kimia atau Biologi, bukan jumlah rekap bulanan.", "Tanggal pendaftaran dan tanggal pengesahan mengikuti sumber masing-masing. Tanggal kosong tidak diisi dengan tanggal input.", "Rekap manual yang telah ditinjau ditampilkan terpisah; bukan publikasi resmi sertifikat atau realisasi PNBP. Nomor yang ditemukan di SPARTA menunggu rekonsiliasi, bukan otomatis dianggap transaksi sama."}
