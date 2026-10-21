"use client";

import { useEffect, useState, useTransition } from "react";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { Download, FileCheck2, Users, ClipboardList, Clock3 } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { pagesForProfile, scopeLabel, type Directorate } from "../lib/executive-pages";
import { directorDetailPath, directorPeriodLabel, directorPeriodQuery, directorYear } from "../lib/director-period";
import { executiveCategoryComparison, executiveMetricComparison, executiveMonthlyComparison, type ExecutivePeriodData } from "../lib/executive-period";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import InsightWidget from "./InsightWidget";
import YearFilter from "./YearFilter";
import styles from "./executive-dashboard.module.css";
import periodStyles from "./director-period.module.css";
import analysisStyles from "./analysis-detail.module.css";

const count = (value: number) => value.toLocaleString("id-ID");
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
export default function DeputyDashboard({ initialScope, coverage = false }: { initialScope?: Directorate; coverage?: boolean }) {
  const router = useRouter(), pathname = usePathname(), params = useSearchParams();
  const [pending, transition] = useTransition();
  const requestedScope = params.get("directorate");
  const scope = (requestedScope !== null && ["", "mrb", "tk"].includes(requestedScope) ? requestedScope : initialScope ?? "") as Directorate;
  const year = directorYear(params.get("year")), period = directorPeriodLabel(year);
  const query = new URLSearchParams({ directorate: scope, years: year }).toString();
  const [result, setResult] = useState<{ query: string; data?: ExecutivePeriodData; error?: string }>();
  const [exporting, setExporting] = useState(false), [exportError, setExportError] = useState("");
  useEffect(() => {
    const abort = new AbortController();
    apiFetch("/api/analytics/executive?" + query, { cache: "no-store", signal: abort.signal }).then(async response => { const body = await response.json(); if (!response.ok) throw Error(body.error ?? "Ringkasan belum tersedia"); return body; }).then(data => { if (!abort.signal.aborted) setResult({ query, data }); }).catch(error => { if (!abort.signal.aborted) setResult({ query, error: error.message }); });
    return () => abort.abort();
  }, [query]);
  const data = result?.query === query ? result.data : undefined, error = result?.query === query ? result.error : undefined;
  const pages = pagesForProfile("deputy", scope);
  function detail(slug: string, group: string) {
    const page = pages.find(item => item.slug === slug)!;
    return directorDetailPath(page, page.charts.find(chart => chart.group === group) ?? page.charts[0], "", year);
  }
  function select(key: string, value: string) {
    const next = key === "year" ? directorPeriodQuery(new URLSearchParams(params), value) : new URLSearchParams(params);
    if (key !== "year") { next.set(key, value); next.delete("lab"); }
    transition(() => router.replace(pathname + "?" + next, { scroll: false }));
  }
  async function exportReport() {
    setExporting(true); setExportError("");
    try {
      // The reference workbook is deliberately a complete multi-year report.
      const response = await apiFetch("/api/analytics/executive/export?" + new URLSearchParams({ directorate: scope, year: "2026" }), { cache: "no-store" });
      if (!response.ok) throw Error("Laporan belum dapat disiapkan.");
      const url = URL.createObjectURL(await response.blob()), link = document.createElement("a");
      link.href = url; link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Rekap-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setExportError(cause instanceof Error ? cause.message : "Laporan belum tersedia."); }
    finally { setExporting(false); }
  }
  const metrics = [
    { icon: FileCheck2, label: "Sertifikat disahkan", key: "certificates" as const, href: detail("certificates", "Tahun") },
    { icon: Users, label: "Pelanggan eksternal unik", key: "customers" as const, href: detail("certificates", "Jenis Pelanggan") },
    { icon: ClipboardList, label: "Permohonan terdaftar", key: "requests" as const, href: detail("operations", "Jenis Layanan") },
    { icon: Clock3, label: "Dalam proses pada snapshot", key: "queue" as const, href: detail("operations", "Status Analitik") },
  ].map(metric => ({ ...metric, comparison: data ? executiveMetricComparison(data, metric.key) : [] }));
  const monthlyComparison = data ? executiveMonthlyComparison(data) : [];
  const plots: { plot: MrbPlot; href: string }[] = data ? [
    { plot: { id: "deputy-annual", title: "Sertifikat menurut tahun · " + period, type: "column", unit: "sertifikat", note: "", categories: data.annual.map(row => String(row.year)), series: [
      ...(scope !== "tk" ? [{ label: "MRB", color: "056992", values: data.annual.map(row => row.mrb) }] : []),
      ...(scope !== "mrb" ? [{ label: "TK", color: "dc5b41", values: data.annual.map(row => row.tk) }] : []),
      ...(!scope && data.annual.some(row => row.unmapped) ? [{ label: "Belum terpetakan", color: "8299a8", values: data.annual.map(row => row.unmapped) }] : []),
    ] }, href: detail("certificates", "Tahun") },
    { plot: { id: "deputy-monthly", title: "Perbandingan bulanan · " + period, type: monthlyComparison.length > 3 ? "heatmap" : "line", unit: "sertifikat", note: "", categories: months, series: monthlyComparison }, href: detail("certificates", "Tahun") },
    ...(["fields", "kinds"] as const).map(key => {
      const comparison = executiveCategoryComparison(data, key);
      return { plot: { id: "deputy-" + key, title: (key === "fields" ? "Sertifikat per laboratorium" : "Jenis permohonan") + " · " + period, type: (comparison.series.length > 3 || data[key].length > 6 ? "heatmap" : "grouped-column") as MrbPlot["type"], unit: key === "fields" ? "sertifikat" : "permohonan", note: "", ...comparison }, href: key === "fields" ? detail("certificates", "Bidang") : detail("operations", "Jenis Layanan") };
    }),
  ] : [];
  return <section className={styles.page} aria-label={coverage ? "Rekap dan cakupan data" : "Ringkasan eksekutif"}>
    <header className={periodStyles.header} data-director-period-header><div className={periodStyles.title}><h1>{coverage ? "Rekap & cakupan data" : "Dashboard Deputi SNSU"}</h1><span>{scopeLabel(scope)}</span></div><div className={periodStyles.period} aria-busy={pending}><label className={periodStyles.scope}>Direktorat<select aria-label="Cakupan direktorat" value={scope} disabled={pending} onChange={event => select("directorate", event.target.value)}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label><YearFilter value={year} years={data?.years ?? []} multiple disabled={pending} onChange={value => select("year", value)} /></div></header>
    <div className={styles.reportAction}><span>{period}</span><button type="button" disabled={exporting} onClick={exportReport}><Download size={15} aria-hidden="true" />{exporting ? "Menyiapkan…" : "Laporan lengkap · semua tahun"}</button></div>
    {exportError && <p role="alert">{exportError}</p>}
    {!data ? <div className={styles.loading} aria-busy={!error}><p role={error ? "alert" : "status"}>{error ?? "Memuat ringkasan dan diagram…"}</p>{!error && <div className={styles.skeleton} aria-hidden="true" />}</div> : <div inert={pending} aria-busy={pending}>
      <div className={styles.metrics}>{metrics.map(metric => <Link key={metric.key} href={metric.href} className={styles.metric}><metric.icon size={21} aria-hidden="true" /><div><span>{metric.label}</span><strong>{count(data[metric.key])}</strong>{metric.comparison.length > 1 && <small className={styles.yearValues}>{metric.comparison.map(row => <span key={row.year}>{row.label}: <b>{count(row.value)}</b></span>)}</small>}</div></Link>)}</div>
      {data.comparison.length > 1 && <p className={styles.footnote}>Total pelanggan dideduplikasi lintas tahun dan direktorat.</p>}
      <div className={analysisStyles.overviewGrid + " " + analysisStyles.smallGrid}>{plots.map(({ plot, href }) => <InsightWidget key={plot.id} title={plot.title} href={href} chart={plot.id}><MrbVisual plot={plot} overview /></InsightWidget>)}</div>
      <p className={styles.footnote}>2026 masih parsial; bulan setelah cutoff sumber dibiarkan kosong. Antrean mengikuti snapshot tersimpan.{data.unmapped > 0 ? ` ${count(data.unmapped)} sertifikat belum terpetakan ke direktorat.` : ""}</p>
      <details className={styles.sources} open={coverage || undefined}><summary>Cakupan dan catatan data</summary><ul>{data.notes.map(note => <li key={note}>{note}</li>)}</ul><p>Publikasi sertifikat s.d. {data.cutoff || "belum tersedia"}. Acuan antrean: {data.queueReference}.</p></details>
    </div>}
  </section>;
}
