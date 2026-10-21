export type ExecutiveAnnual = { year: number; mrb: number; tk: number; unmapped: number; total: number };
export type ExecutiveYearData = {
  year: number; cutoff: string; queueReference: string; certificates: number; customers: number; requests: number; queue: number; unmapped: number;
  annual: ExecutiveAnnual[]; monthly: ExecutiveAnnual[];
  fields: { label: string; count: number }[]; kinds: { label: string; count: number }[]; notes: string[];
};
export type ExecutivePeriodData = ExecutiveYearData & { years: number[]; selectedYears: number[]; comparison: ExecutiveYearData[] };
export const periodColors = ["056992", "dc5b41", "547d70", "7273a5", "b77b18", "8299a8"];
export const executiveYearLabel = (year: number) => year === 0 ? "Tahun belum tercatat" : String(year);
export function executiveMetricComparison(data: ExecutivePeriodData, key: "certificates" | "customers" | "requests" | "queue") {
  return data.comparison.filter(row => row.year !== 0 || key === "requests" || key === "queue").map(row => ({ year: row.year, label: executiveYearLabel(row.year), value: row[key] }));
}
export function executiveMonthlyComparison(data: ExecutivePeriodData) {
  return data.comparison.flatMap((row, index) => row.year === 0 ? [] : [{ label: executiveYearLabel(row.year), color: periodColors[index % periodColors.length], values: row.monthly.map(month => !row.annual.some(item => item.year === row.year) || row.year > Number(row.cutoff.slice(0, 4)) || row.year === Number(row.cutoff.slice(0, 4)) && month.year > Number(row.cutoff.slice(5, 7)) || !row.cutoff ? null : month.total) }]);
}
export function executiveCategoryComparison(data: ExecutivePeriodData, key: "fields" | "kinds") {
  const categories = data[key].map(point => point.label);
  return { categories, series: data.comparison.flatMap((row, index) => key === "fields" && row.year === 0 ? [] : [{ label: executiveYearLabel(row.year), color: periodColors[index % periodColors.length], values: categories.map(label => row[key].length ? row[key].find(point => point.label === label)?.count ?? 0 : null) }]) };
}
