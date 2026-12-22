"use client";
import { useEffect, useState } from "react";
import Link from "./PortalRouting";
import { apiFetch } from "../lib/portal-api";
import { cmcDate, cmcStatuses } from "../lib/cmc-tracking";
import { cmcLabName, cmcReportingYears, cmcStatusCounts, cmcStockTotal, cmcSubmissionRows, type DirectorCmcData } from "../lib/cmc-director";
import { analysisCohortContext } from "../lib/customer-type";
import { withServiceContext } from "../lib/service-subscopes";
import WidgetGrid from "./WidgetGrid";
import InsightWidget from "./InsightWidget";
import styles from "./director-cmc.module.css";

const number = (value: number) => value.toLocaleString("id-ID");
const statusOrder = ["PUBLISHED", "UNDER_REVIEW", "REVISION_REQUESTED", "RMO_SUBMITTED", "TCQS_SUBMITTED", "JCRB_REVIEW", "WITHDRAWN", "UNKNOWN"];

export default function DirectorCmcPage({ lab, year = "2026", serviceContext }: { lab: string; year?: string; serviceContext: Record<string, string> }) {
  const [state, setState] = useState<{ key: string; data?: DirectorCmcData; error?: string }>();
  const [retry, setRetry] = useState(0);
  const context = analysisCohortContext({ view: "cmc", metric: "submissions" }, serviceContext);
  const scoped = !!(context.subscope || context.measurement);
  const key = new URLSearchParams({ directorate: "mrb", year: "0", ...(lab ? { lab } : {}), ...context }).toString();
  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const response = await apiFetch(`/api/cmc/insights?${key}`, { signal: controller.signal, cache: "no-store" });
        const body = await response.json(); if (!response.ok) throw Error(body.error ?? "Data CMC belum dapat dimuat.");
        if (!controller.signal.aborted) setState({ key, data: body });
      } catch (cause) { if (!controller.signal.aborted) setState({ key, error: cause instanceof Error ? cause.message : "Data CMC belum dapat dimuat." }); }
    }
    void load(); return () => controller.abort();
  }, [key, retry]);
  const current = state?.key === key ? state : undefined, data = current?.data;
  function detail(chart: string) {
    const query = new URLSearchParams({ chart, year, ...(lab ? { lab } : {}) });
    return withServiceContext("/scientific/cmc?" + query, context);
  }
  const years = cmcReportingYears(data?.stock ?? [], data?.years ?? []), shownYears = year === "0" ? years : [Number(year)];
  const labs = data?.laboratories.filter(item => item.directorate === "SNSU_MRB" && (!lab || item.field === lab || item.id === lab)) ?? [];
  const submissions = cmcSubmissionRows(data?.records ?? [], year), counts = cmcStatusCounts(submissions);
  const emptySubmissions = context.subscope === "unmapped" ? "Tidak ada pengajuan berstatus Belum terpetakan pada tahun pilihan." : "Belum ada pengajuan yang dipetakan ke pilihan ini pada tahun tersebut.";
  const maximum = Math.max(10, Math.ceil(Math.max(1, ...(data?.stock.filter(item => shownYears.includes(item.year)).map(item => item.value ?? 0) ?? [])) / 10) * 10);
  return <section className={styles.page} data-director-cmc aria-busy={!current}>
    {scoped && <p className={styles.meta}>Jumlah CMC per tahun tersedia pada pilihan Semua sublingkup karena rekapnya mencatat total per laboratorium.</p>}
    {!data ? <div className={styles.empty} role={current?.error ? "alert" : "status"}>{current?.error ?? "Memuat rekap CMC…"}{current?.error ? <button type="button" onClick={() => setRetry(value => value + 1)}>Coba lagi</button> : null}</div> : <>
      <WidgetGrid area="view.scientific.cmc" className={styles.grid + (scoped ? " " + styles.scopedGrid : "")}>
        {!scoped && <InsightWidget title="Jumlah CMC per tahun" href={detail("mrb-cmc-count")} chart="mrb-cmc-count">
          <div className={styles.totals}>{shownYears.map(value => { const total = cmcStockTotal(data.stock, value); return <div key={value}><span>{value}</span><strong>{total.value === null ? "—" : number(total.value)} <small>CMC</small></strong><span>{total.known} / {labs.length} lab tercatat</span></div>; })}</div>
          <figure className={styles.figure}><div className={styles.legend}>{shownYears.map((value, index) => <span key={value}><i data-series={index === shownYears.length - 1 ? "current" : "previous"} />{value}</span>)}</div><div className={styles.chart}>{labs.map(item => <div className={styles.chartRow} key={item.id}><span>{cmcLabName(item)}</span><div className={styles.barGroup}>{shownYears.map((value, index) => { const row = data.stock.find(row => row.laboratoryId === item.id && row.year === value); return <div className={styles.barRow} key={value} role="img" aria-label={`${cmcLabName(item)}, ${value}: ${row?.value == null ? "belum tersedia" : row.value + " CMC"}`}><div className={styles.track}>{row?.value == null ? <span className={styles.missing}>Belum tersedia</span> : <span className={styles.bar} data-series={index === shownYears.length - 1 ? "current" : "previous"} style={{ width: `${row.value / maximum * 100}%` }} />}</div><span className={styles.value}>{row?.value == null ? "—" : row.value}</span></div>; })}</div></div>)}</div><div className={styles.axis} aria-hidden="true"><span>0</span><span>{maximum} CMC</span></div></figure>
        </InsightWidget>}
        <InsightWidget title="Status pengajuan CMC" href={detail("cmc-submissions")} chart="cmc-submissions">
          <p className={styles.period}>{year === "0" ? data.years.toSorted().join("–") : year} · {number(submissions.length)} pengajuan</p>
          {scoped && !submissions.length ? <p className={styles.meta}>{emptySubmissions}</p> : <table className={styles.summaryTable}><thead><tr><th>Status</th><th>Jumlah</th></tr></thead><tbody>{statusOrder.filter(status => ["PUBLISHED", "UNDER_REVIEW", "REVISION_REQUESTED", "RMO_SUBMITTED", "TCQS_SUBMITTED"].includes(status) || counts[status]).map(status => <tr key={status}><td><span className={styles.badge} data-status={status}>{cmcStatuses[status]}</span></td><td>{counts[status] ?? 0}</td></tr>)}</tbody></table>}
        </InsightWidget>
      </WidgetGrid><footer className={styles.snapshot}><Link href={detail("cmc-published")}><strong>{number(data.inventory.length)} ID terbit</strong> di KCDB{scoped ? " yang tertaut pada cakupan ini" : ""} · Lihat data →</Link><span>Snapshot {cmcDate(data.inventoryAsOf)}</span></footer>
    </>}
  </section>;
}
