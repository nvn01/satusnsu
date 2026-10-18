export const postponementSorts = [
  { value: "newest", label: "Tanggal terbaru" },
  { value: "oldest", label: "Tanggal terlama" },
  { value: "days-desc", label: "Mundur paling lama" },
  { value: "days-asc", label: "Mundur paling singkat" },
  { value: "name-asc", label: "Nama A–Z" },
  { value: "name-desc", label: "Nama Z–A" },
] as const;
export const postponementOrderKinds = ["Internal (I)", "Eksternal (E)", "Belum terklasifikasi"] as const;
export type PostponementSelection = { name: string; orderKind: string; sort: string; executor: string; reason: string; person: string; stage: string; query: string };
export const unrecordedExecutor = "__unrecorded__";
export const emptyPostponementSelection: PostponementSelection = {
  name: "", orderKind: "", sort: "newest", executor: "", reason: "", person: "", stage: "", query: "",
};

// Ignore removed advanced controls in older links so they cannot leave hidden
// date/day/completeness filters active in the simplified overview.
export function readPostponementSelection(raw = ""): PostponementSelection {
  const selection = { ...emptyPostponementSelection };
  if (!raw || raw.length > 8192) return selection;
  try {
    const value = JSON.parse(raw);
    if (!value || typeof value !== "object" || Array.isArray(value)) return selection;
    for (const key of Object.keys(selection) as (keyof PostponementSelection)[]) {
      if (typeof value[key] === "string" && value[key].length <= (["name", "query"].includes(key) ? 120 : 1000)) selection[key] = value[key].trim();
    }
    if (!postponementSorts.some(item => item.value === selection.sort)) selection.sort = "newest";
    if (!postponementOrderKinds.some(item => item === selection.orderKind)) selection.orderKind = "";
    if (selection.person !== unrecordedExecutor && !/^\d{1,40}$/.test(selection.person)) selection.person = "";
    if (!["waiting-measurement", "measurement", "report", "verification", "approval", "authorization", "same-day", "insufficient", "before-lab", "date-order", "after-authorization"].includes(selection.stage)) selection.stage = "";
  } catch { /* An invalid shared URL opens the unfiltered overview. */ }
  return selection;
}

export function postponementTableSelection(selection: PostponementSelection) {
  const filters: Record<string, string[]> = {};
  if (selection.orderKind) filters["Jenis Order"] = [selection.orderKind];
  if (selection.executor) filters["Pelaksana tercatat pada alat"] = [selection.executor === unrecordedExecutor ? "" : selection.executor];
  if (selection.reason) filters["Kelompok Alasan"] = [selection.reason];
  return { search: selection.query, executorName: selection.name, executorId: selection.person, stage: selection.stage, eventSort: selection.sort, filters, bounds: {}, range: { from: "", to: "" } };
}

export function postponementQuery(selection: PostponementSelection) {
  const state = postponementTableSelection(selection);
  const query = new URLSearchParams({ eventSort: state.eventSort });
  if (state.executorName) query.set("executorName", state.executorName);
  if (state.executorId) query.set("executorId", state.executorId);
  if (state.stage) query.set("stage", state.stage);
  if (state.search) query.set("q", state.search);
  if (Object.keys(state.filters).length) query.set("filters", JSON.stringify(state.filters));
  return query;
}

export const hasPostponementFilters = (selection: PostponementSelection) => !!(selection.name || selection.orderKind || selection.executor || selection.reason || selection.person || selection.stage || selection.query);
export const hasPostponementSelection = (selection: PostponementSelection) => hasPostponementFilters(selection) || selection.sort !== "newest";
