export type AdminSection = "overview" | "imports" | "issues" | "system";
export type AdminTone = "neutral" | "good" | "warning" | "error" | "working";
export type AdminCheck = { key: string; label: string; status: string; message: string; checkedAt?: string | null };
export type AdminEvent = {
  id: string; occurredAt: string; eventType: string; status: string; stage: string;
  message: string; jobId?: string | null; metadata?: Record<string, unknown>;
};
export type AdminIssue = {
  fingerprint: string; revision: number;
  id: string; title: string; feature: string; code: string;
  count: number; lastAt: string; status: string;
  jobId?: string | null; requestId?: string | null;
};
export type AdminImport = {
  id: string; fileName: string; fileSize: number; checksum: string;
  status: string; stage: string; createdAt: string; updatedAt: string; finishedAt?: string | null;
  attempt: number; progressCompleted: number; progressTotal?: number | null; progressUnit: string;
  errorCode?: string | null; errorMessage?: string | null;
  knownBatch?: { id: string; status: string; appliedAt?: string | null } | null;
  report?: {
    format: string; classification: string; tables: number; dataTables: number;
    insertStatements: number; schemaOnly: boolean; warnings: string[];
    findings: { name: string; hasData: boolean; insertStatements: number }[];
  } | null;
};
export type AdminPage<T> = { items: T[]; total: number; page: number; pageSize: number };
export type AdminDatasetDiff = { table: string; before: number; after: number; added: number; changed: number; unchanged: number; missing: number; deleted: number; identityKind: string };
export type SpartaPreviewBackup = { uploadId: string; name: string; checksum: string; tables: number };
export type SpartaMatchKind = "matched" | "conflict" | "v1-only" | "v2-only" | "unclear";
export type SpartaMonitoring = { sourceId: string; stage: number; target: number; realization: number; status: string };
export type SpartaPreviewOrder = {
  sourceId: string; order: string; registration?: string; certificate: string; registered: string; authorized: string;
  sourceStatus: string; statusCode?: string; lab?: string; resolvedLab?: { slug: string; name: string };
  milestones?: Record<string, string>; monitoring?: SpartaMonitoring[];
};
export type SpartaReconciliationRow = {
  kind: SpartaMatchKind; match?: "certificate" | "source-id-and-order"; v1: SpartaPreviewOrder | null; v2: SpartaPreviewOrder | null;
  applicationId?: string; changes?: string[];
};
export type SpartaReconciliation = {
  v1: Omit<SpartaPreviewBackup, "uploadId"> & { uploadId?: string; publishedBatchId?: string }; v2: SpartaPreviewBackup; v1Orders: number; v2Orders: number; monitoringRows: number; unmappedV2Lab: number;
  counts: Partial<Record<SpartaMatchKind, number>>; certificatePairs: number; certificatesV1Only: number; certificatesV2Only: number;
  registrationDateDiffs: number; authorizationDiffs: number;
  pilot: { from: string; through: string; orders: number; completeReview: number; stages: { id: number; label: string; days: number | null; covered: number; within: number; late: number }[] };
};
export type AdminCandidate = {
  id: string; uploadId: string; adapter: string; state: string; phase: string; attempt: number; processed: number;
  v1UploadId?: string | null;
  baselineBatchId: string | null; baselineRevision: number; mappingRevision: number; stale: boolean; published?: boolean;
  createdAt: string; updatedAt: string; finishedAt: string | null; errorCode: string | null; errorMessage: string | null;
  extraction: { version?: string; rows?: number; includedRows?: number; fullStructure?: boolean; tables?: { name: string; rows: number; included: number; identityKind: string; decision: string }[] };
  comparison: { datasets?: AdminDatasetDiff[]; includedRows?: number; sourceRows?: number; protected?: string[]; affectedPages?: string[]; reconciliation?: SpartaReconciliation };
};

export const spartaCombinedSourceAdapter = "sparta-v1-v2-publication-v1";
export const spartaV2UpdateAdapter = "sparta-v2-update-v1";

export function adminSpartaLayout(report: NonNullable<AdminImport["report"]>): "v2" | "v1-expanded" | "legacy" {
  if (report.tables === 128 && report.findings.some(table => table.name === "kalibrasi" && table.hasData)) return "v2";
  if (report.tables === 96 && report.findings.some(table => table.name === "tb_pendaftarankalibrasi" && table.hasData)) return "v1-expanded";
  return "legacy";
}

