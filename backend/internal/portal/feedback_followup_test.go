package portal

import (
	"net/url"
	"strings"
	"testing"
)

func TestFeedbackDraftRequiresDifferentEvidenceForReplyAndClosure(t *testing.T) {
	base := feedbackInput{Status: "RESPONDED", Response: "Tanggapan telah diberikan", AssigneeID: "10000000-0000-4000-8000-000000000001", RequestID: "10000000-0000-4000-8000-000000000002"}
	if err := base.validate(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		status, action, evidence, notes string
		valid                           bool
	}{
		{"DONE", "", "", "", false}, {"DONE", "Perbaikan", "", "", false}, {"DONE", "Perbaikan", "BA-01", "", true},
		{"IN_PROGRESS", "Perbaikan", "", "", true}, {"OPEN", "", "", "", false}, {"OPEN", "", "", "Telaah ulang", true},
		{"NO_ACTION", "", "", "", false}, {"NO_ACTION", "", "", "Apresiasi tanpa permintaan tindakan", true}, {"UNTRACKED", "", "", "", false},
	}
	for _, tc := range cases {
		v := base
		v.Status = tc.status
		v.Action = tc.action
		v.Evidence = tc.evidence
		v.Notes = tc.notes
		if err := v.validate(); (err == nil) != tc.valid {
			t.Errorf("%s valid=%v, error=%v", tc.status, tc.valid, err)
		}
	}
	for _, date := range []string{"2026-02-30", "2999-01-01", "not-a-date"} {
		v := base
		v.OccurredOn = date
		if v.validate() == nil {
			t.Fatal("invalid event date accepted")
		}
	}
	if portalProfile("service_followup_mrb") != "service" {
		t.Fatal("service role must have its own workspace")
	}
	if _, status, _ := resolvePortalScope("service", url.Values{}); status != 403 {
		t.Fatal("service role gained directorate analytics")
	}
}
func TestFeedbackFilterDoesNotInventHandlingFromUnknown(t *testing.T) {
	items := []feedbackItem{{Key: "a", Year: "2026", Field: "massa", Status: "UNTRACKED", Comment: "Mohon informasi"}, {Key: "b", Year: "2026", Field: "massa", Status: "RESPONDED", Comment: "Terima kasih"}, {Key: "c", Year: "2025", Field: "panjang", Status: "DONE"}}
	f, e := parseFeedbackFilter(url.Values{"year": {"2026"}, "status": {"RESPONDED"}})
	if e != nil {
		t.Fatal(e)
	}
	if len(filterFeedback(items, f, false)) != 2 || len(filterFeedback(items, f, true)) != 1 {
		t.Fatal("status changed overview denominator or year scope")
	}
	if !strings.Contains(feedbackStatusLabel("UNTRACKED"), "Belum ada catatan") {
		t.Fatal("unknown source history must stay unknown")
	}
	for _, q := range []url.Values{{"status": {"UNANSWERED"}}, {"year": {"no"}}, {"page": {"0"}}, {"q": {strings.Repeat("a", 201)}}} {
		if _, err := parseFeedbackFilter(q); err == nil {
			t.Fatal("invalid filter accepted")
		}
	}
}
