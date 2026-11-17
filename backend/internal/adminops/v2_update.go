package adminops

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
)

// A V2 update uses the already published historical core. No V1 upload/file is
// needed. Reviewed identities update the common service projection after the
// immutable evidence has been recorded; unrelated history is retained.
func (h *Handler) buildV2Update(ctx context.Context, tx pgx.Tx, candidate string, source previewBackup, mappingRevision int, emit func(extractedRow) error) (extractionReport, reconciliationComparison, error) {
	var core previewBackup
	var batch string
	err := tx.QueryRow(ctx, `SELECT b.id::text,b.nama_berkas_asli,b.checksum_berkas,
 COALESCE((SELECT (inspection->>'tables')::integer FROM operasi_data_pekerjaan j
 WHERE j.source_sha256=b.checksum_berkas AND j.state='INSPECTED' ORDER BY j.created_at DESC LIMIT 1),0)
 FROM sparta_calon c JOIN batch_impor b ON b.id=c.baseline_batch_id WHERE c.id=$1::uuid`, candidate).Scan(&core.PublishedBatchID, &core.Name, &core.Checksum, &core.Tables)
	if err != nil {
		return extractionReport{}, reconciliationComparison{}, err
	}
	batch = core.PublishedBatchID
	rows, err := tx.Query(ctx, `SELECT data_mentah FROM baris_impor WHERE batch_impor_id=$1::uuid AND lembar_sumber=$2 ORDER BY nomor_baris_sumber`, batch, v1RequestTable)
	if err != nil {
		return extractionReport{}, reconciliationComparison{}, err
	}
	v1 := previewSourceRows{v1RequestTable: {}}
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			break
		}
		if err = collectSourceRow(v1[v1RequestTable], extractedRow{Table: v1RequestTable, Data: raw}, "id_pendaftarankalibrasi"); err != nil {
			break
		}
	}
	readErr := rows.Err()
	rows.Close()
	if err != nil || readErr != nil || len(v1[v1RequestTable]) == 0 {
		return extractionReport{}, reconciliationComparison{}, fmt.Errorf("%w: published historical core unavailable", errSourceContract)
	}
	_, comparison, err := h.reconcileV2(ctx, tx, core, source, v1, extractionReport{}, mappingRevision, true, emit)
	if err != nil {
		return extractionReport{}, comparison, err
	}
	comparison.V2Extraction.Version = v2UpdateVersion
	return *comparison.V2Extraction, comparison, nil
}

func compareV2Update(ctx context.Context, tx pgx.Tx, candidate string, report extractionReport, summary reconciliationSummary) (map[string]any, error) {
	selected := v2PublicationTables()
	tables := make([]string, 0, len(selected))
	for table := range selected {
		tables = append(tables, table)
	}
	sort.Strings(tables)
	diffs := []DatasetDiff{}
	for _, table := range tables {
		d := DatasetDiff{Table: table, IdentityKind: "source_key"}
		err := tx.QueryRow(ctx, `WITH old AS (
 SELECT r.id_sumber_teks k,r.data_mentah d FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id
 JOIN baris_impor r ON r.batch_impor_id=p.v2_batch_id AND r.lembar_sumber=$2 WHERE a.singleton
 ), fresh AS (SELECT payload->'data'->>$3 k,payload->'data' d FROM sparta_baris_calon WHERE candidate_id=$1::uuid AND source_table=$4)
 SELECT count(old.k)::int,count(fresh.k)::int,count(*) FILTER(WHERE old.k IS NULL)::int,
 count(*) FILTER(WHERE old.k IS NOT NULL AND fresh.k IS NOT NULL AND old.d IS DISTINCT FROM fresh.d)::int,
 count(*) FILTER(WHERE old.k IS NOT NULL AND fresh.k IS NOT NULL AND old.d=fresh.d)::int,
 count(*) FILTER(WHERE fresh.k IS NULL)::int FROM old FULL JOIN fresh USING(k)`, candidate, table, selected[table].key, v2StagePrefix+table).Scan(&d.Before, &d.After, &d.Added, &d.Changed, &d.Unchanged, &d.Missing)
		if err != nil {
			return nil, err
		}
		diffs = append(diffs, d)
		// A missing V2 row remains in the old immutable publication, but cannot
		// silently vanish from an ordinary complete-snapshot update.
		if err = validation(ctx, tx, candidate, "V2_SOURCE_ROWS_MISSING", "BLOCK", table, "Baris V2 aktif tidak ditemukan dalam backup baru. Periksa kelengkapan backup atau gunakan pemulihan versi.", d.Missing, nil); err != nil {
			return nil, err
		}
	}
	for _, item := range []struct {
		rule, severity, message string
		count                   int
	}{
		{"HISTORICAL_CORE_PRESERVED", "INFO", "UUID yang cocok tetap sama. Order Massa baru ditambahkan ke data layanan; status dan tanggal mengikuti backup baru. Riwayat yang tidak ada pada backup baru tetap disimpan.", 1},
		{"V2_LAB_UNMAPPED", "WARNING", "Order V2 belum memiliki pemetaan lab terverifikasi dan tidak masuk insight lab sampai pemetaannya tersedia.", summary.UnmappedV2Lab},
		{"SOURCE_CUTOFF_UNKNOWN", "WARNING", "Tanggal unggah/nama file tidak membuktikan cutoff bisnis. Tanggal deklarasi operator disimpan terpisah.", 1},
	} {
		if err := validation(ctx, tx, candidate, item.rule, item.severity, "", item.message, item.count, nil); err != nil {
			return nil, err
		}
	}
	return map[string]any{"datasets": diffs, "includedRows": report.IncludedRows, "sourceRows": report.Rows,
		"reconciliation": summary, "v2Extraction": report, "corePolicy": "unified_massa_orders",
		"protected":     []string{"UUID yang sudah ditautkan", "riwayat di luar backup baru", "akun dan akses", "Sistu dan bukti", "tindak lanjut layanan", "fakta sertifikat workbook", "sumber non-SPARTA"},
		"affectedPages": []string{"Operasional, Backlog dan TAT Massa", "rincian serta ekspor layanan"}}, nil
}

func prepareV2Update(ctx context.Context, tx pgx.Tx, c Candidate, action SourceAction) (string, reconciliationComparison, error) {
	var comparison reconciliationComparison
	if json.Unmarshal(c.Comparison, &comparison) != nil || comparison.V2Extraction == nil || comparison.V2Extraction.Version != v2UpdateVersion || !comparison.V2Extraction.FullStructure || c.V1UploadID != nil || c.BaselineBatchID == nil || comparison.Summary.V2.ID != c.UploadID || comparison.Summary.V1.PublishedBatchID != *c.BaselineBatchID {
		return "", comparison, pipelineFail("RECONCILIATION_INCOMPLETE", "Bukti pembaruan V2 atau baseline historis belum lengkap. Bandingkan ulang.")
	}
	contracts, err := selectedV2Catalog(v2PublicationTables())
	if err != nil {
		return "", comparison, err
	}
	batch, err := prepareRawSourceBatch(ctx, tx, c.ID, c.UploadID, action.ActorID, *comparison.V2Extraction, contracts, true)
	return batch, comparison, err
}
