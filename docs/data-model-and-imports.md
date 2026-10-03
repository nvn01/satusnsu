# Model data lintas sumber

Data layanan disimpan menurut **arti datanya**, bukan nama aplikasi atau bentuk Excel. `batch_impor` dan `baris_impor` menyimpan berkas, lembar, baris, serta kolom asli. Data yang dipakai lintas sumber dipetakan ke entitas umum. Satu berkas dapat menambah informasi pada entitas yang sudah ada; berkas kedua tidak otomatis berarti tabel fakta kedua.

## Cakupan SPARTA 3 Oktober 2026

Impor lengkap menggantikan cakupan sembilan tabel pada impor awal di bawah. Snapshot MariaDB lokal mempunyai 95 tabel dan 145.725 baris. Sebanyak 83 tabel/143.159 baris dipertahankan di batch dump yang sama. `cakupan_impor` mencatat semua 95 tabel, termasuk tabel kosong, kolom asli, kolom yang diambil, dan pengecualian. Dua belas tabel akun, cadangan, template, dan legacy tidak dipindahkan. Kolom sandi, rekening bank, dan metadata login sumber dikecualikan dari tabel operasional yang diambil. Data mentah tidak berarti seluruh relasi atau indikator sudah tervalidasi.

Seluruh 78 kolom pendaftaran kalibrasi tersimpan pada baris asal. Tanggal mulai/selesai pengukuran, laporan, verifikasi, keluar lab, dan pembatalan juga dipetakan ke kolom tanggal umum; tanggal yang tidak valid tetap ada dalam teks asal dan tidak diberi nilai buatan. Dimensi laboratorium mencakup sepuluh lab pada daftar SNSU 2026. Alias `pr` berarti Fotometri dan Radiometri, `radiasipengion` tetap terpisah; `metkim`/`kimia` mengarah ke Kimia, dan `waktu&frekuensi`/`tf` mengarah ke Waktu dan Frekuensi. Satu pendaftaran tanpa bidang tetap tidak terpetakan. Penambahan dimensi lab tidak membuat aplikasi atau hak login baru.

`permohonan_layanan` mencakup 21.088 pendaftaran kalibrasi, 29 pesanan bahan acuan, 484 pendaftaran uji profisiensi, dan 32 pendaftaran pelatihan. ID sumber layanan baru memakai awalan jenis layanan agar ID numerik antar-tabel tidak berbenturan; `tabel_sumber` mengidentifikasi tabel asal. `tahun_sumber` pada uji profisiensi berasal dari tahun asli, bukan tanggal 1 Januari yang dibuat-buat. Lab bahan acuan diturunkan dari seluruh katalog bahan acuan yang pada snapshot ini berkode Kimia. Pendaftaran pelatihan dihubungkan melalui kode kursus yang unik; tahun dan bidangnya mengikuti katalog tersebut. Kursus lintas bidang tetap tidak dipaksa menjadi satu lab.

`katalog_layanan` memuat katalog kalibrasi, bahan acuan, skema uji profisiensi, dan kursus. `pihak_layanan` menampung 2.077 pelanggan/personel sumber serta 381 identitas peserta uji profisiensi, terpisah dari akun aplikasi. Identitas dua tabel tidak digabung hanya berdasarkan nama/email. `rincian_layanan` menampung 351 rincian pesanan, peserta pelatihan, parameter skema, dan jadwal kursus; satu rincian bukan pendaftaran baru. Dua puluh tiga tagihan bahan acuan menjadi kejadian tagihan yang tertaut ke pesanan bahan acuan, bukan tambahan realisasi PNBP resmi.

Lima rincian bahan acuan tidak mempunyai pesanan induk dalam snapshot. Relasi 159 rincian pendaftaran uji profisiensi belum dapat disahkan: kecocokan angka ID saja tidak cukup, sehingga `permohonan_id` tetap kosong dan `status_kaitan='unverified'`. Produk bahan acuan hanya ditautkan bila nomor seri cocok ke tepat satu produk. Jawaban survei, profil lab, hierarki tarif, komunikasi, dan tabel historis lainnya tersimpan sebagai sumber lengkap untuk pemetaan berikutnya; skor kepuasan dan indikator yang belum mempunyai definisi tidak dipublikasikan otomatis.

