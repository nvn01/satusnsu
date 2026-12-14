/** Page bounds for a register; an empty result has no fictitious first row. */
export function registerPagination(requestedPage: number | string, total: number, pageSize = 20) {
  const count = Number.isFinite(total) ? Math.max(0, Math.floor(total)) : 0;
  const size = Number.isFinite(pageSize) ? Math.max(1, Math.floor(pageSize)) : 20;
  const pages = Math.max(1, Math.ceil(count / size));
  const requested = Number(requestedPage);
  const page = Math.min(pages, Math.max(1, Number.isFinite(requested) ? Math.floor(requested) : 1));
  const offset = (page - 1) * size;
  return { page, pages, offset, start: count ? offset + 1 : 0, end: Math.min(offset + size, count), total: count, pageSize: size };
}

// Register filters need the union of asset and document fields. Detail pages
// receive linked records directly. Document choices load separately on demand.
export function workspaceCatalog(section: string, query: Pick<URLSearchParams, "get">) {
  const view = query.get("view");
  switch (section) {
    case "personnel": return "documents";
    case "quality":
    case "capabilities": return "access";
    case "documents":
      if (query.get("document") || view === "sources") return "access";
      return "documents";
    case "equipment":
      if (view === "insitu") return "access";
      if (view === "maintenance") return query.get("record") || query.get("plan") ? "assets" : "access";
      if (query.get("asset")) return "access";
      return "assets";
    default: return "";
  }
}

// The compact projection is valid only for the first unfiltered register.
// Full catalogs remain available to local search, folders and record editors.
export function isFirstRegisterPage(query: Pick<URLSearchParams, "get">) {
  return (!query.get("p") || query.get("p") === "1") &&
    !["q", "kind", "field", "due", "state", "view", "asset", "document"].some(key => query.get(key));
}
