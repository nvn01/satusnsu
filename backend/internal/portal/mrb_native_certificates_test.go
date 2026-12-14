package portal

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestNativeExportColumnsDoNotGrowPerCertificate(t *testing.T) {
	d := &tableData{Columns: []tableColumn{{"Sertifikat", "text"}}}
	for i := 1; i <= 252; i++ {
		o := mrbObservation{Sheet: "tb_pendaftarankalibrasi", Row: i}
		d.Records = append(d.Records, tableRow{Cells: []any{"S.21-" + strconv.Itoa(i)}, SourceTable: o.Sheet, SourceID: strconv.Itoa(i), Details: []mrqField{{Label: mrbSourceCellLabel(o, "attr_nosertifikat"), Value: "S.21-" + strconv.Itoa(i)}}})
	}
	columns, rows := tableExportRows(d)
	if len(columns) != 4 || len(rows) != 252 || rows[251][1] != "S.21-252" || rows[251][3] != "252" {
		t.Fatal("native columns multiplied by source row or lost certificate identity")
	}
	if mrbSourceCellLabel(mrbObservation{Sheet: "SDM", Row: 51}, "D") != "Sel D51" {
		t.Fatal("supplementary workbook source coordinate changed")
	}
}

func TestNativeCertificatesReplaceReportingCalibrationOnly(t *testing.T) {
	b := mrbBook{"Sertifikat": {5: {ID: "old", Cells: map[string]any{"E": 999.0}}, 9: {ID: "bio", Cells: map[string]any{"I": 39.0}}}}
	d := buildMrbPerformance(b, 2)
	native := []mrbObservation{{ID: "native-1", Sheet: "tb_pendaftarankalibrasi", Category: "2021", Year: "2021", Series: "M", Unit: "sertifikat", Value: mrbPointer(1), Subject: "S.21-1"}}
	applyMrbNativeCertificates(&d, native)
	for _, p := range d.Charts {
		if p.ID != "certificates" {
			continue
		}
		if len(p.Observations) != 6 || p.Observations[0].ID != "native-1" || p.Observations[5].Value == nil || *p.Observations[5].Value != 39 || p.Observations[5].Sheet != "Sertifikat" {
			t.Fatal("native certificate rows or supplementary biology provenance lost")
		}
		if *p.Series[0].Values[0] != 1 || !strings.Contains(p.SourceLabel, "SQL SPARTA") || !strings.Contains(p.SourceLabel, "Excel") {
			t.Fatal("calibration still follows workbook aggregate or source is ambiguous")
		}
	}
}

func TestPersonnelAggregateDoesNotInventEmployeeRows(t *testing.T) {
	rows := []tableRow{{Cells: []any{"Metrolog Ahli Pertama", "Jabatan", "", "MRB", 20.0}}}
	metrics := mrbObservationMetrics(rows, "orang", 1)
	if metrics[0].Value != 20 || metrics[0].Unit != "orang" || metrics[1].Value != 1 || len(rows) != 1 {
		t.Fatal("an aggregate people count became a roster")
	}
}

func TestSharedSpartaMonthFiltersRemainEditableAndAcceptZeroBars(t *testing.T) {
	source := tableSourceResponse{Records: []map[string]any{{"authorized": "2026-07-31", "durationDays": 35.0}, {"authorized": "2026-08-01", "durationDays": 22.0}}}
	for _, month := range []string{"2026-07", "2026-10"} {
		d := normalizeTable("sparta", url.Values{}, source)
		buildTableFilterOptions(d)
		buildSpartaChartFacets(d)
		q := url.Values{"filters": {`{"Bulan":["` + month + `"]}`}}
		if err := filterTableFacets(d, q); err != nil {
			t.Fatal(err)
		}
		filterTable(d, "", "", "")
		want := 1
		if month == "2026-10" {
			want = 0
		}
		if d.Total != want {
			t.Fatal("calendar selection does not match its cohort")
		}
		d.Chart = buildTableChart(d, "Bulan")
		applyDashboardChart(d, q, dashboardChartContracts["sparta-months"])
		if len(d.Chart.Points) != 1 || d.Chart.Points[0].Label != month || d.Chart.Points[0].Value != float64(want) {
			t.Fatal("export ignored the visible month filter")
		}
		if len(d.Facets[len(d.Facets)-2].Options) != 12 {
			t.Fatal("filtering removed alternate or empty months")
		}
	}
}

func TestMrbOverviewMatchesEvidenceIncludingBiologyAndMissingCells(t *testing.T) {
	book := mrbBook{"Sertifikat": {9: {ID: "bio", Cells: map[string]any{"I": 39.0}}}}
	detail, summary := buildMrbPerformance(book, 1), buildMrbPerformance(book, 1)
	first := mrbObservation{Category: "2021", Series: "M", Value: mrbPointer(1)}
	second := mrbObservation{Category: "2023", Series: "L", Value: mrbPointer(1)}
	applyMrbNativeCertificates(&detail, []mrbObservation{first, first, second})
	first.Value = mrbPointer(2)
	applyMrbCertificatePlot(&summary, []mrbObservation{first, second}, 3)
	before, err := json.Marshal(detail)
	if err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(summary)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("grouping changed the public dashboard or its source count", err)
	}
}
