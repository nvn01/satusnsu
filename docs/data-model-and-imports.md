# Model data lintas sumber

Data layanan disimpan menurut **arti datanya**, bukan nama aplikasi atau bentuk Excel. `import_batches` dan `import_rows` menyimpan berkas, lembar, baris, serta kolom asli. Data yang dipakai lintas sumber dipetakan ke entitas umum. Satu berkas dapat menambah informasi pada entitas yang sudah ada; berkas kedua tidak otomatis berarti tabel fakta kedua.

## Fakta sertifikat dan layanan

`certificate_facts` berisi **satu baris per nomor sertifikat yang sudah dipublikasikan dari impor workbook**. Nomor order, bidang pengukuran, tanggal pengesahan, dan harga yang tersedia adalah fakta analitik dari baris sumber terpilih. `source_detail_id` pada ekspor September ternyata berisi ID **pendaftaran utama** SPARTA, meski kolom Excel berjudul "ID Pendaftarankalibrasi Detil". Tanggal pendaftaran (`registered_on`) berbeda dari tanggal diterima UPK (`received_upk_on`); jangan saling mengisi. `source_as_of`, `import_batch_id`, dan `import_row_id` menunjuk snapshot dan baris yang menjadi dasar utama. Semua baris lain dapat menunjuk nomor sertifikat yang sama melalui `import_rows.target_entity_type = 'CertificateFact'` dan `target_entity_id = nomor sertifikat`.

`permohonan_layanan` menyimpan satu pendaftaran per `(sumber, id_sumber)`, termasuk yang belum memiliki sertifikat. Nomor order bukan kunci unik: 13 kelompok nomor berulang ditemukan pada dump. `aktivitas_layanan` menyimpan penugasan, tagihan, perubahan target, dan revisi sebagai kejadian tersendiri; baris tanpa induk yang cocok diberi `status_kaitan='unmatched'`, bukan dipaksa terhubung. `katalog_layanan` adalah jenis layanan dari sumber, bukan aset milik lab atau tagihan historis. `certificate_facts` tetap menjadi proyeksi sertifikat yang dipakai dasbor; nomor sertifikat di pendaftaran adalah nilai sumber untuk rekonsiliasi, bukan hitungan tambahan.

`rincian_pnbp_sumber` menahan teks kode PNBP yang kadang berisi beberapa kode dan jumlah, bukan satu kode `VARCHAR(64)` yang dapat diverifikasi sebagai dimensi tarif. Nilai rupiah tagihan tetap di kejadian tagihan dan tidak diberi label realisasi PNBP resmi.

Grafik `/api/analytics/service-activity` kini membaca `aktivitas_layanan`, memakai ID pendaftaran sumber untuk hubungan kejadian, dan menghitung hanya kejadian yang terkait sertifikat 2026 terbit sebelum cutoff publikasi workbook. Baris aktivitas dari workbook tetap di `import_rows` sebagai jejak asal; tabel proyeksi `service_activity_facts` yang berpotensi menggandakan kejadian dihapus setelah API baru tervalidasi di Oracle. Nama berkas dump adalah identitas snapshot, bukan bukti tanggal lengkap isi SPARTA; batas grafik berasal dari snapshot sertifikat yang sudah dipublikasikan.

Dump SQL `db_sparta_230926.sql` mempunyai 12 tabel pada shortlist awal. Impor awal menggunakan sembilan tabel: tujuh tabel transaksi/kejadian, katalog alat layanan, dan nama petugas terpilih dari `tb_customer`. `tb_subbidang` dipakai untuk memeriksa kode bidang, tanpa disalin sebagai tabel tujuan. Dua tabel survei ditunda: nomor ordernya belum cocok dengan pendaftaran dan hanya 10 definisi pertanyaan tersedia untuk jawaban p1–p19. Akun, sandi, rekening, HTML katalog yang rusak, tabel cadangan, dan data agregat turunan tidak dipindahkan. Baris sumber yang ditandai terhapus dipertahankan sebagai provenance tetapi dikeluarkan dari agregasi aktif.

