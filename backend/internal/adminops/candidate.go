package adminops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

type Candidate struct {
	ID               string          `json:"id"`
	UploadID         string          `json:"uploadId"`
	V1UploadID       *string         `json:"v1UploadId"`
	Adapter          string          `json:"adapter"`
	State            string          `json:"state"`
	Phase            string          `json:"phase"`
	Attempt          int             `json:"attempt"`
	Processed        int             `json:"processed"`
	BaselineBatchID  *string         `json:"baselineBatchId"`
	BaselineRevision int64           `json:"baselineRevision"`
	MappingRevision  int             `json:"mappingRevision"`
	Extraction       json.RawMessage `json:"extraction"`
	Comparison       json.RawMessage `json:"comparison"`
	ErrorCode        *string         `json:"errorCode"`
	ErrorMessage     *string         `json:"errorMessage"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
	FinishedAt       *time.Time      `json:"finishedAt"`
	Stale            bool            `json:"stale"`
	Published        bool            `json:"published"`
}
type Validation struct {
	Rule       string          `json:"rule"`
	Severity   string          `json:"severity"`
	Table      *string         `json:"table"`
	Affected   int             `json:"affected"`
	SampleKeys json.RawMessage `json:"sampleKeys"`
	Message    string          `json:"message"`
}
type DatasetDiff struct {
	Table        string `json:"table"`
	Before       int    `json:"before"`
	After        int    `json:"after"`
	Added        int    `json:"added"`
	Changed      int    `json:"changed"`
	Unchanged    int    `json:"unchanged"`
	Missing      int    `json:"missing"`
	Deleted      int    `json:"deleted"`
	IdentityKind string `json:"identityKind"`
}

const candidateColumns = `id::text,upload_id::text,v1_upload_id::text,adapter_version,state,phase,attempt,processed_rows,baseline_batch_id::text,baseline_revision,mapping_revision,extraction,comparison,error_code,error_message,created_at,updated_at,finished_at`

func scanCandidate(row interface{ Scan(...any) error }) (Candidate, error) {
	var c Candidate
	err := row.Scan(&c.ID, &c.UploadID, &c.V1UploadID, &c.Adapter, &c.State, &c.Phase, &c.Attempt, &c.Processed, &c.BaselineBatchID, &c.BaselineRevision, &c.MappingRevision, &c.Extraction, &c.Comparison, &c.ErrorCode, &c.ErrorMessage, &c.CreatedAt, &c.UpdatedAt, &c.FinishedAt)
	return c, err
}
func decodeAction(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		fail(w, 400, "INVALID_ACTION", "Isian tindakan tidak valid")
		return false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		fail(w, 400, "INVALID_ACTION", "Kirim satu tindakan saja")
		return false
	}
	return true
}
func (h *Handler) createCandidate(w http.ResponseWriter, r *http.Request, a Actor) {
	id := r.PathValue("id")
	if !validID(id) {
		fail(w, 404, "JOB_NOT_FOUND", "Pekerjaan tidak ditemukan")
		return
	}
	var in struct {
		RequestID            string `json:"requestId"`
		Revalidate           bool   `json:"revalidate"`
		V1UploadID           string `json:"v1UploadId"`
		PreparePublication   bool   `json:"preparePublication"`
		UsePublishedBaseline bool   `json:"usePublishedBaseline"`
	}
	if !decodeAction(w, r, &in) {
		return
	}
	if !validID(in.RequestID) {
		fail(w, 400, "INVALID_REQUEST_ID", "Referensi tindakan tidak valid")
		return
	}
	if (in.PreparePublication && in.V1UploadID == "" && !in.UsePublishedBaseline) || in.UsePublishedBaseline && in.V1UploadID != "" || (in.V1UploadID != "" && (!validID(in.V1UploadID) || in.V1UploadID == id)) {
		fail(w, 400, "INVALID_BACKUP_PAIR", "Pilih backup V1 yang berbeda dari backup V2")
		return
	}
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "PREVIEW_UNAVAILABLE", "Pratinjau belum tersedia")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Akses Admin Data sudah tidak berlaku")
		return
	}
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(42190624)`); e != nil {
		fail(w, 503, "PREVIEW_UNAVAILABLE", "Antrean belum tersedia")
		return
	}
	c, e := scanCandidate(tx.QueryRow(r.Context(), `SELECT `+candidateColumns+` FROM sparta_calon WHERE request_id=$1::uuid`, in.RequestID))
	if e == nil {
		if c.UploadID != id || stringOrEmpty(c.V1UploadID) != in.V1UploadID || (c.Adapter == v2UpdateVersion) != in.UsePublishedBaseline || !in.UsePublishedBaseline && (c.Adapter == combinedSourceVersion) != in.PreparePublication {
			fail(w, 409, "IDEMPOTENCY_CONFLICT", "Referensi tindakan sudah dipakai untuk pekerjaan lain")
			return
		}
		respond(w, 200, map[string]any{"candidate": c})
		return
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		fail(w, 503, "PREVIEW_UNAVAILABLE", "Pratinjau belum dapat dibaca")
		return
	}
	var retained int
	var retainedBytes int64
	e = tx.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM sparta_calon WHERE artifacts_expired_at IS NULL AND NOT EXISTS(SELECT 1 FROM sparta_publikasi p WHERE p.candidate_id=sparta_calon.id)),pg_total_relation_size('sparta_baris_calon')`).Scan(&retained, &retainedBytes)
	if e != nil || retained >= 20 || retainedBytes > 512<<20 {
		fail(w, 409, "PREVIEW_CAPACITY", "Ruang pratinjau mencapai batas. Periksa penyimpanan dan versi yang masih diperlukan sebelum membuat pratinjau baru.")
		return
	}
	var state, key string
	var rawReport []byte
	e = tx.QueryRow(r.Context(), `SELECT state,storage_key,inspection FROM operasi_data_pekerjaan WHERE id=$1::uuid FOR SHARE`, id).Scan(&state, &key, &rawReport)
	var report Report
	if e != nil || state != "INSPECTED" || json.Unmarshal(rawReport, &report) != nil || report.SchemaOnly {
		fail(w, 409, "INSPECTION_REQUIRED", "Selesaikan pemeriksaan backup yang berisi struktur dan data terlebih dahulu")
		return
	}
	adapter := extractionVersion
	if in.UsePublishedBaseline {
		var available bool
		e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id
 WHERE a.singleton AND p.v2_batch_id IS NOT NULL AND EXISTS(SELECT 1 FROM sparta_identitas_aktif WHERE schema_version='V1'))`).Scan(&available)
		if e != nil || !available || !isV2Backup(&report) {
			fail(w, 409, "HISTORICAL_BASELINE_REQUIRED", "Publikasikan baseline historis dan bukti V2 terlebih dahulu sebelum memakai pembaruan V2 saja")
			return
		}
		adapter = v2UpdateVersion
	} else if in.V1UploadID != "" {
		if !isV2Backup(&report) || !h.availableV1Backup(r.Context(), tx, in.V1UploadID) {
			fail(w, 409, "INVALID_BACKUP_PAIR", "Pilih backup V2 dan backup V1 yang telah diperiksa dan masih tersedia")
			return
		}
		adapter = reconciliationVersion
		if in.PreparePublication {
			adapter = combinedSourceVersion
		}
	} else if isV2Backup(&report) || isV1Backup(&report) && report.Tables == 96 {
		fail(w, 409, "BACKUP_PAIR_REQUIRED", "Buka pratinjau pada backup V2 dan pilih backup V1 sebagai pembanding")
		return
	}
	if !h.availableBackupFile(key) {
		fail(w, 409, "FILE_UNAVAILABLE", "File sumber sudah tidak tersedia. Unggah ulang file yang sama.")
		return
	}
	c, e = scanCandidate(tx.QueryRow(r.Context(), `SELECT `+candidateColumns+` FROM sparta_calon WHERE upload_id=$1::uuid AND artifacts_expired_at IS NULL AND adapter_version=$2 AND v1_upload_id IS NOT DISTINCT FROM NULLIF($4,'')::uuid AND baseline_batch_id IS NOT DISTINCT FROM admin_sparta_active_batch() AND baseline_revision=COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0) AND mapping_revision=admin_sparta_mapping_revision() AND (state IN('QUEUED','RUNNING') OR (NOT $3 AND state IN('READY','BLOCKED'))) ORDER BY created_at DESC LIMIT 1`, id, adapter, in.Revalidate, in.V1UploadID))
	if e == nil {
		respond(w, 200, map[string]any{"candidate": c})
		return
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		fail(w, 503, "PREVIEW_UNAVAILABLE", "Pratinjau belum tersedia")
		return
	}
	cid := newID()
	_, e = tx.Exec(r.Context(), `INSERT INTO sparta_calon(id,upload_id,adapter_version,request_id,baseline_batch_id,baseline_revision,mapping_revision,state,phase,creator_id,v1_upload_id) VALUES($1::uuid,$2::uuid,$3,$4::uuid,admin_sparta_active_batch(),COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0),admin_sparta_mapping_revision(),'QUEUED','extracting',$5::uuid,NULLIF($6,'')::uuid)`, cid, id, adapter, in.RequestID, a.ID, in.V1UploadID)
	if e == nil {
		e = audit(r.Context(), tx, a.ID, "admin_data.preview", id, map[string]string{"candidateId": cid, "adapter": adapter, "v1UploadId": in.V1UploadID})
	}
	if e == nil {
		e = addEvent(r.Context(), tx, id, a.ID, "admin_data.preview", "QUEUED", "extracting", "Pratinjau data dijadwalkan; sumber aktif tetap dipakai", map[string]string{"candidateId": cid})
	}
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 409, "PREVIEW_CONFLICT", "Pratinjau belum diantrekan atau tindakan sudah tersimpan. Muat ulang pekerjaan sebelum mencoba lagi.")
		return
	}
	h.signal()
	c, e = h.readCandidate(r.Context(), cid)
	if e != nil {
		fail(w, 503, "PREVIEW_READ_FAILED", "Pratinjau sudah diantrekan. Muat ulang pekerjaan.")
		return
	}
	respond(w, 202, map[string]any{"candidate": c})
}
func (h *Handler) readCandidate(ctx context.Context, id string) (Candidate, error) {
	c, e := scanCandidate(h.db.QueryRow(ctx, `SELECT `+candidateColumns+` FROM sparta_calon WHERE id=$1::uuid`, id))
	if e != nil {
		return c, e
	}
	e = h.db.QueryRow(ctx, `SELECT artifacts_expired_at IS NOT NULL OR baseline_batch_id IS DISTINCT FROM admin_sparta_active_batch() OR baseline_revision<>COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0) OR mapping_revision<>admin_sparta_mapping_revision(), EXISTS(SELECT 1 FROM sparta_publikasi p WHERE p.candidate_id=c.id) FROM sparta_calon c WHERE id=$1::uuid`, id).Scan(&c.Stale, &c.Published)
	return c, e
}
func (h *Handler) candidateDetail(w http.ResponseWriter, r *http.Request, _ Actor) {
	id := r.PathValue("candidate")
	if !validID(id) {
		fail(w, 404, "PREVIEW_NOT_FOUND", "Pratinjau tidak ditemukan")
		return
	}
	c, e := h.readCandidate(r.Context(), id)
	if e != nil {
		fail(w, 404, "PREVIEW_NOT_FOUND", "Pratinjau belum dapat dibaca")
		return
	}
	v := []Validation{}
	rows, e := h.db.Query(r.Context(), `SELECT rule,severity,source_table,affected,sample_keys,message FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid ORDER BY CASE severity WHEN 'BLOCK' THEN 0 WHEN 'WARNING' THEN 1 ELSE 2 END,rule,source_table LIMIT 200`, id)
	if e != nil {
		fail(w, 503, "VALIDATION_UNAVAILABLE", "Hasil validasi belum tersedia")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var item Validation
		if e = rows.Scan(&item.Rule, &item.Severity, &item.Table, &item.Affected, &item.SampleKeys, &item.Message); e != nil {
			fail(w, 503, "VALIDATION_UNAVAILABLE", "Hasil validasi belum tersedia")
			return
		}
		v = append(v, item)
	}
	if rows.Err() != nil {
		fail(w, 503, "VALIDATION_UNAVAILABLE", "Hasil validasi belum tersedia")
		return
	}
	respond(w, 200, map[string]any{"candidate": c, "validations": v})
}
func (h *Handler) claimCandidate(ctx context.Context, owner string) (string, error) {
	tx, e := h.db.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer tx.Rollback(ctx)
	var locked bool
	if e = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(42190622)`).Scan(&locked); e != nil || !locked {
		return "", pgx.ErrNoRows
	}
	var busy bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM operasi_data_pekerjaan WHERE state='RUNNING' AND lease_until>now()) OR EXISTS(SELECT 1 FROM sparta_calon WHERE state='RUNNING' AND lease_until>now()) OR EXISTS(SELECT 1 FROM sparta_tindakan WHERE state='RUNNING' AND lease_until>now())`).Scan(&busy)
	if e != nil {
		return "", e
	}
	if busy {
		return "", pgx.ErrNoRows
	}
	var id, actor, upload string
	e = tx.QueryRow(ctx, `WITH next AS(SELECT id FROM sparta_calon WHERE state='QUEUED' ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE sparta_calon c SET state='RUNNING',phase='extracting',attempt=attempt+1,lease_owner=$1,lease_until=now()+interval '60 seconds',heartbeat_at=now(),updated_at=now() FROM next WHERE c.id=next.id RETURNING c.id::text,COALESCE(c.creator_id::text,''),c.upload_id::text`, owner).Scan(&id, &actor, &upload)
	if e != nil {
		return "", e
	}
	if workerGrant(ctx, tx, actor) != nil {
		_, e = tx.Exec(ctx, `UPDATE sparta_calon SET state='FAILED',phase='failed',error_code='ACCESS_REVOKED',error_message='Akses pelaksana sudah tidak berlaku',lease_owner=NULL,lease_until=NULL,finished_at=now() WHERE id=$1::uuid`, id)
		if e == nil {
			e = audit(ctx, tx, "", "admin_data.preview_denied", upload, map[string]string{"candidateId": id})
		}
		if e != nil {
			return "", e
		}
		return "", tx.Commit(ctx)
	}
	e = addEvent(ctx, tx, upload, "", "admin_data.preview_started", "RUNNING", "extracting", "Ekstraksi allowlist dimulai tanpa menjalankan SQL", map[string]string{"candidateId": id})
	if e != nil {
		return "", e
	}
	if e = tx.Commit(ctx); e != nil {
		return "", e
	}
	return id, nil
}
func (h *Handler) buildCandidate(parent context.Context, id, owner string) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Minute)
	defer cancel()
	var source, v1 previewBackup
	var adapter string
	var mappingRevision int
	var sourceBytes int64
	if h.db.QueryRow(ctx, `SELECT j.id::text,j.storage_key,j.source_sha256,j.filename,COALESCE((j.inspection->>'tables')::integer,0),c.adapter_version,c.mapping_revision,
 COALESCE(v.id::text,''),COALESCE(v.storage_key,''),COALESCE(v.source_sha256,''),COALESCE(v.filename,''),COALESCE((v.inspection->>'tables')::integer,0),j.size_bytes+COALESCE(v.size_bytes,0)
 FROM sparta_calon c JOIN operasi_data_pekerjaan j ON j.id=c.upload_id LEFT JOIN operasi_data_pekerjaan v ON v.id=c.v1_upload_id
 WHERE c.id=$1::uuid AND c.state='RUNNING' AND c.lease_owner=$2`, id, owner).Scan(
		&source.ID, &source.storageKey, &source.Checksum, &source.Name, &source.Tables, &adapter, &mappingRevision,
		&v1.ID, &v1.storageKey, &v1.Checksum, &v1.Name, &v1.Tables, &sourceBytes) != nil {
		return
	}
	upload := source.ID
	heartbeatDone := make(chan struct{})
	defer close(heartbeatDone)
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-heartbeatDone:
				return
			case <-ticker.C:
				var stop bool
				e := h.db.QueryRow(ctx, `UPDATE sparta_calon SET heartbeat_at=now(),lease_until=now()+interval '60 seconds' WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2 RETURNING cancel_requested`, id, owner).Scan(&stop)
				if e != nil || stop {
					cancel()
					return
				}
				h.workerBeat.Store(time.Now().Unix())
			}
		}
	}()
	release, e := h.admitHeavy(ctx, sourceBytes)
	if e != nil {
		message, code := "Prasyarat pemrosesan belum tersedia.", "RESOURCE_UNAVAILABLE"
		var p pipelineError
		if errors.As(e, &p) {
			message, code = p.message, p.code
		}
		h.finishCandidateFailure(id, upload, owner, message, code)
		return
	}
	defer release()
	tx, e := h.db.Begin(ctx)
	if e != nil {
		return
	}
	defer tx.Rollback(context.Background())
	_, e = tx.Exec(ctx, `DELETE FROM sparta_baris_calon WHERE candidate_id=$1::uuid`, id)
	if e == nil {
		_, e = tx.Exec(ctx, `DELETE FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid`, id)
	}
	chunk := [][]any{}
	chunkBytes := 0
	total := 0
	flush := func() error {
		if len(chunk) == 0 {
			return nil
		}
		_, err := tx.CopyFrom(ctx, pgx.Identifier{"sparta_baris_calon"}, []string{"candidate_id", "source_table", "source_key", "source_ordinal", "payload"}, pgx.CopyFromRows(chunk))
		chunk = nil
		chunkBytes = 0
		return err
	}
	last := time.Time{}
	emit := func(row extractedRow) error {
		chunk = append(chunk, []any{id, row.Table, row.Key, row.Ordinal, row.Data})
		chunkBytes += len(row.Data)
		total++
		if len(chunk) >= 500 || chunkBytes >= 2<<20 {
			if err := flush(); err != nil {
				return err
			}
		}
		if time.Since(last) > time.Second {
			last = time.Now()
			_, err := h.db.Exec(ctx, `UPDATE sparta_calon SET processed_rows=$2,updated_at=now() WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$3`, id, total, owner)
			return err
		}
		return nil
	}
	var report extractionReport
	var comparison any
	var reconciliation reconciliationComparison
	if e == nil && adapter == v2UpdateVersion {
		report, reconciliation, e = h.buildV2Update(ctx, tx, id, source, mappingRevision, emit)
		comparison = reconciliation
	} else if e == nil && (adapter == reconciliationVersion || adapter == combinedSourceVersion) {
		report, reconciliation, e = h.buildReconciliation(ctx, tx, v1, source, mappingRevision, adapter == combinedSourceVersion, emit)
		comparison = reconciliation
	} else if e == nil && adapter == extractionVersion {
		path, pathErr := h.privatePath(source.storageKey)
		e = pathErr
		if e == nil {
			var f *os.File
			f, e = os.Open(path)
			if e == nil {
				digest := sha256.New()
				report, e = extractSparta(ctx, io.TeeReader(f, digest), emit, nil)
				_ = f.Close()
				if e == nil && hex.EncodeToString(digest.Sum(nil)) != source.Checksum {
					e = errSourceContract
				}
			}
		}
	} else if e == nil {
		e = errSourceContract
	}
	if e == nil {
		e = flush()
	}
	if parent.Err() != nil {
		return
	}
	if e == nil && adapter == v2UpdateVersion {
		comparison, e = compareV2Update(ctx, tx, id, report, reconciliation.Summary)
	} else if e == nil && (adapter == extractionVersion || adapter == combinedSourceVersion) {
		var datasetComparison map[string]any
		datasetComparison, e = h.compareCandidate(ctx, tx, id, report)
		if e == nil && adapter == combinedSourceVersion {
			datasetComparison["reconciliation"] = reconciliation.Summary
			datasetComparison["v2Extraction"] = reconciliation.V2Extraction
		}
		comparison = datasetComparison
	}
	if e != nil {
		_ = tx.Rollback(context.Background())
		message := extractionError(e)
		if adapter == reconciliationVersion || adapter == combinedSourceVersion || adapter == v2UpdateVersion {
			message = reconciliationError(e)
		}
		h.finishCandidateFailure(id, upload, owner, message)
		return
	}
	raw, _ := json.Marshal(report)
	diff, _ := json.Marshal(comparison)
	var blocks int
	e = tx.QueryRow(ctx, `SELECT count(*) FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid AND severity='BLOCK'`, id).Scan(&blocks)
	state := "READY"
	if blocks > 0 {
		state = "BLOCKED"
	}
	if e == nil {
		var stop bool
		e = tx.QueryRow(ctx, `SELECT cancel_requested FROM sparta_calon WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2 FOR UPDATE`, id, owner).Scan(&stop)
		if stop {
			e = context.Canceled
		}
	}
	if e == nil {
		var actor string
		e = tx.QueryRow(ctx, `SELECT COALESCE(creator_id::text,'') FROM sparta_calon WHERE id=$1::uuid`, id).Scan(&actor)
		if e == nil {
			e = workerGrant(ctx, tx, actor)
		}
	}
	if e == nil {
		_, e = tx.Exec(ctx, `UPDATE sparta_calon SET state=$2,phase='compared',processed_rows=$3,extraction=$4::jsonb,comparison=$5::jsonb,lease_owner=NULL,lease_until=NULL,finished_at=now(),updated_at=now(),error_code=NULL,error_message=NULL WHERE id=$1::uuid`, id, state, total, raw, diff)
	}
	if e == nil {
		e = addEvent(ctx, tx, upload, "", "admin_data.preview_finished", state, "compared", "Pratinjau selesai; penerapan memerlukan keputusan terpisah", map[string]any{"candidateId": id, "blockingRules": blocks, "rows": total})
	}
	if e == nil {
		e = audit(ctx, tx, "", "admin_data.preview_finished", upload, map[string]any{"candidateId": id, "state": state, "rows": total})
	}
	if e != nil {
		_ = tx.Rollback(context.Background())
		h.finishCandidateFailure(id, upload, owner, "Pratinjau belum dapat diselesaikan; sumber aktif tetap dipakai.")
		return
	}
	_ = tx.Commit(ctx)
}
func (h *Handler) finishCandidateFailure(id, upload, owner, message string, codes ...string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, e := h.db.Begin(ctx)
	if e != nil {
		return
	}
	defer tx.Rollback(ctx)
	var stop bool
	e = tx.QueryRow(ctx, `SELECT cancel_requested FROM sparta_calon WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2 FOR UPDATE`, id, owner).Scan(&stop)
	if e != nil {
		return
	}
	state, code := "FAILED", "EXTRACTION_FAILED"
	if len(codes) > 0 {
		code = codes[0]
	}
	if stop {
		state, code, message = "CANCELLED", "PREVIEW_CANCELLED", "Pratinjau dibatalkan; sumber aktif tetap dipakai."
	}
	_, e = tx.Exec(ctx, `UPDATE sparta_calon SET state=$2,phase='failed',error_code=$3,error_message=$4,lease_owner=NULL,lease_until=NULL,finished_at=now(),updated_at=now() WHERE id=$1::uuid`, id, state, code, message)
	if e == nil {
		e = addEvent(ctx, tx, upload, "", "admin_data.preview_finished", state, "failed", message, map[string]string{"candidateId": id, "code": code})
	}
	if e == nil {
		e = audit(ctx, tx, "", "admin_data.preview_finished", upload, map[string]string{"candidateId": id, "state": state, "code": code})
	}
	if e == nil {
		_ = tx.Commit(ctx)
	}
}
func (h *Handler) candidateCancel(w http.ResponseWriter, r *http.Request, a Actor) {
	id := r.PathValue("candidate")
	if !validID(id) {
		fail(w, 404, "PREVIEW_NOT_FOUND", "Pratinjau tidak ditemukan")
		return
	}
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "PREVIEW_UNAVAILABLE", "Pratinjau belum tersedia")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil {
		fail(w, 403, "ACCESS_REVOKED", "Akses sudah tidak berlaku")
		return
	}
	var upload string
	e = tx.QueryRow(r.Context(), `UPDATE sparta_calon SET cancel_requested=true,state=CASE WHEN state='QUEUED' THEN 'CANCELLED' ELSE state END,updated_at=now() WHERE id=$1::uuid AND state IN('QUEUED','RUNNING') RETURNING upload_id::text`, id).Scan(&upload)
	if e != nil {
		fail(w, 409, "CANCEL_NOT_ALLOWED", "Pratinjau sudah berakhir atau tidak ditemukan")
		return
	}
	e = audit(r.Context(), tx, a.ID, "admin_data.preview_cancel", upload, map[string]string{"candidateId": id})
	if e == nil {
		e = addEvent(r.Context(), tx, upload, a.ID, "admin_data.preview_cancel", "", "cancel_requested", "Pembatalan pratinjau diminta", map[string]string{"candidateId": id})
	}
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "AUDIT_UNAVAILABLE", "Tindakan belum dapat disimpan")
		return
	}
	respond(w, 200, map[string]bool{"accepted": true})
}
