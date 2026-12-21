package sistu

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Default pages contain up to 20 active rows. Resolve the rows, the total
// and every field choice from the same snapshot, including fields on archived
// rows. Search uses the export filters across the complete authorized catalog.
const registerFields = `ARRAY(
	SELECT DISTINCT unnest(lingkup_penggunaan) FROM alat_laboratorium
	WHERE laboratorium_id=ANY($1::uuid[]) AND ($2::uuid[] IS NULL OR id=ANY($2))
	UNION
	SELECT DISTINCT unnest(lingkup_penggunaan) FROM dokumen_laboratorium
	WHERE laboratorium_id=ANY($1::uuid[]) AND ($3::uuid[] IS NULL OR id=ANY($3)))`

// Clamp stale links after a deletion or archive. Compute the bounds in the
// same statement as the rows so that both see exactly the same snapshot.
const registerBounds = `), bounds AS (
	SELECT n, LEAST($4::bigint, GREATEST(1, (n+19)/20)) AS page FROM totals
) SELECT array_to_json(ARRAY(`

const registerWindow = ` LIMIT 20 OFFSET (SELECT (page-1)*20 FROM bounds))),
	n, ` + registerFields + `, page FROM bounds`

const pageAssets = `WITH totals AS (
	SELECT count(*) AS n FROM alat_laboratorium WHERE laboratorium_id=ANY($1::uuid[])
	AND ($2::uuid[] IS NULL OR id=ANY($2)) AND status_rekaman<>'ARCHIVED'` +
	registerBounds + assetSelect + `
	AND ($2::uuid[] IS NULL OR a.id=ANY($2)) AND a.status_rekaman<>'ARCHIVED'` + assetOrder + registerWindow

const pageDocuments = `WITH totals AS (
	SELECT count(*) AS n FROM dokumen_laboratorium WHERE laboratorium_id=ANY($1::uuid[])
	AND ($3::uuid[] IS NULL OR id=ANY($3)) AND status_rekaman<>'ARCHIVED'` +
	registerBounds + documentSelect + `
	AND ($3::uuid[] IS NULL OR d.id=ANY($3)) AND d.status_rekaman<>'ARCHIVED'` + documentOrder + registerWindow

// Zero means the caller needs a full catalog. Keep firstPage for clients
// using the initial compact response and reject ambiguous page selections.
func requestedRegisterPage(query url.Values) (int, error) {
	if !query.Has("registerPage") && !query.Has("firstPage") {
		return 0, nil
	}
	if first := query["firstPage"]; len(first) == 1 && first[0] == "1" && !query.Has("registerPage") {
		return 1, nil
	}
	raw := query.Get("registerPage")
	page, err := strconv.ParseUint(raw, 10, 31)
	if err != nil || page == 0 || query.Has("firstPage") || len(query["registerPage"]) != 1 {
		return 0, fail(400, "Halaman daftar tidak valid")
	}
	return int(page), nil
}

type registerPage struct {
	Laboratories  []Lab      `json:"laboratories"`
	Assets        []Asset    `json:"assets"`
	Documents     []Document `json:"documents"`
	RelatedFields []string   `json:"relatedFields"`
	Page          int        `json:"registerPage"`
	Total         int        `json:"registerTotal"`
}

func (api *API) register(r *http.Request, catalog string, requested int, labs []Lab, ids, assets, documents []string) (registerPage, error) {
	if !hasRegisterFilters(r.URL.Query()) {
		return loadRegisterPage(r, api.db, catalog, requested, labs, ids, assets, documents)
	}
	// Search, page details and related fields must see the same revisions.
	tx, err := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return registerPage{}, err
	}
	defer tx.Rollback(r.Context())
	return loadRegisterPage(r, tx, catalog, requested, labs, ids, assets, documents)
}

func loadRegisterPage(r *http.Request, db querier, catalog string, requested int, labs []Lab, ids, assets, documents []string) (registerPage, error) {
	page := registerPage{Laboratories: labs, Assets: []Asset{}, Documents: []Document{}}
	var raw []byte
	var target any
	var query string
	switch catalog {
	case "assets":
		query, target = pageAssets, &page.Assets
	case "documents":
		query, target = pageDocuments, &page.Documents
	default:
		return page, fail(400, "Pilihan katalog tidak valid")
	}
	if hasRegisterFilters(r.URL.Query()) {
		return page.search(r, db, catalog, requested, ids, assets, documents)
	}
	err := db.QueryRow(r.Context(), query, ids, assets, documents, requested).Scan(&raw, &page.Total, &page.RelatedFields, &page.Page)
	if err != nil {
		return page, err
	}
	err = json.Unmarshal(raw, target)
	return page, err
}
