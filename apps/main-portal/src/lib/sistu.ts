export type SistuLab = { id: string; code: string; name: string; directorate: string; canEdit: boolean };
export type RecordState = "DRAFT" | "RECORDED" | "ARCHIVED";
export type Calibration = { function?: string; id: string; calibratedAt: string; calibratedYear: number; dueAt: string; dueYear: number; dueText: string; certificate: string; provider: string; result: string; source: string; notes: string; recordedAt: string };
export type LabAsset = { schedules?: Calibration[]; id: string; laboratoryId: string; labName: string; assetCode: string; name: string; manufacturer: string; model: string; serial: string; category: string; range: string; unit: string; location: string; condition: string; state: RecordState; revision: number; fields: string[]; source: string; sourceScheduleText?: string; notes: string; updatedAt: string; latest: Calibration | null };
export type DocumentVersion = { id: string; sequence: number; label: string; issuedAt: string; issuedYear: number; sourceUrl: string; source: string; checksum: string; fileName: string; hasFile: boolean; recordedAt: string };
export type LabDocument = { id: string; laboratoryId: string; labName: string; title: string; code: string; kind: string; state: RecordState; revision: number; fields: string[]; notes: string; updatedAt: string; latest: DocumentVersion | null; assetCount: number };
export type SistuEvent = { id: string; revision: number; kind: string; actor: string; recordedAt: string; snapshot: Record<string, unknown> };
export type SistuCatalog = { laboratories: SistuLab[]; assets: LabAsset[]; documents: LabDocument[] };
export type AssetDetail = { item: LabAsset; calibrations: Calibration[]; documents: LabDocument[]; history: SistuEvent[]; canEdit: boolean };
export type DocumentDetail = { item: LabDocument; versions: DocumentVersion[]; assets: LabAsset[]; history: SistuEvent[]; canEdit: boolean };
export type SistuFilter = { q: string; state: string; field: string; kind: string; due: string };
export const stateLabels: Record<string, string> = { DRAFT: "Draf", RECORDED: "Dicatat", ARCHIVED: "Diarsipkan" };
export const conditionLabels: Record<string, string> = { ACTIVE: "Aktif", OUT_OF_SERVICE: "Tidak beroperasi", UNDER_MAINTENANCE: "Dalam perawatan", CALIBRATION_DUE: "Perlu kalibrasi (tercatat)", RETIRED: "Purnatugas" };
export const documentKinds: Record<string, string> = { TEMPLATE: "Template", RECORD: "Rekaman", REFERENCE: "Referensi teknis", REPORT: "Laporan", APPROVAL: "Bukti pengesahan" };
export const eventLabels: Record<string, string> = { SOURCE_IMPORTED: "Draf sumber diimpor", ASSET_CREATED: "Alat ditambahkan", ASSET_UPDATED: "Rekaman alat diperbarui", CALIBRATION_RECORDED: "Kalibrasi dicatat", DOCUMENT_CREATED: "Dokumen ditambahkan", DOCUMENT_UPDATED: "Identitas dokumen diperbarui", VERSION_ADDED: "Versi baru ditambahkan", DOCUMENT_LINKED: "Dokumen ditautkan" };
export const massaFields = ["Massa", "Volume & Densitas", "Tekanan", "Gaya & Torsi", "Aliran"];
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
  return items.filter(v => (filter.state ? v.state === filter.state : v.state !== "ARCHIVED") && (!filter.field || v.fields.includes(filter.field)) && (!filter.due || assetDuePrecisions(v).includes(filter.due)) && (!q || [v.name, v.assetCode, v.serial, v.manufacturer, v.model, v.location].join(" ").toLocaleLowerCase().includes(q)));
}
export function filterDocuments(items: LabDocument[], filter: SistuFilter) {
  const q = filter.q.trim().toLocaleLowerCase();
  return items.filter(v => (filter.state ? v.state === filter.state : v.state !== "ARCHIVED") && (!filter.field || v.fields.includes(filter.field)) && (!filter.kind || v.kind === filter.kind) && (!q || [v.title, v.code, v.notes].join(" ").toLocaleLowerCase().includes(q)));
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
