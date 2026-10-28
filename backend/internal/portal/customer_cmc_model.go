package portal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var customerCMCID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var customerCMCHash = regexp.MustCompile(`^[a-f0-9]{64}$`)

type customerCMCChecks struct {
	Parameter   bool `json:"parameter"`
	Range       bool `json:"range"`
	Unit        bool `json:"unit"`
	Conditions  bool `json:"conditions"`
	Uncertainty bool `json:"uncertainty"`
	Validity    bool `json:"validity"`
}
type customerCMCReview struct {
	RequestID     string            `json:"requestId"`
	ServiceID     string            `json:"serviceId"`
	Revision      int               `json:"revision"`
	Category      string            `json:"category"`
	CMCIdentifier string            `json:"cmcIdentifier"`
	ServiceHash   string            `json:"serviceHash"`
	CMCHash       string            `json:"cmcHash"`
	CatalogHash   string            `json:"catalogHash"`
	Parameter     string            `json:"parameter"`
	Lower         *float64          `json:"lower"`
	Upper         *float64          `json:"upper"`
	Unit          string            `json:"unit"`
	Conditions    string            `json:"conditions"`
	Uncertainty   string            `json:"uncertainty"`
	Source        string            `json:"source"`
	Reason        string            `json:"reason"`
	Checks        customerCMCChecks `json:"checks"`
}

func (v customerCMCReview) validate() error {
	bad := errors.New("Isian tinjauan CMC belum lengkap atau tidak valid")
	if !customerCMCID.MatchString(v.RequestID) || !customerCMCID.MatchString(v.ServiceID) || v.Revision < 0 || !slices.Contains([]string{"VERIFIED", "PARTIAL", "INSUFFICIENT", "CONFIRMED_GAP"}, v.Category) || !customerCMCHash.MatchString(v.ServiceHash) || !customerCMCHash.MatchString(v.CatalogHash) {
		return bad
	}
	for _, s := range []string{v.Parameter, v.Unit, v.Conditions, v.Uncertainty, v.Source, v.Reason, v.CMCIdentifier} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) || len(s) > 4000 {
			return bad
		}
	}
	if strings.TrimSpace(v.Reason) == "" || strings.TrimSpace(v.Source) == "" {
		return bad
	}
	for _, n := range []*float64{v.Lower, v.Upper} {
		if n != nil && (math.IsNaN(*n) || math.IsInf(*n, 0) || math.Abs(*n) > 1e30) {
			return bad
		}
	}
	if v.Lower != nil && v.Upper != nil && *v.Lower > *v.Upper {
		return bad
	}
	if v.CMCIdentifier != "" && !customerCMCHash.MatchString(v.CMCHash) {
		return bad
	}
	if v.Category == "VERIFIED" || v.Category == "PARTIAL" {
		if v.CMCIdentifier == "" || strings.TrimSpace(v.Parameter) == "" || strings.TrimSpace(v.Unit) == "" {
			return bad
		}
	}
	if v.Category == "VERIFIED" && (!v.Checks.Parameter || !v.Checks.Range || !v.Checks.Unit || !v.Checks.Conditions || !v.Checks.Uncertainty || !v.Checks.Validity || v.Lower == nil || v.Upper == nil || strings.TrimSpace(v.Conditions) == "" || strings.TrimSpace(v.Uncertainty) == "") {
		return bad
	}
	return nil
}
func customerCMCFingerprint(v any) string {
	raw, _ := json.Marshal(v)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func customerCMCStatus(category, savedService, currentService, savedCMC, currentCMC string, published bool) string {
	if category == "" {
		return "UNREVIEWED"
	}
	if savedService != currentService || savedCMC != "" && (savedCMC != currentCMC || !published) {
		return "STALE"
	}
	return category
}
