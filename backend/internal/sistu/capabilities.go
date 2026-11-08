package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

var assuranceKinds = []string{"INTERMEDIATE", "INTERMEDIATE_SUMMARY", "COMPARISON", "VALIDATION", "VERIFICATION", "REPEATABILITY", "OTHER"}
var outcomes = []string{"NOT_EVALUATED", "REPORTED_PASS", "REPORTED_FAIL", "OTHER"}
var scopeStages = []string{"PROPOSAL", "ASSESSOR", "PANEL", "DECISION"}

// Metadata edits append versions. The envelope revision also protects evidence
// changes, without touching the existing international CMC status revision.
type CapabilityInput struct {
	Common
	Kind            string   `json:"kind"`
	Code            string   `json:"code"`
	ScopeID         string   `json:"scopeId"`
	Title           string   `json:"title"`
	Fields          []string `json:"fields"`
	Label           string   `json:"label"`
	State           string   `json:"state"`
	Date            string   `json:"date"`
	Year            int      `json:"year"`
	Period          string   `json:"period"`
	Object          string   `json:"object"`
	ResultKind      string   `json:"resultKind"`
	Outcome         string   `json:"outcome"`
	Result          string   `json:"result"`
	Criteria        string   `json:"criteria"`
	Evaluator       string   `json:"evaluator"`
	Stage           string   `json:"stage"`
	Range           string   `json:"range"`
	Unit            string   `json:"unit"`
	Uncertainty     string   `json:"uncertainty"`
	ReferenceMethod string   `json:"referenceMethod"`
	MethodSource    string   `json:"methodSource"`
	Source          string   `json:"source"`
	Notes           string   `json:"notes"`
}
type CapabilityVersion struct {
	ID              string   `json:"id"`
	Sequence        int      `json:"sequence"`
	Title           string   `json:"title"`
	Fields          []string `json:"fields"`
	Label           string   `json:"label"`
	State           string   `json:"state"`
	Date            string   `json:"date"`
	Year            int      `json:"year"`
	Period          string   `json:"period"`
	Object          string   `json:"object"`
	ResultKind      string   `json:"resultKind"`
	Outcome         string   `json:"outcome"`
	Result          string   `json:"result"`
	Criteria        string   `json:"criteria"`
	Evaluator       string   `json:"evaluator"`
	Stage           string   `json:"stage"`
	Range           string   `json:"range"`
	Unit            string   `json:"unit"`
	Uncertainty     string   `json:"uncertainty"`
	ReferenceMethod string   `json:"referenceMethod"`
	MethodSource    string   `json:"methodSource"`
	Source          string   `json:"source"`
	Notes           string   `json:"notes"`
	RecordedAt      string   `json:"recordedAt"`
}
type Capability struct {
	ID            string             `json:"id"`
	LaboratoryID  string             `json:"laboratoryId"`
	Kind          string             `json:"kind"`
	Code          string             `json:"code"`
	ScopeID       string             `json:"scopeId"`
	CmcID         string             `json:"cmcId"`
	Revision      int                `json:"revision"`
	VersionCount  int                `json:"versionCount"`
	EvidenceCount int                `json:"evidenceCount"`
	Latest        *CapabilityVersion `json:"latest"`
}

