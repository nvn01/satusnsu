package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const akipTeamName = "PIC Tim AKIP SNSU (sementara)"

// This reviewed generic identity receives AKIP editing/review/publication only.
// A conflicting or previously provisioned identity is never renamed or reset.
func provisionAkipTeam(ctx context.Context, db *pgxpool.Pool, encoded string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("provisioning unavailable")
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO pengguna(nama_pengguna,nama_tampilan,status_akun) VALUES('00600',$1,'ACTIVE') ON CONFLICT(nama_pengguna) DO NOTHING`, akipTeamName)
	if err != nil {
		return fmt.Errorf("provisioning failed")
	}
	var id, name, status string
	var existing *string
	err = tx.QueryRow(ctx, `SELECT id::text,nama_tampilan,status_akun::text,hash_kata_sandi FROM pengguna WHERE nama_pengguna='00600' FOR UPDATE`).Scan(&id, &name, &status, &existing)
	if err != nil || name != akipTeamName || status != "ACTIVE" || existing != nil {
		return fmt.Errorf("account mismatched or already provisioned")
	}
	var application, role string
	err = tx.QueryRow(ctx, `SELECT a.id::text,p.id::text FROM aplikasi a,peran p WHERE a.kode='main-portal' AND a.aktif AND p.kode='akip_reviewer'`).Scan(&application, &role)
	if err != nil {
		return fmt.Errorf("AKIP role is not ready")
	}
	_, err = tx.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) VALUES($1::uuid,$2::uuid,$3::uuid) ON CONFLICT(pengguna_id,aplikasi_id,peran_id) DO NOTHING`, id, application, role)
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE pengguna SET hash_kata_sandi=$2,diperbarui_pada=now() WHERE id=$1::uuid AND hash_kata_sandi IS NULL`, id, encoded)
	}
	if err != nil {
		return fmt.Errorf("provisioning failed")
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("provisioning failed")
	}
	return nil
}
