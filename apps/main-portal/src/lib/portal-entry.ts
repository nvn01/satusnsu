import { sistuLabFeatures } from "./sistu-lab.ts";
import { workspaceRequest, workspaceSection } from "./sistu-register.ts";
import { mrbHome, tkHome, usesPerformance, visibleGroups, type DashboardLayout } from "./dashboard-layout.ts";
import { subscopeChoicesUrl } from "./sistu-subscopes.ts";
import { executiveQuery, REPORTING_YEAR } from "./reporting-defaults.ts";
import { feedbackAPIQuery, feedbackQuery } from "./feedback-followup.ts";
import { cooperationSummaryUrl } from "./cooperation.ts";
import { serviceLaboratoryField, serviceSubscopePage } from "./service-subscopes.ts";
import { manualUpQuery } from "./manual-up.ts";
import { inventoryReviewQuery } from "./sistu-works.ts";
import type { PortalProfile } from "./executive-pages.ts";
import { isLabIndexPath, portalHome, resolvePortalRoute, type RouteLab } from "./portal-routes.ts";

export type Account = {
  dashboard?: DashboardLayout;
  username: string; displayName: string; jobTitle?: string; role: string;
  roles?: { role: string; profile: PortalProfile; label: string }[];
  profile: PortalProfile; sessionExpiresAt: string; laboratories?: RouteLab[];
};
// A successful recheck may belong to another account or role in this browser.
// Never resume an earlier workspace with a different authorization scope.
export function samePortalAccess(before: Account, after: Account) {
  const labs = (account: Account) => (account.laboratories ?? []).map(lab => lab.id).sort();
  return before.username === after.username && before.profile === after.profile && before.role === after.role &&
    JSON.stringify(labs(before)) === JSON.stringify(labs(after));
}

export type PortalSession = { user: Account; serverTime: number };
export type EntryData = { values: Record<string, unknown>; publication?: string; receivedAt: string };

export const sessionUnavailable = "Sesi belum dapat diperiksa. Periksa koneksi Anda dan coba lagi.";
export const entryHeader = "x-snsu-entry-path";
const supportedProfile = (value: unknown): value is PortalProfile =>
  typeof value === "string" && ["mrb", "tk", "deputy", "lab", "service", "cooperation", "admin", "akip", "up"].includes(value);

const nonempty = (value: unknown) => typeof value === "string" && value.trim().length > 0;

// Server entry and browser rechecks must accept the same complete session.
export function isPortalAccount(value: unknown): value is Account {
  if (!value || typeof value !== "object") return false;
  const account = value as Partial<Account>;
  const { profile, role, roles, laboratories, sessionExpiresAt } = account;
  if (!supportedProfile(profile) || !nonempty(role) || !nonempty(account.username) ||
      typeof account.displayName !== "string" || (account.jobTitle !== undefined && typeof account.jobTitle !== "string") ||
      typeof sessionExpiresAt !== "string" || !Number.isFinite(Date.parse(sessionExpiresAt))) return false;
  if (roles !== undefined && (!Array.isArray(roles) ||
      !roles.every(item => item && nonempty(item.role) && supportedProfile(item.profile) && typeof item.label === "string") ||
      !roles.some(item => item.role === role && item.profile === profile))) return false;
  if (laboratories !== undefined && (!Array.isArray(laboratories) ||
      !laboratories.every(lab => lab && nonempty(lab.id) && nonempty(lab.code) && nonempty(lab.name)))) return false;
  return (profile !== "lab" && profile !== "up") || Boolean(laboratories?.length);
}

// A direct document can render its authorized navigation with the first HTML.
// Queries, aliases and soft navigations still go through the routing proxy.
export function isEntryPath(path: string) {
  return /^\/dashboard\/(?:mrb|tk|deputy)(?:\/[a-z0-9-]+){0,2}$/.test(path)
    || isLabIndexPath(path)
    || ["/service-desk", "/cooperation", "/admin-data", "/akip", "/up"].includes(path);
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
    if (!route.home && route.section === "sistu") {
      const request = workspaceRequest(workspaceSection(route.slug), lab, route.query);
      if (request.scopeLists) return [request.url, subscopeChoicesUrl(lab)];
      // The personnel and folder screens use the complete document catalogue.
      // They can render navigation now without duplicating large downloads.
      return request.accessOnly ? [request.url] : [];
    }
    if (route.featurePath === "/services/feedback-followup") {
      const field = serviceLaboratoryField(route.laboratory.code);
      return field ? ["/api/feedback-followup?" + feedbackAPIQuery(feedbackQuery({ year: REPORTING_YEAR, lab: field }, ""))] : [];
    }
    if (!route.home) return [];
    return [
      "/api/sistu/workspaces",
      ...(sistuLabFeatures(route.laboratory).externalRecalibration ? ["/api/sistu/recalibration/overview?" + new URLSearchParams({ lab, projection: "preview" })] : []),
      "/api/sistu/workbench?" + new URLSearchParams({ lab }),
      "/api/sistu/works?" + new URLSearchParams({ lab, kind: "QUALITY", q: inventoryReviewQuery }),
    ];
  }
  if (path !== portalHome(account)) {
    if (route.section === "akip") return ["/api/akip/access"];
    if (route.section === "cooperation" && (account.profile === "mrb" || account.profile === "deputy")) {
      return [cooperationSummaryUrl(route.slug, account.profile === "mrb" ? "mrb" : "", REPORTING_YEAR)];
    }
    if (serviceSubscopePage(route.section, route.slug)) return [subscopeChoicesUrl("")];
    return [];
  }
  switch (account.profile) {
    case "mrb": {
      const groups = visibleGroups(mrbHome, account.dashboard?.panels ?? {});
      return [
        ...(groups.some(usesPerformance) ? [mrbPerformance] : []),
        ...(groups.some(g => g.id === "history") ? [certificateHistory] : []),
        ...(groups.some(g => g.id === "volume") ? [spartaInsights] : []),
      ];
    }
    case "tk": return visibleGroups(tkHome, account.dashboard?.panels ?? {}).some(group => group.id !== "people") ? ["/api/analytics/executive?" + executiveQuery("tk")] : [];
    case "deputy": return ["/api/analytics/executive?" + executiveQuery("")];
    case "service": return ["/api/feedback-followup?" + feedbackAPIQuery(feedbackQuery({ year: REPORTING_YEAR, lab: "" }, "mrb"))];
    case "cooperation": return ["/api/cooperation/records?state=ALL"];
    case "admin": return ["/api/admin-data/overview?range=24h"];
    case "akip": return ["/api/akip/access"];
    case "up": return ["/api/manual-up/access", "/api/manual-up/records?" + manualUpQuery("", REPORTING_YEAR)];
    default: return [];
  }
}
