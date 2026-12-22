import { isManualUpLab } from "./manual-up.ts";
import type { PortalProfile } from "./executive-pages.ts";
import { pagesForProfile } from "./executive-pages.ts";
import { analysisRoutePage } from "./analysis-pages.ts";
import { REQUEST_OUTCOME_CHART } from "./request-outcomes.ts";
import { serviceLaboratoryField } from "./service-subscopes.ts";

export type RouteLab = { id: string; code: string; name: string };
export type RouteAccount = { profile: PortalProfile; laboratories?: readonly RouteLab[]; roles?: readonly { role: string; profile: PortalProfile; label: string }[] };
export type PortalRoute = {
  path: string; query: URLSearchParams; href: string; featurePath: string;
  section: string; slug: string; label: string; home: boolean;
  workspace: "dashboard" | "lab" | "service" | "cooperation" | "admin" | "akip" | "up";
  requiredProfile?: PortalProfile; laboratory?: RouteLab;
  error?: "profile" | "laboratory" | "not-found";
};

const executives = ["mrb", "tk", "deputy"] as const;
const upWorkspaceProfiles: readonly PortalProfile[] = ["up", "akip", "lab"];
const taskDefinitions = {
  overview: { segment: "", feature: "/sistu/overview", label: "Ruang kerja lab" },
  equipment: { segment: "equipment", feature: "/sistu/equipment", label: "Inventaris alat", record: "asset" },
  recalibration: { segment: "recalibration", feature: "/sistu/recalibration", label: "Rekalibrasi", record: "plan" },
  maintenance: { segment: "maintenance", feature: "/sistu/maintenance", label: "Pemeliharaan", record: "record" },
  movements: { segment: "movements", feature: "/sistu/insitu", label: "Alat keluar & kembali", record: "work" },
  documents: { segment: "documents", feature: "/sistu/documents", label: "Dokumen & bukti", record: "document" },
  environment: { segment: "environment", feature: "/sistu/environment", label: "Pengamatan ruangan", record: "series" },
  personnel: { segment: "personnel", feature: "/sistu/personnel", label: "Personel", record: "person" },
  capabilities: { segment: "capabilities", feature: "/sistu/capabilities", label: "Metode & kapabilitas", record: "record" },
  quality: { segment: "quality", feature: "/sistu/quality", label: "Tindakan mutu", record: "work" },
  recap: { segment: "recap", feature: "/sistu/overview", label: "Rekap lab" },
  feedback: { segment: "feedback", feature: "/services/feedback-followup", label: "Tindak lanjut masukan", record: "feedback" },
  "customer-coverage": { segment: "customer-coverage", feature: "/customers/cmc-coverage", label: "Cakupan pelanggan & CMC" },
} satisfies Record<string, { segment: string; feature: string; label: string; record?: string }>;
export const equipmentDestinations = [
  { module: "equipment", label: "Inventaris", title: "Inventaris alat" },
  { module: "recalibration", label: "Rekalibrasi", title: "Rekalibrasi" },
  { module: "insitu", label: "Keluar & kembali", title: "Alat keluar & kembali" },
  { module: "maintenance", label: "Pemeliharaan", title: "Pemeliharaan" },
] as const;
const recordPattern = /^(?:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|[0-9a-f]{64})$/i;
const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const recordSelectors = ["asset", "document", "person", "series", "plan", "record", "work", "feedback", "cmc"];
const routeSegment = /^[a-z][a-z0-9-]{0,63}$/;
const queryLimits: Record<string, number> = { q: 200, explore: 8192 };

// Only the task index and named document lists are direct workspace entries.
// Editors, individual records and non-canonical links keep their normal routing.
const labIndexes = new Set<string>(Object.values(taskDefinitions).map(task => task.segment));
export function isLabIndexPath(path: string) {
  const match = /^\/labs\/([a-z0-9-]+)(?:\/([a-z0-9-]+)(?:\/(sources|folders))?)?$/.exec(path);
  if (!match || !routeSegment.test(match[1])) return false;
  return match[3] ? match[2] === "documents" : labIndexes.has(match[2] ?? "");
}

