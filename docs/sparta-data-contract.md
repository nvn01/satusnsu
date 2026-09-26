# Data SPARTA untuk dasbor 2026

Sumber awal adalah berkas `rekap_data_kalibrasi_sertifikat_tahun_2026_18-09-26_03-59-43pm.xlsx`. Ekspor ini diperlakukan sebagai satu snapshot SPARTA dengan tanggal acuan 18 September 2026 pukul 15.59 WIB. Hak milik data pesanan, alat pelanggan, sertifikat, tagihan, dan perubahan target tetap di SPARTA. Laboratorium tidak diminta mengunggah ulang informasi yang sama.

## Pemetaan berkas

| Lembar | Baris | Penyimpanan | Penghubung |
| --- | ---: | --- | --- |
| Daftar Order | 1.775 | `import_rows.raw_data` dan `certificate_facts` | No. Sertifikat; ID Pendaftarankalibrasi Detil; No. Order |
| Daftar Pelaksana | 2.111 | `import_rows.raw_data` | No. Order |
| Daftar Penyelia | 1.779 | `import_rows.raw_data` | No. Order |
| Billing | 2.382 | `import_rows.raw_data` | No. Order |
| Perubahan Target Selesai | 662 | `import_rows.raw_data` | ID Pendaftarankalibrasi Detil |
| Perubahan Target Terima Alat | 557 | `import_rows.raw_data` | ID Pendaftarankalibrasi Detil |
| Revisi Sertifikat | 69 | `import_rows.raw_data` | ID Pendaftarankalibrasi pada lembar sumber |

Seluruh 9.335 baris dan kolom asli disimpan di `import_rows`, satu kali di database pusat. `certificate_facts` menyimpan fakta sertifikat lintas sumber untuk grafik. `sparta_certificate_facts` sekarang hanya view kompatibilitas baca untuk API 2026 lama, bukan kumpulan data kedua. Aturan gabung dengan berkas historis dijelaskan di [model data lintas sumber](data-model-and-imports.md). Dasbor utama menampilkan agregat dari baris sertifikat dan membuka tabel terfilter ketika grafik diklik. Tabel menampilkan kolom yang relevan dengan grafik, bukan salinan tujuh lembar Excel. Rute lama `/data-sparta` mengarah kembali ke dasbor. Dasbor dan API rinci memerlukan login dan hak akses aplikasi. Portal utama dapat membaca seluruh bidang; Lab Massa hanya baris terkait Massa. Akun 00100, 00200, dan 00300 dapat membaca portal utama. Hak Lab Massa tetap terbatas pada 00200 sesuai seed awal. Sesi tersimpan sebagai hash token, bukan token mentah.

## Arti angka

- Ekspor berisi **1.775 sertifikat disahkan pada 2026**, termasuk **488 Massa**. Dasbor menghitung berdasarkan `Tgl Pengesahan`, bukan `Tgl daftar`.
- Sampai **8 Juli 2026**, hitungan Massa adalah **329 sertifikat**, sama dengan angka sertifikat pada `Dashboard Lab SNSU MRQ 8 Juli 2026`. Angka 488 memakai seluruh snapshot hingga 18 September.
- Grafik bulan dan bidang hanya menghitung sertifikat dalam ekspor. Kategori `Bidang SNSU` mengikuti nilai sumber; belum dipaksa ke lima aplikasi laboratorium awal.
- Angka **864 order MRQ** dan **PNBP Rp571.475.000** pada PDF tidak boleh disamakan dengan banyaknya sertifikat atau penjumlahan kolom harga di berkas ini. Ekspor hanya berisi rincian yang sudah disahkan dan lembar Billing dapat memiliki lebih dari satu tagihan per order.
- Ekspor tidak memiliki kolom sublingkup MRQ, Insitu, atau provinsi yang siap dipakai untuk merekonstruksi seluruh grafik PDF. Grafik tersebut menunggu pemetaan resmi.
- Panel utama saat ini menghitung tren bulanan, sebaran bidang, nama alat, kantor pelanggan, durasi dari pendaftaran ke pengesahan, target selesai pada snapshot, status order pada sertifikat, dan keterisian tanggal survei. Panel target membandingkan tanggal pengesahan dengan **target terbaru pada ekspor**, bukan seluruh riwayat perubahan target. Keterisian tanggal survei bukan skor kepuasan.
- Panel riwayat proses menghitung baris pada keenam lembar lain: pelaksana, penyelia, perubahan target selesai, perubahan target terima alat, revisi sertifikat, dan Billing. Setiap batang bulanan membuka baris sumber terkait. Baris tanpa tanggal grafik tetap masuk hitungan total. `Billing` berarti catatan tagihan, bukan realisasi PNBP; satu order dapat memiliki beberapa baris tagihan.

## Memuat snapshot

Skrip persiapan dan SQL berisi data sumber berada di `C:\Project\job\work\sparta-analysis`, di luar repositori aplikasi. Skrip memeriksa nama dan jumlah kolom, kunci unik sertifikat, tanggal, serta jumlah baris. SQL impor bersifat idempoten menurut SHA-256 berkas dan baris sumber. Jalankan migrasi sebelum impor. Untuk snapshot baru, lakukan pemeriksaan ulang format dan angka; jangan menyalin tabel SPARTA per lab.

Setelah impor snapshot September pada database yang belum memuat berkas lain, cek `import_rows=9335`, `certificate_facts=1775`, `massa=488`, dan `massa sampai 2026-07-08=329`. Pada uji database bersih, menjalankan SQL impor dua kali menghasilkan jumlah baris yang tetap sama.
