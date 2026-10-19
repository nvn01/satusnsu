import type { AnalysisPage } from "./analysis-pages";

export type BudgetCell = { id: string; sourceId: string; sourceTable: string; sheet: string; row: string; cell: string; value: number | null };
export type BudgetYear = {
  year: string; pagu: number | null; usage: number | null; remainder: number | null; usagePercent: number | null;
  pairState: "complete" | "missing" | "ambiguous" | "invalid-pagu"; previousYear: string;
  paguChange: number | null; paguChangePercent: number | null; paguSources: BudgetCell[]; usageSources: BudgetCell[];
};
export type BudgetReview = { years: BudgetYear[]; observations: number; knownPagu: number; knownUsage: number; completePairs: number };
export type BudgetOutput = {
  id: string; batchId: string; file: string; sheet: string; row: number;
  year: number; roNumber: number; label: string; officialCode: string | null;
  pagu: number | null; blocked: number | null; targetCount: number | null; outputUnit: string;
  absorptionPercent: number | null; actualCount: number | null; outputPercent: number | null;
  cutoff: string | null; absorptionDenominator: string | null; yearBasis: string;
  sourceKind: string; sourceLabel: string; forwardedMessageDate: string; imageSha256: string;
  raw: Record<string, string>;
};
export type BudgetOutputs = { rows: BudgetOutput[] };
export const budgetColors = { pagu: "#176d8e", usage: "#ba7442" };
export const budgetNumber = (value: number, decimals = 0) => value.toLocaleString("id-ID", { minimumFractionDigits: decimals, maximumFractionDigits: decimals });
export const budgetMoney = (value: number | null) => value === null ? "Belum diisi" : "Rp " + budgetNumber(value);
export const budgetPercent = (value: number) => budgetNumber(value, 2) + "%";
export const budgetReportedPercent = (value: number | null) => value === null ? "Belum diisi" : value.toLocaleString("id-ID", { maximumFractionDigits: 2 }) + "%";
export const budgetSignedMoney = (value: number) => (value > 0 ? "+" : value < 0 ? "−" : "") + budgetMoney(Math.abs(value));
export const budgetSignedPercent = (value: number) => (value > 0 ? "+" : value < 0 ? "−" : "") + budgetPercent(Math.abs(value));

// All-years is context, never a sum of annual budgets. Show the last complete
// pair when available, explicitly labeled with its own year by the component.
export function budgetFocus(review: BudgetReview, year: string) {
  if (year !== "0") return review.years.find(row => row.year === year);
  return review.years.filter(row => row.pairState === "complete").at(-1);
}

export function readBudgetFilters(raw = ""): Record<string, string[]> {
  if (!raw || raw.length > 8192) return {};
  try {
    const value = JSON.parse(raw);
    if (!value || typeof value !== "object" || Array.isArray(value)) return {};
    return Array.isArray(value.Seri) && value.Seri.length <= 2 && value.Seri.every((item: unknown) => item === "Pagu" || item === "Penggunaan") ? { Seri: value.Seri } : {};
  } catch { return {}; }
}

export function budgetDetailHref(page: AnalysisPage, year: string, series?: "Pagu" | "Penggunaan") {
  const query = new URLSearchParams({ chart: "mrb-budget", year });
  if (page.charts[0]?.source.directorate !== undefined) query.set("directorate", String(page.charts[0].source.directorate));
  if (series) query.set("explore", JSON.stringify({ Seri: [series] }));
  return `/${page.section}/${page.slug}?${query}`;
}

export function budgetAxis(maximum: number) {
  if (maximum <= 0) return [0, 1e9];
  const raw = maximum / 4, magnitude = 10 ** Math.floor(Math.log10(raw));
  const step = ([1, 2, 2.5, 5, 10].find(n => n * magnitude >= raw) ?? 10) * magnitude;
  return Array.from({ length: Math.ceil(maximum / step) + 1 }, (_, i) => i * step);
}

// Compare one dated snapshot only; all-years never adds multiple snapshots.
export function budgetOutputFocus(rows: BudgetOutput[], year: string) {
  const focusYear = year === "0" ? Math.max(0, ...rows.map(row => row.year)) : Number(year);
  return rows.filter(row => row.year === focusYear).sort((a, b) => a.roNumber - b.roNumber);
}

export function budgetOutputSummary(rows: BudgetOutput[]) {
  const sameYear = rows.length > 0 && new Set(rows.map(row => row.year)).size === 1;
  const total = sameYear && rows.every(row => row.pagu !== null && row.pagu >= 0) ? rows.reduce((sum, row) => sum + row.pagu!, 0) : null;
  const maximum = Math.max(0, ...rows.map(row => row.pagu ?? 0));
  const leaders = rows.filter(row => row.pagu === maximum && maximum > 0);
  return { total, leaders, leaderShare: total !== null && total > 0 && leaders.length === 1 ? maximum / total * 100 : null, knownBlocked: rows.filter(row => row.blocked !== null).length };
}