Adapter ekspor berada di workspace riset `job`; CSV privat ditransfer langsung ke Oracle. [`20261003_complete_services.sql`](../database/imports/20261003_complete_services.sql) memeriksa jumlah per tabel, melarang kolom akun sumber, dan memastikan semua nilai impor lama tetap sama sebelum memperluas baris asal. Impor ulang tidak menambah duplikat. Migrasi skema dan pengayaan dimensi merupakan dua migrasi terpisah. Snapshot lengkap tidak mengubah 12.082 sertifikat yang sudah dipublikasikan atau mengesahkan 578 sertifikat tambahan secara otomatis. Waktu pengambilan snapshot adalah 3 Oktober; tanggal cutoff isi sumber tetap belum diketahui.

## Fakta sertifikat dan layanan

`fakta_sertifikat` berisi **satu baris per nomor sertifikat yang sudah dipublikasikan dari impor workbook**. Nomor order, bidang pengukuran, tanggal pengesahan, dan harga yang tersedia adalah fakta analitik dari baris sumber terpilih. `id_detail_sumber` pada ekspor September ternyata berisi ID **pendaftaran utama** SPARTA, meski kolom Excel berjudul "ID Pendaftarankalibrasi Detil". Tanggal pendaftaran (`tanggal_daftar`) berbeda dari tanggal diterima UPK (`tanggal_terima_upk`); jangan saling mengisi. `tanggal_data_sumber`, `batch_impor_id`, dan `baris_impor_id` menunjuk snapshot dan baris yang menjadi dasar utama. Semua baris lain dapat menunjuk nomor sertifikat yang sama melalui `baris_impor.jenis_entitas_tujuan = 'CertificateFact'` dan `entitas_tujuan_id = nomor sertifikat`.

`permohonan_layanan` menyimpan satu pendaftaran per `(sumber, id_sumber)`, termasuk yang belum memiliki sertifikat. Nomor order bukan kunci unik: 13 kelompok nomor berulang ditemukan pada dump. `aktivitas_layanan` menyimpan penugasan, tagihan, perubahan target, dan revisi sebagai kejadian tersendiri; baris tanpa induk yang cocok diberi `status_kaitan='unmatched'`, bukan dipaksa terhubung. `katalog_layanan` adalah jenis layanan dari sumber, bukan aset milik lab atau tagihan historis. `fakta_sertifikat` tetap menjadi proyeksi sertifikat yang dipakai dasbor; nomor sertifikat di pendaftaran adalah nilai sumber untuk rekonsiliasi, bukan hitungan tambahan.

`rincian_pnbp_sumber` menahan teks kode PNBP yang kadang berisi beberapa kode dan jumlah, bukan satu kode `VARCHAR(64)` yang dapat diverifikasi sebagai dimensi tarif. Nilai rupiah tagihan tetap di kejadian tagihan dan tidak diberi label realisasi PNBP resmi.

Grafik `/api/analytics/service-activity` kini membaca `aktivitas_layanan`, memakai ID pendaftaran sumber untuk hubungan kejadian, dan menghitung hanya kejadian yang terkait sertifikat 2026 terbit sebelum cutoff publikasi workbook. Baris aktivitas dari workbook tetap di `baris_impor` sebagai jejak asal; tabel proyeksi `service_activity_facts` yang berpotensi menggandakan kejadian dihapus setelah API baru tervalidasi di Oracle. Nama berkas dump adalah identitas snapshot, bukan bukti tanggal lengkap isi SPARTA; batas grafik berasal dari snapshot sertifikat yang sudah dipublikasikan.

Dump SQL `db_sparta_230926.sql` mempunyai 12 tabel pada shortlist awal. Impor awal menggunakan sembilan tabel: tujuh tabel transaksi/kejadian, katalog alat layanan, dan nama petugas terpilih dari `tb_customer`. `tb_subbidang` dipakai untuk memeriksa kode bidang, tanpa disalin sebagai tabel tujuan. Dua tabel survei ditunda: nomor ordernya belum cocok dengan pendaftaran dan hanya 10 definisi pertanyaan tersedia untuk jawaban p1–p19. Akun, sandi, rekening, HTML katalog yang rusak, tabel cadangan, dan data agregat turunan tidak dipindahkan. Baris sumber yang ditandai terhapus dipertahankan sebagai provenance tetapi dikeluarkan dari agregasi aktif.

