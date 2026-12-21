import { scopeParameters } from "./sistu-subscopes.ts";

type RegisterQuery = Pick<URLSearchParams, "get">;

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

// Only the two registers support paging. Folders and editors consume
// complete catalogs. The API applies filters before selecting a page.
const registerFilters = ["q", "kind", "field", "due", "state"] as const;

export function requestedRegisterPage(query: RegisterQuery) {
  if (["view", "asset", "document"].some(key => query.get(key))) return null;
  const page = Number(query.get("p"));
  return Number.isFinite(page) ? Math.max(1, Math.min(Math.floor(page), 2_147_483_647)) : 1;
}

// Equipment tasks share one workspace. The route's view and record keys
// determine whether this needs a register page or just the access manifest.
export function workspaceSection(module: string) {
  return ["recalibration", "maintenance", "insitu"].includes(module) ? "equipment" : module;
}

export function workspaceRequest(section: string, lab: string, query: RegisterQuery) {
  const view = query.get("view");
  const sourceView = section === "documents" && view === "sources";
  const folderView = section === "documents" && view === "folders";
  const maintenanceView = section === "equipment" && view === "maintenance";
  const scopeLists = section === "documents" && !sourceView && !folderView ||
    section === "equipment" && view !== "insitu" && !maintenanceView;
  const selectedAsset = section === "equipment" ? query.get("asset") || "" : "";
  const selectedDocument = section === "documents" ? query.get("document") || "" : "";
  const showRecord = Boolean(selectedAsset || selectedDocument ||
    section === "quality" && query.get("work") ||
    section === "equipment" && (query.get("work") || query.get("plan") || query.get("record")) ||
    section === "personnel" && query.get("person") ||
    section === "capabilities" && (query.get("record") || query.get("cmc")));

  const catalog = workspaceCatalog(section, query);
  const request = new URLSearchParams({ lab, ...(scopeLists ? scopeParameters(query) : {}) });
  if (catalog) request.set("catalog", catalog);
  if (scopeLists && !showRecord) {
    request.set("includeRelatedFields", "1");
    const page = requestedRegisterPage(query);
    if (page) {
      let filtered = false;
      for (const key of registerFilters) {
        const value = query.get(key);
        if (value) {
          request.set(key, value);
          filtered = true;
        }
      }
      // Older servers ignore registerPage and return the full scoped list.
      request.set(page === 1 && !filtered ? "firstPage" : "registerPage", String(page));
    }
  }
  return { url: "/api/sistu?" + request, accessOnly: catalog === "access", sourceView, folderView, maintenanceView, scopeLists, selectedAsset, selectedDocument, showRecord };
}

export function registerRows<T>(rows: T[], page: ReturnType<typeof registerPagination>, serverTotal?: number) {
  return serverTotal === undefined ? rows.slice(page.offset, page.end) : rows;
}
