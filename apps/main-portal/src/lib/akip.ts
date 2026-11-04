export type AkipSection = "overview" | "indicators" | "ro" | "evidence" | "documents" | "imports";
export type AkipAccess = { canRead: boolean; canEdit: boolean; canReview: boolean; canPublish: boolean; aggregateOnly: boolean; scopes: string[] };
export type AkipKind = { code: string; label: string };
export type AkipAccessResponse = { access: AkipAccess; years: number[]; kinds: AkipKind[]; templates: { sheet: string; kind: string; description: string }[] };
export type AkipFilters = { year: number; period: string; scope: string };
export type AkipEvidence = { label: string; url?: string; reference: string; attachmentId?: string };
export type AkipAttachment = { id: string; scope: string; year: number; title: string; fileName: string; mediaType: string; checksum: string; size: number; recordedAt: string };
export type AkipAttachmentList = { rows: AkipAttachment[]; total: number; page: number; pageSize: number };
export type AkipWorkbench = { counts: Record<string, number>; rows: AkipRecord[] };
export type AkipData = {
  title: string; code?: string; unit?: string; target?: number | null; targetText?: string; reportedValue?: number | null; reportedTextValue?: string; value?: number | null; textValue?: string;
  numerator?: number | null; denominator?: number | null; baseline?: number | null; baselineYear?: number | null;
  definition?: string; definitionConfirmed?: boolean; basis?: string; sourceCutoff?: string; sourceReference?: string;
  notes?: string; status?: string; startDate?: string; endDate?: string; laboratory?: string; roCode?: string; componentCode?: string;
  planned?: number | null; realized?: number | null; evidence?: AkipEvidence[]; fields?: { name: string; value: string; cell: string; formula?: string }[]; work?: Record<string, string>;
};
export type AkipIndicator = {
  id: string; revision: number; versionId: string; code: string; title: string; scope: string; year: number; period: string; unit: string;
  target: number | null; targetText?: string; reportedValue: number | null; reportedTextValue?: string; value: number | null; textValue?: string; achievement: number | null;
  validationState: string; source: string; sourceCutoff: string | null; notes: string;
};
export type AkipSummary = {
  access: AkipAccess; year: number; period: string; scope: string; indicators: AkipIndicator[];
  counts: { records: number; published: number; reviewRequired: number; imports: number };
  coverage: { scope: string; kind: string; count: number }[]; notices: string[]; sourceReferences: string[];
  roSummary?: { scope: string; period: string; kind: string; roCode: string; componentCode: string; unit: string; stage: string; planned: number | null; realized: number | null; records: number }[];
};
export type AkipRecord = {
  id: string; kind: string; scope: string; year: number; period: string; sourceKey: string; revision: number; versionId: string;
  title: string; state: string; data: AkipData; source: string; updatedAt: string;
};
export type AkipVersion = { id: string; sequence: number; data: AkipData; source: string; recordedAt: string; reviewState: string; published: boolean; reviewable?: boolean; submittedBy?: string; sourceFileUrl?: string; sourceChecksum?: string };
export type AkipRecordDetail = { access: AkipAccess; record: AkipRecord; versions: AkipVersion[]; history: { id: string; action: string; note: string; recordedAt: string; actor: string }[] };
export type AkipRecordList = { access: AkipAccess; rows: AkipRecord[]; total: number; page: number; pageSize: number; kinds: AkipKind[] };
export type AkipBatchCounts = { new: number; changed: number; same: number; conflict: number; invalid: number; skipped: number; applied: number };
export type AkipBatch = { id: string; fileName: string; checksum: string; year: number; period: string; scope: string; status: string; revision: number; createdAt: string; counts: AkipBatchCounts; warnings: string[] };
export type AkipBatchList = { access: AkipAccess; rows: AkipBatch[]; total: number; page: number; pageSize: number };
export type AkipImportRow = { id: string; sheet: string; row: number; kind: string; scope: string; year: number; period: string; key: string; status: string; title: string; before: AkipData | null; after: AkipData | null; errors: string[]; warnings: string[]; recordId: string; baseRevision: number };
export type AkipImportDetail = { access: AkipAccess; batch: AkipBatch; rows: AkipImportRow[]; total: number; page: number; pageSize: number };

