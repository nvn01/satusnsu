package portal

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

func TestIsolatedPortalMultipleRoleContexts(t *testing.T) {
	connection := os.Getenv("CMC_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil || !strings.HasPrefix(name, "p03_test") {
		t.Fatal("Refusing role fixtures outside isolated p03_test database")
	}
	salt := []byte("role-context-fixture")
	hash := "$argon2id$v=19$m=8,t=1,p=1$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(argon2.IDKey([]byte("isolated-role-password"), salt, 1, 8, 1, 32))
	var id, username, origin string
	if err = db.QueryRow(ctx, `INSERT INTO pengguna(nama_pengguna,nama_tampilan,hash_kata_sandi,status_akun) VALUES('context_'||gen_random_uuid()::text,'Isolated context test',$1,'ACTIVE') RETURNING id::text,nama_pengguna`, hash).Scan(&id, &username); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a,peran p WHERE a.kode='main-portal' AND p.kode=ANY($2::text[])`, id, []string{"lab_staff", "lab_head", "akip_operator"}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id) SELECT $1::uuid,id FROM laboratorium WHERE kode='SNSU-MASSA'`, id); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT url_dasar FROM aplikasi WHERE kode='main-portal'`).Scan(&origin); err != nil {
		t.Fatal(err)
	}
	handler := New("main-portal", db)
	cookies := map[string]*http.Cookie{}
	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-SatuSNSU-Request", "portal")
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		for _, cookie := range w.Result().Cookies() {
			cookies[cookie.Name] = cookie
		}
		return w
	}
	loginBody, _ := json.Marshal(map[string]string{"username": username, "password": "isolated-role-password"})
	if w := call("POST", "/api/auth/login", string(loginBody)); w.Code != 200 {
		t.Fatalf("login %d %s", w.Code, w.Body.String())
	}
	read := func() signedInUser {
		w := call("GET", "/api/auth/me", "")
		var account signedInUser
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &account) != nil {
			t.Fatalf("me %d %s", w.Code, w.Body.String())
		}
		return account
	}
	if account := read(); account.Profile != "akip" || len(account.Roles) != 3 {
		t.Fatalf("missing active roles: %s %d", account.Profile, len(account.Roles))
	}
	if w := call("POST", "/api/auth/context", `{"role":"lab_head"}`); w.Code != 200 {
		t.Fatalf("context %d %s", w.Code, w.Body.String())
	}
	if account := read(); account.Profile != "lab" || account.Role != "lab_head" || len(account.Laboratories) != 1 || account.Laboratories[0].Code != "SNSU-MASSA" {
		t.Fatal("role context lost the own-lab boundary")
	}
	if w := call("POST", "/api/auth/context", `{"role":"snsu_deputy"}`); w.Code != 403 {
		t.Fatal("ungranted deputy role selected")
	}
	cookies[portalContextCookie] = &http.Cookie{Name: portalContextCookie, Value: "snsu_deputy"}
	if account := read(); account.Profile == "deputy" || account.Role == "snsu_deputy" {
		t.Fatal("tampered selection granted directorate access")
	}
	if w := call("POST", "/api/auth/context", `{"role":"lab_staff"}`); w.Code != 200 {
		t.Fatal("staff context missing")
	}
	if _, err = db.Exec(ctx, `UPDATE hak_akses g SET aktif=false FROM peran p WHERE g.peran_id=p.id AND g.pengguna_id=$1::uuid AND p.kode='akip_operator'`, id); err != nil {
		t.Fatal(err)
	}
	if account := read(); account.Profile != "lab" {
		t.Fatal("revoking AKIP removed valid lab access")
	}
	if w := call("POST", "/api/auth/context", `{"role":"akip_operator"}`); w.Code != 403 {
		t.Fatal("revoked context remained selectable")
	}
	if _, err = db.Exec(ctx, `UPDATE keanggotaan_laboratorium SET berakhir_pada=current_date-1 WHERE pengguna_id=$1::uuid`, id); err != nil {
		t.Fatal(err)
	}
	if w := call("GET", "/api/auth/me", ""); w.Code != 401 {
		t.Fatalf("expired lab membership retained access: %d", w.Code)
	}
}
