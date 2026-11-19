# Admin Data

Admin Data menggunakan portal dan login SATU SNSU yang sama pada `/admin-data`.
Empat menu: **Ringkasan**, **Pembaruan Data**, **Masalah & Log**, **Sistem**.
Instalasi memerlukan migrasi, provisioning `admin_data`, grant dan integrasi
host sebelum fitur diaktifkan. Pemeriksaan terisolasi dan persetujuan rilis
mendahului perubahan runtime produksi.

## Akses dan tanggung jawab

Profile `admin` memerlukan grant aktif `admin_data_manager` atau
`admin_data_technical` untuk `main-portal`. Peran direktur, deputi, PIC lab,
Tim Layanan, kerja sama dan administrator legacy tidak mewarisi akses.
Migrasi hanya menambahkan definisi role, bukan akun atau grant pengguna.
Identitas operator yang dipilih pengguna adalah akun khusus `admin_data`.

| Tindakan | Grant tambahan |
| --- | --- |
| Upload, inspeksi, pratinjau, log, penanganan masalah, diagnosis | Tidak; memerlukan grant Admin Data dasar |
| Menerapkan sumber | `admin_sparta_publish` |
| Memulihkan versi sumber | `admin_sparta_rollback` |
| Mengubah batas/retensi, mapping, pembersihan teknis | `admin_data_maintenance` |

Mutasi memeriksa sesi dan grant di dalam transaksi audit. Worker memeriksa
akun/grant pelaksana kembali; publikasi memeriksa hak khusus saat eksekusi.
Pekerjaan diterima tetap berjalan setelah tab ditutup. Pencabutan sesi berbeda
dari pencabutan hak pelaksana job. Semua endpoint mutasi memerlukan origin yang
cocok persis dengan konfigurasi, selain proteksi cookie existing.

## Memperbarui sumber SPARTA

1. Pilih/drop satu backup `.sql` pada Pembaruan Data. Progres upload adalah byte
   file yang terkirim; tahap pemeriksaan server memiliki status tersendiri.
2. Buka Rincian. Inspeksi mengenali struktur/penanda data secara streaming.
   File schema-only tidak dapat dilanjutkan untuk pembaruan data.
3. Pada Pratinjau, pilih **Siapkan pratinjau**. Adapter berversi membaca literal
   SQL tanpa mengeksekusi pernyataan sumber. Tinjau penambahan, perubahan,
   baris hilang, soft-delete, validasi dan kelompok halaman terdampak.
4. Error penting menahan penerapan. Mapping alias lab yang belum dikenali
   dapat ditinjau di Sistem, lalu pratinjau dibuat ulang. Perubahan baseline,
   mapping atau artefak yang kedaluwarsa membuat pratinjau lama tidak berlaku.
5. Jika berhak, isi alasan, tanggal sumber yang dinyatakan bila diketahui, dan
   pengakuan telah meninjau hasil, lalu pilih **Perbarui data**.
6. Worker memeriksa kapasitas, koordinasi build, receipt backup terverifikasi,
   hak pelaksana dan dependensi lokal. Raw lineage, lima proyeksi layanan,
   versi pemulihan, pointer aktif, audit dan hasil pemeriksaan disimpan secara
   atomik. Kegagalan membatalkan seluruh transaksi penerapan.
7. Hasil dan receipt tersedia pada riwayat tindakan/versi. Unduh receipt JSON
   untuk checksum, identitas versi, cakupan dan aturan penerapan.

File sama dibuka kembali sebagai satu pekerjaan. Retry inspeksi, request ID
mutasi dan revision check mencegah pekerjaan/publikasi ganda. **Validasi ulang**
membuat pratinjau baru terhadap sumber aktif; ini juga merupakan prosedur
rekonsiliasi proyeksi dari backup yang sama. Tidak ada editor SQL atau perintah
shell di UI.

Kontrak awal tetap struktur 95 tabel dari contoh HeidiSQL/MariaDB. Allowlist
menyimpan 83 tabel data yang relevan; tabel akun sumber dan kolom credential,
bank atau login yang dikecualikan tidak diimpor. Perubahan struktur/tipe kolom,
ekspresi/fungsi, routines, client commands, input terpotong dan partial schema
memerlukan adapter yang ditinjau; upload tidak dapat memperluas allowlist.
Batas ekstraksi: 500.000 baris sumber, 512 MiB payload normalisasi dan 2 MiB
per baris. Chunk staging dibatasi 500 baris / 2 MiB.