export async function readAdminPreview<T>(response: Response): Promise<T> {
  const data = await response.json().catch(() => null);
  if (!response.ok) throw new Error(adminErrorMessage(data?.error || "Tindakan belum dapat diselesaikan.", response.headers.get("X-Request-ID"), data));
  if (!data) throw new Error("Hasil belum dapat dibaca.");
  return data as T;
}
export type AdminValidation = { rule: string; severity: "BLOCK" | "WARNING" | "INFO"; table: string | null; affected: number; sampleKeys: number[]; message: string };
export type AdminOverview = {
  checks: AdminCheck[];
  activeSource: { fileName: string; checksum: string; appliedAt?: string | null; sourceAsOf?: string | null; known: boolean } | null;
  recentJobs: AdminImport[]; issues: AdminIssue[];
  telemetry: {
    startedAt?: string | null; complete: boolean; dropped: number; requests: number | null; errors: number | null;
    series: { at: string; requests: number; errors: number; p50Ms?: number | null; p95Ms?: number | null }[];
    latencyApproximate?: boolean; latencyOverflowMs?: number;
  };
  usage?: { startedAt: string | null; counts: { pageViews: number; frontendErrors: number; exportRequests: number } | null; complete: boolean; definition: string; pages: { page: string; views: number; errors: number; exports: number }[] } | null;
  mode: string;
};
export type AdminSystem = {
  checks: AdminCheck[]; capabilities: { key: string; label: string; status: string; message: string }[];
  limits: { revision: number; maxUploadBytes: number; retentionDays: number; storageQuotaBytes: number; maxFiles: number }; version: string; mode: string;
  serverUploadCeiling: number; storageUsage: { files: number; bytes: number } | null;
  permissions: { maintenance: boolean; publish: boolean; rollback: boolean };
  host: { observedAt: string; freeDiskBytes: number; availableMemoryBytes: number; release: { version?: string } | null; backup: { status?: string; verifiedAt?: string } | null } | null;
};

export const adminSections: { key: AdminSection; href: string; label: string }[] = [
  { key: "overview", href: "/admin-data", label: "Ringkasan" },
  { key: "imports", href: "/admin-data/imports", label: "Pembaruan Data" },
  { key: "issues", href: "/admin-data/issues", label: "Masalah & Log" },
  { key: "system", href: "/admin-data/system", label: "Sistem" },
];

