-- Source identity rules bind to existing canonical catalogues. PIC mappings
-- remain authoritative and are never rewritten by source publication.
BEGIN;
CREATE TABLE sparta_aturan_katalog_massa (
 source_key varchar(32) PRIMARY KEY,
 source_name text NOT NULL,
 canonical_source_key varchar(128) NOT NULL,
 canonical_source_name text NOT NULL,
 evidence text NOT NULL
);

CREATE FUNCTION sparta_massa_catalogue(source_key text, source_name text) RETURNS uuid
LANGUAGE sql STABLE AS $$
 SELECT k.id FROM sparta_aturan_katalog_massa rule
 JOIN katalog_layanan k ON k.sumber='SPARTA' AND k.tabel_sumber='tb_alat_order'
  AND k.id_sumber=rule.canonical_source_key AND k.nama=rule.canonical_source_name
 JOIN laboratorium l ON l.id=k.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
 WHERE rule.source_key=$1 AND rule.source_name=$2
$$;

CREATE FUNCTION sparta_project_parameters(publication uuid) RETURNS integer LANGUAGE plpgsql AS $$
DECLARE source_batch uuid; observed timestamptz; projected integer;
BEGIN
 SELECT v2_batch_id,created_at INTO source_batch,observed FROM sparta_publikasi WHERE id=publication;
 -- Old extraction profiles remain restorable without manufacturing evidence.
 IF source_batch IS NULL OR NOT EXISTS(SELECT 1 FROM baris_impor WHERE batch_impor_id=source_batch
  AND lembar_sumber='alat' AND NULLIF(btrim(data_mentah->>'nama'),'') IS NOT NULL) THEN RETURN 0; END IF;
 IF EXISTS(SELECT 1 FROM baris_impor WHERE batch_impor_id=source_batch
  AND lembar_sumber IN('alat','kalibrasi_parameter','tarif_v4','tarif_v3','tarif_v2','tarif_v1','alat_tarif_v4')
  GROUP BY lembar_sumber,id_sumber_teks HAVING id_sumber_teks IS NULL OR count(*)>1) THEN
  RAISE EXCEPTION 'Parameter source identities are missing or ambiguous';
 END IF;
 CREATE TEMP TABLE massa_parameter_orders ON COMMIT DROP AS
 SELECT b.permohonan_id,b.source_key,r.data_mentah->>'alat_id' instrument_key,
  a.data_mentah->>'nama' instrument_name,
  sparta_massa_catalogue(r.data_mentah->>'alat_id',a.data_mentah->>'nama') catalogue_id
 FROM sparta_proyeksi_order b JOIN permohonan_layanan p ON p.id=b.permohonan_id
 JOIN laboratorium l ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
 JOIN baris_impor r ON r.id=b.source_row_id AND r.batch_impor_id=source_batch AND r.lembar_sumber='kalibrasi'
 LEFT JOIN baris_impor a ON a.batch_impor_id=source_batch AND a.lembar_sumber='alat' AND a.id_sumber_teks=r.data_mentah->>'alat_id'
 WHERE b.publication_id=publication AND p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi';
 -- A renamed/unknown source item stays unmapped. Old numeric IDs never decide
 -- the identity of a new catalogue. Canonical requests and history stay intact.
 UPDATE permohonan_layanan p SET katalog_layanan_id=u.catalogue_id,
  nama_alat=COALESCE(NULLIF(btrim(p.nama_alat),''),NULLIF(btrim(u.instrument_name),'')),diperbarui_pada=observed
 FROM massa_parameter_orders u WHERE p.id=u.permohonan_id AND
  (p.katalog_layanan_id,p.nama_alat) IS DISTINCT FROM
  (u.catalogue_id,COALESCE(NULLIF(btrim(p.nama_alat),''),NULLIF(btrim(u.instrument_name),'')));
 UPDATE rincian_layanan d SET ada_di_snapshot=false FROM permohonan_layanan p JOIN laboratorium l
  ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA'
 WHERE d.permohonan_id=p.id AND d.sumber='SPARTA' AND d.tabel_sumber='kalibrasi_parameter';

 INSERT INTO rincian_layanan(id,sumber,tabel_sumber,id_sumber,jenis,id_induk_sumber,permohonan_id,
  katalog_layanan_id,nama,parameter,jumlah,harga_rupiah,subtotal_rupiah,status_kaitan,batch_impor_id,baris_impor_id,ada_di_snapshot)
 SELECT md5('SPARTA:kalibrasi_parameter:'||r.id_sumber_teks)::uuid,'SPARTA','kalibrasi_parameter',r.id_sumber_teks,
  'parameter_kalibrasi',u.source_key,u.permohonan_id,u.catalogue_id,t.data_mentah->>'nama',
  NULLIF(concat_ws(' / ',NULLIF(t1.data_mentah->>'nama',''),NULLIF(t2.data_mentah->>'nama',''),
   NULLIF(t3.data_mentah->>'nama',''),NULLIF(t.data_mentah->>'nama','')),''),
  CASE WHEN r.data_mentah->>'qty' ~ '^[0-9]+$' THEN (r.data_mentah->>'qty')::numeric END,
  CASE WHEN r.data_mentah->>'harga' ~ '^[0-9]+$' THEN (r.data_mentah->>'harga')::bigint END,
  CASE WHEN r.data_mentah->>'total' ~ '^[0-9]+$' THEN (r.data_mentah->>'total')::bigint END,
  CASE WHEN t.id IS NULL THEN 'TARIFF_MISSING'
   WHEN NOT EXISTS(SELECT 1 FROM baris_impor rel WHERE rel.batch_impor_id=source_batch AND rel.lembar_sumber='alat_tarif_v4'
    AND rel.data_mentah->>'alat_id'=u.instrument_key AND rel.data_mentah->>'tarif_v4_id'=r.data_mentah->>'tarif_v4_id') THEN 'TARIFF_CONFLICT'
   WHEN u.catalogue_id IS NULL THEN 'UNMAPPED_CATALOGUE' ELSE 'MATCHED' END,
  source_batch,r.id,true
 FROM baris_impor r JOIN massa_parameter_orders u ON u.source_key=r.data_mentah->>'kalibrasi_id'
 LEFT JOIN baris_impor t ON t.batch_impor_id=source_batch AND t.lembar_sumber='tarif_v4' AND t.id_sumber_teks=r.data_mentah->>'tarif_v4_id'
 LEFT JOIN baris_impor t3 ON t3.batch_impor_id=source_batch AND t3.lembar_sumber='tarif_v3' AND t3.id_sumber_teks=t.data_mentah->>'tarif_v3_id'
 LEFT JOIN baris_impor t2 ON t2.batch_impor_id=source_batch AND t2.lembar_sumber='tarif_v2' AND t2.id_sumber_teks=t3.data_mentah->>'tarif_v2_id'
 LEFT JOIN baris_impor t1 ON t1.batch_impor_id=source_batch AND t1.lembar_sumber='tarif_v1' AND t1.id_sumber_teks=t2.data_mentah->>'tarif_v1_id'
 WHERE r.batch_impor_id=source_batch AND r.lembar_sumber='kalibrasi_parameter'
 ON CONFLICT(id) DO UPDATE SET id_induk_sumber=EXCLUDED.id_induk_sumber,permohonan_id=EXCLUDED.permohonan_id,
  katalog_layanan_id=EXCLUDED.katalog_layanan_id,nama=EXCLUDED.nama,parameter=EXCLUDED.parameter,
  jumlah=EXCLUDED.jumlah,harga_rupiah=EXCLUDED.harga_rupiah,subtotal_rupiah=EXCLUDED.subtotal_rupiah,
  status_kaitan=EXCLUDED.status_kaitan,batch_impor_id=EXCLUDED.batch_impor_id,baris_impor_id=EXCLUDED.baris_impor_id,ada_di_snapshot=true;
 GET DIAGNOSTICS projected=ROW_COUNT;
 DROP TABLE massa_parameter_orders;
 RETURN projected;
END $$;
COMMIT;
