export type QuarterCoverage = {
  label: string;
  year: string;
  status: "reported" | "partial" | "missing";
  value: number | null;
  reportedCells?: number;
  totalCells?: number;
  cutoff?: string;
  observedThrough?: string;
};

export function quarterCoverageLabel(row: QuarterCoverage) {
  if (row.status === "partial" && !row.cutoff && row.totalCells !== undefined && row.totalCells > 0 && row.reportedCells === row.totalCells) return `${row.reportedCells}/${row.totalCells} sel bulanan · cakupan waktu belum dikonfirmasi`;
  const status = row.status === "reported" ? "Tercatat" : row.status === "partial" ? "Parsial" : "Belum tersedia";
  return row.totalCells !== undefined && row.reportedCells !== undefined ? `${status} · ${row.reportedCells}/${row.totalCells} sel bulanan` : status;
}
