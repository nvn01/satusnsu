// The published reporting period advances with the data, independently of
// the browser clock. AKIP uses its own active planning year.
export const REPORTING_YEAR = "2026";

export function executiveQuery(directorate: string, year: string = REPORTING_YEAR) {
  return new URLSearchParams({ directorate, ...(year === "0" ? { years: "0" } : { year }) }).toString();
}
