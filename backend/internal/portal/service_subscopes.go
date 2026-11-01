package portal

import (
	"net/http"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

var serviceLaboratoryCodes = map[string]string{
	"massa": "SNSU-MASSA", "panjang": "SNSU-PANJANG", "akustik": "SNSU-AKUSTIK-VIBRASI",
	"radiasipengion": "SNSU-RADIASI-PENGION", "biologi": "SNSU-BIOLOGI",
	"pr": "SNSU-FOTOMETRI-RADIOMETRI", "kelistrikan": "SNSU-KELISTRIKAN",
	"waktu&frekuensi": "SNSU-WAKTU-FREKUENSI", "suhu": "SNSU-SUHU", "metkim": "SNSU-KIMIA",
}

// Existing analytics routes supply directorateScope after authorization. The
// field and canonical group can only narrow those laboratories. Operational
// Sistu permissions and evidence endpoints are not involved in this drilldown.
func (api *spartaAPI) selectServiceSubscope(r *http.Request, items []explorationRequest, field string) ([]explorationRequest, error) {
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		return nil, err
	}
	if resolver == nil {
		return items, nil
	}
	result := []explorationRequest{}
	for _, item := range items {
		if resolver.Match("REQUEST", item.ID) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (api *spartaAPI) serviceSubscopeResolver(r *http.Request, field string) (*subscope.Resolver, error) {
	selected, measurement := r.URL.Query().Get("subscope"), r.URL.Query().Get("measurement")
	if selected == "" && measurement == "" {
		return nil, nil
	}
	code := ""
	if field != "" {
		var ok bool
		code, ok = serviceLaboratoryCodes[field]
		if !ok {
			return nil, subscope.ErrInvalidSelection
		}
	}
	rows, err := api.db.Query(r.Context(), `SELECT id::text FROM laboratorium WHERE aktif AND ($1='' OR kode_direktorat::text=$1) AND ($2='' OR kode=$2) ORDER BY kode`, directorateScope(r.Context()), code)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	return subscope.LoadServiceResolver(r.Context(), api.db, ids, selected, measurement)
}
