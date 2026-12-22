package portal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

type dashboardPanel struct {
	Order  []string `json:"order"`
	Hidden []string `json:"hidden"`
}

type dashboardLayout struct {
	Revision int                       `json:"revision"`
	Panels   map[string]dashboardPanel `json:"panels"`
}

func dashboardProfile(profile string) bool { return profile == "mrb" || profile == "tk" }

// Only the session response needs the preferences. Analytical requests and
// authorization checks never depend on the contents of a user's layout.
func (api *spartaAPI) readDashboard(ctx context.Context, user signedInUser) *dashboardLayout {
	if !dashboardProfile(user.Profile) {
		return nil
	}
	var layout dashboardLayout
	err := api.db.QueryRow(ctx, `SELECT revisi,tampilan FROM preferensi_dashboard
WHERE pengguna_id=$1::uuid AND profil=$2`, user.ID, user.Profile).Scan(&layout.Revision, &layout.Panels)
	if errors.Is(err, pgx.ErrNoRows) {
		return &dashboardLayout{Panels: map[string]dashboardPanel{}}
	}
	if err != nil {
		// A missing layout must not block sign-in. The client disables editing
		// until a successful read, instead of overwriting an unknown revision.
		return nil
	}
	return &layout
}

var dashboardKey = regexp.MustCompile(`^(home|menu|view)(\.[a-z0-9-]+){0,4}$`)

func validDashboard(layout dashboardLayout) bool {
	if layout.Revision < 0 || layout.Revision >= 2147483647 || layout.Panels == nil || len(layout.Panels) > 128 {
		return false
	}
	for name, panel := range layout.Panels {
		if len(name) > 128 || !dashboardKey.MatchString(name) {
			return false
		}
		for _, ids := range [][]string{panel.Order, panel.Hidden} {
			if ids == nil || len(ids) > 200 {
				return false
			}
			seen := make(map[string]bool)
			for _, id := range ids {
				if strings.TrimSpace(id) == "" || len(id) > 256 || strings.IndexFunc(id, unicode.IsControl) >= 0 || seen[id] {
					return false
				}
				seen[id] = true
			}
		}
	}
	return true
}

func (api *spartaAPI) saveDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	if !dashboardProfile(user.Profile) {
		writeJSON(w, 403, map[string]string{"error": "Pengaturan ini hanya tersedia untuk dashboard direktorat."})
		return
	}
	if !api.validPortalRequest(w, r) {
		return
	}
	var input struct {
		Username string `json:"username"`
		Role     string `json:"role"`
		dashboardLayout
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 96<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || !validDashboard(input.dashboardLayout) {
		writeJSON(w, 400, map[string]string{"error": "Susunan tampilan tidak valid."})
		return
	}
	if user.Username != input.Username || user.Role != input.Role {
		writeJSON(w, 409, map[string]string{"error": "Akun atau peran berubah. Muat ulang halaman."})
		return
	}
	// The authenticated session owns both parts of the key. The request can
	// only guard against stale tabs, never choose a different destination.
	if input.Revision == 0 {
		err = api.db.QueryRow(r.Context(), `INSERT INTO preferensi_dashboard(pengguna_id,profil,tampilan)
VALUES($1::uuid,$2,$3::jsonb) ON CONFLICT DO NOTHING RETURNING revisi`, user.ID, user.Profile, input.Panels).Scan(&input.Revision)
	} else {
		err = api.db.QueryRow(r.Context(), `UPDATE preferensi_dashboard SET tampilan=$3::jsonb,revisi=revisi+1,diubah_pada=now()
WHERE pengguna_id=$1::uuid AND profil=$2 AND revisi=$4 RETURNING revisi`, user.ID, user.Profile, input.Panels, input.Revision).Scan(&input.Revision)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 409, map[string]string{"error": "Tampilan sudah berubah di perangkat lain. Muat ulang sebelum mengatur kembali."})
		return
	}
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Tampilan belum tersimpan. Coba lagi."})
		return
	}
	writeJSON(w, 200, input.dashboardLayout)
}
