import { REPORTING_YEAR } from "./reporting-defaults.ts";
import { analysisDetailPath, analysisGroups, analysisSource, certificateAnalysisSource, isCertificatePage, type AnalysisOption, type AnalysisPage } from "./analysis-pages.ts";

export const DIRECTOR_DEFAULT_YEAR = REPORTING_YEAR;
export function directorYear(value?: string | null) {
  if (!value) return DIRECTOR_DEFAULT_YEAR;
  if (value === "0") return value;
  const years = value.split(",");
  return years.length <= 30 && years.every(year => /^(20\d{2}|2100)$/.test(year)) && new Set(years).size === years.length ? years.sort().join(",") : DIRECTOR_DEFAULT_YEAR;
}
export const directorPeriodLabel = (year: string) => year === "0" ? "Semua tahun" : directorYear(year).split(",").join(", ");
export function directorPeriodSource(year: string): Record<string, string> {
  const value = directorYear(year);
  return value.includes(",") ? { year: "0", years: value, compareYears: "1" } : { year: value };
}
export function directorYearOptions(values: unknown[]) {
  return [...new Set([DIRECTOR_DEFAULT_YEAR, ...values.map(String).filter(year => /^20\d{2}$/.test(year))])].sort((a,b) => Number(b)-Number(a));
}
export function directorSupportsYear(chart: AnalysisOption) {
  if (chart.source.view === "cmc") return chart.source.metric === "submissions";
  if (chart.source.view === "budget-outputs") return true;
  if (chart.source.view === "mrb") return !!chart.years || chart.source.metric === "cmc-count";
  return ["history", "sparta", "services", "recap", "survey", "deadlines", "delays", "activities", "validated", "mrq"].includes(String(chart.source.view));
}
export function directorAnalysisSource(chart: AnalysisOption, lab = "", year = DIRECTOR_DEFAULT_YEAR, snapshot?: string): Record<string, string | number> {
  const source = analysisSource({ ...chart, years: directorSupportsYear(chart) }, lab, directorYear(year), snapshot);
  return directorSupportsYear(chart) ? { ...source, ...directorPeriodSource(year), ...(year === "0" && chart.source.directorate !== undefined ? { years:"0",compareYears:"1" } : {}) } : source;
}
export function directorDetailPath(page: AnalysisPage, chart: AnalysisOption, lab = "", year = DIRECTOR_DEFAULT_YEAR, form?: string) {
  // Keep the director's chosen period in navigation even for undated stock.
  // Only directorAnalysisSource decides whether the API can apply that year.
  const url = new URL(analysisDetailPath(page, { ...chart, years: true }, lab, "0", form), "https://portal.invalid");
  url.searchParams.set("year", directorYear(year));
  return url.pathname + url.search;
}
export function directorOverviewGroups(page: AnalysisPage, lab = "", year = DIRECTOR_DEFAULT_YEAR, form = "p19") {
  if (page.pending) return [];
  if (page.slug === "satisfaction-score") return [{ label: "Penilaian tiap pertanyaan", year: directorYear(year), charts: page.charts.filter(chart => chart.source.metric === "scores" && chart.source.form === form) }];
  const groups = analysisGroups(page, lab);
  return groups.map(group => ({ ...group, year: directorYear(year) }));
}
export function directorPeriodQuery(params: URLSearchParams, year: string) {
  const next = new URLSearchParams(params);
  next.set("year", directorYear(year));
  ["p", "page", "explore", "cmc", "feedback", "status", "q"].forEach(key => next.delete(key));
  return next;
}

// These are existing permission-scoped, read-only source APIs. Their all-year
// metadata supplies real reporting years without treating a title as evidence.
export function directorYearRequests(page: AnalysisPage, scope = "mrb", lab = "") {
  if (page.slug === "cmc") return ["/api/cmc/insights?directorate=mrb&year=0"];
  if (page.section === "cooperation") return ["/api/cooperation/summary?directorate=" + scope + "&year=0"];
  if (page.section === "sistu") return ["/api/sistu/summary?directorate=" + scope];
  if (page.slug === "feedback-followup") return ["/api/feedback-followup?directorate=" + scope + "&year=0&pageSize=5"];
  const seen = new Set<string>(), requests: string[] = [];
  const charts = page.slug === "satisfaction-score" ? page.charts.filter(chart => chart.source.metric === "scores") : [...analysisGroups(page, page.slug === "customers" ? lab : "").flatMap(group => group.charts), ...(page.slug === "turnaround-time" ? page.charts.filter(chart => chart.source.metric === "service-timing") : [])];
  for (const chart of charts) {
    if (!directorSupportsYear(chart)) continue;
    const canonicalCertificates = isCertificatePage(page) && chart.source.view === "history";
    const canonicalRevisions = page.section === "services" && page.slug === "certificate-accuracy" && chart.source.view === "validated";
    const canonicalCustomers = page.section === "services" && page.slug === "customers";
    const field = (canonicalCertificates || canonicalRevisions || canonicalCustomers) && scope !== "tk" && ["massa", "SNSU-MASSA"].includes(lab) ? "massa" : "";
    const source = certificateAnalysisSource(page, directorAnalysisSource(chart, field, "0"));
    if (page.section === "financial" && page.slug === "pnbp") source.directorate = scope;
    if (page.slug === "turnaround-time" && source.view === "services" &&
        (source.metric === "service-stages" || source.metric === "service-timing")) {
      source.projection = "years";
    }
    // Duration and target use the same canonical authorization-year cohort.
    // Measurement uses registration years and must keep its own discovery.
    const timingBasis = source.metric === "service-timing" && ["duration", "target"].includes(String(source.timing)) ? "authorization" : source.timing ?? "";
    const key = JSON.stringify([source.view, source.metric ?? "", source.kind ?? "", source.form ?? "", timingBasis]);
    if (seen.has(key)) continue;
    seen.add(key);
    requests.push("/api/table-view?" + new URLSearchParams({ ...Object.fromEntries(Object.entries(source).map(([key,value]) => [key,String(value)])), group: String(source.group ?? chart.group), pageSize: "5" }));
  }
  return requests;
}
export function directorResponseYears(body: { period?: { years?: string[] }; years?: (number | string)[]; representationYears?: number[]; stock?: { year: number }[] }) {
  return [...(body.period?.years ?? []), ...(body.years ?? []), ...(body.representationYears ?? []), ...(body.stock?.map(row => row.year) ?? [])];
}

// Leave request capacity for the visible charts and scope selector. TAT uses
// one slot, the other analysis pages use at most two. A stale route must not
// start queued reads. Keep source order even when later requests finish first.
export async function directorYearResults(urls: string[], load: (url: string) => Promise<(number | string)[]>, shouldContinue: () => boolean = () => true, parallel: 1 | 2 = 1) {
  const results: PromiseSettledResult<(number | string)[]>[] = [];
  let cursor = 0;
  async function readNext() {
    while (cursor < urls.length && shouldContinue()) {
      const index = cursor++;
      try { results[index] = { status: "fulfilled", value: await load(urls[index]) }; }
      catch (reason) { results[index] = { status: "rejected", reason }; }
    }
  }
  await Promise.all(Array.from({ length: Math.min(urls.length, parallel) }, readNext));
  return results;
}
