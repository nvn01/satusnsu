-- Role definition only. Generic identities and their exact laboratory
-- memberships are provisioned separately, never by schema/data migration.
INSERT INTO peran(id,kode,nama,deskripsi)
VALUES(gen_random_uuid(),'up_pic','PIC Uji Profisiensi Laboratorium',
 'Mencatat dan mengoreksi transaksi UP pada keanggotaan aktif Lab Kimia atau Biologi. Tidak mengesahkan versinya sendiri atau memberi akses operasional Sistu.')
ON CONFLICT(kode) DO NOTHING;
