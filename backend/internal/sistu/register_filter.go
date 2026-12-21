package sistu

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

// The register and Excel export must use the same text, state and date rules.
func hasRegisterFilters(query url.Values) bool {
	for _, key := range []string{"q", "field", "state", "due", "kind"} {
		if query.Get(key) != "" {
			return true
		}
	}
	return false
}

type registerFilter struct {
	q, state, field, due, kind string
}

func parseRegisterFilter(r *http.Request, catalog string) (registerFilter, error) {
	q := r.URL.Query()
	f := registerFilter{
		q: strings.TrimSpace(q.Get("q")), state: q.Get("state"), field: q.Get("field"),
		due: q.Get("due"), kind: q.Get("kind"),
	}
	if utf8.RuneCountInString(f.q) > 200 || utf8.RuneCountInString(f.field) > 80 ||
		f.state != "" && !slices.Contains(states, f.state) ||
		catalog == "assets" && !slices.Contains([]string{"", "exact", "year", "unknown"}, f.due) ||
		catalog == "documents" && f.kind != "" && !slices.Contains(kinds, f.kind) {
		return registerFilter{}, fail(400, "Filter tidak valid")
	}
	return f, nil
}

func (f registerFilter) matches(state string, fields []string) bool {
	if f.field != "" && !slices.Contains(fields, f.field) {
		return false
	}
	if f.state != "" {
		return state == f.state
	}
	return state != "ARCHIVED"
}

func (f registerFilter) matchesAsset(v Asset) bool {
	if !f.matches(v.State, v.Fields) {
		return false
	}
	if f.q != "" {
		searchable := []string{v.Name, v.AssetCode, v.Serial, v.Manufacturer, v.Model, v.Location}
		if v.Serial != "" {
			searchable = append(searchable, "SN"+v.Serial, "SN "+v.Serial)
		}
		if !strings.Contains(strings.ToLower(strings.Join(searchable, " ")), strings.ToLower(f.q)) {
			return false
		}
	}
	if f.due == "" {
		return true
	}
	schedules := assetSchedules(v)
	for _, c := range schedules {
		precision := "unknown"
		if c.DueAt != "" {
			precision = "exact"
		} else if c.DueYear != 0 {
			precision = "year"
		}
		if precision == f.due {
			return true
		}
	}
	return len(schedules) == 0 && f.due == "unknown"
}

func (f registerFilter) matchesDocument(v Document) bool {
	if !f.matches(v.State, v.Fields) || f.kind != "" && v.Kind != f.kind {
		return false
	}
	if f.q == "" {
		return true
	}
	searchable := []string{v.Title, v.Code, v.Notes}
	if v.Latest != nil {
		searchable = append(searchable, v.Latest.FileName, v.Latest.Source)
	}
	return strings.Contains(strings.ToLower(strings.Join(searchable, " ")), strings.ToLower(f.q))
}

func filteredAssets(items []Asset, r *http.Request) ([]Asset, error) {
	filter, err := parseRegisterFilter(r, "assets")
	if err != nil {
		return nil, err
	}
	out := []Asset{}
	for _, v := range items {
		if filter.matchesAsset(v) {
			out = append(out, v)
		}
	}
	return out, nil
}

func filteredDocuments(items []Document, r *http.Request) ([]Document, error) {
	filter, err := parseRegisterFilter(r, "documents")
	if err != nil {
		return nil, err
	}
	out := []Document{}
	for _, v := range items {
		if filter.matchesDocument(v) {
			out = append(out, v)
		}
	}
	return out, nil
}
