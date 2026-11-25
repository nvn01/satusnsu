package sistu

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var states = []string{"DRAFT", "RECORDED", "ARCHIVED"}
var kinds = []string{"TEMPLATE", "RECORD", "REFERENCE", "REPORT", "APPROVAL"}
var conditions = []string{"", "ACTIVE", "OUT_OF_SERVICE", "UNDER_MAINTENANCE", "CALIBRATION_DUE", "RETIRED"}

type Lab struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Directorate string `json:"directorate"`
	CanEdit     bool   `json:"canEdit"`
}
type Mutation struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
	Replayed bool   `json:"replayed"`
}
type Common struct {
	LaboratoryID string `json:"laboratoryId"`
	Revision     int    `json:"revision"`
	RequestID    string `json:"requestId"`
}
type AssetInput struct {
	Common
	AssetCode    string   `json:"assetCode"`
	Name         string   `json:"name"`
	Manufacturer string   `json:"manufacturer"`
	Model        string   `json:"model"`
	Serial       string   `json:"serial"`
	Category     string   `json:"category"`
	Range        string   `json:"range"`
	Unit         string   `json:"unit"`
	Location     string   `json:"location"`
	Condition    string   `json:"condition"`
	State        string   `json:"state"`
	Fields       []string `json:"fields"`
	Source       string   `json:"source"`
	Notes        string   `json:"notes"`
}
type CalibrationInput struct {
	Function        string `json:"function"`
	CalibrationType string `json:"calibrationType,omitempty"`
	Common
	CalibratedAt   string `json:"calibratedAt"`
	CalibratedYear int    `json:"calibratedYear"`
	DueAt          string `json:"dueAt"`
	DueYear        int    `json:"dueYear"`
	DueText        string `json:"dueText"`
	Certificate    string `json:"certificate"`
	Provider       string `json:"provider"`
	Result         string `json:"result"`
	Source         string `json:"source"`
	Notes          string `json:"notes"`
}
type DocumentInput struct {
	Common
	Title        string   `json:"title"`
	Code         string   `json:"code"`
	Kind         string   `json:"kind"`
	State        string   `json:"state"`
	Fields       []string `json:"fields"`
	Notes        string   `json:"notes"`
	VersionLabel string   `json:"versionLabel"`
	IssuedAt     string   `json:"issuedAt"`
	IssuedYear   int      `json:"issuedYear"`
	SourceURL    string   `json:"sourceUrl"`
	Source       string   `json:"source"`
	FileName     string   `json:"fileName"`
	Content      []byte   `json:"content,omitempty"`
	AssetID      string   `json:"assetId"`
}
type LinkInput struct {
	Common
	DocumentID string `json:"documentId"`
}
type Calibration struct {
	Function        string `json:"function"`
	CalibrationType string `json:"calibrationType"`
	ID              string `json:"id"`
	CalibratedAt    string `json:"calibratedAt"`
	CalibratedYear  int    `json:"calibratedYear"`
	DueAt           string `json:"dueAt"`
	DueYear         int    `json:"dueYear"`
	DueText         string `json:"dueText"`
	Certificate     string `json:"certificate"`
	Provider        string `json:"provider"`
	Result          string `json:"result"`
	Source          string `json:"source"`
	Notes           string `json:"notes"`
	RecordedAt      string `json:"recordedAt"`
}
type Asset struct {
	Schedules          []Calibration `json:"schedules"`
	SourceScheduleText string        `json:"sourceScheduleText"`
	ID                 string        `json:"id"`
	LaboratoryID       string        `json:"laboratoryId"`
	LabName            string        `json:"labName"`
	AssetCode          string        `json:"assetCode"`
	Name               string        `json:"name"`
	Manufacturer       string        `json:"manufacturer"`
	Model              string        `json:"model"`
	Serial             string        `json:"serial"`
	Category           string        `json:"category"`
	Range              string        `json:"range"`
	Unit               string        `json:"unit"`
	Location           string        `json:"location"`
	Condition          string        `json:"condition"`
	State              string        `json:"state"`
	Revision           int           `json:"revision"`
	Fields             []string      `json:"fields"`
	Source             string        `json:"source"`
	Notes              string        `json:"notes"`
	UpdatedAt          string        `json:"updatedAt"`
	Latest             *Calibration  `json:"latest"`
}
type Document struct {
	ID           string   `json:"id"`
	LaboratoryID string   `json:"laboratoryId"`
	LabName      string   `json:"labName"`
	Title        string   `json:"title"`
	Code         string   `json:"code"`
	Kind         string   `json:"kind"`
	State        string   `json:"state"`
	Revision     int      `json:"revision"`
	Fields       []string `json:"fields"`
	Notes        string   `json:"notes"`
	UpdatedAt    string   `json:"updatedAt"`
	Latest       *Version `json:"latest"`
	AssetCount   int      `json:"assetCount"`
}
type Version struct {
	ID         string `json:"id"`
	Sequence   int    `json:"sequence"`
	Label      string `json:"label"`
	IssuedAt   string `json:"issuedAt"`
	IssuedYear int    `json:"issuedYear"`
	SourceURL  string `json:"sourceUrl"`
	Source     string `json:"source"`
	Checksum   string `json:"checksum"`
	FileName   string `json:"fileName"`
	HasFile    bool   `json:"hasFile"`
	RecordedAt string `json:"recordedAt"`
}
type Event struct {
	ID         string          `json:"id"`
	Revision   int             `json:"revision"`
	Kind       string          `json:"kind"`
	Actor      string          `json:"actor"`
	RecordedAt string          `json:"recordedAt"`
	Snapshot   json.RawMessage `json:"snapshot"`
}

