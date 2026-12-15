package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestSessionFailureResponses(t *testing.T) {
	for _, err := range []error{errMissingSession, fmt.Errorf("lookup: %w", pgx.ErrNoRows), errNoPortalGrant, errNoLabGrant} {
		w := httptest.NewRecorder()
		writeSessionError(w, err)
		if w.Code != 401 || !strings.Contains(w.Body.String(), "SESSION_REQUIRED") || w.Header().Get("Retry-After") != "" {
			t.Errorf("%v: unexpected login response %d %s", err, w.Code, w.Body)
		}
	}
	for _, err := range []error{context.DeadlineExceeded, errors.New("sensitive database details")} {
		w := httptest.NewRecorder()
		writeSessionError(w, err)
		if w.Code != 503 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Retry-After") == "" ||
			!strings.Contains(w.Body.String(), "SESSION_UNAVAILABLE") || strings.Contains(w.Body.String(), err.Error()) {
			t.Errorf("unexpected outage response %d %s", w.Code, w.Body)
		}
	}
}

func TestLoginFailuresKeepOutagesSeparate(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{nil, 401},
		{fmt.Errorf("lookup: %w", pgx.ErrNoRows), 401},
		{errNoPortalGrant, 403},
		{errNoLabGrant, 403},
		{context.DeadlineExceeded, 503},
		{errors.New("sensitive database details"), 503},
	} {
		w := httptest.NewRecorder()
		writeLoginError(w, tc.err)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" ||
			(w.Header().Get("Retry-After") != "") != (tc.want == 503) || strings.Contains(w.Body.String(), "sensitive") {
			t.Errorf("login error %v: %d %s", tc.err, w.Code, w.Body)
		}
	}
}
