type FeedbackRow = { cells: (string | number | null)[] };

// The overview is a compact sample, not a customer ranking. Keep one recent
// example of general feedback and make room for comments on specific topics.
// The detail table and its totals retain all source rows, including repeats.
export function surveyFeedbackPreview<T extends FeedbackRow>(rows: T[]): T[] {
  const seen = new Set<string>();
  const distinct = rows.filter(row => {
    const text = String(row.cells[3] ?? "").trim().toLocaleLowerCase("id-ID").replace(/\s+/g, " ");
    if (!text || seen.has(text)) return false;
    seen.add(text);
    return true;
  });
  const specific = distinct.filter(row => row.cells[4] !== "Pelayanan umum");
  const general = distinct.filter(row => row.cells[4] === "Pelayanan umum");
  const selected = [...specific.slice(0, general.length ? 4 : 5), ...general.slice(0, Math.max(1, 5 - specific.length))].slice(0, 5);
  return selected.sort((a, b) => String(b.cells[0] ?? "").localeCompare(String(a.cells[0] ?? "")));
}
