package sistu

import (
	"net/http"
	"net/url"
	"strings"
)

// The same filters as Excel exports apply before paging. They need schedules
// and document versions. Keep the complete candidate set inside the API.
const searchAssets = `SELECT array_to_json(ARRAY(` + scopedAssets + `)), ` + registerFields
const searchDocuments = `SELECT array_to_json(ARRAY(` + documentSelect +
	` AND ($3::uuid[] IS NULL OR d.id=ANY($3))` + documentOrder + `)), ` + registerFields

func hasRegisterFilters(query url.Values) bool {
	for _, key := range []string{"q", "field", "state", "due", "kind"} {
		if query.Get(key) != "" {
			return true
		}
	}
	return false
}

func (p registerPage) filtered(r *http.Request, catalog string, requested int) (registerPage, error) {
	if catalog == "assets" {
		items, err := filteredAssets(p.Assets, r)
		if err != nil {
			return registerPage{}, err
		}
		items = exactAssetsFirst(items, strings.TrimSpace(r.URL.Query().Get("q")))
		p.Assets, p.Page, p.Total = matchingPage(items, requested)
	} else {
		items, err := filteredDocuments(p.Documents, r)
		if err != nil {
			return registerPage{}, err
		}
		p.Documents, p.Page, p.Total = matchingPage(items, requested)
	}
	return p, nil
}

func matchingPage[T any](items []T, requested int) ([]T, int, int) {
	page := min(requested, max(1, (len(items)+19)/20))
	rows, _ := paginate(items, page)
	return rows, page, len(items)
}

// Match the register's exact code and serial priority without changing the
// ordering of exports or the original ordering within each group.
func exactAssetsFirst(items []Asset, q string) []Asset {
	if q == "" {
		return items
	}
	var exact []Asset
	others := items[:0]
	for _, v := range items {
		if strings.EqualFold(v.AssetCode, q) || strings.EqualFold(v.Serial, q) ||
			v.Serial != "" && (strings.EqualFold("SN"+v.Serial, q) || strings.EqualFold("SN "+v.Serial, q)) {
			exact = append(exact, v)
		} else {
			others = append(others, v)
		}
	}
	if len(exact) == 0 {
		return others
	}
	return append(exact, others...)
}
