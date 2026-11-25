-- Additive schema only. Existing calibration types remain NULL/unknown; no
-- historical plan JSON, source cost/date, asset link or version is rewritten.
-- Rollback uses a forward migration and preserves all immutable evidence.
ALTER TABLE kalibrasi_alat ADD COLUMN jenis_kalibrasi varchar(8)
 CHECK (jenis_kalibrasi IN ('UNKNOWN','INTERNAL','EXTERNAL'));

CREATE TABLE bukti_rekalibrasi_eksternal (
 versi_id uuid NOT NULL REFERENCES versi_rencana_pemeliharaan_lab(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 kegunaan varchar(24) NOT NULL CHECK (kegunaan IN ('QUOTATION','CERTIFICATE')),
 versi_dokumen_id uuid NOT NULL REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 referensi_bagian text NOT NULL,
 cuplikan_sumber jsonb NOT NULL CHECK (jsonb_typeof(cuplikan_sumber)='object'),
 PRIMARY KEY(versi_id,kegunaan,versi_dokumen_id)
);
CREATE TRIGGER external_recalibration_proof_immutable BEFORE UPDATE OR DELETE ON bukti_rekalibrasi_eksternal
 FOR EACH ROW EXECUTE FUNCTION sistu_followup_immutable();

CREATE FUNCTION sistu_external_recalibration_proof_scope() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_data jsonb; lab uuid; kind text; record_id uuid; sequence integer; document_lab uuid; document_state text; snapshot jsonb; retained jsonb;
BEGIN
 SELECT v.data,r.laboratorium_id,r.jenis,r.id,v.urutan INTO owner_data,lab,kind,record_id,sequence
 FROM versi_rencana_pemeliharaan_lab v JOIN rencana_pemeliharaan_lab r ON r.id=v.rekaman_id WHERE v.id=NEW.versi_id;
 IF NOT FOUND OR kind<>'RECALIBRATION_PLAN' THEN RAISE EXCEPTION 'External proof requires a recalibration plan version'; END IF;
 IF NOT EXISTS(SELECT 1 FROM jsonb_array_elements(COALESCE(owner_data->'externalCalibration'->'proofs','[]'::jsonb)) p
  WHERE p->>'purpose'=NEW.kegunaan AND (p->>'documentVersionId')::uuid=NEW.versi_dokumen_id AND COALESCE(p->>'section','')=NEW.referensi_bagian) THEN
  RAISE EXCEPTION 'External proof must match its immutable owner JSON';
 END IF;
 SELECT d.laboratorium_id,d.status_rekaman,jsonb_build_object('id',v.id,'kind','DOCUMENT','title',d.judul,
  'label',COALESCE(v.label_versi,v.nama_berkas,'')||' · urutan '||v.urutan,'parentId',d.id,'source',v.referensi_sumber,
  'state',d.status_rekaman,'revision',d.revisi,'checksum',COALESCE(v.checksum_sha256,''),'sourceUrl',COALESCE(v.url_sumber,''),
  'hasFile',true,'year',0,'month',0,'parameter','','room','') INTO document_lab,document_state,snapshot
 FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id
 WHERE v.id=NEW.versi_dokumen_id AND EXISTS(SELECT 1 FROM isi_berkas_sistu c WHERE c.lampiran_id=v.lampiran_id) FOR SHARE OF d;
 IF NOT FOUND OR document_lab<>lab THEN RAISE EXCEPTION 'External proof requires stored document bytes in the same laboratory'; END IF;
 SELECT b.cuplikan_sumber INTO retained FROM bukti_rekalibrasi_eksternal b JOIN versi_rencana_pemeliharaan_lab v ON v.id=b.versi_id
 WHERE v.rekaman_id=record_id AND v.urutan=sequence-1 AND b.kegunaan=NEW.kegunaan AND b.versi_dokumen_id=NEW.versi_dokumen_id;
 IF FOUND THEN NEW.cuplikan_sumber := retained;
 ELSE
  IF document_state='ARCHIVED' THEN RAISE EXCEPTION 'Cannot create a new binding to archived document evidence'; END IF;
  NEW.cuplikan_sumber := snapshot;
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER external_recalibration_proof_scope BEFORE INSERT ON bukti_rekalibrasi_eksternal
 FOR EACH ROW EXECUTE FUNCTION sistu_external_recalibration_proof_scope();

CREATE FUNCTION sistu_external_recalibration_complete() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE workflow jsonb; proof jsonb; expected integer := 0; linked integer; kind text; field text; previous_day date; known_day date; amount numeric;
BEGIN
 workflow := NEW.data->'externalCalibration';
 IF workflow IS NULL OR workflow='null'::jsonb THEN RETURN NULL; END IF;
 SELECT jenis INTO kind FROM rencana_pemeliharaan_lab WHERE id=NEW.rekaman_id;
 IF kind<>'RECALIBRATION_PLAN' OR jsonb_typeof(workflow)<>'object' OR COALESCE(workflow->>'stage','UNKNOWN') NOT IN
  ('UNKNOWN','PLANNING','QUOTATION','OUTBOUND_SHIPPING','CALIBRATION','CALIBRATION_COMPLETE','CERTIFICATE_ISSUED','RETURN_SHIPPING','RECEIVED_LAB') THEN
  RAISE EXCEPTION 'External recalibration workflow type or stage is invalid';
 END IF;
 FOREACH field IN ARRAY ARRAY['planning','quotation','outboundShipping','calibration','calibrationComplete','certificateIssued','returnShipping','receivedLab'] LOOP
  IF COALESCE(workflow->'dates'->>field,'')<>'' THEN
   IF jsonb_typeof(workflow->'dates'->field)<>'string' OR (workflow->'dates'->>field)!~'^\d{4}-\d{2}-\d{2}$' THEN
    RAISE EXCEPTION 'Process dates must retain known complete calendar dates';
   END IF;
   known_day := (workflow->'dates'->>field)::date;
   IF known_day<date '1900-01-01' OR known_day>date '2200-12-31' OR known_day<previous_day THEN
    RAISE EXCEPTION 'Known process dates are not chronological';
   END IF;
   previous_day := known_day;
  END IF;
 END LOOP;
 FOREACH field IN ARRAY ARRAY['estimate','quotation','calibration','outboundShipping','returnShipping'] LOOP
  IF workflow->'costs'->field IS NOT NULL AND workflow->'costs'->field<>'null'::jsonb THEN
   IF jsonb_typeof(workflow->'costs'->field)<>'number' THEN RAISE EXCEPTION 'Process costs must be integer rupiah or unknown'; END IF;
   amount := (workflow->'costs'->>field)::numeric;
   IF amount<0 OR amount>1000000000000000 OR amount<>trunc(amount) THEN RAISE EXCEPTION 'Process cost outside integer rupiah range'; END IF;
  END IF;
 END LOOP;
 IF jsonb_typeof(workflow->'proofs')='array' THEN
  FOR proof IN SELECT value FROM jsonb_array_elements(workflow->'proofs') LOOP
   expected := expected+1;
   IF NOT EXISTS(SELECT 1 FROM bukti_rekalibrasi_eksternal b WHERE b.versi_id=NEW.id AND b.kegunaan=proof->>'purpose'
    AND b.versi_dokumen_id=(proof->>'documentVersionId')::uuid AND b.referensi_bagian=COALESCE(proof->>'section','')) THEN
    RAISE EXCEPTION 'Every explicit process proof requires version-owned normalized FK evidence';
   END IF;
  END LOOP;
 END IF;
 SELECT count(*) INTO linked FROM bukti_rekalibrasi_eksternal WHERE versi_id=NEW.id;
 IF linked<>expected OR expected>20 THEN RAISE EXCEPTION 'External proof set differs from immutable owner JSON'; END IF;
 RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER external_recalibration_complete AFTER INSERT ON versi_rencana_pemeliharaan_lab
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION sistu_external_recalibration_complete();
