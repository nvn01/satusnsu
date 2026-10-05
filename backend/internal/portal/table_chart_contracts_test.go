package portal

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestDashboardComparisonKeepsIndependentCohorts(t *testing.T) {
	data := &tableData{Title: "Daftar vs. Sertifikat", AmountCol: -1, DateCol: -1,
		Columns: []tableColumn{{"No. Order", "text"}, {"Sublingkup", "text"}, {"Jenis data", "text"}},
		Records: []tableRow{
			{ID: "requests:1", Cells: []any{"same-order", "Massa", "Daftar (Permohonan)"}, Groups: map[string]string{"Sublingkup": "Massa", "Jenis data": "Daftar (Permohonan)"}},
			{ID: "certificates:1", Cells: []any{"same-order", "Massa", "Sertifikat Disahkan"}, Groups: map[string]string{"Sublingkup": "Massa", "Jenis data": "Sertifikat Disahkan"}},
			{ID: "certificates:2", Cells: []any{"old-order", "Massa", "Sertifikat Disahkan"}, Groups: map[string]string{"Sublingkup": "Massa", "Jenis data": "Sertifikat Disahkan"}},
		}}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Sublingkup")
	applyDashboardChart(data, url.Values{}, dashboardChartContracts["mrq-comparison"])
	if data.Total != 3 || data.Chart.Series[0].Values[0] != 1 || data.Chart.Series[1].Values[0] != 2 || data.Chart.Points[0].Value != 3 {
		t.Fatal("independent registration and authorization cohorts must not be joined or deduplicated by order")
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	assertNativeDashboardSeries(t, workbook, "bar", "clustered", 2)
	if err := workbook.SetCellValue("Data", "C2", "Sertifikat Disahkan"); err != nil {
		t.Fatal(err)
	}
	for cell, want := range map[string]string{"B2": "0", "C2": "3", "D2": "3"} {
		value, err := workbook.CalcCellValue("Diagram", cell)
		if err != nil || value != want {
			t.Fatalf("cohort edit: %s=%s %v, want %s", cell, value, err, want)
		}
	}
}

func TestDashboardScopeMonthIncludesZeroPeriodsAndAllSeries(t *testing.T) {
	source := tableSourceResponse{Columns: []string{"No. Sertifikat", "Sublingkup", "Tgl Pengesahan"}, Records: []map[string]any{
		{"id": "1", "cells": []any{"one", "Massa", "2026-01-05"}, "details": []any{}},
		{"id": "2", "cells": []any{"two", "Tekanan", "2026-01-06"}, "details": []any{}},
		{"id": "3", "cells": []any{"three", "Volume", "2026-09-01"}, "details": []any{}},
	}}
	query := url.Values{"view": {"mrq"}, "metric": {"certificates"}}
	data := normalizeTable("mrq", query, source)
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bulan")
	applyDashboardChart(data, query, dashboardChartContracts["mrq-scope-months"])
	if len(data.Chart.Points) != 12 || len(data.Chart.Series) != 8 || data.Chart.Points[0].Value != 2 || data.Chart.Points[8].Value != 1 || data.Chart.Points[11].Value != 0 {
		t.Fatalf("monthly export lost periods or scopes: %+v", data.Chart)
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	assertNativeDashboardSeries(t, workbook, "col", "stacked", 8)
	for cell, want := range map[string]string{"B2": "1", "C2": "1", "E10": "1", "J2": "2", "J10": "1", "J13": "0"} {
		value, err := workbook.GetCellValue("Diagram", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("initial eight-series cache: %s=%s %v, want %s", cell, value, err, want)
		}
	}
	if err := workbook.SetCellValue("Data", "C2", time.Date(2026, 2, 12, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	} // 12 February 2026
	for cell, want := range map[string]string{"B2": "0", "B3": "1", "J2": "1", "J3": "1"} {
		value, err := workbook.CalcCellValue("Diagram", cell)
		if err != nil || value != want {
			t.Fatalf("date edit: %s=%s %v, want %s", cell, value, err, want)
		}
	}
}

func TestDashboardRanksAndKnownTargetDenominator(t *testing.T) {
	data := &tableData{AmountCol: -1, DateCol: -1, Records: []tableRow{}}
	for index := 0; index < 15; index++ {
		for count := 0; count <= index; count++ {
			data.Records = append(data.Records, tableRow{Cells: []any{fmt.Sprint(index)}, Groups: map[string]string{"Alat Pelanggan": fmt.Sprintf("Alat %02d", index)}})
		}
	}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Alat Pelanggan")
	applyDashboardChart(data, url.Values{}, dashboardChartContracts["sparta-instruments"])
	if data.Total != 120 || len(data.Chart.Points) != 8 || data.Chart.Points[0].Label != "Alat 14" || data.Chart.Points[7].Label != "Alat 07" || data.Chart.Points[7].Remainder {
		t.Fatal("top-eight plot must preserve all Data rows without a synthetic remainder")
	}
	data.Records = []tableRow{}
	for _, status := range []string{"Sesuai target", "Melewati target", "Tanpa target"} {
		data.Records = append(data.Records, tableRow{Groups: map[string]string{"Bidang": "Massa", "Kepatuhan target": status}})
	}
	data.Chart = buildTableChart(data, "Bidang")
	applyDashboardChart(data, url.Values{}, dashboardChartContracts["sparta-target"])
	if len(data.Chart.Series) != 2 || data.Chart.Points[0].Value != 2 || data.Chart.Series[0].Values[0] != 1 {
		t.Fatal("target percentage must be 1/2 known targets, never 1/3 including a missing target")
	}
	for _, query := range []url.Values{
		{"view": {"mrq"}, "metric": {"requests"}, "chartId": {"mrq-comparison"}},
		{"view": {"sparta"}, "chartId": {"unknown"}},
		{"view": {"mrq"}, "kind": {"executor"}, "chartId": {"activity-months"}},
	} {
		if _, _, err := resolveDashboardChart(query); err == nil {
			t.Fatalf("mismatched source accepted: %v", query)
		}
	}
}

func TestDashboardActivityBillingCountsEventsRatherThanMoney(t *testing.T) {
	data := &tableData{AmountCol: 0, DateCol: -1, Records: []tableRow{
		{Cells: []any{float64(500000)}, Date: "2025-01-01", Groups: map[string]string{"Bulan": "2025-01"}},
		{Cells: []any{float64(750000)}, Date: "2026-01-01", Groups: map[string]string{"Bulan": "2026-01"}},
	}}
	query := url.Values{"view": {"activities"}, "kind": {"billing"}, "chartId": {"activity-months"}}
	contract, _, err := resolveDashboardChart(query)
	if err != nil {
		t.Fatal(err)
	}
	data.Chart = buildTableChart(data, "Bulan")
	applyDashboardChart(data, query, contract)
	if data.Chart.Currency || data.Chart.Points[0].Value != 2 || data.Chart.Points[0].Label != "Jan" || len(data.Chart.Points) != 12 {
		t.Fatal("monthly billing chart counts source events, not billed rupiah")
	}
	for _, kind := range []string{"pelaksana", "penyelia", "target-selesai", "target-terima", "revisi", "billing"} {
		query.Set("kind", kind)
		if _, _, err := resolveDashboardChart(query); err != nil {
			t.Fatalf("source activity kind %s: %v", kind, err)
		}
	}
}

func TestDashboardMonthSelectionMatchesTheVisibleCalendarLabels(t *testing.T) {
	query := url.Values{"view": {"activities"}, "kind": {"pelaksana"}, "chartId": {"activity-months"}}
	contract, _, err := resolveDashboardChart(query)
	if err != nil {
		t.Fatal(err)
	}
	fixture := func() *tableData {
		data := &tableData{AmountCol: -1, DateCol: -1, SourceTotal: 4, Groups: []string{"Bulan"}, Records: []tableRow{
			{ID: "old-july", Date: "2025-07-01", Groups: map[string]string{"Bulan": "2025-07"}},
			{ID: "new-july", Date: "2026-07-02", Groups: map[string]string{"Bulan": "2026-07"}},
			{ID: "august", Date: "2026-08-02", Groups: map[string]string{"Bulan": "2026-08"}},
			{ID: "undated", Groups: map[string]string{"Bulan": "Tanpa tanggal"}},
		}}
		normalizeDashboardChartPeriod(data, contract)
		buildTableFilterOptions(data)
		return data
	}
	data := fixture()
	if len(data.Facets) != 1 || len(data.Facets[0].Options) != 13 {
		t.Fatal("all twelve calendar labels and the undated source option must remain available")
	}
	query.Set("filters", `{"Bulan":["Jul"]}`)
	if err := filterTableFacets(data, query); err != nil {
		t.Fatal(err)
	}
	filterTable(data, "", "", "")
	data.Chart = buildTableChart(data, "Bulan")
	applyDashboardChart(data, query, contract)
	if data.Total != 2 || data.SourceTotal != 4 || len(data.Chart.Points) != 1 || data.Chart.Points[0].Label != "Jul" || data.Chart.Points[0].Value != 2 {
		t.Fatal("the visible July mark must filter July events across source years")
	}
	if data.Records[0].Date != "2025-07-01" || data.Records[1].Date != "2026-07-02" || len(data.Facets[0].Options) != 13 {
		t.Fatal("calendar filtering must retain original event dates and complete source options")
	}
	data = fixture()
	query.Set("filters", `{"Bulan":["Nov"]}`)
	if err := filterTableFacets(data, query); err != nil || len(data.Records) != 0 {
		t.Fatalf("an empty visible month must be selectable: %v", err)
	}
	data = fixture()
	query.Set("filters", `{"Bulan":["2026-07"]}`)
	if err := filterTableFacets(data, query); err == nil {
		t.Fatal("the year-month format must not replace a month-of-year chart label")
	}
}

func assertNativeDashboardSeries(t *testing.T, workbook *excelize.File, direction, grouping string, count int) {
	t.Helper()
	var chart struct {
		Bar struct {
			Direction struct {
				Value string `xml:"val,attr"`
			} `xml:"barDir"`
			Grouping struct {
				Value string `xml:"val,attr"`
			} `xml:"grouping"`
			Series []struct{} `xml:"ser"`
		} `xml:"chart>plotArea>barChart"`
	}
	if err := xml.Unmarshal(workbookExportParts(t, workbook)["xl/charts/chart1.xml"], &chart); err != nil {
		t.Fatal(err)
	}
	if chart.Bar.Direction.Value != direction || chart.Bar.Grouping.Value != grouping || len(chart.Bar.Series) != count {
		t.Fatalf("native presentation: %+v", chart.Bar)
	}
}
