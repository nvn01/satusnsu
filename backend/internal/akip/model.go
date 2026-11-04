package akip

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var monthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

type Kind struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

var Kinds = []Kind{
	{"INDICATOR", "PK dan IKU"}, {"RO_ACTIVITY", "Rencana dan kegiatan RO"}, {"RO_FINANCE", "Realisasi keuangan RO"}, {"RISK", "Penanganan risiko"}, {"NEW_SERVICE", "Pengembangan layanan tersedia"}, {"CMC_REPORTED", "Laporan pengajuan CMC"}, {"NARASUMBER", "Narasumber dan penugasan"}, {"EVENT", "Kegiatan"}, {"COOPERATION", "Referensi kerja sama"}, {"ILC", "Pembandingan laboratorium"}, {"RECALIBRATION", "Referensi rekalibrasi"}, {"PUBLICATION", "Karya tulis ilmiah"}, {"GUIDE", "Panduan"}, {"DEVELOPMENT", "Pengembangan"}, {"INTERNATIONAL", "Organisasi internasional"}, {"PEER_REVIEW", "Peer review"}, {"REVENUE", "Rekonsiliasi penerimaan"}, {"SERVICE_RECONCILIATION", "Rekonsiliasi layanan"},
}

type Evidence struct {
	Label        string `json:"label"`
	URL          string `json:"url,omitempty"`
	Reference    string `json:"reference"`
	AttachmentID string `json:"attachmentId,omitempty"`
}
type Field struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Cell    string `json:"cell"`
	Formula string `json:"formula,omitempty"`
}
type Data struct {
	Title               string            `json:"title"`
	Code                string            `json:"code,omitempty"`
	Unit                string            `json:"unit,omitempty"`
	Target              *float64          `json:"target"`
	TargetText          string            `json:"targetText,omitempty"`
	ReportedValue       *float64          `json:"reportedValue"`
	ReportedTextValue   string            `json:"reportedTextValue,omitempty"`
	Value               *float64          `json:"value"`
	TextValue           string            `json:"textValue,omitempty"`
	Numerator           *float64          `json:"numerator"`
	Denominator         *float64          `json:"denominator"`
	Baseline            *float64          `json:"baseline"`
	BaselineYear        *int              `json:"baselineYear,omitempty"`
	Definition          string            `json:"definition,omitempty"`
	DefinitionConfirmed bool              `json:"definitionConfirmed"`
	Basis               string            `json:"basis,omitempty"`
	SourceCutoff        string            `json:"sourceCutoff,omitempty"`
	SourceReference     string            `json:"sourceReference"`
	Notes               string            `json:"notes,omitempty"`
	Status              string            `json:"status,omitempty"`
	StartDate           string            `json:"startDate,omitempty"`
	EndDate             string            `json:"endDate,omitempty"`
	Laboratory          string            `json:"laboratory,omitempty"`
	ROCode              string            `json:"roCode,omitempty"`
	ComponentCode       string            `json:"componentCode,omitempty"`
	Planned             *float64          `json:"planned"`
	Realized            *float64          `json:"realized"`
	Evidence            []Evidence        `json:"evidence"`
	Fields              []Field           `json:"fields"`
	Work                map[string]string `json:"work,omitempty"`
}
type Record struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	Scope          string `json:"scope"`
	Year           int    `json:"year"`
	Period         string `json:"period"`
	SourceKey      string `json:"sourceKey"`
	Revision       int    `json:"revision"`
	VersionID      string `json:"versionId"`
	Title          string `json:"title"`
	State          string `json:"state"`
	Data           Data   `json:"data"`
	Source         string `json:"source"`
	UpdatedAt      string `json:"updatedAt"`
	SourceBaseline *Data  `json:"-"`
}
type Version struct {
	ID             string `json:"id"`
	Sequence       int    `json:"sequence"`
	Data           Data   `json:"data"`
	Source         string `json:"source"`
	RecordedAt     string `json:"recordedAt"`
	ReviewState    string `json:"reviewState"`
	Published      bool   `json:"published"`
	Reviewable     bool   `json:"reviewable"`
	SubmittedBy    string `json:"submittedBy"`
	SourceFileURL  string `json:"sourceFileUrl,omitempty"`
	SourceChecksum string `json:"sourceChecksum,omitempty"`
}
type Event struct {
	ID         string `json:"id"`
	Action     string `json:"action"`
	Note       string `json:"note"`
	RecordedAt string `json:"recordedAt"`
	Actor      string `json:"actor"`
}
type Input struct {
	RequestID string `json:"requestId"`
	Revision  int    `json:"revision"`
	Kind      string `json:"kind"`
	Scope     string `json:"scope"`
	Year      int    `json:"year"`
	Period    string `json:"period"`
	SourceKey string `json:"sourceKey"`
	Data      Data   `json:"data"`
}
type Indicator struct {
	ID                string   `json:"id"`
	Revision          int      `json:"revision"`
	VersionID         string   `json:"versionId"`
	Code              string   `json:"code"`
	Title             string   `json:"title"`
	Scope             string   `json:"scope"`
	Year              int      `json:"year"`
	Period            string   `json:"period"`
	Unit              string   `json:"unit"`
	Target            *float64 `json:"target"`
	TargetText        string   `json:"targetText"`
	ReportedValue     *float64 `json:"reportedValue"`
	ReportedTextValue string   `json:"reportedTextValue"`
	Value             *float64 `json:"value"`
	TextValue         string   `json:"textValue"`
	Achievement       *float64 `json:"achievement"`
	ValidationState   string   `json:"validationState"`
	Source            string   `json:"source"`
	SourceCutoff      *string  `json:"sourceCutoff"`
	Notes             string   `json:"notes"`
}
type ImportRow struct {
	ID           string            `json:"id"`
	Sheet        string            `json:"sheet"`
	Row          int               `json:"row"`
	Kind         string            `json:"kind"`
	Key          string            `json:"key"`
	Status       string            `json:"status"`
	Title        string            `json:"title"`
	Before       *Data             `json:"before"`
	After        *Data             `json:"after"`
	Errors       []string          `json:"errors"`
	Warnings     []string          `json:"warnings"`
	RecordID     string            `json:"recordId"`
	BaseRevision int               `json:"baseRevision"`
	Scope        string            `json:"scope"`
	Year         int               `json:"year"`
	Period       string            `json:"period"`
	Raw          map[string]string `json:"raw,omitempty"`
	SourceRowID  int64             `json:"-"`
}
type Counts struct {
	New      int `json:"new"`
	Changed  int `json:"changed"`
	Same     int `json:"same"`
	Conflict int `json:"conflict"`
	Invalid  int `json:"invalid"`
	Skipped  int `json:"skipped"`
	Applied  int `json:"applied"`
}
type Batch struct {
	ID        string   `json:"id"`
	FileName  string   `json:"fileName"`
	Checksum  string   `json:"checksum"`
	Year      int      `json:"year"`
	Period    string   `json:"period"`
	Scope     string   `json:"scope"`
	Status    string   `json:"status"`
	Revision  int      `json:"revision"`
	CreatedAt string   `json:"createdAt"`
	Counts    Counts   `json:"counts"`
	Warnings  []string `json:"warnings"`
	FileURL   string   `json:"fileUrl"`
}