Dump memiliki 12.660 nomor sertifikat unik, sedangkan proyeksi workbook yang sudah diterbitkan mempunyai 12.082. Selisih 578 tidak boleh otomatis menambah angka dasbor sebelum aturan cutoff, penghapusan sumber, dan perbedaan cakupan 2020/2026 disepakati. Endpoint `/api/analytics/registrations` menghitung pendaftaran dari dump menurut tanggal daftar; endpoint `/api/analytics/registrations/records` membuka baris pembentuknya. Keduanya berbeda grain dan periode dari `/api/certificates/*`.

Workbook historis `2020_sd_2026_Analisis_rekap_Sertifikat_Jul31_min.xlsx`, lembar `Olahan`, memuat **11.703** baris sertifikat: 2020–2025 sebanyak **10.307** dan 2026 sampai 31 Juli sebanyak **1.396**. Semua 1.396 nomor sertifikat 2026 itu juga ada di ekspor 18 September 2026; ekspor September mempunyai 379 nomor tambahan. Karena itu, mengimpor keduanya tanpa pencocokan akan menggandakan hitungan 2026. Kunci pencocokan yang teramati: nomor sertifikat; nomor order cocok pada seluruh irisan. Nama pemilik berbeda pada 970 pasangan, sehingga tidak boleh digabung berdasarkan nama atau ditimpa otomatis. Kode `No. Registrasi` pada workbook historis cocok dengan `No. Registrasi` di ekspor September untuk seluruh irisan. ID yang oleh ekspor September dinamai `ID Pendaftarankalibrasi Detil` cocok dengan ID pendaftaran utama pada dump SQL, bukan primary key tabel detail.

Pemetaan parameter baru dari `Olahan`:

| Kolom sumber | Kolom umum | Catatan |
| --- | --- | --- |
| Jenis Pelanggan | `kode_relasi_pelanggan` | Simpan kode E/IL/AL; bukan status pesanan. |
| Lab SNSU | `nama_lab_pemohon` | Hanya terisi untuk sebagian layanan internal/antar-lab. Bukan otomatis pemilik pesanan. |
| Kota Pemilik | `kota_pemilik` | Teks sumber; normalisasi kota terpisah bila dibutuhkan. |
| Status (huruf) | `kode_kategori_pemilik` | Kategori pemilik PP/PD/BN/BD/TN/TS/SW, bukan status sertifikat. |
| Nama K/L/D; Singkatan K/L/D | `nama_instansi_pemerintah`; `singkatan_instansi_pemerintah` | Opsional; jangan membuat organisasi pelanggan kedua. |
| Kode LK | `kode_lab_kalibrasi` | Nilai seperti `Alasan: Bukan lab kalibrasi` tidak boleh diperlakukan sebagai kode LK yang sah. Nilai asli tetap di `baris_impor`. |
| Direktorat; Bidang SNSU | `kode_direktorat`; `bidang_pengukuran` | Bidang sumber tidak otomatis menjadi satu dari lima aplikasi lab awal. |
| Tgl diterima UPK | `tanggal_terima_upk` | Berbeda dari tanggal pendaftaran. |
| Harga estimasi; Harga tagihan | `harga_estimasi_rupiah`; `harga_tagihan_rupiah` | Sudah ada; jangan menjumlahkan sebagai realisasi PNBP tanpa definisi. |

`Bulan_Sertifikat`, `TW`, dan kolom harga berbentuk rumus adalah turunan. Hitung kembali dari tanggal dan nilai asli; jangan simpan sebagai parameter fakta baru. Nilai teks atau formula yang tidak dapat divalidasi tetap di baris impor. Untuk sertifikat yang tumpang tindih, snapshot September menjadi baris utama bila lebih baru; atribut yang hanya ada pada workbook historis boleh melengkapi kolom kosong setelah validasi. Simpan kedua baris asal dan aturan pemilihannya. Jangan menimpa nama pemilik yang konflik secara otomatis.

## Rekap capaian MRB

