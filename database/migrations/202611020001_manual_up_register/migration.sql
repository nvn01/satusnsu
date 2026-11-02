-- Dedicated transaction-grain UP evidence. Existing SPARTA and AKIP summary
-- populations are not rewritten or automatically reclassified.
CREATE TABLE manual_up_rekaman (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 laboratorium_id uuid NOT NULL REFERENCES laboratorium(id) ON DELETE RESTRICT,
 kunci_sumber varchar(160) NOT NULL,
 revisi integer NOT NULL DEFAULT 0 CHECK(revisi>=0),
 versi_ditinjau_id uuid,
 dibuat_pada timestamptz(6) NOT NULL DEFAULT now(),
 diperbarui_pada timestamptz(6) NOT NULL DEFAULT now(),
 UNIQUE(laboratorium_id,kunci_sumber)
);
CREATE INDEX manual_up_rekaman_lab_idx ON manual_up_rekaman(laboratorium_id,diperbarui_pada DESC);
CREATE TABLE manual_up_versi (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 rekaman_id uuid NOT NULL REFERENCES manual_up_rekaman(id) ON DELETE RESTRICT,
 urutan integer NOT NULL CHECK(urutan>0),
 data jsonb NOT NULL CHECK(jsonb_typeof(data)='object'),
 sidik_data char(64) NOT NULL,
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz(6) NOT NULL DEFAULT now(),
 UNIQUE(rekaman_id,urutan), UNIQUE(rekaman_id,id)
);
ALTER TABLE manual_up_rekaman ADD CONSTRAINT manual_up_rekaman_versi_ditinjau_fkey
 FOREIGN KEY(id,versi_ditinjau_id) REFERENCES manual_up_versi(rekaman_id,id) ON DELETE RESTRICT;
CREATE TABLE manual_up_tinjauan (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 versi_id uuid NOT NULL UNIQUE REFERENCES manual_up_versi(id) ON DELETE RESTRICT,
 keputusan varchar(16) NOT NULL CHECK(keputusan IN('VERIFIED','REJECTED')),
 catatan text NOT NULL CHECK(length(btrim(catatan))>0),
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz(6) NOT NULL DEFAULT now()
);
CREATE TABLE manual_up_tindakan (
 id_permintaan uuid PRIMARY KEY,
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 hash_permintaan char(64) NOT NULL,
 rekaman_id uuid NOT NULL REFERENCES manual_up_rekaman(id) ON DELETE RESTRICT,
 versi_id uuid NOT NULL REFERENCES manual_up_versi(id) ON DELETE RESTRICT,
 hasil jsonb NOT NULL,
 dicatat_pada timestamptz(6) NOT NULL DEFAULT now()
);
CREATE FUNCTION manual_up_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Manual UP history is immutable'; END $$;
CREATE TRIGGER manual_up_versi_immutable BEFORE UPDATE OR DELETE ON manual_up_versi FOR EACH ROW EXECUTE FUNCTION manual_up_immutable();
CREATE TRIGGER manual_up_tinjauan_immutable BEFORE UPDATE OR DELETE ON manual_up_tinjauan FOR EACH ROW EXECUTE FUNCTION manual_up_immutable();
CREATE TRIGGER manual_up_tindakan_immutable BEFORE UPDATE OR DELETE ON manual_up_tindakan FOR EACH ROW EXECUTE FUNCTION manual_up_immutable();

