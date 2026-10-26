# Kontrak diagram MRQ pada dasbor utama

Dasbor utama menampilkan semua **jenis diagram** dalam PDF *Dashboard Lab SNSU MRQ 8 Juli 2026*. Angka PDF adalah snapshot lama; angka aplikasi dihitung ulang dari baris yang tersimpan. Rute agregat: `GET /api/analytics/mrq-dashboard`, dan rincian baris tabel pembentuk: `GET /api/analytics/mrq-dashboard/records`, keduanya memerlukan sesi aplikasi.

| Diagram PDF | Grain dan sumber aplikasi | Batas interpretasi |
| --- | --- | --- |
| PNBP MRQ, PNBP per Sublingkup, Grand Total, Top PNBP Terbesar | Satu `aktivitas_layanan` jenis `tagihan` per kode tagihan unik, bernilai positif dan memiliki `tanggal_bayar` pada 2026; dikaitkan ke `permohonan_layanan` Massa | Ini **indikasi nilai tagihan bertanggal bayar**, belum rekonsiliasi realisasi kas PNBP resmi. |
| Order MRQ, Daftar per Bulan, Daftar vs. Sertifikat, Top Order Terbanyak | Satu `permohonan_layanan` Massa yang tidak dihapus pada tahun `tanggal_daftar` 2026 | Satu order dapat memuat lebih dari satu permohonan sumber; perbandingan daftar dan sertifikat adalah dua kohort waktu. |
| Insitu | `permohonan_layanan.insitu = true` | Sumber hanya menandai nilai positif; NULL bukan bukti tidak insitu. |
| Jumlah Sertifikat, Internal vs Eksternal, Sertifikat per Bulan, Sertifikat per Bulan menurut Sublingkup | Satu `fakta_sertifikat` Massa per nomor sertifikat dengan `tanggal_pengesahan` 2026 | Kode `E` eksternal, `IL` dan `AL` internal/antar lab, kode kosong tetap “Tidak diketahui”. |
| Order Per Provinsi, peta titik provinsi | Satu permohonan Massa 2026; provinsi dikenali dari nama provinsi eksplisit pada tahap pertama dan nama kota/kabupaten/kawasan industri Indonesia pada tahap kedua | Peta template geografis Indonesia 1:10m (Web Mercator EPSG:3857 bergaya Google Looker Studio) menampilkan gelembung proporsional per provinsi pada koordinat lintang-bujur sebenarnya dan terhubung ke tabel rincian order per provinsi. |
| Pelaksanaan, Penyeliaan, serta TW1–TW4 masing-masing | Satu `aktivitas_layanan` terkait permohonan Massa, jenis `pelaksana`/`penyelia`, berdasarkan `tanggal_kejadian` 2026 | Jumlah aktivitas per orang bukan jumlah sertifikat unik; triwulan tanpa aktivitas tetap ditampilkan. |

Mulai perluasan sublingkup 26 Oktober 2026, API dan rincian pembentuk memakai pemetaan berdasarkan **ID katalog**, melalui `subscope_assignments`, sama dengan rekap Sistu dan lampiran laporan. `sub_lingkup_laboratorium` adalah kelompok lab, sedangkan `jenis_pengukuran_sublingkup` mempertahankan detail Volume/Densitas dan Gaya/Torsi. Katalog baru, tidak terpetakan, atau ambigu masuk Lainnya; nama yang mirip tidak mewarisi pemetaan ID lain. Dua katalog DWT yang belum membedakan objek kalibrasinya ditandai ambigu; Beban DWT tetap Massa. Pemetaan kelompok tanpa detail tidak dipaksakan menjadi salah satu detail pada diagram MRQ. Perubahan pemetaan mempertahankan histori dan tidak mengubah fakta transaksi, jumlah total lab, atau status teknis.

Klasifikasi nama `mrqScope` dipertahankan sebagai pembanding historis PDF, bukan resolver runtime. Pada audit lama, timbangan/DWT → Massa; pressure → Tekanan; load cell/testing machine/proving ring → Gaya; pipet/buret/labu ukur/gelas ukur/infusion → Volume; torque → Torsi; hidrometer/density → Densitas; flowmeter/ventilator → Flow. Aturan lama menghasilkan **153 Massa, 105 Tekanan, 23 Gaya, 31 Volume, 15 Torsi, dan 2 Flow** pada 329 sertifikat sampai 8 Juli 2026. Angka tersebut adalah hasil aturan historis; revisi pemetaan dapat mengubah subtotal klasifikasi dan harus direkonsiliasi, sementara jumlah sertifikat tetap mengikuti fakta uniknya.

Pemeriksaan silang pada cutoff 8 Juli menghasilkan 865 permohonan bertanggal daftar (PDF: 864 order) dan Rp540.575.000 tagihan bertanggal bayar (PDF: PNBP Rp571.475.000). Selisih ini menunjukkan bahwa grain order dan definisi realisasi PNBP di PDF belum sama dengan data operasional yang tersedia. Dasbor tidak menyalin angka PDF; kartu keuangan selalu diberi keterangan indikasi dan memerlukan rekonsiliasi PNBP resmi.

## Relasi dan cakupan produksi pada audit 28 September 2026

- Semua **12.082** `fakta_sertifikat` terhubung ke `permohonan_layanan`. Nomor order, bidang, dan tanggal pengesahan pada pasangan tersebut cocok.
- **63.450/63.630** aktivitas terhubung ke permohonan. Sebanyak 156 baris tidak memiliki identitas induk dari sumber dan 24 mempunyai identitas induk namun tidak ditemukan di impor terpilih. Tidak ada aktivitas terhubung yang menunjuk identitas induk berbeda.
- **20.964/21.088** permohonan terhubung ke katalog. Sebanyak 124 tidak memiliki layanan katalog yang diimpor. Sebanyak 962 menggunakan alias bidang `waktu&frekuensi` pada permohonan dan `tf` pada katalog; tidak ada ketidakcocokan bidang lain di relasi yang terhubung.

Garis pada [diagram relasi](database-erd.md) menggambarkan *foreign key* aktual. Relasi aplikasi untuk akun, akses, impor, permohonan, aktivitas, dan sertifikat tetap diperlukan. Data SPARTA tidak perlu disalin menjadi satu tabel per diagram atau satu pool analitik tersendiri.
