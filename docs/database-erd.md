# Diagram relasi database SATU SNSU

Sumber: [`database/schema.prisma`](../database/schema.prisma), 27 September 2026. Diagram dibagi menurut area agar terbaca. Entitas yang muncul berulang tetap tabel yang sama. Kolom yang ditampilkan adalah kunci dan contoh atribut penting, bukan semua kolom. Simbol PK pada `UserLabMembership` menandai kunci gabungan.

## Akses dan organisasi

```mermaid
erDiagram
    Laboratory {
        string id PK
        string code
        string name
        enum directorateCode
        datetime createdAt
        datetime updatedAt
    }
    User {
        string id PK
        string username
        string displayName
        string jobTitle
        enum accountStatus
        datetime lastLoginAt
    }
    Role {
        string id PK
        string code
        string name
        string description
        datetime createdAt
    }
    Application {
        string id PK
        string laboratoryId FK
        string code
        string name
        enum applicationType
        datetime createdAt
        datetime updatedAt
    }
    UserLabMembership {
        string userId PK
        string laboratoryId PK
        string membershipTitle
        datetime startsAt
        datetime endsAt
        datetime createdAt
    }
    AccessGrant {
        string id PK
        string userId FK
        string applicationId FK
        string roleId FK
        string grantedById FK
        datetime createdAt
        datetime updatedAt
    }
    RefreshSession {
        string id PK
        string userId FK
        string applicationId FK
        datetime issuedAt
        datetime expiresAt
        datetime revokedAt
    }
    AuthEvent {
        bigint id PK
        string userId FK
        string applicationId FK
        string usernameAttempted
        json metadata
        datetime occurredAt
    }
    AuditEvent {
        bigint id PK
        string actorUserId FK
        string laboratoryId
        string action
        json beforeData
        json afterData
        datetime occurredAt
    }
    Laboratory o|--o{ Application : "laboratoryId"
    User ||--o{ UserLabMembership : "userId"
    Laboratory ||--o{ UserLabMembership : "laboratoryId"
    User ||--o{ AccessGrant : "userId"
    Application ||--o{ AccessGrant : "applicationId"
    Role ||--o{ AccessGrant : "roleId"
    User o|--o{ AccessGrant : "grantedById"
    User ||--o{ RefreshSession : "userId"
    Application o|--o{ RefreshSession : "applicationId"
    User o|--o{ AuthEvent : "userId"
    Application o|--o{ AuthEvent : "applicationId"
    User o|--o{ AuditEvent : "actorUserId"
```

## Layanan dan laboratorium