CREATE FUNCTION manual_up_identity(value text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
 SELECT upper(regexp_replace(COALESCE(value,''),'[[:space:]]','','g'))
$$;

-- Order numbers are not durable transaction IDs. A matching number is a
-- reconciliation candidate, not proof of duplication. Candidates are withheld
-- from additive manual facts until the source identity is resolved.
CREATE FUNCTION manual_up_conflicts(lab uuid, payload jsonb, own_id uuid)
RETURNS TABLE(source_kind text, source_id text, reason text) LANGUAGE sql STABLE AS $$
 SELECT 'SPARTA'::text,p.id::text,
 CASE WHEN manual_up_identity(payload->>'certificateNumber')<>'' AND manual_up_identity(p.nomor_sertifikat_sumber)=manual_up_identity(payload->>'certificateNumber')
 THEN 'Nomor sertifikat ditemukan pada SPARTA; perlu rekonsiliasi.' ELSE 'Nomor order ditemukan pada SPARTA; belum membuktikan transaksi yang sama.' END
 FROM sparta_permohonan_aktif p
 WHERE p.laboratorium_id=lab AND p.jenis_layanan='uji_profisiensi' AND NOT p.dihapus_di_sumber
 AND ((manual_up_identity(payload->>'orderNumber')<>'' AND manual_up_identity(p.nomor_pesanan)=manual_up_identity(payload->>'orderNumber'))
 OR (manual_up_identity(payload->>'certificateNumber')<>'' AND manual_up_identity(p.nomor_sertifikat_sumber)=manual_up_identity(payload->>'certificateNumber')))
 UNION ALL
 SELECT 'MANUAL_UP',r.id::text,'Identitas order atau sertifikat ditemukan pada rekaman manual yang telah ditinjau.'
 FROM manual_up_rekaman r JOIN manual_up_versi v ON v.id=r.versi_ditinjau_id
 WHERE r.laboratorium_id=lab AND r.id<>own_id AND NOT COALESCE((v.data->>'withdrawn')::boolean,false)
 AND ((manual_up_identity(payload->>'orderNumber')<>'' AND manual_up_identity(v.data->>'orderNumber')=manual_up_identity(payload->>'orderNumber'))
 OR (manual_up_identity(payload->>'certificateNumber')<>'' AND manual_up_identity(v.data->>'certificateNumber')=manual_up_identity(payload->>'certificateNumber')))
$$;

-- This is a separate reviewed-manual contribution, never an official SPARTA
-- certificate/PNBP projection. Corrective drafts do not remove the last reviewed
-- version. A later source match suppresses addition while keeping its evidence.
CREATE VIEW manual_up_service_facts AS
SELECT r.id::text AS id,r.laboratorium_id AS lab,l.kode AS lab_code,l.kode_direktorat,
 v.id AS version_id,r.kunci_sumber AS source_key,(v.data->>'sourceYear')::integer AS source_year,
 'uji_profisiensi'::text AS service_kind,COALESCE(v.data->>'scheme','') AS scheme,
 NULLIF(v.data->>'registeredAt','')::date AS registered_on,
 NULLIF(v.data->>'authorizedAt','')::date AS authorized_on,
 NULLIF(v.data->>'orderNumber','') AS order_no,NULLIF(v.data->>'certificateNumber','') AS certificate_no,
 COALESCE(v.data->>'customer','') AS customer,COALESCE(v.data->>'customerKind','UNKNOWN') AS customer_kind,
 NULLIF(v.data->>'billedRupiah','')::bigint AS billed_rupiah,
 NULLIF(v.data->>'paidAt','')::date AS paid_on,
 v.data->>'sourceReference' AS source_reference,COALESCE(v.data->>'sourceUrl','') AS source_url,
 x.dicatat_pada AS reviewed_at,'MANUAL_UP'::text AS source
FROM manual_up_rekaman r JOIN manual_up_versi v ON v.id=r.versi_ditinjau_id
JOIN manual_up_tinjauan x ON x.versi_id=v.id AND x.keputusan='VERIFIED'
JOIN laboratorium l ON l.id=r.laboratorium_id
WHERE l.aktif AND l.kode IN('SNSU-KIMIA','SNSU-BIOLOGI')
AND NOT COALESCE((v.data->>'withdrawn')::boolean,false)
AND NOT EXISTS(SELECT 1 FROM manual_up_conflicts(r.laboratorium_id,v.data,r.id));
