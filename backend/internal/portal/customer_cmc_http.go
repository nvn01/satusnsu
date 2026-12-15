package portal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/cmc"
	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
)

type customerCMCLab struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Directorate string `json:"directorate"`
	CanReview   bool   `json:"canReview"`
}
type customerCMCSource struct {
	ID           string `json:"id"`
	LaboratoryID string `json:"laboratoryId"`
	LabCode      string `json:"labCode"`
	LabName      string `json:"labName"`
	Customer     string `json:"customer"`
	Order        string `json:"order"`
	Instrument   string `json:"instrument"`
	Parameter    string `json:"parameter"`
	CatalogName  string `json:"catalogName"`
	Serial       string `json:"serial"`
	Field        string `json:"field"`
	RegisteredAt string `json:"registeredAt"`
	AuthorizedAt string `json:"authorizedAt"`
	Subscope     string `json:"subscope"`
}
type customerCMCItem struct {
	Source           customerCMCSource              `json:"source"`
	SourceHash       string                         `json:"sourceHash"`
	CatalogHash      string                         `json:"catalogHash"`
	Revision         int                            `json:"revision"`
	Category         string                         `json:"category"`
	CMCIdentifier    string                         `json:"cmcIdentifier"`
	Review           *customerCMCReview             `json:"review,omitempty"`
	RecordedAt       string                         `json:"recordedAt"`
	Candidate        customerCMCCandidateAssessment `json:"candidate"`
	SavedServiceHash string                         `json:"-"`
	SavedCMCHash     string                         `json:"-"`
}
type customerCMCPublished struct {
	SourceRowID string           `json:"sourceRowId"`
	Hash        string           `json:"hash"`
	CMC         cmc.PublishedCMC `json:"cmc"`
	quantity    string
}
type customerCMCProblem struct {
	status  int
	message string
}

func (p customerCMCProblem) Error() string             { return p.message }
func customerCMCFail(status int, message string) error { return customerCMCProblem{status, message} }
func customerCMCLabMatches(lab customerCMCLab, requested string) bool {
	requested = strings.TrimSpace(requested)
	if requested == "" || strings.EqualFold(requested, lab.ID) || strings.EqualFold(requested, lab.Code) {
		return true
	}
	alias := strings.ToLower(requested)
	switch alias {
	case "kimia":
		alias = "metkim"
	case "fotometri-radiometri", "fotometri radiometri":
		alias = "pr"
	case "waktu-frekuensi", "waktu frekuensi":
		alias = "waktu&frekuensi"
	case "akustik-vibrasi", "akustik vibrasi":
		alias = "akustik"
	}
	return alias == feedbackFieldForLab(lab.Code)
}
func customerCMCYears(raw string) ([]int, error) {
	if raw == "" {
		raw = "2026"
	}
	years, err := reportingperiod.Parse(raw)
	if err != nil {
		return nil, customerCMCFail(400, "Pilihan tahun tidak valid")
	}
	return years, nil
}

