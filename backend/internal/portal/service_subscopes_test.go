package portal

import (
	"net/url"
	"testing"
)

func TestServiceOrderTablePreservesSourceInstrumentDetailsAndRequestGrain(t *testing.T) {
	items := []explorationRequest{
		{ID: "one", SourceID: "source-one", SourceTable: "tb_pendaftarankalibrasi", Kind: "kalibrasi", Field: "massa", Year: 2026, Order: "E-1", Registration: "R-1", Customer: "Unit A", Instrument: "Timbangan", Manufacturer: "Merek sumber", Model: "Model sumber", Serial: "SN-1", Registered: "2026-05-01", Certificate: "S.26-1", CertificateDate: "2026-05-10"},
		{ID: "two", SourceID: "source-two", SourceTable: "tb_pendaftarankalibrasi", Kind: "kalibrasi", Field: "massa", Year: 2026, Order: "E-1", Customer: "Unit A", Instrument: "Timbangan", Registered: "2026-05-01"},
		{ID: "undated", Kind: "kalibrasi", Field: "massa", Year: 2026, Order: "I-1"},
	}
	selected := selectRegisteredServiceRequests(items)
	if len(selected) != 2 {
		t.Fatalf("undated requests entered the registration cohort: %d", len(selected))
	}
	data := buildServiceRequestTable(selected, "2026-05-10", "requests", "Massa")
	if len(data.Records) != 2 {
		t.Fatal("same order merged distinct source request instruments")
	}
	first, second := data.Records[0], data.Records[1]
	for key, want := range map[string]string{"ID Permohonan": "one", "No. Registrasi": "R-1", "Merek": "Merek sumber", "Model": "Model sumber", "Nomor Seri": "SN-1", "No. Sertifikat Sumber": "S.26-1"} {
		if first.Groups[key] != want {
			t.Fatalf("source detail %s = %q, want %q", key, first.Groups[key], want)
		}
	}
	if second.Groups["Merek"] != "" || second.Groups["Nomor Seri"] != "" || second.Groups["Tanggal Pengesahan Sumber"] != "" {
		t.Fatal("missing source instrument details were fabricated")
	}
	if first.SourceTable != "tb_pendaftarankalibrasi" || first.SourceID != "source-one" {
		t.Fatal("source lineage was replaced")
	}
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, url.Values{"filters": {`{"Model":["Model sumber"]}`}}); err != nil || len(data.Records) != 1 {
		t.Fatal("instrument details were not available to the same table filters", err)
	}
}
