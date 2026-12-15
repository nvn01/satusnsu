export type SubscopeOption = { laboratoryId: string; code: string; name: string; measurements: { code: string; name: string }[] };
export type SubscopeRow = {
  laboratoryId: string; laboratoryName: string; code: string; name: string; unassigned: boolean;
  capabilities: { scopes: number; scopeDrafts: number; scopeProposals: number; scopeDecisions: number; methods: number; methodPrimary: number; methodReference: number; assurance: number; assurancePass: number; assuranceFail: number; withReferenceMethod: number };
  support: { assets: number; assetsUnknownCondition: number; personnel: number; documents: number; environmentSeries: number; cmc: number; quality: number; insitu: number };
  services: { requests: number; certificates: number; paidBillingIndicative: number; datedCertificates: number; medianDays: number | null; p90Days: number | null };
};
export type SubscopeMonthly = { laboratoryId: string; code: string; name: string; year: number; month: number; requests: number; certificates: number };
export type SubscopeSummary = {
  options: SubscopeOption[]; selected: { subscope: string; measurement: string }; mappingVersion: string;
  rows: SubscopeRow[];
  coverage: { kind: string; total: number; mapped: number; unmapped: number; ambiguous: number; multiScope: number; excluded?: number }[];
  monthly: SubscopeMonthly[];
  periods: { serviceBasis: string; recordBasis: string; requestThrough: string; certificateThrough: string; sourceCutoff: string; observedAt: string; tatBasis?: string };
  notes: string[];
};
export type MappingState = "MAPPED" | "UNMAPPED" | "AMBIGUOUS" | "EXCLUDED";
export type MappingKind = "CATALOG" | "ASSET" | "PERSONNEL" | "DOCUMENT" | "ENVIRONMENT" | "CAPABILITY" | "CMC" | "WORK";
export type SubscopeMapping = { id: string; laboratoryId: string; kind: MappingKind; title: string; fields: string[]; revision: number; state: MappingState; subscopes: string[]; measurements: string[]; basis: string; source: string };
export type SubscopeMappings = { items: SubscopeMapping[]; total: number; options: SubscopeOption[] };
type Parameters = Pick<URLSearchParams, "get">;

export const mappingStates: Record<MappingState, string> = { MAPPED: "Terpetakan", UNMAPPED: "Belum terpetakan", AMBIGUOUS: "Perlu dipastikan", EXCLUDED: "Di luar cakupan" };
export const mappingKinds: Record<MappingKind, string> = { CATALOG: "Katalog layanan", ASSET: "Alat", PERSONNEL: "Personel", DOCUMENT: "Dokumen", ENVIRONMENT: "Seri lingkungan", CAPABILITY: "Kapabilitas & metode", CMC: "CMC", WORK: "Insitu / tindakan mutu" };
export const coverageKindLabels: Record<string, string> = { ...mappingKinds, METHOD: "Metode", ASSURANCE: "Penjaminan hasil", SCOPE: "Lingkup KAN", INSITU: "Insitu", IMPROVEMENT: "Peningkatan", CORRECTION: "Perbaikan", REQUEST: "Permohonan", CERTIFICATE: "Sertifikat" };

export function subscopeChoicesUrl(lab: string, directorate = "") {
  return "/api/sistu/summary?" + new URLSearchParams({ lab, directorate, projection: "options" });
}

export function scopeParameters(params: Parameters): Record<string, string> {
  const out: Record<string, string> = {};
  for (const key of ["subscope", "measurement"]) { const value = params.get(key); if (value) out[key] = value; }
  return out;
}
export function sistuScopeHref(module: string, params: Parameters, patch: Record<string, string> = {}): string {
  const next = new URLSearchParams();
  for (const key of ["lab", "year", "subscope", "measurement"]) { const value = params.get(key); if (value) next.set(key, value); }
  Object.entries(patch).forEach(([key, value]) => value ? next.set(key, value) : next.delete(key));
  return "/sistu/" + module + (next.size ? "?" + next : "");
}
export function preserveSubscopeHref(href: string, params: Parameters): string {
  if (!href.startsWith("/sistu/")) return href;
  const [path, query = ""] = href.split("?");
  const next = new URLSearchParams(query);
  for (const [key, value] of Object.entries(scopeParameters(params))) next.set(key, value);
  return path + (next.size ? "?" + next : "");
}
export function changeSubscopeFilter(params: URLSearchParams | string, key: string, value: string): URLSearchParams {
  const next = new URLSearchParams(params);
  if (value) next.set(key, value); else next.delete(key);
  if (key === "lab" || key === "directorate") next.delete("subscope");
  if (key === "lab" || key === "directorate" || key === "subscope") next.delete("measurement");
  if (key === "lab" || key === "directorate") for (const k of ["cmc", "source", "folder", "room", "new"]) next.delete(k);
  for (const k of ["asset", "document", "person", "record", "version", "series", "work", "plan", "p", "q", "field", "space"]) next.delete(k);
  return next;
}
export function scopeOptions(options: SubscopeOption[], laboratoryId: string): SubscopeOption[] {
  const list = options.filter(r => !laboratoryId || r.laboratoryId === laboratoryId);
  return list.filter((r, i) => list.findIndex(x => x.code === r.code && x.name === r.name) === i);
}
export function measurementOptions(options: SubscopeOption[], laboratoryId: string, subscope: string) {
  return scopeOptions(options, laboratoryId).filter(r => r.code === subscope).flatMap(r => r.measurements).filter((r, i, all) => all.findIndex(x => x.code === r.code) === i);
}
export function mappingChoices(options: SubscopeOption[], laboratoryId: string, subscopes: string[], measurements: string[]) {
  const allowed = scopeOptions(options, laboratoryId).filter(o => subscopes.includes(o.code));
  return { subscopes: allowed.map(o => o.code), measurements: measurements.filter(code => allowed.some(o => o.measurements.some(m => m.code === code))) };
}
export function elapsedDays(value: number | null | undefined): string {
  return value == null || !Number.isFinite(value) ? "Belum dapat dihitung" : value.toLocaleString("id-ID", { maximumFractionDigits: 1 }) + " hari";
}
export function monthlyServiceTotals(rows: SubscopeMonthly[]) {
  const groups = new Map<string, { year: number; month: number; requests: number; certificates: number }>();
  for (const r of rows) { const key = r.year + ":" + r.month, row = groups.get(key) || { year: r.year, month: r.month, requests: 0, certificates: 0 }; row.requests += r.requests; row.certificates += r.certificates; groups.set(key, row); }
  return [...groups.values()].sort((a, b) => a.year - b.year || a.month - b.month);
}
