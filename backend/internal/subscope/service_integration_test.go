package subscope

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestIsolatedServiceResolverMatchesAggregateRequestIdentities(t *testing.T) {
	connection := os.Getenv("SISTU_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated database only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || !strings.HasPrefix(name, "p02_test") {
		t.Fatal("Refusing non-isolated database", err)
	}
	var lab string
	if err = db.QueryRow(ctx, `SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'`).Scan(&lab); err != nil {
		t.Fatal(err)
	}
	ids := []string{lab}
	options, err := Options(ctx, db, ids)
	if err != nil || len(options) == 0 {
		t.Fatal("canonical source groups not available", err)
	}
	for _, selection := range []Selection{{Subscope: options[0].Code}, {Subscope: "unmapped"}} {
		resolver, loadErr := LoadServiceResolver(ctx, db, ids, selection.Subscope, selection.Measurement)
		if loadErr != nil {
			t.Fatal(loadErr)
		}
		rows, queryErr := db.Query(ctx, `SELECT DISTINCT f.id::text,COALESCE(s.kode,'unmapped') FROM subscope_service_facts f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id WHERE f.lab=ANY($1::uuid[])`, ids)
		if queryErr != nil {
			t.Fatal(queryErr)
		}
		expected := map[string]bool{}
		for rows.Next() {
			var id, group string
			if err = rows.Scan(&id, &group); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			expected[id] = expected[id] || group == selection.Subscope
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			t.Fatal(err)
		}
		for id, want := range expected {
			if resolver.Match("REQUEST", id) != want {
				t.Fatal("request resolver and aggregate attribution differ", id)
			}
			if resolver.Match("DOCUMENT", id) {
				t.Fatal("service projection acquired operational document identities")
			}
		}
	}
	if _, err = LoadServiceResolver(ctx, db, ids, "not-a-group", ""); err == nil {
		t.Fatal("invalid group silently broadened the service cohort")
	}
}