func (api *spartaAPI) registerCustomerCMCRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/analytics/customer-cmc", api.customerCMCCoverage)
	mux.HandleFunc("GET /api/analytics/customer-cmc/records", api.customerCMCRecords)
	mux.HandleFunc("GET /api/analytics/customer-cmc/export", api.customerCMCExport)
	mux.HandleFunc("POST /api/analytics/customer-cmc/reviews", api.customerCMCSave)
}
func (api *spartaAPI) customerCMCAccess(r *http.Request) (signedInUser, []customerCMCLab, error) {
	u, err := api.currentUser(r.Context(), r)
	if err != nil {
		status, message := sessionProblem(err)
		return u, nil, customerCMCFail(status, message)
	}
	rows, err := api.db.Query(r.Context(), `SELECT l.id::text,l.kode,l.nama,l.kode_direktorat::text,bool_or(p.kode IN ('lab_staff','lab_head','lab_supervisor','lab_executor') AND m.pengguna_id IS NOT NULL) FROM laboratorium l JOIN aplikasi a ON a.kode='main-portal' AND a.aktif JOIN hak_akses g ON g.aplikasi_id=a.id AND g.pengguna_id=$1::uuid AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) JOIN peran p ON p.id=g.peran_id LEFT JOIN keanggotaan_laboratorium m ON m.laboratorium_id=l.id AND m.pengguna_id=g.pengguna_id AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date) AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) WHERE l.aktif AND (p.kode='snsu_deputy' OR p.kode IN ('snsu_mrb_director','director_viewer') AND l.kode_direktorat='SNSU_MRB' OR p.kode IN ('snsu_tk_director','snsu_tk_viewer') AND l.kode_direktorat='SNSU_TK' OR p.kode IN ('lab_staff','lab_head','lab_supervisor','lab_executor') AND m.pengguna_id IS NOT NULL) GROUP BY l.id ORDER BY l.nama`, u.ID)
	if err != nil {
		return u, nil, err
	}
	defer rows.Close()
	labs := []customerCMCLab{}
	requestedLab, requestedDir := r.URL.Query().Get("lab"), r.URL.Query().Get("directorate")
	if requestedDir != "" && requestedDir != "mrb" && requestedDir != "tk" {
		return u, nil, customerCMCFail(400, "Cakupan direktorat tidak valid")
	}
	found := requestedLab == ""
	for rows.Next() {
		var lab customerCMCLab
		if err = rows.Scan(&lab.ID, &lab.Code, &lab.Name, &lab.Directorate, &lab.CanReview); err != nil {
			return u, nil, err
		}
		if !customerCMCLabMatches(lab, requestedLab) {
			continue
		}
		if requestedDir != "" && lab.Directorate != "SNSU_"+strings.ToUpper(requestedDir) {
			continue
		}
		found = true
		labs = append(labs, lab)
	}
	if err = rows.Err(); err != nil {
		return u, nil, err
	}
	if !found || len(labs) == 0 {
		return u, nil, customerCMCFail(403, "Laboratorium di luar akses akun")
	}
	return u, labs, nil
}
func customerCMCErr(w http.ResponseWriter, err error) {
	var p customerCMCProblem
	if errors.As(err, &p) {
		writeJSON(w, p.status, map[string]string{"error": p.message})
		return
	}
	writeJSON(w, 503, map[string]string{"error": "Cakupan CMC belum dapat diproses. Muat ulang atau periksa sumber."})
}
func (api *spartaAPI) customerCMCLoad(r *http.Request, labs []customerCMCLab) ([]customerCMCItem, []customerCMCPublished, error) {
	years, err := customerCMCYears(r.URL.Query().Get("year"))
	if err != nil {
		return nil, nil, err
	}
	ids := []string{}
	for _, l := range labs {
		ids = append(ids, l.ID)
	}
	rows, err := api.db.Query(r.Context(), `SELECT jsonb_build_object('id',p.id,'laboratoryId',l.id,'labCode',l.kode,'labName',l.nama,'customer',COALESCE(p.nama_pemilik,''),'order',COALESCE(p.nomor_pesanan,''),'instrument',COALESCE(p.nama_alat,''),'parameter',COALESCE(p.parameter,''),'catalogName',COALESCE(k.nama,''),'serial',COALESCE(p.nomor_seri,''),'field',COALESCE(p.bidang_sumber,''),'registeredAt',COALESCE(p.tanggal_daftar::text,''),'authorizedAt',COALESCE(p.tanggal_pengesahan_sumber::text,''),'subscope',COALESCE(sc.nama,'')),COALESCE(v.urutan,0),COALESCE(v.kategori,''),COALESCE(v.id_cmc_kcdb,''),COALESCE(v.hash_permohonan,''),COALESCE(v.hash_cmc,''),COALESCE(v.dibuat_pada::text,''),v.data FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id JOIN laboratorium l ON l.id=COALESCE(p.laboratorium_id,k.laboratorium_id) LEFT JOIN pemetaan_katalog_sublingkup map ON map.katalog_id=p.katalog_layanan_id AND map.status='MAPPED' LEFT JOIN sub_lingkup_laboratorium sc ON sc.id=map.sub_lingkup_id LEFT JOIN LATERAL(SELECT * FROM tinjauan_cakupan_cmc WHERE permohonan_id=p.id ORDER BY urutan DESC LIMIT 1)v ON true WHERE l.id=ANY($1::uuid[]) AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber AND (cardinality($2::int[])=0 OR extract(year FROM p.tanggal_daftar)::int=ANY($2::int[])) ORDER BY p.tanggal_daftar DESC NULLS LAST,p.id LIMIT 25001`, ids, years)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	items := []customerCMCItem{}
	for rows.Next() {
		var raw, review []byte
		var item customerCMCItem
		if err = rows.Scan(&raw, &item.Revision, &item.Category, &item.CMCIdentifier, &item.SavedServiceHash, &item.SavedCMCHash, &item.RecordedAt, &review); err != nil {
			return nil, nil, err
		}
		if err = json.Unmarshal(raw, &item.Source); err != nil {
			return nil, nil, err
		}
		if len(review) > 0 {
			if err = json.Unmarshal(review, &item.Review); err != nil {
				return nil, nil, err
			}
		}
		item.SourceHash = customerCMCFingerprint(item.Source)
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, nil, err
	}
	if len(items) > 25000 {
		return nil, nil, customerCMCFail(400, "Persempit periode atau laboratorium")
	}
	catalog, err := api.customerCMCCatalog(r.Context(), api.db, labs)
	if err != nil {
		return nil, nil, err
	}
	byID := map[string]customerCMCPublished{}
	byLab := map[string][]customerCMCPublished{}
	catalogHashes := map[string]string{}
	for _, v := range catalog {
		byID[v.CMC.Identifier] = v
		byLab[v.CMC.LaboratoryID] = append(byLab[v.CMC.LaboratoryID], v)
	}
	for _, lab := range labs {
		catalogHashes[lab.ID] = customerCMCCatalogFingerprint(catalog, lab.ID)
	}
	for i := range items {
		item := &items[i]
		entry := byID[item.CMCIdentifier]
		item.CatalogHash = catalogHashes[item.Source.LaboratoryID]
		item.Candidate = customerCMCCandidates(item.Source, byLab[item.Source.LaboratoryID])
		item.Category = customerCMCStatus(item.Category, item.SavedServiceHash, item.SourceHash, item.SavedCMCHash, entry.Hash, entry.CMC.Status == "PUBLISHED")
		if item.Review != nil && item.Review.CatalogHash != item.CatalogHash {
			item.Category = "STALE"
		}
	}
	return items, catalog, nil
}

type customerCMCQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func customerCMCCatalogFingerprint(catalog []customerCMCPublished, lab string) string {
	keys := []string{}
	for _, entry := range catalog {
		if entry.CMC.LaboratoryID == lab {
			keys = append(keys, entry.CMC.Identifier+":"+entry.Hash)
		}
	}
	sort.Strings(keys)
	return customerCMCFingerprint(keys)
}
func (api *spartaAPI) customerCMCCatalog(ctx context.Context, db customerCMCQuerier, labs []customerCMCLab) ([]customerCMCPublished, error) {
	rows, err := db.Query(ctx, `SELECT r.id::text,r.data_ternormalisasi FROM baris_impor r WHERE r.batch_impor_id=(SELECT id FROM batch_impor WHERE sistem_sumber='KCDB' AND status='APPLIED' ORDER BY tanggal_data_sumber DESC,diunggah_pada DESC,id LIMIT 1) AND r.jenis_entitas_tujuan='CMC_KCDB' ORDER BY r.entitas_tujuan_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []customerCMCPublished{}
	for rows.Next() {
		var entry customerCMCPublished
		var raw []byte
		if err = rows.Scan(&entry.SourceRowID, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &entry.CMC); err != nil {
			return nil, err
		}
		for _, l := range labs {
			if l.Code == entry.CMC.LabCode {
				entry.CMC.LaboratoryID = l.ID
				entry.Hash = customerCMCFingerprint(entry.CMC)
				entry.quantity = customerCMCQuantity(entry.CMC.Title)
				out = append(out, entry)
				break
			}
		}
	}
	return out, rows.Err()
}
func (api *spartaAPI) customerCMCCoverage(w http.ResponseWriter, r *http.Request) {
	_, labs, err := api.customerCMCAccess(r)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	items, catalog, err := api.customerCMCLoad(r, labs)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	counts := map[string]int{"VERIFIED": 0, "PARTIAL": 0, "INSUFFICIENT": 0, "CONFIRMED_GAP": 0, "UNREVIEWED": 0, "STALE": 0}
	groups := map[string]map[string]any{}
	customers := map[string]map[string]int{}
	reviewed := 0
	for _, item := range items {
		counts[item.Category]++
		if item.Category != "UNREVIEWED" && item.Category != "STALE" {
			reviewed++
		}
		key := item.Source.LaboratoryID + "\x1f" + item.Source.Subscope
		group := groups[key]
		if group == nil {
			group = map[string]any{"laboratoryId": item.Source.LaboratoryID, "labName": item.Source.LabName, "subscope": item.Source.Subscope, "total": 0, "counts": map[string]int{}}
			groups[key] = group
		}
		group["total"] = group["total"].(int) + 1
		group["counts"].(map[string]int)[item.Category]++
		name := strings.TrimSpace(item.Source.Customer)
		if name != "" {
			if customers[name] == nil {
				customers[name] = map[string]int{}
			}
			customers[name][item.Category]++
		}
	}
	rows := []map[string]any{}
	for _, g := range groups {
		rows = append(rows, g)
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i]["labName"].(string)+rows[i]["subscope"].(string) < rows[j]["labName"].(string)+rows[j]["subscope"].(string)
	})
	labels := []string{}
	for name := range customers {
		labels = append(labels, name)
	}
	sort.Slice(labels, func(i, j int) bool {
		sum := func(n string) int {
			v := 0
			for _, x := range customers[n] {
				v += x
			}
			return v
		}
		a, b := sum(labels[i]), sum(labels[j])
		if a == b {
			return labels[i] < labels[j]
		}
		return a > b
	})
	if len(labels) > 10 {
		labels = labels[:10]
	}
	customerRows := []map[string]any{}
	for _, name := range labels {
		customerRows = append(customerRows, map[string]any{"name": name, "counts": customers[name]})
	}
	respond := map[string]any{"total": len(items), "reviewed": reviewed, "counts": counts, "candidateRetrieval": customerCMCCandidateSummary(items), "bySubscope": rows, "customers": customerRows, "labs": labs, "publishedCMC": len(catalog), "basis": "Permohonan kalibrasi unik menurut tanggal daftar; kategori mengikuti review teknis pada versi sumber yang sama.", "notes": []string{"Belum ditinjau atau tanpa pasangan otomatis belum membuktikan kesenjangan kemampuan.", "Persentase cakupan harus dibaca bersama jumlah permohonan yang sudah direview. Sumber berubah membuat review perlu diperbarui.", "Pelanggan dikelompokkan menurut nama pemilik pada sumber, bukan master identitas pelanggan. Snapshot KCDB belum membuktikan inventaris semua direktorat lengkap.", "Pencocokan awal hanya mengambil kandidat sebesaran dari label sumber dan tanggal publikasi. Kandidat tidak menaikkan status menjadi tercakup atau sudah direview."}}
	writeJSON(w, 200, respond)
}
func (api *spartaAPI) customerCMCRecords(w http.ResponseWriter, r *http.Request) {
	_, labs, err := api.customerCMCAccess(r)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	allowed := labs[:0]
	for _, l := range labs {
		if l.CanReview {
			allowed = append(allowed, l)
		}
	}
	if len(allowed) == 0 {
		writeJSON(w, 403, map[string]string{"error": "Rincian dan tinjauan dikelola PIC laboratorium"})
		return
	}
	items, catalog, err := api.customerCMCLoad(r, allowed)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if len(q) > 200 {
		writeJSON(w, 400, map[string]string{"error": "Pencarian terlalu panjang"})
		return
	}
	status := r.URL.Query().Get("status")
	candidate := r.URL.Query().Get("candidate")
	if candidate != "" && customerCMCCandidateLabels()[candidate] == "" {
		writeJSON(w, 400, map[string]string{"error": "Pilihan kandidat CMC tidak valid"})
		return
	}
	filtered := []customerCMCItem{}
	for _, item := range items {
		if status != "" && item.Category != status {
			continue
		}
		if candidate != "" && item.Candidate.Status != candidate {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(item.Source.Order+" "+item.Source.Customer+" "+item.Source.Instrument+" "+item.Source.Parameter), q) {
			continue
		}
		filtered = append(filtered, item)
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("p"))
	if page < 1 {
		page = 1
	}
	if page > 100000 {
		writeJSON(w, 400, map[string]string{"error": "Halaman tidak valid"})
		return
	}
	start := (page - 1) * 30
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + 30
	if end > len(filtered) {
		end = len(filtered)
	}
	writeJSON(w, 200, map[string]any{"items": filtered[start:end], "total": len(filtered), "page": page, "pageSize": 30, "catalog": catalog, "labs": allowed})
}
func (api *spartaAPI) customerCMCSave(w http.ResponseWriter, r *http.Request) {
	u, labs, err := api.customerCMCAccess(r)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	var origin string
	if err = api.db.QueryRow(r.Context(), `SELECT COALESCE(url_dasar,'') FROM aplikasi WHERE kode='main-portal' AND aktif`).Scan(&origin); err != nil {
		customerCMCErr(w, err)
		return
	}
	if origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "customer-cmc" || strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		writeJSON(w, 403, map[string]string{"error": "Asal permintaan tidak sesuai aplikasi"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var input customerCMCReview
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.validate() != nil {
		writeJSON(w, 400, map[string]string{"error": "Lengkapi isian, bukti, dan hasil pemeriksaan teknis"})
		return
	}
	// Find the authoritative request through the current source projection. The
	// year filter is deliberately cleared: an old service can be reviewed today.
	q := r.URL.Query()
	q.Set("year", "0")
	clone := r.Clone(r.Context())
	urlCopy := *r.URL
	clone.URL = &urlCopy
	clone.URL.RawQuery = q.Encode()
	items, catalog, err := api.customerCMCLoad(clone, labs)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	var item *customerCMCItem
	for i := range items {
		if items[i].Source.ID == input.ServiceID {
			item = &items[i]
			break
		}
	}
	if item == nil {
		writeJSON(w, 404, map[string]string{"error": "Permohonan tidak tersedia pada sumber aktif"})
		return
	}
	canReview := false
	for _, l := range labs {
		if l.ID == item.Source.LaboratoryID && l.CanReview {
			canReview = true
		}
	}
	if !canReview {
		writeJSON(w, 403, map[string]string{"error": "PIC hanya meninjau permohonan laboratoriumnya"})
		return
	}
	if item.SourceHash != input.ServiceHash || item.CatalogHash != input.CatalogHash {
		writeJSON(w, 409, map[string]string{"error": "Data atau katalog CMC berubah. Muat ulang sebelum menyimpan."})
		return
	}
	var target *customerCMCPublished
	for i := range catalog {
		if catalog[i].CMC.Identifier == input.CMCIdentifier && catalog[i].CMC.LaboratoryID == item.Source.LaboratoryID {
			target = &catalog[i]
			break
		}
	}
	if input.CMCIdentifier != "" && (target == nil || target.Hash != input.CMCHash || target.CMC.Status != "PUBLISHED") {
		writeJSON(w, 409, map[string]string{"error": "CMC published tidak tersedia pada lab dan versi sumber yang sama"})
		return
	}
	if input.Category == "VERIFIED" {
		if target == nil || target.CMC.Range == nil || target.CMC.Range.Lower == nil || target.CMC.Range.Upper == nil || target.CMC.Range.Unit != input.Unit || *input.Lower < *target.CMC.Range.Lower || *input.Upper > *target.CMC.Range.Upper {
			writeJSON(w, 400, map[string]string{"error": "Rentang atau satuan belum didukung data CMC. Gunakan kategori sebagian/belum dapat dinilai."})
			return
		}
		date := item.Source.AuthorizedAt
		if date == "" {
			date = item.Source.RegisteredAt
		}
		validAt, parseErr := time.Parse("2006-01-02", date)
		if parseErr != nil || target.CMC.PublishedOn == nil {
			writeJSON(w, 400, map[string]string{"error": "Tanggal layanan atau publikasi belum cukup untuk menilai cakupan historis"})
			return
		}
		publishedAt, e := time.Parse("2006-01-02", (*target.CMC.PublishedOn)[:min(10, len(*target.CMC.PublishedOn))])
		if e != nil || publishedAt.After(validAt) {
			writeJSON(w, 400, map[string]string{"error": "Publikasi CMC belum mendukung tanggal layanan yang direview"})
			return
		}
	}
	tx, err := api.db.Begin(r.Context())
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	cookie, _ := r.Cookie(api.cookieName)
	sum := sha256.Sum256([]byte(cookie.Value))
	var actor string
	err = tx.QueryRow(r.Context(), `SELECT u.id::text FROM sesi_pengguna s JOIN pengguna u ON u.id=s.pengguna_id JOIN aplikasi a ON a.id=s.aplikasi_id JOIN hak_akses g ON g.pengguna_id=u.id AND g.aplikasi_id=a.id JOIN peran p ON p.id=g.peran_id JOIN keanggotaan_laboratorium m ON m.pengguna_id=u.id AND m.laboratorium_id=$2::uuid WHERE s.hash_token=$1 AND s.dicabut_pada IS NULL AND s.kedaluwarsa_pada>now() AND u.status_akun='ACTIVE' AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode IN ('lab_staff','lab_head','lab_supervisor','lab_executor') AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date) AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) LIMIT 1 FOR SHARE OF s,u,a,g,m`, hex.EncodeToString(sum[:]), item.Source.LaboratoryID).Scan(&actor)
	if err != nil {
		writeJSON(w, 403, map[string]string{"error": "Akses lab berubah. Muat ulang halaman."})
		return
	}
	if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,81))`, input.ServiceID); err != nil {
		customerCMCErr(w, err)
		return
	}
	hash := customerCMCFingerprint(input)
	var previousHash, previousActor string
	var sequence int
	err = tx.QueryRow(r.Context(), `SELECT hash_permintaan,aktor_id::text,urutan FROM tinjauan_cakupan_cmc WHERE id_permintaan=$1::uuid`, input.RequestID).Scan(&previousHash, &previousActor, &sequence)
	if err == nil {
		if previousHash != hash || previousActor != u.ID {
			writeJSON(w, 409, map[string]string{"error": "Kunci permintaan telah digunakan"})
			return
		}
		writeJSON(w, 200, map[string]any{"revision": sequence, "replayed": true})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		customerCMCErr(w, err)
		return
	}
	if err = tx.QueryRow(r.Context(), `SELECT COALESCE(max(urutan),0) FROM tinjauan_cakupan_cmc WHERE permohonan_id=$1::uuid`, input.ServiceID).Scan(&sequence); err != nil {
		customerCMCErr(w, err)
		return
	}
	if sequence != input.Revision {
		writeJSON(w, 409, map[string]string{"error": "Review telah diperbarui. Muat ulang sebelum menyimpan."})
		return
	}
	// A concurrent source publication must not turn this reviewed snapshot into
	// an assertion about another source. Readers also invalidate changed hashes.
	var currentSource []byte
	err = tx.QueryRow(r.Context(), `SELECT jsonb_build_object('id',p.id,'laboratoryId',l.id,'labCode',l.kode,'labName',l.nama,'customer',COALESCE(p.nama_pemilik,''),'order',COALESCE(p.nomor_pesanan,''),'instrument',COALESCE(p.nama_alat,''),'parameter',COALESCE(p.parameter,''),'serial',COALESCE(p.nomor_seri,''),'field',COALESCE(p.bidang_sumber,''),'registeredAt',COALESCE(p.tanggal_daftar::text,''),'authorizedAt',COALESCE(p.tanggal_pengesahan_sumber::text,''),'subscope',COALESCE(sc.nama,'')) FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id JOIN laboratorium l ON l.id=COALESCE(p.laboratorium_id,k.laboratorium_id) LEFT JOIN pemetaan_katalog_sublingkup map ON map.katalog_id=p.katalog_layanan_id AND map.status='MAPPED' LEFT JOIN sub_lingkup_laboratorium sc ON sc.id=map.sub_lingkup_id WHERE p.id=$1::uuid AND l.id=$2::uuid AND NOT p.dihapus_di_sumber`, input.ServiceID, item.Source.LaboratoryID).Scan(&currentSource)
	var current customerCMCSource
	if err != nil || json.Unmarshal(currentSource, &current) != nil || customerCMCFingerprint(current) != input.ServiceHash {
		writeJSON(w, 409, map[string]string{"error": "Sumber permohonan berubah; ulangi review"})
		return
	}
	var cmcRow, cmcHash any
	freshCatalog, loadErr := api.customerCMCCatalog(r.Context(), tx, labs)
	if loadErr != nil {
		customerCMCErr(w, loadErr)
		return
	}
	if customerCMCCatalogFingerprint(freshCatalog, item.Source.LaboratoryID) != input.CatalogHash {
		writeJSON(w, 409, map[string]string{"error": "Katalog CMC berubah; ulangi review"})
		return
	}
	if target != nil {
		stillCurrent := false
		for _, entry := range freshCatalog {
			if entry.SourceRowID == target.SourceRowID && entry.Hash == input.CMCHash && entry.CMC.Status == "PUBLISHED" {
				stillCurrent = true
			}
		}
		if !stillCurrent {
			writeJSON(w, 409, map[string]string{"error": "Sumber CMC berubah; ulangi review"})
			return
		}
		cmcRow, cmcHash = target.SourceRowID, target.Hash
	}
	// Server snapshots preserve the evidence that was actually reviewed, even if
	// the normalized request is replaced by a later source publication.
	encoded, _ := json.Marshal(input)
	snapshot := map[string]any{}
	_ = json.Unmarshal(encoded, &snapshot)
	snapshot["serviceSnapshot"] = current
	if target != nil {
		snapshot["cmcSnapshot"] = target.CMC
		snapshot["cmcSourceRowId"] = target.SourceRowID
	}
	raw, _ := json.Marshal(snapshot)
	_, err = tx.Exec(r.Context(), `INSERT INTO tinjauan_cakupan_cmc(permohonan_id,laboratorium_id,urutan,kategori,id_cmc_kcdb,baris_cmc_sumber_id,data,hash_permohonan,hash_cmc,alasan,aktor_id,id_permintaan,hash_permintaan) VALUES($1::uuid,$2::uuid,$3,$4,NULLIF($5,''),$6::bigint,$7::jsonb,$8,$9,$10,$11::uuid,$12::uuid,$13)`, input.ServiceID, item.Source.LaboratoryID, sequence+1, input.Category, input.CMCIdentifier, cmcRow, raw, input.ServiceHash, cmcHash, input.Reason, actor, input.RequestID, hash)
	if err != nil {
		customerCMCErr(w, err)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		customerCMCErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"revision": sequence + 1})
}
