-- Additive evidence only: existing plans, dates, costs, calibrations, documents
-- and source hashes are neither rewritten nor backfilled. No future plan is
-- manufactured. An explicitly reviewed completion appends actual records.
CREATE TABLE penyelesaian_rekalibrasi (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 rencana_id uuid NOT NULL UNIQUE REFERENCES rencana_pemeliharaan_lab(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 versi_rencana_id uuid NOT NULL UNIQUE REFERENCES versi_rencana_pemeliharaan_lab(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 revisi_rencana integer NOT NULL CHECK(revisi_rencana>0),
 diterima_lab date NOT NULL CHECK(diterima_lab BETWEEN date '1900-01-01' AND date '2200-12-31'),
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 nama_aktor text NOT NULL,
 alasan text NOT NULL CHECK(length(btrim(alasan)) BETWEEN 1 AND 2000),
 id_permintaan uuid NOT NULL UNIQUE,
 hash_permintaan char(64) NOT NULL CHECK(hash_permintaan ~ '^[0-9a-f]{64}$'),
 dicatat_pada timestamptz(6) NOT NULL DEFAULT now()
);
CREATE INDEX penyelesaian_rekalibrasi_scope_idx ON penyelesaian_rekalibrasi(laboratorium_id,dicatat_pada);
CREATE TABLE hasil_penyelesaian_rekalibrasi (
 penyelesaian_id uuid NOT NULL REFERENCES penyelesaian_rekalibrasi(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 urutan integer NOT NULL CHECK(urutan BETWEEN 1 AND 200),
 alat_id uuid NOT NULL REFERENCES alat_laboratorium(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 revisi_alat integer NOT NULL CHECK(revisi_alat>0),
 kalibrasi_id uuid NOT NULL UNIQUE REFERENCES kalibrasi_alat(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 versi_dokumen_id uuid NOT NULL REFERENCES versi_dokumen_laboratorium(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 cuplikan_bukti jsonb NOT NULL CHECK(jsonb_typeof(cuplikan_bukti)='object'),
 PRIMARY KEY(penyelesaian_id,urutan)
);
CREATE INDEX hasil_penyelesaian_rekalibrasi_alat_idx ON hasil_penyelesaian_rekalibrasi(alat_id,penyelesaian_id);
CREATE TRIGGER recalibration_completion_immutable BEFORE UPDATE OR DELETE ON penyelesaian_rekalibrasi
 FOR EACH ROW EXECUTE FUNCTION sistu_followup_immutable();
CREATE TRIGGER recalibration_completion_row_immutable BEFORE UPDATE OR DELETE ON hasil_penyelesaian_rekalibrasi
 FOR EACH ROW EXECUTE FUNCTION sistu_followup_immutable();

CREATE FUNCTION sistu_recalibration_completion_scope() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_data jsonb; owner_lab uuid; owner_kind text; owner_revision integer; version_revision integer; version_plan uuid; lab_code text;
BEGIN
 SELECT r.laboratorium_id,r.jenis,r.revisi,l.kode INTO owner_lab,owner_kind,owner_revision,lab_code
 FROM rencana_pemeliharaan_lab r JOIN laboratorium l ON l.id=r.laboratorium_id WHERE r.id=NEW.rencana_id FOR UPDATE OF r;
 SELECT v.data,v.urutan,v.rekaman_id INTO owner_data,version_revision,version_plan FROM versi_rencana_pemeliharaan_lab v WHERE v.id=NEW.versi_rencana_id;
 IF owner_kind IS DISTINCT FROM 'RECALIBRATION_PLAN' OR lab_code IS DISTINCT FROM 'SNSU-MASSA' OR owner_lab IS DISTINCT FROM NEW.laboratorium_id
  OR version_plan IS DISTINCT FROM NEW.rencana_id OR owner_revision IS DISTINCT FROM NEW.revisi_rencana OR version_revision IS DISTINCT FROM NEW.revisi_rencana
  OR owner_data->>'state' IN ('ARCHIVED','CANCELLED') OR owner_data->'externalCalibration'->>'stage' IS DISTINCT FROM 'RECEIVED_LAB'
  OR NULLIF(owner_data->'externalCalibration'->'dates'->>'receivedLab','')::date IS DISTINCT FROM NEW.diterima_lab THEN
  RAISE EXCEPTION 'Completion requires the current received recalibration plan version in the same Massa laboratory';
 END IF;
 IF NOT EXISTS(SELECT 1 FROM bukti_rekalibrasi_eksternal b WHERE b.versi_id=NEW.versi_rencana_id AND b.kegunaan='CERTIFICATE') THEN
  RAISE EXCEPTION 'Completion requires persisted certificate version evidence';
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER recalibration_completion_scope BEFORE INSERT ON penyelesaian_rekalibrasi
 FOR EACH ROW EXECUTE FUNCTION sistu_recalibration_completion_scope();

CREATE FUNCTION sistu_recalibration_completion_row_scope() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_lab uuid; owner_version uuid; owner_data jsonb; owner_received date; owner_tx bigint; asset_lab uuid; asset_state text; cal kalibrasi_alat%ROWTYPE; snapshot jsonb; document_id uuid;
BEGIN
 SELECT laboratorium_id,versi_rencana_id,diterima_lab,xmin::text::bigint INTO owner_lab,owner_version,owner_received,owner_tx FROM penyelesaian_rekalibrasi WHERE id=NEW.penyelesaian_id;
 IF owner_tx IS DISTINCT FROM (txid_current() % 4294967296) THEN RAISE EXCEPTION 'Completion receipt is sealed to its insertion transaction'; END IF;
 SELECT data INTO owner_data FROM versi_rencana_pemeliharaan_lab WHERE id=owner_version;
 SELECT laboratorium_id,status_rekaman INTO asset_lab,asset_state FROM alat_laboratorium WHERE id=NEW.alat_id FOR UPDATE;
 SELECT * INTO cal FROM kalibrasi_alat WHERE id=NEW.kalibrasi_id;
 IF owner_lab IS NULL OR asset_lab IS DISTINCT FROM owner_lab OR asset_state='ARCHIVED' OR cal.alat_laboratorium_id IS DISTINCT FROM NEW.alat_id
  OR cal.jenis_kalibrasi IS DISTINCT FROM 'EXTERNAL' OR cal.dikalibrasi_pada IS NULL OR cal.dikalibrasi_pada NOT BETWEEN date '1900-01-01' AND date '2200-12-31'
  OR cal.jatuh_tempo_berikutnya<cal.dikalibrasi_pada OR cal.tahun_kalibrasi IS NOT NULL OR cal.tahun_jatuh_tempo IS NOT NULL
  OR cal.dikalibrasi_pada>owner_received OR cal.dikalibrasi_pada>NULLIF(owner_data->'externalCalibration'->'dates'->>'certificateIssued','')::date
  OR NULLIF(btrim(cal.nomor_sertifikat),'') IS NULL THEN
  RAISE EXCEPTION 'Completion result requires an explicit external actual calibration in the same active laboratory asset';
 END IF;
 SELECT b.cuplikan_sumber,d.id INTO snapshot,document_id FROM bukti_rekalibrasi_eksternal b
 JOIN versi_dokumen_laboratorium v ON v.id=b.versi_dokumen_id JOIN dokumen_laboratorium d ON d.id=v.dokumen_id
 WHERE b.versi_id=owner_version AND b.kegunaan='CERTIFICATE' AND b.versi_dokumen_id=NEW.versi_dokumen_id
 AND d.laboratorium_id=owner_lab AND d.status_rekaman<>'ARCHIVED' AND EXISTS(SELECT 1 FROM isi_berkas_sistu c WHERE c.lampiran_id=v.lampiran_id) FOR SHARE OF d;
 IF snapshot IS NULL THEN RAISE EXCEPTION 'Completion result requires stored certificate bytes pinned on its owning plan version'; END IF;
 NEW.cuplikan_bukti := snapshot;
 RETURN NEW;
END;
$$;
CREATE TRIGGER recalibration_completion_row_scope BEFORE INSERT ON hasil_penyelesaian_rekalibrasi
 FOR EACH ROW EXECUTE FUNCTION sistu_recalibration_completion_row_scope();

CREATE FUNCTION sistu_recalibration_completion_coverage() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_data jsonb; owner_asset uuid; owner_version uuid; expected uuid[]; actual uuid[]; n integer; missing integer;
BEGIN
 SELECT v.data,v.alat_id,v.id INTO owner_data,owner_asset,owner_version FROM versi_rencana_pemeliharaan_lab v WHERE v.id=NEW.versi_rencana_id;
 n := jsonb_array_length(COALESCE(owner_data->'recalibration'->'members','[]'::jsonb));
 IF n>0 THEN
  IF owner_asset IS NOT NULL THEN RAISE EXCEPTION 'Grouped completion cannot also bind a single asset'; END IF;
  SELECT count(*) INTO missing FROM jsonb_array_elements(owner_data->'recalibration'->'members') WITH ORDINALITY m(value,ordinal)
   WHERE NULLIF(value->>'assetId','') IS NULL OR NOT EXISTS(SELECT 1 FROM tautan_anggota_rekalibrasi t WHERE t.versi_id=owner_version AND t.urutan_anggota=m.ordinal AND t.alat_id=(value->>'assetId')::uuid);
  IF missing<>0 THEN RAISE EXCEPTION 'Every source member must have its explicit normalized asset link'; END IF;
  SELECT array_agg(DISTINCT alat_id ORDER BY alat_id) INTO expected FROM tautan_anggota_rekalibrasi WHERE versi_id=owner_version;
 ELSE
  IF owner_asset IS NULL THEN RAISE EXCEPTION 'Completion requires an inventory asset'; END IF;
  expected := ARRAY[owner_asset];
 END IF;
 SELECT array_agg(DISTINCT alat_id ORDER BY alat_id),count(*) INTO actual,n FROM hasil_penyelesaian_rekalibrasi WHERE penyelesaian_id=NEW.id;
 IF actual IS DISTINCT FROM expected OR n<1 OR n>200 THEN RAISE EXCEPTION 'Completion results must cover exactly all distinct linked physical assets'; END IF;
 IF EXISTS(SELECT 1 FROM hasil_penyelesaian_rekalibrasi y JOIN kalibrasi_alat c ON c.id=y.kalibrasi_id WHERE y.penyelesaian_id=NEW.id
  GROUP BY y.alat_id,lower(btrim(COALESCE(c.fungsi_pengukuran,''))) HAVING count(*)>1) THEN RAISE EXCEPTION 'Completion functions must be distinct for each physical asset'; END IF;
 IF EXISTS(SELECT 1 FROM hasil_penyelesaian_rekalibrasi y JOIN kalibrasi_alat c ON c.id=y.kalibrasi_id WHERE y.penyelesaian_id=NEW.id AND btrim(COALESCE(c.fungsi_pengukuran,''))=''
  AND EXISTS(SELECT 1 FROM kalibrasi_alat other WHERE other.alat_laboratorium_id=y.alat_id AND btrim(COALESCE(other.fungsi_pengukuran,''))<>'')) THEN
  RAISE EXCEPTION 'General completion is unavailable for an asset with distinct function history';
 END IF;
 IF EXISTS(SELECT 1 FROM hasil_penyelesaian_rekalibrasi y JOIN versi_dokumen_laboratorium v ON v.id=y.versi_dokumen_id WHERE y.penyelesaian_id=NEW.id
  AND NOT EXISTS(SELECT 1 FROM dokumen_alat d WHERE d.alat_id=y.alat_id AND d.dokumen_id=v.dokumen_id)) THEN
  RAISE EXCEPTION 'Every completion certificate must remain linked to its physical asset';
 END IF;
 RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER recalibration_completion_coverage AFTER INSERT ON penyelesaian_rekalibrasi
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION sistu_recalibration_completion_coverage();

CREATE FUNCTION sistu_completed_recalibration_frozen() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM 1 FROM rencana_pemeliharaan_lab WHERE id=NEW.rekaman_id FOR UPDATE;
 IF EXISTS(SELECT 1 FROM penyelesaian_rekalibrasi WHERE rencana_id=NEW.rekaman_id) THEN RAISE EXCEPTION 'Completed recalibration plan is immutable'; END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER completed_recalibration_frozen BEFORE INSERT ON versi_rencana_pemeliharaan_lab
 FOR EACH ROW EXECUTE FUNCTION sistu_completed_recalibration_frozen();
