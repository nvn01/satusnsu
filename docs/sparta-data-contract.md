# Data SPARTA untuk dasbor 2026

Sumber awal adalah berkas `rekap_data_kalibrasi_sertifikat_tahun_2026_18-09-26_03-59-43pm.xlsx`. Ekspor ini diperlakukan sebagai satu snapshot SPARTA dengan tanggal acuan 18 September 2026 pukul 15.59 WIB. Hak milik data pesanan, alat pelanggan, sertifikat, tagihan, dan perubahan target tetap di SPARTA. Laboratorium tidak diminta mengunggah ulang informasi yang sama.

## Pemetaan berkas

| Lembar | Baris | Penyimpanan | Penghubung |
| --- | ---: | --- | --- |
| Daftar Order | 1.775 | `baris_impor.data_mentah` dan `fakta_sertifikat` | No. Sertifikat; ID Pendaftarankalibrasi Detil; No. Order |
| Daftar Pelaksana | 2.111 | `baris_impor.data_mentah` | No. Order |
| Daftar Penyelia | 1.779 | `baris_impor.data_mentah` | No. Order |
| Billing | 2.382 | `baris_impor.data_mentah` | No. Order |
| Perubahan Target Selesai | 662 | `baris_impor.data_mentah` | ID Pendaftarankalibrasi Detil |
| Perubahan Target Terima Alat | 557 | `baris_impor.data_mentah` | ID Pendaftarankalibrasi Detil |
| Revisi Sertifikat | 69 | `baris_impor.data_mentah` | ID Pendaftarankalibrasi pada lembar sumber |

Seluruh 9.335 baris dan kolom asli dari **ekspor Excel September** disimpan di `baris_impor`. `fakta_sertifikat` adalah tabel fakta lintas sumber dengan satu baris per nomor sertifikat, bukan salinan kedua dari seluruh berkas. Dump SQL yang lebih baru memakai batch dan baris impor terpisah, lalu dipetakan ke entitas umum seperti dijelaskan di [model data lintas sumber](data-model-and-imports.md). Dasbor utama menampilkan agregat dari sertifikat, permohonan, dan aktivitas; rincian sertifikat membuka tabel terfilter ketika grafik diklik. Rute lama `/data-sparta` mengarah kembali ke dasbor. Dasbor dan API rinci memerlukan login dan hak akses aplikasi. Portal utama dapat membaca seluruh bidang; Lab Massa hanya baris terkait Massa. Sesi tersimpan sebagai hash token, bukan token mentah.

## Arti angka

- Ekspor berisi **1.775 sertifikat disahkan pada 2026**, termasuk **488 Massa**. Dasbor menghitung berdasarkan `Tgl Pengesahan`, bukan `Tgl daftar`.
- Sampai **8 Juli 2026**, hitungan Massa adalah **329 sertifikat**, sama dengan angka sertifikat pada `Dashboard Lab SNSU MRQ 8 Juli 2026`. Angka 488 memakai seluruh snapshot hingga 18 September.
- Grafik bulan dan bidang hanya menghitung sertifikat dalam ekspor. Kategori `Bidang SNSU` mengikuti nilai sumber; belum dipaksa ke lima aplikasi laboratorium awal.
- Angka **864 order MRQ** dan **PNBP Rp571.475.000** pada PDF tidak boleh disamakan dengan banyaknya sertifikat atau penjumlahan kolom harga di berkas ini. Ekspor hanya berisi rincian yang sudah disahkan dan lembar Billing dapat memiliki lebih dari satu tagihan per order.
- Ekspor sertifikat Excel tidak memiliki kolom sublingkup MRQ, Insitu, atau provinsi siap pakai. Setelah impor dump SQL, nama layanan pada `katalog_layanan` dapat diklasifikasikan menjadi sublingkup, `permohonan_layanan.insitu` dapat menghitung penanda positif, dan alamat yang menyebut provinsi dapat dipetakan sebagian. Batas cakupan dan definisinya ada di [kontrak dasbor MRQ](mrq-dashboard-contract.md).
- Panel utama saat ini menghitung tren bulanan, sebaran bidang, nama alat, kantor pelanggan, durasi dari pendaftaran ke pengesahan, target selesai pada snapshot, status order pada sertifikat, dan keterisian tanggal survei. Panel target membandingkan tanggal pengesahan dengan **target terbaru pada ekspor**, bukan seluruh riwayat perubahan target. Keterisian tanggal survei bukan skor kepuasan.
- Panel riwayat proses menghitung baris pada keenam lembar lain: pelaksana, penyelia, perubahan target selesai, perubahan target terima alat, revisi sertifikat, dan Billing. Setiap batang bulanan membuka baris sumber terkait. Baris tanpa tanggal grafik tetap masuk hitungan total. `Billing` berarti catatan tagihan, bukan realisasi PNBP; satu order dapat memiliki beberapa baris tagihan.

## Pemilihan dan ekspor tabel

