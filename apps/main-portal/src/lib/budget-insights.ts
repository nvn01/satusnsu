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
export type BudgetUsageEstimate = {
  year: string; pagu: number; usage: number; usagePercent: number;
  items: { roNumber: number; sourceId: string; pagu: number; percent: number; usage: number }[];
};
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

export function budgetVisibleYears(rows: BudgetYear[], year: string) {
  return year === "0" ? rows.slice() : rows.filter(row => row.year === year);
}

// User's 19 October assumption: RO1/RO2 are PNBP and absorption uses full pagu.
// Rounded source percentages produce an estimate, never an imported usage fact.
export function budgetRoUsageEstimate(annual: BudgetYear | undefined, rows: BudgetOutput[]): BudgetUsageEstimate | null {
  if (!annual || annual.year !== "2026" || annual.usage !== null || annual.usageSources.length > 1 || annual.usageSources.some(cell => cell.value !== null) || annual.paguSources.length !== 1 || annual.pagu === null || !Number.isFinite(annual.pagu) || annual.pagu <= 0) return null;
  const selected = rows.filter(row => String(row.year) === annual.year && (row.roNumber === 1 || row.roNumber === 2));
  if (selected.length !== 2 || new Set(selected.map(row => row.roNumber)).size !== 2 || new Set(selected.map(row => row.batchId)).size !== 1) return null;
  if (selected.some(row => row.pagu === null || !Number.isFinite(row.pagu) || row.pagu < 0 || row.absorptionPercent === null || !Number.isFinite(row.absorptionPercent) || row.absorptionPercent < 0 || row.absorptionPercent > 100)) return null;
  const pagu = selected.reduce((sum, row) => sum + row.pagu!, 0);
  if (Math.abs(pagu - annual.pagu) > .01) return null;
  const items = selected.sort((a, b) => a.roNumber - b.roNumber).map(row => ({ roNumber: row.roNumber, sourceId: row.id, pagu: row.pagu!, percent: row.absorptionPercent!, usage: row.pagu! * row.absorptionPercent! / 100 }));
  const usage = items.reduce((sum, item) => sum + item.usage, 0);
  return { year: annual.year, pagu, usage, usagePercent: usage / pagu * 100, items };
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
