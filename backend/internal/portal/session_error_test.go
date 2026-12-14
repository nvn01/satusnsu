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
