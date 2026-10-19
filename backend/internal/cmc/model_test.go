package cmc

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOfficialIdentityKeepsVersionAndIsNotATitle(t *testing.T) {
	for _, value := range []string{"APMP-M-ID-00000LU4-2", "APMP-M-ID-00000LU4-A", "APMP-M-ID-00000LU4-Z"} {
		base, version := identityParts(value)
		if base != "APMP-M-ID-00000LU4" || version == "" {
			t.Fatalf("valid full ID rejected: %s", value)
		}
	}
	for _, value := range []string{"APMP-M-ID-00000LU4", "APMP-M-ID-00000LU4-0", "APMP-M-ID-00000LU4-10", "APMP-M-ID-0000LU4-2", "Force 2026", "apmp-m-id-00000lu4-2"} {
		if base, _ := identityParts(value); base != "" {
			t.Fatalf("invalid ID accepted: %s", value)
		}
	}
}
func TestLatestStatusIgnoresHistoricalEvidence(t *testing.T) {
	record := Record{Events: []Event{{Status: "PUBLISHED", SetsCurrent: true, Revision: 1}, {Status: "JCRB_REVIEW", SetsCurrent: false, Revision: 2}}}
	if record.current().Status != "PUBLISHED" {
		t.Fatal("historical evidence replaced current status")
	}
	if (Record{}).current().Status != "UNKNOWN" {
		t.Fatal("no history must remain unknown")
	}
}
func TestSubmissionYearFilterIsNotEventYearAndDoesNotDuplicate(t *testing.T) {
	year := 2025
	lab := Lab{ID: "lab", Directorate: "SNSU_MRB"}
	record := Record{ID: "same-cmc", LaboratoryID: "lab", SubmissionYear: &year, Events: []Event{{Status: "RMO_SUBMITTED", SetsCurrent: true, RecordedAt: "2025-01-01"}, {Status: "UNDER_REVIEW", SetsCurrent: true, RecordedAt: "2026-01-01"}}}
	all := selectRecords([]Record{record}, []Lab{lab}, filters{page: 1})
	newYear := selectRecords([]Record{record}, []Lab{lab}, filters{page: 1, year: 2026})
	if all.Total != 1 || all.Counts["UNDER_REVIEW"] != 1 || newYear.Total != 0 {
		t.Fatal("continuation was counted as a new submission")
	}
}
func TestFiltersAndMutationOriginCannotGrantAccess(t *testing.T) {
	authority := access{origin: "https://data.satusnsu.site", labs: []Lab{{ID: "lab", Field: "massa", Directorate: "SNSU_MRB", CanEdit: false}}}
	for _, query := range []string{"?year=bad", "?status=made-up", "?page=0", "?q=" + strings.Repeat("a", 201)} {
		r := httptest.NewRequest("GET", "/api/cmc"+query, nil)
		if _, err := parseFilters(r, authority); err == nil {
			t.Fatal("invalid filter accepted")
		}
	}
	for _, query := range []string{"?lab=akustik", "?directorate=tk"} {
		if _, err := parseFilters(httptest.NewRequest("GET", "/api/cmc"+query, nil), authority); err == nil {
			t.Fatal("scope widened")
		}
	}
	r := httptest.NewRequest("POST", "https://data.satusnsu.site/api/cmc", nil)
	r.Header.Set("Origin", authority.origin)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-SatuSNSU-Request", "cmc")
	if authority.writing(r) == nil {
		t.Fatal("director gained write access")
	}
	authority.labs[0].CanEdit = true
	if authority.writing(r) != nil {
		t.Fatal("lab editor denied")
	}
	r.Header.Set("Origin", "https://other.example")
	if authority.writing(r) == nil {
		t.Fatal("foreign origin accepted")
	}
}
func TestRoundedOrUnknownDatesAreNotFabricated(t *testing.T) {
	input := Input{LaboratoryID: "10000000-0000-4000-8000-000000000002", Title: "CMC", LocalReference: "document-2025-001", SubmissionKind: "REVISION", SubmissionYear: 2025, RequestID: "20000000-0000-4000-8000-000000000001", Status: "UNDER_REVIEW", StatusText: "Under review", SourceReference: "document", SetsCurrent: true}
	if input.validate(true) != nil {
		t.Fatal("year-only submission denied")
	}
	input.SubmittedAt = "2026-01-01"
	if input.validate(true) == nil {
		t.Fatal("mismatched submission year accepted")
	}
	input.SubmittedAt = "2025-02-30"
	if input.validate(true) == nil {
		t.Fatal("invalid date accepted")
	}
	input.SubmittedAt = ""
	input.LocalReference = ""
	if input.validate(true) == nil {
		t.Fatal("unidentified record has no stable local reference")
	}
	input.Identifier = "APMP-M-ID-00000LU4-2"
	input.SubmissionKind = "NEW"
	if input.validate(true) == nil {
		t.Fatal("later version counted as new CMC")
	}
}