export const akipSections: { code: AkipSection; label: string; description: string }[] = [
  { code: "overview", label: "Ringkasan AKIP", description: "Status data kinerja dan pekerjaan yang dapat dilanjutkan." },
  { code: "indicators", label: "Indikator & Review", description: "Periksa target, nilai sumber, dan hasil review PK / IKU." },
  { code: "ro", label: "Rencana & Realisasi", description: "Kelola kegiatan dan anggaran menurut Rincian Output (RO)." },
  { code: "evidence", label: "Data Dukung", description: "Kelola catatan kegiatan dan bukti yang mendukung pelaporan." },
  { code: "documents", label: "Berkas AKIP", description: "Simpan dan gunakan kembali berkas pendukung pekerjaan." },
  { code: "imports", label: "Impor Excel", description: "Unggah workbook, periksa perubahan, lalu simpan pilihan sebagai draf." },
];
export const akipMonths = ["Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"];
export function akipHref(section: AkipSection, filters: AkipFilters) { return `/akip/${section}?${akipQuery(filters)}`; }
export function akipNavigationHref(section: AkipSection, params: { get: (key: string) => string | null }) {
  const query = new URLSearchParams();
  for (const key of ["year", "period", "scope"]) { const value = params.get(key); if (value) query.set(key, value); }
  return `/akip/${section}${query.size ? "?" + query : ""}`;
}
export function akipFilterIndicators(rows: AkipIndicator[], search: string, state: string) {
  const query = search.trim().toLocaleLowerCase("id-ID");
  return rows.filter(row => (!state || row.validationState === state) && (!query || [row.title, row.code, akipScopeLabel(row.scope)].some(value => value.toLocaleLowerCase("id-ID").includes(query))));
}
export const akipImportStates = ["NEW", "CHANGED", "SAME", "CONFLICT", "INVALID", "SKIPPED", "APPLIED"] as const;
export const akipReadonlyAccess: AkipAccess = { canRead: false, canEdit: false, canReview: false, canPublish: false, aggregateOnly: true, scopes: [] };
export const akipUploadLimit = 16 * 1024 * 1024;
export const akipAttachmentPath = (id: string) => /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(id) ? `/api/akip/attachments/${id}/file` : "";
export const akipFieldLabels: Record<string, string> = {
  title: "Judul", code: "Kode", unit: "Satuan", target: "Target", targetText: "Target kategori", reportedValue: "Nilai terlapor", reportedTextValue: "Kategori terlapor", value: "Nilai tervalidasi", textValue: "Kategori tervalidasi",
  numerator: "Pembilang", denominator: "Penyebut", baseline: "Baseline", baselineYear: "Tahun baseline", definition: "Definisi", definitionConfirmed: "Definisi dikonfirmasi", basis: "Dasar perhitungan",
  sourceCutoff: "Cakupan sampai", sourceReference: "Referensi sumber", notes: "Catatan", status: "Status pekerjaan", startDate: "Tanggal mulai", endDate: "Tanggal akhir", laboratory: "Laboratorium",
  roCode: "Kode RO", componentCode: "Kode komponen", planned: "Rencana", realized: "Realisasi", evidence: "Bukti pendukung", fields: "Isian sumber", work: "Isian pekerjaan",
};

