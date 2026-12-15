package portal

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

var (
	errMissingSession = errors.New("missing session")
	errNoPortalGrant  = errors.New("no supported current application grant")
	errNoLabGrant     = errors.New("no current laboratory membership")
)

// Only a definite authentication failure should trigger a sign-in redirect.
// A failed database read provides no evidence that the session expired.
func sessionProblem(err error) (int, string) {
	if errors.Is(err, errMissingSession) || errors.Is(err, pgx.ErrNoRows) ||
		errors.Is(err, errNoPortalGrant) || errors.Is(err, errNoLabGrant) {
		return http.StatusUnauthorized, "Silakan masuk"
	}
	return http.StatusServiceUnavailable, "Pemeriksaan sesi sementara tidak tersedia. Coba lagi."
}

func writeSessionError(w http.ResponseWriter, err error) {
	status, message := sessionProblem(err)
	w.Header().Set("Cache-Control", "no-store")
	code := "SESSION_REQUIRED"
	if status == http.StatusServiceUnavailable {
		code = "SESSION_UNAVAILABLE"
		w.Header().Set("Retry-After", "5")
	}
	writeJSON(w, status, map[string]string{"error": message, "code": code})
}

// Rejected credentials and missing grants need different remedies. Database
// errors at either step are retryable and must not imply a failed password.
func writeLoginError(w http.ResponseWriter, err error) {
	w.Header().Set("Cache-Control", "no-store")
	switch {
	case err == nil || errors.Is(err, pgx.ErrNoRows):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Akun, sandi, atau akses aplikasi tidak cocok"})
	case errors.Is(err, errNoPortalGrant) || errors.Is(err, errNoLabGrant):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Akses atau keanggotaan laboratorium belum tersedia"})
	default:
		writeSessionError(w, err)
	}
}
