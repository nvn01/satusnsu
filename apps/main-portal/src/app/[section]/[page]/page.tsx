import RoleAnalysisPage from "../../RoleAnalysisPage";
import { redirect } from "next/navigation";
import { legacyRequestOutcomePath } from "../../../lib/request-outcomes";

export default async function Page({ params, searchParams }: { params: Promise<{ section: string; page: string }>; searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const route = await params;
  const query = await searchParams;
  const destination = legacyRequestOutcomePath(route.section, route.page, query);
  if (destination) redirect(destination);
  const initial = { chart: typeof query.chart === "string" ? query.chart : "", lab: typeof query.lab === "string" ? query.lab : "", year: typeof query.year === "string" ? query.year : "", snapshot: query.snapshot === "latest" ? "latest" : "july", directorate: typeof query.directorate === "string" ? query.directorate : "", form: typeof query.form === "string" ? query.form : "p19", explore: typeof query.explore === "string" && query.explore.length <= 8192 ? query.explore : "" };
  const cmcInitial = route.section === "scientific" && route.page === "cmc" ? { cmc: typeof query.cmc === "string" && query.cmc.length <= 40 ? query.cmc : "", status: typeof query.status === "string" ? query.status : "", q: typeof query.q === "string" && query.q.length <= 200 ? query.q : "", p: typeof query.p === "string" ? query.p : "" } : {};
  const feedbackInitial = route.section === "services" && route.page === "feedback-followup" ? { feedback: typeof query.feedback === "string" && /^[0-9a-f]{64}$/.test(query.feedback) ? query.feedback : "", status: typeof query.status === "string" ? query.status : "", q: typeof query.q === "string" && query.q.length <= 200 ? query.q : "", p: typeof query.p === "string" ? query.p : "" } : {};
  return <RoleAnalysisPage section={route.section} slug={route.page} initial={{ ...initial, ...cmcInitial, ...feedbackInitial }} />;
}
