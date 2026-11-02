package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nvn01/satusnsu/backend/internal/sistu"
)

type databasePinger interface {
	Ping(context.Context) error
}

func New(service string, database *pgxpool.Pool) http.Handler {
	return newPortal(nil, service, database)
}

// NewRuntime starts the operational worker once, tied to the server lifecycle.
// Test handlers created with New do not start background database goroutines.
func NewRuntime(ctx context.Context, service string, database *pgxpool.Pool) http.Handler {
	return newPortal(ctx, service, database)
}

func newPortal(runtimeCtx context.Context, service string, database *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, map[string]string{"status": "ok", "service": service})
	})
	mux.HandleFunc("GET /readyz", func(response http.ResponseWriter, request *http.Request) {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		defer cancel()
		if err := database.Ping(ctx); err != nil {
			writeJSON(response, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(response, http.StatusOK, map[string]string{"status": "ready", "service": service})
	})
	operations := registerSpartaRoutes(mux, service, database)
	if runtimeCtx != nil {
		operations.Start(runtimeCtx)
		sistu.StartDocumentSourceSync(runtimeCtx, database)
		return operations.Middleware(operations.PublicationReads(mux))
	}
	return mux
}

func writeJSON(response http.ResponseWriter, status int, body any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(body)
}