const capabilityVersionJSON = `jsonb_build_object('id',v.id,'sequence',v.urutan,'title',v.judul,'fields',v.lingkup,'label',COALESCE(v.label_versi,''),'state',v.status_rekaman,'date',COALESCE(v.tanggal::text,''),'year',COALESCE(v.tahun,0),'period',COALESCE(v.periode,''),'object',COALESCE(v.objek,''),'resultKind',COALESCE(v.jenis_hasil,''),'outcome',COALESCE(v.penilaian,''),'result',COALESCE(v.hasil_dilaporkan,''),'criteria',COALESCE(v.kriteria,''),'evaluator',COALESCE(v.penilai,''),'stage',COALESCE(v.tahap,''),'range',COALESCE(v.rentang,''),'unit',COALESCE(v.satuan,''),'uncertainty',COALESCE(v.ketidakpastian,''),'referenceMethod',COALESCE(v.metode_acuan,''),'methodSource',COALESCE(v.jenis_sumber_metode,''),'source',v.referensi_sumber,'notes',COALESCE(v.catatan,''),'recordedAt',v.dicatat_pada)`
const capabilityQuery = `SELECT jsonb_build_object('id',r.id,'laboratoryId',r.laboratorium_id,'kind',r.jenis,'code',r.kode,'scopeId',COALESCE(r.lingkup_id::text,''),'cmcId',COALESCE(r.cmc_id::text,''),'revision',r.revisi,'versionCount',(SELECT count(*) FROM versi_kapabilitas WHERE rekaman_id=r.id),'evidenceCount',(SELECT count(*) FROM bukti_kapabilitas b WHERE b.rekaman_id=r.id AND b.versi_pemilik_id IS NOT DISTINCT FROM v.id AND NOT EXISTS(SELECT 1 FROM pembatalan_bukti_kapabilitas x WHERE x.bukti_id=b.id)),'latest',CASE WHEN v.id IS NULL THEN NULL ELSE ` + capabilityVersionJSON + ` END) FROM rekaman_kapabilitas r LEFT JOIN LATERAL(SELECT * FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true WHERE r.laboratorium_id=ANY($1::uuid[])`

func (v *CapabilityInput) validate() error {
	v.Code = strings.TrimSpace(v.Code)
	v.Title = strings.TrimSpace(v.Title)
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !slices.Contains([]string{"METHOD", "ASSURANCE", "SCOPE"}, v.Kind) || !text(v.Code, 128, true) || !text(v.Title, 500, true) || !fieldsValid(v.Fields) || !slices.Contains(states, v.State) || !dateValid(v.Date, v.Year) || !validDocumentID(v.ScopeID) || !text(v.Source, 2000, true) || !text(v.Notes, 4000, v.State == "ARCHIVED") {
		return fail(400, "Lengkapi kode, judul, status dan sumber rekaman")
	}
	for _, s := range []string{v.Label, v.Period, v.Object, v.Range, v.Unit, v.Uncertainty, v.ReferenceMethod, v.Evaluator} {
		if !text(s, 1000, false) {
			return fail(400, "Isian teknis terlalu panjang")
		}
	}
	if !text(v.Criteria, 4000, false) || !text(v.Result, 4000, false) {
		return fail(400, "Hasil atau kriteria terlalu panjang")
	}
	if v.Kind == "METHOD" {
		if !slices.Contains([]string{"PRIMARY", "REFERENCE"}, v.MethodSource) {
			return fail(400, "Pilih dokumen instruksi induk atau rujukan metode sesuai sumber")
		}
	} else if v.MethodSource != "" {
		return fail(400, "Jenis sumber metode hanya untuk tab Metode")
	}
	if v.Kind == "ASSURANCE" {
		if !slices.Contains(assuranceKinds, v.ResultKind) || !slices.Contains(outcomes, v.Outcome) || !text(v.Result, 4000, v.Outcome != "NOT_EVALUATED") || !text(v.Criteria, 4000, v.Outcome == "REPORTED_PASS" || v.Outcome == "REPORTED_FAIL") {
			return fail(400, "Sertakan jenis, hasil dilaporkan dan kriteria dari bukti")
		}
	} else if v.ResultKind != "" || v.Outcome != "" || v.Result != "" || v.Criteria != "" || v.Evaluator != "" {
		return fail(400, "Hasil jaminan mutu hanya untuk tab Jaminan hasil")
	}
	if v.Kind == "SCOPE" {
		if !slices.Contains(scopeStages, v.Stage) {
			return fail(400, "Pilih tahap lingkup KAN sesuai bukti")
		}
	} else if v.Stage != "" || v.Uncertainty != "" || v.ScopeID != "" {
		return fail(400, "Tahap dan ketidakpastian hanya untuk lingkup KAN")
	}
	return nil
}

type capabilityFilter struct {
	kind, q, state, field, resultKind string
	year, page                        int
}