Pencarian membaca semua kolom dan rincian. Tombol `Filter` membuka panel dengan draft, `Atur ulang`, dan `Terapkan filter`. Panel menawarkan beberapa checkbox per kelompok sesuai sumber: Bidang/Sublingkup, jenis pelanggan/data, status, kepatuhan target, survei, provinsi, kantor/pelanggan, alat/layanan, petugas, merek/model, serta alasan jika tersedia. Kelompok dengan satu nilai tidak menambah kontrol. Kelompok panjang memiliki pencarian opsi dan daftar yang dapat digulir. Pilihan dalam satu kelompok memakai OR; antar kelompok, pencarian global, tanggal, dan batas angka memakai AND. Nilai kategori dicocokkan secara tepat: memilih `Panjang` tidak memasukkan `Suhu` hanya karena alat memuat "panjang gelombang". Nilai kosong dapat dipilih sebagai `Belum diisi`. Opsi/jumlah berasal dari seluruh sumber yang diizinkan sebelum filter/pagination dan tetap tersedia ketika hasil kosong. Kolom angka/tagihan memiliki batas minimum/maksimum inklusif; nilai yang belum diketahui dikecualikan jika batas aktif.

`Export data` mengekspor seluruh sumber tabel yang sedang dibuka, tetap mengikuti pilihan grafik/dasbor tetapi mengabaikan pencarian, kategori, batas angka, tanggal, dan checkbox tambahan pada tabel. `Ekspor terpilih` tampil di baris status di bawah toolbar, di sebelah `Hapus pilihan`, jika filter aktif atau ada baris yang dicentang: centang eksplisit didahulukan; tanpa centang, semua hasil filter diekspor. Kedua menu memuat CSV, Excel dengan sheet `Data`/`Diagram`, dan gambar diagram PNG; semuanya memakai himpunan baris yang sama, sebelum pagination. PNG mempertahankan jenis diagram sumber dan mengikuti lingkup menu ekspor yang dipilih.

Checkbox header memilih semua hasil filter pada seluruh halaman, dengan pengecualian untuk baris yang kemudian tidak dicentang. Pilihan bertahan saat berpindah halaman atau mengganti jumlah baris per halaman; penerapan filter baru menghapus pilihan sebelumnya. Menutup panel tanpa menerapkan tidak mengubah hasil atau pilihan. ID pilihan divalidasi terhadap sumber yang diizinkan dan hasil filter saat ini; pilihan lama yang tidak lagi cocok ditolak. API menerima daftar ID melalui JSON POST `exportScope=selected`; mode `include` memilih ID yang disebut, mode `exclude` memilih seluruh hasil kecuali ID yang disebut. `exportScope=all` melewati hanya filter tambahan tabel. `exportScope=filtered` mengikuti pencarian/tanggal serta parameter JSON `filters` (label ke array nilai kategori) dan `bounds` (label angka ke `min`/`max`). Respons menyediakan `facets` (label, nilai dan jumlah opsi) serta `numericFilters` (label, tipe, rentang sumber). Parameter `category` dan metadata `categoryFilter` lama tetap didukung. Perbandingan MRQ menerapkan filter sekali setelah dua cohort digabung, tanpa menggabungkan identitas baris.

Tanggal mulai/akhir dipilih terpisah lewat tombol `Tanggal Mulai` dan `Tanggal Akhir` pada toolbar, di luar panel Filter. Memilih atau menghapus tanggal langsung memperbarui hasil, tetap dikombinasikan dengan pencarian dan filter lain. `Atur ulang` pada panel hanya menghapus kategori/batas angka; tanggal tetap dikelola lewat tombolnya atau `Hapus filter` untuk menghapus seluruh filter tambahan. Pagination langsung meminta halaman baru dan menampilkan animasi selama permintaan berlangsung; hanya perubahan teks pencarian yang memakai debounce. Pengguna dengan preferensi gerak berkurang mendapat indikator statis.

## Memuat snapshot

Skrip persiapan dan SQL berisi data sumber berada di `C:\Project\job\work\sparta-analysis`, di luar repositori aplikasi. Skrip memeriksa nama dan jumlah kolom, kunci unik sertifikat, tanggal, serta jumlah baris. SQL impor bersifat idempoten menurut SHA-256 berkas dan baris sumber. Jalankan migrasi sebelum impor. Untuk snapshot baru, lakukan pemeriksaan ulang format dan angka; jangan menyalin tabel SPARTA per lab.

Setelah impor snapshot September pada database yang belum memuat berkas lain, cek `baris_impor=9335`, `fakta_sertifikat=1775`, `massa=488`, dan `massa sampai 2026-07-08=329`. Pada uji database bersih, menjalankan SQL impor dua kali menghasilkan jumlah baris yang tetap sama.

## Durasi tahapan dan batas atribusi peran

Turnaround Time memakai pasangan parameter tanggal pada `tb_pendaftarankalibrasi`, melalui baris impor SPARTA aktif yang terhubung tepat ke ID pendaftaran. Rincian dan Excel mempertahankan nama parameter, literal tanggal, tabel dan ID sumber. Satu baris adalah satu entri alat pada pendaftaran, bukan alat fisik unik lintas order. Tahun mengikuti tanggal pendaftaran.

