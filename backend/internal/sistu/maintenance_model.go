package sistu

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The record can concern a facility or several devices. Linking an individual
// asset is optional; an import never manufactures an asset to satisfy a FK.
type maintenanceData struct {
	Name                string                `json:"name"`
	AssetID             string                `json:"assetId"`
	Year                int                   `json:"year"`
	At                  string                `json:"at"`
	Period              string                `json:"period"`
	DueAt               string                `json:"dueAt"`
	DueYear             int                   `json:"dueYear"`
	Manufacturer        string                `json:"manufacturer"`
	Specification       string                `json:"specification"`
	Provider            string                `json:"provider"`
	State               string                `json:"state"`
	CostKind            string                `json:"costKind"`
	CostRupiah          *int64                `json:"costRupiah"`
	CurrencyText        string                `json:"currencyText"`
	ForeignFeeText      string                `json:"foreignFeeText"`
	Source              string                `json:"source"`
	SourceChecksum      string                `json:"sourceChecksum"`
	SourceSheet         string                `json:"sourceSheet"`
	SourceRow           int                   `json:"sourceRow"`
	Notes               string                `json:"notes"`
	Recalibration       *recalibrationDetails `json:"recalibration,omitempty"`
	ExternalCalibration *externalCalibration  `json:"externalCalibration,omitempty"`
}

type recalibrationDetails struct {
	Month         int                   `json:"month,omitempty"`
	Serial        string                `json:"serial,omitempty"`
	IntervalYears int                   `json:"intervalYears,omitempty"`
	Members       []recalibrationMember `json:"members,omitempty"`
	Source        *recalibrationSource  `json:"source,omitempty"`
}

type recalibrationMember struct {
	AssetID          string `json:"assetId,omitempty"`
	Name             string `json:"name"`
	Specification    string `json:"specification,omitempty"`
	Manufacturer     string `json:"manufacturer,omitempty"`
	Serial           string `json:"serial,omitempty"`
	IntervalYears    int    `json:"intervalYears,omitempty"`
	Provider         string `json:"provider,omitempty"`
	assetIDSpecified bool
}

func (v *recalibrationMember) UnmarshalJSON(raw []byte) error {
	type member recalibrationMember
	var value member
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	*v = recalibrationMember(value)
	_, v.assetIDSpecified = fields["assetId"]
	return nil
}

func (v recalibrationMember) MarshalJSON() ([]byte, error) {
	type member recalibrationMember
	if v.AssetID == "" && v.assetIDSpecified {
		// Omission preserves a prior mapping; explicit empty unlinks it. Keep
		// this distinction in request hashes and immutable version JSON too.
		return json.Marshal(struct {
			member
			AssetID string `json:"assetId"`
		}{member: member(v), AssetID: ""})
	}
	return json.Marshal(member(v))
}

type recalibrationSource struct {
	Workbook string `json:"workbook"`
	Cell     string `json:"cell"`
	Range    string `json:"range,omitempty"`
	Status   string `json:"status,omitempty"`
	Fill     string `json:"fill,omitempty"`
	Value    string `json:"value,omitempty"`
	Formula  string `json:"formula,omitempty"`
	Note     string `json:"note,omitempty"`
}
type maintenanceInput struct {
	Common
	Kind      string          `json:"kind"`
	SourceKey string          `json:"sourceKey"`
	Reason    string          `json:"reason"`
	Data      maintenanceData `json:"data"`
}
type maintenanceRecord struct {
	ID               string                        `json:"id"`
	VersionID        string                        `json:"versionId"`
	LaboratoryID     string                        `json:"laboratoryId"`
	LabName          string                        `json:"labName"`
	Kind             string                        `json:"kind"`
	SourceKey        string                        `json:"sourceKey"`
	Revision         int                           `json:"revision"`
	Data             maintenanceData               `json:"data"`
	RecordedAt       string                        `json:"recordedAt"`
	Hash             string                        `json:"hash"`
	WorkflowEvidence []externalCalibrationEvidence `json:"workflowEvidence,omitempty"`
	Completion       *recalibrationCompletion       `json:"completion"`
}

