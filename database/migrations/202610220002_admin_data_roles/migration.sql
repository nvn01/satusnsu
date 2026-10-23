-- Capabilities only. Existing administrators, directors and PICs receive no implicit grant.
-- Account creation and grant activation require a separate, explicit operation.
INSERT INTO peran(kode,nama,deskripsi) VALUES
 ('admin_data_manager','Admin Data','Memeriksa backup SPARTA dan diagnosis operasional; tanpa hak edit data bisnis, publikasi sumber atau pemulihan produksi otomatis'),
 ('admin_data_technical','Admin Teknis Data','Akses teknis tambahan pada ruang Admin Data; tindakan pemulihan tetap memerlukan kemampuan dan prosedur teruji yang eksplisit');