Dump memiliki 12.660 nomor sertifikat unik, sedangkan proyeksi workbook yang sudah diterbitkan mempunyai 12.082. Selisih 578 tidak boleh otomatis menambah angka dasbor sebelum aturan cutoff, penghapusan sumber, dan perbedaan cakupan 2020/2026 disepakati. Endpoint `/api/analytics/registrations` menghitung pendaftaran dari dump menurut tanggal daftar; endpoint `/api/analytics/registrations/records` membuka baris pembentuknya. Keduanya berbeda grain dan periode dari `/api/certificates/*`.

Workbook historis `2020_sd_2026_Analisis_rekap_Sertifikat_Jul31_min.xlsx`, lembar `Olahan`, memuat **11.703** baris sertifikat: 2020–2025 sebanyak **10.307** dan 2026 sampai 31 Juli sebanyak **1.396**. Semua 1.396 nomor sertifikat 2026 itu juga ada di ekspor 18 September 2026; ekspor September mempunyai 379 nomor tambahan. Karena itu, mengimpor keduanya tanpa pencocokan akan menggandakan hitungan 2026. Kunci pencocokan yang teramati: nomor sertifikat; nomor order cocok pada seluruh irisan. Nama pemilik berbeda pada 970 pasangan, sehingga tidak boleh digabung berdasarkan nama atau ditimpa otomatis. Kode `No. Registrasi` pada workbook historis cocok dengan `No. Registrasi` di ekspor September untuk seluruh irisan. ID yang oleh ekspor September dinamai `ID Pendaftarankalibrasi Detil` cocok dengan ID pendaftaran utama pada dump SQL, bukan primary key tabel detail.

Pemetaan parameter baru dari `Olahan`:

| Kolom sumber | Kolom umum | Catatan |
| --- | --- | --- |
| Jenis Pelanggan | `customer_relation_code` | Simpan kode E/IL/AL; bukan status pesanan. |
| Lab SNSU | `requesting_lab_name` | Hanya terisi untuk sebagian layanan internal/antar-lab. Bukan otomatis pemilik pesanan. |
| Kota Pemilik | `customer_owner_city` | Teks sumber; normalisasi kota terpisah bila dibutuhkan. |
| Status (huruf) | `owner_category_code` | Kategori pemilik PP/PD/BN/BD/TN/TS/SW, bukan status sertifikat. |
| Nama K/L/D; Singkatan K/L/D | `government_agency_name`; `government_agency_abbreviation` | Opsional; jangan membuat organisasi pelanggan kedua. |
| Kode LK | `calibration_lab_code` | Nilai seperti `Alasan: Bukan lab kalibrasi` tidak boleh diperlakukan sebagai kode LK yang sah. Nilai asli tetap di `import_rows`. |
| Direktorat; Bidang SNSU | `directorate_code`; `measurement_field` | Bidang sumber tidak otomatis menjadi satu dari lima aplikasi lab awal. |
| Tgl diterima UPK | `received_upk_on` | Berbeda dari tanggal pendaftaran. |
| Harga estimasi; Harga tagihan | `estimated_price_rupiah`; `billed_price_rupiah` | Sudah ada; jangan menjumlahkan sebagai realisasi PNBP tanpa definisi. |

`Bulan_Sertifikat`, `TW`, dan kolom harga berbentuk rumus adalah turunan. Hitung kembali dari tanggal dan nilai asli; jangan simpan sebagai parameter fakta baru. Nilai teks atau formula yang tidak dapat divalidasi tetap di baris impor. Untuk sertifikat yang tumpang tindih, snapshot September menjadi baris utama bila lebih baru; atribut yang hanya ada pada workbook historis boleh melengkapi kolom kosong setelah validasi. Simpan kedua baris asal dan aturan pemilihannya. Jangan menimpa nama pemilik yang konflik secara otomatis.

## Rekap capaian MRB

Workbook `REKAP CAPAIAN SNSU MRB_awal.xlsx` mencampur data kegiatan, daftar aset, target, rumus, pivot, dan grafik. Penyimpanannya mengikuti butir kerja, bukan nama lembar:

