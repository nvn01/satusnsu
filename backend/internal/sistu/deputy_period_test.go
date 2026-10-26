package sistu

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedDeputySummaryYears(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated copy only")
	}
	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(context.Background(), "SELECT current_database()").Scan(&name); err != nil || (!strings.HasPrefix(name, "p03_test") && !strings.HasPrefix(name, "p02_test")) {
		t.Fatal("isolated copy required")
	}
	deputy := fixture(t, db, "snsu_deputy", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	for _, scope := range []string{"", "mrb", "tk"} {
		t.Run(scope, func(t *testing.T) {
			w := call(mux, deputy, "GET", "/api/sistu/summary?year=2023%2C2026&directorate="+scope, nil)
			code(t, w, 200)
			var data struct {
				Labs []struct {
					ID string `json:"id"`
				}
				Environment []struct {
					Year int `json:"year"`
				}
				Selected []int `json:"selectedYears"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil || len(data.Selected) != 2 {
				t.Fatal(err, w.Body.String())
			}
			for _, row := range data.Environment {
				if row.Year != 2023 && row.Year != 2026 {
					t.Fatal("unselected source year", row.Year)
				}
			}
			if scope != "" {
				for _, lab := range data.Labs {
					var dir string
					if err := db.QueryRow(context.Background(), "SELECT kode_direktorat::text FROM laboratorium WHERE id=$1::uuid", lab.ID).Scan(&dir); err != nil || !strings.EqualFold(dir, "SNSU_"+scope) {
						t.Fatal("scope widened", dir, err)
					}
				}
			}
		})
	}
	code(t, call(mux, deputy, "GET", "/api/sistu/summary?year=2026%2C0", nil), 400)
}