Angka baris sumber, record normalisasi, order dan sertifikat adalah grain yang
berbeda. Nama file/tanggal unggah bukan cutoff bisnis. Deklarasi tanggal oleh
operator disimpan terpisah; tanggal sumber kosong tetap belum diketahui.
Cakupan `fakta_sertifikat` tetap mengikuti workbook existing. Registrasi SQL
di luar populasi workbook tidak otomatis menjadi sertifikat terbit.

### Pratinjau rekonsiliasi SPARTA V1–V2

Unggah dan periksa kedua backup. Pada rincian backup V2, buka **Pratinjau**,
pilih backup pembanding V1, lalu pilih **Bandingkan data**. Adapter ini
mengenali ekspor V1 dengan 95 atau 96 tabel dan ekspor V2 dengan 128 tabel.
Antrean memeriksa kembali checksum dan membaca kolom yang diperlukan untuk
perbandingan. Kandidat ini hanya tersedia untuk review Admin Data.

**Rekonsiliasi order** menampilkan pasangan dari nomor sertifikat unik atau
ID dan nomor order yang cocok, selisih nilai sumber, serta identitas yang perlu
ditinjau. Cari memakai nomor registrasi, order, ID sumber, atau sertifikat.
UUID aplikasi ditampilkan dari identitas V1 bila tersedia. Dua nomor sama
yang ambigu tetap menjadi hasil review.

Rincian menampilkan label lab dari backup dan hasil pemetaan ke lab aktif.
Pemetaan V1 mengikuti revisi alias pada kandidat. V2 menggunakan layanan
katalog dan direktorat. Gunakan filter **Lab V2 belum terpetakan**
untuk meninjau referensi yang kosong atau belum dikenali.
Filter **Kolom yang berbeda** membuka selisih tertentu, seperti tanggal daftar
atau nomor order. Status ditampilkan sesuai label sumber tiap versi.

**Standar Layanan Massa** menampilkan pilot TAT dari tanggal 1 bulan sebelum
pendaftaran terbaru sampai tanggal pendaftaran terbaru pada backup V2.
Rincian dan CSV memakai tahap, target, realisasi, status, dan tanggal literal
yang tersedia pada sumber. Hasil monitoring merujuk order dan tahap. Bukti
serah-terima dan putaran pengembalian diperlukan untuk evaluasi per individu.

Setelah pasangan dipublikasikan, **TAT → Massa → Standar Layanan** membaca
monitoring V2 pada versi sumber aktif. Cakupan awal memakai rentang pilot,
dan **Tahun terpilih** membaca pendaftaran V2 pada tahun laporan pilihan.
Ringkasan, rincian, serta CSV/Excel menggunakan kumpulan order dan filter yang
sama sebelum pagination. Sepuluh order dengan tiga tahap lengkap pada pilot
November adalah cakupan kelengkapan, bukan seluruh 27 order pilot.

`GET /api/table-view?view=services&metric=service-standards&field=massa`
mendukung `cohort=pilot|year`, tahun, pencarian, tanggal, facet dan pagination.
Ekspor memakai `/api/table-view/export` dengan `format=csv|xlsx`. Pembaca
memakai identitas V2 aktif, termasuk order khusus V2. Filter sublingkup,
pengukuran dan jenis pelanggan ditolak sampai pemetaannya tersedia. Akses
mengikuti analisis direktorat, dengan cakupan Massa untuk pilot ini.

Status memenuhi target menggabungkan `Lebih Cepat` dan `Tepat Waktu` sesuai
sumber. Monitoring kosong tetap kosong dan realisasi nol tetap nol. Pembaca
tidak menghitung ulang hari kerja atau menyimpulkan petugas yang terlambat.
Ketika versi tanpa bukti V2 dipulihkan, tampilan menyatakan monitoring belum
dipublikasikan. Bukti yang tidak aktif dan kandidat impor tidak dibaca.

### Penerapan gabungan

Buka pratinjau perbandingan yang siap, lalu pilih **Siapkan pratinjau penerapan**.
Periksa perubahan dataset V1, selisih identitas, cakupan V2, dan hasil validasi.
Hak penerapan, alasan, pengakuan review, revisi aktif, dan receipt backup
tetap diperiksa pada tindakan **Perbarui data**.

