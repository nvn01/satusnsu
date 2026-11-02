package sistu

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func driveAutoCheckAvailable() bool {
	return driveAuthMode() == "SERVICE_ACCOUNT" || driveAuthMode() == "OAUTH_REFRESH"
}

func driveAutoCheckMessage() string {
	if driveAutoCheckAvailable() {
		return "Pemeriksaan otomatis hanya memperbarui indeks folder. Ambil versi dan review data tetap dilakukan PIC."
	}
	return "Pemeriksaan otomatis belum tersedia: koneksi baca Drive institusi yang dapat diperbarui belum dikonfigurasi. Impor manual dan versi bukti tersimpan tetap tersedia."
}

func sourceCheckDelay(minutes, failures int) time.Duration {
	minutes = max(15, min(minutes, 1440))
	for attempt := 1; attempt < min(failures, 12); attempt++ {
		minutes = min(1440, minutes*2)
	}
	return time.Duration(minutes) * time.Minute
}

type sourceScheduleInput struct {
	Common
	Enabled bool `json:"enabled"`
	Minutes int  `json:"minutes"`
}

func (api *API) saveDocumentSourceSchedule(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var input sourceScheduleInput
	if err := decode(w, r, &input); err != nil {
		respondError(w, err)
		return
	}
	if err := input.Common.validate(); err != nil {
		respondError(w, err)
		return
	}
	if input.Minutes < 15 || input.Minutes > 1440 {
		respondError(w, fail(400, "Interval pemeriksaan harus 15–1440 menit"))
		return
	}
	a, _, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	source, err := api.sourceRecord(r, api.db, a)
	if err == nil && (source.LaboratoryID != input.LaboratoryID || source.Provider != "DRIVE") {
		err = fail(403, "Jadwal hanya untuk folder Drive laboratorium pemiliknya")
	}
	if err == nil && source.Revision != input.Revision {
		err = fail(409, "Sumber berubah; muat ulang sebelum mengatur jadwal")
	}
	if err == nil && input.Enabled {
		err = sourceReady(source, input.Common)
		if err == nil && !driveAutoCheckAvailable() {
			err = fail(409, driveAutoCheckMessage())
		}
		if err == nil {
			// Probe current root access before promising a recurring check. This
			// does not capture documents or publish any extracted facts.
			var folder driveFile
			folder, err = getDriveFile(r.Context(), source.RootID)
			if err == nil && (folder.Trashed || folder.MimeType != "application/vnd.google-apps.folder") {
				err = fail(409, "Sumber Drive bukan folder aktif yang dapat diperiksa")
			}
		}
	}
	if err != nil {
		respondError(w, err)
		return
	}
	tx, a, err := api.writeTransaction(r, input.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var revision int
	err = tx.QueryRow(r.Context(), `SELECT revisi FROM sumber_dokumen_sistu WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, source.ID, input.LaboratoryID).Scan(&revision)
	if err == nil && revision != input.Revision {
		err = fail(409, "Sumber berubah saat koneksi diperiksa; muat ulang")
	}
	if err == nil && input.Enabled && (!driveAutoCheckAvailable() || !driveRootAllowed(source.LaboratoryID, source.RootID)) {
		err = fail(409, "Konfigurasi sumber berubah; periksa kembali koneksi Drive")
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE sumber_dokumen_sistu SET pemeriksaan_otomatis=$2,interval_pemeriksaan_menit=$3,pemeriksaan_berikutnya=CASE WHEN $2 THEN now()+make_interval(mins=>$3) ELSE NULL END,pengatur_pemeriksaan_id=$4::uuid,sewa_pemeriksaan_sampai=NULL,kegagalan_beruntun=0,revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, source.ID, input.Enabled, input.Minutes, a.userID)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sumber_sistu(laboratorium_id,sumber_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,'AUTO_CHECK_CONFIGURED',$4::jsonb)`, source.LaboratoryID, source.ID, a.userID, jsonBytes(map[string]any{"enabled": input.Enabled, "minutes": input.Minutes, "requestId": input.RequestID, "inventoryOnly": true}))
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"enabled": input.Enabled, "minutes": input.Minutes, "inventoryOnly": true})
}