func (v maintenanceData) validate(kind string) error {
	if v.ExternalCalibration != nil {
		if kind != "RECALIBRATION_PLAN" {
			return fail(400, "Proses kalibrasi eksternal hanya berlaku untuk rencana rekalibrasi")
		}
		if err := v.ExternalCalibration.validate(); err != nil {
			return err
		}
	}
	if !slices.Contains([]string{"MAINTENANCE", "RECALIBRATION_PLAN"}, kind) || !text(v.Name, 500, true) || !validDocumentID(v.AssetID) || !dateValid(v.At, 0) || !dateValid(v.DueAt, v.DueYear) || (v.Year != 0 && (v.Year < 1900 || v.Year > 2200)) {
		return fail(400, "Nama, jenis atau periode rekaman belum sesuai sumber")
	}
	if !slices.Contains([]string{"PLANNED", "REPORTED", "IN_PROGRESS", "COMPLETED", "CANCELLED", "ARCHIVED"}, v.State) || !slices.Contains([]string{"ESTIMATE", "REALIZATION", "UNKNOWN"}, v.CostKind) || v.CostRupiah != nil && (*v.CostRupiah < 0 || *v.CostRupiah > 1000000000000000) {
		return fail(400, "Status atau jenis biaya belum sesuai")
	}
	if !text(v.Source, 2000, true) || !text(v.Notes, 6000, v.State == "ARCHIVED" || v.State == "CANCELLED") {
		return fail(400, "Sumber atau catatan perubahan wajib dicantumkan")
	}
	if v.SourceChecksum != "" && !maintenanceChecksumPattern.MatchString(v.SourceChecksum) || !text(v.SourceSheet, 240, false) || v.SourceRow < 0 || v.SourceRow > 2000 {
		return fail(400, "Identitas berkas atau sel sumber tidak valid")
	}
	for _, s := range []string{v.Period, v.Manufacturer, v.Specification, v.Provider, v.CurrencyText, v.ForeignFeeText} {
		if !text(s, 2000, false) {
			return fail(400, "Rincian sumber terlalu panjang")
		}
	}
	if d := v.Recalibration; d != nil {
		if kind != "RECALIBRATION_PLAN" || d.Month < 0 || d.Month > 12 || d.Month != 0 && v.DueYear == 0 {
			return fail(400, "Bulan jadwal memerlukan tahun dan hanya berlaku untuk rencana rekalibrasi")
		}
		if d.IntervalYears < 0 || d.IntervalYears > 100 || !text(d.Serial, 2000, false) || len(d.Members) > 100 || len(d.Members) == 1 || len(d.Members) > 0 && v.AssetID != "" {
			return fail(400, "Nomor seri, interval, atau kelompok alat tidak valid")
		}
		for _, member := range d.Members {
			if !validDocumentID(member.AssetID) || !text(member.Name, 500, true) || !text(member.Serial, 2000, false) || !text(member.Specification, 2000, false) || !text(member.Manufacturer, 2000, false) || !text(member.Provider, 2000, false) || member.IntervalYears < 0 || member.IntervalYears > 100 {
				return fail(400, "Rincian anggota kelompok alat tidak valid")
			}
		}
		if s := d.Source; s != nil {
			if v.SourceChecksum == "" || v.SourceSheet == "" || v.SourceRow == 0 || !text(s.Workbook, 240, true) || !text(s.Cell, 16, true) || !text(s.Range, 33, false) || !text(s.Status, 80, false) || !text(s.Fill, 8, false) || !text(s.Value, 2000, false) || !text(s.Formula, 2000, false) || !text(s.Note, 6000, false) {
				return fail(400, "Provenans sel jadwal tidak lengkap")
			}
		}
	}
	return nil
}
func (v maintenanceInput) validate() error {
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !text(v.SourceKey, 500, true) || !text(v.Reason, 2000, true) {
		return fail(400, "Identitas sumber dan alasan tinjauan diperlukan")
	}
	return v.Data.validate(v.Kind)
}
func maintenanceBusinessHash(v maintenanceData) string {
	v.Source = ""
	v.SourceChecksum = ""
	v.SourceSheet = ""
	v.SourceRow = 0
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func maintenanceSourceKey(kind, lab string, v maintenanceData) string {
	normal := func(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }
	s := sha256.Sum256([]byte(strings.Join([]string{kind, lab, strconv.Itoa(v.Year), normal(v.Name), normal(v.Manufacturer), normal(v.Specification)}, "\x1f")))
	return "source:" + hex.EncodeToString(s[:])
}

var maintenanceYear = regexp.MustCompile(`\b(19\d{2}|20\d{2}|21\d{2})\b`)
var maintenanceChecksumPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var maintenanceAmountPattern = regexp.MustCompile(`^(?:\d+|\d{1,3}(?:\.\d{3})+|\d{1,3}(?:,\d{3})+)$`)

func maintenanceSourceYear(s string) int {
	n, _ := strconv.Atoi(maintenanceYear.FindString(s))
	return n
}
func maintenanceRupiah(s string) *int64 {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "=") {
		return nil
	}
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(s, "Rp."), "Rp"))
	s = strings.TrimSuffix(s, ",-")
	if !maintenanceAmountPattern.MatchString(strings.TrimSpace(s)) {
		return nil
	}
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", "")
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < 0 {
		return nil
	}
	return &n
}
func maintenanceRequestID(request, key string) string {
	s := sha256.Sum256([]byte(request + "\x1f" + key))
	return fmt.Sprintf("%x-%x-%x-%x-%x", s[:4], s[4:6], s[6:8], s[8:10], s[10:16])
}
