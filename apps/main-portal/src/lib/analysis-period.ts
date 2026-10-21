export type AnalysisPeriodData = { label: string; basis: string; years?: string[]; firstDate?: string; lastDate?: string };

export function analysisPeriodTitle(title: string, period?: AnalysisPeriodData, year = "0") {
  const recorded = period?.label.match(/\b20\d{2}(?:\s*[–-]\s*20\d{2})?\b/)?.[0];
  const years = recorded?.replace(/\s*[–-]\s*/g, "–") ?? (/^20\d{2}$/.test(year) ? year : "");
  if (!years) return title;
  const suffix = title.match(/\b20\d{2}(?:\s*[–-]\s*20\d{2})?$/);
  return suffix ? title.slice(0, suffix.index) + years : title + " · " + years;
}
