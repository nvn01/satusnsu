package portal

import "testing"

func TestCustomerCMCCoverageNeedsTechnicalEvidence(t *testing.T) {
	v := customerCMCReview{RequestID: "00000000-0000-0000-0000-000000000001", ServiceID: "00000000-0000-0000-0000-000000000002", Category: "VERIFIED", CMCIdentifier: "APMP-M-ID-00000PVO-1", Reason: "Ditinjau terhadap bukti teknis", Parameter: "Tekanan gas", Unit: "bar", Conditions: "Gas", Uncertainty: "0.1 bar", Source: "Dokumen permohonan dan CMC", ServiceHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", CMCHash: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Checks: customerCMCChecks{Parameter: true, Range: true, Unit: true, Conditions: true, Uncertainty: true, Validity: true}}
	if err := v.validate(); err == nil {
		t.Fatal("missing explicit requested range accepted")
	}
	lower, upper := float64(7), float64(70)
	v.Lower, v.Upper = &lower, &upper
	v.CatalogHash = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
	v.Checks.Uncertainty = false
	if err := v.validate(); err == nil {
		t.Fatal("unreviewed uncertainty accepted as verified")
	}
	v.Category = "PARTIAL"
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
	v.Category = "CONFIRMED_GAP"
	v.CMCIdentifier = ""
	v.CMCHash = ""
	if err := v.validate(); err != nil {
		t.Fatal(err)
	}
	v.Source = ""
	if err := v.validate(); err == nil {
		t.Fatal("gap without evidence accepted")
	}
}

func TestCoverageCategoryBecomesStaleOnSourceChange(t *testing.T) {
	if got := customerCMCStatus("VERIFIED", "service-1", "service-2", "cmc-1", "cmc-1", true); got != "STALE" {
		t.Fatal(got)
	}
	if got := customerCMCStatus("VERIFIED", "service", "service", "cmc-1", "cmc-2", true); got != "STALE" {
		t.Fatal(got)
	}
	if got := customerCMCStatus("VERIFIED", "service", "service", "cmc", "cmc", false); got != "STALE" {
		t.Fatal(got)
	}
	if got := customerCMCStatus("CONFIRMED_GAP", "service", "service", "", "", false); got != "CONFIRMED_GAP" {
		t.Fatal(got)
	}
}

func TestCustomerCMCLaboratoryAliasesStayCanonical(t *testing.T) {
	mass := customerCMCLab{ID: "00000000-0000-0000-0000-000000000001", Code: "SNSU-MASSA"}
	chem := customerCMCLab{ID: "00000000-0000-0000-0000-000000000002", Code: "SNSU-KIMIA"}
	photo := customerCMCLab{ID: "00000000-0000-0000-0000-000000000003", Code: "SNSU-FOTOMETRI-RADIOMETRI"}
	for _, alias := range []string{"massa", "SNSU-MASSA", mass.ID} {
		if !customerCMCLabMatches(mass, alias) {
			t.Fatal("valid alias rejected", alias)
		}
	}
	for _, alias := range []string{"metkim", "kimia", "SNSU-KIMIA", chem.ID} {
		if !customerCMCLabMatches(chem, alias) {
			t.Fatal("valid chemistry alias rejected", alias)
		}
		if customerCMCLabMatches(mass, alias) {
			t.Fatal("chemistry alias widened Massa", alias)
		}
	}
	if !customerCMCLabMatches(photo, "pr") || customerCMCLabMatches(mass, "pr") {
		t.Fatal("pr must mean Photometry/Radiometry, not pressure")
	}
	if customerCMCLabMatches(mass, "all-labs") || customerCMCLabMatches(chem, mass.ID) {
		t.Fatal("unrecognized alias widened scope")
	}
}

func TestCustomerCMCMultiYearSelectionIsExplicit(t *testing.T) {
	years, err := customerCMCYears("2026,2024")
	if err != nil || len(years) != 2 || years[0] != 2024 || years[1] != 2026 {
		t.Fatal(years, err)
	}
	for _, raw := range []string{"2026garbage", "2025,2025", "2024-2026", "2026,0", "2026,"} {
		if _, err = customerCMCYears(raw); err == nil {
			t.Fatal("invalid period accepted", raw)
		}
	}
	if years, err = customerCMCYears("0"); err != nil || len(years) != 0 {
		t.Fatal("all-year selection lost", years, err)
	}
}
