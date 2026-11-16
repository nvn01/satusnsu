import type { AnalysisOption } from "./analysis-pages.ts";

export const backlogV2Metric = "backlog-v2";
const source = { view: "services", metric: backlogV2Metric, field: "massa", chartType: "bar" };
export const backlogStatusOption: AnalysisOption = {
  id: "backlog-massa-v2-status", title: "Status pendaftaran Massa · SPARTA V2",
  source, group: "Kelompok Status", fixedLab: "massa", years: true, overview: false,
};
export const backlogAgeOption: AnalysisOption = {
  id: "backlog-massa-v2-age", title: "Umur sejak daftar · Massa · SPARTA V2",
  source, group: "Kelompok Umur", fixedLab: "massa", years: true, overview: false,
};

export const backlogAgeScopes = [
  { key: "process", label: "Dalam proses" },
  { key: "signed", label: "Disahkan" },
  { key: "process-signed", label: "Dalam proses + disahkan" },
] as const;
export type BacklogAgeScope = (typeof backlogAgeScopes)[number]["key"];
export function backlogAgeScope(value: string | null): BacklogAgeScope {
  return value === "signed" || value === "process-signed" ? value : "process";
}

export type BacklogMassaSource = {
  publicationId: string;
  revision: number;
  file: string;
  sha256: string;
  declaredCutoff: string;
  observedLatest: string;
  lastMassaRegistration: string;
  ageReference: string;
  massaAllYears: number;
  undatedMassa: number;
};

export type BacklogMassaReview = {
  source: BacklogMassaSource | null;
  orders: number;
  groups: Record<string, number>;
  age: Record<BacklogAgeScope, { label: string; count: number }[]>;
  withoutOrderNumber: number;
  withoutProcess: number;
  delivered: number;
  withoutDeliveryDate: number;
  withoutSignatureDate: number;
};