Workbook `REKAP CAPAIAN SNSU MRB_awal.xlsx` mencampur data kegiatan, daftar aset, target, rumus, pivot, dan grafik. Penyimpanannya mengikuti butir kerja, bukan nama lembar:

| Sumber | Entitas/parameter |
| --- | --- |
| `CMC Submission` | `kemampuan_cmc`: judul/ID dan status yang sudah ada; tambah `diajukan_pada`, `tahun_pengajuan`, dan `teks_status_eksternal`. Nilai yang hanya berupa tahun masuk `tahun_pengajuan`, tanpa membuat tanggal 1 Januari. Status teks sumber tidak disamakan dengan status persetujuan internal. |
| `KTI`, `Panduan SNSU` | `publikasi_pengetahuan`: tambah `teks_penulis` dan `teks_kemajuan`; jenis publikasi tetap dibedakan. |
| `Pengembangan`, `ILC`, kebutuhan stakeholder, dukungan SNI, daftar risiko `SPIP MR`, rencana rekalibrasi/pemeliharaan | `catatan_portal` dengan kategori yang sesuai, `tahun_pelaporan`, `bidang_pengukuran`, `penanggung_jawab`, `teks_kemajuan`, serta `metadata` untuk detail yang bentuknya belum stabil. Tautkan asalnya dengan `baris_impor`. Rencana rekalibrasi bukan peristiwa `kalibrasi_alat` yang sudah terlaksana. |
| Daftar peralatan pada `Rekal` | `alat_laboratorium` hanya setelah identitas alat dan laboratorium diverifikasi; interval kalibrasi (tahun) masuk `interval_kalibrasi_tahun`. Sel matriks anggaran tahunan bukan alat baru. |
| `PNBP Per Lab`, `Rekap PNBP`, `Sertifikat`, `Rekap Rincian sertifikat`, `SDM` | Angka agregat/target masuk `publikasi_metrik_portal` setelah definisi indikator, periode, satuan, dimensi lab, dan dasar perhitungan disepakati. Jangan masukkan angka agregat sebagai order, sertifikat, tagihan, atau pegawai individual. |
| `PIVOT`, `Rekap1–7`, dashboard/grafik, lembar kosong | Hasil olahan atau tampilan; bukan sumber fakta baru. |

`catatan_portal.metadata` menahan detail sumber yang belum stabil, misalnya artefak dan negara mitra ILC, atau penyebab dan pengendalian risiko. Kolom penting yang sudah berulang di sumber dibuat eksplisit. Bila kemudian fitur khusus memerlukan kendala dan relasi yang kuat, pecah kategori itu menjadi entitas sendiri melalui migrasi baru; jangan membuat satu tabel per lembar Excel sejak awal.

API `/api/certificates/history` dan `/api/certificates/records` membaca `fakta_sertifikat`, memerlukan login, dan membatasi aplikasi Lab Massa ke `bidang_pengukuran = 'massa'`. View warisan `sparta_certificate_facts` hanya kompatibilitas untuk query lama; tidak menyimpan salinan data. Grafik riwayat membuka baris sertifikat yang membentuk batang tahun tersebut.

Impor workbook historis menyimpan 11.703 baris asal, tetapi hanya menambah 10.307 fakta baru karena 1.396 nomor sertifikat 2026 sudah ada pada snapshot September. Baris September tetap menjadi dasar utama untuk nomor yang beririsan; workbook historis hanya mengisi atribut yang belum ada. Hasil yang diharapkan: 12.082 nomor sertifikat unik untuk 2020–2026, dengan 1.775 pada 2026 dan 488 bidang Massa pada 2026. Workbook capaian MRB menyimpan 732 baris tidak kosong beserta posisi sel dan rumus sebagai jejak sumber. Baris pivot, target, dan rumus belum diubah menjadi transaksi maupun indikator terbit.

Skrip persiapan SQL dan berkas hasilnya disimpan di `C:\Project\job\work\mrb-workbook-analysis`, di luar repositori. Identitas batch dibentuk dari SHA-256 berkas; impor ulang tidak menambah baris atau sertifikat. Migrasi skema `202609260001` mendahului migrasi pengayaan data lama `202609260002`, kemudian kedua impor dijalankan. Format atau isi workbook berikutnya harus diperiksa ulang sebelum memakai skrip ini.
