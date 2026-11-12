package adminops

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

func prepareCombinedV2Batch(ctx context.Context, tx pgx.Tx, c Candidate, a SourceAction) (string, reconciliationComparison, error) {
	var comparison reconciliationComparison
	err := json.Unmarshal(c.Comparison, &comparison)
	if err != nil || comparison.V2Extraction == nil || comparison.V2Extraction.Version != combinedSourceVersion || !comparison.V2Extraction.FullStructure || c.V1UploadID == nil || comparison.Summary.V1.ID != *c.V1UploadID || comparison.Summary.V2.ID != c.UploadID {
		return "", comparison, pipelineFail("RECONCILIATION_INCOMPLETE", "Bukti kedua backup belum lengkap. Siapkan pratinjau penerapan kembali.")
	}
	contracts, err := selectedV2Catalog(v2PublicationTables())
	if err != nil {
		return "", comparison, err
	}
	batch, err := prepareRawSourceBatch(ctx, tx, c.ID, c.UploadID, a.ActorID, *comparison.V2Extraction, contracts, true)
	return batch, comparison, err
}

// The V1 projection is resolved first. The recorded decision links V2 evidence
// to that UUID only on an accepted identity match with compatible lab scope.
const recordOrderIdentities = `WITH compared AS MATERIALIZED (
 SELECT payload, payload#>>'{v1,sourceId}' AS v1_key, payload#>>'{v2,sourceId}' AS v2_key,
  payload->>'match' AS match_evidence, COALESCE(payload->'changes','[]'::jsonb) AS differences
 FROM sparta_baris_calon WHERE candidate_id=$2::uuid AND source_table='rekonsiliasi_order'
), v1 AS MATERIALIZED (
 SELECT c.*, r.id AS source_row_id, p.id AS request_id, p.laboratorium_id
 FROM compared c JOIN baris_impor r ON r.batch_impor_id=$3::uuid AND r.lembar_sumber='tb_pendaftarankalibrasi' AND r.nomor_baris_sumber=c.v1_key::integer
 JOIN permohonan_layanan p ON p.sumber='SPARTA' AND p.tabel_sumber=r.lembar_sumber AND p.id_sumber=c.v1_key AND p.batch_impor_id=r.batch_impor_id AND p.ada_di_snapshot
 WHERE c.payload->>'applicationId' IS NULL OR c.payload->>'applicationId'=p.id::text
), v2 AS (
 SELECT c.*, r.id AS source_row_id, l.id AS laboratorium_id,
  CASE WHEN c.match_evidence IN('certificate','source-id-and-order') AND NOT (c.differences ? 'lab')
       AND (l.id IS NULL OR v1.laboratorium_id IS NULL OR v1.laboratorium_id=l.id) THEN v1.request_id END AS request_id
 FROM compared c JOIN baris_impor r ON r.batch_impor_id=$4::uuid AND r.lembar_sumber='kalibrasi' AND r.id_sumber_teks=c.v2_key
 LEFT JOIN v1 ON v1.v1_key=c.v1_key
 LEFT JOIN laboratorium l ON l.slug=c.payload#>>'{v2,resolvedLab,slug}' AND l.aktif
)
INSERT INTO sparta_identitas_versi(publication_id,schema_version,source_table,source_key,source_row_id,permohonan_id,laboratorium_id,resolution,match_evidence,counterpart_key,differences)
 SELECT $1::uuid,'V1','tb_pendaftarankalibrasi',v1_key,source_row_id,request_id,laboratorium_id,'V1_PROJECTION',match_evidence,v2_key,differences FROM v1
 UNION ALL
 SELECT $1::uuid,'V2','kalibrasi',v2_key,source_row_id,request_id,laboratorium_id,
  CASE WHEN request_id IS NOT NULL THEN 'LINKED' WHEN payload->>'kind'='v2-only' THEN 'V2_ONLY' ELSE 'REVIEW' END,
  match_evidence,v1_key,differences FROM v2`

const recordMonitoringObservations = `INSERT INTO sparta_observasi_monitoring(publication_id,source_key,order_source_key,stage_source_key,source_row_id,standard_row_id,target,realization,source_status)
 SELECT $1::uuid,m.id_sumber_teks,m.data_mentah->>'kalibrasi_id',s.id_sumber_teks,m.id,s.id,
  (m.data_mentah->>'target')::integer,(m.data_mentah->>'realisasi')::integer,m.data_mentah->>'status'
 FROM baris_impor m JOIN baris_impor s ON s.batch_impor_id=m.batch_impor_id AND s.lembar_sumber='standar_layanan' AND s.id_sumber_teks=m.data_mentah->>'standar_layanan_id'
 WHERE m.batch_impor_id=$2::uuid AND m.lembar_sumber='kalibrasi_monitoring'`

func recordCombinedEvidence(ctx context.Context, tx pgx.Tx, publication, candidate, v1Batch, v2Batch string, summary reconciliationSummary) error {
	if _, err := tx.Exec(ctx, recordOrderIdentities, publication, candidate, v1Batch, v2Batch); err != nil {
		return err
	}
	observations, err := tx.Exec(ctx, recordMonitoringObservations, publication, v2Batch)
	if err != nil {
		return err
	}
	var v1Count, v2Count int
	err = tx.QueryRow(ctx, `SELECT count(*) FILTER(WHERE schema_version='V1'),count(*) FILTER(WHERE schema_version='V2') FROM sparta_identitas_versi WHERE publication_id=$1::uuid`, publication).Scan(&v1Count, &v2Count)
	if err != nil {
		return err
	}
	if v1Count != summary.V1Orders || v2Count != summary.V2Orders || observations.RowsAffected() != int64(summary.MonitoringRows) {
		return pipelineFail("RECONCILIATION_FAILED", "Jumlah identitas atau monitoring tidak cocok dengan pratinjau. Penerapan dibatalkan.")
	}
	return nil
}
