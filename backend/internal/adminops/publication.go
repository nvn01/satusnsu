package adminops

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed sparta_projection.sql
var projectionSQL string
var projectionTables = []string{"katalog_layanan", "permohonan_layanan", "aktivitas_layanan", "pihak_layanan", "rincian_layanan"}

const publicationLock int64 = 42190626

type pipelineError struct{ code, message string }

func (e pipelineError) Error() string         { return e.message }
func pipelineFail(code, message string) error { return pipelineError{code, message} }

type SourceAction struct {
	ID                       string     `json:"id"`
	RequestID                string     `json:"requestId"`
	Action                   string     `json:"action"`
	CandidateID              *string    `json:"candidateId"`
	TargetPublicationID      *string    `json:"targetPublicationId"`
	ExpectedRevision         int64      `json:"expectedRevision"`
	ActorID                  *string    `json:"actorId"`
	Reason                   string     `json:"reason"`
	DeclaredSourceDate       *time.Time `json:"declaredSourceDate"`
	AcknowledgeUnknownCutoff bool       `json:"acknowledgeUnknownCutoff"`
	State                    string     `json:"state"`
	Phase                    string     `json:"phase"`
	Attempt                  int        `json:"attempt"`
	ResultPublicationID      *string    `json:"resultPublicationId"`
	ErrorCode                *string    `json:"errorCode"`
	ErrorMessage             *string    `json:"errorMessage"`
	CreatedAt                time.Time  `json:"createdAt"`
	UpdatedAt                time.Time  `json:"updatedAt"`
}

const actionColumns = `id::text,request_id::text,action,candidate_id::text,target_publication_id::text,expected_revision,actor_id::text,reason,declared_source_date,acknowledge_unknown_cutoff,state,phase,attempt,result_publication_id::text,error_code,error_message,created_at,updated_at`

