package sistu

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
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct{ db *pgxpool.Pool }
type access struct {
	userID, origin string
	labs           []Lab
}
type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}
type problem struct {
	status     int
	message    string
	existingID string
}

func (e problem) Error() string             { return e.message }
func fail(status int, message string) error { return problem{status: status, message: message} }
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func respondError(w http.ResponseWriter, err error) {
	var p problem
	if !errors.As(err, &p) {
		var db *pgconn.PgError
		if errors.As(err, &db) && db.Code == "23505" {
			p = problem{status: 409, message: "Identitas atau rekaman ini sudah tersimpan. Muat ulang sebelum melanjutkan."}
		} else {
			p = problem{status: 503, message: "Data Sistu belum dapat diproses. Coba lagi."}
		}
	}
	body := map[string]string{"error": p.message}
	if p.existingID != "" {
		body["existingId"] = p.existingID
	}
	respond(w, p.status, body)
}
func Register(mux *http.ServeMux, db *pgxpool.Pool, application string) {
	if application != "main-portal" {
		panic("Sistu requires main portal")
	}
	api := &API{db: db}
	api.registerDocumentSourceRoutes(mux)
	api.RegisterMaintenanceRoutes(mux)
	mux.HandleFunc("GET /api/sistu", api.overview)
	mux.HandleFunc("GET /api/sistu/workspaces", api.workspaces)
	mux.HandleFunc("GET /api/sistu/summary", api.summary)
	mux.HandleFunc("GET /api/sistu/subscopes", api.subscopeSummary)
	mux.HandleFunc("GET /api/sistu/subscopes/export", api.subscopeExport)
	mux.HandleFunc("GET /api/sistu/subscopes/mappings", api.subscopeMappings)
	mux.HandleFunc("PUT /api/sistu/subscopes/mappings/{id}", api.saveSubscopeMapping)
	mux.HandleFunc("GET /api/sistu/workbench", api.workbench)
	mux.HandleFunc("GET /api/sistu/report", api.exportReport)
	mux.HandleFunc("GET /api/sistu/works", api.works)
	mux.HandleFunc("GET /api/sistu/works/options", api.workOptions)
	mux.HandleFunc("GET /api/sistu/works/export", api.exportWorks)
	mux.HandleFunc("GET /api/sistu/works/{id}", api.workDetail)
	mux.HandleFunc("POST /api/sistu/works", api.saveWork)
	mux.HandleFunc("PUT /api/sistu/works/{id}", api.saveWork)
	mux.HandleFunc("GET /api/sistu/capabilities", api.capabilities)
	mux.HandleFunc("GET /api/sistu/capabilities/export", api.exportCapabilities)
	mux.HandleFunc("GET /api/sistu/capabilities/{id}", api.capabilityDetail)
	mux.HandleFunc("POST /api/sistu/capabilities", api.saveCapability)
	mux.HandleFunc("PUT /api/sistu/capabilities/{id}", api.saveCapability)
	mux.HandleFunc("GET /api/sistu/evidence/options", api.evidenceOptions)
	mux.HandleFunc("POST /api/sistu/capabilities/{id}/evidence", api.addCapabilityEvidence)
	mux.HandleFunc("POST /api/sistu/capabilities/{id}/evidence/{evidence}/cancel", api.cancelCapabilityEvidence)
	mux.HandleFunc("GET /api/sistu/cmc/{id}/evidence", api.cmcEvidence)
	mux.HandleFunc("POST /api/sistu/cmc/{id}/evidence", api.addCmcEvidence)
	mux.HandleFunc("GET /api/sistu/personnel", api.personnel)
	mux.HandleFunc("GET /api/sistu/personnel/export", api.exportPersonnel)
	mux.HandleFunc("GET /api/sistu/personnel/{id}", api.personnelDetail)
	mux.HandleFunc("POST /api/sistu/personnel", api.savePersonnel)
	mux.HandleFunc("PUT /api/sistu/personnel/{id}", api.savePersonnel)
	mux.HandleFunc("POST /api/sistu/personnel/{id}/competence", api.addCompetence)
	mux.HandleFunc("GET /api/sistu/environment", api.environment)
	mux.HandleFunc("GET /api/sistu/environment/{id}", api.environmentDetail)
	mux.HandleFunc("GET /api/sistu/environment/{id}/export", api.exportEnvironment)
	mux.HandleFunc("POST /api/sistu/environment/preview", api.previewEnvironment)
	mux.HandleFunc("POST /api/sistu/environment", api.createEnvironment)
	mux.HandleFunc("PUT /api/sistu/environment/{id}", api.updateEnvironment)
	mux.HandleFunc("GET /api/sistu/assets", api.listAssets)
	mux.HandleFunc("GET /api/sistu/assets/export", api.exportAssets)
	mux.HandleFunc("GET /api/sistu/assets/{id}", api.assetDetail)
	mux.HandleFunc("POST /api/sistu/assets", api.createAsset)
	mux.HandleFunc("PUT /api/sistu/assets/{id}", api.updateAsset)
	mux.HandleFunc("POST /api/sistu/assets/{id}/calibrations", api.addCalibration)
	mux.HandleFunc("POST /api/sistu/assets/{id}/documents", api.linkDocument)
	mux.HandleFunc("GET /api/sistu/documents", api.listDocuments)
	mux.HandleFunc("GET /api/sistu/documents/export", api.exportDocuments)
	mux.HandleFunc("GET /api/sistu/documents/{id}", api.documentDetail)
	mux.HandleFunc("POST /api/sistu/documents", api.createDocument)
	mux.HandleFunc("PUT /api/sistu/documents/{id}", api.updateDocument)
	mux.HandleFunc("POST /api/sistu/documents/{id}/versions", api.addVersion)
	mux.HandleFunc("GET /api/sistu/documents/{id}/versions/{version}/file", api.sourceOperation(api.download))
}
func (api *API) authorize(ctx context.Context, r *http.Request, db querier) (access, error) {
	a := access{labs: []Lab{}}
	cookie, err := r.Cookie("satusnsu_main_session")
	if err != nil || len(cookie.Value) != 43 {
		return a, fail(401, "Silakan masuk")
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	err = db.QueryRow(ctx, `SELECT u.id::text,COALESCE(a.url_dasar,'') FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND EXISTS(SELECT 1 FROM hak_akses g WHERE g.pengguna_id=u.id AND g.aplikasi_id=a.id AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()))`, hex.EncodeToString(digest[:])).Scan(&a.userID, &a.origin)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, fail(401, "Silakan masuk")
	}
	if err != nil {
		return a, err
	}
	rows, err := db.Query(ctx, `SELECT l.id::text,l.kode,l.nama,l.kode_direktorat::text,bool_or(p.kode IN ('lab_staff','lab_head','lab_executor','lab_supervisor') AND m.pengguna_id IS NOT NULL) FROM laboratorium l JOIN aplikasi a ON a.kode='main-portal' AND a.aktif JOIN hak_akses g ON g.aplikasi_id=a.id AND g.pengguna_id=$1::uuid AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) JOIN peran p ON p.id=g.peran_id LEFT JOIN keanggotaan_laboratorium m ON m.laboratorium_id=l.id AND m.pengguna_id=g.pengguna_id AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date) AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) WHERE l.aktif AND (p.kode='snsu_deputy' OR p.kode IN ('snsu_mrb_director','director_viewer') AND l.kode_direktorat='SNSU_MRB' OR p.kode IN ('snsu_tk_director','snsu_tk_viewer') AND l.kode_direktorat='SNSU_TK' OR p.kode IN ('lab_staff','lab_head','lab_executor','lab_supervisor') AND m.pengguna_id IS NOT NULL) GROUP BY l.id ORDER BY l.nama`, a.userID)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var lab Lab
		if err = rows.Scan(&lab.ID, &lab.Code, &lab.Name, &lab.Directorate, &lab.CanEdit); err != nil {
			return a, err
		}
		a.labs = append(a.labs, lab)
	}
	if err = rows.Err(); err != nil {
		return a, err
	}
	if len(a.labs) == 0 {
		return a, fail(403, "Akun belum memiliki akses ruang kerja laboratorium")
	}
	return a, nil
}
func (a access) ids() []string {
	ids := make([]string, 0, len(a.labs))
	for _, l := range a.labs {
		ids = append(ids, l.ID)
	}
	return ids
}
func (a access) lab(id string) (Lab, bool) {
	for _, l := range a.labs {
		if l.ID == id || l.Code == id {
			return l, true
		}
	}
	return Lab{}, false
}
func (a access) filter(r *http.Request) ([]string, error) {
	value := r.URL.Query().Get("lab")
	if value == "" {
		return a.ids(), nil
	}
	l, ok := a.lab(value)
	if !ok {
		return nil, fail(403, "Laboratorium di luar akses akun")
	}
	return []string{l.ID}, nil
}
func (a access) writing(r *http.Request, labID string) error {
	lab, ok := a.lab(labID)
	if !ok || !lab.CanEdit {
		return fail(403, "PIC hanya dapat mengelola data laboratoriumnya")
	}
	if a.origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(a.origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "sistu" || (strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" && !sourceMultipartUpload(r)) {
		return fail(403, "Asal permintaan tidak sesuai aplikasi")
	}
	return nil
}
func (api *API) writeTransaction(r *http.Request, labID string) (pgx.Tx, access, error) {
	tx, err := api.db.Begin(r.Context())
	if err != nil {
		return nil, access{}, err
	}
	a, err := api.authorize(r.Context(), r, tx)
	if err == nil {
		err = a.writing(r, labID)
	}
	if err == nil {
		cookie, _ := r.Cookie("satusnsu_main_session")
		digest := sha256.Sum256([]byte(cookie.Value))
		var actor string
		err = tx.QueryRow(r.Context(), `SELECT u.id::text FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.pengguna_id=u.id AND g.aplikasi_id=a.id JOIN peran p ON p.id=g.peran_id JOIN keanggotaan_laboratorium m ON m.pengguna_id=u.id JOIN laboratorium l ON l.id=m.laboratorium_id WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode IN ('lab_staff','lab_head','lab_executor','lab_supervisor') AND l.id=$2::uuid AND l.aktif AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date) AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) FOR SHARE OF s,u,a,g,m,l`, hex.EncodeToString(digest[:]), labID).Scan(&actor)
		if errors.Is(err, pgx.ErrNoRows) {
			err = fail(403, "Akses lab telah berubah. Muat ulang halaman.")
		}
	}
	if err != nil {
		_ = tx.Rollback(r.Context())
		return nil, a, err
	}
	return tx, a, nil
}
func decode(w http.ResponseWriter, r *http.Request, input any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 12*1024*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(input) != nil || d.Decode(new(any)) != io.EOF {
		return fail(400, "Isian tidak valid atau melebihi ukuran berkas")
	}
	return nil
}
func replay(r *http.Request, tx pgx.Tx, a access, common Common, hash string) (*Mutation, error) {
	_, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,7))`, common.RequestID)
	if err != nil {
		return nil, err
	}
	var m Mutation
	var actor, savedHash, lab string
	err = tx.QueryRow(r.Context(), `SELECT COALESCE(alat_id,dokumen_id,personel_id,seri_lingkungan_id,kapabilitas_id,pekerjaan_id)::text,revisi,COALESCE(aktor_id::text,''),hash_permintaan,laboratorium_id::text FROM riwayat_sistu WHERE id_permintaan=$1::uuid`, common.RequestID).Scan(&m.ID, &m.Revision, &actor, &savedHash, &lab)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if actor != a.userID || savedHash != hash || lab != common.LaboratoryID {
		return nil, fail(409, "Kunci permintaan telah digunakan untuk perubahan lain")
	}
	m.Replayed = true
	return &m, nil
}
func appendEvent(r *http.Request, tx pgx.Tx, a access, common Common, id, kind string, document bool, hash string, snapshot any) error {
	var assetID, documentID any = id, nil
	if document {
		assetID, documentID = nil, id
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sistu(laboratorium_id,alat_id,dokumen_id,revisi,jenis,aktor_id,id_permintaan,hash_permintaan,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6::uuid,$7::uuid,$8,$9::jsonb)`, common.LaboratoryID, assetID, documentID, common.Revision+1, kind, a.userID, common.RequestID, hash, raw)
	return err
}
func pageNumber(r *http.Request) int {
	page, _ := strconv.Atoi(r.URL.Query().Get("p"))
	if page < 1 {
		return 1
	}
	if page > 100000 {
		return 100000
	}
	return page
}
func idValue(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		return "", fail(400, "Identitas rekaman tidak valid")
	}
	return id, nil
}
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }
