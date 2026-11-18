package portal

import (
	"encoding/csv"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func customerFixture() []serviceCustomer {
	zero, paid := int64(0), int64(1250000)
	return []serviceCustomer{
		{ID: "a", Owner: "Nama order", Address: "Jakarta", Certificate: "CERT-A", Registered: "2025-12-30", Authorized: "2026-01-02", Relation: "E", Amount: &paid, MasterOwner: "Nama master berbeda", OwnerKey: "18446744073709551615", Internal: "0", Classification: "Kode sertifikat"},
		{ID: "b", Owner: "NAMA ORDER", Address: "Jakarta", Certificate: "CERT-B", Registered: "2026-01-01", Authorized: "2026-01-03", Relation: "I"},
		{ID: "c", Owner: "Nama order", Address: "Jakarta", Certificate: "CERT-C", Registered: "2025-01-01", Authorized: "2025-01-02", Relation: "AL", Amount: &zero},
		{ID: "d", Certificate: "CERT-D", Registered: "2026-02-01", Authorized: "2026-02-02"},
		{ID: "e", Certificate: "CERT-E", Registered: "2026-02-01", Authorized: "2026-02-03"},
	}
}

func TestCustomerNamesAreGroupedPerAuthorizationYearWithMissingBilling(t *testing.T) {
	data := buildCustomerTable(customerFixture(), "customer-contribution", "amount")
	q := url.Values{"metric": {"customer-contribution"}}
	if len(data.Records) != 4 {
		t.Fatal("names merged across years or blank owners merged", len(data.Records))
	}
	review := summarizeCustomers(data, q)
	if review.Records != 5 || review.NamesPerYear != 2 || review.PriceKnown != 2 || review.PriceMissing != 3 || review.OwnerMissing != 2 || review.AddressMissing != 2 || review.UnknownRelation != 2 {
		t.Fatalf("incorrect grain or availability: %+v", review)
	}
	for _, r := range data.Records {
		if r.Cells[0] == "Nama order" && r.Cells[1] == "2026" {
			if r.Cells[2] != float64(2) || r.Cells[3] != int64(1250000) || r.Cells[4] != "Tagihan belum lengkap" || tableFacetValue(data, r, "ID Permohonan Pembentuk") != "a, b" {
				t.Fatal("partial billing or forming identities lost", r.Cells)
			}
		}
		if r.Cells[0] == "" && r.Cells[3] != nil {
			t.Fatal("unknown billing became zero")
		}
	}
}

func TestCustomerOrderUsesRegistrationDateAndSourceOwnerInDetails(t *testing.T) {
	items := customerFixture()
	items = append(items, serviceCustomer{ID: "without-number", Owner: "Pemilik order baru", Address: "Alamat lengkap", Registered: "2026-11-01"})
	data := buildCustomerTable(items, "customer-orders", "")
	if len(data.Records) != 6 || data.Records[0].Date != "2025-12-30" || data.Records[5].Cells[0] != "" || data.Records[5].Cells[1] != "Pemilik order baru" {
		t.Fatal("order without certificate/number lost or wrong date basis")
	}
	if tableFacetValue(data, data.Records[0], "Nama pada Master Pemilik") != "Nama master berbeda" || tableFacetValue(data, data.Records[0], "ID Master Pemilik (sumber)") != "18446744073709551615" {
		t.Fatal("traceability lost or wide source key rounded")
	}
	if review := summarizeCustomers(data, url.Values{"metric": {"customer-orders"}}); review.Records != 6 || review.Basis != "Tanggal daftar" {
		t.Fatal("wrong order summary", review)
	}
}

func TestCustomerGovernmentRequiresExplicitSourceCategory(t *testing.T) {
	items := customerFixture()[:1]
	items[0].Owner = "Universitas tanpa kategori sumber"
	items = append(items, serviceCustomer{ID: "government", Owner: "Instansi pada order", OrderCategory: "Pemerintah", Registered: "2026-01-01", Authorized: "2026-01-02", Certificate: "GOV-CERT"})
	data := buildCustomerTable(items, "customer-government", "")
	if len(data.Records) != 1 || data.Records[0].Cells[5] != "Instansi pada order" {
		t.Fatal("government classification guessed from name or explicit order category ignored")
	}
}

func TestCustomerMoneyChartDistinguishesMissingAndExplicitZero(t *testing.T) {
	zero := int64(0)
	items := []serviceCustomer{
		{ID: "zero", Owner: "Nol eksplisit", Certificate: "ZERO", Authorized: "2026-01-01", Amount: &zero},
		{ID: "unknown", Owner: "Belum tercatat", Certificate: "UNKNOWN", Authorized: "2026-01-01"},
	}
	data := buildCustomerTable(items, "customer-price", "amount")
	data.Chart = buildTableChart(data, "Nama Pemilik")
	configureExplorationChart(data, url.Values{"view": {"services"}, "metric": {"customer-price"}})
	if len(data.Chart.Points) != 2 {
		t.Fatal("missing source category disappeared")
	}
	for _, point := range data.Chart.Points {
		if point.Value != 0 || point.Missing != (point.Label == "Belum tercatat") {
			t.Fatal("chart conflated missing and zero", point)
		}
	}
}

func TestCustomerCSVAndExcelPreserveNullZeroAddressesAndMasterEvidence(t *testing.T) {
	data := buildCustomerTable(customerFixture(), "customer-price", "amount")
	q := url.Values{"view": {"services"}, "metric": {"customer-price"}, "year": {"0"}, "group": {"Nama Pemilik"}, "value": {"amount"}}
	configureTablePeriod(data, q)
	data.Chart = buildTableChart(data, "Nama Pemilik")
	configureExplorationChart(data, q)
	data.Query = q
	output, err := tableCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(output), "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 6 {
		t.Fatal("CSV lost forming rows", err)
	}
	if rows[1][2] != "Nama order" || rows[1][3] != "Jakarta" || rows[2][8] != "" || rows[3][8] != "0" || !strings.Contains(string(output), "18446744073709551615") {
		t.Fatal("CSV changed NULL/zero or raw evidence")
	}
	workbook, err := excelTableWorkbook(data)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	for offset, want := range []string{"1250000", "", "0", "", ""} {
		raw, err := workbook.GetCellValue("Data", "I"+strconv.Itoa(offset+2), excelize.Options{RawCellValue: true})
		if err != nil {
			t.Fatal(err)
		}
		if raw != want {
			t.Fatalf("Excel amount row %d: %q != %q", offset+2, raw, want)
		}
	}
}
