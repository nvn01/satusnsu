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

func TestIsolatedSubscopeStalePinnedSourceUsesCurrentProvenance(t *testing.T) {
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
	var name, lab string
	_ = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name)
	if !strings.HasPrefix(name, "p02_test") {
		t.Fatal("isolated database required")
	}
	_ = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab)
	pic := fixture(t, db, "lab_staff", lab, false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	input := CapabilityInput{Common: Common{LaboratoryID: lab, RequestID: testID()}, Kind: "METHOD", Code: "PIN-" + testID(),
		Title: "Version-pinned mapping fixture", Fields: []string{"Massa"}, State: "DRAFT", Source: "Original method source", MethodSource: "REFERENCE"}
	response := call(mux, pic, "POST", "/api/sistu/capabilities", input)
	code(t, response, 201)
	id := mutationID(t, response)
	var version, group, detail string
	_ = db.QueryRow(ctx, `SELECT id::text FROM versi_kapabilitas WHERE rekaman_id=$1::uuid`, id).Scan(&version)
	_ = db.QueryRow(ctx, `SELECT s.id::text,d.id::text FROM sub_lingkup_laboratorium s JOIN jenis_pengukuran_sublingkup d ON d.sub_lingkup_id=s.id WHERE s.laboratorium_id=$1::uuid AND s.kode='massa' AND d.kode='massa'`, lab).Scan(&group, &detail)
	_, err = db.Exec(ctx, `INSERT INTO riwayat_pemetaan_sublingkup(laboratorium_id,jenis_entitas,entitas_id,versi_sumber_id,revisi,permintaan_id,hash_permintaan,sub_lingkup_ids,jenis_pengukuran_ids,status,dasar,referensi_sumber) VALUES($1::uuid,'CAPABILITY',$2::uuid,$3::uuid,1,$4::uuid,'fixture',ARRAY[$5::uuid],ARRAY[$6::uuid],'MAPPED','Old pinned mapping basis','Old pinned source')`, lab, id, version, testID(), group, detail)
	if err != nil {
		t.Fatal(err)
	}
	input.Revision = 1
	input.RequestID = testID()
	input.Fields = []string{"Tekanan"}
	input.Source = "Current method source"
	code(t, call(mux, pic, "PUT", "/api/sistu/capabilities/"+id, input), 200)
	response = call(mux, pic, "GET", "/api/sistu/subscopes/mappings?lab="+lab+"&kind=CAPABILITY&q="+id, nil)
	code(t, response, 200)
	var payload struct {
		Items []MappingItem `json:"items"`
	}
	if err = json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Items) != 1 {
		t.Fatal("mapping identity not found", response.Body.String())
	}
	item := payload.Items[0]
	if item.Revision != 1 || item.Source != input.Source || strings.Contains(item.Basis, "Old pinned") || len(item.Subscopes) != 1 || item.Subscopes[0] != "tekanan" {
		t.Fatal("stale mapping provenance leaked", item)
	}
}
