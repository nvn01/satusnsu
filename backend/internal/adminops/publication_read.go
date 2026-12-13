package adminops

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Publication struct {
	ID          string          `json:"id"`
	BatchID     string          `json:"batchId"`
	PreviousID  *string         `json:"previousId"`
	CandidateID *string         `json:"candidateId"`
	Action      string          `json:"action"`
	Revision    int64           `json:"revision"`
	Reason      string          `json:"reason"`
	SourceDate  *time.Time      `json:"sourceDate"`
	CreatedAt   time.Time       `json:"createdAt"`
	FileName    string          `json:"fileName"`
	Checksum    string          `json:"checksum"`
	V2FileName  string          `json:"v2FileName,omitempty"`
	Active      bool            `json:"active"`
	Manifest    json.RawMessage `json:"manifest"`
}

func (h *Handler) publications(w http.ResponseWriter, r *http.Request, a Actor) {
	p, n := pagination(r)
	items := []Publication{}
	rows, e := h.db.Query(r.Context(), `SELECT p.id::text,p.batch_id::text,p.previous_id::text,p.candidate_id::text,p.action,p.revision,p.reason,p.declared_source_date,p.created_at,COALESCE(b.nama_berkas_asli,''),COALESCE(b.checksum_berkas,''),COALESCE(v2.nama_berkas_asli,''),EXISTS(SELECT 1 FROM sparta_aktif a WHERE a.publication_id=p.id),p.manifest FROM sparta_publikasi p JOIN batch_impor b ON b.id=p.batch_id LEFT JOIN batch_impor v2 ON v2.id=p.v2_batch_id ORDER BY p.revision DESC LIMIT $1 OFFSET $2`, n, (p-1)*n)
	if e != nil {
		fail(w, 503, "PUBLICATIONS_UNAVAILABLE", "Riwayat versi sumber belum tersedia")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var v Publication
		if e = rows.Scan(&v.ID, &v.BatchID, &v.PreviousID, &v.CandidateID, &v.Action, &v.Revision, &v.Reason, &v.SourceDate, &v.CreatedAt, &v.FileName, &v.Checksum, &v.V2FileName, &v.Active, &v.Manifest); e != nil {
			fail(w, 503, "PUBLICATIONS_UNAVAILABLE", "Riwayat versi sumber belum dapat dibaca")
			return
		}
		items = append(items, v)
	}
	if rows.Err() != nil {
		fail(w, 503, "PUBLICATIONS_UNAVAILABLE", "Riwayat versi sumber belum tersedia")
		return
	}
	var revision int64
	_ = h.db.QueryRow(r.Context(), `SELECT COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0)`).Scan(&revision)
	var total int
	if h.db.QueryRow(r.Context(), `SELECT count(*) FROM sparta_publikasi`).Scan(&total) != nil {
		fail(w, 503, "PUBLICATIONS_UNAVAILABLE", "Jumlah versi belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "revision": revision, "permissions": h.permissions(r.Context(), a.ID), "page": p, "pageSize": n})
}

// A separate bounded pool prevents read leases from exhausting connections
// needed by the queries constructing each response/export.
func (h *Handler) startReadPool(ctx context.Context) {
	config := h.db.Config().Copy()
	config.MaxConns = 8
	config.MinConns = 0
	config.MinIdleConns = 0
	pool, e := pgxpool.NewWithConfig(ctx, config)
	if e != nil {
		return
	}
	h.readDB = pool
	go func() { <-ctx.Done(); pool.Close() }()
}
func (h *Handler) PublicationReads(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/api/auth/") || strings.HasPrefix(r.URL.Path, "/api/admin-data/") || strings.HasPrefix(r.URL.Path, "/api/telemetry/") {
			next.ServeHTTP(w, r)
			return
		}
		if h.readDB == nil {
			fail(w, 503, "SOURCE_READ_UNAVAILABLE", "Sumber belum dapat dibaca secara konsisten; coba lagi.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		tx, e := h.readDB.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
		if e != nil {
			fail(w, 503, "SOURCE_READ_UNAVAILABLE", "Sumber belum dapat dibaca; coba lagi.")
			return
		}
		defer tx.Rollback(context.Background())
		if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared($1)`, publicationLock); e != nil {
			fail(w, 503, "SOURCE_READ_UNAVAILABLE", "Sumber sedang diperbarui. Coba lagi sesaat.")
			return
		}
		var publication string
		var revision int64
		e = tx.QueryRow(ctx, `SELECT COALESCE((SELECT publication_id::text FROM sparta_aktif WHERE singleton),'legacy:'||COALESCE(admin_sparta_active_batch()::text,'unavailable')),COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0)`).Scan(&publication, &revision)
		if e != nil {
			fail(w, 503, "SOURCE_READ_UNAVAILABLE", "Identitas sumber belum dapat dibaca.")
			return
		}
		w.Header().Set("X-Sparta-Publication", publication)
		w.Header().Set("X-Sparta-Revision", strconv.FormatInt(revision, 10))
		w.Header().Set("Cache-Control", "no-store")
		if expected := r.Header.Get("X-Sparta-Publication"); expected != "" && expected != publication {
			fail(w, 409, "SOURCE_VERSION_CHANGED", "Sumber aktif berubah. Muat ulang halaman agar angka dan rincian tetap konsisten.")
			return
		}
		servePublicationRead(ctx, next, w, r)
	})
}

// ServeMux sets Pattern on the request it receives. Propagate only
// that template back to telemetry, including when a handler panics.
func servePublicationRead(ctx context.Context, next http.Handler, w http.ResponseWriter, r *http.Request) {
	scoped := r.WithContext(ctx)
	defer func() { r.Pattern = scoped.Pattern }()
	next.ServeHTTP(w, scoped)
}
