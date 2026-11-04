-- Internal evidence is immutable and separate from imported source files.
-- No business records or access grants are seeded by this migration.
CREATE TABLE akip_berkas (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 cakupan varchar(8) NOT NULL CHECK(cakupan IN ('MRB','TK','SNSU')),
 tahun integer NOT NULL CHECK(tahun BETWEEN 2000 AND 2100),
 judul varchar(240) NOT NULL CHECK(length(btrim(judul))>0),
 nama_berkas varchar(180) NOT NULL,
 jenis_media varchar(150) NOT NULL,
 checksum_sha256 char(64) NOT NULL,
 ukuran_bita integer NOT NULL CHECK(ukuran_bita>0 AND ukuran_bita<=8388608),
 isi bytea NOT NULL CHECK(octet_length(isi)>0 AND octet_length(isi)<=8388608),
 aktor_id uuid NOT NULL REFERENCES pengguna(id) ON DELETE RESTRICT,
 dicatat_pada timestamptz NOT NULL DEFAULT now(),
 CHECK(octet_length(isi)=ukuran_bita),
 UNIQUE(cakupan,tahun,checksum_sha256)
);
CREATE INDEX akip_berkas_filter_idx ON akip_berkas(tahun,cakupan,dicatat_pada DESC,id);
CREATE TRIGGER akip_berkas_immutable BEFORE UPDATE OR DELETE ON akip_berkas FOR EACH ROW EXECUTE FUNCTION akip_immutable();
-- Explicit submission reuses the append-only akip_tindakan ledger (SUBMIT).
CREATE INDEX akip_tindakan_versi_idx ON akip_tindakan(versi_id,jenis);
