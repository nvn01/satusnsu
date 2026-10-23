package adminops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

type OperationSettings struct {
	Revision          int   `json:"revision"`
	RetentionDays     int   `json:"retentionDays"`
	MaxUploadBytes    int64 `json:"maxUploadBytes"`
	StorageQuotaBytes int64 `json:"storageQuotaBytes"`
	MaxFiles          int   `json:"maxFiles"`
}
type settingsInput struct {
	RequestID        string            `json:"requestId"`
	ExpectedRevision int               `json:"expectedRevision"`
	Reason           string            `json:"reason"`
	Values           OperationSettings `json:"values"`
}
type queryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (h *Handler) settings(ctx context.Context, q queryer) (OperationSettings, error) {
	v := OperationSettings{RetentionDays: 30, MaxUploadBytes: h.cfg.MaxUploadBytes, StorageQuotaBytes: 1 << 30, MaxFiles: 128}
	e := q.QueryRow(ctx, `SELECT revision,retention_days,max_upload_bytes,storage_quota_bytes,max_files FROM operasi_pengaturan_versi ORDER BY revision DESC LIMIT 1`).Scan(&v.Revision, &v.RetentionDays, &v.MaxUploadBytes, &v.StorageQuotaBytes, &v.MaxFiles)
	if errors.Is(e, pgx.ErrNoRows) {
		return v, nil
	}
	if v.MaxUploadBytes > h.cfg.MaxUploadBytes {
		v.MaxUploadBytes = h.cfg.MaxUploadBytes
	}
	return v, e
}
func (h *Handler) validSettings(in settingsInput) bool {
	v := in.Values
	return validID(in.RequestID) && in.ExpectedRevision >= 0 && len(strings.TrimSpace(in.Reason)) >= 8 && len(in.Reason) <= 1000 && v.RetentionDays >= 7 && v.RetentionDays <= 90 && v.MaxUploadBytes >= 8<<20 && v.MaxUploadBytes <= h.cfg.MaxUploadBytes && v.StorageQuotaBytes >= 256<<20 && v.StorageQuotaBytes <= 4<<30 && v.MaxFiles >= 16 && v.MaxFiles <= 256
}
func actionHash(v any) string {
	raw, _ := json.Marshal(v)
	b := sha256.Sum256(raw)
	return hex.EncodeToString(b[:])
}
func configurationReplay(ctx context.Context, tx pgx.Tx, id, kind, hash, actor string) (json.RawMessage, bool, error) {
	var oldKind, oldHash, oldActor string
	var result json.RawMessage
	e := tx.QueryRow(ctx, `SELECT kind,request_hash,COALESCE(actor_id::text,''),result FROM operasi_konfigurasi_tindakan WHERE request_id=$1::uuid`, id).Scan(&oldKind, &oldHash, &oldActor, &result)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if e != nil {
		return nil, false, e
	}
	if kind != oldKind || hash != oldHash || actor != oldActor {
		return nil, false, pipelineFail("IDEMPOTENCY_CONFLICT", "Referensi tindakan telah dipakai dengan isian berbeda.")
	}
	return result, true, nil
}
func recordConfiguration(ctx context.Context, tx pgx.Tx, id, kind, hash, actor string, result any) error {
	raw, e := json.Marshal(result)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO operasi_konfigurasi_tindakan(request_id,kind,request_hash,actor_id,result) VALUES($1::uuid,$2,$3,$4::uuid,$5::jsonb)`, id, kind, hash, actor, raw)
	return e
}
func (h *Handler) configurationTx(w http.ResponseWriter, r *http.Request, a Actor) (pgx.Tx, bool) {
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "SETTINGS_UNAVAILABLE", "Pengaturan belum tersedia")
		return nil, false
	}
	if authorizeMutation(r.Context(), tx, a) != nil || extraGrant(r.Context(), tx, a.ID, "admin_data_maintenance") != nil {
		_ = tx.Rollback(r.Context())
		fail(w, 403, "MAINTENANCE_GRANT_REQUIRED", "Hak pemeliharaan diperlukan untuk tindakan ini")
		return nil, false
	}
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(42190627)`); e != nil {
		_ = tx.Rollback(r.Context())
		fail(w, 503, "SETTINGS_UNAVAILABLE", "Pengaturan belum dapat dikunci")
		return nil, false
	}
	return tx, true
}
func (h *Handler) previewSettings(w http.ResponseWriter, r *http.Request, a Actor) {
	var in settingsInput
	if !decodeAction(w, r, &in) {
		return
	}
	if !h.validSettings(in) {
		fail(w, 400, "INVALID_SETTINGS", "Nilai di luar batas yang didukung; batas unggah tidak boleh melampaui konfigurasi server")
		return
	}
	tx, ok := h.configurationTx(w, r, a)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	current, e := h.settings(r.Context(), tx)
	if e != nil || current.Revision != in.ExpectedRevision {
		fail(w, 409, "SETTINGS_CHANGED", "Pengaturan berubah. Muat ulang sebelum meninjau.")
		return
	}
	files, bytes, e := h.storageUsage()
	if e != nil {
		fail(w, 503, "STORAGE_UNAVAILABLE", "Penyimpanan belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"current": current, "proposed": in.Values, "files": files, "bytes": bytes, "exceedsProposedQuota": files > in.Values.MaxFiles || bytes > in.Values.StorageQuotaBytes, "effect": "Berlaku untuk upload dan retensi teknis berikutnya. Audit, sumber yang dipublikasikan, bukti dan data bisnis tetap disimpan."})
}
func (h *Handler) saveSettings(w http.ResponseWriter, r *http.Request, a Actor) {
	var in settingsInput
	if !decodeAction(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if !h.validSettings(in) {
		fail(w, 400, "INVALID_SETTINGS", "Periksa batas unggah, retensi, kuota dan alasan perubahan")
		return
	}
	tx, ok := h.configurationTx(w, r, a)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	hash := actionHash(in)
	if result, replay, e := configurationReplay(r.Context(), tx, in.RequestID, "SETTINGS", hash, a.ID); e != nil {
		fail(w, 409, "IDEMPOTENCY_CONFLICT", "Referensi tindakan sudah digunakan")
		return
	} else if replay {
		respond(w, 200, result)
		return
	}
	current, e := h.settings(r.Context(), tx)
	if e != nil || current.Revision != in.ExpectedRevision {
		fail(w, 409, "SETTINGS_CHANGED", "Pengaturan berubah. Tinjau ulang sebelum menyimpan.")
		return
	}
	v := in.Values
	v.Revision = current.Revision + 1
	_, e = tx.Exec(r.Context(), `INSERT INTO operasi_pengaturan_versi(revision,retention_days,max_upload_bytes,storage_quota_bytes,max_files,reason,actor_id) VALUES($1,$2,$3,$4,$5,$6,$7::uuid)`, v.Revision, v.RetentionDays, v.MaxUploadBytes, v.StorageQuotaBytes, v.MaxFiles, in.Reason, a.ID)
	result := map[string]any{"settings": v}
	if e == nil {
		e = recordConfiguration(r.Context(), tx, in.RequestID, "SETTINGS", hash, a.ID, result)
	}
	if e == nil {
		e = audit(r.Context(), tx, a.ID, "admin_data.settings", in.RequestID, map[string]any{"before": current, "after": v, "reason": in.Reason})
	}
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Pengaturan belum dapat dipastikan tersimpan. Muat ulang.")
		return
	}
	respond(w, 200, result)
}

type MappingEntry struct {
	Alias        string `json:"alias"`
	LaboratoryID string `json:"laboratoryId"`
}

func (h *Handler) readMapping(w http.ResponseWriter, r *http.Request, a Actor) {
	entries := []MappingEntry{}
	var revision int
	if h.db.QueryRow(r.Context(), `SELECT admin_sparta_mapping_revision()`).Scan(&revision) != nil {
		fail(w, 503, "MAPPING_UNAVAILABLE", "Mapping belum tersedia")
		return
	}
	rows, e := h.db.Query(r.Context(), `SELECT source_alias,laboratory_id::text FROM sparta_mapping WHERE revision=$1 ORDER BY source_alias`, revision)
	if e != nil {
		fail(w, 503, "MAPPING_UNAVAILABLE", "Mapping belum tersedia")
		return
	}
	for rows.Next() {
		var v MappingEntry
		if e = rows.Scan(&v.Alias, &v.LaboratoryID); e != nil {
			break
		}
		entries = append(entries, v)
	}
	rows.Close()
	if e != nil || rows.Err() != nil {
		fail(w, 503, "MAPPING_UNAVAILABLE", "Mapping belum dapat dibaca")
		return
	}
	labs := []map[string]string{}
	rows, e = h.db.Query(r.Context(), `SELECT id::text,nama FROM laboratorium WHERE aktif ORDER BY nama`)
	if e != nil {
		fail(w, 503, "MAPPING_UNAVAILABLE", "Daftar lab belum tersedia")
		return
	}
	for rows.Next() {
		var id, name string
		if e = rows.Scan(&id, &name); e != nil {
			break
		}
		labs = append(labs, map[string]string{"id": id, "name": name})
	}
	rows.Close()
	if e != nil || rows.Err() != nil {
		fail(w, 503, "MAPPING_UNAVAILABLE", "Daftar lab belum dapat dibaca")
		return
	}
	aliases := []string{}
	rows, e = h.db.Query(r.Context(), `SELECT DISTINCT lower(btrim(payload->>'attr_tipe_lab')) FROM sparta_baris_calon WHERE source_table='tb_pendaftarankalibrasi' AND NULLIF(btrim(payload->>'attr_tipe_lab'),'') IS NOT NULL ORDER BY 1 LIMIT 64`)
	if e == nil {
		for rows.Next() {
			var v string
			if rows.Scan(&v) == nil {
				aliases = append(aliases, v)
			}
		}
		rows.Close()
	}
	respond(w, 200, map[string]any{"revision": revision, "entries": entries, "laboratories": labs, "observedAliases": aliases, "permissions": h.permissions(r.Context(), a.ID)})
}
func (h *Handler) saveMapping(w http.ResponseWriter, r *http.Request, a Actor) {
	var in struct {
		RequestID        string         `json:"requestId"`
		ExpectedRevision int            `json:"expectedRevision"`
		Reason           string         `json:"reason"`
		Entries          []MappingEntry `json:"entries"`
	}
	if !decodeAction(w, r, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if !validID(in.RequestID) || in.ExpectedRevision < 0 || len(in.Reason) < 8 || len(in.Reason) > 1000 || len(in.Entries) > 32 {
		fail(w, 400, "INVALID_MAPPING", "Periksa mapping, versi dan alasan")
		return
	}
	seen := map[string]bool{}
	for i, v := range in.Entries {
		alias := strings.ToLower(strings.TrimSpace(v.Alias))
		if !validID(v.LaboratoryID) || len(alias) < 1 || len(alias) > 96 || seen[alias] || strings.ContainsAny(alias, "\r\n\t") {
			fail(w, 400, "INVALID_MAPPING", "Alias harus unik dan mengacu laboratorium aktif")
			return
		}
		seen[alias] = true
		in.Entries[i].Alias = alias
	}
	tx, ok := h.configurationTx(w, r, a)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	hash := actionHash(in)
	if result, replay, e := configurationReplay(r.Context(), tx, in.RequestID, "MAPPING", hash, a.ID); e != nil {
		fail(w, 409, "IDEMPOTENCY_CONFLICT", "Referensi tindakan sudah digunakan")
		return
	} else if replay {
		respond(w, 200, result)
		return
	}
	var revision int
	if tx.QueryRow(r.Context(), `SELECT admin_sparta_mapping_revision()`).Scan(&revision) != nil || revision != in.ExpectedRevision {
		fail(w, 409, "MAPPING_CHANGED", "Mapping berubah. Muat ulang sebelum menyimpan.")
		return
	}
	// Sharing the publication lease makes a mapping change precede or follow a
	// whole activation. It never changes the currently published projection.
	if _, e := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock_shared($1)`, publicationLock); e != nil {
		fail(w, 503, "MAPPING_UNAVAILABLE", "Penerapan sedang berlangsung. Coba lagi.")
		return
	}
	for _, v := range in.Entries {
		var active bool
		if tx.QueryRow(r.Context(), `SELECT aktif FROM laboratorium WHERE id=$1::uuid FOR SHARE`, v.LaboratoryID).Scan(&active) != nil || !active {
			fail(w, 400, "INVALID_MAPPING", "Laboratorium harus aktif")
			return
		}
	}
	revision++
	_, e := tx.Exec(r.Context(), `INSERT INTO sparta_mapping_versi(revision,entry_count,reason,actor_id) VALUES($1,$2,$3,$4::uuid)`, revision, len(in.Entries), in.Reason, a.ID)
	for _, v := range in.Entries {
		if e != nil {
			break
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO sparta_mapping(revision,source_alias,laboratory_id,actor_id,reason) VALUES($1,$2,$3::uuid,$4::uuid,$5)`, revision, v.Alias, v.LaboratoryID, a.ID, in.Reason)
	}
	result := map[string]any{"revision": revision, "requiresRevalidation": true}
	if e == nil {
		e = recordConfiguration(r.Context(), tx, in.RequestID, "MAPPING", hash, a.ID, result)
	}
	if e == nil {
		e = audit(r.Context(), tx, a.ID, "admin_data.mapping", in.RequestID, map[string]any{"revision": revision, "entries": in.Entries, "reason": in.Reason})
	}
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Mapping belum dapat dipastikan tersimpan. Muat ulang.")
		return
	}
	respond(w, 200, result)
}
