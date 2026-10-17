export const REQUEST_OUTCOME_CHART = "services-request-outcomes";
export type RequestOutcomeContext = { population: number; years: number[]; labs: string[] };

export function legacyRequestOutcomePath(section: string, slug: string, query: Record<string, string | string[] | undefined>) {
  if (section !== "services" || slug !== "operations" || query.chart !== REQUEST_OUTCOME_CHART) return undefined;
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    for (const item of Array.isArray(value) ? value : value === undefined ? [] : [value]) params.append(key, item);
  }
  return `/services/rejections?${params}`;
}
