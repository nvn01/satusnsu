package portal

import (
	"net/url"
	"testing"

	"github.com/xuri/excelize/v2"
)

func recapPrice(value float64) *float64 { return &value }

func TestLaboratoryLocationsUseSharedRequestsAndKeepUnknownFlags(t *testing.T) {
	onsite, offsite := true, false
	items := []explorationRequest{
		{ID: "m", Kind: "kalibrasi", Field: "massa", Year: 2026, Address: "Bandung, Jawa Barat", Insitu: &onsite},
		{ID: "p", Kind: "kalibrasi", Field: "panjang", Year: 2025, Address: "Surabaya", Insitu: &offsite},
		{ID: "b", Kind: "kalibrasi", Field: "biologi", Year: 2026},
		{ID: "up", Kind: "uji_profisiensi", Field: "biologi", Year: 2026, Insitu: &onsite},
	}
	all := buildServiceLocationTable(selectServiceRequests(items, 0, "", ""), "MRB")
	if len(all.Records) != 3 {
		t.Fatalf("location grain includes non-calibration rows: %d", len(all.Records))
	}
	for i, want := range []struct{ province, flag string }{{"Jawa Barat", "Insitu"}, {"Jawa Timur", "Non-insitu"}, {"Belum terpetakan", "Belum diisi"}} {
		row := all.Records[i]
		if row.Groups["Provinsi"] != want.province || row.Groups["Penanda Insitu"] != want.flag {
			t.Fatalf("location or unknown flag was invented: %+v", row.Groups)
		}
	}
	for _, field := range []string{"massa", "panjang", "biologi"} {
		lab := buildServiceLocationTable(selectServiceRequests(items, 0, field, ""), field)
		if len(lab.Records) != 1 || lab.Records[0].Groups["Bidang"] != explorationLabName(field) {
			t.Fatalf("cohort leaked into %s: %+v", field, lab.Records)
		}
	}
	if rows := buildServiceLocationTable(selectServiceRequests(items, 2026, "panjang", ""), "Panjang").Records; len(rows) != 0 {
		t.Fatal("year filter did not apply to shared location requests")
	}
	buildTableFilterOptions(all)
	if err := filterTableFacets(all, url.Values{"filters": {`{"Penanda Insitu":["Belum diisi"]}`}}); err != nil || len(all.Records) != 1 || all.Records[0].ID != "request:b" {
		t.Fatalf("unknown insitu filter lost source row: %v", err)
	}
}

func TestRecapPartitionsCoverBoundaries(t *testing.T) {
	for _, field := range []string{"", "massa"} {
		for _, value := range []float64{1, 2, 3, 5, 6, 10, 11, 20, 21, 30, 31, 40, 41} {
			bins := frequencyBins(field)
			if recapBinIndex(bins, value) < 0 {
				t.Fatalf("frequency %s missing %v", field, value)
			}
		}
		for _, value := range []float64{1, 5e6, 5e6 + 1, 10e6, 10e6 + 1, 20e6, 30e6, 40e6, 50e6, 50e6 + 1} {
			bins := contributionBins(field)
			if recapBinIndex(bins, value) < 0 {
				t.Fatalf("amount %s missing %v", field, value)
			}
			matches := 0
			for _, b := range bins {
				if value > b.Low && (b.High == 0 || value <= b.High) {
					matches++
				}
			}
			if matches != 1 {
				t.Fatalf("amount %v has %d bins", value, matches)
			}
		}
		if recapBinIndex(contributionBins(field), 0) != -1 {
			t.Fatal("zero is not positive contribution")
		}
	}
	if recapBinIndex(certificatePriceBins(), 0) != 5 || recapBinIndex(certificatePriceBins(), 1e6) != 5 || recapBinIndex(certificatePriceBins(), 1e6+1) != 4 {
		t.Fatal("certificate price endpoints changed")
	}
}

func TestRecapCustomerYearAndNames(t *testing.T) {
	items := []recapCertificate{{ID: "1", Owner: "Unit A", Field: "massa", Year: 2025, Certificate: "S.25-1", Amount: recapPrice(7)}, {ID: "2", Owner: "UNIT A", Field: "massa", Year: 2025, Certificate: "S.25-2", Amount: recapPrice(9)}, {ID: "3", Owner: "Unit A ", Field: "massa", Year: 2025, Certificate: "S.25-3"}, {ID: "4", Owner: "Unit A", Field: "massa", Year: 2026, Certificate: "S.26-4", Amount: recapPrice(11)}}
	groups := recapCustomers(items, "")
	if len(groups) != 3 {
		t.Fatalf("expected 3 annual names, got %d", len(groups))
	}
	sum := summarizeRecap(selectRecap(items, 2025, "massa"), 2025, "massa")
	if sum.Certificates != 3 || sum.Customers != 2 || sum.RepeatCustomers != 1 || sum.Amount != 16 {
		t.Fatalf("wrong annual grain: %+v", sum)
	}
	bins := populateRecapBins([]recapCertificate{{Year: 2026, Amount: recapPrice(0)}, {Year: 2026, Amount: nil}}, "", "price")
	if bins[5].Count != 1 {
		t.Fatal("missing amount was fabricated as zero")
	}
}

