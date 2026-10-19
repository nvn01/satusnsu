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

func TestIsolatedUnifiedPortalPIC(t *testing.T) {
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
	var database string
	if err = db.QueryRow(ctx, "SELECT current_database()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(database, "p03_test") {
		t.Fatal("Refusing fixtures outside isolated p03_test database")
	}
	handler := New("main-portal", db)
	salt := []byte("p03-fixture-salt")
	hash := "$argon2id$v=19$m=8,t=1,p=1$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(argon2.IDKey([]byte("isolated-password"), salt, 1, 8, 1, 32))
	var id string
	if err = db.QueryRow(ctx, `INSERT INTO pengguna(nama_pengguna,nama_tampilan,hash_kata_sandi,status_akun)
 VALUES('p03_pic_'||gen_random_uuid()::text,'Isolated PIC', $1,'ACTIVE') RETURNING id::text`, hash).Scan(&id); err != nil {
		t.Fatal(err)
	}
	var username string
	if err = db.QueryRow(ctx, `SELECT nama_pengguna FROM pengguna WHERE id=$1::uuid`, id).Scan(&username); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id)
 SELECT $1::uuid,a.id,p.id FROM aplikasi a,peran p WHERE a.kode='main-portal' AND p.kode='lab_staff';
 `, id); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id)
 SELECT $1::uuid,id FROM laboratorium WHERE kode='SNSU-MASSA'`, id); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string, cookies []*http.Cookie) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	login := call("POST", "/api/auth/login", `{"username":"`+username+`","password":"isolated-password"}`, nil)
	if login.Code != 200 {
		t.Fatalf("PIC login: %d %s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	t.Run("same portal login and identity expose only current laboratory", func(t *testing.T) {
		response := call("GET", "/api/auth/me", "", cookies)
		var account signedInUser
		if err = json.Unmarshal(response.Body.Bytes(), &account); err != nil {
			t.Fatal(err)
		}
		if response.Code != 200 || account.Profile != "lab" || account.Role != "lab_staff" || len(account.Laboratories) != 1 || account.Laboratories[0].Code != "SNSU-MASSA" {
			t.Fatal("PIC profile/lab mismatch: " + response.Body.String())
		}
		if strings.Contains(response.Body.String(), "password") {
			t.Fatal("credential leaked")
		}
	})
	t.Run("directorate analytics cannot be read by changing URL or query", func(t *testing.T) {
		for _, path := range []string{"/api/analytics/mrb-performance", "/api/analytics/executive?directorate=mrb", "/api/table-view?view=mrb&field=massa", "/api/table-view/export?view=services&field=massa", "/api/sparta/summary?division=massa", "/api/certificates/history"} {
			response := call("GET", path, "", cookies)
			if response.Code != 403 {
				t.Fatalf("%s -> %d", path, response.Code)
			}
		}
		response := call("GET", "/api/cmc?lab=massa", "", cookies)
		if response.Code != 200 {
			t.Fatal("CMC unavailable on same portal")
		}
		response = call("GET", "/api/cmc?lab=akustik", "", cookies)
		if response.Code != 403 {
			t.Fatal("another lab became visible")
		}
	})
	t.Run("expired membership invalidates existing portal session and new login", func(t *testing.T) {
		if _, err = db.Exec(ctx, `UPDATE keanggotaan_laboratorium SET berakhir_pada=current_date-1 WHERE pengguna_id=$1::uuid`, id); err != nil {
			t.Fatal(err)
		}
		if response := call("GET", "/api/auth/me", "", cookies); response.Code != 401 {
			t.Fatal("expired membership retained session")
		}
		if response := call("POST", "/api/auth/login", `{"username":"`+username+`","password":"isolated-password"}`, nil); response.Code != 403 {
			t.Fatal("expired membership could log in")
		}
	})
	t.Run("reviewed PIC migration preserves account identity and retires legacy application", func(t *testing.T) {
		var name, role string
		var appActive bool
		if err = db.QueryRow(ctx, `SELECT u.nama_tampilan,p.kode FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id
   JOIN aplikasi a ON a.id=g.aplikasi_id JOIN peran p ON p.id=g.peran_id
   WHERE u.nama_pengguna='00200' AND a.kode='main-portal' AND g.aktif`).Scan(&name, &role); err != nil {
			t.Fatal(err)
		}
		if name != "Ian Rizky Ramadhan" || role != "lab_staff" {
			t.Fatal("reviewed PIC migration mismatch")
		}
		if err = db.QueryRow(ctx, `SELECT aktif FROM aplikasi WHERE kode='lab-massa'`).Scan(&appActive); err != nil || appActive {
			t.Fatal("legacy application is still active")
		}
	})
}
