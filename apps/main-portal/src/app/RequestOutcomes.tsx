"use client";

import { useState } from "react";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { ArrowLeft, ArrowRight } from "lucide-react";
import type { Directorate } from "../lib/executive-pages";
import { REQUEST_OUTCOME_CHART, type RequestOutcomeContext } from "../lib/request-outcomes";
import { withServiceContext } from "../lib/service-subscopes";
import RecordTable from "./RecordTable";
import QuickCustomerFilter from "./QuickCustomerFilter";
import type { RenderScopeFilters } from "./ServiceSubscopes";
import styles from "./request-outcomes.module.css";
import { directorYear, directorPeriodSource } from "../lib/director-period";

export default function RequestOutcomes({ scope, lab, initialYear, initialForm, detail, unifiedYear, serviceContext, renderScopeFilters }: {
  scope: Directorate;
  lab: string;
  initialYear: string;
  initialForm?: string;
  detail: boolean;
  unifiedYear: boolean;
  serviceContext: Record<string, string>;
  renderScopeFilters?: RenderScopeFilters;
}) {
  const router = useRouter(), params = useSearchParams();
  const year = directorYear(initialYear);
  const group = initialForm === "reasons" ? "Alasan sumber" : "Status sumber";
  const [context, setContext] = useState<RequestOutcomeContext>();
  const years = [...new Set([...(context?.years.map(String) ?? []), year])].filter(value => value !== "0").sort().reverse();
  const source = { view: "services", metric: "request-outcomes", kind: "kalibrasi", chartType: "bar", directorate: scope, ...directorPeriodSource(year), ...(lab ? { field: lab } : {}), ...serviceContext };
  const query = new URLSearchParams({ chart: REQUEST_OUTCOME_CHART, year, ...(scope ? { directorate: scope } : {}), ...(lab ? { lab } : {}), ...(group === "Alasan sumber" ? { form: "reasons" } : {}) });
  const overviewQuery = new URLSearchParams(query);
  overviewQuery.delete("chart");
  function changeFilter(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value); else next.delete(key);
    router.replace("/services/rejections?" + next, { scroll: false });
  }
  const filters = <>
    {!unifiedYear && <label>Tahun pendaftaran<select aria-label="Tahun pendaftaran" value={year} onChange={event => changeFilter("year", event.target.value)}><option value="0">Semua tahun tersedia</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}
    <label>Ringkas menurut<select aria-label="Ringkas penolakan dan pembatalan menurut" value={group} onChange={event => changeFilter("form", event.target.value === "Alasan sumber" ? "reasons" : "")}><option value="Status sumber">Status sumber</option><option value="Alasan sumber">Alasan sumber</option></select></label>
    <QuickCustomerFilter />
  </>;
  return <section className={styles.explorer} aria-label="Penolakan dan pembatalan kalibrasi">
    {detail && <Link className={styles.detailLink} href={withServiceContext("/services/rejections?" + overviewQuery, serviceContext)}><ArrowLeft size={16} aria-hidden="true" />Ringkasan penolakan & pembatalan</Link>}
    <div className={styles.heading}><h2>Penolakan dan pembatalan kalibrasi</h2>{!detail && <Link className={styles.detailLink} href={withServiceContext("/services/rejections?" + query, serviceContext)}>Lihat data <ArrowRight size={16} aria-hidden="true" /></Link>}</div>
    <p className={styles.intro}>Mengikuti tahun pendaftaran. Alasan dan catatan sumber ditampilkan terpisah; tanggal konfirmasi bukan tanggal keputusan.</p>
    {renderScopeFilters ? renderScopeFilters(filters) : <div className={styles.controls}>{filters}</div>}
    <RecordTable key={JSON.stringify(source) + group} source={source} initialGroup={group} description="Penolakan dan pembatalan kalibrasi" onOutcomeContextChange={setContext} explorable />
  </section>;
}
