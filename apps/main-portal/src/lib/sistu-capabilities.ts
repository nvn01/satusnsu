import type { RecordState, SistuEvent } from "./sistu";
import type { CmcInitial } from "./cmc-tracking";
export type CapabilityKind = "METHOD" | "ASSURANCE" | "SCOPE";
export type CapabilityVersion = {
 id: string; sequence: number; title: string; fields: string[]; label: string; state: RecordState; date: string; year: number; period: string; object: string; resultKind: string; outcome: string; result: string; criteria: string; evaluator: string; stage: string; range: string; unit: string; uncertainty: string; referenceMethod: string; methodSource: string; source: string; notes: string; recordedAt: string;
};
export type Capability = { id: string; laboratoryId: string; kind: CapabilityKind | "CMC"; code: string; scopeId: string; cmcId: string; revision: number; versionCount: number; evidenceCount: number; latest: CapabilityVersion | null };
export type EvidenceOption = { id: string; kind: string; title: string; label: string; parentId: string; source: string; state: string; revision: number; checksum: string; sourceUrl: string; hasFile: boolean; year?: number; month?: number; parameter?: string; room?: string };
export type CapabilityEvidence = { id: string; ownerVersionId: string; purpose: string; section: string; target: EvidenceOption; recordedAt: string; cancelledAt: string; reason: string };
export type CapabilityDetail = { item: Capability; versions: CapabilityVersion[]; evidence: CapabilityEvidence[]; history: SistuEvent[] };
export type CmcEvidenceDetail = Pick<CapabilityDetail, "item" | "evidence" | "history">;
export const capabilityViews: { key: string; kind: CapabilityKind | "CMC"; label: string }[] = [{ key: "methods", kind: "METHOD", label: "Metode" }, { key: "assurance", kind: "ASSURANCE", label: "Jaminan hasil" }, { key: "cmc", kind: "CMC", label: "Pengajuan CMC" }, { key: "scopes", kind: "SCOPE", label: "Lingkup KAN" }];
export const assuranceLabels: Record<string, string> = { INTERMEDIATE: "Cek antara", INTERMEDIATE_SUMMARY: "Ringkasan cek antara", COMPARISON: "Uji banding / perbandingan", VALIDATION: "Validasi", VERIFICATION: "Verifikasi", REPEATABILITY: "Repeatabilitas", OTHER: "Hasil lainnya" };
export const outcomeLabels: Record<string, string> = { NOT_EVALUATED: "Penilaian belum tercantum", REPORTED_PASS: "Lulus dilaporkan", REPORTED_FAIL: "Tidak lulus dilaporkan", OTHER: "Hasil lain dilaporkan" };
export const stageLabels: Record<string, string> = { PROPOSAL: "Usulan", ASSESSOR: "Rekomendasi asesor", PANEL: "Rekomendasi pantek", DECISION: "Keputusan pada bukti" };
export const methodSourceLabels: Record<string, string> = { PRIMARY: "Dokumen instruksi tersedia", REFERENCE: "Baru berupa rujukan" };
export const evidenceLabels: Record<string, string> = { DOCUMENT: "Versi dokumen", METHOD: "Versi metode", ASSURANCE: "Hasil jaminan mutu", SCOPE: "Versi lingkup KAN", ASSET: "Identitas alat", CALIBRATION: "Rekaman kalibrasi", COMPETENCE: "Rekaman kompetensi", ENVIRONMENT: "Seri lingkungan" };
export function cmcWorkspaceHref(initial: CmcInitial, laboratories: { id: string; code: string }[]) {
 const requested = initial.lab.toLowerCase();
 const lab = laboratories.find(l => l.id.toLowerCase() === requested || l.code.toLowerCase() === requested || l.code.replace(/^SNSU-/, "").toLowerCase() === requested)?.id || laboratories[0]?.id || "";
 const params = new URLSearchParams({ lab, view: "cmc" });
 for (const [key, value] of Object.entries({ year: initial.year, cmc: initial.cmc, status: initial.status, q: initial.q, p: initial.p })) if (value) params.set(key, value);
 return "/sistu/capabilities?" + params;
}
export function evidenceDestination(target: EvidenceOption, lab: string): string {
 const q = new URLSearchParams({ lab });
 if (target.kind === "DOCUMENT") { q.set("document", target.parentId); q.set("version", target.id); return "/sistu/documents?" + q; }
 if (target.kind === "ASSET" || target.kind === "CALIBRATION") { q.set("asset", target.parentId); if (target.kind === "CALIBRATION") q.set("tab", "calibration"); return "/sistu/equipment?" + q; }
 if (target.kind === "COMPETENCE") { q.set("person", target.parentId); return "/sistu/personnel?" + q; }
 if (target.kind === "ENVIRONMENT") { q.set("series", target.parentId); if (target.year) q.set("year", String(target.year)); if (target.month) q.set("month", String(target.month)); if (target.parameter) q.set("parameter", target.parameter); if (target.room) q.set("room", target.room); if (target.state === "ARCHIVED") q.set("state", "ARCHIVED"); return "/sistu/environment?" + q; }
 q.set("view", target.kind === "ASSURANCE" ? "assurance" : target.kind === "SCOPE" ? "scopes" : "methods"); q.set("record", target.parentId); q.set("version", target.id); return "/sistu/capabilities?" + q;
}
