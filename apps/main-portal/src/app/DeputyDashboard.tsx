"use client";

import { useEffect, useState, useTransition } from "react";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { Download, FileCheck2, Users, ClipboardList, Clock3 } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { pagesForProfile, scopeLabel, type Directorate } from "../lib/executive-pages";
import { directorDetailPath, directorPeriodLabel, directorPeriodQuery } from "../lib/director-period";
import { deputyMonthlySeries, deputySingleYear } from "../lib/deputy-dashboard";
import type { ExecutiveAnnual } from "../lib/executive-period";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import { Diagram } from "./RecordTable";
import InsightWidget from "./InsightWidget";
import YearFilter from "./YearFilter";
import styles from "./executive-dashboard.module.css";
import periodStyles from "./director-period.module.css";

type Point = { label: string; count: number };
type Data = {
  cutoff: string; queueReference: string; certificates: number; customers: number; requests: number; queue: number; unmapped: number;
  annual: ExecutiveAnnual[]; monthly: ExecutiveAnnual[]; fields: Point[]; kinds: Point[]; notes: string[];
  directorates: { code: string; certificates: number; customers: number; amount: number; missingAmount: number; requests: number }[];
};
const count = (value: number) => value.toLocaleString("id-ID");
const money = (value: number) => "Rp " + value.toLocaleString("id-ID", { maximumFractionDigits: 0 });
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];

