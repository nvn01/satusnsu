-- Activate the new representation as a NEW publication. Previous snapshots,
-- verdicts and monitoring remain unchanged and can still be restored exactly.
BEGIN;
DO $$
DECLARE previous sparta_publikasi%ROWTYPE; publication uuid := gen_random_uuid();
 origin uuid; entity_name text; identity_expression text;
BEGIN
 PERFORM pg_advisory_xact_lock(42190626);
 SELECT p.* INTO previous FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id WHERE a.singleton FOR UPDATE OF a;
 IF previous.v2_batch_id IS NULL THEN RETURN; END IF;
 origin := COALESCE(previous.evidence_origin_id,previous.id);
 INSERT INTO sparta_publikasi(id,batch_id,previous_id,action,revision,request_id,reason,declared_source_date,adapter_version,manifest,v2_batch_id)
 VALUES(publication,previous.batch_id,previous.id,'PUBLISH',previous.revision+1,gen_random_uuid(),
  'Penyatuan identitas Operasional Massa; riwayat dan bukti sumber dipertahankan',previous.declared_source_date,
  'sparta-unified-massa-v1',previous.manifest||jsonb_build_object('canonicalPolicy','unified_massa_orders','migration','202611170002'),previous.v2_batch_id);
 INSERT INTO sparta_identitas_versi
 SELECT publication,schema_version,source_table,source_key,source_row_id,permohonan_id,laboratorium_id,resolution,match_evidence,counterpart_key,differences
 FROM sparta_identitas_versi WHERE publication_id=origin;
 INSERT INTO sparta_observasi_monitoring
 SELECT publication,source_key,order_schema,order_source_key,stage_source_key,source_row_id,standard_row_id,target,realization,source_status
 FROM sparta_observasi_monitoring WHERE publication_id=origin;
 PERFORM sparta_project_massa(publication);
 FOREACH entity_name IN ARRAY ARRAY['katalog_layanan','permohonan_layanan','aktivitas_layanan','pihak_layanan','rincian_layanan'] LOOP
  identity_expression := CASE WHEN entity_name IN('aktivitas_layanan','pihak_layanan','rincian_layanan')
   THEN 'COALESCE(t.tabel_sumber,'''')||'':''||t.id_sumber' ELSE 't.id_sumber' END;
  EXECUTE format('INSERT INTO sparta_versi_proyeksi(publication_id,entity,canonical_id,source_key,payload) SELECT $1,$2,t.id,%s,to_jsonb(t) FROM %I t WHERE t.sumber=''SPARTA''',identity_expression,entity_name)
  USING publication,entity_name;
 END LOOP;
 UPDATE sparta_aktif SET publication_id=publication,revision=previous.revision+1 WHERE singleton;
END $$;
COMMIT;
