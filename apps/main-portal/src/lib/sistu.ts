import type { MaintenanceRecord } from "./sistu-maintenance.ts";
import type { CalibrationType } from "./sistu-calibration-workflow.ts";

export type SistuLab = { id: string; code: string; name: string; directorate: string; canEdit: boolean };
export type RecordState = "DRAFT" | "RECORDED" | "ARCHIVED";
export type Calibration = { function?: string; calibrationType?: CalibrationType; id: string; calibratedAt: string; calibratedYear: number; dueAt: string; dueYear: number; dueText: string; certificate: string; provider: string; result: string; source: string; notes: string; recordedAt: string };
export type LabAsset = { schedules?: Calibration[]; id: string; laboratoryId: string; labName: string; assetCode: string; name: string; manufacturer: string; model: string; serial: string; category: string; range: string; unit: string; location: string; condition: string; state: RecordState; revision: number; fields: string[]; source: string; sourceScheduleText?: string; notes: string; updatedAt: string; latest: Calibration | null };
export type DocumentVersion = { id: string; sequence: number; label: string; issuedAt: string; issuedYear: number; sourceUrl: string; source: string; checksum: string; fileName: string; hasFile: boolean; recordedAt: string };
export type LabDocument = { id: string; laboratoryId: string; labName: string; title: string; code: string; kind: string; state: RecordState; revision: number; fields: string[]; notes: string; updatedAt: string; latest: DocumentVersion | null; assetCount: number };
export type SistuEvent = { id: string; revision: number; kind: string; actor: string; recordedAt: string; snapshot: Record<string, unknown> };
export type SistuCatalog = { laboratories: SistuLab[]; assets: LabAsset[]; documents: LabDocument[]; relatedFields?: string[]; registerTotal?: number; registerPage?: number };
export type AssetDetail = { item: LabAsset; calibrations: Calibration[]; documents: LabDocument[]; history: SistuEvent[]; relatedPlans?: MaintenanceRecord[]; canEdit: boolean };
export type DocumentDetail = { item: LabDocument; versions: DocumentVersion[]; assets: LabAsset[]; history: SistuEvent[]; canEdit: boolean };
export type SistuFilter = { q: string; state: string; field: string; kind: string; due: string };
export const stateLabels: Record<string, string> = { DRAFT: "Draf", RECORDED: "Dicatat", ARCHIVED: "Diarsipkan" };
export const conditionLabels: Record<string, string> = { ACTIVE: "Aktif", OUT_OF_SERVICE: "Tidak beroperasi", UNDER_MAINTENANCE: "Dalam perawatan", CALIBRATION_DUE: "Perlu kalibrasi (tercatat)", RETIRED: "Purnatugas" };
export const documentKinds: Record<string, string> = { TEMPLATE: "Template", RECORD: "Rekaman", REFERENCE: "Referensi teknis", REPORT: "Laporan", APPROVAL: "Bukti pengesahan" };
export const eventLabels: Record<string, string> = { SOURCE_IMPORTED: "Draf sumber diimpor", ASSET_CREATED: "Alat ditambahkan", ASSET_UPDATED: "Rekaman alat diperbarui", CALIBRATION_RECORDED: "Kalibrasi dicatat", DOCUMENT_CREATED: "Dokumen ditambahkan", DOCUMENT_UPDATED: "Identitas dokumen diperbarui", VERSION_ADDED: "Versi baru ditambahkan", DOCUMENT_LINKED: "Dokumen ditautkan" };
export const massaFields = ["Massa", "Volume & Densitas", "Tekanan", "Gaya & Torsi", "Aliran"];
export type Personnel = { id: string; laboratoryId: string; name: string; role: string; fields: string[]; state: RecordState; revision: number; year: number; source: string; documentId: string; notes: string; updatedAt: string; competenceCount: number };
export type Competence = { id: string; sequence: number; kind: string; title: string; field: string; period: string; date: string; year: number; validUntil: string; result: string; evaluator: string; state: RecordState; source: string; documentId: string; recordedAt: string };
export type PersonnelDetail = { item: Personnel; competence: Competence[]; history: SistuEvent[] };
export type Observation = { sequence: number; at: string; label: string; value: number | null; derived: boolean; cell: string };
export type EnvironmentSeries = { id: string; laboratoryId: string; room: string; parameter: string; unit: string; sensor: string; assetId: string; year: number; month: number; timePrecision: "DATETIME" | "ORDER"; lower: number | null; upper: number | null; criteria: string; source: string; documentId: string; state: RecordState; revision: number; notes: string; count: number; valid: number; outside: number; minimum: number | null; maximum: number | null; mean: number | null; updatedAt: string };
export type EnvironmentDetail = { item: EnvironmentSeries; points: Observation[]; history: SistuEvent[] };
export type EnvironmentalAggregate = Pick<EnvironmentSeries, "laboratoryId" | "room" | "parameter" | "unit" | "year" | "month" | "state" | "count" | "valid" | "outside" | "minimum" | "maximum" | "mean" | "lower" | "upper"> & { hasBounds: boolean };
export type SistuSummary = { laboratories: SistuLab[]; labs: { id: string; name: string; code: string; equipment: number; equipmentDrafts: number; unknownCondition: number; personnel: number; personnelDrafts: number; personnelRecorded: number; withEvaluation: number; withTraining: number; documents: number; series: number; updatedAt: string | null }[]; environment: EnvironmentalAggregate[]; schedule: { year: number; count: number; exact: number; yearOnly: number }[]; years: number[]; year: number };
export type SistuCapabilitySummary = { groups: { kind: string; field: string; state: string; methodSource: string; count: number }[]; results: { kind: string; outcome: string; state: string; count: number }[]; scopes: { stage: string; state: string; count: number }[]; cmc: { status: string; verified: boolean; count: number }[] };
export const competenceLabels: Record<string, string> = { EVALUATION: "Evaluasi", TRAINING: "Pelatihan", GAP: "Analisis kesenjangan", DEVELOPMENT: "Pascapengembangan", AUTHORIZATION: "Bukti otorisasi" };
export const parameterLabels: Record<string, string> = { TEMPERATURE: "Suhu", HUMIDITY: "Kelembapan relatif", PRESSURE: "Tekanan udara", DENSITY: "Densitas udara" };
export const parameterUnits: Record<string, string[]> = { TEMPERATURE: ["°C"], HUMIDITY: ["%"], PRESSURE: ["Pa", "hPa"], DENSITY: ["kg/m³"] };
export const monthLabels = ["", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
export const sistuModules = [{ slug: "personnel", label: "Personel" }, { slug: "equipment", label: "Peralatan" }, { slug: "environment", label: "Pengamatan ruangan" }, { slug: "capabilities", label: "Metode & kapabilitas" }, { slug: "quality", label: "Tindakan mutu" }, { slug: "documents", label: "Dokumen & bukti" }];
export function filterPersonnel(items: Personnel[], q: string, state: string, field: string) {
  return items.filter(p => (state ? p.state === state : p.state !== "ARCHIVED") && (!field || p.fields.includes(field)) && (!q.trim() || [p.name, p.role].join(" ").toLocaleLowerCase().includes(q.trim().toLocaleLowerCase())));
}
export function environmentDomain(values: (number | null)[], bounds: (number | null)[] = []) {
  const valid = [...values, ...bounds].filter((n): n is number => n !== null && Number.isFinite(n));
  if (!valid.length) return [0, 1];
  const lo = Math.min(...valid), hi = Math.max(...valid), pad = (hi - lo || Math.abs(hi) * .05 || 1) * .12;
  return [lo - pad, hi + pad];
}
// Normalized CSV is intentionally explicit: timestamps include their zone;
// blanks remain missing and workbook formulas are never evaluated here.
export function parseObservationCSV(text: string): Observation[] {
  const rows: string[][] = []; let row: string[] = [], field = "", quoted = false;
  const source = text.replace(/^\uFEFF/, ""); const separator = source.split(/\r?\n/, 1)[0].includes(";") ? ";" : ",";
  for (let i = 0; i <= source.length; i++) {
    const c = source[i];
    if (c === '"') { if (quoted && source[i + 1] === '"') { field += '"'; i++; } else quoted = !quoted; }
    else if (!quoted && (c === separator || c === "\n" || c === undefined)) { row.push(field.replace(/\r$/, "")); field = ""; if (c !== separator) { if (row.some(v => v.trim())) rows.push(row); row = []; } }
    else field += c;
  }
  if (quoted) throw new Error("Tanda kutip CSV belum ditutup.");
  const header = rows.shift()?.map(v => v.trim().toLowerCase());
  if (!header || header[0] !== "waktu" || header[1] !== "nilai") throw new Error("Dua kolom awal CSV harus waktu,nilai. Tambahkan label dan sel_sumber jika diperlukan.");
  if (!rows.length || rows.length > 20000) throw new Error("CSV harus berisi 1–20.000 pengamatan.");
  return rows.map((cells, i) => {
    const raw = (cells[1] ?? "").trim(); const value = raw === "" ? null : Number(raw.replace(",", "."));
    if (value !== null && !Number.isFinite(value)) throw new Error(`Nilai baris ${i + 2} bukan angka.`);
    return { sequence: i + 1, at: (cells[0] ?? "").trim(), value, label: cells[2]?.trim() || cells[0]?.trim() || `Pengamatan ${i + 1}`, cell: cells[3]?.trim() || `CSV!B${i + 2}`, derived: false };
  });
}
export function defaultSistuLab(profile: string | undefined, laboratories?: { id: string }[]): string {
  return laboratories?.[0]?.id || (profile === "tk" ? "SNSU-SUHU" : "SNSU-MASSA");
}
export function sourceHref(value: string): string | undefined {
  try { const url = new URL(value); return url.protocol === "https:" && !url.username && !url.password ? url.href : undefined; } catch { return undefined; }
}
export function sistuDate(value: string, year = 0): string {
  if (value) { const date = new Date(value.length === 10 ? value + "T00:00:00Z" : value); if (!Number.isNaN(date.valueOf())) return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: value.length === 10 ? "UTC" : "Asia/Jakarta" }).format(date); }
  return year ? String(year) : "Belum tercatat";
}
export function calibrationDue(value: Calibration | null, sourceText?: string): string {
  if (!value) return sourceText || "Belum tercatat";
  const dated = value.dueAt || value.dueYear;
  return dated ? sistuDate(value.dueAt, value.dueYear) : value.dueText || "Belum tercatat";
}
export function duePrecision(value: Calibration | null): "exact" | "year" | "unknown" { return value?.dueAt ? "exact" : value?.dueYear ? "year" : "unknown"; }
export function assetSchedules(asset: LabAsset): Calibration[] { return asset.schedules?.length ? asset.schedules : asset.latest ? [asset.latest] : []; }
export function assetDuePrecisions(asset: LabAsset) { const list = assetSchedules(asset); return list.length ? [...new Set(list.map(duePrecision))] : ["unknown"]; }
export function filterAssets(items: LabAsset[], filter: SistuFilter) {
  const q = filter.q.trim().toLocaleLowerCase();
  const matches = items.filter(v => (filter.state ? v.state === filter.state : v.state !== "ARCHIVED") && (!filter.field || v.fields.includes(filter.field)) && (!filter.due || assetDuePrecisions(v).includes(filter.due)) && (!q || [v.name, v.assetCode, v.serial, v.manufacturer, v.model, v.location, v.serial && "SN" + v.serial, v.serial && "SN " + v.serial].join(" ").toLocaleLowerCase().includes(q)));
  if (!q) return matches;
  const exact = (asset: LabAsset) => [asset.assetCode, asset.serial, "SN" + asset.serial, "SN " + asset.serial].some(value => value.toLocaleLowerCase() === q);
  return matches.sort((a, b) => Number(exact(b)) - Number(exact(a)));
}
export function filterDocuments(items: LabDocument[], filter: SistuFilter) {
  const q = filter.q.trim().toLocaleLowerCase();
  return items.filter(v => (filter.state ? v.state === filter.state : v.state !== "ARCHIVED") && (!filter.field || v.fields.includes(filter.field)) && (!filter.kind || v.kind === filter.kind) && (!q || [v.title, v.code, v.notes, v.latest?.fileName, v.latest?.source].join(" ").toLocaleLowerCase().includes(q)));
}
export function scheduleYears(items: LabAsset[]): { label: string; count: number; exact: number; yearOnly: number }[] {
  const groups = new Map<string, { label: string; count: number; exact: number; yearOnly: number }>();
  for (const asset of items.filter(v => v.state !== "ARCHIVED")) {
    for (const latest of assetSchedules(asset)) {
      if (!latest.dueAt && !latest.dueYear) continue;
      const label = latest.dueAt ? latest.dueAt.slice(0, 4) : String(latest.dueYear);
      const group = groups.get(label) ?? { label, count: 0, exact: 0, yearOnly: 0 };
      group.count++; if (latest.dueAt) group.exact++; else group.yearOnly++; groups.set(label, group);
    }
  }
  return [...groups.values()].sort((a, b) => a.label.localeCompare(b.label));
}
