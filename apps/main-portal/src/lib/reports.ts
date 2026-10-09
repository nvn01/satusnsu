export type ReportDocument = {
  id: string;
  title: string;
  description: string;
  format: "XLSX" | "PDF";
  downloadUrl: string;
  filename: string;
};

export const mrbReports: readonly ReportDocument[] = [
  {
    id: "mrb-achievements",
    title: "Rekap Capaian SNSU MRB",
    description: "Rekap capaian, diagram, dan rincian data laboratorium SNSU MRB.",
    format: "XLSX",
    downloadUrl: "/api/analytics/mrb-performance/export?workbook=mrb",
    filename: "Rekap-Capaian-SNSU-MRB.xlsx",
  },
];