func parseCapabilityFilter(r *http.Request) (capabilityFilter, error) {
	q := r.URL.Query()
	f := capabilityFilter{kind: q.Get("kind"), q: strings.ToLower(strings.TrimSpace(q.Get("q"))), state: q.Get("state"), field: q.Get("field"), resultKind: q.Get("resultKind"), page: 1}
	if !slices.Contains([]string{"METHOD", "ASSURANCE", "SCOPE"}, f.kind) || !text(f.q, 200, false) || !text(f.field, 80, false) || f.state != "" && !slices.Contains(states, f.state) {
		return f, fail(400, "Filter kapabilitas tidak valid")
	}
	if f.resultKind != "" && (f.kind != "ASSURANCE" || !slices.Contains(assuranceKinds, f.resultKind)) {
		return f, fail(400, "Jenis hasil tidak valid")
	}
	var e error
	if q.Get("year") != "" {
		f.year, e = strconv.Atoi(q.Get("year"))
		if e != nil || f.year < 1900 || f.year > 2200 {
			return f, fail(400, "Tahun tidak valid")
		}
	}
	if q.Get("p") != "" {
		f.page, e = strconv.Atoi(q.Get("p"))
		if e != nil || f.page < 1 || f.page > 100000 {
			return f, fail(400, "Halaman tidak valid")
		}
	}
	return f, nil
}
func (f capabilityFilter) matches(c Capability) bool {
	v := c.Latest
	if v == nil || c.Kind != f.kind || f.resultKind != "" && v.ResultKind != f.resultKind {
		return false
	}
	if f.state == "" && v.State == "ARCHIVED" || f.state != "" && v.State != f.state || f.field != "" && !slices.Contains(v.Fields, f.field) || f.year != 0 && v.Year != f.year && !strings.HasPrefix(v.Date, strconv.Itoa(f.year)+"-") {
		return false
	}
	return f.q == "" || strings.Contains(strings.ToLower(strings.Join([]string{c.Code, v.Title, v.Object, v.Label, v.Range, v.Unit, v.Uncertainty, v.ReferenceMethod, v.Source, v.Notes, v.Result, v.Criteria, v.Evaluator, v.Period}, " ")), f.q)
}
func (api *API) capabilities(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	f, err := parseCapabilityFilter(r)
	if err != nil {
		respondError(w, err)
		return
	}
	all, err := loadRows[Capability](r.Context(), api.db, capabilityQuery+` AND r.jenis=$2 ORDER BY r.kode,r.id`, ids, f.kind)
	if err == nil {
		all, err = filterCanonical(api, r, ids, all, "CAPABILITY", func(c Capability) string { return c.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	items := []Capability{}
	fields := []string{}
	years := []int{}
	for _, c := range all {
		if c.Latest != nil {
			for _, field := range c.Latest.Fields {
				if !slices.Contains(fields, field) {
					fields = append(fields, field)
				}
			}
			y := c.Latest.Year
			if c.Latest.Date != "" {
				y, _ = strconv.Atoi(c.Latest.Date[:4])
			}
			if y != 0 && !slices.Contains(years, y) {
				years = append(years, y)
			}
		}
		if f.matches(c) {
			items = append(items, c)
		}
	}
	slices.Sort(fields)
	slices.Sort(years)
	slices.Reverse(years)
	total := len(items)
	pages := max(1, (total+19)/20)
	page := min(f.page, pages)
	start := min((page-1)*20, total)
	items = items[start:min(start+20, total)]
	respond(w, 200, map[string]any{"laboratories": a.labs, "items": items, "fields": fields, "years": years, "total": total, "page": page, "pages": pages})
}
func readCapability(ctx context.Context, db querier, ids []string, id string) (Capability, error) {
	items, err := loadRows[Capability](ctx, db, capabilityQuery+` AND r.id=$2::uuid`, ids, id)
	if err != nil {
		return Capability{}, err
	}
	if len(items) != 1 {
		return Capability{}, fail(404, "Rekaman tidak ditemukan dalam lab Anda")
	}
	return items[0], nil
}
func (api *API) capabilityDetail(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	c, err := readCapability(r.Context(), api.db, ids, id)
	if err != nil {
		respondError(w, err)
		return
	}
	versions, err := loadRows[CapabilityVersion](r.Context(), api.db, `SELECT `+capabilityVersionJSON+` FROM versi_kapabilitas v WHERE rekaman_id=$1::uuid ORDER BY urutan DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	evidence, err := readCapabilityEvidence(r.Context(), api.db, id)
	if err != nil {
		respondError(w, err)
		return
	}
	history, err := capabilityHistory(r.Context(), api.db, id)
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"item": c, "versions": versions, "evidence": evidence, "history": history})
}
func capabilityHistory(ctx context.Context, db querier, id string) ([]Event, error) {
	return loadRows[Event](ctx, db, `SELECT jsonb_build_object('id',e.id,'revision',e.revisi,'kind',e.jenis,'actor',COALESCE(u.nama_tampilan,'Impor sumber'),'recordedAt',e.dicatat_pada,'snapshot',e.rekaman) FROM riwayat_sistu e LEFT JOIN pengguna u ON u.id=e.aktor_id WHERE kapabilitas_id=$1::uuid ORDER BY revisi DESC`, id)
}
func capabilityEvent(r *http.Request, tx pgx.Tx, a access, c Common, id, kind, hash string, input any) error {
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sistu(laboratorium_id,kapabilitas_id,revisi,jenis,aktor_id,id_permintaan,hash_permintaan,rekaman) VALUES($1::uuid,$2::uuid,$3,$4,$5::uuid,$6::uuid,$7,$8::jsonb)`, c.LaboratoryID, id, c.Revision+1, kind, a.userID, c.RequestID, hash, raw)
	return err
}
func lockCapability(r *http.Request, tx pgx.Tx, c Common, id string) (Capability, error) {
	var revision int
	err := tx.QueryRow(r.Context(), `SELECT revisi FROM rekaman_kapabilitas WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, id, c.LaboratoryID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return Capability{}, fail(404, "Rekaman tidak ditemukan dalam lab Anda")
	}
	if err != nil {
		return Capability{}, err
	}
	if revision != c.Revision {
		return Capability{}, fail(409, "Rekaman sudah berubah. Muat ulang sebelum menyimpan.")
	}
	return readCapability(r.Context(), tx, []string{c.LaboratoryID}, id)
}
func (api *API) saveCapability(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v CapabilityInput
	err := decode(w, r, &v)
	if err == nil {
		err = v.validate()
	}
	id := ""
	if err == nil && r.Method == "PUT" {
		id, err = idValue(r)
	}
	if err == nil && id == "" && v.Revision != 0 {
		err = fail(409, "Rekaman baru dimulai dari revisi nol")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	status := 201
	event := "CAPABILITY_CREATED"
	if id != "" {
		var existing Capability
		existing, err = lockCapability(r, tx, v.Common, id)
		if err == nil && (existing.Kind != v.Kind || existing.Code != v.Code || existing.ScopeID != v.ScopeID) {
			err = fail(409, "Jenis, kode dan identitas lingkup tetap sama pada setiap versi")
		}
		status = 200
		event = "CAPABILITY_VERSIONED"
	}
	if err == nil && id == "" {
		if v.Kind == "SCOPE" {
			if v.ScopeID == "" {
				err = tx.QueryRow(r.Context(), `INSERT INTO lingkup_layanan(laboratorium_id,kode_lingkup,nama,status_akreditasi,status,referensi_sumber) VALUES($1::uuid,$2,$3,'PROPOSED','DRAFT',$4) ON CONFLICT(laboratorium_id,kode_lingkup) DO UPDATE SET kode_lingkup=EXCLUDED.kode_lingkup RETURNING id::text`, v.LaboratoryID, v.Code, v.Title, v.Source).Scan(&v.ScopeID)
			} else {
				var found bool
				err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM lingkup_layanan WHERE id=$1::uuid AND laboratorium_id=$2::uuid)`, v.ScopeID, v.LaboratoryID).Scan(&found)
				if err == nil && !found {
					err = fail(400, "Lingkup harus berasal dari lab yang sama")
				}
			}
		}
		if err == nil {
			err = tx.QueryRow(r.Context(), `INSERT INTO rekaman_kapabilitas(laboratorium_id,jenis,kode,lingkup_id,revisi) VALUES($1::uuid,$2,$3,$4::uuid,1) RETURNING id::text`, v.LaboratoryID, v.Kind, v.Code, nullable(v.ScopeID)).Scan(&id)
		}
	} else if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE rekaman_kapabilitas SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO versi_kapabilitas(rekaman_id,urutan,judul,lingkup,label_versi,status_rekaman,tanggal,tahun,periode,objek,jenis_hasil,penilaian,hasil_dilaporkan,kriteria,penilai,tahap,rentang,satuan,ketidakpastian,metode_acuan,referensi_sumber,catatan,jenis_sumber_metode) SELECT $1::uuid,COALESCE(max(urutan),0)+1,$2,COALESCE($3::text[],ARRAY[]::text[]),$4,$5,$6::date,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22 FROM versi_kapabilitas WHERE rekaman_id=$1::uuid`, id, v.Title, v.Fields, nullable(v.Label), v.State, nullable(v.Date), yearValue(v.Year), nullable(v.Period), nullable(v.Object), nullable(v.ResultKind), nullable(v.Outcome), nullable(v.Result), nullable(v.Criteria), nullable(v.Evaluator), nullable(v.Stage), nullable(v.Range), nullable(v.Unit), nullable(v.Uncertainty), nullable(v.ReferenceMethod), v.Source, nullable(v.Notes), nullable(v.MethodSource))
	}
	if err == nil {
		err = capabilityEvent(r, tx, a, v.Common, id, event, hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, status)
}

func (api *API) exportCapabilities(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	f, err := parseCapabilityFilter(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Capability](r.Context(), api.db, capabilityQuery+` AND r.jenis=$2 ORDER BY r.kode,r.id`, ids, f.kind)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "CAPABILITY", func(c Capability) string { return c.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	rows := [][]string{}
	evidenceRows := [][]string{}
	for _, c := range items {
		if !f.matches(c) {
			continue
		}
		versions, e := loadRows[CapabilityVersion](r.Context(), api.db, `SELECT `+capabilityVersionJSON+` FROM versi_kapabilitas v WHERE rekaman_id=$1::uuid ORDER BY urutan DESC`, c.ID)
		if e != nil {
			respondError(w, e)
			return
		}
		for _, v := range versions {
			rows = append(rows, []string{c.ID, c.Kind, c.Code, v.ID, strconv.Itoa(v.Sequence), v.Title, strings.Join(v.Fields, "; "), v.Label, v.State, describeDate(v.Date, v.Year), v.Period, v.Object, v.ResultKind, v.Outcome, v.Result, v.Criteria, v.Evaluator, v.Stage, v.Range, v.Unit, v.Uncertainty, v.ReferenceMethod, v.MethodSource, v.Source, v.Notes})
		}
		proof, e := readCapabilityEvidence(r.Context(), api.db, c.ID)
		if e != nil {
			respondError(w, e)
			return
		}
		for _, b := range proof {
			evidenceRows = append(evidenceRows, []string{c.ID, c.Code, b.OwnerVersionID, b.ID, b.Target.Kind, b.Target.ID, b.Target.ParentID, b.Target.Title, b.Target.Label, strconv.Itoa(b.Target.Revision), b.Target.State, b.Purpose, b.Section, b.Target.Source, b.Target.Checksum, b.RecordedAt, b.CancelledAt, b.Reason})
		}
	}
	if err = exportBook(w, "Sistu: seluruh versi dari identitas yang sesuai filter. Urutan penyimpanan bukan penetapan versi berlaku; usulan KAN bukan keputusan akreditasi.", "kapabilitas-sistu.xlsx", []string{"ID rekaman", "Jenis", "Kode", "ID versi", "Urutan", "Judul", "Lingkup", "Label versi sumber", "Status rekaman", "Tanggal / tahun sumber", "Periode", "Objek", "Jenis hasil", "Penilaian dilaporkan", "Hasil", "Kriteria", "Penilai", "Tahap KAN", "Rentang", "Satuan", "Ketidakpastian", "Metode acuan", "Jenis sumber metode", "Sumber", "Catatan"}, rows, exportSheet{name: "Bukti", headers: []string{"ID rekaman", "Kode", "ID versi pemilik", "ID tautan", "Jenis bukti", "ID bukti / versi", "ID induk bukti", "Judul saat ditautkan", "Versi / label bukti", "Revisi saat ditautkan", "Status saat ditautkan", "Kegunaan", "Bagian / sel", "Sumber bukti", "SHA256", "Ditautkan pada", "Dibatalkan pada", "Alasan pembatalan"}, rows: evidenceRows}); err != nil {
		respondError(w, err)
	}
}
