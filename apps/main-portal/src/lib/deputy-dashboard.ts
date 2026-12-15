import { DIRECTOR_DEFAULT_YEAR, directorYear } from "./director-period.ts";
import type { ExecutiveAnnual } from "./executive-period.ts";

export function deputySingleYear(raw?: string | null) {
  const year = directorYear(raw);
  return year.includes(",") ? DIRECTOR_DEFAULT_YEAR : year;
}

export function deputyMonthlySeries(rows: ExecutiveAnnual[], cutoff: string, year: string, scope: "" | "mrb" | "tk") {
  const unavailable = (month: number) => !cutoff || year !== "0" && (Number(year) > Number(cutoff.slice(0, 4)) || Number(year) === Number(cutoff.slice(0, 4)) && month > Number(cutoff.slice(5, 7)));
  return [
    ...(scope !== "tk" ? [{ label: "MRB", color: "056992", values: rows.map(row => unavailable(row.year) ? null : row.mrb) }] : []),
    ...(scope !== "mrb" ? [{ label: "TK", color: "dc5b41", values: rows.map(row => unavailable(row.year) ? null : row.tk) }] : []),
    ...(!scope && rows.some(row => row.unmapped) ? [{ label: "Belum terpetakan", color: "8299a8", values: rows.map(row => unavailable(row.year) ? null : row.unmapped) }] : []),
  ];
}
