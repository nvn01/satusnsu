"use client";
import { useEffect, useState } from "react";
import { useRouter } from "./PortalRouting";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { budgetDetailHref, budgetFocus, budgetMoney, budgetOutputFocus, budgetPercent, budgetRoUsageEstimate, budgetVisibleYears, type BudgetReview, type BudgetOutputs } from "../lib/budget-insights";
import { AnnualBudgetPlot, BudgetRoPlot } from "./BudgetPlots";
import WidgetGrid, { useWidgetPanel } from "./WidgetGrid";
import InsightWidget from "./InsightWidget";
import widgetStyles from "./analysis-detail.module.css";
import styles from "./budget-insights.module.css";

const area = "view.financial.budget";

export default function BudgetInsights({ page, year, onYearChange, unifiedYear = false }: { page: AnalysisPage; year: string; onYearChange: (year: string) => void; unifiedYear?: boolean }) {
  const router = useRouter(), option = page.charts.find(chart => chart.source.metric === "budget")!;
  const query = new URLSearchParams(Object.entries(analysisSource(option, "", "0")).map(([key, value]) => [key, String(value)]));
  query.set("group", "Kategori"); query.set("pageSize", "5");
  const queryString = query.toString(), roQuery = new URLSearchParams({ year });
  if (option.source.directorate !== undefined) roQuery.set("directorate", String(option.source.directorate));
  const roQueryString = roQuery.toString();
  const panel = useWidgetPanel(area);
  const showAnnual = !panel?.hidden.includes("mrb-budget");
  // The 2026 estimate on the annual widget also depends on the RO source.
  const needOutputs = !panel?.hidden.includes("budget-ro") || (showAnnual && (year === "0" || year.split(",").includes("2026")));
  const [annual, setAnnual] = useState<{ review?: BudgetReview; error?: string }>();
  const [snapshot, setSnapshot] = useState<{ query: string; data?: BudgetOutputs; error?: string }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    if (!needOutputs) return;
    const controller = new AbortController();
    apiFetch("/api/analytics/budget-outputs?" + roQueryString, { cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Snapshot RO belum dapat dimuat."); return body as BudgetOutputs; })
      .then(data => { if (!controller.signal.aborted) setSnapshot({ query: roQueryString, data }); })
      .catch(error => { if (!controller.signal.aborted) setSnapshot({ query: roQueryString, error: error.message }); });
    return () => controller.abort();
  }, [roQueryString, revision, needOutputs]);
  useEffect(() => {
    if (!showAnnual) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Rekap PNBP belum dapat dimuat."); if (!body.budgetReview) throw new Error("Rekap PNBP belum tersedia."); return body.budgetReview as BudgetReview; })
      .then(review => { if (!controller.signal.aborted) setAnnual({ review }); })
      .catch(error => { if (!controller.signal.aborted) setAnnual({ error: error.message }); });
    return () => controller.abort();
  }, [queryString, revision, showAnnual]);
  function choose(value: string) { onYearChange(value); router.replace(analysisPath(page) + "?" + new URLSearchParams({ year:value }), { scroll:false }); }
  const current = snapshot?.query === roQueryString ? snapshot : undefined;
  const rows = current?.data ? budgetOutputFocus(current.data.rows, year) : undefined;
  const review = annual?.review, focus = review && budgetFocus(review, year);
  const visibleYears = review ? budgetVisibleYears(review.years, year) : [];
  const estimate = budgetRoUsageEstimate(visibleYears.find(row => row.year === "2026"), rows ?? []);
  return <section className={styles.insights} data-budget-executive="widgets" aria-label="Budget SNSU MRB">
    {!unifiedYear && <header className={styles.heading}><h1>Anggaran</h1><label>Tahun<select aria-label="Tahun Budget" value={year} onChange={event => choose(event.target.value)}><option value="0">Semua tahun</option>{page.periodYears?.map(value => <option value={value} key={value}>{value}</option>)}</select></label></header>}
    <WidgetGrid area={area} className={`${widgetStyles.overviewGrid} ${widgetStyles.smallGrid}`}>
      <InsightWidget title="Anggaran bersumber PNBP" href={budgetDetailHref(page,year)} chart="mrb-budget">
        {review ? <>
          {estimate && <p className={styles.historyFinding}>Estimasi penggunaan {estimate.year}: <strong>{budgetMoney(estimate.usage)}</strong> · <strong>{budgetPercent(estimate.usagePercent)}</strong> dari pagu PNBP.</p>}
          {!estimate && focus?.pairState === "complete" && focus.usagePercent !== null && <p className={styles.historyFinding}>{focus.year}: penggunaan <strong>{budgetMoney(focus.usage)}</strong> · <strong>{budgetPercent(focus.usagePercent)}</strong> dari pagu.</p>}
          {!estimate && year !== "0" && focus?.usage === null && <p className={styles.note}>{year === "2026" && !current ? "Memuat RO untuk estimasi penggunaan…" : `Penggunaan ${year} belum tersedia pada rekap PNBP.`}</p>}
          {visibleYears.length ? <AnnualBudgetPlot rows={visibleYears} estimate={estimate} /> : <p className={styles.note}>Rekap anggaran {year} belum tersedia.</p>}
          {estimate && <p className={styles.estimateNote} data-budget-estimate>Estimasi RO1–RO2: pagu × serapan yang dilaporkan; RO3 tidak termasuk. Angka ini bukan realisasi pembayaran.</p>}
        </> : <p role={annual?.error ? "alert" : "status"}>{annual?.error ?? "Memuat anggaran PNBP…"}</p>}
      </InsightWidget>
      <InsightWidget title="Serapan dan output per RO" href={analysisPath(page)+"?"+new URLSearchParams({chart:"budget-ro",year})} chart="budget-ro">
        {rows?.length ? <BudgetRoPlot rows={rows} /> : <p className={styles.empty} role={current?.error ? "alert" : "status"}>{current?.error ?? (rows ? `Rekap RO ${year === "0" ? "pada sumber" : year} belum tersedia.` : "Memuat rincian RO…")}</p>}
      </InsightWidget>
    </WidgetGrid>
    {(showAnnual && annual?.error || needOutputs && current?.error) && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}
  </section>;
}
