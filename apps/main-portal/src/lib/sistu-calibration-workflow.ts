import type { EvidenceOption } from "./sistu-capabilities.ts";

export type CalibrationType = "UNKNOWN" | "INTERNAL" | "EXTERNAL";
export const calibrationTypes: Record<CalibrationType, string> = { UNKNOWN: "Belum diketahui", INTERNAL: "Internal", EXTERNAL: "Eksternal" };

export const externalCalibrationStages = [
  { code: "PLANNING", date: "planning", label: "Perencanaan" },
  { code: "QUOTATION", date: "quotation", label: "Penawaran" },
  { code: "OUTBOUND_SHIPPING", date: "outboundShipping", label: "Pengiriman keluar" },
  { code: "CALIBRATION", date: "calibration", label: "Proses kalibrasi" },
  { code: "CALIBRATION_COMPLETE", date: "calibrationComplete", label: "Kalibrasi selesai" },
  { code: "CERTIFICATE_ISSUED", date: "certificateIssued", label: "Sertifikat terbit" },
  { code: "RETURN_SHIPPING", date: "returnShipping", label: "Pengiriman kembali" },
  { code: "RECEIVED_LAB", date: "receivedLab", label: "Diterima lab" },
] as const;
export type ExternalCalibrationStage = "UNKNOWN" | typeof externalCalibrationStages[number]["code"];
export type ExternalCalibrationDate = typeof externalCalibrationStages[number]["date"];
export type ExternalCalibrationCost = "estimate" | "quotation" | "calibration" | "outboundShipping" | "returnShipping";
export type RecalibrationProof = { purpose: "QUOTATION" | "CERTIFICATE"; documentVersionId: string; section?: string };
export type WorkflowEvidence = RecalibrationProof & { target: EvidenceOption };
export type ExternalCalibration = {
  stage: ExternalCalibrationStage;
  dates: Record<ExternalCalibrationDate, string>;
  costs: Record<ExternalCalibrationCost, number | null>;
  outboundForwarder: string;
  returnForwarder: string;
  proofs: RecalibrationProof[];
};
export type ExternalCalibrationTotals = { shipping: number | null; actual: number | null };
export function emptyExternalCalibration(): ExternalCalibration {
  return { stage: "UNKNOWN", dates: { planning: "", quotation: "", outboundShipping: "", calibration: "", calibrationComplete: "", certificateIssued: "", returnShipping: "", receivedLab: "" },
    costs: { estimate: null, quotation: null, calibration: null, outboundShipping: null, returnShipping: null }, outboundForwarder: "", returnForwarder: "", proofs: [] };
}
export function externalCalibrationValue(value?: Partial<ExternalCalibration> | null): ExternalCalibration {
  const empty = emptyExternalCalibration();
  return { ...empty, ...value, dates: { ...empty.dates, ...value?.dates }, costs: { ...empty.costs, ...value?.costs }, proofs: value?.proofs || [] };
}
export function externalCalibrationStageLabel(stage?: string) {
  return externalCalibrationStages.find(item => item.code === stage)?.label || "Tahap belum diketahui";
}
export function externalCalibrationTotals(costs: Partial<ExternalCalibration["costs"]>): ExternalCalibrationTotals {
  const shipping = costs.outboundShipping == null || costs.returnShipping == null ? null : costs.outboundShipping + costs.returnShipping;
  return { shipping, actual: costs.calibration == null || shipping === null ? null : costs.calibration + shipping };
}
