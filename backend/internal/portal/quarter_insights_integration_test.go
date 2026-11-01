package portal

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

func TestIsolatedQuarterInsightSourceAndAccess(t *testing.T) {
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
		t.Fatal("refusing nonisolated database", err)
	}
	handler := New("main-portal", db)
	mrb := feedbackTestUser(t, db, "snsu_mrb_director", "", false)
	deputy := feedbackTestUser(t, db, "snsu_deputy", "", false)
	tk := feedbackTestUser(t, db, "snsu_tk_director", "", false)
	var massaID string
	if err = db.QueryRow(ctx, "SELECT id::text FROM laboratorium WHERE kode='SNSU-MASSA'").Scan(&massaID); err != nil {
		t.Fatal(err)
	}
	pic := feedbackTestUser(t, db, "lab_staff", massaID, false)
	read := func(actor feedbackTestSession, query string) tableData {
		t.Helper()
		response := feedbackTestCall(handler, actor, "GET", "/api/table-view?"+query, nil)
		if response.Code != 200 {
			t.Fatalf("%s -> %d %s", query, response.Code, response.Body.String())
		}
		var data tableData
		if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	for _, actor := range []feedbackTestSession{mrb, deputy} {
		query := "view=mrb&metric=pnbp-quarterly&group=Kategori&year=2026"
		data := read(actor, query)
		if data.Total != 60 || len(data.QuarterCoverage) != 4 {
			t.Fatal("literal lab-month population changed", data.Total)
		}
		for i, want := range []float64{303469800, 518714400, 519764000} {
			if data.QuarterCoverage[i].Value == nil || *data.QuarterCoverage[i].Value != want || data.QuarterCoverage[i].Status != "partial" {
				t.Fatalf("pinned source quarter%d %+v", i+1, data.QuarterCoverage[i])
			}
		}
		if data.QuarterCoverage[3].Value != nil || !data.Chart.Points[3].Missing {
			t.Fatal("Q4missing changed to0")
		}
		exported := feedbackTestCall(handler, actor, "GET", "/api/table-view/export?"+query+"&format=xlsx&exportScope=all", nil)
		if exported.Code != 200 {
			t.Fatalf("quarter export%d %s", exported.Code, exported.Body.String())
		}
		book, err := excelize.OpenReader(bytes.NewReader(exported.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		if value, _ := book.GetCellValue("Diagram", "B4", excelize.Options{RawCellValue: true}); value != "519764000" {
			t.Fatal("actualXLSX source sum changed", value)
		}
		if value, _ := book.GetCellValue("Diagram", "B5"); value != "" {
			t.Fatal("actualXLSX missing quarter became zero")
		}
		_ = book.Close()
	}
	var expected int
	if err = db.QueryRow(ctx, `SELECT count(*) FROM fakta_sertifikat f WHERE extract(year FROM f.tanggal_pengesahan)=2026 AND `+certificateScopeSQL("f", 1), "SNSU_MRB").Scan(&expected); err != nil {
		t.Fatal(err)
	}
	certs := read(mrb, "view=history&chartId=history-quarters&group=Triwulan&year=2026")
	count := 0.0
	for _, item := range certs.QuarterCoverage {
		if item.Value != nil {
			count += *item.Value
		}
	}
	if count != float64(expected) || certs.Total != expected {
		t.Fatal("quarter totals differ from authorization-date population", count, expected, certs.Total)
	}
	var group string
	if err = db.QueryRow(ctx, `SELECT s.kode FROM subscope_service_facts v JOIN laboratorium l ON l.id=v.lab JOIN sub_lingkup_laboratorium s ON s.id=v.subscope_id WHERE l.kode='SNSU-MASSA' AND extract(year FROM v.authorized_on)=2026 GROUP BY s.kode ORDER BY count(DISTINCT v.certificate_no) DESC,s.kode LIMIT 1`).Scan(&group); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `SELECT count(DISTINCT v.certificate_no) FROM subscope_service_facts v JOIN laboratorium l ON l.id=v.lab JOIN sub_lingkup_laboratorium s ON s.id=v.subscope_id JOIN fakta_sertifikat f ON f.nomor_sertifikat=v.certificate_no WHERE l.kode='SNSU-MASSA' AND s.kode=$1 AND extract(year FROM v.authorized_on)=2026 AND `+certificateScopeSQL("f", 2), group, "SNSU_MRB").Scan(&expected); err != nil {
		t.Fatal(err)
	}
	selected := read(mrb, "view=history&chartId=history-quarters&group=Triwulan&year=2026&field=massa&subscope="+url.QueryEscape(group))
	if expected <= 0 || selected.Total != expected {
		t.Fatal("selected subscopes did not narrow certificate forming rows", selected.Total, expected)
	}
	for _, tc := range []struct {
		actor feedbackTestSession
		query string
		code  int
	}{
		{mrb, "view=history&chartId=history-quarters&year=2026&field=massa&subscope=unknown", 400},
		{mrb, "view=history&chartId=history-quarters&year=2026&directorate=tk", 403},
		{deputy, "view=mrb&metric=pnbp-quarterly&year=2026&directorate=tk", 403},
		{tk, "view=mrb&metric=pnbp-quarterly&year=2026", 403},
		{pic, "view=history&chartId=history-quarters&year=2026", 403},
	} {
		response := feedbackTestCall(handler, tc.actor, "GET", "/api/table-view?"+tc.query, nil)
		if response.Code != tc.code {
			t.Fatal("quarter scope/selection boundary", tc.query, response.Code, tc.code)
		}
	}
}
