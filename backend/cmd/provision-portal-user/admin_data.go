package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The user authorized this single generic operator identity. This is an
// operator action, separate from schema migration, and never overwrites users.
func provisionDataAdmin(ctx context.Context, db *pgxpool.Pool, passwordHash string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("provisioning unavailable")
	}
	defer tx.Rollback(ctx)
	var appID, roleID string
	if err = tx.QueryRow(ctx, `SELECT a.id::text,p.id::text FROM aplikasi a,peran p WHERE a.kode='main-portal' AND a.aktif AND p.kode='admin_data_manager' FOR SHARE OF a,p`).Scan(&appID, &roleID); err != nil {
		return fmt.Errorf("reviewed admin role or application unavailable")
	}
	var id string
	if err = tx.QueryRow(ctx, `INSERT INTO pengguna(nama_pengguna,nama_tampilan,jabatan,status_akun,hash_kata_sandi) VALUES('admin_data','Admin Data SNSU','Admin Data','ACTIVE',$1) ON CONFLICT(nama_pengguna) DO NOTHING RETURNING id::text`, passwordHash).Scan(&id); err != nil {
		return fmt.Errorf("admin_data already exists or cannot be created; no existing account was changed")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) VALUES($1::uuid,$2::uuid,$3::uuid)`, id, appID, roleID); err != nil {
		return fmt.Errorf("admin access could not be recorded")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO peristiwa_audit(tindakan,jenis_entitas,entitas_id,data_sesudah) VALUES('admin_data.provision','pengguna',$1,'{"username":"admin_data","role":"admin_data_manager"}'::jsonb)`, id); err != nil {
		return fmt.Errorf("admin action audit unavailable")
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("provisioning outcome unconfirmed; inspect the account before retrying")
	}
	return nil
}
