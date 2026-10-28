package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedReviewedAKIPTeamProvisioning(t *testing.T) {
	connection := os.Getenv("AKIP_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated account database required")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || !strings.HasPrefix(name, "akip_test_") {
		t.Fatal("Refusing account fixtures outside isolated AKIP test database")
	}
	var count int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM pengguna WHERE nama_pengguna='00600'`).Scan(&count); err != nil || count != 0 {
		t.Fatal("Reviewed account fixture requires absent username")
	}
	if err = provisionAkipTeam(ctx, db, "isolated-test-hash"); err != nil {
		t.Fatal(err)
	}
	var hash string
	var roles []string
	err = db.QueryRow(ctx, `SELECT u.hash_kata_sandi,array_agg(p.kode ORDER BY p.kode) FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id JOIN peran p ON p.id=g.peran_id WHERE u.nama_pengguna='00600' GROUP BY u.id`).Scan(&hash, &roles)
	if err != nil || hash != "isolated-test-hash" || len(roles) != 1 || roles[0] != "akip_reviewer" {
		t.Fatal("Account gained an unintended grant", err, roles)
	}
	if err = provisionAkipTeam(ctx, db, "unexpected-reset"); err == nil {
		t.Fatal("Existing password was reset")
	}
	if err = db.QueryRow(ctx, `SELECT hash_kata_sandi FROM pengguna WHERE nama_pengguna='00600'`).Scan(&hash); err != nil || hash != "isolated-test-hash" {
		t.Fatal("Failed provision changed credential")
	}
}
