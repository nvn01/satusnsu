export type ReportDocument = {
  id: string;
  title: string;
  description: string;
  format: "XLSX" | "PDF";
  category: string;
  downloadUrl: string;
  filename: string;
};

export const mrbReports: readonly ReportDocument[] = [
  {
    id: "mrb-achievements",
    title: "Rekap Capaian SNSU MRB",
    description: "Rekap capaian, diagram, dan rincian data laboratorium SNSU MRB.",
    format: "XLSX",
    category: "Rekap capaian",
    downloadUrl: "/api/analytics/mrb-performance/export?workbook=mrb",
    filename: "Rekap-Capaian-SNSU-MRB.xlsx",
  },
];

export type ComposerSection = {
  id: string;
  title: string;
  category: string;
  description: string;
  supportsLaboratory: boolean;
  supportsSubscope: boolean;
  mrbOnly?: boolean;
  available: boolean;
  reason?: string;
};
export type ComposerCatalogue = {
  sections: ComposerSection[];
  laboratories: { field: string; label: string }[];
  subscopes: { code: string; name: string; measurements: { code: string; name: string }[] }[];
  years: string[];
  maxSections: number;
  maxRows: number;
  scope: string;
};
export type ComposerFilters = { year: string; directorate: string; field: string; subscope: string; measurement: string; sections?: string[] };

export function reportComposerQuery(filters: ComposerFilters) {
  const query = new URLSearchParams({ year: filters.year, directorate: filters.directorate });
  for (const key of ["field", "subscope", "measurement"] as const) if (filters[key]) query.set(key, filters[key]);
  if (filters.sections?.length) query.set("sections", filters.sections.join(","));
  return query.toString();
}

export function availableReportSections(sections: readonly ComposerSection[], selected: readonly string[]) {
  const allowed = new Set(sections.filter(section => section.available).map(section => section.id));
  return [...new Set(selected)].filter(id => allowed.has(id));
}