export function labPathCode(code: string) { return code.toLowerCase(); }
export function grantedLaboratory(account: RouteAccount, value: string) {
  return account.laboratories?.find(lab => lab.id === value || lab.code === value || labPathCode(lab.code) === value);
}
function legacyFeatureLaboratory(account: RouteAccount, path: string, value: string) {
  return grantedLaboratory(account, value) || (path === "/services/feedback-followup"
    ? account.laboratories?.find(lab => serviceLaboratoryField(lab.code) === value)
    : undefined);
}
function parameters(input: URLSearchParams) {
  const result = new URLSearchParams();
  for (const [key, value] of input) {
    if (/^[a-zA-Z][a-zA-Z0-9]{0,39}$/.test(key) && value.length <= (queryLimits[key] ?? 512)) result.set(key, value);
  }
  return result;
}
function withQuery(path: string, query: URLSearchParams, hash = "") { return path + (query.size ? "?" + query : "") + hash; }
function isExecutive(profile: PortalProfile) { return executives.some(value => value === profile); }
function availableFeature(account: RouteAccount, path: string) {
  if (path === "/") return true;
  if (path === "/reports") return isExecutive(account.profile);
  if (path === "/admin-data" || /^\/admin-data\/(imports|issues|system)$/.test(path)) return account.profile === "admin";
  if (path === "/akip") return account.profile === "akip" || isExecutive(account.profile);
  const parts = path.split("/").filter(Boolean);
  return parts.length === 2 && Boolean(analysisRoutePage(pagesForProfile(account.profile), parts[0], parts[1]));
}

export function portalHome(account: RouteAccount): string {
  if (isExecutive(account.profile)) return "/dashboard/" + account.profile;
  if (account.profile === "lab") {
    const lab = account.laboratories?.[0];
    return lab ? "/labs/" + labPathCode(lab.code) : "/labs";
  }
  return ({ service: "/service-desk", cooperation: "/cooperation", admin: "/admin-data", akip: "/akip", up: "/up" } as Partial<Record<PortalProfile, string>>)[account.profile] || "/";
}

export function safeReturnPath(value: string | null | undefined): string | null {
  if (!value || value.length > 12000 || !value.startsWith("/") || value.startsWith("//") || /[\\\u0000-\u001f]/.test(value)) return null;
  try {
    const url = new URL(value, "https://portal.invalid");
    if (url.origin !== "https://portal.invalid" || url.pathname.startsWith("//") || /^\/(?:api|_next|login|healthz)(?:\/|$)/.test(url.pathname)) return null;
    return url.pathname + url.search + url.hash;
  } catch { return null; }
}
export function portalLoginHref(destination: string) {
  const next = safeReturnPath(destination);
  return "/login" + (next && next !== "/" ? "?" + new URLSearchParams({ next }) : "");
}

function taskForFeature(path: string, query: URLSearchParams): keyof typeof taskDefinitions | undefined {
  if (path === "/sistu/overview") return query.get("view") === "recap" || query.has("recap") ? "recap" : "overview";
  if (path === "/sistu/equipment" && query.get("view") === "maintenance") return query.get("kind") === "RECALIBRATION_PLAN" || query.get("kind") !== "MAINTENANCE" && query.has("plan") ? "recalibration" : "maintenance";
  if (path === "/sistu/equipment" && query.get("view") === "insitu") return "movements";
  return (Object.keys(taskDefinitions) as (keyof typeof taskDefinitions)[]).find(key => taskDefinitions[key].feature === path);
}

