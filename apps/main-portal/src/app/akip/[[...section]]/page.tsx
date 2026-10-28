import { notFound } from "next/navigation";
import AkipWorkspace from "../../AkipWorkspace";
import { akipSections, type AkipSection } from "../../../lib/akip";

export default async function AkipPage({ params, searchParams }: { params: Promise<{ section?: string[] }>; searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const { section = [] } = await params, query = await searchParams;
  if (section.length > 1 || section.length === 1 && !akipSections.some(item => item.code === section[0])) notFound();
  const requestedYear = typeof query.year === "string" && /^\d{4}$/.test(query.year) ? Number(query.year) : undefined;
  const period = typeof query.period === "string" && /^\d{4}-(0[1-9]|1[0-2])$/.test(query.period) ? query.period : "";
  const year = requestedYear && requestedYear >= 2000 && requestedYear <= 2100 ? requestedYear : period ? Number(period.slice(0, 4)) : undefined;
  const scope = typeof query.scope === "string" && ["MRB", "TK", "SNSU"].includes(query.scope) ? query.scope : "";
  const matchingPeriod = period && period.startsWith(String(year) + "-") ? period : "";
  return <AkipWorkspace key={(section[0] || "overview") + ":" + [year, matchingPeriod, scope].join(":")} section={(section[0] || "overview") as AkipSection} initialYear={year} initialPeriod={matchingPeriod} initialScope={scope} />;
}