export default function DeputyDashboard({ initialScope, coverage = false }: { initialScope?: Directorate; coverage?: boolean }) {
  const router = useRouter(), pathname = usePathname(), params = useSearchParams();
  const [pending, transition] = useTransition();
  const requestedScope = params.get("directorate");
  const scope = (requestedScope !== null && ["", "mrb", "tk"].includes(requestedScope) ? requestedScope : initialScope ?? "") as Directorate;
  const year = deputySingleYear(params.get("year")), period = directorPeriodLabel(year);
  const query = new URLSearchParams({ directorate: scope, ...(year === "0" ? { years: "0" } : { year }) }).toString();
  const [result, setResult] = useState<{ query: string; data?: Data; error?: string }>();
  const [exporting, setExporting] = useState(false), [exportError, setExportError] = useState("");
  useEffect(() => {
    const abort = new AbortController();
    apiFetch("/api/analytics/executive?" + query, { cache: "no-store", signal: abort.signal }).then(async response => { const body = await response.json(); if (!response.ok) throw Error(body.error ?? "Ringkasan belum tersedia"); return body; }).then(data => { if (!abort.signal.aborted) setResult({ query, data }); }).catch(error => { if (!abort.signal.aborted) setResult({ query, error: error.message }); });
    return () => abort.abort();
  }, [query]);
  const data = result?.query === query ? result.data : undefined, error = result?.query === query ? result.error : undefined;
  const pages = pagesForProfile("deputy", scope);
  function detail(slug: string, group: string, selectedYear = year) {
    const page = pages.find(item => item.slug === slug)!;
    return directorDetailPath(page, page.charts.find(chart => chart.group === group) ?? page.charts[0], "", selectedYear);
  }
  function select(key: string, value: string) {
    const next = directorPeriodQuery(new URLSearchParams(params), key === "year" ? value : year);
    if (key !== "year") { next.set(key, value); next.delete("lab"); }
    transition(() => router.replace(pathname + "?" + next, { scroll: false }));
  }
  async function exportReport() {
    if (exporting) return;
    setExporting(true); setExportError("");
    try {
      const response = await apiFetch("/api/analytics/executive/export?" + new URLSearchParams({ directorate: scope, year: "2026" }), { cache: "no-store" });
      if (!response.ok) throw Error("Laporan belum dapat disiapkan.");
      const url = URL.createObjectURL(await response.blob()), link = document.createElement("a");
      link.href = url; link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Rekap-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setExportError(cause instanceof Error ? cause.message : "Laporan belum tersedia."); }
    finally { setExporting(false); }
  }
  const metrics = [
    { icon: FileCheck2, label: "Sertifikat disahkan", value: data?.certificates, href: detail("certificates", "Tahun") },
    { icon: Users, label: "Pelanggan eksternal unik", value: data?.customers, href: detail("certificates", "Jenis Pelanggan") },
    { icon: ClipboardList, label: "Permohonan terdaftar", value: data?.requests, href: detail("operations", "Jenis Layanan") },
    { icon: Clock3, label: "Dalam proses pada snapshot", value: data?.queue, href: detail("operations", "Status Analitik") },
  ];
  const historyPeriod = data?.annual.length ? data.annual[0].year + "–" + data.annual[data.annual.length - 1].year : "Semua tahun";
  const annual: MrbPlot | undefined = data && { id: "deputy-annual", title: "Riwayat sertifikat · " + historyPeriod, type: "line", unit: "sertifikat", note: "Riwayat seluruh tahun sumber", categories: data.annual.map(row => String(row.year)), series: [
    ...(scope !== "tk" ? [{ label: "MRB", color: "056992", values: data.annual.map(row => row.mrb) }] : []),
    ...(scope !== "mrb" ? [{ label: "TK", color: "dc5b41", values: data.annual.map(row => row.tk) }] : []),
    ...(!scope && data.annual.some(row => row.unmapped) ? [{ label: "Belum terpetakan", color: "8299a8", values: data.annual.map(row => row.unmapped) }] : []),
  ] };
  const monthly: MrbPlot | undefined = data && { id: "deputy-monthly", title: (year === "0" ? "Sebaran bulan pengesahan" : "Sertifikat per bulan") + " · " + period, type: "line", unit: "sertifikat", note: "", categories: months, series: deputyMonthlySeries(data.monthly, data.cutoff, year, scope) };
  return <section className={styles.page} aria-label={coverage ? "Rekap dan cakupan data" : "Ringkasan eksekutif"}>
    <header className={periodStyles.header} data-director-period-header><div className={periodStyles.title}><h1>{coverage ? "Rekap & cakupan data" : "Dashboard Deputi SNSU"}</h1><span>{scopeLabel(scope)}</span></div><div className={periodStyles.period + " " + styles.deputyPeriod} aria-busy={pending}><label className={periodStyles.scope}>Direktorat<select aria-label="Cakupan direktorat" value={scope} disabled={pending} onChange={event => select("directorate", event.target.value)}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label><YearFilter value={year} years={data?.annual.map(row => row.year) ?? []} disabled={pending} onChange={value => select("year", value)} /></div></header>
    <div className={styles.reportAction}><span>{period}</span><button type="button" disabled={exporting} onClick={exportReport}><Download size={15} aria-hidden="true" />{exporting ? "Menyiapkan…" : "Laporan lengkap · semua tahun"}</button></div>
    {exportError && <p role="alert">{exportError}</p>}
    {!data ? <div className={styles.loading} aria-busy={!error}><p role={error ? "alert" : "status"}>{error ?? "Memuat ringkasan dan diagram…"}</p>{!error && <div className={styles.skeleton} aria-hidden="true" />}</div> : <div inert={pending} aria-busy={pending}>
      <div className={styles.metrics}>{metrics.map(metric => <Link key={metric.label} href={metric.href} className={styles.metric}><metric.icon size={21} aria-hidden="true" /><div><span>{metric.label}</span><strong>{count(metric.value ?? 0)}</strong></div></Link>)}</div>
      <section className={styles.section}><h2>{scope ? "Perkembangan sertifikat" : "Perbandingan MRB dan TK"}</h2><div className={styles.grid}>
        {annual && <InsightWidget title={annual.title} href={detail("certificates", "Tahun", "0")} chart={annual.id}><MrbVisual plot={annual} overview /></InsightWidget>}
        {monthly && <InsightWidget title={monthly.title} href={detail("certificates", "Tahun")} chart={monthly.id}><MrbVisual plot={monthly} overview /></InsightWidget>}
      </div>
      <div className={styles.tableScroll}><table><caption>Ringkasan direktorat · {period}</caption><thead><tr><th>Direktorat</th><th>Sertifikat</th><th>Pelanggan eksternal</th><th>Tagihan tercatat</th><th>Permohonan</th></tr></thead><tbody>{data.directorates.map(row => <tr key={row.code}><th scope="row">{row.code.replace("SNSU_", "SNSU ")}</th><td>{count(row.certificates)}</td><td>{count(row.customers)}</td><td>{row.certificates === row.missingAmount ? "–" : money(row.amount)}{row.missingAmount > 0 && <small>{count(row.missingAmount)} nilai belum tersedia</small>}</td><td>{count(row.requests)}</td></tr>)}</tbody></table></div>
      <p className={styles.footnote}>Pelanggan SNSU dideduplikasi lintas direktorat. Tagihan belum merupakan realisasi PNBP.</p></section>
      <section className={styles.section}><h2>Komposisi layanan</h2><div className={styles.grid}>
        <InsightWidget title={"Sertifikat per laboratorium · " + period} href={detail("certificates", "Bidang")} chart="deputy-fields"><Diagram chart={{ title: "Sertifikat per laboratorium", type: "bar", group: "Bidang", groupLabel: "Laboratorium", valueLabel: "sertifikat", currency: false, points: data.fields.map(row => ({ label: row.label, value: row.count })) }} /></InsightWidget>
        <InsightWidget title={"Jenis permohonan · " + period} href={detail("operations", "Jenis Layanan")} chart="deputy-kinds"><MrbVisual overview plot={{ id: "deputy-kinds", title: "Jenis permohonan", type: "column", unit: "permohonan", note: "", categories: data.kinds.map(row => row.label), series: [{ label: "Permohonan", color: "056992", values: data.kinds.map(row => row.count) }] }} /></InsightWidget>
      </div></section>
      <details className={styles.sources} open={coverage || undefined}><summary>Cakupan dan catatan data</summary><ul>{data.notes.map(note => <li key={note}>{note}</li>)}</ul><p>Publikasi sertifikat s.d. {data.cutoff || "belum tersedia"}. Acuan antrean: {data.queueReference}. Riwayat tahunan mencakup seluruh tahun sumber; ringkasan dan komposisi mengikuti pilihan tahun.</p></details>
    </div>}
  </section>;
}
