package portal

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

const portalContextCookie = "satusnsu_role_context"

type portalRole struct {
	Role    string     `json:"role"`
	Profile string     `json:"profile"`
	Label   string     `json:"label"`
	Until   *time.Time `json:"-"`
}

func selectedPortalRole(roles []portalRole, requested string) portalRole {
	var first portalRole
	for _, role := range roles {
		if role.Profile == "" || portalProfile(role.Role) != role.Profile {
			continue
		}
		if first.Role == "" {
			first = role
		}
		if requested != "" && role.Role == requested {
			return role
		}
	}
	return first
}

// The context cookie chooses between existing grants; it never supplies a grant.
// Every session read rechecks grant expiry and current laboratory membership.
func (api *spartaAPI) loadPortalRoles(ctx context.Context, user *signedInUser, requested string) error {
	rows, err := api.db.Query(ctx, `SELECT p.kode,p.nama,g.berlaku_sampai FROM hak_akses g
JOIN aplikasi a ON a.id=g.aplikasi_id JOIN peran p ON p.id=g.peran_id
JOIN pengguna u ON u.id=g.pengguna_id
WHERE g.pengguna_id=$1::uuid AND a.kode=$2 AND a.aktif AND u.status_akun='ACTIVE'
AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
AND (p.kode NOT IN ('lab_staff','lab_head','lab_executor','lab_supervisor','up_pic') OR EXISTS(
 SELECT 1 FROM keanggotaan_laboratorium m JOIN laboratorium l ON l.id=m.laboratorium_id
 WHERE m.pengguna_id=u.id AND l.aktif AND (p.kode<>'up_pic' OR l.kode IN('SNSU-KIMIA','SNSU-BIOLOGI')) AND (m.mulai_pada IS NULL OR m.mulai_pada<=current_date)
 AND (m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date)))
ORDER BY CASE p.kode WHEN 'admin_data_technical' THEN -2 WHEN 'admin_data_manager' THEN -1
 WHEN 'snsu_deputy' THEN 0 WHEN 'snsu_mrb_director' THEN 1 WHEN 'snsu_tk_director' THEN 1
 WHEN 'snsu_tk_viewer' THEN 2 WHEN 'director_viewer' THEN 3 WHEN 'service_followup_mrb' THEN 4
 WHEN 'akip_reviewer' THEN 5 WHEN 'akip_operator' THEN 5 ELSE 9 END,p.kode`, user.ID, api.application)
	if err != nil {
		return err
	}
	defer rows.Close()
	user.Roles = []portalRole{}
	for rows.Next() {
		var role portalRole
		if err = rows.Scan(&role.Role, &role.Label, &role.Until); err != nil {
			return err
		}
		role.Profile = portalProfile(role.Role)
		if role.Profile != "" {
			user.Roles = append(user.Roles, role)
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	selected := selectedPortalRole(user.Roles, requested)
	if selected.Role == "" {
		return errNoPortalGrant
	}
	user.Role, user.Profile = selected.Role, selected.Profile
	if selected.Until != nil && (user.SessionExpiresAt.IsZero() || selected.Until.Before(user.SessionExpiresAt)) {
		user.SessionExpiresAt = *selected.Until
	}
	return nil
}

func (api *spartaAPI) validPortalRequest(w http.ResponseWriter, r *http.Request) bool {
	var origin string
	err := api.db.QueryRow(r.Context(), `SELECT COALESCE(url_dasar,'') FROM aplikasi WHERE kode=$1 AND aktif`, api.application).Scan(&origin)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Konteks tugas belum dapat diperiksa"})
		return false
	}
	if origin == "" || strings.TrimSuffix(r.Header.Get("Origin"), "/") != strings.TrimSuffix(origin, "/") || r.Header.Get("X-SatuSNSU-Request") != "portal" || strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		writeJSON(w, 403, map[string]string{"error": "Asal permintaan tidak sesuai aplikasi"})
		return false
	}
	return true
}

func (api *spartaAPI) changePortalContext(w http.ResponseWriter, r *http.Request) {
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	if !api.validPortalRequest(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		Role string `json:"role"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || len(input.Role) > 64 || input.Role == "" {
		writeJSON(w, 400, map[string]string{"error": "Konteks tugas tidak valid"})
		return
	}
	selected := selectedPortalRole(user.Roles, input.Role)
	if selected.Role != input.Role {
		writeJSON(w, 403, map[string]string{"error": "Konteks tugas di luar hak akun"})
		return
	}
	expires := user.SessionExpiresAt
	if selected.Until != nil && selected.Until.Before(expires) {
		expires = *selected.Until
	}
	http.SetCookie(w, &http.Cookie{Name: portalContextCookie, Value: selected.Role, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: expires})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"role": selected.Role, "profile": selected.Profile})
}
