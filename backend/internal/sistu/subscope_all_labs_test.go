package sistu

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
	"github.com/xuri/excelize/v2"
)

// The source-backed migration is exercised against an isolated production
// restore. Fixtures create only test identities/grants in that restore.
func TestIsolatedSubscopesAcrossAllLaboratories(t *testing.T) {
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
	var database string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&database); err != nil || !strings.HasPrefix(database, "p02_test") {
		t.Fatal("isolated database required")
	}
	mrb := fixture(t, db, "snsu_mrb_director", "", false)
	tk := fixture(t, db, "snsu_tk_director", "", false)
	deputy := fixture(t, db, "snsu_deputy", "", false)
	mux := http.NewServeMux()
	Register(mux, db, "main-portal")
	type laboratory struct{ id, code, directorate string }
	labs := []laboratory{}
	records, err := db.Query(ctx, `SELECT id::text,kode,kode_direktorat::text FROM laboratorium WHERE aktif ORDER BY kode`)
	if err != nil {
		t.Fatal(err)
	}
	for records.Next() {
		var lab laboratory
		if err = records.Scan(&lab.id, &lab.code, &lab.directorate); err != nil {
			t.Fatal(err)
		}
		labs = append(labs, lab)
	}
	if err = records.Err(); err != nil {
		t.Fatal(err)
	}
	records.Close()
	if len(labs) != 10 {
		t.Fatalf("expected all ten source laboratories, got %d", len(labs))
	}
	for _, lab := range labs {
		t.Run(lab.code, func(t *testing.T) {
			director, foreign := mrb, tk
			if lab.directorate == "SNSU_TK" {
				director, foreign = tk, mrb
			}
			path := "/api/sistu/subscopes?year=2026&lab=" + lab.id
			response := call(mux, director, "GET", path, nil)
			code(t, response, http.StatusOK)
			var summary subscope.Summary
			if err := json.Unmarshal(response.Body.Bytes(), &summary); err != nil {
				t.Fatal(err)
			}
			if len(summary.Options) == 0 {
				t.Fatal("source-backed laboratory has no dictionary")
			}
			var expectedRequests, expectedCertificates int64
			err := db.QueryRow(ctx, `SELECT count(DISTINCT p.id) FILTER(WHERE p.tanggal_daftar >= '2026-01-01' AND p.tanggal_daftar < '2027-01-01'),count(DISTINCT c.nomor_sertifikat) FILTER(WHERE c.tanggal_pengesahan >= '2026-01-01' AND c.tanggal_pengesahan < '2027-01-01') FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id LEFT JOIN fakta_sertifikat c ON c.permohonan_id=p.id WHERE COALESCE(p.laboratorium_id,k.laboratorium_id)=$1::uuid AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber`, lab.id).Scan(&expectedRequests, &expectedCertificates)
			if err != nil {
				t.Fatal(err)
			}
			var requests, certificates int64
			for _, row := range summary.Rows {
				if row.LaboratoryID != lab.id {
					t.Fatal("aggregate crossed laboratory boundary", row)
				}
				requests += row.Services.Requests
				certificates += row.Services.Certificates
			}
			if requests != expectedRequests || certificates != expectedCertificates {
				t.Fatalf("classification changed source totals: got %d/%d want %d/%d", requests, certificates, expectedRequests, expectedCertificates)
			}
			code(t, call(mux, foreign, "GET", path, nil), http.StatusForbidden)
			code(t, call(mux, director, "GET", "/api/sistu/subscopes/mappings?lab="+lab.id, nil), http.StatusForbidden)
			code(t, call(mux, deputy, "GET", path, nil), http.StatusOK)
			for _, option := range summary.Options {
				filtered, err := subscope.Load(ctx, db, []string{lab.id}, []int{2026}, option.Code, "")
				if err != nil {
					t.Fatal(option.Code, err)
				}
				if len(filtered.Rows) != 1 || filtered.Rows[0].Code != option.Code {
					t.Fatal("group selection does not return its own row", option.Code, filtered.Rows)
				}
				for _, detail := range option.Measurements {
					if err = subscope.ValidateSelection(summary.Options, subscope.Selection{Subscope: option.Code, Measurement: detail.Code}); err != nil {
						t.Fatal(option.Code, detail.Code, err)
					}
				}
			}
			download := call(mux, director, "GET", "/api/sistu/subscopes/export?year=2026&lab="+lab.id, nil)
			code(t, download, http.StatusOK)
			book, err := excelize.OpenReader(bytes.NewReader(download.Body.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			defer book.Close()
			rows, err := book.GetRows("Ringkasan Sublingkup")
			if err != nil || len(rows) != len(summary.Rows)+3 {
				t.Fatal("workbook diverged from the selected aggregate", err, len(rows))
			}
			if len(book.GetSheetList()) != 3 {
				t.Fatal("aggregate export should retain summary, coverage and definitions")
			}
		})
	}
	// A PIC at a second laboratory uses the same editor/query, with membership
	// checks. Having a new dictionary does not grant access to somebody else's lab.
	pic := fixture(t, db, "lab_staff", labs[0].id, false)
	code(t, call(mux, pic, "GET", "/api/sistu/subscopes/mappings?kind=CATALOG&lab="+labs[0].id, nil), http.StatusOK)
	code(t, call(mux, pic, "GET", "/api/sistu/subscopes/mappings?kind=CATALOG&lab="+labs[1].id, nil), http.StatusForbidden)
	code(t, call(mux, session{}, "GET", "/api/sistu/subscopes", nil), http.StatusUnauthorized)
}