type scheduledSource struct {
	DocumentSource
	Actor     string
	StartedAt time.Time
}

// An opt-in schedule is owned by the PIC who enabled it, not by a synthetic
// administrator. Recheck current account, grant and lab membership on every
// job, then lock those exact access rows again before committing its inventory.
func sourceScheduleActor(ctx context.Context, tx pgx.Tx, actor, lab string) error {
	var allowed bool
	err := tx.QueryRow(ctx, `SELECT true FROM pengguna u JOIN aplikasi a ON a.kode='main-portal' AND a.aktif JOIN hak_akses g ON g.aplikasi_id=a.id AND g.pengguna_id=u.id JOIN peran p ON p.id=g.peran_id JOIN keanggotaan_laboratorium m ON m.pengguna_id=u.id JOIN laboratorium l ON l.id=m.laboratorium_id WHERE u.id=$1::uuid AND u.status_akun='ACTIVE' AND g.aktif AND g.berlaku_mulai<=now() AND(g.berlaku_sampai IS NULL OR g.berlaku_sampai>now()) AND p.kode IN('lab_staff','lab_executor','lab_supervisor','lab_head') AND l.id=$2::uuid AND l.aktif AND(m.mulai_pada IS NULL OR m.mulai_pada<=current_date)AND(m.berakhir_pada IS NULL OR m.berakhir_pada>=current_date) FOR SHARE OF u,a,g,m,l`, actor, lab).Scan(&allowed)
	if errors.Is(err, pgx.ErrNoRows) {
		return fail(403, "Pemeriksaan otomatis dihentikan karena akses pengatur ke laboratorium telah berubah")
	}
	return err
}

func (api *API) claimSourceCheck(ctx context.Context) (scheduledSource, error) {
	var job scheduledSource
	err := api.db.QueryRow(ctx, `WITH due AS(SELECT id FROM sumber_dokumen_sistu WHERE pemeriksaan_otomatis AND aktif AND jenis='DRIVE' AND pemeriksaan_berikutnya<=now() AND(sewa_pemeriksaan_sampai IS NULL OR sewa_pemeriksaan_sampai<now()) ORDER BY pemeriksaan_berikutnya,id FOR UPDATE SKIP LOCKED LIMIT 1) UPDATE sumber_dokumen_sistu s SET sewa_pemeriksaan_sampai=now()+interval '2 minutes',pemeriksaan_dimulai_pada=clock_timestamp() FROM due WHERE s.id=due.id RETURNING s.id::text,s.laboratorium_id::text,s.folder_induk,s.revisi,s.interval_pemeriksaan_menit,s.kegagalan_beruntun,s.pengatur_pemeriksaan_id::text,s.pemeriksaan_dimulai_pada`).Scan(&job.ID, &job.LaboratoryID, &job.RootID, &job.Revision, &job.AutoCheckMinutes, &job.ConsecutiveFailures, &job.Actor, &job.StartedAt)
	job.Provider, job.Active = "DRIVE", true
	return job, err
}

func (api *API) checkScheduledSourceAccess(ctx context.Context, job scheduledSource) error {
	if !driveAutoCheckAvailable() {
		return fail(409, driveAutoCheckMessage())
	}
	if !driveRootAllowed(job.LaboratoryID, job.RootID) {
		return fail(403, "Pemeriksaan otomatis dihentikan karena folder tidak lagi diizinkan untuk laboratorium ini")
	}
	tx, err := api.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	return sourceScheduleActor(ctx, tx, job.Actor, job.LaboratoryID)
}

