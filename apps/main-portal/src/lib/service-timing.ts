export const serviceTimingOptions = [
  { id: "timing-duration", title: "Durasi daftar sampai pengesahan", group: "Rentang durasi", timing: "duration", chartType: "bar" },
  { id: "timing-target", title: "Pengesahan dibanding target selesai", group: "Bidang", timing: "target", chartType: "target" },
  { id: "timing-measurement", title: "Observasi lama pengukuran", group: "Bidang", timing: "measurement", chartType: "bar" },
].map(({ timing, chartType, ...option }) => ({ ...option, source: { view: "services", metric: "service-timing", timing, chartType, year: 0 }, labs: true, years: true, overview: false }));

export type ServiceTimingReview = {
  requests: number; valid: number; missing: number; invalid: number; within: number; late: number;
  yearBasis: string; unit: string;
};
