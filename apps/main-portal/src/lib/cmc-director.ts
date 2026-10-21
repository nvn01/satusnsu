import { cmcCurrent, type CmcData, type CmcLab, type CmcRecord } from "./cmc-tracking.ts";

export type CmcStock = { laboratoryId: string; year: number; value: number | null; sourceRowId: string; sourceCell: string };
export type PublishedCmc = {
  identifier: string; laboratoryId: string; area: string; title: string; instrument: string | null;
  range: { lowerLimit: number | null; upperLimit: number | null; unit: string } | null;
  approvedOn: string | null; publishedOn: string | null; status: string;
  sourceUrl: string; sourceApi: string; observedAt: string; checksum: string;
};
export type DirectorCmcData = CmcData & { stock: CmcStock[]; inventory: PublishedCmc[]; inventoryAsOf: string | null };
export const cmcLabName = (lab?: CmcLab) => lab?.name.replace("Laboratorium SNSU ", "") ?? "Laboratorium";
export function cmcStockYears(stock: CmcStock[]) { return [...new Set(stock.map(row => row.year))].sort((a, b) => a - b); }
export function cmcStockTotal(stock: CmcStock[], year: number) {
  const known = stock.filter(row => row.year === year && row.value !== null);
  return { value: known.length ? known.reduce((sum, row) => sum + row.value!, 0) : null, known: known.length };
}
export function cmcSubmissionRows(records: CmcRecord[], year: string) {
  return records.filter(record => year === "0" || record.submissionYear === Number(year));
}
export function cmcStatusCounts(records: CmcRecord[]) {
  const counts: Record<string, number> = {};
  records.forEach(record => { const status = cmcCurrent(record)?.status ?? "UNKNOWN"; counts[status] = (counts[status] ?? 0) + 1; });
  return counts;
}
// Only exact full official IDs link a public capability to local submission evidence.
// Similar titles, base IDs or different versions do not establish identity.
export function cmcLinkedSubmission(item: PublishedCmc, records: CmcRecord[]) {
  return records.find(record => record.identifier === item.identifier && record.laboratoryId === item.laboratoryId);
}
export function cmcRange(item: PublishedCmc) {
  if (!item.range || item.range.lowerLimit === null && item.range.upperLimit === null) return "";
  const format = (n: number | null) => n === null ? "—" : new Intl.NumberFormat("id-ID", { maximumSignificantDigits: 9 }).format(n);
  const { lowerLimit: lower, upperLimit: upper, unit } = item.range;
  return `${lower === upper ? format(lower) : `${format(lower)}–${format(upper)}`} ${unit}`.trim();
}
