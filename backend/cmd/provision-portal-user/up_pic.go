package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type upIdentity struct{ Username, Name, Laboratory string }

func reviewedUPIdentity(username, laboratory string) (upIdentity, error) {
	identity := upIdentity{Username: username}
	switch username {
	case "00700":
		identity.Name, identity.Laboratory = "PIC UP Kimia (sementara)", "SNSU-KIMIA"
	case "00800":
		identity.Name, identity.Laboratory = "PIC UP Biologi (sementara)", "SNSU-BIOLOGI"
	default:
		return upIdentity{}, fmt.Errorf("UP identity is outside the reviewed scope")
	}
	if laboratory != identity.Laboratory {
		return upIdentity{}, fmt.Errorf("UP laboratory does not match the reviewed identity")
	}
	return identity, nil
}

// Creation is atomic and accepts only the two reviewed identities. Existing
// users, grants, memberships and password hashes are never changed or adopted.
func provisionUPPIC(ctx context.Context, db *pgxpool.Pool, identity upIdentity, passwordHash string) error {
	approved, err := reviewedUPIdentity(identity.Username, identity.Laboratory)
	if err != nil || identity != approved || passwordHash == "" {
		return fmt.Errorf("UP provisioning input is outside the reviewed scope")
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("provisioning unavailable")
	}
	defer tx.Rollback(ctx)
	var appID, roleID, labID string
	if err = tx.QueryRow(ctx, `SELECT a.id::text,p.id::text,l.id::text FROM aplikasi a,peran p,laboratorium l WHERE a.kode='main-portal' AND a.aktif AND p.kode='up_pic' AND l.kode=$1 AND l.aktif FOR SHARE OF a,p,l`, identity.Laboratory).Scan(&appID, &roleID, &labID); err != nil {
		return fmt.Errorf("reviewed UP role, laboratory or application unavailable")
	}
	var id string
	if err = tx.QueryRow(ctx, `INSERT INTO pengguna(nama_pengguna,nama_tampilan,jabatan,status_akun,hash_kata_sandi) VALUES($1,$2,'PIC Uji Profisiensi','ACTIVE',$3) ON CONFLICT(nama_pengguna) DO NOTHING RETURNING id::text`, identity.Username, identity.Name, passwordHash).Scan(&id); err != nil {
		return fmt.Errorf("UP username already exists or cannot be created; no existing account was changed")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) VALUES($1::uuid,$2::uuid,$3::uuid)`, id, appID, roleID); err != nil {
		return fmt.Errorf("UP access could not be recorded")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO keanggotaan_laboratorium(pengguna_id,laboratorium_id,jabatan_keanggotaan,utama,mulai_pada) VALUES($1::uuid,$2::uuid,'PIC Uji Profisiensi',true,current_date)`, id, labID); err != nil {
		return fmt.Errorf("UP laboratory membership could not be recorded")
	}
	audit, _ := json.Marshal(map[string]string{"username": identity.Username, "role": "up_pic", "laboratory": identity.Laboratory})
	if _, err = tx.Exec(ctx, `INSERT INTO peristiwa_audit(tindakan,jenis_entitas,entitas_id,data_sesudah) VALUES('up_pic.provision','pengguna',$1,$2::jsonb)`, id, audit); err != nil {
		return fmt.Errorf("UP action audit unavailable")
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("provisioning outcome unconfirmed; inspect the account before retrying")
	}
	return nil
}
