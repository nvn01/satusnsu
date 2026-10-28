package sistu

import (
	"errors"
	"net/http"

	"github.com/nvn01/satusnsu/backend/internal/httpwork"
)

var documentSourceWork = httpwork.New(1)

// Current PIC scope is checked before reserving a long-running file operation;
// the handler still checks the exact source, lab and mutation grant itself.
func (api *API) sourceOperation(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, _, err := api.scope(r); err != nil {
			respondError(w, err)
			return
		}
		if r.Method != http.MethodGet && !api.guard(w, r) {
			return
		}
		bounded, release, err := documentSourceWork.Begin(w, r)
		if err != nil {
			if errors.Is(err, httpwork.ErrBusy) {
				w.Header().Set("Retry-After", "5")
				respondError(w, fail(429, "Berkas lain sedang diproses. Coba lagi sesaat."))
			} else {
				respondError(w, fail(503, "Pemrosesan berkas belum dapat dimulai"))
			}
			return
		}
		defer release()
		next(w, bounded)
	}
}
