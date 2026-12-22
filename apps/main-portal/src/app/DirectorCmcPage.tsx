"use client";
import { useEffect, useState } from "react";
import Link from "./PortalRouting";
import { apiFetch } from "../lib/portal-api";
import { cmcDate } from "../lib/cmc-tracking";
import { cmcAnnualPlot, cmcReportingYears, cmcStatusPoints, cmcSubmissionRows, type DirectorCmcData } from "../lib/cmc-director";
import { analysisCohortContext } from "../lib/customer-type";
import { withServiceContext } from "../lib/service-subscopes";
import WidgetGrid from "./WidgetGrid";
import InsightWidget from "./InsightWidget";
import MrbVisual from "./MrbVisual";
import grid from "./analysis-detail.module.css";
import styles from "./director-cmc.module.css";

const number = (value: number) => value.toLocaleString("id-ID");

// Use a categorical axis for the long stage names. The bars count the latest
// recorded status of each submission, including explicit zeroes.
function SubmissionBars({ points }: { points: ReturnType<typeof cmcStatusPoints> }) {
  const max = Math.max(1, ...points.map(point => point.value));
  const height = Math.max(204, points.length * 36);
  const step = height / points.length;
  return <svg className={styles.status} viewBox={`0 0 432 ${height + 30}`} role="img"
    aria-label="Status pengajuan CMC" data-visual-type="bar">
    <desc>{points.map(point => point.label + " " + number(point.value)).join(", ")}</desc>
    <text x="150" y="15">pengajuan</text>
    {points.map(({ label, value }, i) => {
      const width = 238 * value / max;
      return <g key={label} transform={`translate(0 ${28 + step * (i + .5)})`} data-chart-category={label}>
        <text x="139" y="5" textAnchor="end">{label}</text>
        <rect x="150" y="-10" width="238" height="20" rx="3" fill="#edf4f8" />
        <rect x="150" y="-10" width={width} height="20" rx="3" fill="#056992" />
        <text x="428" y="5" textAnchor="end">{number(value)}</text>
      </g>;
    })}
  </svg>;
}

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
  const submissions = cmcSubmissionRows(data?.records ?? [], year), points = cmcStatusPoints(submissions);
  const stock = cmcAnnualPlot(labs, data?.stock ?? [], shownYears);
  const hasStock = stock.series.some(s => s.values.some(value => value !== null));
  const emptySubmissions = context.subscope === "unmapped" ? "Tidak ada pengajuan berstatus Belum terpetakan pada tahun pilihan." : "Belum ada pengajuan yang dipetakan ke pilihan ini pada tahun tersebut.";
  return <section className={styles.page} data-director-cmc aria-busy={!current}>
    {scoped && <p className={styles.meta}>Jumlah CMC per tahun tersedia pada pilihan Semua sublingkup karena rekapnya mencatat total per laboratorium.</p>}
    {!data ? <div className={styles.empty} role={current?.error ? "alert" : "status"}>{current?.error ?? "Memuat rekap CMC…"}{current?.error ? <button type="button" onClick={() => setRetry(value => value + 1)}>Coba lagi</button> : null}</div> : <>
      <WidgetGrid area="view.scientific.cmc" className={`${grid.overviewGrid} ${grid.smallGrid} ${styles.grid}`}>
        {!scoped && <InsightWidget title="Jumlah CMC per tahun" href={detail("mrb-cmc-count")} chart="mrb-cmc-count">
          {hasStock ? <MrbVisual overview plot={{
            ...stock, id: "mrb-cmc-count", title: "Jumlah CMC per tahun", note: "Tanda pisah berarti belum tercatat.",
            unit: "CMC", type: stock.series.length > 1 ? "grouped-column" : "column", showMissing: true, maxColumnWidth: 86,
          }} /> : <p className={grid.emptyPreview}>Jumlah CMC belum tercatat untuk pilihan ini.</p>}
        </InsightWidget>}
        <InsightWidget title="Status pengajuan CMC" href={detail("cmc-submissions")} chart="cmc-submissions">
          {submissions.length ? <SubmissionBars points={points} /> : <p className={grid.emptyPreview}>{scoped ? emptySubmissions : "Belum ada pengajuan tercatat untuk periode ini."}</p>}
        </InsightWidget>
      </WidgetGrid>
      <footer className={styles.snapshot}><Link href={detail("cmc-published")}><strong>{number(data.inventory.length)} ID terbit</strong> di KCDB{scoped ? " yang tertaut pada cakupan ini" : ""} · Lihat data →</Link><span>Snapshot {cmcDate(data.inventoryAsOf)}</span></footer>
    </>}
  </section>;
}
