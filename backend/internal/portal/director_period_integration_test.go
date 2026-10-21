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

func TestIsolatedDeputyYearSelection(t *testing.T) {
	connection := os.Getenv("CMC_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("isolated source copy only")
	}
	db, err := pgxpool.New(context.Background(), connection)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(context.Background(), "SELECT current_database()").Scan(&name); err != nil || !strings.HasPrefix(name, "p03_test") {
		t.Fatal("isolated database required")
	}
	h := New("main-portal", db)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	for _, base := range []string{"view=history&group=Bidang", "view=services&metric=requests&group=Jenis+Layanan", "view=services&metric=materials&group=Produk+BA", "view=recap&metric=frequency&snapshot=july&group=Kelompok+Pelanggan", "view=services&metric=request-outcomes&group=Status+sumber"} {
		t.Run(base, func(t *testing.T) {
			read := func(year string) tableData {
				res := feedbackTestCall(h, deputy, "GET", "/api/table-view?"+base+"&year="+year+"&compareYears=1&pageSize=100", nil)
				if res.Code != 200 {
					t.Fatalf("%d %s", res.Code, res.Body.String())
				}
				var d tableData
				if err := json.Unmarshal(res.Body.Bytes(), &d); err != nil {
					t.Fatal(err)
				}
				return d
			}
			a, b, both := read("2023"), read("2026"), read("2023%2C2026")
			if both.Total != a.Total+b.Total {
				t.Fatalf("cohorts overlap or middle years included: %d != %d+%d", both.Total, a.Total, b.Total)
			}
			if len(both.Period.SelectedYears) != 2 {
				t.Fatal("selection metadata lost", both.Period)
			}
			if both.OutcomeContext != nil && both.OutcomeContext.Population != a.OutcomeContext.Population+b.OutcomeContext.Population {
				t.Fatal("selected-year population does not match the selected registration cohorts", both.OutcomeContext)
			}
			x := feedbackTestCall(h, deputy, "GET", "/api/table-view/export?"+base+"&year=2023%2C2026&compareYears=1&format=xlsx&exportScope=all", nil)
			if x.Code != 200 {
				t.Fatalf("export %d %s", x.Code, x.Body.String())
			}
			book, err := excelize.OpenReader(bytes.NewReader(x.Body.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			defer book.Close()
			rows, err := book.GetRows("Data")
			if err != nil || len(rows) != both.Total+1 {
				t.Fatalf("export row selection differs: %d vs %d, %v", len(rows), both.Total+1, err)
			}
		})
	}
	for _, raw := range []string{"2026%2C0", "2026%2C2026", "wrong"} {
		x := feedbackTestCall(h, deputy, "GET", "/api/table-view?view=history&group=Tahun&year=0&years="+raw, nil)
		if x.Code != 400 {
			t.Fatal("invalid period accepted", x.Code)
		}
	}
	for _, raw := range []string{"2023%2C2026", "0"} {
		x := feedbackTestCall(h, deputy, "GET", "/api/analytics/executive?years="+raw, nil)
		if x.Code != 200 {
			t.Fatalf("summary %d %s", x.Code, x.Body.String())
		}
		var data executivePeriodData
		if err := json.Unmarshal(x.Body.Bytes(), &data); err != nil || len(data.Comparison) == 0 {
			t.Fatal("missing yearly comparison", err)
		}
	}
}
