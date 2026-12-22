"use client";
import { Fragment, useEffect, useState, useTransition, type ReactNode } from "react";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import Link from "./PortalRouting";
import { ArrowLeft } from "lucide-react";
import { type AnalysisPage } from "../lib/analysis-pages";
import { analysisArea, recalibrationWidgets, directorPeriodQuery, directorResponseYears, directorYearOptions, directorYearRequests, directorYearResults } from "../lib/director-period";
import { visibleGroups } from "../lib/dashboard-layout";
import { usePortalAccount } from "./PortalAccount";
import DashboardSettings from "./DashboardSettings";
import { apiFetch } from "../lib/portal-api";
import styles from "./director-period.module.css";
import YearFilter from "./YearFilter";
import { scopeLabel, type Directorate } from "../lib/executive-pages";
import { serviceStandardOverviewHref } from "../lib/service-standards";

type YearCache = Map<string, Promise<(number | string)[]>>;
async function sourceYears(url: string, cache: YearCache) {
  let request = cache.get(url);
  if (!request) {
    request = apiFetch(url, { cache: "no-store" }).then(async response => {
      if (!response.ok) throw Error("Tahun sumber belum dapat dimuat.");
      return directorResponseYears(await response.json());
    }).catch(error => { cache.delete(url); throw error; });
    cache.set(url, request);
  }
  return request;
}

export default function DirectorAnalysisFrame({ page, year, children, deputy = false, scope = "mrb", renderCalendar }: { page: AnalysisPage; year: string; children: ReactNode; deputy?: boolean; scope?: Directorate; renderCalendar?: (widgets: string[]) => ReactNode }) {
  const router = useRouter(), params = useSearchParams(), pathname = usePathname(), [pending, transition] = useTransition();
  const { user } = usePortalAccount();
  const panels = user?.dashboard?.panels ?? {};
  const area = analysisArea(page);
  const calendarGroups = renderCalendar ? recalibrationWidgets(page) : [];
  // A direct link to a chart must retain its periods even when its overview is hidden.
  const detail = params.has("chart") || params.has("cmc");
  const requests = JSON.stringify(directorYearRequests(page, scope, params.get("lab") || "", detail ? {} : panels));
  // Keep completed/in-flight reads within this mounted workspace only.
  const [cache] = useState<YearCache>(() => new Map());
  const [state, setState] = useState<{ key: string; years: (number | string)[]; incomplete: boolean }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    let active = true;
    const urls = JSON.parse(requests) as string[];
    const loading = directorYearResults(urls, url => sourceYears(url, cache), () => active, page.slug === "turnaround-time" ? 1 : 2);
    void loading.then(results => {
      if (active) setState({ key: requests, years: results.flatMap(result => result.status === "fulfilled" ? result.value : []), incomplete: results.some(result => result.status === "rejected") });
    });
    return () => { active = false; };
  }, [cache, requests, revision, page.slug]);
  const current = state?.key === requests ? state : undefined;
  const years = directorYearOptions([year, ...(current?.years ?? [])]);
  const stageDetail = page.slug === "turnaround-time" && params.get("chart") === "standards-delays";
  const heading = <div className={styles.title}><h1>{stageDetail ? "Tahap yang melewati target" : page.label}</h1><span>{page.section === "financial" && page.slug === "pnbp" ? "Sumber pelaporan · " + scopeLabel(scope) : scopeLabel(scope)}</span></div>;
  const controls = <div className={styles.period} aria-busy={pending}>
    {deputy && <label className={styles.scope}>Direktorat<select aria-label="Cakupan direktorat" value={scope} disabled={pending} onChange={event => { const next = new URLSearchParams(params); next.set("directorate", event.target.value); for (const key of ["lab", "subscope", "measurement", "p", "explore"]) next.delete(key); transition(() => router.replace(pathname + "?" + next, { scroll: false })); }}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}
    <YearFilter value={year} years={years} multiple={deputy} disabled={pending} label={renderCalendar ? "Tahun riwayat" : undefined} onChange={value => { const next = directorPeriodQuery(new URLSearchParams(params), value); transition(() => router.replace(pathname + "?" + next, { scroll: false })); }} />
    {current?.incomplete && <button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang tahun</button>}
  </div>;
  const content = <div inert={pending} aria-busy={pending}>{children}</div>;
  return <div data-director-analysis={page.slug === "turnaround-time" ? "tat" : ""}>
    <header className={`${styles.header} ${stageDetail ? styles.stageHeader : ""}`} data-director-period-header={renderCalendar ? undefined : ""}>
      {stageDetail ? <div className={styles.headingGroup}><Link className={styles.stageBack} href={serviceStandardOverviewHref(params, year)}><ArrowLeft size={14} aria-hidden="true" />Ringkasan Turnaround Time</Link>{heading}</div> : heading}
      {!renderCalendar && controls}
    </header>
    {renderCalendar ? <DashboardSettings area={area} groups={calendarGroups}>
      {visibleGroups(calendarGroups, panels, area).map(group => <Fragment key={group.id}>
        {group.id === "calendar" ? renderCalendar(group.items.map(item => item.id)) : <div className={styles.history}>
          <header className={styles.historyHeader} data-director-period-header><h2>{group.label}</h2>{controls}</header>
          {content}
        </div>}
      </Fragment>)}
    </DashboardSettings> : content}
  </div>;
}
