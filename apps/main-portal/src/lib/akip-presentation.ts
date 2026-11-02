import type { AkipIndicator } from "./akip";

type IndicatorObservation = Pick<AkipIndicator, "scope" | "year" | "period" | "code" | "validationState">;

// An indicator code identifies a definition within one organization and year.
// A monthly observation is a separate record, not another indicator definition.
export function akipIndicatorCoverage(rows: readonly IndicatorObservation[]) {
  const definitions = new Set<string>(), periods = new Set<string>();
  let unpublished = 0, uncodedRecords = 0;
  for (const row of rows) {
    const code = row.code.trim();
    if (code) definitions.add(JSON.stringify([row.scope, row.year, code]));
    else uncodedRecords += 1;
    periods.add(row.period || String(row.year));
    if (row.validationState !== "PUBLISHED") unpublished += 1;
  }
  return { indicators: definitions.size, records: rows.length, periods: [...periods].sort(), unpublished, uncodedRecords };
}

export function akipPeriodLabel(period: string, year: number) {
  if (!period) return `Tahunan ${year}`;
  if (/^\d{4}$/.test(period)) return `Tahunan ${period}`;
  const match = /^(\d{4})-(0[1-9]|1[0-2])$/.exec(period);
  if (!match || Number(match[1]) < 2000 || Number(match[1]) > 2100) return period;
  return new Intl.DateTimeFormat("id-ID", { month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(Date.UTC(Number(match[1]), Number(match[2]) - 1, 1)));
}
