package sistu

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAutomaticSourceCheckRequiresRenewableAuthentication(t *testing.T) {
	for _, key := range []string{"SISTU_DRIVE_SERVICE_ACCOUNT_JSON", "SISTU_DRIVE_REFRESH_TOKEN", "SISTU_DRIVE_CLIENT_ID", "SISTU_DRIVE_CLIENT_SECRET", "SISTU_DRIVE_ACCESS_TOKEN"} {
		t.Setenv(key, "")
	}
	if driveAutoCheckAvailable() {
		t.Fatal("unconfigured source may not run unattended")
	}
	t.Setenv("SISTU_DRIVE_ACCESS_TOKEN", "unit-token")
	if driveAutoCheckAvailable() {
		t.Fatal("one-off access token is not a renewable connection")
	}
	t.Setenv("SISTU_DRIVE_REFRESH_TOKEN", "unit-refresh")
	t.Setenv("SISTU_DRIVE_CLIENT_ID", "unit-client")
	if driveAutoCheckAvailable() {
		t.Fatal("incomplete refresh-token configuration may not run unattended")
	}
	t.Setenv("SISTU_DRIVE_CLIENT_SECRET", "unit-secret")
	if !driveAutoCheckAvailable() {
		t.Fatal("complete OAuth refresh connection should be eligible for root probe")
	}
}

func TestSourceCheckRetryStaysBounded(t *testing.T) {
	for _, test := range []struct{ minutes, failures, want int }{{60, 0, 60}, {60, 1, 60}, {60, 2, 120}, {60, 12, 1440}, {60, 100000, 1440}, {1, 0, 15}, {2000, 0, 1440}} {
		if got := sourceCheckDelay(test.minutes, test.failures); got != time.Duration(test.want)*time.Minute {
			t.Fatalf("retry(%d,%d)=%v", test.minutes, test.failures, got)
		}
	}
}

func TestSourceScheduleRequiresOperationalSessionBeforeFileCapacity(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, nil, "main-portal")
	r := httptest.NewRequest("PUT", "/api/sistu/document-sources/10000000-0000-4000-8000-000000000002/schedule", strings.NewReader(`{"enabled":true,"minutes":60}`))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("schedule without session: %d %s", w.Code, w.Body.String())
	}
}
