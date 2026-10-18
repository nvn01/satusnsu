import type { AnalysisPage } from "./analysis-pages";

export type MaintenanceBucket = { label: string; records: number; known: number; missing: number; zero: number; completed: number; estimate: number | null };
export type MaintenanceContributor = { id: string; category: string; subject: string; lab: string; year: string; status: string; estimate: number; sourceId: string; cell: string };
export type MaintenanceReview = MaintenanceBucket & { statuses: MaintenanceBucket[]; groups: MaintenanceBucket[]; years: MaintenanceBucket[]; contributors: MaintenanceContributor[]; positive: number };
export type MaintenanceFilters = Record<string, string[]>;
export const maintenanceStatus = "Status pemeliharaan";
export const maintenanceCoverage = "Kelengkapan estimasi";
export const maintenanceColors = ["#547d70", "#176f95", "#8796a0"];
export const maintenanceNumber = (value: number, decimals = 0) => value.toLocaleString("id-ID", { maximumFractionDigits: decimals });
export const maintenanceMoney = (value: number | null) => value === null ? "Belum diisi" : "Rp " + maintenanceNumber(value);
export const maintenanceMillions = (value: number) => maintenanceNumber(value / 1e6, 1);

// Bounded, allowlisted source filters: the same selection drives the existing
// table, source drawer and exports. Malformed shared links open unfiltered.
export function readMaintenanceFilters(raw = ""): MaintenanceFilters {
  if (!raw || raw.length > 8192) return {};
  try {
    const value = JSON.parse(raw), filters: MaintenanceFilters = {};
    if (!value || typeof value !== "object" || Array.isArray(value)) return filters;
    for (const key of [maintenanceStatus, maintenanceCoverage, "Laboratorium", "Kategori"]) {
      const values = value[key];
      if (Array.isArray(values) && values.length <= 8 && values.every(item => typeof item === "string" && item.length <= 1000)) filters[key] = values;
    }
    return filters;
  } catch { return {}; }
}

export function maintenanceDetailHref(page: AnalysisPage, year: string, filters: MaintenanceFilters = {}) {
  const query = new URLSearchParams({ chart: "mrb-maintenance-estimates", year });
  if (page.charts[0]?.source.directorate !== undefined) query.set("directorate", String(page.charts[0].source.directorate));
  if (Object.keys(filters).length) query.set("explore", JSON.stringify(filters));
  return `/${page.section}/${page.slug}?${query}`;
}

export function maintenanceAxis(maximum: number) {
  if (maximum <= 0) return [0, 1];
  const raw = maximum / 3, magnitude = 10 ** Math.floor(Math.log10(raw));
  const step = ([1, 2, 2.5, 5, 10].find(n => n * magnitude >= raw) ?? 10) * magnitude;
  return Array.from({ length: Math.ceil(maximum / step) + 1 }, (_, i) => i * step);
}
