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
  const status = row.status === "reported" ? "Tercatat" : row.status === "partial" ? "Parsial" : "Belum tersedia";
  return row.totalCells !== undefined && row.reportedCells !== undefined ? `${status} · ${row.reportedCells}/${row.totalCells} sel bulanan` : status;
}
