export type CmcEvent = {
  id: string; revision: number; status: string; text: string; setsCurrent: boolean;
  occurredAt: string | null; observedAsOf: string | null; recordedAt: string;
  verifiedAt: string | null; verification: string | null; actor: string | null;
  sourceKind: string; sourceReference: string; sourceChecksum: string | null; notes: string | null;
  identifierBefore: string | null; identifierAfter: string | null;
};
export type CmcRecord = {
  id: string; laboratoryId: string; title: string; identifier: string | null; localReference: string | null;
  submissionKind: string; submissionYear: number | null; submittedAt: string | null; submissionDateText: string | null;
  revision: number; sourceRowId: string | null; sourceReference: string | null; raw: Record<string, unknown>; events: CmcEvent[];
};
export type CmcLab = { id: string; code: string; name: string; field: string; directorate: string; canEdit: boolean };
export type CmcData = {
  records: CmcRecord[]; total: number; scopeTotal: number; page: number; pageSize: number;
  counts: Record<string, number>; verified: number; withIdentifier: number; laboratories: CmcLab[]; years: number[];
  incomplete: { sourceId: string; laboratoryId: string; row: number; year: number; dateText: string | null }[];
  subscopeNote?: string;
};
export const cmcStatuses: Record<string, string> = {
  RMO_SUBMITTED: "Diajukan ke RMO", TCQS_SUBMITTED: "Dokumen ke TCQS", UNDER_REVIEW: "Under review",
  JCRB_REVIEW: "Review JCRB", REVISION_REQUESTED: "Diminta revisi", PUBLISHED: "Published", WITHDRAWN: "Ditarik", UNKNOWN: "Belum diketahui",
};
export function cmcCurrent(record: CmcRecord) { return record.events.findLast(event => event.setsCurrent); }
export function cmcBase(identifier: string | null) { return identifier?.match(/^([A-Z][A-Z0-9]{1,15}-[A-Z][A-Z0-9]{0,7}-[A-Z]{2,8}-[A-Z0-9]{8})-[1-9A-Z]$/)?.[1] ?? null; }
export function cmcSourceLink(reference: string) {
  try { const url = new URL(reference); return url.protocol === "https:" && !url.username && !url.password ? url.href : null; } catch { return null; }
}
export function cmcDate(value: string | null | undefined, timestamp = false) {
  if (!value) return "Belum diketahui";
  const date = new Date(value.length === 10 ? value + "T00:00:00Z" : value);
  return Number.isNaN(date.getTime()) ? "Belum diketahui" : new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", ...(timestamp ? { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Jakarta" } : { timeZone: "UTC" }) }).format(date);
}
export type CmcInitial = { lab: string; year: string; cmc?: string; status?: string; q?: string; p?: string; subscope?: string; measurement?: string };
export function cmcQuery(initial: CmcInitial, scope: string, changes: Record<string, string> = {}) {
  const values = { year: initial.year || "0", lab: initial.lab, status: initial.status ?? "", q: initial.q ?? "", page: initial.p || "1", directorate: scope, subscope: initial.subscope || "", measurement: initial.measurement || "", ...changes };
  const query = new URLSearchParams();
  Object.entries(values).forEach(([key, value]) => { if (value && !(key === "page" && value === "1")) query.set(key, value); });
  return query;
}
