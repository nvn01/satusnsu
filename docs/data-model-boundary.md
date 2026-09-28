# Batas data Satu SNSU

Satu SNSU menyimpan data kerja laboratorium dan menampilkan hasil yang telah disetujui pada portal direktorat. SI-MASDA versi pengembangan hanya dipakai sebagai bahan riset untuk mengenali jenis data SNSU MRB dan SNSU TK. Angka, status, dan tabel contoh dari sistem tersebut bukan data operasional Satu SNSU.

## Data yang dimiliki aplikasi

| Jenis data | Tabel | Penanggung jawab awal |
| --- | --- | --- |
| Cakupan layanan dan akreditasi | `service_scopes` | Laboratorium terkait |
| Kemampuan pengukuran dan kalibrasi (CMC) | `cmc_capabilities` | Laboratorium terkait |
| Pedoman dan karya ilmiah | `knowledge_publications` | Laboratorium atau direktorat terkait |
| Permohonan dan riwayat kalibrasi | `permohonan_layanan`, `aktivitas_layanan`, `katalog_layanan` | SPARTA sebagai sumber saat tersedia; identitas dan nomor order tidak disamakan |
| Alat dan media milik laboratorium | `lab_assets`, `asset_calibrations`, `asset_maintenance`, `attachments` | Laboratorium terkait; tidak disalin dari alat pelanggan SPARTA |
| Ringkasan dan indikator direktorat | `portal_records`, `portal_metric_publications` | Pengelola portal setelah persetujuan |

Lima aplikasi awal adalah Lab Panjang, Massa, Akustik dan Vibrasi, Suhu, dan Kimia. Daftar ini belum mencakup seluruh laboratorium MRB dan TK. Jangan menyatakan total direktorat lengkap hanya dari lima laboratorium tersebut. Data pesanan atau kalibrasi yang sudah ada di SPARTA sebaiknya diperoleh melalui integrasi ketika tersedia, bukan diminta ulang dari staf lab. Struktur akun, peran, hak akses, dan sesi Satu SNSU tetap terpisah dari akun SPARTA.

## Rujukan ekspor di masa depan

Format ekspor yang cocok dengan SI-MASDA dapat dibuat di aplikasi ketika format akhirnya telah ditetapkan. Pemetaan kolom dan pembuatan berkas adalah fitur ekspor; ekspor berkas tidak berarti data telah dikirim, diterima, atau diverifikasi oleh SI-MASDA. Tidak ada alur submission, status walidata, atau sinkronisasi SI-MASDA dalam database Satu SNSU.

Catatan analisis dan berkas contoh yang diunduh tetap berada di `C:\Project\job\docs\references\`, terpisah dari database aplikasi. Dari sembilan komponen yang diamati, lima berisi seri tahunan dan empat kosong. Khusus `MRB/001`, label kolom sumber bertentangan dengan judul komponennya; satuan hitung layanan MRB/TK juga belum jelas. Keduanya harus dikonfirmasi sebelum menjadi aturan ekspor atau indikator resmi.

Struktur pembacaan teknis, metode, standar, ketidakpastian, dan hasil laporan laboratorium menunggu contoh berkas operasional tiap lab.
