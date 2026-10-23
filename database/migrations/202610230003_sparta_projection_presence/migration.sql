-- Stable canonical identities survive rollback. Read views omit rows which did
-- not exist in the selected snapshot, without pretending they were source-deleted.
ALTER TABLE permohonan_layanan ADD COLUMN ada_di_snapshot boolean NOT NULL DEFAULT true;
ALTER TABLE katalog_layanan ADD COLUMN ada_di_snapshot boolean NOT NULL DEFAULT true;
ALTER TABLE aktivitas_layanan ADD COLUMN ada_di_snapshot boolean NOT NULL DEFAULT true;
ALTER TABLE pihak_layanan ADD COLUMN ada_di_snapshot boolean NOT NULL DEFAULT true;
ALTER TABLE rincian_layanan ADD COLUMN ada_di_snapshot boolean NOT NULL DEFAULT true;
CREATE VIEW sparta_permohonan_aktif AS SELECT * FROM permohonan_layanan WHERE sumber<>'SPARTA' OR ada_di_snapshot;
CREATE VIEW sparta_katalog_aktif AS SELECT * FROM katalog_layanan WHERE sumber<>'SPARTA' OR ada_di_snapshot;
CREATE VIEW sparta_aktivitas_aktif AS SELECT * FROM aktivitas_layanan WHERE sumber<>'SPARTA' OR ada_di_snapshot;
CREATE VIEW sparta_pihak_aktif AS SELECT * FROM pihak_layanan WHERE sumber<>'SPARTA' OR ada_di_snapshot;
CREATE VIEW sparta_rincian_aktif AS SELECT * FROM rincian_layanan WHERE sumber<>'SPARTA' OR ada_di_snapshot;
