-- Role definitions only: no accounts, grants or official metric values created.
INSERT INTO peran (id,kode,nama,deskripsi)
VALUES
 (gen_random_uuid(),'akip_operator','Pengelola Data AKIP','Mengimpor dan menyiapkan draf data kinerja SNSU.'),
 (gen_random_uuid(),'akip_reviewer','Reviewer AKIP','Meninjau dan menerbitkan capaian yang definisi, periode serta buktinya sudah dikonfirmasi.')
ON CONFLICT(kode) DO NOTHING;
