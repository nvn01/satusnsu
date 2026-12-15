// Package subscope projects the same laboratory-owned classifications into
// Sistu, director analytics and workbooks. It never grants operational access.
package subscope

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

var ErrInvalidSelection = errors.New("Sublingkup atau jenis pengukuran tidak termasuk cakupan laboratorium")

type Measurement struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
type Option struct {
	LaboratoryID string        `json:"laboratoryId"`
	Code         string        `json:"code"`
	Name         string        `json:"name"`
	Measurements []Measurement `json:"measurements"`
}
type Selection struct {
	Subscope    string `json:"subscope"`
	Measurement string `json:"measurement"`
}
type Capabilities struct {
	Scopes              int64 `json:"scopes"`
	ScopeDrafts         int64 `json:"scopeDrafts"`
	ScopeProposals      int64 `json:"scopeProposals"`
	ScopeDecisions      int64 `json:"scopeDecisions"`
	Methods             int64 `json:"methods"`
	MethodPrimary       int64 `json:"methodPrimary"`
	MethodReference     int64 `json:"methodReference"`
	Assurance           int64 `json:"assurance"`
	AssurancePass       int64 `json:"assurancePass"`
	AssuranceFail       int64 `json:"assuranceFail"`
	WithReferenceMethod int64 `json:"withReferenceMethod"`
}
type Support struct {
	Assets                 int64 `json:"assets"`
	AssetsUnknownCondition int64 `json:"assetsUnknownCondition"`
	Personnel              int64 `json:"personnel"`
	Documents              int64 `json:"documents"`
	EnvironmentSeries      int64 `json:"environmentSeries"`
	CMC                    int64 `json:"cmc"`
	Quality                int64 `json:"quality"`
	Insitu                 int64 `json:"insitu"`
}
type Services struct {
	Requests              int64    `json:"requests"`
	Certificates          int64    `json:"certificates"`
	PaidBillingIndicative int64    `json:"paidBillingIndicative"`
	DatedCertificates     int64    `json:"datedCertificates"`
	MedianDays            *float64 `json:"medianDays"`
	P90Days               *float64 `json:"p90Days"`
}
type Row struct {
	LaboratoryID   string       `json:"laboratoryId"`
	LaboratoryName string       `json:"laboratoryName"`
	Code           string       `json:"code"`
	Name           string       `json:"name"`
	Capabilities   Capabilities `json:"capabilities"`
	Support        Support      `json:"support"`
	Services       Services     `json:"services"`
	Unassigned     bool         `json:"unassigned"`
}
type Coverage struct {
	Kind       string `json:"kind"`
	Total      int64  `json:"total"`
	Mapped     int64  `json:"mapped"`
	Unmapped   int64  `json:"unmapped"`
	Ambiguous  int64  `json:"ambiguous"`
	Excluded   int64  `json:"excluded"`
	MultiScope int64  `json:"multiScope"`
}
type Monthly struct {
	LaboratoryID string `json:"laboratoryId"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Year         int    `json:"year"`
	Month        int    `json:"month"`
	Requests     int64  `json:"requests"`
	Certificates int64  `json:"certificates"`
}
type Periods struct {
	ServiceBasis       string `json:"serviceBasis"`
	RecordBasis        string `json:"recordBasis"`
	RequestThrough     string `json:"requestThrough"`
	CertificateThrough string `json:"certificateThrough"`
	SourceCutoff       string `json:"sourceCutoff"`
	ObservedAt         string `json:"observedAt"`
	TATBasis           string `json:"tatBasis"`
}
type Summary struct {
	Options        []Option   `json:"options"`
	Selected       Selection  `json:"selected"`
	SelectedYears  []int      `json:"selectedYears"`
	MappingVersion string     `json:"mappingVersion"`
	Rows           []Row      `json:"rows"`
	Coverage       []Coverage `json:"coverage"`
	Monthly        []Monthly  `json:"monthly"`
	Periods        Periods    `json:"periods"`
	Notes          []string   `json:"notes"`
}

func Empty() Summary {
	return Summary{Options: []Option{}, Rows: []Row{}, Coverage: []Coverage{}, Monthly: []Monthly{}, Notes: []string{}, MappingVersion: "subscope-2026-10-26-v1"}
}

func ValidateSelection(options []Option, s Selection) error {
	if len(s.Subscope) > 64 || len(s.Measurement) > 64 || s.Measurement != "" && s.Subscope == "" {
		return ErrInvalidSelection
	}
	if s.Subscope == "unmapped" && s.Measurement == "" {
		return nil
	}
	if s.Subscope == "" {
		return nil
	}
	for _, o := range options {
		if o.Code == s.Subscope {
			if s.Measurement == "" {
				return nil
			}
			for _, m := range o.Measurements {
				if m.Code == s.Measurement {
					return nil
				}
			}
		}
	}
	return ErrInvalidSelection
}

func recordKind(kind string) string {
	switch strings.ToUpper(kind) {
	case "METHOD", "ASSURANCE", "SCOPE":
		return "CAPABILITY"
	case "INSITU", "IMPROVEMENT", "CORRECTION":
		return "WORK"
	}
	return strings.ToUpper(kind)
}

type Resolver struct {
	Selection Selection
	allowed   map[string]map[string]bool
}

func (r *Resolver) Match(kind, id string) bool {
	if r == nil || r.Selection.Subscope == "" && r.Selection.Measurement == "" {
		return true
	}
	return r.allowed[recordKind(kind)][id]
}
// FilterIDs supplies a nullable SQL array for one record kind. A nil array
// means no selection, while an empty array must match no records.
func (r *Resolver) FilterIDs(kind string) []string {
	if r == nil || r.Selection.Subscope == "" && r.Selection.Measurement == "" {
		return nil
	}
	items := r.allowed[recordKind(kind)]
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	return ids
}

func (r *Resolver) IDs() []string {
	out := []string{}
	seen := map[string]bool{}
	if r == nil {
		return out
	}
	for _, items := range r.allowed {
		for id := range items {
			if !seen[id] {
				out = append(out, id)
				seen[id] = true
			}
		}
	}
	return out
}
