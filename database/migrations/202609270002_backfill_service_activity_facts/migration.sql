-- Backfill the six event sheets in applied SPARTA workbook snapshots. A row
-- is linked only when its order/detail/document key identifies one certificate
-- within the same import batch. Ambiguous rows remain available for review.
WITH source_events AS (
  SELECT r.id AS import_row_id, r.import_batch_id, r.source_sheet, r.raw_data,
    CASE r.source_sheet
      WHEN 'Daftar Pelaksana' THEN 'pelaksana'
      WHEN 'Daftar Penyelia' THEN 'penyelia'
      WHEN 'Billing' THEN 'billing'
      WHEN 'Perubahan Target Selesai' THEN 'target-selesai'
      WHEN 'Perubahan Target Terima Alat' THEN 'target-terima'
      WHEN 'Revisi Sertifikat' THEN 'revisi'
    END AS kind,
    CASE r.source_sheet
      WHEN 'Daftar Pelaksana' THEN r.raw_data->>'Tanggal mulai kalibrasi'
      WHEN 'Daftar Penyelia' THEN r.raw_data->>'Tanggal penyeliaan'
      WHEN 'Billing' THEN r.raw_data->>'Tanggal Tagih'
      WHEN 'Perubahan Target Selesai' THEN r.raw_data->>'Perubahan'
      WHEN 'Perubahan Target Terima Alat' THEN r.raw_data->>'Perubahan'
      WHEN 'Revisi Sertifikat' THEN r.raw_data->>'Tanggal Revisi'
    END AS event_date_text,
    CASE r.source_sheet
      WHEN 'Daftar Pelaksana' THEN NULLIF(trim(r.raw_data->>'Nama Pelaksana'), '')
      WHEN 'Daftar Penyelia' THEN NULLIF(trim(r.raw_data->>'Nama Penyelia'), '')
    END AS actor_name,
    CASE r.source_sheet
      WHEN 'Perubahan Target Selesai' THEN NULLIF(trim(r.raw_data->>'Alasan Perubahan'), '')
      WHEN 'Perubahan Target Terima Alat' THEN NULLIF(trim(r.raw_data->>'Alasan Perubahan'), '')
      WHEN 'Revisi Sertifikat' THEN NULLIF(trim(r.raw_data->>'Alasan'), '')
    END AS reason,
    substring(coalesce(r.raw_data->>'File Lama', '') from 'S\.[0-9]{2}-[0-9]{4}') AS old_number,
    substring(coalesce(r.raw_data->>'File Baru', '') from 'S\.[0-9]{2}-[0-9]{4}') AS new_number
  FROM import_rows r
  JOIN import_batches b ON b.id = r.import_batch_id
  WHERE b.source_system = 'SPARTA' AND b.status = 'APPLIED'
    AND r.source_sheet IN ('Daftar Pelaksana', 'Daftar Penyelia', 'Billing',
      'Perubahan Target Selesai', 'Perubahan Target Terima Alat', 'Revisi Sertifikat')
), certificates AS (
  SELECT r.import_batch_id, f.certificate_number, f.order_number, f.source_detail_id
  FROM certificate_facts f
  JOIN import_rows r ON r.id = f.import_row_id
  WHERE r.source_sheet = 'Daftar Order'
), order_candidates AS (
  SELECT import_batch_id, order_number, count(*) AS candidate_count,
    min(certificate_number) AS certificate_number
  FROM certificates WHERE order_number <> ''
  GROUP BY import_batch_id, order_number
), detail_candidates AS (
  SELECT import_batch_id, source_detail_id, count(*) AS candidate_count,
    min(certificate_number) AS certificate_number
  FROM certificates WHERE source_detail_id IS NOT NULL
  GROUP BY import_batch_id, source_detail_id
), candidates AS (
  SELECT s.*,
    (s.old_number IS NOT NULL AND s.new_number IS NOT NULL
      AND s.old_number <> s.new_number) AS conflicting_revision,
    CASE WHEN s.kind = 'revisi' THEN CASE WHEN revision.certificate_number IS NULL THEN 0 ELSE 1 END
      WHEN s.kind IN ('target-selesai', 'target-terima') THEN coalesce(detail.candidate_count, 0)
      ELSE coalesce(orders.candidate_count, 0) END AS candidate_count,
    CASE WHEN s.kind = 'revisi' THEN revision.certificate_number
      WHEN s.kind IN ('target-selesai', 'target-terima') THEN detail.certificate_number
      ELSE orders.certificate_number END AS candidate_number
  FROM source_events s
  LEFT JOIN order_candidates orders ON orders.import_batch_id = s.import_batch_id
    AND orders.order_number = NULLIF(trim(s.raw_data->>'No. Order'), '')
  LEFT JOIN detail_candidates detail ON detail.import_batch_id = s.import_batch_id
    AND detail.source_detail_id = NULLIF(trim(s.raw_data->>'ID Pendaftarankalibrasi Detil'), '')
  LEFT JOIN certificates revision ON revision.import_batch_id = s.import_batch_id
    AND revision.certificate_number = coalesce(s.old_number, s.new_number)
), normalized AS (
  SELECT *,
    CASE WHEN conflicting_revision OR candidate_count > 1 THEN 'ambiguous'
      WHEN candidate_count = 1 THEN 'linked' ELSE 'unmatched' END AS join_status
  FROM candidates
)
INSERT INTO service_activity_facts
  (import_row_id, kind, event_on, actor_name, reason, amount_rupiah, paid_on,
   certificate_number, join_status)
SELECT import_row_id, kind,
  CASE WHEN left(event_date_text, 10) ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
      AND pg_input_is_valid(left(event_date_text, 10), 'date')
    THEN left(event_date_text, 10)::date END,
  actor_name, reason,
  CASE WHEN kind = 'billing' AND raw_data->>'Harga Final' ~ '^Rp\. [0-9.]+,-$'
    THEN regexp_replace(raw_data->>'Harga Final', '[^0-9]', '', 'g')::bigint END,
  CASE WHEN kind = 'billing' AND left(raw_data->>'Tanggal Bayar', 10) ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
      AND pg_input_is_valid(left(raw_data->>'Tanggal Bayar', 10), 'date')
    THEN left(raw_data->>'Tanggal Bayar', 10)::date END,
  CASE WHEN join_status = 'linked' THEN candidate_number END,
  join_status
FROM normalized;

DO $$
DECLARE source_count bigint;
DECLARE fact_count bigint;
BEGIN
  SELECT count(*) INTO source_count FROM import_rows r
    JOIN import_batches b ON b.id = r.import_batch_id
    WHERE b.source_system = 'SPARTA' AND b.status = 'APPLIED'
      AND r.source_sheet IN ('Daftar Pelaksana', 'Daftar Penyelia', 'Billing',
        'Perubahan Target Selesai', 'Perubahan Target Terima Alat', 'Revisi Sertifikat');
  SELECT count(*) INTO fact_count FROM service_activity_facts;
  IF source_count <> fact_count THEN
    RAISE EXCEPTION 'Service event backfill mismatch: source %, facts %', source_count, fact_count;
  END IF;
END $$;