Satu publikasi menautkan batch V1 dan V2. Dasbor yang membaca proyeksi lama
mengikuti nilai V1 dari pasangan tersebut. Riwayat batch asal menyimpan baris
komunikasi yang hanya tersedia pada versi terdahulu, dan pratinjau memberi
peringatan beserta jumlahnya. Perubahan ketersediaan atau lab pada order yang
terhubung ke fakta workbook, Sistu, dan tindak lanjut ditinjau melalui validasi.

Identitas V2 dengan bukti pencocokan yang sesuai memakai UUID V1 yang sama.
Order khusus V2 dan identitas yang perlu ditinjau tersimpan dengan kunci
sumber teks. Observasi monitoring merujuk order, baris sumber, dan baris
standar pada batch V2. Target, realisasi, status, tanggal proses, dan
riwayat target mengikuti nilai sumber pada versi tersebut.

Riwayat penerapan menampilkan kedua nama backup dan receipt menyertakan
checksum V2. Untuk pemulihan, pilih versi yang dimaksud pada riwayat sumber.
Proyeksi dan pembacaan bukti V2 mengikuti versi yang diaktifkan kembali.

## Konsistensi pembaca dan pemulihan

### Pembaruan V2 setelah baseline historis

Setelah publikasi pasangan pertama, pembaruan cukup mengunggah **backup V2**.
Di Pratinjau, pilihan awal **Pertahankan data inti aktif** memakai baris V1
yang sudah tersimpan pada baseline publikasi. File V1 lama boleh sudah tidak
tersedia; tidak perlu mengunggah ulang atau menerapkan ulang proyeksinya.

Adapter `sparta-v2-update-v1` membandingkan V2 aktif dengan V2 baru memakai
kunci sumber teks. Pratinjau tetap menampilkan konflik identitas, order
khusus V2, perubahan nilai, lab belum terpetakan, dan validasi. Backup lengkap
yang kehilangan baris V2 aktif ditahan untuk pemeriksaan. Publikasi tetap
memerlukan hak penerapan, alasan, review, revisi yang cocok dan receipt backup.

UUID, data inti historis, dan fakta workbook tetap pada baseline V1 aktif.
Monitoring, status, tanggal proses, dan riwayat target yang dibaca oleh insight
V2 mengikuti snapshot V2 baru. Pembaca proyeksi lama tetap memakai baseline
historis sampai disesuaikan pada fase modulnya; penerapan V2 ini tidak
mengklaim seluruh dasbor sudah beralih ke V2. Pemulihan mengaktifkan kembali
bukti V2 dan snapshot proyeksi dari publikasi tujuan.

### Widget keterlambatan order di TAT Massa

Widget berupa satu kartu grafik pada grid TAT yang sudah ada. Filter
Laboratorium–Sublingkup–Pelaksana, empat angka ringkasan, dan tiga grafik
pengunduran tetap dipertahankan; tidak ada pergantian halaman atau tab mode.
Widget berlabel Massa, mengikuti tahun pendaftaran yang dipilih, dan tersedia
pada cakupan semua lab atau Massa. `cohort=pilot` tetap tersedia untuk review
27 order pilot. Pilihan pelaksana, pengunduran, atau sublingkup yang belum
terpetakan ke V2 membuat kartu menyatakan keterbatasan filter, tanpa membaca
angka yang mengabaikan pilihan tersebut.

Klik tahap atau **Lihat data** untuk membuka dialog di halaman yang sama.
Daftar di dalam dialog dapat dicari dan difilter menurut tahap terlambat,
monitoring belum lengkap, atau hasil target akhir. Rincian memperlihatkan
kelima tahap, target/realisasi, status sumber, target akhir, pengesahan dan
kronologi target V2. Dialog mendukung keyboard, pengembalian fokus, dan layar
ponsel.

Hitungan order terlambat memakai order unik dengan minimal satu status
`Terlambat`. Satu order dapat memiliki beberapa tahap terlambat. Pengesahan
terhadap target terakhir dinilai terpisah, hanya untuk pasangan tanggal sah;
tanggal sebelum pendaftaran atau tanggal tidak sah perlu diperiksa, sedangkan
pasangan yang kosong belum dapat dinilai. CSV/Excel memakai populasi hasil
filter dan memuat riwayat target literal yang sama dengan rincian.

