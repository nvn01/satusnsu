package portal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var coopID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var coopStatuses = map[string][]string{
	"AGREEMENT":      {"MENTION", "PREPARATION", "SIGNED", "ENDED"},
	"REPRESENTATION": {"UNKNOWN", "ACTIVE", "ENDED"},
	"ACTIVITY":       {"PLANNED", "IN_PROGRESS", "COMPLETED", "CANCELLED"},
}

type coopData struct {
	Title         string `json:"title"`
	Partner       string `json:"partner"`
	Area          string `json:"area"`
	Number        string `json:"number"`
	PartnerNumber string `json:"partnerNumber"`
	Organization  string `json:"organization"`
	Committee     string `json:"committee"`
	Person        string `json:"person"`
	SubjectID     string `json:"subjectId"`
	PIC           string `json:"pic"`
	Status        string `json:"status"`
	State         string `json:"state"`
	StartsOn      string `json:"startsOn"`
	EndsOn        string `json:"endsOn"`
	ConfirmedOn   string `json:"confirmedOn"`
	TermMonths    int    `json:"termMonths"`
	Year          int    `json:"year"`
	Source        string `json:"source"`
	Result        string `json:"result"`
	Notes         string `json:"notes"`
}
type coopProof struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Checksum  string `json:"checksum"`
	Reference string `json:"reference"`
}
type coopVersion struct {
	ID         string      `json:"id"`
	Sequence   int         `json:"sequence"`
	ParentID   string      `json:"parentId"`
	Data       coopData    `json:"data"`
	Reason     string      `json:"reason"`
	Actor      string      `json:"actor"`
	RecordedAt string      `json:"recordedAt"`
	Proofs     []coopProof `json:"proofs"`
}
type coopRecord struct {
	ID        string      `json:"id"`
	Kind      string      `json:"kind"`
	Scope     string      `json:"scope"`
	SourceKey string      `json:"sourceKey"`
	Revision  int         `json:"revision"`
	Current   coopVersion `json:"current"`
}
type coopInput struct {
	RequestID string      `json:"requestId"`
	Revision  int         `json:"revision"`
	Kind      string      `json:"kind"`
	Scope     string      `json:"scope"`
	ParentID  string      `json:"parentId"`
	Data      coopData    `json:"data"`
	Reason    string      `json:"reason"`
	Proofs    []coopProof `json:"proofs"`
	SourceKey string      `json:"sourceKey"`
}