```mermaid
erDiagram
    CustomerOrganization {
        string id PK
        string code
        string name
        string normalizedName
        string organizationType
        string externalCode
    }
    CustomerContact {
        string id PK
        string customerOrganizationId FK
        string fullName
        string mobilePhone
        string telephone
        datetime createdAt
        datetime updatedAt
    }
    LabAsset {
        string id PK
        string laboratoryId FK
        string custodianUserId FK
        string assetCode
        string name
        string category
        string serialNumber
        string location
    }
    AssetCalibration {
        string id PK
        string labAssetId FK
        datetime calibratedAt
        datetime nextDueAt
        string certificateNumber
        datetime createdAt
    }
    AssetMaintenance {
        string id PK
        string labAssetId FK
        datetime maintenanceAt
        string description
        datetime nextDueAt
        datetime createdAt
    }
    ServiceOrder {
        string id PK
        string customerOrganizationId FK
        string orderNumber
        string registrationNumber
        string customerOwnerName
        datetime registeredAt
        string confirmationStatus
    }
    CustomerInstrument {
        string id PK
        string customerOrganizationId FK
        string ownerName
        string equipmentName
        string normalizedEquipmentName
        string serialNumber
        json metadata
    }
    ServiceOrderItem {
        string id PK
        string serviceOrderId FK
        string laboratoryId FK
        string customerInstrumentId FK
        string pnbpCode
        datetime targetArrivalAt
        datetime targetCompletionAt
        bigint estimatedPriceRupiah
        bigint billedPriceRupiah
    }
    CalibrationJob {
        string id PK
        string serviceOrderItemId FK
        string laboratoryId FK
        enum status
        datetime receivedUpkAt
        string visualInspectionNotes
        datetime receivedLabAt
        datetime checkedLabAt
    }
    StaffAssignment {
        string id PK
        string calibrationJobId FK
        string userId FK
        enum assignmentRole
        datetime assignedAt
        datetime completedAt
    }
    WorkflowEvent {
        string id PK
        string serviceOrderItemId FK
        enum previousStatus
        enum newStatus
        datetime occurredAt
    }
    TargetChange {
        string id PK
        string serviceOrderItemId FK
        datetime previousTargetAt
        datetime newTargetAt
        string reason
        string changedByName
        datetime changedAt
    }
    Report {
        string id PK
        string calibrationJobId FK
        string authorUserId FK
        string verifierUserId FK
        string approverUserId FK
        string reportNumber
        int version
        enum status
        datetime draftedAt
        datetime verifiedAt
    }
    Certificate {
        string id PK
        string serviceOrderItemId FK
        string reportId FK
        string approvedByUserId FK
        string certificateNumber
        enum status
        datetime issuedAt
        datetime createdAt
        datetime updatedAt
    }
    CertificateRevision {
        string id PK
        string certificateId FK
        int revisionNumber
        string reason
        string requestedByName
        datetime revisedAt
    }
    BillingEvent {
        string id PK
        string serviceOrderId FK
        string billingNumber
        enum status
        bigint amountRupiah
        datetime billedAt
        datetime paymentProofAt
    }
    SurveyParticipation {
        string id PK
        string serviceOrderItemId FK
        datetime submittedAt
        json responseData
        datetime createdAt
    }
    Attachment {
        string id PK
        string serviceOrderItemId FK
        string customerInstrumentId FK
        string labAssetId FK
        string reportId FK
        string certificateId FK
        string importBatchId FK
        string fileName
        string mediaType
        datetime createdAt
    }
    Laboratory {
        string id PK
        string code
        string name
        enum directorateCode
        datetime createdAt
        datetime updatedAt
    }
    User {
        string id PK
        string username
        string displayName
        string jobTitle
        enum accountStatus
        datetime lastLoginAt
    }
    ImportBatch {
        string id PK
        string laboratoryId FK
        string sourceSystem
        string originalFileName
        enum status
        datetime uploadedAt
        datetime appliedAt
    }
    CustomerOrganization ||--o{ CustomerContact : "customerOrganizationId"
    Laboratory ||--o{ LabAsset : "laboratoryId"
    User o|--o{ LabAsset : "custodianUserId"
    LabAsset ||--o{ AssetCalibration : "labAssetId"
    LabAsset ||--o{ AssetMaintenance : "labAssetId"
    CustomerOrganization o|--o{ ServiceOrder : "customerOrganizationId"
    CustomerOrganization o|--o{ CustomerInstrument : "customerOrganizationId"
    ServiceOrder ||--o{ ServiceOrderItem : "serviceOrderId"
    Laboratory ||--o{ ServiceOrderItem : "laboratoryId"
    CustomerInstrument o|--o{ ServiceOrderItem : "customerInstrumentId"
    ServiceOrderItem ||--o| CalibrationJob : "serviceOrderItemId"
    Laboratory ||--o{ CalibrationJob : "laboratoryId"
    CalibrationJob ||--o{ StaffAssignment : "calibrationJobId"
    User ||--o{ StaffAssignment : "userId"
    ServiceOrderItem ||--o{ WorkflowEvent : "serviceOrderItemId"
    ServiceOrderItem ||--o{ TargetChange : "serviceOrderItemId"
    CalibrationJob ||--o{ Report : "calibrationJobId"
    User o|--o{ Report : "authorUserId"
    User o|--o{ Report : "verifierUserId"
    User o|--o{ Report : "approverUserId"
    ServiceOrderItem ||--o| Certificate : "serviceOrderItemId"
    Report o|--o{ Certificate : "reportId"
    User o|--o{ Certificate : "approvedByUserId"
    Certificate ||--o{ CertificateRevision : "certificateId"
    ServiceOrder ||--o{ BillingEvent : "serviceOrderId"
    ServiceOrderItem ||--o| SurveyParticipation : "serviceOrderItemId"
    ServiceOrderItem o|--o{ Attachment : "serviceOrderItemId"
    CustomerInstrument o|--o{ Attachment : "customerInstrumentId"
    LabAsset o|--o{ Attachment : "labAssetId"
    Report o|--o{ Attachment : "reportId"
    Certificate o|--o{ Attachment : "certificateId"
    ImportBatch o|--o{ Attachment : "importBatchId"
```