| Sumber | Entitas/parameter |
| --- | --- |
| `CMC Submission` | `cmc_capabilities`: judul/ID dan status yang sudah ada; tambah `submitted_at`, `submission_year`, dan `external_status_text`. Nilai yang hanya berupa tahun masuk `submission_year`, tanpa membuat tanggal 1 Januari. Status teks sumber tidak disamakan dengan status persetujuan internal. |
| `KTI`, `Panduan SNSU` | `knowledge_publications`: tambah `authors_text` dan `progress_text`; jenis publikasi tetap dibedakan. |
| `Pengembangan`, `ILC`, kebutuhan stakeholder, dukungan SNI, daftar risiko `SPIP MR`, rencana rekalibrasi/pemeliharaan | `portal_records` dengan kategori yang sesuai, `reporting_year`, `measurement_field`, `person_in_charge`, `progress_text`, serta `metadata` untuk detail yang bentuknya belum stabil. Tautkan asalnya dengan `import_rows`. Rencana rekalibrasi bukan peristiwa `asset_calibrations` yang sudah terlaksana. |
| Daftar peralatan pada `Rekal` | `lab_assets` hanya setelah identitas alat dan laboratorium diverifikasi; interval kalibrasi (tahun) masuk `calibration_interval_years`. Sel matriks anggaran tahunan bukan alat baru. |
| `PNBP Per Lab`, `Rekap PNBP`, `Sertifikat`, `Rekap Rincian sertifikat`, `SDM` | Angka agregat/target masuk `portal_metric_publications` setelah definisi indikator, periode, satuan, dimensi lab, dan dasar perhitungan disepakati. Jangan masukkan angka agregat sebagai order, sertifikat, tagihan, atau pegawai individual. |
| `PIVOT`, `Rekap1–7`, dashboard/grafik, lembar kosong | Hasil olahan atau tampilan; bukan sumber fakta baru. |

`portal_records.metadata` menahan detail sumber yang belum stabil, misalnya artefak dan negara mitra ILC, atau penyebab dan pengendalian risiko. Kolom penting yang sudah berulang di sumber dibuat eksplisit. Bila kemudian fitur khusus memerlukan kendala dan relasi yang kuat, pecah kategori itu menjadi entitas sendiri melalui migrasi baru; jangan membuat satu tabel per lembar Excel sejak awal.

Rute dan API 2026 lama masih dapat membaca view kompatibilitas `sparta_certificate_facts`; view ini membaca `certificate_facts`, bukan salinan data. API `/api/certificates/history` dan `/api/certificates/records` membaca tabel umum, memerlukan login, dan membatasi aplikasi Lab Massa ke `measurement_field = 'massa'`. Grafik riwayat membuka baris sertifikat yang membentuk batang tahun tersebut.

Impor workbook historis menyimpan 11.703 baris asal, tetapi hanya menambah 10.307 fakta baru karena 1.396 nomor sertifikat 2026 sudah ada pada snapshot September. Baris September tetap menjadi dasar utama untuk nomor yang beririsan; workbook historis hanya mengisi atribut yang belum ada. Hasil yang diharapkan: 12.082 nomor sertifikat unik untuk 2020–2026, dengan 1.775 pada 2026 dan 488 bidang Massa pada 2026. Workbook capaian MRB menyimpan 732 baris tidak kosong beserta posisi sel dan rumus sebagai jejak sumber. Baris pivot, target, dan rumus belum diubah menjadi transaksi maupun indikator terbit.

Skrip persiapan SQL dan berkas hasilnya disimpan di `C:\Project\job\work\mrb-workbook-analysis`, di luar repositori. Identitas batch dibentuk dari SHA-256 berkas; impor ulang tidak menambah baris atau sertifikat. Migrasi skema `202609260001` mendahului migrasi pengayaan data lama `202609260002`, kemudian kedua impor dijalankan. Format atau isi workbook berikutnya harus diperiksa ulang sebelum memakai skrip ini.