function publicLabHref(path: string, query: URLSearchParams, account: RouteAccount): string | null {
  const task = taskForFeature(path, query);
  if (!task) return null;
  const explicit = query.get("lab");
  const lab = explicit ? legacyFeatureLaboratory(account, path, explicit) : account.laboratories?.[0];
  if (!lab) return explicit ? path + "?" + query : "/labs";
  const definition = taskDefinitions[task];
  const next = new URLSearchParams(query);
  next.delete("lab");
  const recordKey = task === "capabilities" && next.get("view") === "cmc" ? "cmc" : "record" in definition ? definition.record : undefined;
  for (const key of recordSelectors) if (key !== recordKey) next.delete(key);
  if (task === "equipment" && ["maintenance", "insitu"].includes(next.get("view") || "")) next.delete("view");
  if (["recalibration", "maintenance", "movements", "recap"].includes(task)) { next.delete("view"); next.delete("kind"); }
  if (task !== "recap" || !["insight", "subscopes", "monitor", "capabilities", "records", "mappings"].includes(next.get("recap") || "")) next.delete("recap");
  let suffix = definition.segment;
  if (task === "documents" && ["folders", "sources"].includes(next.get("view") || "")) { suffix += "/" + next.get("view"); next.delete("view"); }
  if (task === "capabilities" && next.get("view") === "cmc") { suffix += "/cmc"; next.delete("view"); }
  const id = recordKey && next.get(recordKey);
  if (id && recordPattern.test(id)) {
    suffix += "/" + id; next.delete(recordKey);
    if (task === "equipment" && ["calibration", "documents", "label"].includes(next.get("tab") || "")) { suffix += "/" + next.get("tab"); next.delete("tab"); }
  }
  return withQuery("/labs/" + labPathCode(lab.code) + (suffix ? "/" + suffix : ""), next);
}

/** Resolve a feature destination using the current authenticated workspace. */
export function portalHref(href: string, account: RouteAccount): string {
  if (!href.startsWith("/") || href.startsWith("//") || /^\/(?:api|_next|login|healthz)(?:\/|\?|$)/.test(href)) return href;
  const url = new URL(href, "https://portal.invalid");
  let path = url.pathname.replace(/\/$/, "") || "/";
  const query = parameters(url.searchParams);
  if (path === "/services/operations" && query.get("chart") === REQUEST_OUTCOME_CHART) path = "/services/rejections";
  if (/^\/(?:dashboard|labs|service-desk|up)(?:\/|$)/.test(path)) {
    if (path === "/labs" && account.profile === "lab" && account.laboratories?.length) return withQuery(portalHome(account), query, url.hash);
    return withQuery(path, query, url.hash);
  }
  if (path === "/") return withQuery(portalHome(account), query, url.hash);
  if (account.profile === "lab") {
    if (path === "/scientific/cmc") { query.set("view", "cmc"); return (publicLabHref("/sistu/capabilities", query, account) || href) + url.hash; }
    const lab = publicLabHref(path, query, account);
    if (lab) return lab + url.hash;
  }
  if (path === "/services/manual-up" && ["up", "akip", "lab"].includes(account.profile)) {
    const id = query.get("record");
    if (id && uuidPattern.test(id)) { query.delete("record"); query.delete("view"); return withQuery("/up/records/" + id, query, url.hash); }
    if (query.get("view") === "summary") { query.delete("view"); return withQuery("/up/summary", query, url.hash); }
    query.delete("view");
    return withQuery("/up", query, url.hash);
  }
  if (account.profile === "service" && path === "/services/feedback-followup") {
    const id = query.get("feedback");
    if (id && recordPattern.test(id)) { query.delete("feedback"); return withQuery("/service-desk/" + id, query, url.hash); }
    return withQuery("/service-desk", query, url.hash);
  }
  if (account.profile === "cooperation" && (path === "/cooperation" || path === "/cooperation/manage")) {
    const id = query.get("record");
    if (id && uuidPattern.test(id)) { query.delete("record"); return withQuery("/cooperation/" + id, query, url.hash); }
    return withQuery("/cooperation", query, url.hash);
  }
  if (path === "/cooperation" || (path.startsWith("/cooperation/") && uuidPattern.test(path.slice("/cooperation/".length)))) return withQuery(path, query, url.hash);
  if (path === "/akip/overview") return withQuery(isExecutive(account.profile) ? "/dashboard/" + account.profile + "/akip" : "/akip", query, url.hash);
  if (isExecutive(account.profile) && /^\/(?:scientific|qms|services|financial|overview|customers|cooperation|sistu|akip|reports)(?:\/|$)/.test(path)) return withQuery("/dashboard/" + account.profile + path, query, url.hash);
  return withQuery(path, query, url.hash);
}

