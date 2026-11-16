package adminops

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

func reportHasOrders(report *Report, table string) bool {
	if report == nil || report.SchemaOnly {
		return false
	}
	for _, item := range report.Findings {
		if item.Name == table && item.HasData {
			return true
		}
	}
	return false
}

func isV1Backup(report *Report) bool {
	return reportHasOrders(report, v1RequestTable) && (report.Tables == 95 || report.Tables == 96)
}

func isV2Backup(report *Report) bool {
	return reportHasOrders(report, "kalibrasi") && report.Tables == 128
}

func (h *Handler) availableBackupFile(key string) bool {
	path, err := h.privatePath(key)
	if err != nil {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (h *Handler) availableV1Backup(ctx context.Context, tx pgx.Tx, id string) bool {
	var state, key string
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT state,storage_key,inspection FROM operasi_data_pekerjaan WHERE id=$1::uuid FOR SHARE`, id).Scan(&state, &key, &raw)
	var report Report
	return err == nil && state == "INSPECTED" && json.Unmarshal(raw, &report) == nil && isV1Backup(&report) && h.availableBackupFile(key)
}

func (h *Handler) reconciliationBaselines(w http.ResponseWriter, r *http.Request, _ Actor) {
	rows, err := h.db.Query(r.Context(), `SELECT id::text,filename,source_sha256,(inspection->>'tables')::integer,storage_key
 FROM operasi_data_pekerjaan WHERE state='INSPECTED' AND inspection->>'tables' IN ('95','96')
 AND inspection->'findings' @> '[{"name":"tb_pendaftarankalibrasi","hasData":true}]'::jsonb
 ORDER BY created_at DESC,id DESC`)
	if err != nil {
		fail(w, 503, "BACKUP_LIST_UNAVAILABLE", "Daftar backup V1 belum tersedia")
		return
	}
	defer rows.Close()
	items := []previewBackup{}
	for rows.Next() {
		var backup previewBackup
		if err := rows.Scan(&backup.ID, &backup.Name, &backup.Checksum, &backup.Tables, &backup.storageKey); err != nil {
			fail(w, 503, "BACKUP_LIST_UNAVAILABLE", "Daftar backup V1 belum tersedia")
			return
		}
		if h.availableBackupFile(backup.storageKey) {
			items = append(items, backup)
		}
	}
	if rows.Err() != nil {
		fail(w, 503, "BACKUP_LIST_UNAVAILABLE", "Daftar backup V1 belum tersedia")
		return
	}
	var batch, name, checksum string
	var publishedCore map[string]string
	err = h.db.QueryRow(r.Context(), `SELECT b.id::text,b.nama_berkas_asli,b.checksum_berkas FROM sparta_aktif a
 JOIN sparta_publikasi p ON p.id=a.publication_id JOIN batch_impor b ON b.id=p.batch_id
 WHERE a.singleton AND p.v2_batch_id IS NOT NULL AND EXISTS(SELECT 1 FROM sparta_identitas_aktif WHERE schema_version='V1')`).Scan(&batch, &name, &checksum)
	if err == nil {
		publishedCore = map[string]string{"batchId": batch, "name": name, "checksum": checksum}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		fail(w, 503, "BACKUP_LIST_UNAVAILABLE", "Baseline historis belum dapat dibaca")
		return
	}
	respond(w, 200, map[string]any{"items": items, "publishedCore": publishedCore})
}

type reconciliationComparison struct {
	Summary      reconciliationSummary `json:"reconciliation"`
	V2Extraction *extractionReport     `json:"v2Extraction,omitempty"`
}

func (h *Handler) buildReconciliation(ctx context.Context, tx pgx.Tx, v1, v2 previewBackup, mappingRevision int, combined bool, emit func(extractedRow) error) (extractionReport, reconciliationComparison, error) {
	v1Rows, v1Report, err := h.readReconciliationV1(ctx, v1, combined, emit)
	if err != nil {
		return extractionReport{}, reconciliationComparison{}, fmt.Errorf("V1: %w", err)
	}
	return h.reconcileV2(ctx, tx, v1, v2, v1Rows, v1Report, mappingRevision, combined, emit)
}

func (h *Handler) reconcileV2(ctx context.Context, tx pgx.Tx, v1, v2 previewBackup, v1Rows previewSourceRows, v1Report extractionReport, mappingRevision int, combined bool, emit func(extractedRow) error) (extractionReport, reconciliationComparison, error) {
	var result reconciliationComparison
	v2Tables := v2PreviewTables
	if combined {
		v2Tables = v2PublicationTables()
	}
	v2Contracts, err := selectedV2Catalog(v2Tables)
	if err != nil {
		return extractionReport{}, result, err
	}
	v2Rows, report, err := h.readReconciliationBackup(ctx, v2, v2Contracts, v2Tables)
	if err != nil {
		return report, result, fmt.Errorf("V2: %w", err)
	}
	if combined {
		v2Report := report
		v2Report.Version = combinedSourceVersion
		result.V2Extraction = &v2Report
		report = v1Report
		for _, row := range v2Rows["kalibrasi_riwayat_ubah_target"] {
			if v2Rows["kalibrasi"][row.key("kalibrasi_id")] == nil {
				return report, result, fmt.Errorf("%w: missing target history parent", errSourceContract)
			}
		}
		if err := stageV2SourceRows(ctx, v2Rows, emit); err != nil {
			return report, result, err
		}
	}
	for _, table := range []string{"kalibrasi_sertifikat", "kalibrasi_pelaksanaan"} {
		for key := range v2Rows[table] {
			if v2Rows["kalibrasi"][key] == nil {
				return report, result, fmt.Errorf("%w: missing parent in %s", errSourceContract, table)
			}
		}
	}
	applicationIDs, err := reconciliationApplicationIDs(ctx, tx)
	if err != nil {
		return report, result, err
	}
	stages, observations, err := previewV2Monitoring(v2Rows)
	if err != nil {
		return report, result, err
	}
	v1Labs, v2Labs, err := reconciliationLabs(ctx, tx, v1Rows[v1RequestTable], mappingRevision)
	if err != nil {
		return report, result, err
	}
	result.Summary = reconciliationSummary{V1: v1, V2: v2, MonitoringRows: len(v2Rows["kalibrasi_monitoring"]), Counts: map[string]int{}}
	orders := comparePreviewOrders(previewV1Orders(v1Rows, v1Labs), previewV2Orders(v2Rows, observations, v2Labs), applicationIDs, &result.Summary)
	result.Summary.Pilot = summarizePreviewPilot(orders, stages)
	for i, order := range orders {
		if err := ctx.Err(); err != nil {
			return report, result, err
		}
		result.Summary.Counts[order.Kind]++
		payload, err := json.Marshal(order)
		if err != nil {
			return report, result, err
		}
		// The existing preview row key is a storage ordinal. V1/V2 keys and the
		// existing application UUID remain explicit in the reconciliation payload.
		ordinal := i + 1
		if err := emit(extractedRow{Table: reconciliationTable, Key: int32(ordinal), Ordinal: ordinal, Data: payload}); err != nil {
			return report, result, err
		}
	}
	return report, result, nil
}

func (h *Handler) readReconciliationV1(ctx context.Context, backup previewBackup, combined bool, emit func(extractedRow) error) (previewSourceRows, extractionReport, error) {
	if !combined {
		contracts, err := reconciliationV1Catalog(backup.Tables)
		if err != nil {
			return nil, extractionReport{}, err
		}
		return h.readReconciliationBackup(ctx, backup, contracts, v1PreviewTables)
	}
	contracts, err := expandedV1Catalog(backup.Tables)
	if err != nil {
		return nil, extractionReport{}, err
	}
	rows := previewSourceRows{v1RequestTable: make(map[string]sourceValues)}
	report, err := h.extractBackup(ctx, backup, combinedSourceVersion, contracts, func(row extractedRow) error {
		if row.Table == v1RequestTable {
			if err := collectSourceRow(rows[row.Table], row, v1PreviewTables[row.Table].key); err != nil {
				return err
			}
		}
		return emit(row)
	})
	return rows, report, err
}

func stageV2SourceRows(ctx context.Context, tables previewSourceRows, emit func(extractedRow) error) error {
	for _, table := range sortedKeys(tables) {
		for i, key := range sortedKeys(tables[table]) {
			if err := ctx.Err(); err != nil {
				return err
			}
			payload, err := json.Marshal(struct {
				Key  string       `json:"sourceKey"`
				Data sourceValues `json:"data"`
			}{key, tables[table][key]})
			if err != nil {
				return err
			}
			ordinal := i + 1
			if err := emit(extractedRow{Table: v2StagePrefix + table, Key: int32(ordinal), Ordinal: ordinal, Data: payload}); err != nil {
				return err
			}
		}
	}
	return nil
}

func reconciliationLabs(ctx context.Context, tx pgx.Tx, v1 map[string]sourceValues, mappingRevision int) (map[string]*previewLab, map[string]*previewLab, error) {
	aliases := map[string]bool{}
	for _, row := range v1 {
		if alias := previewText(row.text("attr_tipe_lab"), 96); alias != "" {
			aliases[strings.ToLower(alias)] = true
		}
	}
	rows, err := tx.Query(ctx, `WITH source AS MATERIALIZED (
 SELECT alias,admin_sparta_lab(alias,$2) AS lab_id FROM unnest($1::text[]) AS names(alias)
)
SELECT l.slug,l.nama,l.kode_direktorat::text,COALESCE(array_agg(s.alias) FILTER (WHERE s.alias IS NOT NULL),'{}'::text[])
FROM laboratorium l LEFT JOIN source s ON s.lab_id=l.id WHERE l.aktif GROUP BY l.id`, sortedKeys(aliases), mappingRevision)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	byAlias, bySlug := map[string]*previewLab{}, map[string]*previewLab{}
	for rows.Next() {
		lab := &previewLab{}
		var matches []string
		if err := rows.Scan(&lab.Slug, &lab.Name, &lab.directorate, &matches); err != nil {
			return nil, nil, err
		}
		bySlug[lab.Slug] = lab
		for _, alias := range matches {
			byAlias[alias] = lab
		}
	}
	return byAlias, bySlug, rows.Err()
}

func reconciliationApplicationIDs(ctx context.Context, tx pgx.Tx) (map[string]string, error) {
	rows, err := tx.Query(ctx, `SELECT id_sumber,id::text FROM permohonan_layanan WHERE sumber='SPARTA' AND tabel_sumber=$1`, v1RequestTable)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := map[string]string{}
	for rows.Next() {
		var key, id string
		if err := rows.Scan(&key, &id); err != nil {
			return nil, err
		}
		ids[key] = id
	}
	return ids, rows.Err()
}

func reconciliationError(err error) string {
	if errors.Is(err, ErrInspectionLimit) {
		return "Pasangan backup melampaui batas ekstraksi pratinjau."
	}
	return "Rekonsiliasi belum selesai. Periksa ketersediaan, checksum, struktur dan data kedua backup."
}

const reconciliationRowFilter = `candidate_id=$1::uuid AND source_table=$2
 AND (NOT $3::boolean OR payload @> '{"pilot":true}'::jsonb)
 AND ($4='' OR payload->>'kind'=$4 OR ($4='v2-lab-unmapped' AND payload#>>'{v2,sourceId}' IS NOT NULL AND payload#>>'{v2,resolvedLab,slug}' IS NULL))
 AND ($5='' OR strpos(lower(concat_ws(' ', payload#>>'{v1,sourceId}',payload#>>'{v2,sourceId}',payload#>>'{v1,order}',payload#>>'{v2,order}',payload#>>'{v1,registration}',payload#>>'{v1,certificate}',payload#>>'{v2,certificate}')),lower($5))>0)
 AND ($6='' OR payload->'changes' ? $6::text)`

func (h *Handler) reconciliationRows(w http.ResponseWriter, r *http.Request, _ Actor) {
	id := r.PathValue("candidate")
	if !validID(id) {
		fail(w, 404, "PREVIEW_NOT_FOUND", "Pratinjau tidak ditemukan")
		return
	}
	query := r.URL.Query()
	kind, search := strings.ToLower(query.Get("kind")), strings.TrimSpace(query.Get("q"))
	field := query.Get("field")
	view, format := query.Get("view"), query.Get("format")
	pilot := view == "monitoring"
	validKind := slices.Contains([]string{"", matchIdentical, matchConflict, matchV1Only, matchV2Only, matchUnclear, "v2-lab-unmapped"}, kind)
	validField := slices.Contains([]string{"", "sourceId", "order", "certificate", "registered", "authorized", "status", "lab"}, field)
	validExport := format == "" || format == "csv" && pilot && kind == "" && search == "" && field == ""
	if (view != "" && !pilot) || !validExport || len(search) > 128 || !validKind || !validField {
		fail(w, 400, "INVALID_RECONCILIATION_FILTER", "Filter pratinjau belum valid")
		return
	}
	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		fail(w, 503, "RECONCILIATION_UNAVAILABLE", "Rekonsiliasi belum tersedia")
		return
	}
	defer tx.Rollback(ctx)
	var ready bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sparta_calon c WHERE id=$1::uuid
 AND ((adapter_version=$2 AND state='READY') OR (adapter_version IN($3,$4) AND state IN('READY','BLOCKED')))
 AND artifacts_expired_at IS NULL AND ((baseline_batch_id IS NOT DISTINCT FROM admin_sparta_active_batch()
 AND baseline_revision=COALESCE((SELECT revision FROM sparta_aktif WHERE singleton),0) AND mapping_revision=admin_sparta_mapping_revision())
 OR EXISTS(SELECT 1 FROM sparta_publikasi p WHERE p.candidate_id=c.id)))`, id, reconciliationVersion, combinedSourceVersion, v2UpdateVersion).Scan(&ready)
	if err != nil {
		fail(w, 503, "RECONCILIATION_UNAVAILABLE", "Rekonsiliasi belum tersedia")
		return
	}
	if !ready {
		fail(w, 409, "RECONCILIATION_NOT_READY", "Pratinjau belum siap atau perlu dibandingkan ulang")
		return
	}
	args := []any{id, reconciliationTable, pilot, kind, search, field}
	base := `SELECT payload FROM sparta_baris_calon WHERE ` + reconciliationRowFilter
	if format == "csv" {
		writePilotCSV(w, r, tx, base+` ORDER BY payload#>>'{v2,registered}',source_key`, args)
		return
	}
	page, pageSize := pagination(r)
	var total int
	err = tx.QueryRow(ctx, `SELECT count(*) FROM sparta_baris_calon WHERE `+reconciliationRowFilter, args...).Scan(&total)
	if err != nil {
		fail(w, 503, "RECONCILIATION_UNAVAILABLE", "Jumlah order belum dapat dibaca")
		return
	}
	orderBy := ` ORDER BY source_key`
	if pilot {
		orderBy = ` ORDER BY payload#>>'{v2,registered}',source_key`
	}
	rows, err := tx.Query(ctx, base+orderBy+` LIMIT $7 OFFSET $8`, append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		fail(w, 503, "RECONCILIATION_UNAVAILABLE", "Rincian order belum dapat dibaca")
		return
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var row json.RawMessage
		if rows.Scan(&row) != nil {
			fail(w, 503, "RECONCILIATION_UNAVAILABLE", "Rincian order belum dapat dibaca")
			return
		}
		items = append(items, row)
	}
	if rows.Err() != nil {
		fail(w, 503, "RECONCILIATION_UNAVAILABLE", "Rincian order belum dapat dibaca")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, 200, map[string]any{"items": items, "total": total, "page": page, "pageSize": pageSize})
}

func writePilotCSV(w http.ResponseWriter, r *http.Request, tx pgx.Tx, query string, args []any) {
	rows, err := tx.Query(r.Context(), query, args...)
	if err != nil {
		fail(w, 503, "MONITORING_EXPORT_UNAVAILABLE", "Ekspor pratinjau belum tersedia")
		return
	}
	defer rows.Close()
	var buffer bytes.Buffer
	buffer.WriteString("\ufeff")
	writer := csv.NewWriter(&buffer)
	milestones := v2PreviewTables["kalibrasi_pelaksanaan"].columns[1:]
	columns := append([]string{"ID kalibrasi V2", "Nomor order", "Tanggal daftar", "ID status SPARTA", "Status SPARTA"}, milestones...)
	stageNames := []string{"Respons", "Pelaksanaan", "Penyeliaan", "Kalab", "Direktur"}
	for _, name := range stageNames {
		columns = append(columns, name+" · target", name+" · realisasi", name+" · status", name+" · ID monitoring V2")
	}
	_ = writer.Write(columns)
	for rows.Next() {
		var row reconciliationRow
		if err := rows.Scan(&row); err != nil || row.V2 == nil {
			fail(w, 503, "MONITORING_EXPORT_UNAVAILABLE", "Ekspor pratinjau belum tersedia")
			return
		}
		order := row.V2
		values := []string{order.SourceID, csvPreviewText(order.Order), order.Registered, order.StatusCode, csvPreviewText(order.SourceStatus)}
		for _, field := range milestones {
			values = append(values, order.Milestones[field])
		}
		observations := make([]string, 4*len(stageNames))
		for _, item := range order.Monitoring {
			if item.Stage < 1 || item.Stage > len(stageNames) {
				fail(w, 503, "MONITORING_EXPORT_UNAVAILABLE", "Ekspor pratinjau belum tersedia")
				return
			}
			index := (item.Stage - 1) * 4
			copy(observations[index:], []string{strconv.Itoa(item.Target), strconv.Itoa(item.Realization), item.Status, item.SourceID})
		}
		_ = writer.Write(append(values, observations...))
	}
	writer.Flush()
	if rows.Err() != nil || writer.Error() != nil {
		fail(w, 503, "MONITORING_EXPORT_UNAVAILABLE", "Ekspor pratinjau belum tersedia")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="sparta-v2-monitoring-massa.csv"`)
	_, _ = w.Write(buffer.Bytes())
}

func csvPreviewText(value string) string {
	if value != "" && strings.ContainsRune("=+-@", rune(value[0])) {
		return "'" + value
	}
	return value
}
