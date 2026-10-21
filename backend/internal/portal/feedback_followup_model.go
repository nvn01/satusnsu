package portal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/nvn01/satusnsu/backend/internal/reportingperiod"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type feedbackProblem struct {
	code    int
	message string
}

func (e feedbackProblem) Error() string           { return e.message }
func feedbackFail(code int, message string) error { return feedbackProblem{code, message} }

type feedbackStatus struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

var feedbackStatuses = []feedbackStatus{
	{Code: "UNTRACKED", Label: "Belum ada catatan tindak lanjut"},
	{Code: "OPEN", Label: "Perlu ditelaah"},
	{Code: "RESPONDED", Label: "Sudah ditanggapi"},
	{Code: "IN_PROGRESS", Label: "Tindakan berjalan"},
	{Code: "DONE", Label: "Tindakan selesai"},
	{Code: "NO_ACTION", Label: "Tidak memerlukan tindakan"},
}

func feedbackStatusLabel(code string) string {
	for _, s := range feedbackStatuses {
		if s.Code == code {
			return s.Label
		}
	}
	return ""
}

type feedbackPerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type feedbackLab struct {
	ID          string `json:"id"`
	Code        string `json:"-"`
	Field       string `json:"field"`
	Name        string `json:"name"`
	Directorate string `json:"directorate"`
	Count       int    `json:"count"`
	Tracked     int    `json:"tracked"`
}
type feedbackSource struct {
	ID    string `json:"sourceId"`
	RowID string `json:"rowId"`
}
type feedbackEvent struct {
	ID         string         `json:"id"`
	Revision   int            `json:"revision"`
	Status     string         `json:"status"`
	Response   string         `json:"response"`
	Action     string         `json:"action"`
	Evidence   string         `json:"evidence"`
	Notes      string         `json:"notes"`
	OccurredOn string         `json:"occurredOn"`
	RecordedAt string         `json:"recordedAt"`
	Actor      feedbackPerson `json:"actor"`
	Assignee   feedbackPerson `json:"assignee"`
}
type feedbackItem struct {
	Key          string           `json:"key"`
	CaseID       string           `json:"-"`
	LabID        string           `json:"-"`
	Lab          string           `json:"lab"`
	Field        string           `json:"field"`
	Directorate  string           `json:"directorate"`
	Year         string           `json:"year"`
	Date         string           `json:"date"`
	Registration string           `json:"registration"`
	Order        string           `json:"order"`
	Comment      string           `json:"comment"`
	Status       string           `json:"status"`
	Revision     int              `json:"revision"`
	Sources      []feedbackSource `json:"sources"`
	Latest       *feedbackEvent   `json:"latest"`
}
type feedbackFilter struct {
	year, field, status, query string
	page                       int
}

func parseFeedbackFilter(q url.Values) (feedbackFilter, error) {
	f := feedbackFilter{year: q.Get("year"), field: q.Get("field"), status: q.Get("status"), query: strings.TrimSpace(q.Get("q")), page: 1}
	if f.year != "" && f.year != "0" {
		_, e := reportingperiod.Parse(f.year)
		if e != nil {
			return f, feedbackFail(400, "Tahun tidak valid")
		}
	} else {
		f.year = ""
	}
	if f.status != "" && feedbackStatusLabel(f.status) == "" {
		return f, feedbackFail(400, "Status tidak valid")
	}
	if len([]rune(f.query)) > 200 {
		return f, feedbackFail(400, "Pencarian maksimal 200 karakter")
	}
	if p := q.Get("page"); p != "" {
		n, e := strconv.Atoi(p)
		if e != nil || n < 1 || n > 100000 {
			return f, feedbackFail(400, "Halaman tidak valid")
		}
		f.page = n
	}
	return f, nil
}
func filterFeedback(items []feedbackItem, f feedbackFilter, includeStatus bool) []feedbackItem {
	result := []feedbackItem{}
	query := strings.ToLower(f.query)
	selection, _ := reportingperiod.Parse(f.year)
	for _, v := range items {
		year, _ := strconv.Atoi(v.Year)
		if !reportingperiod.Contains(selection, year) || f.field != "" && v.Field != f.field || includeStatus && f.status != "" && v.Status != f.status {
			continue
		}
		text := v.Comment + " " + v.Order + " " + v.Lab
		if v.Latest != nil {
			text += " " + v.Latest.Response + " " + v.Latest.Action + " " + v.Latest.Notes + " " + v.Latest.Assignee.Name
		}
		if query != "" && !strings.Contains(strings.ToLower(text), query) {
			continue
		}
		result = append(result, v)
	}
	return result
}

type feedbackInput struct {
	Revision   int    `json:"revision"`
	Status     string `json:"status"`
	Response   string `json:"response"`
	Action     string `json:"action"`
	Evidence   string `json:"evidence"`
	Notes      string `json:"notes"`
	OccurredOn string `json:"occurredOn"`
	AssigneeID string `json:"assigneeId"`
	RequestID  string `json:"requestId"`
}

var feedbackUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var feedbackKeyPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (input *feedbackInput) validate() error {
	input.Response = strings.TrimSpace(input.Response)
	input.Action = strings.TrimSpace(input.Action)
	input.Evidence = strings.TrimSpace(input.Evidence)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.Revision < 0 || input.Status == "UNTRACKED" || feedbackStatusLabel(input.Status) == "" || !feedbackUUID.MatchString(input.AssigneeID) || !feedbackUUID.MatchString(input.RequestID) {
		return feedbackFail(400, "Status, PIC, revisi atau identitas permintaan tidak valid")
	}
	for _, text := range []string{input.Response, input.Action, input.Notes, input.Evidence} {
		if len([]rune(text)) > 4000 || strings.ContainsRune(text, 0) {
			return feedbackFail(400, "Setiap catatan maksimal 4.000 karakter tanpa karakter kosong")
		}
	}
	if input.OccurredOn != "" {
		d, e := time.Parse("2006-01-02", input.OccurredOn)
		if e != nil || d.Format("2006-01-02") != input.OccurredOn || input.OccurredOn > time.Now().UTC().Add(7*time.Hour).Format("2006-01-02") {
			return feedbackFail(400, "Tanggal kejadian harus valid dan tidak di masa depan")
		}
	}
	switch input.Status {
	case "OPEN", "NO_ACTION":
		if input.Notes == "" {
			return feedbackFail(400, "Isi alasan atau catatan telaah")
		}
	case "RESPONDED":
		if input.Response == "" {
			return feedbackFail(400, "Isi tanggapan yang telah diberikan")
		}
	case "IN_PROGRESS", "DONE":
		if input.Action == "" {
			return feedbackFail(400, "Isi tindakan yang dilakukan")
		}
	}
	if input.Status == "DONE" && input.Evidence == "" {
		return feedbackFail(400, "Penyelesaian memerlukan rujukan bukti")
	}
	return nil
}
func feedbackRequestHash(key string, input feedbackInput) string {
	b, _ := json.Marshal(struct {
		Key   string
		Input feedbackInput
	}{key, input})
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func feedbackErrorCode(err error) (int, string) {
	var p feedbackProblem
	if errors.As(err, &p) {
		return p.code, p.message
	}
	return 503, "Masukan dan tindak lanjut belum dapat diproses. Coba lagi."
}
