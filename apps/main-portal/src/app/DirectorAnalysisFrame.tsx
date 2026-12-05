"use client";
import { useEffect, useState, useTransition, type ReactNode } from "react";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import Link from "./PortalRouting";
import { ArrowLeft } from "lucide-react";
import { type AnalysisPage } from "../lib/analysis-pages";
import { directorPeriodQuery, directorResponseYears, directorYearOptions, directorYearRequests, directorTimingYearResults } from "../lib/director-period";
import { apiFetch } from "../lib/portal-api";
import styles from "./director-period.module.css";
import YearFilter from "./YearFilter";
import { scopeLabel, type Directorate } from "../lib/executive-pages";
import { serviceStandardOverviewHref } from "../lib/service-standards";

const cache = new Map<string, Promise<(number | string)[]>>();
async function sourceYears(url: string) {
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

export default function DirectorAnalysisFrame({ page, year, children, deputy = false, scope = "mrb", beforeHistory }: { page: AnalysisPage; year: string; children: ReactNode; deputy?: boolean; scope?: Directorate; beforeHistory?: ReactNode }) {
  const router = useRouter(), params = useSearchParams(), pathname = usePathname(), [pending, transition] = useTransition();
  const requests = JSON.stringify(directorYearRequests(page, scope, params.get("lab") || ""));
  const [state, setState] = useState<{ key: string; years: (number | string)[]; incomplete: boolean }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    let active = true;
    const urls = JSON.parse(requests) as string[];
    const loading = page.slug === "turnaround-time" ? directorTimingYearResults(urls, sourceYears, () => active) : Promise.allSettled(urls.map(sourceYears));
    void loading.then(results => {
      if (active) setState({ key: requests, years: results.flatMap(result => result.status === "fulfilled" ? result.value : []), incomplete: results.some(result => result.status === "rejected") });
    });
    return () => { active = false; };
  }, [requests, revision, page.slug]);
  const current = state?.key === requests ? state : undefined;
  const years = directorYearOptions([year, ...(current?.years ?? [])]);
  const stageDetail = page.slug === "turnaround-time" && params.get("chart") === "standards-delays";
  const heading = <div className={styles.title}><h1>{stageDetail ? "Tahap yang melewati target" : page.label}</h1><span>{page.section === "financial" && page.slug === "pnbp" ? "Sumber pelaporan · " + scopeLabel(scope) : scopeLabel(scope)}</span></div>;
  const controls = <div className={styles.period} aria-busy={pending}>
    {deputy && <label className={styles.scope}>Direktorat<select aria-label="Cakupan direktorat" value={scope} disabled={pending} onChange={event => { const next = new URLSearchParams(params); next.set("directorate", event.target.value); for (const key of ["lab", "subscope", "measurement", "p", "explore"]) next.delete(key); transition(() => router.replace(pathname + "?" + next, { scroll: false })); }}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}
    <YearFilter value={year} years={years} multiple={deputy} disabled={pending} label={beforeHistory ? "Tahun riwayat" : undefined} onChange={value => { const next = directorPeriodQuery(new URLSearchParams(params), value); transition(() => router.replace(pathname + "?" + next, { scroll: false })); }} />
    {current?.incomplete && <button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang tahun</button>}
  </div>;
  return <div data-director-analysis={page.slug === "turnaround-time" ? "tat" : ""}>
    <header className={`${styles.header} ${stageDetail ? styles.stageHeader : ""}`} data-director-period-header={beforeHistory ? undefined : ""}>
      {stageDetail ? <div className={styles.headingGroup}><Link className={styles.stageBack} href={serviceStandardOverviewHref(params, year)}><ArrowLeft size={14} aria-hidden="true" />Ringkasan Turnaround Time</Link>{heading}</div> : heading}
      {!beforeHistory && controls}
    </header>
    {beforeHistory && <>
      {beforeHistory}
      <header className={styles.historyHeader} data-director-period-header><h2>Riwayat pelaksanaan</h2>{controls}</header>
    </>}
    <div inert={pending} aria-busy={pending}>{children}</div>
  </div>;
}
