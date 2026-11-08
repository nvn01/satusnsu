import { apiFetch } from "./portal-api.ts";

export type DocumentSource = { id: string; laboratoryId: string; provider: "DRIVE" | "MANUAL"; name: string; rootId: string; active: boolean; revision: number; checkedAt: string; status: string; message: string; files: number; stored: number; autoCheckEnabled: boolean; autoCheckMinutes: number; nextCheckAt: string; checkStartedAt: string; consecutiveFailures: number };
export type SourceFile = { id: string; sourceId: string; laboratoryId: string; fileId: string; path: string; name: string; mediaType: string; sourceVersion: string; capturedVersion: string; modifiedAt: string; size: number | null; status: string; note: string; documentId: string; versionId: string; checksum: string; capturedAt: string };
export type InventoryCandidate = { row: number; cell: string; status: "NEW" | "CHANGED" | "SAME" | "CONFLICT" | "INVALID"; issue?: string; name: string; serial: string; manufacturer: string; model: string; assetCode: string; range: string; unit: string; location: string; dueAt: string; dueYear: number; dueText: string; existingId?: string; existingRevision?: number; before?: Record<string, string> };
export type IngestionPreview = { id: string; kind: string; versionId: string; laboratoryId: string; documentId: string; source: string; status: string; items: InventoryCandidate[]; environment?: { room: string; parameter: string; unit: string; year: number; month: number; points: { label: string; value: number | null; cell: string }[] }; text?: string; warnings: string[]; createdAt: string; result?: { created?: number; updated?: number; same?: number; status?: string } };
export type SourceCatalogue = { items: DocumentSource[]; laboratories: { id: string; code: string; name: string }[]; connection: { configured: boolean; mode: string; autoCheckAvailable: boolean; autoCheckMessage: string; allowedRoots: Record<string, string[]>; pdfTextAvailable: boolean }; limits: { fileBytes: number; archiveEntries: number; inventoryEntries: number } };

export const sourceStatusLabels: Record<string, string> = { NOT_CHECKED: "Belum diperiksa", READY: "Indeks tersedia", ERROR: "Perlu diperiksa", ACCESS_DENIED: "Akses sumber terputus", AVAILABLE: "Tersedia", REMOVED: "Di luar sumber terakhir", SHORTCUT: "Shortcut perlu dipetakan", DOWNLOAD_DENIED: "Unduhan tidak diizinkan", NEW: "Baru", CHANGED: "Berubah", SAME: "Sama", CONFLICT: "Konflik", INVALID: "Tidak valid", PREVIEW: "Menunggu review", APPLIED: "Diterapkan", REJECTED: "Ditolak" };
export function reviewableSourceRows(items: InventoryCandidate[]) { return items.filter(row => row.status === "NEW" || row.status === "CHANGED" || row.status === "SAME").map(row => row.row); }
export function documentSourceBody(laboratoryId: string, revision = 0) { return { laboratoryId, revision, requestId: crypto.randomUUID() }; }
export async function documentSourceMutation<T>(url: string, body: unknown, method = "POST"): Promise<T> {
  const response = await apiFetch(url, { method, credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(body) });
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || "Sumber dokumen belum dapat diproses.");
  return data as T;
}
export async function documentSourceRead<T>(url: string, signal?: AbortSignal): Promise<T> { const response = await apiFetch(url, { credentials: "same-origin", cache: "no-store", signal }); const data = await response.json(); if (!response.ok) throw new Error(data.error || "Sumber belum dapat dimuat."); return data as T; }
export function documentSourceUploadForm(body: { laboratoryId: string; revision: number; requestId: string }, file: File, archiveMode: "FILES" | "ORIGINAL" = "FILES") {
  if (file.size === 0 || file.size > 16 * 1024 * 1024) throw new Error("Pilih berkas berukuran 1–16 MB.");
  const form = new FormData();
  form.set("laboratoryId", body.laboratoryId); form.set("revision", String(body.revision)); form.set("requestId", body.requestId); form.set("archiveMode", archiveMode); form.set("file", file, file.name);
  return form;
}
export async function documentSourceUpload<T>(url: string, body: { laboratoryId: string; revision: number; requestId: string }, file: File, archiveMode: "FILES" | "ORIGINAL" = "FILES"): Promise<T> {
  const response = await apiFetch(url, { method: "POST", credentials: "same-origin", cache: "no-store", headers: { "X-SatuSNSU-Request": "sistu" }, body: documentSourceUploadForm(body, file, archiveMode) });
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || "Berkas sumber belum dapat diunggah.");
  return data as T;
}
export function sourceFileBase64(file: File): Promise<string> {
  if (file.size === 0 || file.size > 8 * 1024 * 1024) return Promise.reject(new Error("Pilih berkas berukuran 1–8 MB."));
  return new Promise((resolve, reject) => { const reader = new FileReader(); reader.onerror = () => reject(new Error("Berkas belum dapat dibaca.")); reader.onload = () => { const value = reader.result; if (typeof value !== "string" || !value.includes(",")) reject(new Error("Berkas belum dapat dibaca.")); else resolve(value.slice(value.indexOf(",") + 1)); }; reader.readAsDataURL(file); });
}
