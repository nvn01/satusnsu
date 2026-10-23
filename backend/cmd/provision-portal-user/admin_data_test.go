package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedDataAdminProvisioningIsExplicitAndDoesNotReset(t *testing.T) {
	url := os.Getenv("ADMINOPS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("isolated admin database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, "admin_data_test") {
		t.Fatal("refusing provisioning fixture outside isolated admin_data_test")
	}
	var existed bool
	if err = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pengguna WHERE nama_pengguna='admin_data')`).Scan(&existed); err != nil {
		t.Fatal(err)
	}
	if existed {
		t.Fatal("provisioning fixture requires the dedicated username to be absent")
	}
	if err = provisionDataAdmin(ctx, db, "isolated-non-login-marker"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, cleanupErr := db.Exec(context.Background(), `DELETE FROM hak_akses WHERE pengguna_id IN (SELECT id FROM pengguna WHERE nama_pengguna='admin_data' AND hash_kata_sandi='isolated-non-login-marker'); DELETE FROM pengguna WHERE nama_pengguna='admin_data' AND hash_kata_sandi='isolated-non-login-marker'`)
		if cleanupErr != nil {
			t.Error("isolated provisioning fixture cleanup failed")
		}
	}()
	if err = provisionDataAdmin(ctx, db, "must-not-replace-existing"); err == nil {
		t.Fatal("repeated provisioning must not reset or widen access")
	}
	var hash string
	var grants int
	if err = db.QueryRow(ctx, `SELECT u.hash_kata_sandi,count(g.id)::int FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id JOIN aplikasi a ON a.id=g.aplikasi_id JOIN peran p ON p.id=g.peran_id WHERE u.nama_pengguna='admin_data' AND a.kode='main-portal' AND p.kode='admin_data_manager' GROUP BY u.hash_kata_sandi`).Scan(&hash, &grants); err != nil {
		t.Fatal(err)
	}
	if hash != "isolated-non-login-marker" || grants != 1 {
		t.Fatal("provisioning modified existing identity or grants")
	}
}
