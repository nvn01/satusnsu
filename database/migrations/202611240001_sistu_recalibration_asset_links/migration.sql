-- Additive linking only: no assets, plans, source text, costs or calibrations
-- are backfilled. Rollback is a forward migration preserving version evidence.
-- The ordinal identifies a literal member row in ONE source version; physical
-- identity remains alat_laboratorium.id and may occur on several member rows.
CREATE TABLE tautan_anggota_rekalibrasi (
 versi_id uuid NOT NULL REFERENCES versi_rencana_pemeliharaan_lab(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 urutan_anggota integer NOT NULL CHECK (urutan_anggota BETWEEN 1 AND 100),
 alat_id uuid NOT NULL REFERENCES alat_laboratorium(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
 PRIMARY KEY(versi_id,urutan_anggota)
);
CREATE INDEX tautan_anggota_rekalibrasi_alat_idx ON tautan_anggota_rekalibrasi(alat_id,versi_id);
CREATE TRIGGER recalibration_member_links_immutable BEFORE UPDATE OR DELETE ON tautan_anggota_rekalibrasi
 FOR EACH ROW EXECUTE FUNCTION sistu_followup_immutable();

CREATE FUNCTION sistu_recalibration_member_scope() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE source jsonb; lab uuid; kind text; single_asset uuid; asset_lab uuid; asset_state text;
BEGIN
 SELECT v.data,r.laboratorium_id,r.jenis,v.alat_id INTO source,lab,kind,single_asset
 FROM versi_rencana_pemeliharaan_lab v JOIN rencana_pemeliharaan_lab r ON r.id=v.rekaman_id WHERE v.id=NEW.versi_id;
 IF NOT FOUND THEN RAISE EXCEPTION 'Recalibration version is unavailable'; END IF;
 IF kind<>'RECALIBRATION_PLAN' OR single_asset IS NOT NULL
  OR jsonb_typeof(source->'recalibration'->'members') IS DISTINCT FROM 'array'
  OR jsonb_array_length(source->'recalibration'->'members')<2
  OR NEW.urutan_anggota>jsonb_array_length(source->'recalibration'->'members')
  OR NULLIF(source->'recalibration'->'members'->(NEW.urutan_anggota-1)->>'assetId','')::uuid IS DISTINCT FROM NEW.alat_id THEN
  RAISE EXCEPTION 'Asset link must match the literal member in its own grouped plan version';
 END IF;
 SELECT laboratorium_id,status_rekaman INTO asset_lab,asset_state FROM alat_laboratorium WHERE id=NEW.alat_id FOR SHARE;
 IF NOT FOUND OR asset_lab<>lab OR asset_state='ARCHIVED' THEN
  RAISE EXCEPTION 'Recalibration asset is unavailable in the same laboratory';
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER recalibration_member_asset_scope BEFORE INSERT ON tautan_anggota_rekalibrasi
 FOR EACH ROW EXECUTE FUNCTION sistu_recalibration_member_scope();

-- Check at transaction end so a revision and all of its member FK evidence
-- must commit together. A direct insert cannot leave JSON-only phantom links.
CREATE FUNCTION sistu_recalibration_links_complete() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE member jsonb; ordinal bigint; expected integer := 0; linked integer; kind text;
BEGIN
 SELECT jenis INTO kind FROM rencana_pemeliharaan_lab WHERE id=NEW.rekaman_id;
 IF kind<>'RECALIBRATION_PLAN' THEN RETURN NULL; END IF;
 IF jsonb_typeof(NEW.data->'recalibration'->'members')='array' THEN
  FOR member,ordinal IN SELECT value,ordinality FROM jsonb_array_elements(NEW.data->'recalibration'->'members') WITH ORDINALITY LOOP
   IF COALESCE(member->>'assetId','')<>'' THEN
    expected := expected+1;
    IF NOT EXISTS(SELECT 1 FROM tautan_anggota_rekalibrasi m WHERE m.versi_id=NEW.id AND m.urutan_anggota=ordinal AND m.alat_id=(member->>'assetId')::uuid) THEN
     RAISE EXCEPTION 'Recalibration version requires every explicit member asset FK link';
    END IF;
   END IF;
  END LOOP;
 END IF;
 SELECT count(*) INTO linked FROM tautan_anggota_rekalibrasi WHERE versi_id=NEW.id;
 IF linked<>expected THEN RAISE EXCEPTION 'Recalibration member asset evidence differs from its version'; END IF;
 RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER recalibration_member_links_complete AFTER INSERT ON versi_rencana_pemeliharaan_lab
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION sistu_recalibration_links_complete();
