export const serviceStandardLabels = ["Respons pendaftaran", "Pelaksanaan kalibrasi", "Penyeliaan", "Kalab", "Direktur"] as const;
export const serviceStandardCohort = (value: string | null) => value === "year" ? "year" : "pilot";

export type ServiceStandardStage = {
  id: string; label: string; masterLabel: string; days: number | null;
  covered: number; within: number; late: number; missing: number; other: number;
};
export type ServiceStandardReview = {
  source: null | { publicationId: string; revision: number; file: string; sha256: string; pilotFrom: string; pilotThrough: string; declaredSourceDate: string };
  cohort: string; orders: number; completeReview: number; noMonitoring: number; stages: ServiceStandardStage[];
};

export function serviceStandardHref(year: string, cohort: string, stage?: string) {
  return "/services/turnaround-time?" + new URLSearchParams({ year, lab: "massa", tat: "standards", cohort,
    chart: "standards-massa" + (stage ? "-" + stage : "") });
}

export function serviceStandardMode(requested: string | null, filtered: boolean, exploring: boolean) {
  if (requested === "standards" || requested === "targets") return requested;
  return filtered || exploring ? "targets" : "standards";
}

export const serviceStandardOptions = [
  { id: "standards-massa", title: "Kelengkapan monitoring review · Massa", group: "Kelengkapan monitoring review" },
  ...serviceStandardLabels.map((label, index) => ({ id: "standards-massa-" + (index + 1), title: "Status " + label + " menurut SPARTA · Massa", group: "Status " + label })),
].map(option => ({ ...option, source: { view: "services", metric: "service-standards", field: "massa", year: 0, cohort: "pilot", chartType: "bar" },
  fixedLab: "massa", years: true, overview: false }));