func validScope(s string) bool { return s == "MRB" || s == "TK" || s == "SNSU" }
func validKind(k string) bool {
	for _, v := range Kinds {
		if v.Code == k {
			return true
		}
	}
	return false
}
func validPeriod(year int, p string) bool {
	return year >= 2000 && year <= 2100 && (p == "" || monthPattern.MatchString(p) && strings.HasPrefix(p, strconv.Itoa(year)+"-"))
}
func normalized(s string) string { return strings.ToUpper(strings.Join(strings.Fields(s), " ")) }
func digest(v any) string {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func businessKey(kind, scope string, year int, period string, d Data) string {
	identity := d.Code
	if identity == "" {
		identity = d.Title + "|" + d.Laboratory + "|" + d.StartDate + "|" + d.ROCode + "|" + d.ComponentCode
	}
	return digest([]any{kind, scope, year, period, normalized(identity)})
}
func fingerprint(d Data) string {
	// Provenance locations may move when users insert spreadsheet rows. Domain
	// equality uses meaningful values; the complete original cells stay in the batch.
	d.SourceReference = ""
	fs := make([]Field, len(d.Fields))
	copy(fs, d.Fields)
	for i := range fs {
		fs[i].Cell = ""
		fs[i].Formula = ""
	}
	d.Fields = fs
	return digest(d)
}
func (d Data) validate(kind string, publish bool) error {
	if strings.TrimSpace(d.Title) == "" || len([]rune(d.Title)) > 2000 {
		return fail(400, "Judul wajib diisi dan paling panjang 2000 karakter")
	}
	if len(d.Fields) > 100 || len(d.Evidence) > 30 || len(d.Work) > 40 {
		return fail(400, "Terlalu banyak kolom atau bukti dalam satu rekaman")
	}
	raw, e := json.Marshal(d)
	if e != nil || len(raw) > 60000 || strings.ContainsRune(string(raw), 0) {
		return fail(400, "Isi rekaman terlalu panjang atau tidak valid")
	}
	for _, s := range []string{d.Title, d.Code, d.Unit, d.SourceReference, d.Definition, d.Basis, d.Notes, d.TextValue, d.ReportedTextValue, d.TargetText, d.Status, d.StartDate, d.EndDate, d.Laboratory, d.ROCode, d.ComponentCode} {
		if strings.ContainsRune(s, 0) || len([]rune(s)) > 12000 {
			return fail(400, "Teks rekaman tidak valid")
		}
	}
	if len(d.Code) > 128 || len(d.Unit) > 128 {
		return fail(400, "Kode atau satuan terlalu panjang")
	}
	for _, n := range []*float64{d.Target, d.ReportedValue, d.Value, d.Numerator, d.Denominator, d.Baseline, d.Planned, d.Realized} {
		if n != nil && (math.IsNaN(*n) || math.IsInf(*n, 0) || math.Abs(*n) > 1e20) {
			return fail(400, "Nilai numerik di luar batas")
		}
	}
	if d.Value != nil && strings.TrimSpace(d.TextValue) != "" {
		return fail(400, "Pilih nilai numerik atau nilai kategori, bukan keduanya")
	}
	for _, s := range []string{d.SourceCutoff, d.StartDate, d.EndDate} {
		if s != "" {
			v, e := time.Parse("2006-01-02", s)
			if e != nil || v.Format("2006-01-02") != s {
				return fail(400, "Tanggal harus berbentuk YYYY-MM-DD yang valid")
			}
		}
	}
	if d.StartDate != "" && d.EndDate != "" && d.EndDate < d.StartDate {
		return fail(400, "Tanggal akhir mendahului tanggal awal")
	}
	for _, v := range d.Evidence {
		if v.AttachmentID != "" && !uuidPattern.MatchString(v.AttachmentID) {
			return fail(400, "Identitas berkas bukti tidak valid")
		}
		if strings.TrimSpace(v.Reference) == "" || len(v.Reference) > 4000 || strings.ContainsRune(v.Label+v.Reference+v.URL, 0) {
			return fail(400, "Bukti memerlukan referensi sumber yang valid")
		}
		if v.URL != "" {
			u, e := url.Parse(v.URL)
			if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
				return fail(400, "Tautan bukti harus HTTPS yang valid")
			}
		}
	}
	for key, value := range d.Work {
		if !workKeyPattern.MatchString(key) || len([]rune(value)) > 4000 || strings.ContainsRune(value, 0) {
			return fail(400, "Isian pekerjaan tidak valid atau terlalu panjang")
		}
	}
	for _, v := range d.Fields {
		if len(v.Name) > 500 || len(v.Value) > 12000 || len(v.Cell) > 100 || len(v.Formula) > 4000 || strings.ContainsRune(v.Name+v.Value+v.Cell+v.Formula, 0) {
			return fail(400, "Kolom sumber tidak valid")
		}
	}
	if publish {
		if strings.TrimSpace(d.SourceReference) == "" || d.SourceCutoff == "" {
			return fail(400, "Publikasi memerlukan sumber dan cutoff yang telah dikonfirmasi")
		}
		if d.SourceCutoff > time.Now().UTC().Add(7*time.Hour).Format("2006-01-02") {
			return fail(400, "Cutoff publikasi tidak dapat berada di masa depan")
		}
		if kind == "INDICATOR" {
			if d.Code == "" || !d.DefinitionConfirmed || strings.TrimSpace(d.Definition) == "" || strings.TrimSpace(d.Unit) == "" || d.Value == nil && strings.TrimSpace(d.TextValue) == "" {
				return fail(400, "Indikator memerlukan kode, definisi terkonfirmasi, satuan dan nilai hasil verifikasi")
			}
			if d.Target != nil && d.TargetText != "" {
				return fail(400, "Target indikator harus berupa angka atau kategori yang jelas")
			}
			if d.Value != nil && d.Target == nil {
				return fail(400, "Indikator numerik memerlukan target numerik yang jelas")
			}
			if d.TextValue != "" && (d.Target != nil || strings.TrimSpace(d.TargetText) == "") {
				return fail(400, "Indikator kategori memerlukan target kategori; target numerik tidak dapat diberi realisasi teks")
			}
		}
	}
	return nil
}
func (i Input) validate() error {
	if !uuidPattern.MatchString(i.RequestID) || i.Revision < 0 || !validKind(i.Kind) || !validScope(i.Scope) || !validPeriod(i.Year, i.Period) || len(i.SourceKey) > 128 || strings.ContainsRune(i.SourceKey, 0) {
		return fail(400, "Identitas, jenis, cakupan atau periode tidak valid")
	}
	return i.Data.validate(i.Kind, false)
}
func achievement(d Data) *float64 {
	if d.Value == nil || d.Target == nil || *d.Target == 0 || d.TextValue != "" {
		return nil
	}
	v := *d.Value / *d.Target * 100
	return &v
}
