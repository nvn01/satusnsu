import type { EnvironmentalAggregate, SistuSummary } from "./sistu";
import type { SistuCapabilitySummary } from "./sistu";
import type { WorkSummary } from "./sistu-works";
import type { SubscopeSummary } from "./sistu-subscopes";

export type OverviewObject = { id: string; laboratoryId: string; kind: string; title: string; state: string; versionId: string; year: number; room: string; parameter: string; month: number; updatedAt: string; reason: string; href: string };
export type RecentChange = { id: string; kind: string; recordedAt: string; actor: string; objectId: string; laboratoryId: string; objectKind: string; title: string; versionId: string; year: number; room: string; parameter: string; month: number };
export type Workbench = { review: OverviewObject[]; reviewTotal: number; recent: RecentChange[] };
export type RecordCoverage = { kind: string; state: string; count: number };
export type OverviewSummary = SistuSummary & { capabilities: SistuCapabilitySummary; works: WorkSummary; coverage: RecordCoverage[]; subscopes?: SubscopeSummary };

export function recordedSistuLabCount(summary: Pick<OverviewSummary, "labs" | "subscopes">): number {
 const authorized = new Set(summary.labs.map(lab => lab.id));
 const recorded = new Set(summary.labs.filter(lab => [lab.equipment, lab.personnel, lab.documents, lab.series].some(count => count > 0)).map(lab => lab.id));
 for (const row of summary.subscopes?.rows || []) {
  if (!authorized.has(row.laboratoryId)) continue;
  const { capabilities, support } = row;
  if ([capabilities.scopes, capabilities.methods, capabilities.assurance, support.assets, support.personnel, support.documents, support.environmentSeries, support.cmc, support.quality, support.insitu].some(count => count > 0)) recorded.add(row.laboratoryId);
 }
 return recorded.size;
}

export const objectLabels: Record<string, string> = { ASSET: "Peralatan", PERSONNEL: "Personel", ENVIRONMENT: "Seri lingkungan", METHOD: "Metode", ASSURANCE: "Jaminan hasil", SCOPE: "Lingkup KAN", INSITU: "Insitu", IMPROVEMENT: "Peningkatan", CORRECTION: "Perbaikan", DOCUMENT: "Dokumen", CMC: "Pengajuan CMC" };
export const changeLabels: Record<string, string> = { ASSET_CREATED: "Alat ditambahkan", ASSET_UPDATED: "Identitas alat diperbarui", CALIBRATION_RECORDED: "Kalibrasi dicatat", DOCUMENT_CREATED: "Dokumen ditambahkan", DOCUMENT_UPDATED: "Identitas dokumen diperbarui", VERSION_ADDED: "Versi bukti ditambahkan", DOCUMENT_LINKED: "Dokumen ditautkan", PERSONNEL_CREATED: "Personel ditambahkan", PERSONNEL_UPDATED: "Profil diperbarui", COMPETENCE_ADDED: "Bukti kompetensi dicatat", ENVIRONMENT_CREATED: "Seri pengamatan ditambahkan", ENVIRONMENT_UPDATED: "Status seri diperbarui", CAPABILITY_CREATED: "Rekaman kapabilitas ditambahkan", CAPABILITY_UPDATED: "Versi kapabilitas ditambahkan", EVIDENCE_LINKED: "Bukti ditautkan", EVIDENCE_CANCELLED: "Tautan bukti dibatalkan", WORK_CREATED: "Kegiatan ditambahkan", WORK_UPDATED: "Versi kegiatan ditambahkan" };
Object.assign(changeLabels, { COMPETENCE_RECORDED: "Bukti kompetensi dicatat", ENVIRONMENT_IMPORTED: "Pengamatan diimpor", CAPABILITY_VERSIONED: "Versi kapabilitas ditambahkan", CAPABILITY_EVIDENCE_LINKED: "Bukti ditautkan", CAPABILITY_EVIDENCE_CANCELLED: "Tautan bukti dibatalkan", WORK_VERSION_RECORDED: "Versi kegiatan dicatat" });

export function recentHref(r: RecentChange): string {
 const p = new URLSearchParams({ lab: r.laboratoryId });
 let section = "";
 switch (r.objectKind) {
  case "ASSET": section = "equipment"; p.set("asset", r.objectId); break;
  case "PERSONNEL": section = "personnel"; p.set("person", r.objectId); break;
  case "DOCUMENT": section = "documents"; p.set("document", r.objectId); break;
  case "ENVIRONMENT": section = "environment"; p.set("series", r.objectId); p.set("year", String(r.year)); p.set("parameter", r.parameter); p.set("room", r.room); if (r.month) p.set("month", String(r.month)); break;
  case "INSITU": section = "equipment"; p.set("view", "insitu"); p.set("work", r.objectId); p.set("version", r.versionId); break;
  case "IMPROVEMENT": case "CORRECTION": section = "quality"; p.set("work", r.objectId); p.set("version", r.versionId); break;
  case "METHOD": case "ASSURANCE": case "SCOPE": section = "capabilities"; p.set("view", r.objectKind === "METHOD" ? "methods" : r.objectKind === "ASSURANCE" ? "assurance" : "scopes"); p.set("record", r.objectId); p.set("version", r.versionId); break;
  default: return "/sistu/overview?" + p;
 }
 return "/sistu/" + section + "?" + p;
}
// A room name is not globally unique. Never combine labs or measurement units.
export function environmentRooms(rows: EnvironmentalAggregate[], labs: { id: string; name: string }[]) {
 const result = new Map<string, string>();
 for (const r of rows) result.set(r.laboratoryId + "|" + r.room, (labs.length > 1 ? (labs.find(l => l.id === r.laboratoryId)?.name || "Laboratorium") + " · " : "") + r.room);
 return [...result].map(([key, label]) => ({ key, label }));
}
export function environmentGroups(rows: EnvironmentalAggregate[], room: string) {
 const groups = new Map<string, EnvironmentalAggregate[]>();
 for (const r of rows) if (r.laboratoryId + "|" + r.room === room) { const key = [r.laboratoryId, r.room, r.parameter, r.unit].join("|"); groups.set(key, [...groups.get(key) || [], r]); }
 const parameters = ["TEMPERATURE", "HUMIDITY", "PRESSURE", "DENSITY"];
 return [...groups].map(([key, values]) => ({ key, rows: values })).sort((a, b) => parameters.indexOf(a.rows[0].parameter) - parameters.indexOf(b.rows[0].parameter));
}
