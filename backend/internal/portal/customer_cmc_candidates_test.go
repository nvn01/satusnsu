package portal

import (
	"testing"

	"github.com/nvn01/satusnsu/backend/internal/cmc"
)

func candidateCMC(id, lab, title, date string) customerCMCPublished {
	return customerCMCPublished{CMC: cmc.PublishedCMC{Identifier: id, LaboratoryID: lab, Title: title, Status: "PUBLISHED", PublishedOn: &date}}
}

func TestCMCCandidateRetrievalPreservesLabAndHistoricalBoundaries(t *testing.T) {
	source := customerCMCSource{LaboratoryID: "mass-lab", Parameter: "Torque wrench: 20 to 200 Nm", RegisteredAt: "2026-01-01"}
	catalog := []customerCMCPublished{
		candidateCMC("past", "mass-lab", "Torque", "2025-12-31"),
		candidateCMC("future", "mass-lab", "Torque", "2026-01-02"),
		candidateCMC("foreign", "other-lab", "Torque", "2025-01-01"),
		candidateCMC("quantity", "mass-lab", "Mass", "2025-01-01"),
	}
	got := customerCMCCandidates(source, catalog)
	if got.Status != "CANDIDATES" || got.Quantity != "TORQUE" || len(got.Identifiers) != 1 || got.Identifiers[0] != "past" {
		t.Fatalf("source/lab/date constraints lost: %#v", got)
	}
	// The presence of a quantity hint must not become a completed technical
	// assessment: ranges, uncertainty, conditions and instrument remain unchecked.
	if len(got.NeedsReview) < 5 || got.Basis == "" {
		t.Fatal("candidate lacks explicit technical review requirements")
	}
	source.AuthorizedAt = "2026-01-02"
	got = customerCMCCandidates(source, catalog)
	if len(got.Identifiers) != 2 {
		t.Fatal("actual authorization date did not control candidate publication date", got)
	}
}

func TestCMCCandidateAbsenceDoesNotManufactureTechnicalGap(t *testing.T) {
	source := customerCMCSource{LaboratoryID: "mass-lab", Parameter: "Micropipet", RegisteredAt: "2026-01-01"}
	catalog := []customerCMCPublished{candidateCMC("mass", "mass-lab", "Mass", "2025-01-01")}
	if got := customerCMCCandidates(source, catalog); got.Status != "NO_CANDIDATE" || got.Quantity != "VOLUME" {
		t.Fatal(got)
	}
	source.LaboratoryID = "other-lab"
	if got := customerCMCCandidates(source, catalog); got.Status != "NO_CATALOG" || len(got.Identifiers) != 0 {
		t.Fatal("foreign catalogue used to suggest capability", got)
	}
	source.LaboratoryID = "mass-lab"
	source.Parameter = "As previous certificate"
	source.CatalogName = ""
	if got := customerCMCCandidates(source, catalog); got.Status != "UNCLASSIFIED" {
		t.Fatal("unclassified parameter became a gap", got)
	}
}

func TestCMCCandidateRequiresUnambiguousSourceQuantityAndKnownDate(t *testing.T) {
	catalog := []customerCMCPublished{candidateCMC("mass", "mass-lab", "Mass", "2025-01-01")}
	source := customerCMCSource{LaboratoryID: "mass-lab", Parameter: "Conventional mass and volume", CatalogName: "Anak timbangan", RegisteredAt: "2026-01-01"}
	if got := customerCMCCandidates(source, catalog); got.Status != "UNCLASSIFIED" {
		t.Fatal("mixed source quantities were overridden by catalogue name", got)
	}
	source.Parameter = "Nominal 1 mg to 1 kg"
	if got := customerCMCCandidates(source, catalog); got.Status != "CANDIDATES" || got.Quantity != "MASS" {
		t.Fatal("explicit catalogue identity was not used as retrieval evidence", got)
	}
	source.RegisteredAt = ""
	if got := customerCMCCandidates(source, catalog); got.Status != "DATE_UNKNOWN" || len(got.Identifiers) != 0 {
		t.Fatal("unknown dates manufactured historical coverage", got)
	}
	source.RegisteredAt = "2026-01-01"
	catalog[0].CMC.PublishedOn = nil
	if got := customerCMCCandidates(source, catalog); got.Status != "DATE_UNKNOWN" {
		t.Fatal("unknown CMC publication date accepted", got)
	}
}

func TestCMCQuantityAliasesUseWordsAndPreserveUncertainty(t *testing.T) {
	for text, expected := range map[string]string{"Mass": "MASS", "Torque": "TORQUE", "Force: compression, tension": "FORCE", "Gauge pressure: oil medium": "PRESSURE", "Water flowrate": "FLOW", "Micropipet": "VOLUME", "Densimeter": "DENSITY", "Massa jenis": "DENSITY", "Mass density": "DENSITY", "Assistance": "", "Mass and pressure": "", "As previous certificate": "", "Flow": ""} {
		if got := customerCMCQuantity(text); got != expected {
			t.Fatalf("%q: %s != %s", text, got, expected)
		}
	}
}
