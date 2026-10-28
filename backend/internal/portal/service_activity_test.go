package portal

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestActivityInPeriodRequiresEventAndCertificateCutoff(t *testing.T) {
	cutoff := time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)
	certificate := &activityCertificate{Field: "massa", AuthorizedOn: cutoff}
	eventDate := cutoff
	event := linkedActivity{Certificate: certificate, EventDate: &eventDate}
	if !activityInPeriod(event, cutoff, "massa") || activityInPeriod(event, cutoff, "pr") {
		t.Fatal("field filter or inclusive cutoff is wrong")
	}
	eventDate = cutoff.AddDate(0, 0, 1)
	if activityInPeriod(event, cutoff, "massa") {
		t.Fatal("future event was counted")
	}
	eventDate = cutoff
	certificate.AuthorizedOn = cutoff.AddDate(0, 0, 1)
	if activityInPeriod(event, cutoff, "massa") {
		t.Fatal("future certificate was counted")
	}
	certificate.AuthorizedOn = cutoff
	event.JoinStatus = "outside-scope"
	if activityInPeriod(event, cutoff, "massa") {
		t.Fatal("a source-request fallback changed the non-revision certificate cohort")
	}
}

func TestRevisionUsesEventYearAndRetainsOriginalAuthorization(t *testing.T) {
	cutoff := time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)
	day := cutoff.AddDate(0, 0, -1)
	certificate := &activityCertificate{Number: "S.25-1", Field: "massa", AuthorizedOn: time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC)}
	event := linkedActivity{Kind: "revisi", Certificate: certificate, EventDate: &day, JoinStatus: "linked"}
	if !activityInPeriod(event, cutoff, "massa") {
		t.Fatal("revision of a prior-year certificate disappeared from this year's workload")
	}
	if got := activityAuthorizationYear(event); got != "2025" {
		t.Fatalf("original authorization year = %q", got)
	}
	event.Kind = "pelaksana"
	if activityInPeriod(event, cutoff, "massa") {
		t.Fatal("revision correction silently changed other activity certificate cohorts")
	}
	event.Kind = "revisi"
	certificate.AuthorizedOn = time.Time{}
	if !activityInPeriod(event, cutoff, "massa") || activityAuthorizationYear(event) != "unknown" {
		t.Fatal("known linked revision with unknown original approval must remain explicit")
	}
	if activityAuthorizationDate(event) != "" {
		t.Fatal("unknown approval emitted an invented year-one date")
	}
	event.Certificate = nil
	if activityInPeriod(event, cutoff, "") {
		t.Fatal("unlinked revision entered the authorized request population")
	}
}

func TestRevisionFiltersOriginalYearWithoutReplacingEventYear(t *testing.T) {
	cutoff := time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)
	day := cutoff
	event := linkedActivity{Kind: "revisi", Certificate: &activityCertificate{Field: "massa", AuthorizedOn: cutoff.AddDate(-1, 0, 0)}, EventDate: &day}
	if !activityMatchesAuthorizationYear(event, "2025") || activityMatchesAuthorizationYear(event, "2026") || activityMatchesAuthorizationYear(event, "unknown") {
		t.Fatal("original authorization cohort filter is wrong")
	}
	day = cutoff.AddDate(0, 0, 1)
	if activityInPeriod(event, cutoff, "massa") {
		t.Fatal("a future revision was counted")
	}
	day = cutoff.AddDate(-1, 0, 0)
	if activityInPeriod(event, cutoff, "massa") {
		t.Fatal("prior-year revision was counted in current-year workload")
	}
}

func TestRevisionTableKeepsEventDateAndOriginalApprovalSeparate(t *testing.T) {
	query := url.Values{"view": {"validated"}, "kind": {"revisi"}, "year": {"2026"}}
	data := normalizeTable("validated", query, tableSourceResponse{Records: []map[string]any{
		{"certificate": "S.25-1", "order": "E-25-1", "field": "massa", "eventDate": "2026-09-01", "authorized": "2025-12-02", "authorizationYear": "2025", "sourceRow": "1", "sourceSheet": "tb_revisisertifikat"},
		{"certificate": "", "order": "E-25-2", "field": "massa", "eventDate": "2026-09-02", "authorized": "", "authorizationYear": "unknown", "sourceRow": "2", "sourceSheet": "tb_revisisertifikat"},
	}})
	configureTablePeriod(data, query)
	configureTableFilters(data, query)
	if data.Records[0].Date != "2026-09-01" || data.Records[0].Cells[4] != "2025-12-02" || data.Records[0].Cells[7] != "2025" {
		t.Fatal("revision year replaced original approval or event date")
	}
	if data.Records[1].Cells[4] != "" || data.Records[1].Cells[7] != "Belum diketahui" {
		t.Fatal("unknown original approval was invented or hidden")
	}
	if strings.Contains(data.Period.Label, "kohort sertifikat terbit 2026") || !strings.Contains(data.Period.Label, "lintas tahun") {
		t.Fatal("table still claims a 2026 approval cohort")
	}
	metrics := metricValues(tableInsightMetrics(data, query))
	if metrics["Revisi sertifikat"] != 2 || metrics["Sertifikat unik direvisi"] != 1 || metrics["Pengesahan asal belum diketahui"] != 1 {
		t.Fatalf("revision events, known unique certificates and unknown approval mixed: %+v", metrics)
	}
}
