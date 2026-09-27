package httpapi

import (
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
}