## Impor dan fakta analitik

```mermaid
erDiagram
    ImportBatch {
        string id PK
        string laboratoryId FK
        string sourceSystem
        string originalFileName
        enum status
        datetime uploadedAt
        datetime appliedAt
    }
    ImportRow {
        bigint id PK
        string importBatchId FK
        int sourceRowNumber
        json rawData
        json normalizedData
        string validationState
        json validationErrors
    }
    CertificateFact {
        string certificateNumber PK
        string importBatchId FK
        bigint importRowId FK
        string registrationNumber
        string orderNumber
        string measurementField
        string workflowStatusText
        enum directorateCode
    }
    ServiceActivityFact {
        string id PK
        bigint importRowId FK
        string certificateNumber FK
        string kind
        date eventOn
        string actorName
        string joinStatus
        bigint amountRupiah
    }
    Laboratory {
        string id PK
        string code
        string name
        enum directorateCode
        datetime createdAt
        datetime updatedAt
    }
    Laboratory o|--o{ ImportBatch : "laboratoryId"
    ImportBatch ||--o{ ImportRow : "importBatchId"
    ImportBatch ||--o{ CertificateFact : "importBatchId"
    ImportRow ||--o| CertificateFact : "importRowId"
    ImportRow ||--o| ServiceActivityFact : "importRowId"
    CertificateFact o|--o{ ServiceActivityFact : "certificateNumber"
```

## Konten dan indikator

```mermaid
erDiagram
    PortalRecord {
        string id PK
        string laboratoryId FK
        string ownerUserId FK
        enum section
        enum category
        string title
        string description
        string organizationName
    }
    PortalMetricDefinition {
        string id PK
        string code
        enum section
        enum category
        string name
        string description
    }
    PortalMetricPublication {
        string id PK
        string metricDefinitionId FK
        string laboratoryId FK
        string approvedByUserId FK
        datetime periodStart
        datetime periodEnd
        enum status
        string sourceDescription
        datetime approvedAt
    }
    ServiceScope {
        string id PK
        string laboratoryId FK
        string scopeCode
        string name
        enum accreditationState
        string accreditationNumber
        datetime accreditedAt
    }
    CmcCapability {
        string id PK
        string laboratoryId FK
        string capabilityCode
        string title
        string measurementField
        enum recognitionState
        datetime proposedAt
    }
    KnowledgePublication {
        string id PK
        string laboratoryId FK
        enum directorateCode
        enum publicationType
        string title
        string documentNumber
        string publicationUrl
    }
    Laboratory {
        string id PK
        string code
        string name
        enum directorateCode
        datetime createdAt
        datetime updatedAt
    }
    User {
        string id PK
        string username
        string displayName
        string jobTitle
        enum accountStatus
        datetime lastLoginAt
    }
    Laboratory o|--o{ PortalRecord : "laboratoryId"
    User o|--o{ PortalRecord : "ownerUserId"
    PortalMetricDefinition ||--o{ PortalMetricPublication : "metricDefinitionId"
    Laboratory o|--o{ PortalMetricPublication : "laboratoryId"
    User o|--o{ PortalMetricPublication : "approvedByUserId"
    Laboratory ||--o{ ServiceScope : "laboratoryId"
    Laboratory ||--o{ CmcCapability : "laboratoryId"
    Laboratory o|--o{ KnowledgePublication : "laboratoryId"
```

## Batas relasi analitik

`CertificateFact` mengacu ke `ImportBatch` dan `ImportRow` melalui kunci asing. `certificateNumber` menjadi identitas tunggal lintas berkas. Hubungannya dengan `Certificate` operasional bersifat **pencocokan bisnis berdasarkan nomor sertifikat**, belum kunci asing; jangan menjumlahkan dua tabel tersebut tanpa deduplikasi. `ImportRow.rawData` mempertahankan kolom asal yang berubah antar sumber. `ServiceActivityFact` menyimpan satu kejadian per baris impor: baris ambigu atau tanpa pasangan tetap ada, tetapi tidak dihitung sebagai aktivitas sertifikat. Setiap impor SPARTA berikutnya harus mengisi fakta aktivitas sebelum dasbor memakainya. `PortalMetricPublication` menyimpan angka agregat yang disetujui, bukan transaksi layanan; indeks uniknya memperlakukan `laboratoryId` kosong sebagai satu cakupan direktorat.
