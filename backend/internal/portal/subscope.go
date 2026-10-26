package portal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

// Add only the director's scoped aggregate projection to existing reports.
// This does not expose or grant the operational Sistu evidence export.
func (api *spartaAPI) appendSubscopeReport(r *http.Request, content []byte, year int, displayScope string) ([]byte, error) {
	ctx := r.Context()
	user, err := api.currentUser(ctx, r)
	if err != nil {
		return nil, err
	}
	billingScope, err := subscopeReportBillingScope(user.Profile, displayScope)
	if err != nil {
		return nil, err
	}
	tx, err := api.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id::text,kode_direktorat::text FROM laboratorium WHERE aktif AND ($1='' OR kode_direktorat::text=$1) ORDER BY kode`, billingScope)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	billingIDs := []string{}
	for rows.Next() {
		var id, directorate string
		if err = rows.Scan(&id, &directorate); err != nil {
			rows.Close()
			return nil, err
		}
		billingIDs = append(billingIDs, id)
		if displayScope == "" || directorate == displayScope {
			ids = append(ids, id)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	data, err := subscope.Load(ctx, tx, ids, []int{year}, "", "", billingIDs)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return subscope.AppendWorkbook(content, data)
}

// Invoice attribution uses the full granted population before display filters.
// A deputy's MRB-only appendix must not allocate an invoice shared with TK.
func subscopeReportBillingScope(profile, displayScope string) (string, error) {
	authorized, _, err := resolvePortalScope(profile, nil)
	if err != nil {
		return "", err
	}
	if displayScope != "" && displayScope != "SNSU_MRB" && displayScope != "SNSU_TK" {
		return "", fmt.Errorf("invalid subscope report directorate")
	}
	if authorized != "" && displayScope != authorized {
		return "", fmt.Errorf("subscope report is outside the authorized directorate")
	}
	return authorized, nil
}

// mrqScope remains the historic PDF/name comparison. Runtime charts and their
// forming rows use this ID-based projection, shared with Sistu and workbooks.
func (api *spartaAPI) mrqCatalogueScopes(ctx context.Context) (map[string]string, error) {
	rows, err := api.db.Query(ctx, `SELECT k.id::text,COALESCE(s.kode,''),COALESCE(d.kode,''),a.mapping_state
 FROM sparta_katalog_aktif k
 CROSS JOIN LATERAL subscope_assignments(k.laboratorium_id,'CATALOG',k.id,'{}'::text[]) a
 LEFT JOIN sub_lingkup_laboratorium s ON s.id=a.subscope_id
 LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=a.measurement_id
 WHERE k.bidang_sumber='massa' AND k.jenis_layanan='kalibrasi'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var id, group, detail, state string
		if err = rows.Scan(&id, &group, &detail, &state); err != nil {
			return nil, err
		}
		label := mrqCanonicalLabel(group, detail, state)
		if previous, ok := result[id]; ok && previous != label {
			return nil, fmt.Errorf("catalogue mapping is not a single attribution")
		}
		result[id] = label
	}
	return result, rows.Err()
}

func mrqCanonicalLabel(group, detail, state string) string {
	if state != "MAPPED" {
		return "Lainnya"
	}
	labels := map[string]string{"massa": "Massa", "tekanan": "Tekanan", "gaya": "Gaya", "torsi": "Torsi", "volume": "Volume", "densitas": "Densitas", "aliran": "Flow"}
	if value, ok := labels[detail]; ok {
		return value
	}
	if value, ok := labels[group]; ok {
		return value
	}
	// The legacy MRQ view splits these parent groups into measurement leaves.
	// A group-only mapping must not invent a force/torque or volume/density leaf.
	return "Lainnya"
}

func mrqCatalogueScope(values map[string]string, id string) string {
	if v, ok := values[id]; ok {
		return v
	}
	return "Lainnya"
}