func (api *API) finishSourceCheck(ctx context.Context, job scheduledSource, files []driveFile, checkErr error) error {
	tx, err := api.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var revision int
	err = tx.QueryRow(ctx, `SELECT revisi FROM sumber_dokumen_sistu WHERE id=$1::uuid AND pemeriksaan_otomatis AND aktif AND pemeriksaan_dimulai_pada=$2 AND sewa_pemeriksaan_sampai>now() FOR UPDATE`, job.ID, job.StartedAt).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && revision != job.Revision {
		// An intervening manual refresh/configuration wins. The partial scan
		// never replaces its catalogue; release only our own expired claim.
		_, err = tx.Exec(ctx, `UPDATE sumber_dokumen_sistu SET sewa_pemeriksaan_sampai=NULL WHERE id=$1::uuid AND pemeriksaan_dimulai_pada=$2`, job.ID, job.StartedAt)
		if err == nil {
			err = tx.Commit(ctx)
		}
		return err
	}
	if err != nil {
		return err
	}
	if accessErr := sourceScheduleActor(ctx, tx, job.Actor, job.LaboratoryID); accessErr != nil {
		checkErr = accessErr
	}
	if !driveRootAllowed(job.LaboratoryID, job.RootID) {
		checkErr = fail(403, "Folder tidak lagi diizinkan untuk laboratorium ini")
	}
	if !driveAutoCheckAvailable() {
		checkErr = fail(409, driveAutoCheckMessage())
	}
	status, message, kind, failures, enabled := "READY", "", "AUTO_INVENTORY_REFRESHED", 0, true
	var counts map[string]int
	if checkErr == nil {
		counts, err = saveSourceInventory(ctx, tx, job.DocumentSource, files, true)
	}
	if err != nil {
		return err
	}
	if checkErr != nil {
		status, message, kind, failures = "ERROR", driveSourceMessage(checkErr), "AUTO_CHECK_FAILED", min(12, job.ConsecutiveFailures+1)
		var p problem
		if errors.As(checkErr, &p) && (p.status == 403 || p.status == 404 || p.status == 409) {
			enabled = false
			status = "ACCESS_DENIED"
		}
	}
	delay := int(sourceCheckDelay(job.AutoCheckMinutes, failures) / time.Minute)
	_, err = tx.Exec(ctx, `UPDATE sumber_dokumen_sistu SET status_pemeriksaan=$2,pesan_pemeriksaan=NULLIF($3,''),diperiksa_pada=now(),diperbarui_pada=now(),revisi=revisi+1,kegagalan_beruntun=$4,pemeriksaan_otomatis=$5,pemeriksaan_berikutnya=CASE WHEN $5 THEN now()+make_interval(mins=>$6) ELSE NULL END,sewa_pemeriksaan_sampai=NULL WHERE id=$1::uuid`, job.ID, status, message, failures, enabled, delay)
	if err == nil {
		_, err = tx.Exec(ctx, `INSERT INTO riwayat_sumber_sistu(laboratorium_id,sumber_id,aktor_id,jenis,rekaman) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5::jsonb)`, job.LaboratoryID, job.ID, job.Actor, kind, jsonBytes(map[string]any{"counts": counts, "status": status, "message": message, "enabled": enabled, "inventoryOnly": true}))
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	return err
}

func (api *API) runSourceCheck(parent context.Context) {
	ctx, release, err := documentSourceWork.BeginContext(parent)
	if err != nil {
		return
	}
	defer release()
	job, err := api.claimSourceCheck(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil {
		slog.Warn("Sistu source schedule could not claim work")
		return
	}
	err = api.checkScheduledSourceAccess(ctx, job)
	var files []driveFile
	if err == nil {
		inventoryCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
		files, err = inventoryDrive(inventoryCtx, job.RootID)
		cancel()
	}
	finishCtx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	if api.finishSourceCheck(finishCtx, job, files, err) != nil {
		slog.Warn("Sistu source schedule could not finalize inventory", "sourceId", job.ID)
	}
}

// StartDocumentSourceSync starts once per API runtime. Database leases prevent
// duplicate inventory commits across processes; stopped processes release no
// data and their claims expire after two minutes. Existing sources remain off.
func StartDocumentSourceSync(ctx context.Context, db *pgxpool.Pool) {
	api := &API{db: db}
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				api.runSourceCheck(ctx)
			}
		}
	}()
}