| Interval | Parameter awal | Parameter akhir |
| --- | --- | --- |
| Penerimaan UPK ke lab | `attr_diterima_upk` | `attr_diterima_lab` |
| Penerimaan lab ke cek fungsi | `attr_diterima_lab` | `attr_dicek_lab` |
| Cek fungsi ke mulai ukur | `attr_dicek_lab` | `attr_mulai_pengukuran` |
| Pengukuran | `attr_mulai_pengukuran` | `attr_selesai_pengukuran` |
| Penyusunan laporan | `attr_selesai_pengukuran` | `attr_selesai_laporan` |
| Selesai laporan ke verifikasi | `attr_selesai_laporan` | `attr_verifikasi` |
| Verifikasi ke persetujuan | `attr_verifikasi` | `attr_persetujuan` |
| Persetujuan ke pengesahan | `attr_persetujuan` | `attr_pengesahan` |
| Pengesahan ke siap diambil | `attr_pengesahan` | `attr_alat_dapat_diambil` |
| Siap diambil ke diambil | `attr_alat_dapat_diambil` | `attr_alat_sudah_diambil` |

Durasi adalah hari kalender di antara dua tanggal valid; median hanya memakai pasangan valid. Tanggal kosong, tidak valid dan terbalik dipisahkan. Dua tanggal sama menghasilkan nol yang sah. Tanggal disimpan sebagai teks: YYYY-MM-DD dan DD-MM-YYYY dibaca ketat, tanpa menebak bulan/tahun.

Tanggal akhir pada snapshot tidak membuktikan waktu mulai penanganan seseorang, pengembalian laporan, pengajuan ulang, jam kejadian atau siklus review lengkap. Nama penugasan bukan bukti pengubah target atau penyebab. Karena itu tidak ada atribusi tahap/peran dari posisi tanggal pengunduran atau kata kunci alasan. Alasan penolakan, pembatalan dan perubahan target mengikuti teks sumber tanpa kategori sebab otomatis.

Standar penyelia dua hari, kepala lab satu hari dan direktur satu hari berasal dari penjelasan pengguna pada 3 November 2026. Evaluasi telat per peran belum diaktifkan: log serah-terima/keputusan/pengembalian tiap putaran, pemetaan peran ke aksi/parameter dan definisi hari kerja/kalender masih harus dipastikan. Catatan pesan/posisi bebas tidak otomatis diubah menjadi event workflow. Nilai durasi kalender tetap dapat dilihat tanpa menyatakan pelanggaran SLA.

## Pelanggan layanan Massa terpadu

Semua ekspor SPARTA memperbarui permohonan kanonis yang sama. Versi sumber hanya menjadi bukti internal; UUID permohonan yang sudah terhubung tidak diganti. Nama dan alamat mengikuti `kalibrasi_alat` pada pendaftaran terkait, bukan nama/alamat terbaru pada `master_pemilik_alat`. Jika baris alat tidak tersedia, metadata historis dipertahankan. Jika baris tersedia tetapi nama/alamat kosong, nilainya tetap tidak diketahui. Identitas master pemilik/alat dan wilayah sumber dapat ditelusuri melalui binding publikasi `sparta_pelanggan_order`.

Asal pelanggan memakai kode pada fakta sertifikat yang cocok dengan **nomor sertifikat dan UUID permohonan**. Jika kode kosong, penanda `is_internal` pendaftaran menentukan eksternal (`0`) atau internal (`1`). Nilai lain tetap belum diketahui. Kode sertifikat yang sudah ada dipertahankan ketika berbeda dengan penanda pendaftaran; kedua bukti tersedia pada rincian. Nama pemilik dan awalan nomor order tidak digunakan untuk menebak klasifikasi.

Pembaca `services/customer-*` memakai tahun daftar untuk permohonan/lokasi dan tahun pengesahan untuk sertifikat. Frekuensi/kontribusi mengelompokkan nama yang telah dipangkas spasinya, tanpa membedakan kapital, per tahun pengesahan; ini bukan jumlah pemilik unik. Nama kosong dipisah per permohonan. Filter asal pelanggan diterapkan sebelum agregasi. Klasifikasi pemerintah/PTN hanya mengikuti kategori/instansi sumber yang eksplisit.

Tagihan berasal dari fakta sertifikat yang cocok, bukan estimasi atau bukti penerimaan PNBP. Nilai kosong berbeda dari nol. Agregat menyimpan nilai yang tercatat beserta jumlah isian kosong; nama-tahun yang tagihannya belum lengkap tidak dimasukkan ke rentang kontribusi lengkap. Grafik, rincian, CSV dan Excel memakai himpunan pembentuk yang sama. Provinsi peta tetap berasal dari teks alamat; wilayah sumber yang berbeda disimpan sebagai bukti, bukan penimpa otomatis. Rekap lama tetap tersedia melalui tautan arsip.
