// Package cmc owns the per-version register and append-only status evidence.
package cmc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var identifierPattern = regexp.MustCompile(`^([A-Z][A-Z0-9]{1,15}-[A-Z][A-Z0-9]{0,7}-[A-Z]{2,8}-[A-Z0-9]{8})-([1-9A-Z])$`)
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var statuses = []string{"RMO_SUBMITTED", "TCQS_SUBMITTED", "UNDER_REVIEW", "JCRB_REVIEW", "REVISION_REQUESTED", "PUBLISHED", "WITHDRAWN", "UNKNOWN"}

type Lab struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Field       string `json:"field"`
	Directorate string `json:"directorate"`
	CanEdit     bool   `json:"canEdit"`
}
type Event struct {
	ID               string  `json:"id"`
	Revision         int     `json:"revision"`
	Status           string  `json:"status"`
	Text             string  `json:"text"`
	SetsCurrent      bool    `json:"setsCurrent"`
	OccurredAt       *string `json:"occurredAt"`
	ObservedAsOf     *string `json:"observedAsOf"`
	RecordedAt       string  `json:"recordedAt"`
	VerifiedAt       *string `json:"verifiedAt"`
	Verification     *string `json:"verification"`
	Actor            *string `json:"actor"`
	SourceKind       string  `json:"sourceKind"`
	SourceReference  string  `json:"sourceReference"`
	SourceChecksum   *string `json:"sourceChecksum"`
	Notes            *string `json:"notes"`
	IdentifierBefore *string `json:"identifierBefore"`
	IdentifierAfter  *string `json:"identifierAfter"`
}
type Record struct {
	ID                 string         `json:"id"`
	LaboratoryID       string         `json:"laboratoryId"`
	Title              string         `json:"title"`
	Identifier         *string        `json:"identifier"`
	LocalReference     *string        `json:"localReference"`
	SubmissionKind     string         `json:"submissionKind"`
	SubmissionYear     *int           `json:"submissionYear"`
	SubmittedAt        *string        `json:"submittedAt"`
	SubmissionDateText *string        `json:"submissionDateText"`
	Revision           int            `json:"revision"`
	SourceRowID        *string        `json:"sourceRowId"`
	SourceReference    *string        `json:"sourceReference"`
	Raw                map[string]any `json:"raw"`
	Events             []Event        `json:"events"`
}

func (record Record) current() Event {
	for i := len(record.Events) - 1; i >= 0; i-- {
		if record.Events[i].SetsCurrent {
			return record.Events[i]
		}
	}
	return Event{Status: "UNKNOWN", Text: "Belum diketahui"}
}
func identityParts(code string) (base, version string) {
	parts := identifierPattern.FindStringSubmatch(code)
	if parts != nil {
		return parts[1], parts[2]
	}
	return "", ""
}
func validStatus(status string) bool {
	for _, value := range statuses {
		if status == value {
			return true
		}
	}
	return false
}
func cleanText(value string, max int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= max && !strings.ContainsAny(value, "\x00\r")
}
func validDate(value string) bool {
	if value == "" {
		return true
	}
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Year() >= 1950 && parsed.Year() <= 2100
}

type Input struct {
	LaboratoryID     string `json:"laboratoryId"`
	Title            string `json:"title"`
	Identifier       string `json:"identifier"`
	LocalReference   string `json:"localReference"`
	SubmissionKind   string `json:"submissionKind"`
	SubmissionYear   int    `json:"submissionYear"`
	SubmittedAt      string `json:"submittedAt"`
	ExpectedRevision int    `json:"expectedRevision"`
	RequestID        string `json:"requestId"`
	Status           string `json:"status"`
	StatusText       string `json:"statusText"`
	SetsCurrent      bool   `json:"setsCurrent"`
	OccurredAt       string `json:"occurredAt"`
	ObservedAsOf     string `json:"observedAsOf"`
	SourceReference  string `json:"sourceReference"`
	Notes            string `json:"notes"`
}

func (input Input) validate(create bool) error {
	if !uuidPattern.MatchString(input.RequestID) || !validStatus(input.Status) || !cleanText(input.StatusText, 500) || strings.TrimSpace(input.StatusText) == "" || !cleanText(input.SourceReference, 2000) || strings.TrimSpace(input.SourceReference) == "" || !cleanText(input.Notes, 4000) || !validDate(input.OccurredAt) || !validDate(input.ObservedAsOf) {
		return errors.New("Status, tanggal, referensi bukti, atau kunci permintaan tidak valid")
	}
	if input.Identifier != "" {
		if base, _ := identityParts(input.Identifier); base == "" {
			return errors.New("Gunakan ID CMC lengkap beserta versi yang sah")
		}
	}
	if create {
		if !uuidPattern.MatchString(input.LaboratoryID) || !cleanText(input.Title, 2000) || strings.TrimSpace(input.Title) == "" || !cleanText(input.LocalReference, 256) || input.SubmissionYear < 1950 || input.SubmissionYear > 2100 || !validDate(input.SubmittedAt) {
			return errors.New("Laboratorium, judul, referensi lokal, atau tahun pengajuan tidak valid")
		}
		if input.Identifier == "" && strings.TrimSpace(input.LocalReference) == "" {
			return errors.New("Tanpa ID resmi, nomor referensi pengajuan lokal wajib diisi dan dipakai kembali saat revisi")
		}
		if input.SubmissionKind != "NEW" && input.SubmissionKind != "REVISION" && input.SubmissionKind != "UNKNOWN" {
			return errors.New("Jenis pengajuan tidak valid")
		}
		if input.SubmittedAt != "" && !strings.HasPrefix(input.SubmittedAt, strings.TrimSpace(jsonNumber(input.SubmissionYear))+"-") {
			return errors.New("Tahun dan tanggal pengajuan tidak sesuai")
		}
		if _, version := identityParts(input.Identifier); version != "" && version != "1" && input.SubmissionKind == "NEW" {
			return errors.New("Versi lanjutan tidak boleh dicatat sebagai CMC baru")
		}
	} else if input.ExpectedRevision < 1 {
		return errors.New("Revisi catatan wajib disertakan")
	}
	return nil
}
func jsonNumber(value int) string { body, _ := json.Marshal(value); return string(body) }
func requestHash(input Input) string {
	body, _ := json.Marshal(input)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
func nullable(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
