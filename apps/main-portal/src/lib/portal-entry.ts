import { inventoryReviewQuery } from "./sistu-works.ts";
import type { PortalProfile } from "./executive-pages.ts";
import { portalHome, resolvePortalRoute, type RouteLab } from "./portal-routes.ts";

export type Account = {
  username: string; displayName: string; jobTitle: string; role: string;
  roles?: { role: string; profile: PortalProfile; label: string }[];
  profile: PortalProfile; sessionExpiresAt: string; laboratories?: RouteLab[];
};
export type PortalSession = { user: Account; serverTime: number };
export type EntryData = { values: Record<string, unknown>; publication?: string; receivedAt: string };

export const entryHeader = "x-snsu-entry-path";
export const supportedProfile = (value: string) =>
  ["mrb", "tk", "deputy", "lab", "service", "cooperation", "admin", "akip", "up"].includes(value);

// A full document can authenticate in the server layout. Keep aliases, filters,
// prefetches and soft navigations on the proxy path for canonical redirects.
export function isEntryPath(path: string) {
  return /^\/(?:dashboard\/(?:mrb|tk|deputy)|labs\/[a-z0-9-]+(?:\/(?:equipment|documents))?|service-desk|cooperation|admin-data|akip|up)$/.test(path);
}

export const mrbPerformance = "/api/analytics/mrb-performance?directorate=mrb";
export const certificateHistory = "/api/certificates/history?directorate=mrb";
export const spartaInsights = "/api/sparta/insights?directorate=mrb";

export function entryReads(path: string, account: Account): string[] {
  if (!isEntryPath(path)) return [];
  const route = resolvePortalRoute(path, new URLSearchParams(), account);
  if (route.error || route.href !== path) return [];
  if (account.profile === "lab" && route.laboratory) {
    const lab = route.laboratory.id;
    const catalog = route.featurePath === "/sistu/equipment" ? "assets" : route.featurePath === "/sistu/documents" ? "documents" : null;
    if (catalog) return [
      "/api/sistu?" + new URLSearchParams({ lab, catalog, includeRelatedFields: "1", firstPage: "1" }),
      "/api/sistu/summary?" + new URLSearchParams({ lab, directorate: "", projection: "options" }),
    ];
    return [
      "/api/sistu/workspaces",
      ...(route.laboratory.code === "SNSU-MASSA" ? ["/api/sistu/recalibration/overview?" + new URLSearchParams({ lab, projection: "preview" })] : []),
      "/api/sistu/workbench?" + new URLSearchParams({ lab }),
      "/api/sistu/works?" + new URLSearchParams({ lab, kind: "QUALITY", q: inventoryReviewQuery }),
    ];
  }
  if (path !== portalHome(account)) return [];
  switch (account.profile) {
    case "mrb": return [mrbPerformance, certificateHistory, spartaInsights];
    case "tk": return ["/api/analytics/executive?directorate=tk&year=2026"];
    case "deputy": return ["/api/analytics/executive?directorate=&year=2026"];
    case "service": return ["/api/feedback-followup?year=2026&directorate=mrb"];
    case "cooperation": return ["/api/cooperation/records?state=ALL"];
    case "admin": return ["/api/admin-data/overview?range=24h"];
    case "akip": return ["/api/akip/access"];
    case "up": return ["/api/manual-up/access", "/api/manual-up/records?page=1&year=2026"];
    default: return [];
  }
}
