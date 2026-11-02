package manualup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Data struct {
	SourceYear        int    `json:"sourceYear"`
	OrderNumber       string `json:"orderNumber"`
	Scheme            string `json:"scheme"`
	Customer          string `json:"customer"`
	CustomerKind      string `json:"customerKind"`
	RegisteredAt      string `json:"registeredAt"`
	CertificateNumber string `json:"certificateNumber"`
	AuthorizedAt      string `json:"authorizedAt"`
	BilledRupiah      *int64 `json:"billedRupiah"`
	PaidAt            string `json:"paidAt"`
	SourceReference   string `json:"sourceReference"`
	SourceURL         string `json:"sourceUrl"`
	Notes             string `json:"notes"`
	Withdrawn         bool   `json:"withdrawn"`
}
type Input struct {
	RequestID    string `json:"requestId"`
	Revision     int    `json:"revision"`
	LaboratoryID string `json:"laboratoryId"`
	SourceKey    string `json:"sourceKey"`
	Data         Data   `json:"data"`
}
type ReviewInput struct {
	RequestID string `json:"requestId"`
	Revision  int    `json:"revision"`
	Decision  string `json:"decision"`
	Note      string `json:"note"`
}
type Laboratory struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Directorate string `json:"directorate"`
	CanEdit     bool   `json:"canEdit"`
	CanReview   bool   `json:"canReview"`
}
type Conflict struct {
	Source string `json:"source"`
	ID     string `json:"id"`
	Reason string `json:"reason"`
}
type Record struct {
	ID                string `json:"id"`
	LaboratoryID      string `json:"laboratoryId"`
	Laboratory        string `json:"laboratory"`
	SourceKey         string `json:"sourceKey"`
	Revision          int    `json:"revision"`
	VersionID         string `json:"versionId"`
	ReviewedVersionID string `json:"reviewedVersionId"`
	State             string `json:"state"`
	Data              Data   `json:"data"`
	Conflicts         int    `json:"conflicts"`
	Included          bool   `json:"included"`
	UpdatedAt         string `json:"updatedAt"`
}
type Version struct {
	ID         string `json:"id"`
	Sequence   int    `json:"sequence"`
	Data       Data   `json:"data"`
	State      string `json:"state"`
	Note       string `json:"note"`
	RecordedAt string `json:"recordedAt"`
	ReviewedAt string `json:"reviewedAt"`
}

func hash(value any) string {
	raw, _ := json.Marshal(value)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func normalizedKey(value string) string {
	return strings.ToUpper(strings.Join(strings.Fields(value), " "))
}
func validDate(value string) bool {
	if value == "" {
		return true
	}
	d, e := time.Parse("2006-01-02", value)
	return e == nil && d.Format("2006-01-02") == value && d.Year() >= 1900 && d.Year() <= 2100
}
func validate(in *Input) error {
	in.SourceKey = normalizedKey(in.SourceKey)
	d := &in.Data
	fields := []*string{&d.OrderNumber, &d.Scheme, &d.Customer, &d.CustomerKind, &d.RegisteredAt, &d.CertificateNumber, &d.AuthorizedAt, &d.PaidAt, &d.SourceReference, &d.SourceURL, &d.Notes}
	for _, field := range fields {
		*field = strings.TrimSpace(*field)
	}
	if !uuidPattern.MatchString(in.RequestID) || !uuidPattern.MatchString(in.LaboratoryID) || in.Revision < 0 {
		return fail(400, "Identitas atau revisi rekaman tidak valid")
	}
	if len(in.SourceKey) < 1 || len(in.SourceKey) > 160 || len(d.Scheme) < 2 || len(d.Scheme) > 500 || len(d.SourceReference) < 3 || len(d.SourceReference) > 2000 {
		return fail(400, "Isi identitas sumber, skema UP dan referensi sumber")
	}
	if d.SourceYear < 2000 || d.SourceYear > 2100 {
		return fail(400, "Tahun pencatatan tidak valid")
	}
	if len(d.OrderNumber) > 128 || len(d.CertificateNumber) > 128 || len(d.Customer) > 500 || len(d.Notes) > 4000 {
		return fail(400, "Isian melebihi panjang yang diperbolehkan")
	}
	if d.OrderNumber == "" && d.CertificateNumber == "" {
		return fail(400, "Isi nomor order atau nomor sertifikat individual; rekap bulanan bukan transaksi UP")
	}
	if d.CustomerKind != "INTERNAL" && d.CustomerKind != "EXTERNAL" && d.CustomerKind != "UNKNOWN" {
		return fail(400, "Jenis pelanggan tidak valid")
	}
	for _, date := range []string{d.RegisteredAt, d.AuthorizedAt, d.PaidAt} {
		if !validDate(date) {
			return fail(400, "Gunakan tanggal sumber lengkap atau biarkan kosong bila belum diketahui")
		}
	}
	if d.AuthorizedAt != "" && d.CertificateNumber == "" {
		return fail(400, "Tanggal pengesahan memerlukan nomor sertifikat sumber")
	}
	if d.RegisteredAt != "" && d.AuthorizedAt != "" && d.AuthorizedAt < d.RegisteredAt {
		return fail(400, "Tanggal pengesahan sebelum tanggal pendaftaran; periksa sumber")
	}
	if d.BilledRupiah != nil && (*d.BilledRupiah < 0 || float64(*d.BilledRupiah) > math.Pow(2, 53)-1) {
		return fail(400, "Nilai tagihan tidak valid")
	}
	if d.SourceURL != "" {
		u, e := url.Parse(d.SourceURL)
		if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(d.SourceURL) > 2000 {
			return fail(400, "Tautan sumber harus berupa URL https tanpa kredensial")
		}
	}
	if d.Withdrawn && d.Notes == "" {
		return fail(400, "Tuliskan alasan penarikan rekaman")
	}
	return nil
}
