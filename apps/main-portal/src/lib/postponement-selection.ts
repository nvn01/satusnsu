export type PostponementSelection = {
  search: string; executor: string; reason: string; quality: string; timing: string;
  from: string; to: string; minDays: string; maxDays: string;
};
export const unrecordedExecutor = "__unrecorded__";
export const emptyPostponementSelection: PostponementSelection = {
  search: "", executor: "", reason: "", quality: "", timing: "", from: "", to: "", minDays: "", maxDays: "",
};

// URL state is presentation-only; the existing API still validates source facets
// and numeric bounds against the account's authorized cohort.
export function readPostponementSelection(raw = ""): PostponementSelection {
  const selection = { ...emptyPostponementSelection };
  if (!raw || raw.length > 8192) return selection;
  try {
    const value = JSON.parse(raw);
    if (!value || typeof value !== "object" || Array.isArray(value)) return selection;
    for (const key of Object.keys(selection) as (keyof PostponementSelection)[]) {
      if (typeof value[key] === "string" && value[key].length <= (key === "search" ? 200 : 1000)) selection[key] = value[key].trim();
    }
    for (const key of ["from", "to"] as const) {
      const date = new Date(selection[key] + "T00:00:00Z");
      if (!/^20\d{2}-\d{2}-\d{2}$/.test(selection[key]) || !Number.isFinite(date.getTime()) || date.toISOString().slice(0, 10) !== selection[key]) selection[key] = "";
    }
    for (const key of ["minDays", "maxDays"] as const) if (!/^\d{1,6}$/.test(selection[key])) selection[key] = "";
    if (selection.from && selection.to && selection.from > selection.to) selection.from = selection.to = "";
    if (selection.minDays && selection.maxDays && Number(selection.minDays) > Number(selection.maxDays)) selection.minDays = selection.maxDays = "";
  } catch { /* An invalid shared URL opens the unfiltered overview. */ }
  return selection;
}

export function postponementTableSelection(selection: PostponementSelection) {
  const filters: Record<string, string[]> = {};
  for (const [key, label] of [["executor", "Pelaksana tercatat pada alat"], ["reason", "Kelompok Alasan"], ["quality", "Kelengkapan Alasan"], ["timing", "Waktu Perubahan"]] as const) {
    if (selection[key]) filters[label] = [selection[key] === unrecordedExecutor ? "" : selection[key]];
  }
  const bounds: Record<string, { min: string; max: string }> = {};
  if (selection.minDays || selection.maxDays) bounds["Selisih Target (hari)"] = { min: selection.minDays, max: selection.maxDays };
  return { search: selection.search, filters, bounds, range: { from: selection.from, to: selection.to } };
}

export function postponementQuery(selection: PostponementSelection) {
  const state = postponementTableSelection(selection);
  const query = new URLSearchParams();
  if (state.search) query.set("q", state.search);
  if (state.range.from) query.set("from", state.range.from);
  if (state.range.to) query.set("to", state.range.to);
  if (Object.keys(state.filters).length) query.set("filters", JSON.stringify(state.filters));
  if (Object.keys(state.bounds).length) query.set("bounds", JSON.stringify(Object.fromEntries(Object.entries(state.bounds).map(([label, value]) => [label, { ...(value.min ? { min: Number(value.min) } : {}), ...(value.max ? { max: Number(value.max) } : {}) }]))));
  return query;
}

export const hasPostponementSelection = (selection: PostponementSelection) => Object.values(selection).some(Boolean);
