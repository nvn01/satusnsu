import { REPORTING_YEAR } from "./reporting-defaults.ts";
export type FeedbackPerson = { id: string; name: string };
export type FeedbackEvent = {
  id: string; revision: number; status: string; response: string; action: string; evidence: string; notes: string;
  occurredOn: string; recordedAt: string; actor: FeedbackPerson; assignee: FeedbackPerson;
};
export type FeedbackItem = {
  key: string; lab: string; field: string; directorate: string; year: string; date: string;
  registration: string; order: string; comment: string; status: string; revision: number;
  sources: { sourceId: string; rowId: string }[]; latest: FeedbackEvent | null;
};
export type FeedbackData = {
  items: FeedbackItem[]; total: number; cohortTotal: number; page: number; pages: number; canEdit: boolean;
  statuses: { code: string; label: string; count: number }[];
  laboratories: { id: string; field: string; name: string; count: number; tracked: number }[];
  years: string[]; operators: FeedbackPerson[]; source: string; sourceNote: string;
};
export type FeedbackInitial = { year: string; lab: string; status?: string; q?: string; p?: string; feedback?: string; explore?: string };
export const feedbackLabels: Record<string, string> = {
  UNTRACKED: "Belum ada catatan tindak lanjut", OPEN: "Perlu ditelaah", RESPONDED: "Sudah ditanggapi",
  IN_PROGRESS: "Tindakan berjalan", DONE: "Tindakan selesai", NO_ACTION: "Tidak memerlukan tindakan",
};
export function feedbackQuery(initial: FeedbackInitial, scope: string, changes: Record<string, string> = {}) {
  const query = new URLSearchParams();
  const values = { year: initial.year || REPORTING_YEAR, lab: initial.lab, status: initial.status ?? "", q: initial.q ?? "", p: initial.p ?? "", feedback: initial.feedback ?? "", explore: initial.explore ?? "", directorate: scope, ...changes };
  for (const [key, value] of Object.entries(values)) if (value && !(key === "p" && value === "1")) query.set(key, value);
  return query;
}
export function feedbackAPIQuery(query: URLSearchParams) {
  const result = new URLSearchParams(query);
  if (result.has("lab")) { result.set("field", result.get("lab")!); result.delete("lab"); }
  if (result.has("p")) { result.set("page", result.get("p")!); result.delete("p"); }
  result.delete("feedback"); result.delete("explore");
  return result;
}
export function validateFeedbackDraft(draft: { status: string; response: string; action: string; evidence: string; notes: string; assigneeId: string }) {
  if (!draft.assigneeId) return "Pilih PIC Tim Layanan.";
  if (["OPEN", "NO_ACTION"].includes(draft.status) && !draft.notes.trim()) return "Isi alasan atau catatan telaah.";
  if (draft.status === "RESPONDED" && !draft.response.trim()) return "Isi tanggapan yang telah diberikan.";
  if (["IN_PROGRESS", "DONE"].includes(draft.status) && !draft.action.trim()) return "Isi tindakan yang dilakukan.";
  if (draft.status === "DONE" && !draft.evidence.trim()) return "Isi rujukan bukti sebelum menyatakan tindakan selesai.";
  return "";
}
