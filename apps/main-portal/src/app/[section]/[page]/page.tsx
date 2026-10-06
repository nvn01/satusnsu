import { notFound } from "next/navigation";
import AnalysisDetail from "../../AnalysisDetail";
import AnalysisOverview from "../../AnalysisOverview";
import { findAnalysisPage } from "../../../lib/analysis-pages";

export default async function Page({ params, searchParams }: { params: Promise<{ section: string; page: string }>; searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const route = await params;
  const page = findAnalysisPage(route.section, route.page);
  if (!page) notFound();
  const query = await searchParams;
  const initial = { chart: typeof query.chart === "string" ? query.chart : "", lab: typeof query.lab === "string" ? query.lab : "", year: typeof query.year === "string" ? query.year : "", snapshot: query.snapshot === "latest" ? "latest" : "july" };
  const key = JSON.stringify([page.section, page.slug, initial]);
  return page.charts.some(chart => chart.id === initial.chart)
    ? <AnalysisDetail key={key} page={page} initial={initial} />
    : <AnalysisOverview key={key} page={page} initialLab={initial.lab} />;
}
