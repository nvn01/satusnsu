package portal

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestIsolatedDirectorPeriodWidgets(t *testing.T) {
	connection := os.Getenv("CMC_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated source copy only")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil || !strings.HasPrefix(name, "p03_test") {
		t.Fatal("Refusing fixtures outside isolated database")
	}
	handler := New("main-portal", db)
	director := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	pic := feedbackTestUser(t, db, "lab_staff", "", false)
	for _, tc := range []struct {
		query string
		total int
	}{
		{"view=cmc&metric=inventory&group=Laboratorium", 75},
		{"view=cmc&metric=inventory&group=Laboratorium&field=massa&year=2025", 40},
		{"view=cmc&metric=inventory&group=Laboratorium&q=APMP-M-ID-00000LU4-2", 1},
		{"view=cmc&metric=submissions&group=Status&year=0", 8},
		{"view=cmc&metric=submissions&group=Status&year=2025", 7},
		{"view=cmc&metric=submissions&group=Status&year=2026", 1},
		{"view=budget-outputs&group=Rincian+Output&year=2026", 3},
		{"view=budget-outputs&group=Rincian+Output&year=2025", 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			response := feedbackTestCall(handler, director, "GET", "/api/table-view?"+tc.query, nil)
			if response.Code != 200 {
				t.Fatalf("%d %s", response.Code, response.Body.String())
			}
			var result tableData
			if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Total != tc.total {
				t.Fatal("wrong count", result.Total, err)
			}
			if tc.total > 0 && len(result.Facets) == 0 {
				t.Fatal("missing common table filters")
			}
			exported := feedbackTestCall(handler, director, "GET", "/api/table-view/export?"+tc.query+"&format=xlsx&exportScope=all", nil)
			if exported.Code != 200 {
				t.Fatalf("export %d %s", exported.Code, exported.Body.String())
			}
			workbook, err := excelize.OpenReader(bytes.NewReader(exported.Body.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			defer workbook.Close()
			if len(workbook.GetSheetList()) < 2 {
				t.Fatal("common Data/Diagram workbook missing")
			}
			rows, err := workbook.GetRows("Data")
			if err != nil || len(rows) < tc.total {
				t.Fatal("incomplete workbook", len(rows), err)
			}
		})
	}
	for _, session := range []feedbackTestSession{tk, pic, {}} {
		for _, query := range []string{"view=cmc&metric=inventory&directorate=mrb", "view=budget-outputs&directorate=mrb"} {
			response := feedbackTestCall(handler, session, "GET", "/api/table-view?"+query, nil)
			if response.Code != 401 && response.Code != 403 {
				t.Fatal("role boundary widened", response.Code)
			}
		}
	}
}
