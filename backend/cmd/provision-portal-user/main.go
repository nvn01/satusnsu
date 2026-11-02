// Provision only reviewed account identities. Input arrives on stdin and is
// never logged or passed as a CLI argument. Existing passwords are not reset.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

func run() error {
	var input struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		Laboratory string `json:"laboratory"`
	}
	decoder := json.NewDecoder(io.LimitReader(os.Stdin, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || len(input.Password) < 7 || len(input.Password) > 256 {
		return fmt.Errorf("invalid provisioning input")
	}
	role := ""
	name := ""
	switch input.Username {
	case "00120":
		role = "snsu_tk_director"
		name = "Aditya Achmadi"
	case "00130":
		role = "snsu_deputy"
		name = "Y. Kristianto Widiwardono"
	case "00400":
		role = "service_followup_mrb"
		name = "PIC Tim Layanan MRB (sementara)"
	case "00500":
		role = "cooperation_snsu"
		name = "PIC Tim Kerja Sama SNSU (sementara)"
	case "00600":
		role = "akip_reviewer"
		name = akipTeamName
	case "00700", "00800":
		identity, err := reviewedUPIdentity(input.Username, input.Laboratory)
		if err != nil {
			return err
		}
		role, name = "up_pic", identity.Name
	case "admin_data":
		role = "admin_data_manager"
		name = "Admin Data SNSU"
	default:
		return fmt.Errorf("account is outside the reviewed provisioning scope")
	}
	if role != "up_pic" && input.Laboratory != "" {
		return fmt.Errorf("laboratory mapping is outside this provisioning scope")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash := argon2.IDKey([]byte(input.Password), salt, 3, 64*1024, 2, 32)
	encoded := fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("database unavailable")
	}
	defer db.Close()
	if role == "up_pic" {
		identity, _ := reviewedUPIdentity(input.Username, input.Laboratory)
		if err := provisionUPPIC(ctx, db, identity, encoded); err != nil {
			return err
		}
		fmt.Printf("Provisioned %s (%s, %s)\n", input.Username, role, identity.Laboratory)
		return nil
	}
	if input.Username == "00600" {
		if err := provisionAkipTeam(ctx, db, encoded); err != nil {
			return err
		}
		fmt.Printf("Provisioned %s (%s)\n", input.Username, role)
		return nil
	}
	if input.Username == "admin_data" {
		if err := provisionDataAdmin(ctx, db, encoded); err != nil {
			return err
		}
		fmt.Printf("Provisioned %s (%s)\n", input.Username, role)
		return nil
	}
	result, err := db.Exec(ctx, `UPDATE pengguna u SET hash_kata_sandi=$1,diperbarui_pada=now()
  WHERE u.nama_pengguna=$2 AND u.nama_tampilan=$3 AND u.hash_kata_sandi IS NULL AND u.status_akun='ACTIVE'
  AND EXISTS (SELECT 1 FROM hak_akses g JOIN peran p ON p.id=g.peran_id JOIN aplikasi a ON a.id=g.aplikasi_id
    WHERE g.pengguna_id=u.id AND g.aktif AND a.kode='main-portal' AND p.kode=$4)`, encoded, input.Username, name, role)
	if err != nil {
		return fmt.Errorf("provisioning failed")
	}
	if result.RowsAffected() != 1 {
		return fmt.Errorf("account absent, mismatched, or already provisioned")
	}
	fmt.Printf("Provisioned %s (%s)\n", input.Username, role)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
