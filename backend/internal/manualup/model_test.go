package manualup

import "testing"

func validInput() Input {
	return Input{RequestID: "00000000-0000-4000-8000-000000000001", LaboratoryID: "00000000-0000-4000-8000-000000000002", SourceKey: "  sheet-1 : 9 ", Data: Data{SourceYear: 2026, Scheme: "UP sumber", OrderNumber: "UP-001", CustomerKind: "UNKNOWN", SourceReference: "Daftar UP, sheet Januari baris9"}}
}
func TestManualUPPreservesUnknownDatesAndMoney(t *testing.T) {
	in := validInput()
	if e := validate(&in); e != nil {
		t.Fatal(e)
	}
	if in.Data.RegisteredAt != "" || in.Data.AuthorizedAt != "" || in.Data.BilledRupiah != nil {
		t.Fatal("unknown source fields were fabricated")
	}
	zero := int64(0)
	in.Data.BilledRupiah = &zero
	if e := validate(&in); e != nil || in.Data.BilledRupiah == nil || *in.Data.BilledRupiah != 0 {
		t.Fatal("confirmed zero must remain zero", e)
	}
}
func TestManualUPRequiresIndividualSourceIdentity(t *testing.T) {
	in := validInput()
	in.Data.OrderNumber = ""
	in.Data.Scheme = "Jumlah UP Oktober:6"
	if validate(&in) == nil {
		t.Fatal("monthly summary cannot become individual request")
	}
	in.Data.CertificateNumber = "UP-BIO-9"
	if e := validate(&in); e != nil {
		t.Fatal(e)
	}
	if in.Data.AuthorizedAt != "" {
		t.Fatal("certificate identity is not an approval date")
	}
}
func TestManualUPRejectsInvalidSourceDatesAndUnsafeURLs(t *testing.T) {
	for _, date := range []string{"2026-02-30", "2026-10", "yesterday", "2026-01-01T00:00:00Z"} {
		in := validInput()
		in.Data.RegisteredAt = date
		if validate(&in) == nil {
			t.Fatal("invalid source date accepted", date)
		}
	}
	in := validInput()
	in.Data.AuthorizedAt = "2026-10-01"
	if validate(&in) == nil {
		t.Fatal("approval without certificate accepted")
	}
	for _, url := range []string{"http://example.org", "javascript:alert(1)", "https://user:password@example.org/file"} {
		in := validInput()
		in.Data.SourceURL = url
		if validate(&in) == nil {
			t.Fatal("unsafe source URL accepted")
		}
	}
}
func TestManualUPKeyStableAndWithdrawalExplained(t *testing.T) {
	in := validInput()
	if e := validate(&in); e != nil || in.SourceKey != "SHEET-1 : 9" {
		t.Fatal("source identity normalization", e)
	}
	in.Data.Withdrawn = true
	if validate(&in) == nil {
		t.Fatal("unexplained withdrawal accepted")
	}
	in.Data.Notes = "Sumber mengoreksi identitas order"
	if e := validate(&in); e != nil {
		t.Fatal(e)
	}
}

func TestSummaryUsesIndependentSourceDates(t *testing.T) {
	result := summarize([]Fact{
		{ID: "one", Data: Data{RegisteredAt: "2025-12-29", AuthorizedAt: "2026-01-12", CertificateNumber: "UP-1"}},
		{ID: "two", Data: Data{CertificateNumber: "UP-2"}},
		{ID: "three", Data: Data{RegisteredAt: "2026-04-12"}},
	})
	if result.ReviewedRecords != 3 || result.RegisteredRecords != 2 || result.Certificates != 1 || result.UnknownRegistrationDates != 1 || result.UnknownApprovalDates != 1 {
		t.Fatalf("unknown or cross-year source fields lost: %#v", result)
	}
	if len(result.Quarters) != 3 || result.Quarters[0] != (Quarter{Year: 2025, Quarter: 4, Requests: 1}) || result.Quarters[1] != (Quarter{Year: 2026, Quarter: 1, Certificates: 1}) || result.Quarters[2] != (Quarter{Year: 2026, Quarter: 2, Requests: 1}) {
		t.Fatalf("registration and authorization were merged: %#v", result.Quarters)
	}
}
