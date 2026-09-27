package httpapi

import (
	"testing"
	"time"
)

func TestResolveActivityDoesNotAssignSharedOrder(t *testing.T) {
	massa := &activityCertificate{Number: "S.26-0001", Order: "E-26-08-124", Field: "massa"}
	other := &activityCertificate{Number: "S.26-0002", Order: "E-26-08-124", Field: "pr"}
	byOrder := map[string][]*activityCertificate{"E-26-08-124": {massa, other}}
	byDetail := map[string][]*activityCertificate{"100": {massa}, "200": {other}}
	byNumber := map[string]*activityCertificate{massa.Number: massa, other.Number: other}

	certificate, status := resolveActivity("Daftar Pelaksana", map[string]any{"No. Order": "E-26-08-124"}, byOrder, byDetail, byNumber)
	if certificate != nil || status != "ambiguous" {
		t.Fatalf("shared order assigned to a certificate: %v %s", certificate, status)
	}
	certificate, status = resolveActivity("Perubahan Target Selesai", map[string]any{"ID Pendaftarankalibrasi Detil": "100"}, byOrder, byDetail, byNumber)
	if certificate != massa || status != "linked" {
		t.Fatalf("detail ID failed to identify Massa certificate: %v %s", certificate, status)
	}
	certificate, status = resolveActivity("Revisi Sertifikat", map[string]any{
		"ID Pendaftarankalibrasi": "200", "File Lama": "https://source.invalid/S.26-0001_R0.pdf",
	}, byOrder, byDetail, byNumber)
	if certificate != massa || status != "linked" {
		t.Fatalf("document number should disambiguate revision: %v %s", certificate, status)
	}
	certificate, status = resolveActivity("Revisi Sertifikat", map[string]any{
		"File Lama": "S.26-0001_R0.pdf", "File Baru": "S.26-0002_R1.pdf",
	}, byOrder, byDetail, byNumber)
	if certificate != nil || status != "ambiguous" {
		t.Fatalf("conflicting document numbers should not be assigned: %v %s", certificate, status)
	}
	certificate, status = resolveActivity("Billing", map[string]any{"No. Order": ""},
		map[string][]*activityCertificate{"": {massa}}, byDetail, byNumber)
	if certificate != nil || status != "unmatched" {
		t.Fatalf("empty order must not identify a certificate: %v %s", certificate, status)
	}
}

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