Tanggal lama/baru V2 tidak ditukar otomatis berdasarkan V1. Arah maju, mundur,
atau tetap mengikuti pasangan literal yang valid. Teks alasan tidak
diklasterkan untuk menentukan penyebab. Riwayat V2 belum mencatat tahap saat
perubahan target, sehingga widget tidak menetapkan tahap pemicu atau
tanggung jawab petugas.

### Pembacaan satu versi

Pembaca SPARTA memakai pointer `admin_sparta_active_batch()` dan lima view
aktif. UUID entitas kanonik dipertahankan. Baris hilang menahan pembaruan biasa;
rollback hanya mengubah kehadiran sumber/proyeksi, tidak menghapus identitas
kanonik yang mungkin dirujuk catatan lokal. Snapshot raw dan versi proyeksi
publikasi disimpan, terpisah dari artefak pratinjau sementara.

Response dan ekspor bisnis memegang shared read lease sampai selesai;
aktivasi menunggu exclusive lease. Header `X-Sparta-Publication` dan
`X-Sparta-Revision` mengidentifikasi sumber respons. Portal menolak mencampur
hasil versi berbeda dan meminta reload ketika sumber berubah. Draft pengguna
tidak di-reload paksa. Data workbook/non-SPARTA tetap memakai sumbernya sendiri.

Pada tab Versi & pemulihan, pilih versi sebelumnya lalu isi alasan. Worker
memeriksa relasi order Sistu, fakta sertifikat, sumber/pemilik tindak lanjut dan
hasil pembaca. Jika versi lama tidak memuat dependensi lokal yang kini dipakai,
pemulihan ditahan. Tidak ada pemindahan pemilik kasus atau penghapusan bukti
secara otomatis. Pemulihan ini bukan restore seluruh database aplikasi.

## Meja masalah

Cari kode error, request ID, job/action/candidate ID atau nama file. Satu
fingerprint mengelompokkan kegagalan sejenis; jumlah pada periode terpilih
berbeda dari status penanganan yang tersimpan. Status: Baru, Ditangani,
Menunggu sumber, Menunggu pengembang, Selesai. Penyelesaian memerlukan catatan
dan hasil pemeriksaan operator. Kejadian baru membuka kembali masalah selesai.
Revision/last-seen check menahan penyelesaian dengan bukti yang sudah usang.

Rincian menyediakan kejadian terbaru, riwayat penanganan, pekerjaan terkait,
langkah pemeriksaan tetap dan unduhan diagnosis. Diagnosis memuat maksimum
100 event yang disanitasi, pemeriksaan komponen dan referensi. Tidak memuat SQL,
isi form, token, credential, query atau body request. Hasil pemeriksaan operator
bukan bukti otomatis bahwa seluruh aplikasi sehat.

Gangguan aplikasi total atau koneksi database dapat membuat dashboard ini juga
tidak tersedia. Operator memakai runbook host/receipt rilis existing untuk
pemulihan akses; UI tidak memberi terminal, deployment, restart infrastruktur,
restore seluruh DB, atau pengelolaan grant/sesi umum.

## Pemantauan dan pemakaian

API request/error menggunakan agregat per menit dan histogram durasi. Health
request dan endpoint penerimaan telemetry tidak masuk hitungan. p50/p95 adalah
batas atas bucket, bukan persentil presisi. Periode sebelum kolektor dimulai,
restart, kehilangan buffer dan log terpangkas ditandai cakupan tidak lengkap.
Jumlah belum tersedia tidak diganti menjadi nol.

Event browser berupa page view, fixed error code dan permintaan ekspor.
Tidak mencatat pengguna unik, isi data, pesan/stack exception atau query URL.
Identitas sementara untuk pembatasan laju tidak disimpan pada agregat halaman.
Error browser dan API bisa merujuk kegagalan sama sehingga tidak boleh dijumlah
sebagai insiden unik. Permintaan ekspor bukan bukti ekspor berhasil diunduh.

Buffer 2.048 event (konfigurasi maksimum 8.192), sampel error detail maksimum
20 per flush, 60 observasi browser/akun/menit dan 1.024 identitas limiter aktif.
Overload tidak menggagalkan permintaan bisnis dan dicatat sebagai coverage gap.
Retensi runtime dibatasi 100.000 event. Audit dan riwayat job/publikasi tidak
mengikuti pemangkasan log runtime.

