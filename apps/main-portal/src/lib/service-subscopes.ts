import { changeSubscopeFilter } from "./sistu-subscopes.ts";
import { backlogV2Metric } from "./service-backlog.ts";

export type SubscopePresentation = "combined" | "management" | "services";
export const SERVICE_COMPARE_VALUE = "__compare";

export function serviceSubscopePage(section: string, slug: string): boolean {
  return section === "scientific" && slug === "cmc"
    || section === "services" && ["laboratories", "turnaround-time", "certificate-issued", "certificates", "certificate-accuracy", "backlog-rate", "operations", "rejections"].includes(slug);
}

// Only sources with canonical request, certificate or CMC attribution receive this
// filter. Workbook totals, survey answers and unrelated activities stay separate.
export function serviceSubscopeSupported(source: Record<string, string | number>): boolean {
  if (source.view === "services" && (source.metric === "service-standards" || source.metric === backlogV2Metric)) return false;
  return ["history", "deadlines", "delays"].includes(String(source.view))
    || source.view === "services" && source.metric !== "materials"
    || source.view === "validated" && source.kind === "revisi"
    || source.view === "cmc" && ["inventory", "submissions"].includes(String(source.metric));
}

export function withServiceContext(href: string, context?: Record<string, string>): string {
  const url = new URL(href, "https://portal.invalid");
  for (const key of ["subscope", "measurement", "customerType"]) if (context?.[key]) url.searchParams.set(key, context[key]);
  return url.pathname + url.search;
}

export function serviceFilterQuery(params: URLSearchParams | string, key: string, value: string): URLSearchParams {
  const comparing = key === "subscope" && value === SERVICE_COMPARE_VALUE;
  const next = changeSubscopeFilter(params, key, comparing ? "" : value);
  if (comparing) next.set("compare", "subscopes");
  else if (key === "lab" || key === "subscope" || key === "measurement") next.delete("compare");
  if (comparing) next.delete("chart");
  next.delete("cmc");
  next.delete("explore");
  next.delete("scopeview");
  next.delete("page");
  return next;
}

export function serviceComparisonSource(params: Pick<URLSearchParams, "get">, laboratory: { id: string; code: string }, metric: "requests" | "certificates", subscope: string): Record<string, string> | null {
  const selection = serviceOrderSource(params, laboratory);
  if (!selection?.field) return null;
  const source: Record<string, string> = { view: metric === "requests" ? "services" : "history", field: selection.field, year: selection.year, directorate: selection.directorate, subscope, pageSize: "5", group: metric === "requests" ? "Jenis Layanan" : "Tahun" };
  if (metric === "requests") source.metric = "requests";
  for (const key of ["years", "compareYears", "customerType"]) if (selection[key]) source[key] = selection[key];
  return source;
}

export function serviceComparisonHref(params: Pick<URLSearchParams, "get">, laboratory: { id: string; code: string }, metric: "requests" | "certificates", subscope = ""): string {
  const source = serviceComparisonSource(params, laboratory, metric, subscope);
  const query = new URLSearchParams({ chart: metric === "requests" ? "services-requests-Jenis Layanan-count-" : "history-year", lab: source?.field || "", year: params.get("year") || "2026" });
  for (const key of ["directorate", "customerType"]) { const value = params.get(key); if (value) query.set(key, value); }
  if (subscope) query.set("subscope", subscope);
  return "/services/laboratories?" + query;
}

export function serviceAnalysisContext(params: Pick<URLSearchParams, "get">): Record<string, string> {
  const context: Record<string, string> = {};
  for (const key of ["subscope", "measurement", "customerType"]) { const value = params.get(key); if (value) context[key] = value; }
  return context;
}

export function serviceInsightMonths(rows: { year: number; month: number; requests: number; certificates: number }[]) {
  const years = new Map<number, { year: number; requests: (number | null)[]; certificates: (number | null)[] }>();
  for (const row of rows) {
    if (row.month < 1 || row.month > 12) continue;
    const value = years.get(row.year) ?? { year: row.year, requests: Array<number | null>(12).fill(null), certificates: Array<number | null>(12).fill(null) };
    value.requests[row.month - 1] = (value.requests[row.month - 1] ?? 0) + row.requests;
    value.certificates[row.month - 1] = (value.certificates[row.month - 1] ?? 0) + row.certificates;
    years.set(row.year, value);
  }
  return [...years.values()].sort((a, b) => a.year - b.year);
}