/** The route identity is explicit; query parameters may never replace its laboratory. */
export function resolvePortalRoute(pathname: string, search: URLSearchParams, account: RouteAccount): PortalRoute {
  const path = pathname.replace(/\/$/, "") || "/";
  const query = parameters(search);
  const parts = path.split("/").filter(Boolean);
  let featurePath = path, label = "", workspace: PortalRoute["workspace"] = "dashboard";
  let requiredProfile: PortalProfile | undefined, laboratory: RouteLab | undefined, error: PortalRoute["error"], home = false;
  if (parts[0] === "dashboard") {
    if (!executives.includes(parts[1] as typeof executives[number])) error = "not-found";
    else requiredProfile = parts[1] as PortalProfile;
    featurePath = parts.length <= 2 ? "/" : "/" + parts.slice(2).join("/");
    if (parts.length < 2) error = "not-found";
    home = featurePath === "/";
  } else if (parts[0] === "labs") {
    workspace = "lab"; requiredProfile = "lab";
    laboratory = parts[1] ? account.laboratories?.find(lab => labPathCode(lab.code) === parts[1]) : account.laboratories?.[0];
    if (!laboratory) error = "laboratory";
    if (laboratory) query.set("lab", laboratory.id);
    const task = parts[2] || "overview";
    const definition = taskDefinitions[task as keyof typeof taskDefinitions];
    if (!definition) error = "not-found";
    else {
      featurePath = definition.feature; label = definition.label; home = task === "overview";
      const recordKey = task === "capabilities" && (parts[3] === "cmc" || query.get("view") === "cmc") ? "cmc" : "record" in definition ? definition.record : undefined;
      const queryRecord = recordKey ? query.get(recordKey) : null;
      for (const key of recordSelectors) query.delete(key);
      if (["overview", "equipment", "recalibration", "maintenance", "movements", "recap"].includes(task)) query.delete("view");
      if (["recalibration", "maintenance", "movements", "recap"].includes(task)) query.delete("kind");
      if (task !== "recap") query.delete("recap");
      if (task !== "equipment") query.delete("tab");
      if (task === "recap") query.set("view", "recap");
      if (task === "recalibration") { query.set("kind", "RECALIBRATION_PLAN"); query.set("view", "maintenance"); }
      if (task === "maintenance") { query.set("kind", "MAINTENANCE"); query.set("view", "maintenance"); }
      if (task === "movements") query.set("view", "insitu");
      let position = 3;
      if (task === "documents" && ["folders", "sources"].includes(parts[position])) query.set("view", parts[position++]);
      if (task === "capabilities" && parts[position] === "cmc") query.set("view", parts[position++]);
      if (parts[position]) {
        if (recordKey && recordPattern.test(parts[position])) query.set(recordKey, parts[position++]);
        else error = "not-found";
      } else if (queryRecord !== null && recordKey) {
        if (recordPattern.test(queryRecord)) query.set(recordKey, queryRecord);
        else error = "not-found";
      }
      if (task === "equipment" && ["calibration", "documents", "label"].includes(parts[position])) query.set("tab", parts[position++]);
      if (parts.length > position) error = "not-found";
    }
  } else if (parts[0] === "service-desk") {
    workspace = "service"; requiredProfile = "service"; featurePath = "/services/feedback-followup"; label = "Tindak lanjut masukan"; home = parts.length === 1;
    if (parts[1] && /^[0-9a-f]{64}$/i.test(parts[1])) query.set("feedback", parts[1]); else if (parts.length > 1) error = "not-found";
    if (parts.length > 2) error = "not-found";
  } else if (parts[0] === "cooperation" && (account.profile === "cooperation" || parts.length === 1 || recordPattern.test(parts[1] || ""))) {
    workspace = "cooperation"; requiredProfile = "cooperation"; featurePath = "/cooperation/manage"; label = "Register kerja sama"; home = parts.length === 1;
    if (parts[1] && uuidPattern.test(parts[1])) query.set("record", parts[1]); else if (parts.length > 1 && parts[1] !== "manage") error = "not-found";
    if (parts.length > 2) error = "not-found";
  } else if (parts[0] === "admin-data") {
    workspace = "admin"; requiredProfile = "admin"; label = "Admin Data"; home = parts.length === 1;
  } else if (parts[0] === "akip") {
    label = "Kinerja AKIP"; home = parts.length === 1;
    // Shared legacy analysis links follow the authenticated executive audience.
    // The operational root and pages unavailable to that audience keep their boundary.
    if (isExecutive(account.profile) && parts.length === 2 && availableFeature(account, path)) workspace = "dashboard";
    else { workspace = "akip"; requiredProfile = "akip"; }
  } else if (parts[0] === "up") {
    workspace = "up"; featurePath = "/services/manual-up"; label = "Uji profisiensi"; home = parts.length === 1;
    if (parts[1] === "summary" && parts.length === 2) { query.set("view", "summary"); query.delete("record"); }
    else if (parts[1] === "records" && parts.length === 3 && uuidPattern.test(parts[2])) { query.set("record", parts[2]); query.delete("view"); }
    else if (parts.length > 1) error = "not-found";
    const eligibleProfiles = upWorkspaceProfiles.filter(profile => profile !== "lab" || account.laboratories?.some(isManualUpLab));
    if (!error && !eligibleProfiles.includes(account.profile)) {
      error = "profile";
      requiredProfile = eligibleProfiles.find(profile => account.roles?.some(role => role.profile === profile));
    }
  } else if (path === "/") home = true;
  if (requiredProfile && requiredProfile !== account.profile) error = "profile";
  if (!error && !availableFeature(account, featurePath)) error = "not-found";
  if (workspace === "lab" && laboratory && !routeSegment.test(labPathCode(laboratory.code))) error = "laboratory";
  // Explicit old lab links must not fall back to the first grant.
  if (account.profile === "lab" && (taskForFeature(path, query) || path === "/scientific/cmc") && query.get("lab") && !legacyFeatureLaboratory(account, path, query.get("lab")!)) error = "laboratory";
  const [, section = "", slug = ""] = featurePath.split("/");
  const href = error ? withQuery(path, parameters(search)) : portalHref(withQuery(featurePath, query), account);
  return { path, query, href, featurePath, section, slug, label, home, workspace, requiredProfile, laboratory, error };
}

