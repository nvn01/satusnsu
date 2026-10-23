package portal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/adminops"
)

func (api *spartaAPI) authorizeAdminData(w http.ResponseWriter, r *http.Request) (adminops.Actor, bool) {
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk", "code": "SESSION_REQUIRED"})
		return adminops.Actor{}, false
	}
	if user.Role != "admin_data_manager" && user.Role != "admin_data_technical" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Akses Admin Data diperlukan", "code": "ADMIN_DATA_REQUIRED"})
		return adminops.Actor{}, false
	}
	cookie, err := r.Cookie(api.cookieName)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk", "code": "SESSION_REQUIRED"})
		return adminops.Actor{}, false
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	return adminops.Actor{ID: user.ID, Name: user.DisplayName, SessionHash: hex.EncodeToString(digest[:])}, true
}

func (api *spartaAPI) verifyAdminSourcePublication(ctx context.Context, tx pgx.Tx) error {
	access := feedbackAccess{labs: []feedbackLab{}}
	rows, e := tx.Query(ctx, `SELECT id::text,kode,nama,kode_direktorat::text FROM laboratorium WHERE aktif ORDER BY id`)
	if e != nil {
		return e
	}
	for rows.Next() {
		var lab feedbackLab
		if e = rows.Scan(&lab.ID, &lab.Code, &lab.Name, &lab.Directorate); e != nil {
			rows.Close()
			return e
		}
		lab.Field = feedbackFieldForLab(lab.Code)
		access.labs = append(access.labs, lab)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	_, e = loadFeedbackItems(ctx, tx, access)
	return e
}

func (api *spartaAPI) authorizeFrontendObservation(w http.ResponseWriter, r *http.Request) (adminops.Actor, bool) {
	user, e := api.currentUser(r.Context(), r)
	if e != nil {
		writeJSON(w, 401, map[string]string{"error": "Silakan masuk", "code": "SESSION_REQUIRED"})
		return adminops.Actor{}, false
	}
	return adminops.Actor{ID: user.ID}, true
}
