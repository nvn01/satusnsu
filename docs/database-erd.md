# Diagram relasi database SATU SNSU

Sumber: [`database/schema.prisma`](../database/schema.prisma), sesudah migrasi 3 Oktober 2026. Nama pada diagram adalah nama tabel PostgreSQL. Garis hanya menunjukkan *foreign key* yang benar-benar ada; kolom sumber, nomor order, dan `baris_impor.entitas_tujuan_id` bukan relasi paksa. Diagram bersama-sama mencakup 28 model aplikasi. `_prisma_migrations` adalah tabel teknis migrasi.

## Cakupan sumber dan rincian layanan

```mermaid
erDiagram
  batch_impor ||--o{ cakupan_impor : mencatat_cakupan
  batch_impor ||--o{ pihak_layanan : asal_identitas
  batch_impor ||--o{ rincian_layanan : asal_rincian
  baris_impor ||--o| pihak_layanan : membentuk
  baris_impor ||--o| rincian_layanan : membentuk
  laboratorium o|--o{ pihak_layanan : penempatan_sumber
  permohonan_layanan o|--o{ rincian_layanan : memiliki
  katalog_layanan o|--o{ rincian_layanan : menjelaskan
```

Pihak layanan berbeda dari pengguna aplikasi. Rincian yang belum mempunyai induk terverifikasi tetap memiliki baris asal dan status kaitan. Katalog dan permohonan dibedakan menurut jenis layanan, bukan dibuat per laboratorium.

## Akses dan organisasi

```mermaid
erDiagram
  laboratorium {
    uuid id PK
    string kode UK
    string kode_direktorat
  }
  pengguna {
    uuid id PK
    string nama_pengguna UK
    string status_akun
  }
  peran {
    uuid id PK
    string kode UK
  }
  aplikasi {
    uuid id PK
    uuid laboratorium_id FK
    string kode UK
  }
  keanggotaan_laboratorium {
    uuid pengguna_id PK,FK
    uuid laboratorium_id PK,FK
  }
  hak_akses {
    uuid id PK
    uuid pengguna_id FK
    uuid aplikasi_id FK
    uuid peran_id FK
    uuid diberikan_oleh_id FK
  }
  sesi_pengguna {
    uuid id PK
    uuid pengguna_id FK
    uuid aplikasi_id FK
    string hash_token UK
  }
  peristiwa_autentikasi {
    bigint id PK
    uuid pengguna_id FK
    uuid aplikasi_id FK
  }
  peristiwa_audit {
    bigint id PK
    uuid pengguna_pelaku_id FK
  }

  laboratorium o|--o{ aplikasi : owns
  laboratorium ||--o{ keanggotaan_laboratorium : membership
  pengguna ||--o{ keanggotaan_laboratorium : membership
  pengguna ||--o{ hak_akses : receives
  pengguna o|--o{ hak_akses : grants
  aplikasi ||--o{ hak_akses : allows
  peran ||--o{ hak_akses : assigns
  pengguna ||--o{ sesi_pengguna : has
  aplikasi o|--o{ sesi_pengguna : scopes
  pengguna o|--o{ peristiwa_autentikasi : signs_in
  aplikasi o|--o{ peristiwa_autentikasi : context
  pengguna o|--o{ peristiwa_audit : acts
```

## Asal data dan fakta layanan

```mermaid
erDiagram
  laboratorium {
    uuid id PK
  }
  batch_impor {
    uuid id PK
    uuid laboratorium_id FK
    string sistem_sumber
    string checksum_berkas
  }
  baris_impor {
    bigint id PK
    uuid batch_impor_id FK
    json data_mentah
    string entitas_tujuan_id
  }
  katalog_layanan {
    uuid id PK
    uuid laboratorium_id FK
    uuid batch_impor_id FK
    string sumber
    string id_sumber
  }
  permohonan_layanan {
    uuid id PK
    uuid laboratorium_id FK
    uuid katalog_layanan_id FK
    uuid batch_impor_id FK
    string sumber
    string id_sumber
    string nomor_pesanan
  }
  aktivitas_layanan {
    uuid id PK
    uuid permohonan_id FK
    uuid batch_impor_id FK
    string tabel_sumber
    string id_sumber
    string status_kaitan
  }
  fakta_sertifikat {
    string nomor_sertifikat PK
    uuid permohonan_id FK
    uuid batch_impor_id FK
    bigint baris_impor_id FK
  }

  laboratorium o|--o{ batch_impor : scoped_to
  batch_impor ||--o{ baris_impor : contains
  laboratorium o|--o{ katalog_layanan : has
  batch_impor ||--o{ katalog_layanan : sourced_from
  laboratorium o|--o{ permohonan_layanan : handles
  katalog_layanan o|--o{ permohonan_layanan : describes
  batch_impor ||--o{ permohonan_layanan : sourced_from
  permohonan_layanan o|--o{ aktivitas_layanan : has
  batch_impor ||--o{ aktivitas_layanan : sourced_from
  permohonan_layanan o|--o| fakta_sertifikat : published_as
  batch_impor ||--o{ fakta_sertifikat : sourced_from
  baris_impor ||--o| fakta_sertifikat : primary_row
```