func TestRecapAllYearTableFacetsPreserveAnnualGrainAndReset(t *testing.T) {
	items := []recapCertificate{
		{ID: "old", Owner: "Unit A", Field: "massa", Year: 2020, Amount: recapPrice(99)},
		{ID: "1", Owner: "Unit A", Field: "massa", Year: 2025, Amount: recapPrice(7), Agency: "Kemenperind"},
		{ID: "2", Owner: "Unit A", Field: "massa", Year: 2025, Amount: recapPrice(9), Agency: "Kemenperind"},
		{ID: "3", Owner: "Unit A", Field: "massa", Year: 2026, Amount: recapPrice(11), Agency: "Kemenperind"},
		{ID: "other", Owner: "Unit B", Field: "panjang", Year: 2026, Amount: recapPrice(17)},
	}
	year, field, err := explorationFilter(url.Values{"year": {"0"}, "field": {"massa"}}, 2021, true)
	if err != nil {
		t.Fatal(err)
	}
	selected := selectRecap(items, year, field)
	if len(selected) != 3 {
		t.Fatalf("all-year source escaped year or laboratory scope: %v", selected)
	}
	for _, metric := range []string{"frequency", "contribution", "customers", "price", "government"} {
		t.Run(metric, func(t *testing.T) {
			build := func() *tableData {
				data, err := buildRecapTable(selected, explorationSource{Mode: "july", Label: "Fixture"}, "All source years", field, metric, "amount")
				if err != nil {
					t.Fatal(err)
				}
				buildTableFilterOptions(data)
				return data
			}
			data := build()
			all := len(data.Records)
			if metric == "frequency" || metric == "contribution" || metric == "customers" {
				if all != 2 || data.Records[0].Cells[2] != float64(2) || data.Records[0].Cells[3] != float64(16) {
					t.Fatalf("same owner in different years merged: %+v", data.Records)
				}
			}
			if err := filterTableFacets(data, url.Values{"filters": {`{"Tahun":["2026"]}`}}); err != nil {
				t.Fatal(err)
			}
			if len(data.Records) != 1 || tableFacetValue(data, data.Records[0], "Tahun") != "2026" {
				t.Fatal("table year facet did not select the correct source year")
			}
			reset := build()
			if err := filterTableFacets(reset, url.Values{}); err != nil || len(reset.Records) != all {
				t.Fatal("clearing table filters did not restore the complete source", err)
			}
		})
	}
}

func TestServiceDatesAndFilters(t *testing.T) {
	p := explorationRequest{Kind: "kalibrasi", Registered: "2026-08-24", Started: "2026-09-03", Finished: "2026-09-03"}
	label, age := requestAge(p, "2026-09-23")
	if label != "0–30 hari" || age == nil || *age != 30 {
		t.Fatal("queue reference changed")
	}
	p.Registered = "2026-09-24"
	if _, age = requestAge(p, "2026-09-23"); age != nil {
		t.Fatal("future request acquired negative age")
	}
	p.Registered = ""
	if _, age = requestAge(p, "2026-09-23"); age != nil {
		t.Fatal("undated request acquired an age")
	}
	if days, valid := measurementDays(p); !valid || days != 0 {
		t.Fatal("same-day measurement should remain zero")
	}
	p.Finished = "2026-09-02"
	if _, valid := measurementDays(p); valid {
		t.Fatal("reversed dates were accepted")
	}
	for _, q := range []url.Values{{"year": {"2027"}}, {"field": {"unknown"}}, {"year": {"nonsense"}}, {"year": {"0"}}} {
		if _, _, err := explorationFilter(q, 2021, false); err == nil {
			t.Fatalf("invalid recap filter accepted: %v", q)
		}
	}
	if y, _, err := explorationFilter(url.Values{"year": {"0"}}, 2017, true); err != nil || y != 0 {
		t.Fatal("all source years should be allowed")
	}
}

func TestRecapExportCachedNumbersAndCorrectedBoundary(t *testing.T) {
	items := []recapCertificate{{ID: "1", Certificate: "S.21-1", Year: 2021, Owner: "One", Field: "massa", Agency: "Kemenperind", Amount: recapPrice(5000001)}, {ID: "2", Certificate: "S.21-2", Year: 2021, Owner: "Two", Field: "massa", Agency: "Kemenperind", Amount: recapPrice(5000000)}}
	wb, err := excelRecapWorkbook(items, explorationSource{Mode: "july", Label: "Test", Cutoff: "2026-07-31"})
	if err != nil {
		t.Fatal(err)
	}
	defer wb.Close()
	for cell, want := range map[string]string{"AE9": "1", "AK9": "5000001", "AK14": "5000001", "E4": "2", "K4": "10000001", "D4": "2"} {
		value, err := wb.GetCellValue("Rekap2", cell, excelize.Options{RawCellValue: true})
		if err != nil || value != want {
			t.Fatalf("%s got %q want %q: %v", cell, value, want, err)
		}
	}
	if formula, err := wb.GetCellFormula("Rekap2", "AE9"); err != nil || formula == "" {
		t.Fatal("export lost native formula")
	}
}
