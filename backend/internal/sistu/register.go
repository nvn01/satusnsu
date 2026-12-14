package sistu

import (
	"context"
	"encoding/json"
)

// A new register opens on 20 non-archived rows. Resolve the rows, the total
// and every field choice from the same snapshot, including fields on archived
// rows. Search and non-default filters still use the complete scoped catalog.
const registerFields = `ARRAY(
	SELECT DISTINCT unnest(lingkup_penggunaan) FROM alat_laboratorium
	WHERE laboratorium_id=ANY($1::uuid[]) AND ($2::uuid[] IS NULL OR id=ANY($2))
	UNION
	SELECT DISTINCT unnest(lingkup_penggunaan) FROM dokumen_laboratorium
	WHERE laboratorium_id=ANY($1::uuid[]) AND ($3::uuid[] IS NULL OR id=ANY($3)))`

const firstAssets = `SELECT array_to_json(ARRAY(` + assetSelect + `
	AND ($2::uuid[] IS NULL OR a.id=ANY($2)) AND a.status_rekaman<>'ARCHIVED'` + assetOrder + ` LIMIT 20)),
	(SELECT count(*) FROM alat_laboratorium WHERE laboratorium_id=ANY($1::uuid[])
	 AND ($2::uuid[] IS NULL OR id=ANY($2)) AND status_rekaman<>'ARCHIVED'), ` + registerFields

const firstDocuments = `SELECT array_to_json(ARRAY(` + documentSelect + `
	AND ($3::uuid[] IS NULL OR d.id=ANY($3)) AND d.status_rekaman<>'ARCHIVED'` + documentOrder + ` LIMIT 20)),
	(SELECT count(*) FROM dokumen_laboratorium WHERE laboratorium_id=ANY($1::uuid[])
	 AND ($3::uuid[] IS NULL OR id=ANY($3)) AND status_rekaman<>'ARCHIVED'), ` + registerFields

type registerPage struct {
	Laboratories  []Lab      `json:"laboratories"`
	Assets        []Asset    `json:"assets"`
	Documents     []Document `json:"documents"`
	RelatedFields []string   `json:"relatedFields"`
	Total         int        `json:"registerTotal"`
}

func firstRegisterPage(ctx context.Context, db querier, catalog string, labs []Lab, ids, assets, documents []string) (registerPage, error) {
	page := registerPage{Laboratories: labs, Assets: []Asset{}, Documents: []Document{}}
	var raw []byte
	var target any
	var query string
	switch catalog {
	case "assets":
		query, target = firstAssets, &page.Assets
	case "documents":
		query, target = firstDocuments, &page.Documents
	default:
		return page, fail(400, "Pilihan katalog tidak valid")
	}
	err := db.QueryRow(ctx, query, ids, assets, documents).Scan(&raw, &page.Total, &page.RelatedFields)
	if err != nil {
		return page, err
	}
	err = json.Unmarshal(raw, target)
	return page, err
}