func scanAction(row interface{ Scan(...any) error }) (SourceAction, error) {
	var a SourceAction
	e := row.Scan(&a.ID, &a.RequestID, &a.Action, &a.CandidateID, &a.TargetPublicationID, &a.ExpectedRevision, &a.ActorID, &a.Reason, &a.DeclaredSourceDate, &a.AcknowledgeUnknownCutoff, &a.State, &a.Phase, &a.Attempt, &a.ResultPublicationID, &a.ErrorCode, &a.ErrorMessage, &a.CreatedAt, &a.UpdatedAt)
	return a, e
}
func extraGrant(ctx context.Context, tx pgx.Tx, actor, role string) error {
	var id string
	return tx.QueryRow(ctx, `SELECT g.id::text FROM hak_akses g JOIN peran p ON p.id=g.peran_id JOIN aplikasi a ON a.id=g.aplikasi_id WHERE g.pengguna_id=$1::uuid AND a.kode='main-portal' AND a.aktif AND p.kode=$2 AND g.aktif AND g.berlaku_mulai<=now() AND(g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) LIMIT 1 FOR SHARE OF g,p,a`, actor, role).Scan(&id)
}
func (h *Handler) permissions(ctx context.Context, actor string) map[string]bool {
	result := map[string]bool{"publish": false, "rollback": false, "maintenance": false}
	rows, e := h.db.Query(ctx, `SELECT p.kode FROM hak_akses g JOIN peran p ON p.id=g.peran_id JOIN aplikasi a ON a.id=g.aplikasi_id WHERE g.pengguna_id=$1::uuid AND a.kode='main-portal' AND a.aktif AND g.aktif AND g.berlaku_mulai<=now() AND(g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode IN('admin_sparta_publish','admin_sparta_rollback','admin_data_maintenance')`, actor)
	if e != nil {
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if rows.Scan(&code) != nil {
			continue
		}
		switch code {
		case "admin_sparta_publish":
			result["publish"] = true
		case "admin_sparta_rollback":
			result["rollback"] = true
		case "admin_data_maintenance":
			result["maintenance"] = true
		}
	}
	return result
}
func (h *Handler) submitSourceAction(w http.ResponseWriter, r *http.Request, a Actor) {
	var in struct {
		RequestID                string `json:"requestId"`
		CandidateID              string `json:"candidateId"`
		TargetPublicationID      string `json:"targetPublicationId"`
		ExpectedRevision         int64  `json:"expectedRevision"`
		Reason                   string `json:"reason"`
		DeclaredSourceDate       string `json:"declaredSourceDate"`
		AcknowledgeUnknownCutoff bool   `json:"acknowledgeUnknownCutoff"`
	}
	if !decodeAction(w, r, &in) {
		return
	}
	in.Reason = trimReason(in.Reason)
	action, role := "PUBLISH", "admin_sparta_publish"
	if r.PathValue("action") == "rollback" {
		action, role = "ROLLBACK", "admin_sparta_rollback"
	} else if r.PathValue("action") != "publish" {
		fail(w, 404, "INVALID_ACTION", "Tindakan tidak tersedia")
		return
	}
	if !validID(in.RequestID) || len(in.Reason) < 8 || len(in.Reason) > 1000 || in.ExpectedRevision < 0 || (action == "PUBLISH" && (!validID(in.CandidateID) || in.TargetPublicationID != "")) || (action == "ROLLBACK" && (!validID(in.TargetPublicationID) || in.CandidateID != "")) {
		fail(w, 400, "INVALID_ACTION", "Isian tindakan, alasan, atau referensi belum valid")
		return
	}
	var sourceDate *time.Time
	if in.DeclaredSourceDate != "" {
		parsed, e := time.Parse("2006-01-02", in.DeclaredSourceDate)
		if e != nil || parsed.After(time.Now().UTC().Add(24*time.Hour)) {
			fail(w, 400, "INVALID_SOURCE_DATE", "Tanggal sumber yang dinyatakan tidak valid")
			return
		}
		sourceDate = &parsed
	}
	if action == "PUBLISH" && !in.AcknowledgeUnknownCutoff {
		fail(w, 400, "SOURCE_REVIEW_REQUIRED", "Tinjau cakupan dan catatan cutoff sebelum menerapkan")
		return
	}
	tx, e := h.db.Begin(r.Context())
	if e != nil {
		fail(w, 503, "ACTION_UNAVAILABLE", "Tindakan belum tersedia")
		return
	}
	defer tx.Rollback(r.Context())
	if authorizeMutation(r.Context(), tx, a) != nil || extraGrant(r.Context(), tx, a.ID, role) != nil {
		fail(w, 403, "ACTION_GRANT_REQUIRED", "Hak khusus tindakan ini diperlukan; akses Admin Data saja belum cukup")
		return
	}
	previous, e := scanAction(tx.QueryRow(r.Context(), `SELECT `+actionColumns+` FROM sparta_tindakan WHERE request_id=$1::uuid`, in.RequestID))
	if e == nil {
		if previous.Action != action || previous.Reason != in.Reason || previous.ExpectedRevision != in.ExpectedRevision || stringOrEmpty(previous.CandidateID) != in.CandidateID || stringOrEmpty(previous.TargetPublicationID) != in.TargetPublicationID || previous.ActorID == nil || *previous.ActorID != a.ID || !sameDate(previous.DeclaredSourceDate, sourceDate) || previous.AcknowledgeUnknownCutoff != in.AcknowledgeUnknownCutoff {
			fail(w, 409, "IDEMPOTENCY_CONFLICT", "Referensi tindakan telah dipakai dengan isian berbeda")
			return
		}
		respond(w, 200, map[string]any{"action": previous})
		return
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		fail(w, 503, "ACTION_UNAVAILABLE", "Tindakan belum dapat dibaca")
		return
	}
	var revision int64
	e = tx.QueryRow(r.Context(), `SELECT COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0)`).Scan(&revision)
	if e != nil || revision != in.ExpectedRevision {
		fail(w, 409, "PREVIEW_STALE", "Sumber aktif sudah berubah. Bandingkan ulang sebelum menerapkan.")
		return
	}
	if action == "PUBLISH" {
		var ready bool
		e = tx.QueryRow(r.Context(), `SELECT state='READY' AND artifacts_expired_at IS NULL AND adapter_version IN($2,$4,$5) AND baseline_revision=$3 AND baseline_batch_id IS NOT DISTINCT FROM admin_sparta_active_batch() AND mapping_revision=admin_sparta_mapping_revision() FROM sparta_calon WHERE id=$1::uuid`, in.CandidateID, extractionVersion, revision, combinedSourceVersion, v2UpdateVersion).Scan(&ready)
		if e != nil || !ready {
			fail(w, 409, "PREVIEW_NOT_READY", "Pratinjau belum siap, ditahan, atau sudah usang")
			return
		}
	}
	id := newID()
	_, e = tx.Exec(r.Context(), `INSERT INTO sparta_tindakan(id,request_id,action,candidate_id,target_publication_id,expected_revision,actor_id,reason,declared_source_date,acknowledge_unknown_cutoff,state,phase) VALUES($1::uuid,$2::uuid,$3,NULLIF($4,'')::uuid,NULLIF($5,'')::uuid,$6,$7::uuid,$8,$9,$10,'QUEUED','waiting')`, id, in.RequestID, action, in.CandidateID, in.TargetPublicationID, in.ExpectedRevision, a.ID, in.Reason, sourceDate, in.AcknowledgeUnknownCutoff)
	if e == nil {
		e = audit(r.Context(), tx, a.ID, "admin_data.source_action", id, map[string]any{"action": action, "candidateId": in.CandidateID, "targetPublicationId": in.TargetPublicationID, "reason": in.Reason, "expectedRevision": revision})
	}
	if e != nil || tx.Commit(r.Context()) != nil {
		fail(w, 503, "ACTION_SAVE_UNCERTAIN", "Status tindakan belum dapat dipastikan. Periksa riwayat dengan referensi tindakan yang sama.")
		return
	}
	h.signal()
	saved, e := scanAction(h.db.QueryRow(r.Context(), `SELECT `+actionColumns+` FROM sparta_tindakan WHERE id=$1::uuid`, id))
	if e != nil {
		fail(w, 503, "ACTION_READ_FAILED", "Tindakan sudah diterima; muat ulang riwayat")
		return
	}
	respond(w, 202, map[string]any{"action": saved})
}
func stringOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
func sameDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Format("2006-01-02") == b.Format("2006-01-02")
}
func (h *Handler) sourceActions(w http.ResponseWriter, r *http.Request, a Actor) {
	p, n := pagination(r)
	items := []SourceAction{}
	candidate := r.URL.Query().Get("candidate")
	if candidate != "" && !validID(candidate) {
		fail(w, 400, "INVALID_CANDIDATE", "Referensi pratinjau tidak valid")
		return
	}
	rows, e := h.db.Query(r.Context(), `SELECT `+actionColumns+` FROM sparta_tindakan WHERE ($1='' OR candidate_id::text=$1) ORDER BY created_at DESC,id DESC LIMIT $2 OFFSET $3`, candidate, n, (p-1)*n)
	if e != nil {
		fail(w, 503, "ACTIONS_UNAVAILABLE", "Riwayat tindakan belum tersedia")
		return
	}
	defer rows.Close()
	for rows.Next() {
		v, e := scanAction(rows)
		if e != nil {
			fail(w, 503, "ACTIONS_UNAVAILABLE", "Riwayat tindakan belum tersedia")
			return
		}
		items = append(items, v)
	}
	if rows.Err() != nil {
		fail(w, 503, "ACTIONS_UNAVAILABLE", "Riwayat tindakan belum tersedia")
		return
	}
	var total int
	if h.db.QueryRow(r.Context(), `SELECT count(*) FROM sparta_tindakan WHERE ($1='' OR candidate_id::text=$1)`, candidate).Scan(&total) != nil {
		fail(w, 503, "ACTIONS_UNAVAILABLE", "Jumlah tindakan belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "page": p, "pageSize": n, "permissions": h.permissions(r.Context(), a.ID)})
}
func (h *Handler) claimSourceAction(ctx context.Context, owner string) (string, error) {
	tx, e := h.db.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer tx.Rollback(ctx)
	var lock, busy bool
	if e = tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(42190622)`).Scan(&lock); e != nil || !lock {
		return "", pgx.ErrNoRows
	}
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM operasi_data_pekerjaan WHERE state='RUNNING' AND lease_until>now()) OR EXISTS(SELECT 1 FROM sparta_calon WHERE state='RUNNING' AND lease_until>now()) OR EXISTS(SELECT 1 FROM sparta_tindakan WHERE state='RUNNING' AND lease_until>now())`).Scan(&busy)
	if e != nil {
		return "", e
	}
	if busy {
		return "", pgx.ErrNoRows
	}
	var id string
	e = tx.QueryRow(ctx, `WITH next AS(SELECT id FROM sparta_tindakan WHERE state='QUEUED' ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE sparta_tindakan a SET state='RUNNING',phase='checking',attempt=attempt+1,lease_owner=$1,lease_until=now()+interval '60 seconds',heartbeat_at=now(),updated_at=now() FROM next WHERE a.id=next.id RETURNING a.id::text`, owner).Scan(&id)
	if e != nil {
		return "", e
	}
	if e = tx.Commit(ctx); e != nil {
		return "", e
	}
	return id, nil
}
func (h *Handler) runSourceAction(parent context.Context, id, owner string) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Minute)
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				tag, e := h.db.Exec(ctx, `UPDATE sparta_tindakan SET heartbeat_at=now(),lease_until=now()+interval '60 seconds' WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2`, id, owner)
				if e != nil || tag.RowsAffected() != 1 {
					cancel()
					return
				}
				h.workerBeat.Store(time.Now().Unix())
			}
		}
	}()
	var sourceBytes int64
	e := h.db.QueryRow(ctx, `SELECT COALESCE(j.size_bytes,0)+COALESCE(v1.size_bytes,0) FROM sparta_tindakan a LEFT JOIN sparta_calon c ON c.id=a.candidate_id LEFT JOIN operasi_data_pekerjaan j ON j.id=c.upload_id LEFT JOIN operasi_data_pekerjaan v1 ON v1.id=c.v1_upload_id WHERE a.id=$1::uuid`, id).Scan(&sourceBytes)
	var release func()
	if e == nil {
		release, e = h.admitHeavy(ctx, sourceBytes)
	}
	if e == nil {
		defer release()
		e = h.requireBackupProof()
		if e == nil {
			e = h.applySourceAction(ctx, id, owner)
		}
	}
	if e == nil || parent.Err() != nil {
		return
	}
	message, code := "Pembaruan tidak diterapkan; sumber sebelumnya tetap aktif. Periksa diagnosis sebelum mencoba lagi.", "PUBLICATION_FAILED"
	var known pipelineError
	if errors.As(e, &known) {
		message, code = known.message, known.code
	}
	finish, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	tx, err := h.db.Begin(finish)
	if err != nil {
		return
	}
	defer tx.Rollback(finish)
	tag, err := tx.Exec(finish, `UPDATE sparta_tindakan SET state='FAILED',phase='failed',error_code=$3,error_message=$4,lease_owner=NULL,lease_until=NULL,updated_at=now(),finished_at=now() WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2`, id, owner, code, message)
	if err == nil && tag.RowsAffected() == 1 {
		err = audit(finish, tx, "", "admin_data.source_action_failed", id, map[string]string{"code": code})
		if err == nil {
			err = addEvent(finish, tx, "", "", "admin_data.source_action_failed", "FAILED", "failed", message, map[string]string{"actionId": id, "code": code})
		}
		if err == nil {
			_ = tx.Commit(finish)
		}
	}
}
func (h *Handler) applySourceAction(ctx context.Context, id, owner string) error {
	tx, e := h.db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	_, e = tx.Exec(ctx, `SET LOCAL lock_timeout='20s'; SET LOCAL statement_timeout='8min'`)
	if e != nil {
		return e
	}
	// Shared read leases cover the complete response/export. Activation waits for
	// existing readers, then blocks new ones until all checks and the pointer commit.
	if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, publicationLock); e != nil {
		return e
	}
	a, e := scanAction(tx.QueryRow(ctx, `SELECT `+actionColumns+` FROM sparta_tindakan WHERE id=$1::uuid AND state='RUNNING' AND lease_owner=$2`, id, owner))
	if e != nil {
		return e
	}
	role := "admin_sparta_publish"
	if a.Action == "ROLLBACK" {
		role = "admin_sparta_rollback"
	}
	if a.ActorID == nil || workerGrant(ctx, tx, *a.ActorID) != nil || extraGrant(ctx, tx, *a.ActorID, role) != nil {
		return pipelineFail("ACCESS_REVOKED", "Hak pelaksana sudah tidak berlaku; sumber aktif tidak diubah.")
	}
	var revision int64
	var current *string
	var baseline *string
	e = tx.QueryRow(ctx, `SELECT COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0),(SELECT publication_id::text FROM sparta_aktif WHERE singleton),admin_sparta_active_batch()::text`).Scan(&revision, &current, &baseline)
	if e != nil {
		return e
	}
	if revision != a.ExpectedRevision {
		return pipelineFail("PREVIEW_STALE", "Sumber aktif berubah sejak pratinjau; bandingkan ulang.")
	}
	if current == nil && baseline != nil {
		root := newID()
		manifest, _ := json.Marshal(map[string]any{"kind": "existing_accepted_baseline", "batchId": *baseline})
		_, e = tx.Exec(ctx, `INSERT INTO sparta_publikasi(id,batch_id,action,revision,request_id,reason,adapter_version,manifest) VALUES($1::uuid,$2::uuid,'BASELINE',0,$3::uuid,'Versi sumber yang telah diterima sebelum penerapan Admin Data','legacy-accepted',$4::jsonb)`, root, *baseline, newID(), manifest)
		if e != nil {
			return e
		}
		if e = snapshotProjection(ctx, tx, root); e != nil {
			return e
		}
		current = &root
	}
	var batch string
	var manifest json.RawMessage
	var target *string
	var v2Batch, evidenceOrigin *string
	var reconciliation reconciliationComparison
	adapter := extractionVersion
	if a.Action == "PUBLISH" {
		if a.CandidateID == nil {
			return pipelineFail("PREVIEW_REQUIRED", "Pratinjau diperlukan.")
		}
		c, e := scanCandidate(tx.QueryRow(ctx, `SELECT `+candidateColumns+` FROM sparta_calon WHERE id=$1::uuid FOR SHARE`, *a.CandidateID))
		if e != nil {
			return e
		}
		if c.State != "READY" || (c.Adapter != extractionVersion && c.Adapter != combinedSourceVersion && c.Adapter != v2UpdateVersion) || c.BaselineRevision != revision || stringOrEmpty(c.BaselineBatchID) != stringOrEmpty(baseline) {
			return pipelineFail("PREVIEW_STALE", "Pratinjau tidak lagi cocok dengan sumber aktif.")
		}
		var retained bool
		e = tx.QueryRow(ctx, `SELECT artifacts_expired_at IS NULL AND processed_rows=(SELECT count(*) FROM sparta_baris_calon WHERE candidate_id=c.id) FROM sparta_calon c WHERE c.id=$1::uuid`, c.ID).Scan(&retained)
		if e != nil {
			return e
		}
		if !retained {
			return pipelineFail("PREVIEW_EXPIRED", "Artefak pratinjau sudah tidak lengkap. Buat pratinjau ulang sebelum menerapkan.")
		}
		var mapping int
		e = tx.QueryRow(ctx, `SELECT admin_sparta_mapping_revision()`).Scan(&mapping)
		if e != nil {
			return e
		}
		if mapping != c.MappingRevision {
			return pipelineFail("MAPPING_CHANGED", "Mapping berubah; buat pratinjau ulang.")
		}
		var sourceDate *time.Time
		if current != nil {
			_ = tx.QueryRow(ctx, `SELECT declared_source_date FROM sparta_publikasi WHERE id=$1::uuid`, *current).Scan(&sourceDate)
		}
		if sourceDate != nil && (a.DeclaredSourceDate == nil || a.DeclaredSourceDate.Before(*sourceDate)) {
			return pipelineFail("OLDER_SOURCE", "Tanggal sumber lebih lama atau tidak dapat dibandingkan. Gunakan pemulihan versi, bukan pembaruan biasa.")
		}
		var qualityBlocks int
		e = tx.QueryRow(ctx, `SELECT count(*) FROM sparta_hasil_validasi WHERE candidate_id=$1::uuid AND severity='BLOCK'`, c.ID).Scan(&qualityBlocks)
		if e != nil {
			return e
		}
		if qualityBlocks > 0 {
			return pipelineFail("VALIDATION_BLOCKED", "Masih ada hasil validasi yang menghalangi penerapan.")
		}
		// Re-evaluate local dependencies inside the same transaction as activation.
		if c.Adapter != v2UpdateVersion {
			if e = checkCandidateDependencies(ctx, tx, c.ID); e != nil {
				return e
			}
		}
		if c.Adapter == combinedSourceVersion {
			conflicts, err := combinedCertificateConflicts(ctx, tx, c.ID)
			if err != nil {
				return err
			}
			if conflicts > 0 {
				return pipelineFail("WORKBOOK_ORDER_CONFLICT", "Perubahan pada order yang terhubung ke fakta sertifikat perlu ditinjau ulang.")
			}
		}
		batch, e = prepareSourceBatch(ctx, tx, c, a)
		if e != nil {
			return e
		}
		adapter = c.Adapter
		if adapter == combinedSourceVersion || adapter == v2UpdateVersion {
			var prepared string
			if adapter == v2UpdateVersion {
				prepared, reconciliation, e = prepareV2Update(ctx, tx, c, a)
			} else {
				prepared, reconciliation, e = prepareCombinedV2Batch(ctx, tx, c, a)
			}
			if e != nil {
				return e
			}
			v2Batch = &prepared
			var alreadyActive bool
			e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id WHERE a.singleton AND p.batch_id=$1::uuid AND p.v2_batch_id=$2::uuid)`, batch, prepared).Scan(&alreadyActive)
			if e != nil {
				return e
			}
			if alreadyActive {
				return pipelineFail("ALREADY_ACTIVE", "Pasangan backup ini sudah menjadi versi aktif.")
			}
		}
		if adapter != v2UpdateVersion {
			// A newly loaded snapshot can be much larger than the preceding batch.
			// Give joins current cardinalities before planning the bulk projections.
			if _, e = tx.Exec(ctx, `ANALYZE baris_impor`); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `CREATE TEMP TABLE batch(id uuid) ON COMMIT DROP; CREATE TEMP TABLE candidate_settings(mapping_revision integer) ON COMMIT DROP; CREATE TEMP TABLE source_rows(tabel text,id_sumber integer,data jsonb,PRIMARY KEY(tabel,id_sumber)) ON COMMIT DROP;`); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO batch VALUES($1::uuid);`, batch); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO candidate_settings VALUES($1)`, c.MappingRevision); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO source_rows SELECT source_table,source_key,payload FROM sparta_baris_calon WHERE candidate_id=$1::uuid AND source_table<>$2 AND source_table NOT LIKE $3`, c.ID, reconciliationTable, v2StagePrefix+"%"); e != nil {
				return e
			}
			// Presence checks compare native IDs with text canonical keys. Match that
			// expression so a full snapshot does not rescan each source family per row.
			if _, e = tx.Exec(ctx, `CREATE INDEX source_rows_text_key ON source_rows(tabel,(id_sumber::text)); ANALYZE source_rows; ANALYZE batch; ANALYZE candidate_settings;`); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, projectionSQL); e != nil {
				return e
			}
			if e = verifyProjection(ctx, tx, batch); e != nil {
				return e
			}
		}
		details := map[string]any{"adapter": c.Adapter, "candidateId": c.ID, "extraction": c.Extraction, "comparison": c.Comparison, "mappingRevision": c.MappingRevision, "cutoffOrigin": "operator_declaration_separate_from_verified_business_cutoff", "certificatePolicy": "workbook_population_preserved"}
		if v2Batch != nil {
			details["v2BatchId"] = *v2Batch
			details["v2Source"] = reconciliation.Summary.V2
			details["v2Extraction"] = reconciliation.V2Extraction
			details["canonicalPolicy"] = "unified_massa_orders"
			details["comparison"] = map[string]any{
				"v1Orders": reconciliation.Summary.V1Orders, "v2Orders": reconciliation.Summary.V2Orders,
				"certificatePairs": reconciliation.Summary.CertificatePairs, "monitoringRows": reconciliation.Summary.MonitoringRows,
				"resolutionCounts": reconciliation.Summary.Counts, "unmappedV2Lab": reconciliation.Summary.UnmappedV2Lab,
			}
		}
		manifest, _ = json.Marshal(details)
	} else {
		if a.TargetPublicationID == nil {
			return pipelineFail("RECOVERY_REQUIRED", "Versi pemulihan diperlukan.")
		}
		target = a.TargetPublicationID
		e = tx.QueryRow(ctx, `SELECT batch_id::text,manifest,declared_source_date,adapter_version,v2_batch_id::text,
 CASE WHEN v2_batch_id IS NOT NULL THEN COALESCE(evidence_origin_id,id)::text END
 FROM sparta_publikasi WHERE id=$1::uuid AND revision<=$2`, *target, revision).Scan(&batch, &manifest, &a.DeclaredSourceDate, &adapter, &v2Batch, &evidenceOrigin)
		if e != nil {
			return pipelineFail("RECOVERY_NOT_FOUND", "Versi pemulihan tidak tersedia dalam riwayat sumber.")
		}
		if current != nil && *current == *target {
			return pipelineFail("ALREADY_ACTIVE", "Versi tersebut sudah aktif.")
		}
		if e = checkRollbackDependencies(ctx, tx, *target); e != nil {
			return e
		}
		if e = restoreProjection(ctx, tx, *target); e != nil {
			return e
		}
	}
	publication := newID()
	_, e = tx.Exec(ctx, `INSERT INTO sparta_publikasi(id,candidate_id,batch_id,previous_id,action,revision,actor_id,request_id,reason,declared_source_date,adapter_version,manifest,v2_batch_id,evidence_origin_id) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7::uuid,$8::uuid,$9,$10,$11,$12::jsonb,$13::uuid,$14::uuid)`, publication, a.CandidateID, batch, current, a.Action, revision+1, a.ActorID, a.RequestID, a.Reason, a.DeclaredSourceDate, adapter, manifest, v2Batch, evidenceOrigin)
	if e != nil {
		return e
	}
	if v2Batch != nil && a.Action == "PUBLISH" {
		if e = recordCombinedEvidence(ctx, tx, publication, *a.CandidateID, batch, *v2Batch, reconciliation.Summary); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `SELECT sparta_project_massa($1::uuid)`, publication); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `SELECT sparta_project_customers($1::uuid)`, publication); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `SELECT sparta_project_parameters($1::uuid)`, publication); e != nil {
			return e
		}
	}
	if e = snapshotProjection(ctx, tx, publication); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, `INSERT INTO sparta_aktif(singleton,publication_id,revision) VALUES(true,$1::uuid,$2) ON CONFLICT(singleton) DO UPDATE SET publication_id=EXCLUDED.publication_id,revision=EXCLUDED.revision`, publication, revision+1); e != nil {
		return e
	}
	if h.cfg.VerifyPublication != nil {
		if e = h.cfg.VerifyPublication(ctx, tx); e != nil {
			return pipelineFail("POSTCHECK_FAILED", "Pemeriksaan pembaca/relasi lokal belum cocok. Transaksi dibatalkan; sumber sebelumnya tetap aktif.")
		}
	}
	tag, e := tx.Exec(ctx, `UPDATE sparta_tindakan SET state='APPLIED',phase='verified',result_publication_id=$3::uuid,lease_owner=NULL,lease_until=NULL,updated_at=now(),finished_at=now() WHERE id=$1::uuid AND lease_owner=$2 AND state='RUNNING'`, id, owner, publication)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return pipelineFail("LEASE_LOST", "Tindakan kehilangan lease; transaksi belum diterapkan.")
	}
	e = audit(ctx, tx, *a.ActorID, "admin_data.source_applied", id, map[string]any{"action": a.Action, "publicationId": publication, "previousId": current, "targetId": target, "revision": revision + 1, "reason": a.Reason})
	if e == nil {
		e = addEvent(ctx, tx, "", *a.ActorID, "admin_data.source_applied", "APPLIED", "verified", "Versi sumber diterapkan dan pemeriksaan hasil lulus", map[string]any{"actionId": id, "publicationId": publication, "revision": revision + 1})
	}
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}