func (c Common) validate() error {
	if !uuidPattern.MatchString(c.LaboratoryID) || !uuidPattern.MatchString(c.RequestID) || c.Revision < 0 {
		return fail(400, "Identitas lab atau revisi tidak valid")
	}
	return nil
}
func text(value string, max int, required bool) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= max && (!required || strings.TrimSpace(value) != "")
}
func fieldsValid(fields []string) bool {
	if len(fields) > 12 {
		return false
	}
	seen := map[string]bool{}
	for _, v := range fields {
		if !text(v, 80, true) || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}
func dateValid(value string, year int) bool {
	if year != 0 && (year < 1900 || year > 2200 || value != "") {
		return false
	}
	if value != "" {
		t, e := time.Parse("2006-01-02", value)
		return e == nil && t.Format("2006-01-02") == value && t.Year() >= 1900 && t.Year() <= 2200
	}
	return true
}
func (v *AssetInput) validate() error {
	v.Name = strings.TrimSpace(v.Name)
	v.Serial = strings.TrimSpace(v.Serial)
	v.AssetCode = strings.TrimSpace(v.AssetCode)
	if !text(v.Category, 128, false) || !text(v.Unit, 64, false) {
		return fail(400, "Kategori atau satuan alat terlalu panjang")
	}
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !text(v.Name, 240, true) || !text(v.AssetCode, 64, false) || !slices.Contains(states, v.State) || !slices.Contains(conditions, v.Condition) || !fieldsValid(v.Fields) {
		return fail(400, "Nama, status atau lingkup alat belum sesuai")
	}
	for _, s := range []string{v.Manufacturer, v.Model, v.Serial, v.Category, v.Range, v.Location, v.Unit} {
		if !text(s, 240, false) {
			return fail(400, "Identitas atau spesifikasi alat terlalu panjang")
		}
	}
	if !text(v.Source, 2000, v.State == "RECORDED") || !text(v.Notes, 4000, v.State == "ARCHIVED") {
		return fail(400, "Sertakan sumber rekaman atau alasan pengarsipan")
	}
	return nil
}
func (v CalibrationInput) validate() error {
	if !slices.Contains([]string{"", "UNKNOWN", "INTERNAL", "EXTERNAL"}, v.CalibrationType) {
		return fail(400, "Jenis kalibrasi harus internal, eksternal, atau belum diketahui")
	}
	if !text(v.Function, 240, false) {
		return fail(400, "Fungsi kalibrasi terlalu panjang")
	}
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !dateValid(v.CalibratedAt, v.CalibratedYear) || !dateValid(v.DueAt, v.DueYear) {
		return fail(400, "Pilih tanggal lengkap atau tahun saja sesuai sumber")
	}
	if !text(v.Source, 2000, true) || !text(v.Certificate, 240, false) || !text(v.Provider, 240, false) || !text(v.DueText, 240, false) || !text(v.Result, 4000, false) || !text(v.Notes, 4000, false) {
		return fail(400, "Sumber atau isian kalibrasi belum sesuai")
	}
	if v.CalibratedAt == "" && v.CalibratedYear == 0 && strings.TrimSpace(v.Certificate) == "" {
		return fail(400, "Isi tanggal/tahun kalibrasi atau nomor sertifikat yang diketahui")
	}
	return nil
}
func sourceURLValid(value string) bool {
	if value == "" {
		return true
	}
	u, e := url.Parse(value)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && text(value, 2000, false)
}
func (v *DocumentInput) validate(evidence bool) error {
	v.Title = strings.TrimSpace(v.Title)
	v.Code = strings.TrimSpace(v.Code)
	v.FileName = strings.TrimSpace(v.FileName)
	v.SourceURL = strings.TrimSpace(v.SourceURL)
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !text(v.Title, 240, true) || !text(v.Code, 120, false) || !slices.Contains(kinds, v.Kind) || !slices.Contains(states, v.State) || !fieldsValid(v.Fields) || !text(v.Notes, 4000, v.State == "ARCHIVED") {
		return fail(400, "Judul, jenis atau status dokumen belum sesuai")
	}
	if !dateValid(v.IssuedAt, v.IssuedYear) || !text(v.VersionLabel, 120, false) || !text(v.Source, 2000, evidence) || !sourceURLValid(v.SourceURL) {
		return fail(400, "Tanggal, versi atau sumber dokumen belum sesuai")
	}
	if v.AssetID != "" && !uuidPattern.MatchString(v.AssetID) {
		return fail(400, "Identitas alat tidak valid")
	}
	if evidence && len(v.Content) == 0 && v.SourceURL == "" {
		return fail(400, "Unggah berkas atau cantumkan tautan sumber HTTPS")
	}
	if len(v.Content) > 0 {
		if _, err := fileType(v.FileName, v.Content); err != nil {
			return err
		}
	}
	return nil
}
func fileType(name string, data []byte) (string, error) {
	return fileTypeWithLimit(name, data, 8*1024*1024)
}
func fileTypeWithLimit(name string, data []byte, limit int) (string, error) {
	if len(data) == 0 || len(data) > limit || !text(name, 180, true) || strings.ContainsAny(name, "/\\\r\n") {
		return "", fail(400, fmt.Sprintf("Berkas harus bernama jelas dan berukuran paling banyak %d MB", limit/(1024*1024)))
	}
	ext := strings.ToLower(filepath.Ext(name))
	mime := ""
	switch ext {
	case ".pdf":
		if bytes.HasPrefix(data, []byte("%PDF-")) {
			mime = "application/pdf"
		}
	case ".png":
		if http.DetectContentType(data) == "image/png" {
			mime = "image/png"
		}
	case ".jpg", ".jpeg":
		if http.DetectContentType(data) == "image/jpeg" {
			mime = "image/jpeg"
		}
	case ".doc", ".xls":
		if bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
			mime = map[string]string{".doc": "application/msword", ".xls": "application/vnd.ms-excel"}[ext]
		}
	case ".docx", ".xlsx":
		reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err == nil {
			expected := map[string]string{".docx": "word/document.xml", ".xlsx": "xl/workbook.xml"}[ext]
			found, types := false, false
			for _, f := range reader.File {
				if f.Name == expected {
					found = true
				}
				if f.Name == "[Content_Types].xml" {
					types = true
				}
			}
			if found && types {
				mime = map[string]string{".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}[ext]
			}
		}
	}
	if mime == "" {
		return "", fail(400, "Format berkas belum didukung atau isinya tidak cocok dengan nama. Gunakan PDF, gambar, Word atau Excel; format teknis dapat ditautkan dari sumber.")
	}
	return mime, nil
}
func nullable(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
func yearValue(value int) any {
	if value == 0 {
		return nil
	}
	return value
}
func requestHash(path string, input any) string {
	raw, _ := json.Marshal(input)
	sum := sha256.Sum256(append([]byte(path+"\n"), raw...))
	return hex.EncodeToString(sum[:])
}
func checksum(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func describeDate(date string, year int) string {
	if date != "" {
		return date
	}
	if year != 0 {
		return fmt.Sprint(year)
	}
	return "Belum tercatat"
}