`permohonan_layanan` adalah butir pendaftaran, termasuk yang belum bersertifikat; `(sumber, id_sumber)` unik. Nomor order tidak unik dalam dump SPARTA. `aktivitas_layanan` menyimpan satu kejadian per `(sumber, tabel_sumber, id_sumber)` dan mengizinkan `permohonan_id` kosong untuk baris sumber yang tidak mempunyai induk dalam dump. `fakta_sertifikat` berisi **12.082** sertifikat yang sudah dipublikasikan dari workbook, bukan seluruh **12.660** nomor pada dump. Kedua angka tidak dijumlahkan.

Grafik aktivitas memakai `aktivitas_layanan` dan membatasi perhitungan pada sertifikat 2026 yang telah dipublikasikan. Proyeksi workbook lama `service_activity_facts` dihapus setelah API beralih; 7.560 baris asalnya tetap ada di `baris_impor` sebagai jejak sumber, bukan parameter bisnis kedua.

## Data milik laboratorium dan publikasi

```mermaid
erDiagram
  laboratorium { uuid id PK }
  pengguna { uuid id PK }
  batch_impor { uuid id PK }
  alat_laboratorium {
    uuid id PK
    uuid laboratorium_id FK
    uuid pengguna_penanggung_jawab_id FK
    string kode_alat UK
  }
  kalibrasi_alat {
    uuid id PK
    uuid alat_laboratorium_id FK
  }
  pemeliharaan_alat {
    uuid id PK
    uuid alat_laboratorium_id FK
  }
  lampiran {
    uuid id PK
    uuid alat_laboratorium_id FK
    uuid batch_impor_id FK
  }
  catatan_portal {
    uuid id PK
    uuid laboratorium_id FK
    uuid pengguna_pemilik_id FK
  }
  definisi_metrik_portal {
    uuid id PK
    string kode UK
  }
  publikasi_metrik_portal {
    uuid id PK
    uuid definisi_metrik_id FK
    uuid laboratorium_id FK
    uuid disetujui_oleh_pengguna_id FK
  }
  lingkup_layanan {
    uuid id PK
    uuid laboratorium_id FK
  }
  kemampuan_cmc {
    uuid id PK
    uuid laboratorium_id FK
  }
  publikasi_pengetahuan {
    uuid id PK
    uuid laboratorium_id FK
  }

  laboratorium ||--o{ alat_laboratorium : owns
  pengguna o|--o{ alat_laboratorium : custodian
  alat_laboratorium ||--o{ kalibrasi_alat : calibrated
  alat_laboratorium ||--o{ pemeliharaan_alat : maintained
  alat_laboratorium o|--o{ lampiran : media
  batch_impor o|--o{ lampiran : file
  laboratorium o|--o{ catatan_portal : reports
  pengguna o|--o{ catatan_portal : owns
  definisi_metrik_portal ||--o{ publikasi_metrik_portal : defines
  laboratorium o|--o{ publikasi_metrik_portal : scoped_to
  pengguna o|--o{ publikasi_metrik_portal : approves
  laboratorium ||--o{ lingkup_layanan : offers
  laboratorium ||--o{ kemampuan_cmc : submits
  laboratorium o|--o{ publikasi_pengetahuan : publishes
```

Pada pemeriksaan Oracle 28 September 2026, tabel domain laboratorium dan publikasi pada diagram ketiga belum memiliki baris; `laboratorium`, `pengguna`, dan `batch_impor` hanya ditampilkan ulang sebagai induk relasi dan sudah berisi data. `alat_laboratorium` dan media disiapkan untuk data yang memang tidak ada di SPARTA; riwayat `kalibrasi_alat` menjadi akar tanggal/sertifikat kalibrasi aset sehingga tiga kolom ringkasan yang redundan pada `alat_laboratorium` dihapus. Model MRB dan publikasi menyimpan fakta atau indikator yang kelak harus tervalidasi. Kekosongan itu bukan data dummy dan tidak boleh diisi dengan angka contoh. Empat belas tabel workflow prototipe tanpa baris dan tanpa pembaca/penulis aplikasi telah dihapus dalam migrasi `202609280002_prune_unused_workflow`.