func prepareSourceBatch(ctx context.Context, tx pgx.Tx, c Candidate, a SourceAction) (string, error) {
	if c.Adapter == v2UpdateVersion {
		if c.BaselineBatchID == nil {
			return "", pipelineFail("HISTORICAL_BASELINE_REQUIRED", "Baseline historis belum tersedia")
		}
		return *c.BaselineBatchID, nil
	}
	var extracted extractionReport
	if e := json.Unmarshal(c.Extraction, &extracted); e != nil {
		return "", e
	}
	upload := c.UploadID
	contracts, e := sourceCatalog()
	if c.Adapter == combinedSourceVersion {
		upload = stringOrEmpty(c.V1UploadID)
		contracts, e = expandedV1Catalog(len(extracted.Tables))
	}
	if e != nil {
		return "", e
	}
	return prepareRawSourceBatch(ctx, tx, c.ID, upload, a.ActorID, extracted, contracts, false)
}

// V2 rows use storage ordinals in the candidate and text primary keys in the
// imported batch. V1 native source keys retain their existing representation.
const stagedImportRows = `WITH staged AS (
 SELECT CASE WHEN $3 THEN substring(source_table FROM 4) ELSE source_table END AS source_table, source_key,
  CASE WHEN $3 THEN payload->>'sourceKey' END AS text_key,
  CASE WHEN $3 THEN payload->'data' ELSE payload END AS payload
 FROM sparta_baris_calon WHERE candidate_id=$1::uuid AND
  CASE WHEN $3 THEN source_table LIKE 'v2/%' ELSE source_table NOT LIKE 'v2/%' AND source_table<>'rekonsiliasi_order' END
) `