const jobLabels: Record<string, string> = {
  source_operations: "Operasi sumber", queued: "Dalam antrean", running: "Sedang diproses", inspected: "Pemeriksaan selesai",
  failed: "Gagal", cancelled: "Dibatalkan", uploaded: "File diterima", inspecting: "Memeriksa isi SQL",
  complete: "Selesai", healthy: "Normal", ok: "Normal", available: "Tersedia", ready: "Siap",
  unavailable: "Belum tersedia", unknown: "Belum diketahui", warning: "Perlu diperiksa",
  degraded: "Perlu diperiksa", error: "Gagal", new: "Baru", open: "Perlu ditangani",
  resolved: "Selesai", info: "Informasi", inspection_only: "Pemeriksaan saja", cancel_requested: "Pembatalan diminta",
  recognized_mariadb_sql: "SQL MariaDB dikenali", partial: "Cakupan sebagian", applied: "Diterapkan",
  blocked: "Penerapan ditahan", extracting: "Menyiapkan data", compared: "Perbandingan selesai",
  in_progress: "Ditangani", waiting_source: "Menunggu sumber", waiting_developer: "Menunggu pengembang",
};
const eventLabels: Record<string, string> = {
  "admin_data.upload": "File diterima", "admin_data.duplicate": "File sudah tercatat",
  "admin_data.retry": "Pemeriksaan diulang", "admin_data.cancel": "Pembatalan diminta",
  "admin_data.recovered": "Pemeriksaan dilanjutkan", "admin_data.started": "Pemeriksaan dimulai",
  "admin_data.finished": "Pemeriksaan berakhir", "request.error": "Request gagal", "telemetry.gap": "Cakupan log tidak lengkap",
};
export function adminEventLabel(value: string): string { return eventLabels[value] || value; }
export function adminRemedy(code: string): { text: string; system?: boolean } {
  if (["HOST_OBSERVATION_UNAVAILABLE", "HOST_OBSERVATION_STALE", "HOST_OBSERVATION_INVALID", "BUILD_COORDINATION_UNAVAILABLE", "BACKUP_PROOF_REQUIRED"].includes(code)) return { text: "Periksa receipt dan konfigurasi pada Sistem. Setelah pengamatan/backup tersedia, jalankan tindakan kembali.", system: true };
  if (["HOST_CAPACITY_LOW", "PIPELINE_STORAGE_LIMIT", "PREVIEW_CAPACITY", "STORAGE_QUOTA", "STORAGE_CAPACITY_LOW"].includes(code)) return { text: "Periksa kapasitas dan pratinjau pembersihan artefak teknis pada Sistem, lalu coba kembali.", system: true };
  if (code === "BUILD_IN_PROGRESS") return { text: "Tunggu build rilis selesai, kemudian jalankan tindakan kembali." };
  if (["PREVIEW_STALE", "MAPPING_CHANGED", "PREVIEW_EXPIRED"].includes(code)) return { text: "Buka pekerjaan dan buat pratinjau ulang dari sumber aktif terbaru sebelum menerapkan." };
  if (["LOCAL_DEPENDENCY_CONFLICT", "LOCAL_OWNERSHIP_CONFLICT", "ROLLBACK_DEPENDENCY_CONFLICT", "ROLLBACK_FEEDBACK_CONFLICT"].includes(code)) return { text: "Cocokkan sumber dengan pemilik data terkait. Gunakan backup yang sesuai; relasi dan catatan lokal tidak dipindahkan otomatis." };
  if (code === "ACCESS_REVOKED") return { text: "Periksa hak pelaksana. Admin yang berhak dapat memulai tindakan baru dari pekerjaan ini." };
  if (["EXTRACTION_FAILED", "INSPECTION_FAILED"].includes(code)) return { text: "Periksa hasil pemeriksaan backup dan kontrak struktur. Unggah file lengkap atau gunakan Periksa ulang bila file tersedia." };
  return { text: "Periksa bukti kejadian dan pekerjaan terkait. Ulangi pemeriksaan jika sesuai; unduh diagnosis untuk masalah yang memerlukan pengembang." };
}
export function adminErrorMessage(message: string, headerReference: unknown, body: unknown): string {
  const bodyReference = typeof body === "object" && body !== null && "requestId" in body ? body.requestId : null;
  const reference = [headerReference, bodyReference].find(value => typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value));
  return message + (reference ? ` Referensi request: ${reference}.` : "");
}
export function adminStatus(value: string): string { return jobLabels[value.toLowerCase()] || value || "Belum diketahui"; }
export function adminTone(value: string): AdminTone {
  const key = value.toLowerCase();
  if (["failed", "error", "critical", "down"].includes(key)) return "error";
  if (["running", "queued", "uploaded", "inspecting"].includes(key)) return "working";
  if (["warning", "degraded", "new", "open", "blocked"].includes(key)) return "warning";
  if (["healthy", "ok", "available", "ready", "inspected", "complete", "resolved", "applied"].includes(key)) return "good";
  return "neutral";
}
export function adminJobActive(job: Pick<AdminImport, "status">): boolean { return ["queued", "running"].includes(job.status); }
export function adminJobRetryable(job: Pick<AdminImport, "status">): boolean { return ["failed", "cancelled"].includes(job.status); }
export function adminHasCompleteReport(job: Pick<AdminImport, "status" | "report">): job is Pick<AdminImport, "status" | "report"> & { report: NonNullable<AdminImport["report"]> } {
  return job.status === "inspected" && !!job.report;
}
export function adminBytes(value: number | undefined | null): string {
  if (value === undefined || value === null || !Number.isFinite(value) || value < 0) return "Belum diketahui";
  if (value < 1024) return `${value.toLocaleString("id-ID")} byte`;
  return `${(value / (1024 ** (value >= 1024 ** 3 ? 3 : value >= 1024 ** 2 ? 2 : 1))).toLocaleString("id-ID", { maximumFractionDigits: 2 })} ${value >= 1024 ** 3 ? "GiB" : value >= 1024 ** 2 ? "MiB" : "KiB"}`;
}
export function adminDate(value?: string | null): string {
  if (!value || !Number.isFinite(Date.parse(value))) return "Belum diketahui";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta" }).format(new Date(value)) + " WIB";
}
export function adminFileError(file: { name: string; size: number }, maxBytes: number): string {
  if (!/\.sql$/i.test(file.name)) return "Pilih satu backup SPARTA berformat .sql.";
  if (file.size === 0) return "File ini kosong. Pilih backup yang berisi struktur dan data.";
  if (!Number.isSafeInteger(file.size) || file.size < 0) return "Ukuran file tidak dapat dibaca.";
  if (!Number.isFinite(maxBytes) || maxBytes <= 0) return "Batas unggah belum dapat diperiksa. Muat ulang kondisi sistem.";
  if (file.size > maxBytes) return `Ukuran file melampaui batas ${adminBytes(maxBytes)}.`;
  return "";
}
export function adminProgress(completed: number, total?: number | null): number | null {
  if (!Number.isFinite(completed) || completed < 0 || total === undefined || total === null || !Number.isFinite(total) || total <= 0) return null;
  return Math.round(Math.min(1, completed / total) * 100);
}
export function adminPageCount(total: number, pageSize: number): number {
  return Math.max(1, Math.ceil(Math.max(0, total) / Math.max(1, pageSize)));
}