/** Fixed feature names only: do not send lab codes, object IDs or searches to telemetry. */
export function portalObservationPage(pathname: string): string | null {
  const parts = pathname.split("/").filter(Boolean);
  if (parts[0] === "dashboard") {
    if (!executives.includes(parts[1] as typeof executives[number])) return null;
    if (parts.length === 2) return "/";
    const feature = "/" + parts.slice(2).join("/");
    if (!availableFeature({ profile: parts[1] as PortalProfile }, feature)) return null;
    if (feature === "/reports") return "/qms/reports";
    if (parts[2] === "akip") return "/qms/akip" + (parts[3] ? "-" + parts[3] : "");
    return feature;
  }
  if (parts[0] === "labs") {
    const definition = taskDefinitions[(parts[2] || "overview") as keyof typeof taskDefinitions];
    return definition ? definition.feature : null;
  }
  if (parts[0] === "service-desk") return "/services/feedback-followup";
  if (parts[0] === "up") return "/services/manual-up";
  if (parts[0] === "cooperation" && (parts.length === 1 || recordPattern.test(parts[1] || ""))) return "/cooperation/manage";
  if (parts[0] === "akip" && availableFeature({ profile: "akip" }, pathname)) return "/qms/akip" + (parts[1] ? "-" + parts[1] : "");
  const profiles: PortalProfile[] = ["mrb", "tk", "deputy", "lab", "service", "cooperation", "admin", "akip", "up"];
  return pathname === "/" || pathname === "/cooperation" || profiles.some(profile => availableFeature({ profile }, pathname)) ? pathname : null;
}
