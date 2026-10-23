-- Definitions only. No account or grant is created implicitly.
INSERT INTO peran(kode,nama,deskripsi) VALUES
 ('admin_sparta_publish','Penerapan sumber SPARTA','Tambahan eksplisit untuk Admin Data; penerapan candidate tervalidasi'),
 ('admin_sparta_rollback','Pemulihan sumber SPARTA','Tambahan eksplisit untuk Admin Data; rollback versi sumber dengan pemeriksaan dependensi'),
 ('admin_data_maintenance','Pemeliharaan Admin Data','Tambahan eksplisit untuk tindakan teknis terbatas; bukan shell atau akses data bisnis')
ON CONFLICT(kode) DO NOTHING;