## Batas, mapping dan retensi

Sistem menyediakan pratinjau perubahan dan revisi pengaturan:
retensi teknis 7–90 hari, file 8 MiB sampai ceiling server, kuota upload
256 MiB–4 GiB dan 16–256 file. Default: 30 hari, 128 MiB/file, 1 GiB/128 file.
Ceiling server tidak bisa dinaikkan melalui UI; batas proxy/tunnel tetap harus
diverifikasi sebelum konfigurasi runtime dinaikkan.

Mapping dibatasi 32 alias ke lab aktif yang telah ada. Tidak membuat lab/akun
baru atau menambah akses. Mapping baru hanya berpengaruh pada pratinjau/publikasi
berikutnya dan diperiksa terhadap kepemilikan catatan lokal.

Pembersihan memakai daftar/token pratinjau, revision check, lock upload/publikasi,
audit dan masa tenggang file orphan. Hanya file terminal yang memenuhi retensi
serta artefak kandidat tidak dipublikasikan yang boleh dibersihkan. File aktif,
pekerjaan antre/berjalan, raw lineage, versi publikasi, audit, bukti dan data bisnis
dipertahankan. SQL `DELETE` biasa tidak menjamin ukuran relasi fisik langsung
mengecil; kapasitas database penuh memerlukan prosedur operator database.

Satu job berat berjalan pada satu waktu. Admission memerlukan ruang host minimal
2 GiB + 16 kali ukuran file, RAM tersedia 1 GiB, staging maksimum 1 GiB dan versi
proyeksi maksimum 2 GiB. Ambang ini konservatif; receipt profiling mencatat contoh
yang benar-benar diuji. Tidak ada janji untuk dump yang lebih besar dari kontrak.

## Integrasi host sebelum rilis

| Variabel | Default / fungsi |
| --- | --- |
| `ADMIN_DATA_STORAGE_DIR` | `/var/lib/satusnsu/admin-data`, volume privat user aplikasi |
| `ADMIN_DATA_PUBLIC_ORIGIN` | `https://data.satusnsu.site`, origin mutasi persis |
| `ADMIN_DATA_MAX_UPLOAD_BYTES` | 134217728; hard ceiling 536870912 |
| `ADMIN_DATA_HOST_RECEIPT` | `/run/satusnsu-ops/host.json`, mount host baca-saja |
| `ADMIN_DATA_BUILD_LOCK` | `/run/satusnsu-release.lock`, inode lock rilis existing |
| `APP_VERSION` | Versi API yang benar-benar diberikan runtime |

Sesudah rilis diotorisasi, operator menyiapkan direktori `host-observations`
berizin baca, menyalin `scripts/admin_host_observation.py` ke `ops/`, lalu memasang
unit service/timer yang disertakan. Timer memperbarui receipt kecil tiap menit;
receipt lebih tua dari lima menit menahan pemrosesan. Tidak memasang Docker
socket atau volume database ke API.

Lock `.local-release.lock` harus sudah ada dan dapat dibaca user API. API membuka
shared flock pada mount baca-saja; worker rilis existing menggunakan exclusive
flock pada inode yang sama. Jangan mengganti inode lock sewaktu pekerjaan aktif.
`verify-preview-backup.sh` menulis receipt publik kecil hanya setelah restore
backup terisolasi dan perbandingan count lulus. Publikasi/pemulihan memerlukan
receipt backup berstatus `verified` berumur maksimum 24 jam. Worker rilis menulis
receipt versi setelah pemeriksaan deployment lulus. Keduanya tidak dijalankan
oleh tombol UI.

Pasang juga `admin_verified_backup.sh`, `verify-preview-backup.sh` dan unit
`satusnsu-admin-verified-backup.service`/`.timer` ke direktori `ops/` dan systemd.
Timer membuat backup setiap hari pukul 00.30 UTC (07.30 WIB), lalu melakukan
restore terisolasi dan perbandingan count sebelum receipt diperbarui. Job memakai
lock rilis yang sama dan restore dibatasi 0,5 CPU/768 MiB. Tujuh backup terverifikasi
terbaru disimpan privat di `backups/admin-data`; backup lain tetap dipertahankan.
Kegagalan tidak memperbarui receipt, sehingga batas umur 24 jam tetap berlaku.

