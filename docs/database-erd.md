# Diagram relasi database SATU SNSU

Sumber: [`database/schema.prisma`](../database/schema.prisma), sesudah migrasi 28 September 2026. Nama pada diagram adalah nama tabel PostgreSQL. Garis hanya menunjukkan *foreign key* yang benar-benar ada; kolom `source_*`, nomor order, dan `import_rows.target_entity_id` bukan relasi paksa. Tiga diagram ini bersama-sama mencakup 26 model aplikasi. `_prisma_migrations` adalah tabel teknis migrasi.

## Akses dan organisasi

```mermaid
erDiagram
  laboratories {
    uuid id PK
    string code UK
    string directorate_code
  }
  users {
    uuid id PK
    string username UK
    string account_status
  }
  roles {
    uuid id PK
    string code UK
  }
  applications {
    uuid id PK
    uuid laboratory_id FK
    string code UK
  }
  user_lab_memberships {
    uuid user_id PK,FK
    uuid laboratory_id PK,FK
  }
  access_grants {
    uuid id PK
    uuid user_id FK
    uuid application_id FK
    uuid role_id FK
    uuid granted_by_id FK
  }
  refresh_sessions {
    uuid id PK
    uuid user_id FK
    uuid application_id FK
    string token_hash UK
  }
  auth_events {
    bigint id PK
    uuid user_id FK
    uuid application_id FK
  }
  audit_events {
    bigint id PK
    uuid actor_user_id FK
  }

  laboratories o|--o{ applications : owns
  laboratories ||--o{ user_lab_memberships : membership
  users ||--o{ user_lab_memberships : membership
  users ||--o{ access_grants : receives
  users o|--o{ access_grants : grants
  applications ||--o{ access_grants : allows
  roles ||--o{ access_grants : assigns
  users ||--o{ refresh_sessions : has
  applications o|--o{ refresh_sessions : scopes
  users o|--o{ auth_events : signs_in
  applications o|--o{ auth_events : context
  users o|--o{ audit_events : acts
```

## Asal data dan fakta layanan

```mermaid
erDiagram
  laboratories {
    uuid id PK
  }
  import_batches {
    uuid id PK
    uuid laboratory_id FK
    string source_system
    string file_checksum
  }
  import_rows {
    bigint id PK
    uuid import_batch_id FK
    json raw_data
    string target_entity_id
  }
  katalog_layanan {
    uuid id PK
    uuid laboratory_id FK
    uuid import_batch_id FK
    string sumber
    string id_sumber
  }
  permohonan_layanan {
    uuid id PK
    uuid laboratory_id FK
    uuid katalog_layanan_id FK
    uuid import_batch_id FK
    string sumber
    string id_sumber
    string no_order
  }
  aktivitas_layanan {
    uuid id PK
    uuid permohonan_id FK
    uuid import_batch_id FK
    string tabel_sumber
    string id_sumber
    string status_kaitan
  }
  certificate_facts {
    string certificate_number PK
    uuid permohonan_id FK
    uuid import_batch_id FK
    bigint import_row_id FK
  }
  service_activity_facts {
    uuid id PK
    bigint import_row_id FK
    string certificate_number FK
  }

  laboratories o|--o{ import_batches : scoped_to
  import_batches ||--o{ import_rows : contains
  laboratories o|--o{ katalog_layanan : has
  import_batches ||--o{ katalog_layanan : sourced_from
  laboratories o|--o{ permohonan_layanan : handles
  katalog_layanan o|--o{ permohonan_layanan : describes
  import_batches ||--o{ permohonan_layanan : sourced_from
  permohonan_layanan o|--o{ aktivitas_layanan : has
  import_batches ||--o{ aktivitas_layanan : sourced_from
  permohonan_layanan o|--o| certificate_facts : published_as
  import_batches ||--o{ certificate_facts : sourced_from
  import_rows ||--o| certificate_facts : primary_row
  import_rows ||--o| service_activity_facts : primary_row
  certificate_facts o|--o{ service_activity_facts : linked_to
```

`permohonan_layanan` adalah butir pendaftaran, termasuk yang belum bersertifikat; `(sumber, id_sumber)` unik. Nomor order tidak unik dalam dump SPARTA. `aktivitas_layanan` menyimpan satu kejadian per `(sumber, tabel_sumber, id_sumber)` dan mengizinkan `permohonan_id` kosong untuk baris sumber yang tidak mempunyai induk dalam dump. `certificate_facts` berisi **12.082** sertifikat yang sudah dipublikasikan dari workbook, bukan seluruh **12.660** nomor pada dump. Kedua angka tidak dijumlahkan.

`service_activity_facts` berisi **7.560** kejadian dari workbook untuk API aktivitas lama. Kejadian ini dapat beririsan dengan `aktivitas_layanan` dari dump. Keduanya tidak boleh dijumlahkan; tabel lama baru dapat dilepas setelah pencocokan identitas kejadian dan transisi API tervalidasi. `import_rows` tetap menyimpan baris sumber, bukan parameter bisnis kedua.

## Data milik laboratorium dan publikasi

```mermaid
erDiagram
  laboratories { uuid id PK }
  users { uuid id PK }
  import_batches { uuid id PK }
  lab_assets {
    uuid id PK
    uuid laboratory_id FK
    uuid custodian_user_id FK
    string asset_code UK
  }
  asset_calibrations {
    uuid id PK
    uuid lab_asset_id FK
  }
  asset_maintenance {
    uuid id PK
    uuid lab_asset_id FK
  }
  attachments {
    uuid id PK
    uuid lab_asset_id FK
    uuid import_batch_id FK
  }
  portal_records {
    uuid id PK
    uuid laboratory_id FK
    uuid owner_user_id FK
  }
  portal_metric_definitions {
    uuid id PK
    string code UK
  }
  portal_metric_publications {
    uuid id PK
    uuid metric_definition_id FK
    uuid laboratory_id FK
    uuid approved_by_user_id FK
  }
  service_scopes {
    uuid id PK
    uuid laboratory_id FK
  }
  cmc_capabilities {
    uuid id PK
    uuid laboratory_id FK
  }
  knowledge_publications {
    uuid id PK
    uuid laboratory_id FK
  }

  laboratories ||--o{ lab_assets : owns
  users o|--o{ lab_assets : custodian
  lab_assets ||--o{ asset_calibrations : calibrated
  lab_assets ||--o{ asset_maintenance : maintained
  lab_assets o|--o{ attachments : media
  import_batches o|--o{ attachments : file
  laboratories o|--o{ portal_records : reports
  users o|--o{ portal_records : owns
  portal_metric_definitions ||--o{ portal_metric_publications : defines
  laboratories o|--o{ portal_metric_publications : scoped_to
  users o|--o{ portal_metric_publications : approves
  laboratories ||--o{ service_scopes : offers
  laboratories ||--o{ cmc_capabilities : submits
  laboratories o|--o{ knowledge_publications : publishes
```

Pada pemeriksaan Oracle 28 September 2026, tabel domain laboratorium dan publikasi pada diagram ketiga belum memiliki baris; `laboratories`, `users`, dan `import_batches` hanya ditampilkan ulang sebagai induk relasi dan sudah berisi data. `lab_assets` dan media disiapkan untuk data yang memang tidak ada di SPARTA; model MRB dan publikasi menyimpan fakta atau indikator yang kelak harus tervalidasi. Kekosongan itu bukan data dummy dan tidak boleh diisi dengan angka contoh. Empat belas tabel workflow prototipe tanpa baris dan tanpa pembaca/penulis aplikasi telah dihapus dalam migrasi `202609280002_prune_unused_workflow`.
