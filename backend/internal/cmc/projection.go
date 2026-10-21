package cmc

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Projection is the same read model used by the CMC API. The portal's common
// table adapter reuses its session/grant/laboratory authorization unchanged.
type Projection = result

func ReadProjection(db *pgxpool.Pool, r *http.Request) (Projection, int, error) {
	api := &API{db: db, application: "main-portal", cookie: "satusnsu_main_session"}
	data, err := api.load(r)
	if err != nil {
		var problem apiError
		if errors.As(err, &problem) {
			return data, problem.status, err
		}
		return data, http.StatusServiceUnavailable, fail(503, "Data CMC belum dapat dimuat")
	}
	return data, http.StatusOK, nil
}

func (record Record) CurrentStatus() Event { return record.current() }
