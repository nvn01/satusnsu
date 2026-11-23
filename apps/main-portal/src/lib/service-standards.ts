export const serviceStandardLabels = ["Respons pendaftaran", "Pelaksanaan kalibrasi", "Penyeliaan", "Kalab", "Direktur"] as const;
export const serviceStandardCohort = (value: string | null) => value === "year" ? "year" : "pilot";

export type ServiceStandardStage = {
  id: string; label: string; masterLabel: string; days: number | null;
  covered: number; within: number; late: number; missing: number; other: number;
};
export type ServiceStandardReview = {
  source: null | { publicationId: string; revision: number; file: string; sha256: string; pilotFrom: string; pilotThrough: string; declaredSourceDate: string };
  cohort: string; orders: number; completeReview: number; noMonitoring: number; stages: ServiceStandardStage[];
  delay?: { lateOrders: number; lateObservations: number; finalLateOrders: number; finalWithinOrders: number;
    finalUnknownOrders: number; finalInvalidOrders: number; targetChangedOrders: number };
};

export type ServiceStandardOrder = {
  applicationId?: string; laboratory?: string; laboratoryCode?: string;
  sourceId: string; order: string; registered: string; sourceStatus: string; certificate: string;
  milestones: Record<string, string>;
  monitoring: { sourceId: string; stage: string; target: number; realization: number; status: string }[];
  targetChanges: { sourceId: string; changedOn: string; oldTarget: string; newTarget: string; reason: string; approval: string; processedAt: string; timingContext?: string }[];
};

export function serviceStandardDate(value?: string) {
  if (!value || value.startsWith("0000-00-00")) return "Belum tercatat";
  const date = new Date(value + "T00:00:00Z");
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value) || !Number.isFinite(date.getTime()) || date.toISOString().slice(0, 10) !== value) return value + " · perlu diperiksa";
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(date);
}

export function serviceStandardTargetDirection(oldTarget: string, newTarget: string) {
  const valid = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value) && !value.startsWith("0000") &&
    Number.isFinite(Date.parse(value)) && new Date(value).toISOString().slice(0, 10) === value;
  if (!valid(oldTarget) || !valid(newTarget)) return "Tanggal belum dapat dibandingkan";
  return newTarget > oldTarget ? "Target mundur" : newTarget < oldTarget ? "Target maju" : "Target tetap";
}

export function serviceStandardHref(year: string, cohort: string, stage?: string, lab = "massa") {
  return "/services/turnaround-time?" + new URLSearchParams({ year, ...(lab ? { lab } : {}), cohort,
    chart: "standards-delays", delayView: "late", ...(stage ? { lateStage: stage } : {}) });
}

export function serviceStandardOverviewHref(params: Pick<URLSearchParams, "get">, year = params.get("year") || "2026") {
  const query = new URLSearchParams({ year, tat: "standards", cohort: params.get("cohort") === "pilot" ? "pilot" : "year", directorate: "mrb" });
  for (const key of ["lab", "subscope", "measurement"]) { const value = params.get(key); if (value) query.set(key, value); }
  return "/services/turnaround-time?" + query;
}

const legacyStandardOptions = [
  { id: "standards-massa", title: "Kelengkapan monitoring review · Massa", group: "Kelengkapan monitoring review" },
  ...serviceStandardLabels.map((label, index) => ({ id: "standards-massa-" + (index + 1), title: "Status " + label + " menurut SPARTA · Massa", group: "Status " + label })),
].map(option => ({ ...option, source: { view: "services", metric: "service-standards", field: "massa", year: 0, cohort: "pilot", chartType: "bar" },
  fixedLab: "massa", years: true, overview: false }));

export const serviceStandardOptions = [...legacyStandardOptions, {
  id: "standards-delays", title: "Tahap yang melewati target", group: "Bidang",
  source: { view: "services", metric: "service-standards", year: 0, cohort: "year", directorate: "mrb", chartType: "bar" },
  labs: true, fixedLab: undefined, years: true, overview: false,
}];
