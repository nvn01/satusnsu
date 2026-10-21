"use client";
import { useEffect, useState, useTransition, type ReactNode } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { type AnalysisPage } from "../lib/analysis-pages";
import { directorPeriodQuery, directorResponseYears, directorYearOptions, directorYearRequests } from "../lib/director-period";
import { apiFetch } from "../lib/portal-api";
import styles from "./director-period.module.css";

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

export default function DirectorAnalysisFrame({ page, year, children }: { page: AnalysisPage; year: string; children: ReactNode }) {
  const router = useRouter(), params = useSearchParams(), pathname = usePathname(), [pending, transition] = useTransition();
  const requests = JSON.stringify(directorYearRequests(page));
  const [state, setState] = useState<{ key: string; years: (number | string)[]; incomplete: boolean }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    let active = true;
    void Promise.allSettled((JSON.parse(requests) as string[]).map(sourceYears)).then(results => {
      if (active) setState({ key: requests, years: results.flatMap(result => result.status === "fulfilled" ? result.value : []), incomplete: results.some(result => result.status === "rejected") });
    });
    return () => { active = false; };
  }, [requests, revision]);
  const current = state?.key === requests ? state : undefined;
  const years = directorYearOptions([year, ...(current?.years ?? [])]);
  return <div data-director-analysis>
    <header className={styles.header} data-director-period-header>
      <div className={styles.title}><h1>{page.label}</h1><span>SNSU MRB</span></div>
      <div className={styles.period} aria-busy={pending}>
        <label>Tahun<select aria-label="Tahun ringkasan" value={year} disabled={pending} onChange={event => { const next = directorPeriodQuery(new URLSearchParams(params), event.target.value); transition(() => router.replace(pathname + "?" + next, { scroll: false })); }}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>
        {current?.incomplete && <button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang tahun</button>}
      </div>
    </header>
    <div inert={pending} aria-busy={pending}>{children}</div>
  </div>;
}