func prepareRawSourceBatch(ctx context.Context, tx pgx.Tx, candidate, upload string, actor *string, extracted extractionReport, contracts []sourceContract, v2 bool) (string, error) {
	var checksum, filename string
	e := tx.QueryRow(ctx, `SELECT source_sha256,filename FROM operasi_data_pekerjaan WHERE id=$1::uuid`, upload).Scan(&checksum, &filename)
	if e != nil {
		return "", e
	}
	var batch string
	profile := rawSourceProfile(contracts, v2)
	e = tx.QueryRow(ctx, `SELECT id::text FROM batch_impor WHERE sistem_sumber='SPARTA' AND lower(checksum_berkas)=$1 AND profil_ekstraksi=$2 ORDER BY diterapkan_pada DESC NULLS LAST,id LIMIT 1`, checksum, profile).Scan(&batch)
	if errors.Is(e, pgx.ErrNoRows) {
		e = tx.QueryRow(ctx, `INSERT INTO batch_impor(sistem_sumber,nama_berkas_asli,checksum_berkas,profil_ekstraksi,status,total_baris,baris_diterima,baris_ditolak,diunggah_oleh_pengguna_id,diterapkan_pada) VALUES('SPARTA',$1,$2,$5,'APPLIED',$3,$3,0,$4::uuid,now()) RETURNING id::text`, filename, checksum, extracted.IncludedRows, actor, profile).Scan(&batch)
	}
	if e != nil {
		return "", e
	}
	var mismatch bool
	e = tx.QueryRow(ctx, stagedImportRows+`SELECT EXISTS(SELECT 1 FROM baris_impor old LEFT JOIN staged fresh ON fresh.source_table=old.lembar_sumber AND fresh.source_key=old.nomor_baris_sumber WHERE old.batch_impor_id=$2::uuid AND (old.data_mentah,old.id_sumber_teks) IS DISTINCT FROM (fresh.payload,fresh.text_key))`, candidate, batch, v2).Scan(&mismatch)
	if e != nil {
		return "", e
	}
	if mismatch {
		return "", pipelineFail("CHECKSUM_LINEAGE_CONFLICT", "Checksum sudah terdaftar tetapi nilai sumber berbeda; penerapan ditahan.")
	}
	_, e = tx.Exec(ctx, stagedImportRows+`INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,id_sumber_teks,data_mentah,status_validasi) SELECT $2::uuid,source_table,source_key,text_key,payload,'SOURCE_PRESERVED' FROM staged ON CONFLICT(batch_impor_id,lembar_sumber,nomor_baris_sumber) DO NOTHING`, candidate, batch, v2)
	if e != nil {
		return "", e
	}
	var rows int
	if e = tx.QueryRow(ctx, `SELECT count(*) FROM baris_impor WHERE batch_impor_id=$1::uuid`, batch).Scan(&rows); e != nil {
		return "", e
	}
	if rows != extracted.IncludedRows {
		return "", pipelineFail("SOURCE_COUNT_MISMATCH", "Jumlah baris pada batch tidak cocok dengan hasil ekstraksi.")
	}
	counts := map[string]extractionTable{}
	for _, v := range extracted.Tables {
		counts[v.Name] = v
	}
	for _, table := range contracts {
		count := counts[table.Table]
		structure, _ := json.Marshal(table.Columns)
		included, _ := json.Marshal(table.ImportedColumns)
		excluded, _ := json.Marshal(table.ExcludedColumns)
		_, e = tx.Exec(ctx, `INSERT INTO cakupan_impor(batch_impor_id,tabel_sumber,jumlah_sumber,jumlah_diimpor,kelompok,keputusan,struktur_sumber,kolom_diimpor,kolom_dikecualikan) VALUES($1::uuid,$2,$3,$4,$5,$6,$7::jsonb,$8::jsonb,$9::jsonb) ON CONFLICT(batch_impor_id,tabel_sumber) DO NOTHING`, batch, table.Table, count.Rows, count.Included, table.Category, table.Decision, structure, included, excluded)
		if e != nil {
			return "", e
		}
	}
	return batch, nil
}
func snapshotProjection(ctx context.Context, tx pgx.Tx, publication string) error {
	for _, table := range projectionTables {
		quoted := pgx.Identifier{table}.Sanitize()
		key := `t.id_sumber`
		if table == "aktivitas_layanan" || table == "pihak_layanan" || table == "rincian_layanan" {
			key = `COALESCE(t.tabel_sumber,'')||':'||t.id_sumber`
		}
		_, e := tx.Exec(ctx, `INSERT INTO sparta_versi_proyeksi(publication_id,entity,canonical_id,source_key,payload) SELECT $1::uuid,$2,t.id,`+key+`,to_jsonb(t) FROM `+quoted+` t WHERE t.sumber='SPARTA'`, publication, table)
		if e != nil {
			return e
		}
	}
	return nil
}
func restoreProjection(ctx context.Context, tx pgx.Tx, target string) error {
	for _, table := range projectionTables {
		quoted := pgx.Identifier{table}.Sanitize()
		rows, e := tx.Query(ctx, `SELECT attname FROM pg_attribute WHERE attrelid=$1::regclass AND attnum>0 AND NOT attisdropped AND attname<>'id' ORDER BY attnum`, table)
		if e != nil {
			return e
		}
		columns := []string{}
		for rows.Next() {
			var name string
			if e = rows.Scan(&name); e != nil {
				rows.Close()
				return e
			}
			q := pgx.Identifier{name}.Sanitize()
			columns = append(columns, q+"=EXCLUDED."+q)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE `+quoted+` SET ada_di_snapshot=false WHERE sumber='SPARTA'`); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO `+quoted+` SELECT (jsonb_populate_record(NULL::`+quoted+`,v.payload)).* FROM sparta_versi_proyeksi v WHERE v.publication_id=$1::uuid AND v.entity=$2 ON CONFLICT(id) DO UPDATE SET `+strings.Join(columns, ","), target, table)
		if e != nil {
			return e
		}
	}
	return nil
}
func checkCandidateDependencies(ctx context.Context, tx pgx.Tx, id string) error {
	ownership, e := candidateOwnershipConflicts(ctx, tx, id)
	if e != nil {
		return e
	}
	if ownership > 0 {
		return pipelineFail("LOCAL_OWNERSHIP_CONFLICT", "Lab/order yang digunakan catatan lokal berubah. Penerapan ditahan sampai rekonsiliasi selesai.")
	}
	// Lock local case identity while checking; normal API mutations also hold a
	// shared publication lease, preventing concurrent regrouping during activation.
	var count int
	e = tx.QueryRow(ctx, `SELECT count(*) FROM sumber_tindak_lanjut_masukan s JOIN baris_impor old ON old.id=s.baris_impor_awal_id LEFT JOIN sparta_baris_calon fresh ON fresh.candidate_id=$1::uuid AND fresh.source_table='tb_umpanbalik' AND fresh.payload->>'id_umpanbalik'=s.id_umpanbalik WHERE fresh.source_key IS NULL OR fresh.payload IS DISTINCT FROM old.data_mentah`, id).Scan(&count)
	if e != nil {
		return e
	}
	if count > 0 {
		return pipelineFail("LOCAL_DEPENDENCY_CONFLICT", "Sumber kasus yang sudah ditangani berubah; lakukan rekonsiliasi sebelum menerapkan.")
	}
	return nil
}
func checkRollbackDependencies(ctx context.Context, tx pgx.Tx, target string) error {
	feedback, e := rollbackFeedbackConflicts(ctx, tx, target)
	if e != nil {
		return e
	}
	if feedback > 0 {
		return pipelineFail("ROLLBACK_FEEDBACK_CONFLICT", "Versi lama tidak cocok dengan sumber/pemilik tindak lanjut yang telah dicatat. Pemulihan ditahan.")
	}
	var count int
	e = tx.QueryRow(ctx, `SELECT count(*) FROM permohonan_layanan p WHERE p.sumber='SPARTA' AND (EXISTS(SELECT 1 FROM order_pekerjaan_sistu o WHERE o.permohonan_id=p.id) OR EXISTS(SELECT 1 FROM fakta_sertifikat f WHERE f.permohonan_id=p.id)) AND NOT EXISTS(SELECT 1 FROM sparta_versi_proyeksi v WHERE v.publication_id=$1::uuid AND v.entity='permohonan_layanan' AND v.canonical_id=p.id AND COALESCE((v.payload->>'ada_di_snapshot')::boolean,true) AND v.payload->>'laboratorium_id' IS NOT DISTINCT FROM p.laboratorium_id::text AND NOT COALESCE((v.payload->>'dihapus_di_sumber')::boolean,false))`, target).Scan(&count)
	if e != nil {
		return e
	}
	if count > 0 {
		return pipelineFail("ROLLBACK_DEPENDENCY_CONFLICT", "Versi lama tidak mencakup permohonan yang sudah dipakai catatan lokal/sertifikat. Pemulihan ditahan; catatan lokal tetap utuh.")
	}
	return nil
}
func verifyProjection(ctx context.Context, tx pgx.Tx, batch string) error {
	contract := map[string][]string{
		"katalog_layanan":    {"tb_alat_order", "tb_bahan_acuan", "tb_parameterup", "tb_pelatihan"},
		"permohonan_layanan": {"tb_pendaftarankalibrasi", "tb_bahan_acuan_datapesanan", "tb_pendaftaranup", "tb_pendaftaranpelatihan"},
		"aktivitas_layanan":  {"tb_pelaksanaankalibrasi_staf", "tb_pelaksanaankalibrasi_penyelia", "tb_pendaftarankalibrasi_billing", "tb_pendaftarankalibrasi_target", "tb_pendaftarankalibrasi_terima_alat", "tb_sertifikat_revisi", "tb_bahan_acuan_billing"},
		"pihak_layanan":      {"tb_customer", "tb_pesertaup"},
		"rincian_layanan":    {"tb_bahan_acuan_datapesanan_detail", "tb_namapendaftarpelatihan", "tb_pendaftaranup_detil", "tb_parameterup_uji", "tb_pelatihan_detil"},
	}
	for table, sources := range contract {
		var matches bool
		e := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM `+pgx.Identifier{table}.Sanitize()+` WHERE sumber='SPARTA' AND ada_di_snapshot AND batch_impor_id=$1::uuid)=(SELECT count(*) FROM source_rows WHERE tabel=ANY($2::text[]))`, batch, sources).Scan(&matches)
		if e != nil {
			return e
		}
		if !matches {
			return pipelineFail("RECONCILIATION_FAILED", "Jumlah proyeksi tidak cocok dengan kontrak dataset. Seluruh penerapan dibatalkan.")
		}
	}
	var ok bool
	e := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM permohonan_layanan WHERE sumber='SPARTA' AND tabel_sumber='tb_pendaftarankalibrasi' AND batch_impor_id=$1::uuid)=(SELECT count(*) FROM source_rows WHERE tabel='tb_pendaftarankalibrasi') AND NOT EXISTS(SELECT 1 FROM aktivitas_layanan a LEFT JOIN permohonan_layanan p ON p.id=a.permohonan_id WHERE a.sumber='SPARTA' AND a.batch_impor_id=$1::uuid AND a.permohonan_id IS NOT NULL AND p.id IS NULL)`, batch).Scan(&ok)
	if e != nil {
		return e
	}
	if !ok {
		return pipelineFail("RECONCILIATION_FAILED", "Jumlah/relasi proyeksi tidak cocok dengan sumber. Penerapan dibatalkan.")
	}
	return nil
}
