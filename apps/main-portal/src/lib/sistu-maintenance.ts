import type { LabAsset } from "./sistu.ts";
import { sistuScopeHref } from "./sistu-subscopes.ts";
import { externalCalibrationStageLabel, type ExternalCalibration, type ExternalCalibrationTotals, type WorkflowEvidence } from "./sistu-calibration-workflow.ts";
import type { CalibrationCompletion } from "./sistu-completion.ts";

export type MaintenanceVersion = {
  revision: number; reason: string; data: MaintenanceData; recordedAt: string; workflowEvidence?: WorkflowEvidence[];
};
export type MaintenanceDetail = { item: MaintenanceRecord; history: MaintenanceVersion[] };

export type RecalibrationMember = { name: string; assetId?: string; specification?: string; manufacturer?: string; serial?: string; intervalYears?: number; provider?: string };
export type RecalibrationSource = { workbook: string; cell: string; range?: string; status?: string; fill?: string; value?: string; formula?: string; note?: string };
export type RecalibrationDetails = { month?: number; serial?: string; intervalYears?: number; members?: RecalibrationMember[]; source?: RecalibrationSource };
export type MaintenanceData = { name: string; assetId: string; year: number; at: string; period: string; dueAt: string; dueYear: number; manufacturer: string; specification: string; provider: string; state: string; costKind: string; costRupiah: number | null; currencyText: string; foreignFeeText: string; source: string; sourceChecksum: string; sourceSheet: string; sourceRow: number; notes: string; recalibration?: RecalibrationDetails; externalCalibration?: ExternalCalibration };
export type MaintenanceRecord = { id: string; versionId?: string; laboratoryId: string; labName: string; kind: string; sourceKey: string; revision: number; data: MaintenanceData; recordedAt: string; hash: string; externalTotals?: ExternalCalibrationTotals; workflowEvidence?: WorkflowEvidence[]; completion?: CalibrationCompletion | null };
export type MaintenanceCandidate = { sourceKey: string; sheet: string; row: number; kind: string; laboratoryId: string; labName: string; data: MaintenanceData; before?: MaintenanceData; revision: number; id: string; status: string; issues: string[] };
export const maintenanceEditStates: Record<string, string> = { PLANNED: "Rencana", IN_PROGRESS: "Proses", COMPLETED: "Selesai", CANCELLED: "Dibatalkan" };
export const maintenanceStates: Record<string, string> = { ...maintenanceEditStates, REPORTED: "Dilaporkan · perlu tinjauan", ARCHIVED: "Diarsipkan" };
export function recalibrationStatusLabel(data: MaintenanceData) {
  return data.state === "CANCELLED" || data.state === "ARCHIVED" ? maintenanceStates[data.state] : externalCalibrationStageLabel(data.externalCalibration?.stage);
}
export const maintenanceCostKinds: Record<string, string> = { ESTIMATE: "Estimasi", REALIZATION: "Realisasi", UNKNOWN: "Jenis belum dipastikan" };
export function maintenanceAmount(value: number | null) { return value === null ? "Belum tersedia" : value.toLocaleString("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }); }
export function emptyMaintenance(): MaintenanceData { return { name: "", assetId: "", year: 0, at: "", period: "", dueAt: "", dueYear: 0, manufacturer: "", specification: "", provider: "", state: "PLANNED", costKind: "ESTIMATE", costRupiah: null, currencyText: "", foreignFeeText: "", source: "", sourceChecksum: "", sourceSheet: "", sourceRow: 0, notes: "" }; }

export function maintenanceAssetChoices(assets: LabAsset[], query: string, selectedId = "") {
  const search = query.trim().toLocaleLowerCase("id-ID");
  return assets.filter(asset => asset.id === selectedId || asset.state !== "ARCHIVED" &&
    (!search || [asset.name, asset.assetCode, asset.manufacturer, asset.model, asset.serial, asset.location].some(value => value.toLocaleLowerCase("id-ID").includes(search))));
}

export function recalibrationIdentityDifferences(source: Pick<RecalibrationMember, "name" | "manufacturer" | "serial">, asset: LabAsset) {
  const fields: [string, string | undefined, string][] = [["Nama", source.name, asset.name], ["Merek", source.manufacturer, asset.manufacturer], ["Nomor seri", source.serial, asset.serial]];
  return fields.filter(([, original, inventory]) => original?.trim() && inventory.trim() && original.trim().toLocaleLowerCase("id-ID") !== inventory.trim().toLocaleLowerCase("id-ID")).map(([label]) => label);
}

export function recalibrationLinkCoverage(data: MaintenanceData) {
  const members = data.recalibration?.members;
  return members?.length ? { total: members.length, linked: members.filter(member => !!member.assetId).length }
    : { total: 1, linked: data.assetId ? 1 : 0 };
}

export function recalibrationPlanHref(lab: string, id: string, context: Pick<URLSearchParams, "get"> = new URLSearchParams()) {
  return sistuScopeHref("equipment", context, { lab, view: "maintenance", kind: "RECALIBRATION_PLAN", plan: id });
}
