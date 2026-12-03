"use client";
import { usePortalRoute, useSearchParams } from "./PortalRouting";
import RoleAnalysisPage from "./RoleAnalysisPage";
import PortalHome from "./PortalHome";
import AkipWorkspace from "./AkipWorkspace";
import ReportLibrary from "./ReportLibrary";
import { akipSections, type AkipSection } from "../lib/akip";

export default function PortalDestination() {
  const route = usePortalRoute(), query = useSearchParams();
  if (!route || route.error) return null;
  if (route.featurePath === "/") return <PortalHome />;
  if (route.featurePath === "/reports") return <ReportLibrary />;
  if (route.section === "akip") {
    const section = (route.slug || "overview") as AkipSection;
    if (!akipSections.some(item => item.code === section)) return <section><h1>Halaman tidak ditemukan</h1></section>;
    const candidate = Number(query.get("year"));
    const requestedYear = Number.isInteger(candidate) && candidate >= 2000 && candidate <= 2100 ? candidate : undefined;
    const period = /^\d{4}-(0[1-9]|1[0-2])$/.test(query.get("period") || "") ? query.get("period")! : "";
    const year = requestedYear ?? (period ? Number(period.slice(0, 4)) : undefined);
    const scope = ["MRB", "TK", "SNSU"].includes(query.get("scope") || "") ? query.get("scope")! : "";
    const matchingPeriod = period && period.startsWith(String(year) + "-") ? period : "";
    return <AkipWorkspace key={[section, year, matchingPeriod, scope].join(":")} section={section} initialYear={year} initialPeriod={matchingPeriod} initialScope={scope} />;
  }
  const initial = { chart: query.get("chart") || "", lab: query.get("lab") || "", year: query.get("year") || "", snapshot: query.get("snapshot") === "latest" ? "latest" : "july", directorate: query.get("directorate") || "", form: query.get("form") || "p19", explore: query.get("explore") || "", cmc: query.get("cmc") || "", feedback: query.get("feedback") || "", status: query.get("status") || "", q: query.get("q") || "", p: query.get("p") || "" };
  return <RoleAnalysisPage section={route.section} slug={route.slug} initial={initial} />;
}
