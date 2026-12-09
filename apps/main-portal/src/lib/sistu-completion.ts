import type { AssetDetail } from "./sistu.ts";
import type { MaintenanceRecord } from "./sistu-maintenance.ts";
import type { EvidenceOption } from "./sistu-capabilities.ts";
import { externalCalibrationValue } from "./sistu-calibration-workflow.ts";

export type CompletionRecordInput = { assetId: string; assetRevision: number; function: string; calibratedAt: string; dueAt: string; certificate: string; documentVersionId: string; provider: string; result: string; notes: string };
export type CalibrationCompletion = { id: string; planId: string; planVersionId: string; planRevision: number; receivedLab: string; recordedAt: string; actor: { id: string; name: string }; reason: string; records: (CompletionRecordInput & { calibrationId: string; source: string; proof: EvidenceOption })[] };
export type CompletionResponse = { id: string; revision: number; replayed: boolean; completion: CalibrationCompletion };

export function completionDate(value: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value) || value < "1900-01-01" || value > "2200-12-31") return false;
  const date = new Date(value + "T00:00:00Z");
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === value;
}
export function completionAssetIds(item: Pick<MaintenanceRecord, "data">) {
  const members = item.data.recalibration?.members;
  const ids = members?.length ? members.map(member => member.assetId || "") : [item.data.assetId];
  return [...new Set(ids.filter(Boolean))];
}
export function completionProofs(item: Pick<MaintenanceRecord, "data" | "workflowEvidence">) {
  const process = externalCalibrationValue(item.data.externalCalibration);
  const ids = new Set(process.proofs.filter(proof => proof.purpose === "CERTIFICATE").map(proof => proof.documentVersionId));
  return (item.workflowEvidence || []).filter(proof => proof.purpose === "CERTIFICATE" && ids.has(proof.documentVersionId) && proof.target?.hasFile && proof.target.state !== "ARCHIVED");
}
export function completionEligibility(item: MaintenanceRecord) {
  const issues: string[] = [], process = externalCalibrationValue(item.data.externalCalibration);
  if (item.completion) issues.push("Rencana ini sudah diselesaikan dan catatan kalibrasinya sudah dibuat.");
  if (item.kind !== "RECALIBRATION_PLAN" || item.data.state === "ARCHIVED" || item.data.state === "CANCELLED") issues.push("Penyelesaian tersedia untuk rencana rekalibrasi aktif.");
  if (process?.stage !== "RECEIVED_LAB") issues.push("Simpan tahap Diterima lab terlebih dahulu.");
  if (!completionDate(process?.dates.receivedLab || "")) issues.push("Catat dan simpan tanggal Diterima lab yang lengkap.");
  if (!completionProofs(item).length) issues.push("Simpan setidaknya satu versi bukti Sertifikat dengan berkas aktif pada rencana.");
  const members = item.data.recalibration?.members;
  if (members?.length ? members.some(member => !member.assetId) : !item.data.assetId) issues.push("Tautkan seluruh alat pada rencana ke inventaris, lalu simpan.");
  return { issues, assetIds: completionAssetIds(item), proofs: completionProofs(item) };
}
export function completionFunctions(detail: Pick<AssetDetail, "calibrations">) {
  return [...new Set(detail.calibrations.map(record => record.function?.trim() || "").filter(Boolean))];
}
export function completionLatestDate(item: Pick<MaintenanceRecord, "data">) {
  const dates = item.data.externalCalibration?.dates;
  return [dates?.receivedLab, dates?.certificateIssued].filter((value): value is string => Boolean(value && completionDate(value))).sort()[0] || "2200-12-31";
}
export function initialCompletionRecords(item: MaintenanceRecord, details: AssetDetail[]): CompletionRecordInput[] {
  return completionAssetIds(item).map(assetId => ({ assetId, assetRevision: details.find(detail => detail.item.id === assetId)?.item.revision || 0,
    function: "", calibratedAt: "", dueAt: "", certificate: "", documentVersionId: "", provider: "", result: "", notes: "" }));
}
const normalizedFunction = (value: string) => value.trim().replace(/\s+/g, " ").toLocaleLowerCase("id-ID");
export function completionProblems(item: MaintenanceRecord, details: AssetDetail[], records: CompletionRecordInput[], confirmed: boolean, reason: string) {
  const issues = [...completionEligibility(item).issues], assetIds = completionAssetIds(item), proofs = completionProofs(item);
  if (!confirmed) issues.push("Konfirmasi tinjauan PIC sebelum menyelesaikan rencana.");
  if (!reason.trim()) issues.push("Isi alasan penyelesaian.");
  if (records.some(record => !assetIds.includes(record.assetId))) issues.push("Catatan hanya boleh dibuat untuk alat yang ditautkan pada rencana.");
  for (const assetId of assetIds) {
    const detail = details.find(detail => detail.item.id === assetId), rows = records.filter(record => record.assetId === assetId);
    if (!detail || detail.item.laboratoryId !== item.laboratoryId || detail.item.state === "ARCHIVED" || !detail.canEdit) { issues.push("Alat terkait belum tersedia atau tidak dapat diedit pada laboratorium ini."); continue; }
    const label = detail.item.serial || detail.item.assetCode || detail.item.name;
    if (!rows.length) issues.push("Sertakan setidaknya satu catatan untuk alat " + label + ".");
    const functions = new Set<string>();
    for (const row of rows) {
      if (row.assetRevision !== detail.item.revision) issues.push("Revisi alat " + label + " berubah. Muat ulang sebelum melanjutkan.");
      const name = normalizedFunction(row.function);
      if ((!name && (rows.length > 1 || completionFunctions(detail).length)) || functions.has(name)) issues.push("Pilih fungsi yang berbeda dan tidak kosong untuk setiap catatan alat " + label + ".");
      functions.add(name);
      if (!completionDate(row.calibratedAt)) issues.push("Isi tanggal kalibrasi lengkap untuk alat " + label + ".");
      else if (row.calibratedAt > completionLatestDate(item)) issues.push("Tanggal kalibrasi alat " + label + " tidak boleh setelah tanggal Diterima lab atau Sertifikat terbit yang tersimpan.");
      if (row.dueAt && (!completionDate(row.dueAt) || row.dueAt < row.calibratedAt)) issues.push("Jadwal berikutnya alat " + label + " harus kosong atau tanggal yang tidak mendahului kalibrasi.");
      if (!row.certificate.trim()) issues.push("Isi nomor sertifikat untuk alat " + label + ".");
      if (!proofs.some(proof => proof.documentVersionId === row.documentVersionId)) issues.push("Pilih versi Sertifikat tersimpan untuk alat " + label + ".");
    }
  }
  return [...new Set(issues)];
}