export function subscopePresentationViews(presentation: SubscopePresentation): [string, string][] {
  const views: [string, string][] = [["services", "Layanan"], ["capabilities", "Kapabilitas"], ["support", "Dukungan tercatat"]];
  return views.filter(([key]) => presentation === "combined" || (presentation === "services" ? key === "services" : key !== "services"));
}

export function selectedSubscopeView(presentation: SubscopePresentation, requested: string | null): string {
  const views = subscopePresentationViews(presentation);
  return views.some(([key]) => key === requested) ? requested! : views[0][0];
}

// Exact source-field aliases to the canonical laboratory codes already seeded
// in the application. Unknown URL values never broaden the request to all labs.
const laboratoryCodes: Record<string, string> = {
  massa: "SNSU-MASSA", panjang: "SNSU-PANJANG", akustik: "SNSU-AKUSTIK-VIBRASI",
  radiasipengion: "SNSU-RADIASI-PENGION", biologi: "SNSU-BIOLOGI",
  pr: "SNSU-FOTOMETRI-RADIOMETRI", kelistrikan: "SNSU-KELISTRIKAN",
  "waktu&frekuensi": "SNSU-WAKTU-FREKUENSI", suhu: "SNSU-SUHU", metkim: "SNSU-KIMIA",
};

export function serviceSubscopeQuery(params: Pick<URLSearchParams, "get">, laboratories?: { id: string; code: string; field?: string }[]): URLSearchParams | null {
  const raw = params.get("lab") || "";
  let lab = raw;
  if (raw) {
    const code = laboratoryCodes[raw] || raw;
    if (laboratories) {
      const found = laboratories.find(item => item.id === raw || item.code === code || item.field === raw);
      if (!found) return null;
      lab = found.id;
    } else if (laboratoryCodes[raw] || Object.values(laboratoryCodes).includes(raw)) lab = code;
    else if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(raw)) return null;
  }
  const query = new URLSearchParams({ lab, year: params.get("year") || "2026", directorate: params.get("directorate") || "" });
  for (const key of ["subscope", "measurement"]) { const value = params.get(key); if (value) query.set(key, value); }
  return query;
}

export function servicesSubscopeHref(params: Pick<URLSearchParams, "get">, laboratories: { id: string; code: string; field?: string }[]): string | null {
  const query = serviceSubscopeQuery(params, laboratories);
  if (!query) return null;
  const lab = laboratories.find(item => item.id === query.get("lab"));
  if (lab) query.set("lab", lab.field || Object.entries(laboratoryCodes).find(([, code]) => code === lab.code)?.[0] || lab.id);
  const customerType = params.get("customerType");
  if (customerType) query.set("customerType", customerType);
  return "/services/laboratories?" + query;
}

export function serviceOrderSource(params: Pick<URLSearchParams, "get">, laboratory?: { id: string; code: string }): Record<string, string> | null {
  const raw = params.get("lab") || "";
  const field = raw ? Object.entries(laboratoryCodes).find(([field, code]) => raw === field || raw === code || laboratory !== undefined && raw === laboratory.id && laboratory.code === code)?.[0] : "";
  if (raw && !field) return null;
  const year = params.get("year") || "2026";
  const source: Record<string, string> = { view: "services", metric: "requests", kind: "kalibrasi", cohort: "registered", field: field || "", directorate: params.get("directorate") || "", year: year.includes(",") ? "0" : year };
  if (year.includes(",")) { source.years = year; source.compareYears = "1"; }
  for (const [key, value] of Object.entries(serviceAnalysisContext(params))) source[key] = value;
  return source;
}

export type CustomerRelationYear = { year: number; total: number; external: number; internal: number; interlab: number };
export function customerRelationTotals(rows: CustomerRelationYear[], year: string) {
  const totals = { total: 0, external: 0, internal: 0, interlab: 0, unknown: 0 };
  const years = new Set(year.split(","));
  for (const row of rows) {
    if (year !== "0" && !years.has(String(row.year))) continue;
    totals.total += row.total; totals.external += row.external; totals.internal += row.internal; totals.interlab += row.interlab;
    totals.unknown += Math.max(0, row.total - row.external - row.internal - row.interlab);
  }
  return totals;
}