Migrasi additive dijalankan melalui prosedur database terpisah sebelum backend
baru; release worker tidak menjalankan migrasi. Setup host/grant tidak otomatis
dipicu oleh membuka UI. Rilis mengikuti archive dari Windows → check/build ARM64
Oracle → image yang sama → runtime/data/access verification → receipt/rollback.
GitHub Actions hanya fallback manual. Laptop tidak menjalankan npm/Go/build.

Grant penerapan dibuka sesudah backend, portal dan integrasi host yang sesuai
telah diperiksa. Backend sebelum Admin Data masih memiliki pembaca sumber tetap;
sesudah sumber baru diaktifkan, jangan menganggap rollback ke image lama tersebut
kompatibel dengan versi sumber aktif. Gunakan pasangan image/sumber yang telah
diverifikasi; jika dependensi lokal menahan pemulihan sumber, lakukan perbaikan
backend dengan tetap mempertahankan data aktif.

## Pengayaan pelanggan Massa

Profil ekstraksi tersimpan pada `batch_impor.profil_ekstraksi`. Impor lama tetap memakai `legacy`; kontrak ekstraksi terbaru membentuk sidik dari tabel, kolom dan aturan identitas yang dipilih. Berkas dengan checksum sama dapat memiliki batch baru ketika kontraknya bertambah. Baris mentah, cakupan dan hitungan batch lama tidak ditimpa. Impor ulang dengan berkas dan kontrak yang sama memakai batch yang sama dan tidak menggandakan publikasi aktif.

Migrasi skema pelanggan tidak memasukkan nama/alamat sumber sebagai literal dan tidak menerapkan publikasi secara otomatis. Sesudah rilis aplikasi serta migrasi diotorisasi dan lulus, inspeksi ulang backup SPARTA yang telah diverifikasi melalui Admin Data, buat kandidat pembaruan dengan fondasi publikasi aktif, tinjau rekonsiliasi, lalu publikasikan. Kandidat dari adapter lama harus dibuat ulang. Proyeksi pelanggan berjalan dalam transaksi publikasi setelah proyeksi permohonan dan sebelum snapshot; kegagalan membatalkan transaksi keseluruhan. Ikuti jalur rilis pada `AGENTS.md` untuk pemeriksaan aplikasi melalui GitHub Actions.

Periksa nama/alamat pada order yang sebelumnya kosong, jumlah/UUID permohonan, asal pelanggan, keterisian tagihan serta ekspor. Tanggal kosong, order tanpa nomor dan referensi master yang belum tersedia tetap dibedakan. Pemulihan sumber memakai snapshot permohonan dan binding pelanggan publikasi target melalui `evidence_origin_id`; bukti lama tidak disalin atau dihapus. Rollback aplikasi dan rollback sumber adalah tindakan terpisah yang harus memakai pasangan versi terverifikasi.

## Parameter dan sublingkup Massa

Publikasi terbaru juga membaca parameter order, hierarki tarif dan relasi alat–tarif. `sparta_aturan_katalog_massa` memuat pasangan ID/nama sumber yang telah diperiksa terhadap identitas katalog kanonis. Angka ID yang sama atau nama mirip tidak cukup untuk membuat pasangan baru. Nama berubah atau katalog baru yang belum ditinjau tetap tidak terpetakan. Pemetaan PIC yang ada, termasuk DWT yang ambigu, tidak ditimpa.

Proyeksi parameter berjalan dalam transaksi publikasi setelah permohonan/pelanggan dan sebelum snapshot. Satu `kalibrasi_parameter.id` menjadi satu `rincian_layanan`; satu order boleh mempunyai beberapa parameter. Harga, jumlah, subtotal dan satuan mengikuti nilai asli, tanpa mengubah kosong menjadi nol. Relasi tarif yang tidak tersedia atau tidak sesuai katalog diberi status tersendiri dan tidak mengubah klasifikasi alat. Order tanpa baris parameter tidak membuktikan nol parameter teknis.

Operasional Massa menyediakan **Rincian parameter kalibrasi** dengan filter, rincian dan CSV/Excel portal. Monitoring dan Backlog menerima filter sublingkup/detail pengukuran melalui UUID permohonan yang sama; pilihan pelanggan tetap tidak didukung pada kedua sumber tersebut. Pemulihan sumber mengaktifkan snapshot proyeksi target, termasuk kaitan katalog dan keterisian parameter, tanpa mengubah baris mentah atau review PIC.
