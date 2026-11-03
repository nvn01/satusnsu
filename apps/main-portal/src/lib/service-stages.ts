export const servicePhaseDefinitions = [
  { code: "lab-total", label: "Penerimaan lab → pengesahan" },
  { code: "receipt", label: "Penerimaan UPK → penerimaan lab" },
  { code: "function-check", label: "Penerimaan lab → cek fungsi" },
  { code: "measurement-start", label: "Cek fungsi → mulai pengukuran" },
  { code: "measurement", label: "Mulai → selesai pengukuran" },
  { code: "report", label: "Selesai pengukuran → selesai laporan" },
  { code: "verification", label: "Selesai laporan → verifikasi" },
  { code: "approval", label: "Verifikasi → persetujuan" },
  { code: "authorization", label: "Persetujuan → pengesahan" },
  { code: "ready", label: "Pengesahan → alat dapat diambil" },
  { code: "collection", label: "Alat dapat diambil → sudah diambil" },
] as const;

export type ServicePhaseSummary = { code: string; label: string; from: string; to: string; valid: number; missing: number; invalid: number; medianDays: number | null };
export type ServiceStageReview = { requests: number; phases: ServicePhaseSummary[]; unit: string };
