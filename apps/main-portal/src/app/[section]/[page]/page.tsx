import { notFound } from "next/navigation";
import PortalShell from "../../PortalShell";
import AnalysisDetail from "../../AnalysisDetail";
import { findAnalysisPage, navigationGroups } from "../../../lib/analysis-pages";

export default async function Page({ params, searchParams }: { params: Promise<{ section: string; page: string }>; searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const route = await params;
  const page = findAnalysisPage(route.section, route.page);
  if (!page) notFound();
  const query = await searchParams;
  const initial = { chart: typeof query.chart === "string" ? query.chart : "", lab: typeof query.lab === "string" ? query.lab : "", year: typeof query.year === "string" ? query.year : "", snapshot: query.snapshot === "latest" ? "latest" : "july" };
  const section = navigationGroups.find(group => group.section === page.section)?.label;
  return <PortalShell title={page.label} subtitle={(section ?? "Analisis") + " · SNSU MRB"} section={page.section}><AnalysisDetail key={JSON.stringify([page.section, page.slug, initial])} page={page} initial={initial} /></PortalShell>;
}
