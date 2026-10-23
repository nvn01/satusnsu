package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedAdminDataPortalAccess(t *testing.T) {
	connection := os.Getenv("ADMINOPS_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated admin data database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, "admin_data_test") {
		t.Fatal("refusing admin fixtures outside isolated admin_data_test database")
	}
	t.Setenv("ADMIN_DATA_STORAGE_DIR", t.TempDir())
	h := New("main-portal", db)
	manager := feedbackTestUser(t, db, "admin_data_manager", "", false)
	technical := feedbackTestUser(t, db, "admin_data_technical", "", false)
	unauthenticated := feedbackTestSession{}
	for _, role := range []string{"snsu_mrb_director", "snsu_tk_director", "snsu_deputy", "service_followup_mrb", "cooperation_snsu"} {
		other := feedbackTestUser(t, db, role, "", false)
		for _, path := range []string{"/api/admin-data/overview", "/api/admin-data/imports", "/api/admin-data/issues", "/api/admin-data/events", "/api/admin-data/system"} {
			feedbackExpect(t, feedbackTestCall(h, other, "GET", path, nil), http.StatusForbidden)
		}
		feedbackExpect(t, feedbackTestCall(h, other, "POST", "/api/admin-data/imports", nil), http.StatusForbidden)
	}
	for _, path := range []string{"/api/admin-data/overview", "/api/admin-data/imports", "/api/admin-data/issues", "/api/admin-data/events", "/api/admin-data/system"} {
		feedbackExpect(t, feedbackTestCall(h, unauthenticated, "GET", path, nil), http.StatusUnauthorized)
		for _, actor := range []feedbackTestSession{manager, technical} {
			response := feedbackTestCall(h, actor, "GET", path, nil)
			feedbackExpect(t, response, http.StatusOK)
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("admin responses must not be cached")
			}
		}
	}
	for _, origin := range []string{"", "https://unrelated.invalid"} {
		r := httptest.NewRequest("POST", "/api/admin-data/imports/00000000-0000-0000-0000-000000000000/retry", nil)
		r.AddCookie(manager.cookie)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		feedbackExpect(t, w, http.StatusForbidden)
	}
	// A cached UI profile cannot authorize after its explicit grant is revoked.
	if _, err = db.Exec(ctx, `UPDATE hak_akses SET aktif=false WHERE pengguna_id=$1::uuid`, manager.id); err != nil {
		t.Fatal(err)
	}
	feedbackExpect(t, feedbackTestCall(h, manager, "GET", "/api/admin-data/imports", nil), http.StatusUnauthorized)
}