func coopContains(values []string, v string) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}
func coopNormalized(v string) string { return strings.ToUpper(strings.Join(strings.Fields(v), " ")) }
func (v coopInput) validate() error {
	fail := func(message string) error { return feedbackFail(400, message) }
	if !coopID.MatchString(v.RequestID) || v.Revision < 0 || !coopContains([]string{"SNSU_MRB", "SNSU_TK", "SNSU"}, v.Scope) || !coopContains(coopStatuses[v.Kind], v.Data.Status) {
		return fail("Jenis, cakupan, status atau identitas permintaan tidak valid")
	}
	if !coopContains([]string{"DRAFT", "RECORDED", "ARCHIVED"}, v.Data.State) {
		return fail("Status pencatatan tidak valid")
	}
	if strings.TrimSpace(v.Data.Title) == "" || strings.TrimSpace(v.Data.Source) == "" || strings.TrimSpace(v.Reason) == "" {
		return fail("Isi judul, sumber dan alasan pencatatan")
	}
	if len([]rune(v.identityKey(v.RequestID))) > 1200 {
		return fail("Identitas perjanjian atau keanggotaan terlalu panjang")
	}
	if len(v.SourceKey) > 240 || strings.ContainsRune(v.SourceKey, 0) {
		return fail("Identitas sumber tidak valid")
	}
	raw, _ := json.Marshal(v.Data)
	if len(raw) > 30000 || len(v.Reason) > 4000 || len(v.Proofs) > 15 {
		return fail("Isian terlalu panjang atau bukti terlalu banyak")
	}
	for _, s := range []string{v.Data.Title, v.Data.Partner, v.Data.Number, v.Data.PartnerNumber, v.Data.Organization, v.Data.Committee, v.Data.Person, v.Data.SubjectID, v.Data.PIC, v.Data.Source, v.Data.Result, v.Data.Notes, v.Reason} {
		if strings.ContainsRune(s, 0) || len([]rune(s)) > 4000 {
			return fail("Isian memuat karakter atau panjang yang tidak valid")
		}
	}
	if v.Data.Year != 0 && (v.Data.Year < 1900 || v.Data.Year > 2100) || v.Data.TermMonths < 0 || v.Data.TermMonths > 1200 {
		return fail("Tahun atau jangka waktu tidak valid")
	}
	for _, s := range []string{v.Data.StartsOn, v.Data.EndsOn, v.Data.ConfirmedOn} {
		if s != "" {
			d, e := time.Parse("2006-01-02", s)
			if e != nil || d.Format("2006-01-02") != s {
				return fail("Tanggal harus lengkap dan valid")
			}
		}
	}
	if v.Data.ConfirmedOn > time.Now().UTC().Add(7*time.Hour).Format("2006-01-02") {
		return fail("Tanggal konfirmasi tidak dapat berada di masa depan")
	}
	if v.Data.StartsOn != "" && v.Data.EndsOn != "" && v.Data.EndsOn < v.Data.StartsOn {
		return fail("Tanggal akhir mendahului tanggal awal")
	}
	if v.ParentID != "" && (!coopID.MatchString(v.ParentID) || v.Kind != "ACTIVITY") {
		return fail("Induk kegiatan tidak valid")
	}
	seen := map[string]bool{}
	for _, p := range v.Proofs {
		if !coopID.MatchString(p.ID) || strings.TrimSpace(p.Reference) == "" || strings.ContainsRune(p.Reference, 0) || len(p.Reference) > 2000 || seen[p.ID] {
			return fail("Bukti harus unik dan mempunyai rujukan halaman/sel")
		}
		seen[p.ID] = true
	}
	switch v.Kind {
	case "AGREEMENT":
		if strings.TrimSpace(v.Data.Partner) == "" || !coopContains([]string{"NATIONAL", "INTERNATIONAL"}, v.Data.Area) {
			return fail("Isi mitra dan jenis kerja sama")
		}
		if v.Data.Status == "SIGNED" && (strings.TrimSpace(v.Data.Number) == "" || v.Data.StartsOn == "" || len(v.Proofs) == 0) {
			return fail("Dokumen ditandatangani memerlukan nomor, tanggal dan bukti")
		}
		if v.Data.TermMonths > 0 && v.Data.StartsOn == "" {
			return fail("Jangka waktu memerlukan tanggal awal")
		}
	case "REPRESENTATION":
		if strings.TrimSpace(v.Data.Person) == "" || strings.TrimSpace(v.Data.Organization) == "" || strings.TrimSpace(v.Data.Committee) == "" || v.Data.SubjectID != "" && !coopID.MatchString(v.Data.SubjectID) {
			return fail("Isi orang, organisasi, komite/peran dan identitas orang yang valid")
		}
		if v.Data.Status == "ACTIVE" && (len(v.Proofs) == 0 || v.Data.ConfirmedOn == "") {
			return fail("Status aktif memerlukan tanggal konfirmasi dan bukti")
		}
	case "ACTIVITY":
		if v.Data.Status == "COMPLETED" && (strings.TrimSpace(v.Data.PIC) == "" || strings.TrimSpace(v.Data.Result) == "" || v.Data.EndsOn == "" || len(v.Proofs) == 0) {
			return fail("Kegiatan selesai memerlukan PIC, hasil, tanggal selesai dan bukti")
		}
		if v.Data.Status == "COMPLETED" && v.Data.EndsOn > time.Now().UTC().Add(7*time.Hour).Format("2006-01-02") {
			return fail("Tanggal selesai tidak dapat berada di masa depan")
		}
	}
	return nil
}
func (v coopInput) identityKey(id string) string {
	switch v.Kind {
	case "AGREEMENT":
		if v.Data.Number != "" {
			return "number:" + coopNormalized(v.Data.Number)
		}
		return "mention:" + coopNormalized(v.Data.Partner)
	case "REPRESENTATION":
		return v.Data.SubjectID + ":" + coopNormalized(v.Data.Organization) + ":" + coopNormalized(v.Data.Committee)
	default:
		return "activity:" + id
	}
}
func (v coopInput) hash(id string) string {
	raw, _ := json.Marshal(struct {
		ID    string
		Input coopInput
	}{id, v})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func coopError(w http.ResponseWriter, err error) {
	code, message := 500, "Data kerja sama belum dapat diproses"
	var problem feedbackProblem
	if errors.As(err, &problem) {
		code, message = problem.code, problem.message
	}
	writeJSON(w, code, map[string]string{"error": message})
}
func coopProblem(code int, message string) error { return feedbackFail(code, message) }
func coopYear(v coopRecord) int {
	if v.Current.Data.Year != 0 {
		return v.Current.Data.Year
	}
	s := v.Current.Data.StartsOn
	if len(s) >= 4 {
		var y int
		_, _ = fmt.Sscanf(s[:4], "%d", &y)
		return y
	}
	return 0
}