export function akipScopeLabel(value: string) { return ({ MRB: "SNSU MRB", TK: "SNSU TK", SNSU: "Deputi SNSU" } as Record<string, string>)[value] || value || "Seluruh akses"; }
export function akipReviewState(value: string) {
  return ({ DRAFT: "Draf", PENDING: "Menunggu review", VERIFIED: "Terverifikasi", REJECTED: "Ditolak", PUBLISHED: "Dipublikasikan", NEW: "Baru", CHANGED: "Berubah", SAME: "Sama", CONFLICT: "Konflik", INVALID: "Tidak valid", SKIPPED: "Dilewati", APPLIED: "Diterapkan", PREVIEW: "Pratinjau", READY: "Siap direview", PARTIAL: "Diterapkan sebagian", INSPECTED: "Selesai diperiksa", MISSING: "Belum tersedia" } as Record<string, string>)[value] || value || "Belum diketahui";
}
export function akipWorkStatus(value?: string) { return value === "REPORTED" ? "Tercatat pada sumber" : value || "Perkembangan belum dicatat"; }
export function akipEventLabel(value: string) { return ({ SAVE: "Versi disimpan", SUBMIT: "Diajukan untuk review", REVIEW: "Review dicatat", PUBLISH: "Publikasi dicatat", APPLY: "Impor diterapkan", IMPORT: "Workbook diperiksa" } as Record<string, string>)[value] || akipReviewState(value); }
export function akipDate(value?: string | null) {
  if (!value) return "Belum diketahui";
  // PostgreSQL OF may return an hour-only offset, which browsers do not parse.
  const normalized = /T\d{2}:\d{2}:\d{2}(?:\.\d+)?[+-]\d{2}$/.test(value) ? value + ":00" : value;
  if (!Number.isFinite(Date.parse(normalized))) return "Belum diketahui";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "Asia/Jakarta" }).format(new Date(normalized));
}
export function akipDisplayValue(value: string | number | null | undefined, unit = "") {
  if (value === null || value === undefined || value === "" || typeof value === "number" && !Number.isFinite(value)) return "—";
  if (typeof value === "string") return value;
  const number = value.toLocaleString("id-ID", { maximumFractionDigits: 2 });
  if (/^(%|persen|percent)$/i.test(unit.trim())) return number + "%";
  if (/^(rp\.?|idr|rupiah)$/i.test(unit.trim())) return "Rp " + value.toLocaleString("id-ID", { maximumFractionDigits: 0 });
  return number;
}
export function akipRecordValues(row: Pick<AkipIndicator, "reportedValue" | "reportedTextValue" | "value" | "textValue" | "unit" | "achievement">) {
  return { reported: akipDisplayValue(row.reportedValue ?? (row.reportedTextValue || null), row.unit), verified: akipDisplayValue(row.value ?? (row.textValue || null), row.unit), achievement: akipDisplayValue(row.achievement, "%") };
}
export function akipFileError(file: { name: string; size: number }, limit = akipUploadLimit) {
  if (!/\.xlsx$/i.test(file.name)) return "Gunakan berkas Excel .xlsx sesuai template AKIP.";
  if (file.size <= 0) return "Berkas kosong. Pilih workbook yang berisi data.";
  if (file.size > limit) return `Ukuran berkas melampaui ${Math.floor(limit / 1024 / 1024)} MiB.`;
  return "";
}
export function akipCanSelectRow(row: Pick<AkipImportRow, "status" | "after" | "errors">) { return ["NEW", "CHANGED"].includes(row.status) && row.after !== null && !(row.errors?.length); }
export function akipPageCount(total: number, pageSize: number) { return Math.max(1, Math.ceil(total / Math.max(1, pageSize))); }
export function akipSafeLink(value?: string) {
  if (!value) return "";
  try { const url = new URL(value); return url.protocol === "https:" && !url.username && !url.password ? url.href : ""; } catch { return ""; }
}
function canonical(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(canonical);
  if (value && typeof value === "object") return Object.fromEntries(Object.entries(value).sort(([a], [b]) => a.localeCompare(b)).map(([key, item]) => [key, canonical(item)]));
  return value;
}
function changeValue(value: unknown) {
  if (value === undefined || value === null || value === "") return "—";
  if (typeof value === "boolean") return value ? "Ya" : "Belum";
  return typeof value === "object" ? JSON.stringify(value) : String(value);
}
export function akipChangeFields(before: AkipData | null, after: AkipData | null) {
  const old = (before || {}) as Record<string, unknown>, next = (after || {}) as Record<string, unknown>;
  return [...new Set([...Object.keys(old), ...Object.keys(next)])].filter(key => JSON.stringify(canonical(old[key])) !== JSON.stringify(canonical(next[key]))).map(key => ({ key, label: akipFieldLabels[key] || key, before: changeValue(old[key]), after: changeValue(next[key]) }));
}
export function akipQuery(filters: AkipFilters, extra: Record<string, string | number | undefined> = {}) {
  const query = new URLSearchParams({ year: String(filters.year) });
  if (filters.period) query.set("period", filters.period);
  if (filters.scope) query.set("scope", filters.scope);
  for (const [key, value] of Object.entries(extra)) if (value !== undefined && value !== "") query.set(key, String(value));
  return query.toString();
}
