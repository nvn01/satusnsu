package adminops

import (
	"context"
	"time"
)

func (h *Handler) usage(ctx context.Context, since time.Time) any {
	var started *time.Time
	var views, failures, exports int64
	e := h.db.QueryRow(ctx, `SELECT min(bucket_minute) FROM operasi_ui_telemetri`).Scan(&started)
	if e != nil {
		return nil
	}
	e = h.db.QueryRow(ctx, `SELECT COALESCE(sum(event_count) FILTER(WHERE event='page_view'),0),COALESCE(sum(event_count) FILTER(WHERE event='frontend_error'),0),COALESCE(sum(event_count) FILTER(WHERE event='export_requested'),0) FROM operasi_ui_telemetri WHERE bucket_minute>=$1`, since).Scan(&views, &failures, &exports)
	if e != nil {
		return nil
	}
	type Page struct {
		Page    string `json:"page"`
		Views   int64  `json:"views"`
		Errors  int64  `json:"errors"`
		Exports int64  `json:"exports"`
	}
	pages := []Page{}
	rows, e := h.db.Query(ctx, `SELECT page,COALESCE(sum(event_count) FILTER(WHERE event='page_view'),0),COALESCE(sum(event_count) FILTER(WHERE event='frontend_error'),0),COALESCE(sum(event_count) FILTER(WHERE event='export_requested'),0) FROM operasi_ui_telemetri WHERE bucket_minute>=$1 GROUP BY page ORDER BY sum(event_count) FILTER(WHERE event='page_view') DESC NULLS LAST,page LIMIT 10`, since)
	if e != nil {
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var v Page
		if rows.Scan(&v.Page, &v.Views, &v.Errors, &v.Exports) != nil {
			return nil
		}
		pages = append(pages, v)
	}
	if rows.Err() != nil {
		return nil
	}
	var counts any
	if started != nil {
		counts = map[string]int64{"pageViews": views, "frontendErrors": failures, "exportRequests": exports}
	}
	var gaps int64
	e = h.db.QueryRow(ctx, `SELECT count(*) FROM operasi_data_peristiwa WHERE event_type IN('telemetry.gap','telemetry.started') AND occurred_at>=$1`, since).Scan(&gaps)
	return map[string]any{"startedAt": started, "counts": counts, "pages": pages, "definition": "Event yang dilaporkan browser; bukan jumlah pengguna unik. Error browser dan API dapat merujuk kegagalan yang sama.", "complete": e == nil && gaps == 0 && started != nil && !started.After(since.Add(time.Minute)) && h.collectorReady.Load() && h.dropped.Load() == 0 && time.Now().Unix()-h.lastFlush.Load() < 30}
}
