package sistu

import (
	"context"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedInvoicePopulationPrecedesDirectorateAndLabDisplayFilters(t *testing.T) {
	dsn := os.Getenv("SISTU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var database, mass, temperature string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&database); err != nil || !strings.HasPrefix(database, "p02_test") {
		t.Fatal("isolated database required", err)
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&mass); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-SUHU'`).Scan(&temperature); err != nil {
		t.Fatal(err)
	}
	api := &API{db: db}
	for _, role := range []string{"snsu_deputy", "snsu_mrb_director", "lab_staff"} {
		t.Run(role, func(t *testing.T) {
			membership := ""
			if role == "lab_staff" {
				membership = mass
			}
			account := fixture(t, db, role, membership, false)
			request := httptest.NewRequest("GET", "/api/sistu/subscopes?directorate=mrb&lab="+mass, nil)
			request.AddCookie(account.cookie)
			display, displayIDs, billingIDs, err := api.aggregateScope(request)
			if err != nil {
				t.Fatal(err)
			}
			if len(displayIDs) != 1 || displayIDs[0] != mass {
				t.Fatal("lab display selection changed", displayIDs)
			}
			for _, lab := range display.labs {
				if lab.Directorate != "SNSU_MRB" {
					t.Fatal("directorate display widened", lab.Directorate)
				}
			}
			if !slices.Contains(billingIDs, mass) {
				t.Fatal("own invoice population missing")
			}
			if role == "snsu_deputy" && !slices.Contains(billingIDs, temperature) {
				t.Fatal("deputy invoice attribution was narrowed before directorate display")
			}
			if role != "snsu_deputy" && slices.Contains(billingIDs, temperature) {
				t.Fatal("invoice population exceeded account authorization")
			}
			if role == "lab_staff" && (len(billingIDs) != 1 || billingIDs[0] != mass) {
				t.Fatal("PIC invoice population exceeded own lab")
			}
		})
	}
}
