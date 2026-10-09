"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ArrowRight, ChevronDown, Download, FileCheck2, Users, ClipboardList, Clock3 } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { useDismissibleDetails } from "../lib/use-dismissible-details";
import { pagesForProfile, scopeLabel, type PortalProfile, type Directorate } from "../lib/executive-pages";
import { analysisDetailPath } from "../lib/analysis-pages";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import styles from "./executive-dashboard.module.css";
import { insightFromPlot } from "../lib/chart-insight";
import ChartInsight, { InsightHeading } from "./ChartInsight";

type Annual = { year: number; mrb: number; tk: number; unmapped: number; total: number };
type Point = { label: string; count: number };
type Data = { scope: string; year: number; cutoff: string; queueReference: string; certificates: number; customers: number; amount: number; missingAmount: number; unmapped: number; requests: number; queue: number; annual: Annual[]; monthly: Annual[]; directorates: { code: string; certificates: number; customers: number; amount: number; missingAmount: number; requests: number; queue: number }[]; fields: Point[]; relations: Point[]; kinds: Point[]; notes: string[] };
const count = (value: number) => value.toLocaleString("id-ID");
const money = (value: number) => "Rp " + value.toLocaleString("id-ID", { maximumFractionDigits: 0 });
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];

function PlotCard({ plot, href, note }: { plot: MrbPlot; href: string; note?: string }) {
  const insight = insightFromPlot(plot);
  return <article className={styles.chart}><header className={styles.chartHeading}><InsightHeading title={plot.title} insight={insight} /></header><div className={styles.chartBody}><ChartInsight insight={insight && { ...insight, detail: insight.detail + (note ? " " + note : "") }}><div className={styles.visual}><MrbVisual plot={plot} overview /></div></ChartInsight></div><Link href={href} className={styles.detail}>Lihat data<ArrowRight size={15} aria-hidden="true" /></Link></article>;
}
export default function ExecutiveDashboard({ profile, initialScope, coverage = false }: { profile: PortalProfile; initialScope?: Directorate; coverage?: boolean }) {
  const [scope, setScope] = useState<Directorate>(profile === "tk" ? "tk" : initialScope ?? "");
  const [year, setYear] = useState("2026");
  const [result, setResult] = useState<{ query: string; data?: Data; error?: string }>();
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const exportRef = useDismissibleDetails();
  const query = new URLSearchParams({ directorate: scope, year }).toString();
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/analytics/executive?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Ringkasan belum tersedia"); return body; })
      .then(data => { if (!controller.signal.aborted) setResult({ query, data }); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ query, error: cause.message }); });
    return () => controller.abort();
  }, [query]);
  const data = result?.query === query ? result.data : undefined;
  const error = result?.query === query ? result.error : undefined;
  async function exportReport() {
    if (exporting) return;
    if (exportRef.current) exportRef.current.open = false;
    setExporting(true); setExportError("");
    try {
      const response = await apiFetch("/api/analytics/executive/export?" + query, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) { const body = await response.json(); throw new Error(body.error ?? "Ekspor belum tersedia"); }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a"); link.href = url;
      link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Rekap-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setExportError(cause instanceof Error ? cause.message : "Ekspor belum tersedia"); }
    finally { setExporting(false); }
  }
  const pages = pagesForProfile(profile, scope);
  const detail = (slug: string, group?: string) => {
    const page = pages.find(item => item.slug === slug)!;
    const chart = page.charts.find(item => !group || item.group === group) ?? page.charts[0];
    return analysisDetailPath(page, chart) + "&year=" + year;
  };
  const series = (rows: Annual[], monthly = false) => [
    ...(scope !== "tk" ? [{ label: "MRB", color: "056992", values: rows.map(row => monthly && data && Number(year) === Number(data.cutoff.slice(0, 4)) && row.year > Number(data.cutoff.slice(5, 7)) ? null : row.mrb) }] : []),
    ...(scope !== "mrb" ? [{ label: "TK", color: "dc5b41", values: rows.map(row => monthly && data && Number(year) === Number(data.cutoff.slice(0, 4)) && row.year > Number(data.cutoff.slice(5, 7)) ? null : row.tk) }] : []),
    ...(!scope && rows.some(row => row.unmapped) ? [{ label: "Belum terpetakan", color: "8299a8", values: rows.map(row => monthly && data && Number(year) === Number(data.cutoff.slice(0, 4)) && row.year > Number(data.cutoff.slice(5, 7)) ? null : row.unmapped) }] : []),
  ];
  const simplePlot = (id: string, title: string, unit: string, points: Point[]): MrbPlot => ({ id, title, type: "column", unit, note: "", categories: points.map(point => point.label), series: [{ label: unit, color: "056992", values: points.map(point => point.count) }] });
  return <section className={styles.page} aria-label={coverage ? "Rekap dan cakupan data" : "Ringkasan eksekutif"}>
    <div className={styles.heading}><div><h2>{coverage ? "Rekap & cakupan data" : "Ringkasan " + scopeLabel(scope)}</h2><p>Sertifikat terpublikasi dan permohonan SPARTA · periode {year}</p></div><details ref={exportRef} className={styles.export}><summary><Download size={17} aria-hidden="true" />{exporting ? "Menyiapkan Excel…" : "Excel rekap SNSU"}<ChevronDown size={16} aria-hidden="true" /></summary><div><button type="button" onClick={exportReport} disabled={exporting}>Rekap {scopeLabel(scope)} · format Pak Kris</button></div></details></div>
    {exportError && <p role="alert">{exportError}</p>}
    <div className={styles.controls}>{profile === "deputy" && <label>Direktorat<select aria-label="Cakupan direktorat" value={scope} onChange={event => setScope(event.target.value as Directorate)}><option value="">Seluruh SNSU · MRB dan TK</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}<label>Periode ringkasan<select aria-label="Tahun ringkasan" value={year} onChange={event => setYear(event.target.value)}>{[2026, 2025, 2024, 2023, 2022, 2021, 2020].map(y => <option value={y} key={y}>{y}{y === 2026 ? " · berjalan" : ""}</option>)}</select></label>{data && <p>Publikasi sertifikat s.d. {data.cutoff}<br />Acuan antrean sumber: {data.queueReference}</p>}</div>
    {!data ? <div className={styles.loading} aria-busy={!error}><p role={error ? "alert" : "status"}>{error ?? "Memuat ringkasan dan diagram…"}</p>{!error && <div className={styles.skeleton} aria-hidden="true" />}</div> : <>
      <div className={styles.metrics}>{[
        [FileCheck2, "Sertifikat disahkan", data.certificates, "Menurut tanggal pengesahan", detail("certificates", "Tahun")],
        [Users, "Pelanggan eksternal unik", data.customers, "Nama pemilik · lintas direktorat dideduplikasi", "/customers/portfolio?directorate=" + scope],
        [ClipboardList, "Permohonan terdaftar", data.requests, "Tahun daftar atau tahun sumber", detail("operations", "Jenis Layanan")],
        [Clock3, "Dalam proses pada snapshot", data.queue, "Permohonan periode " + year, detail("operations", "Status Analitik")],
      ].map(([Icon, label, value, note, href]) => { const MetricIcon = Icon as typeof FileCheck2; return <Link href={String(href)} className={styles.metric} key={String(label)}><MetricIcon size={24} aria-hidden="true" /><div><span>{String(label)}</span><strong>{count(Number(value))}</strong><small>{String(note)}</small></div></Link>; })}</div>
      {!!data.unmapped && <p className={styles.notice}>{count(data.unmapped)} sertifikat periode {year} belum memiliki penanda direktorat. Ditampilkan sebagai “Belum terpetakan”, terpisah dari MRB dan TK.</p>}
      <section className={styles.section}><h2>{scope ? "Perkembangan sertifikat" : "Perbandingan MRB dan TK"}</h2><div className={styles.grid}>
        <PlotCard plot={{ id: "executive-annual", title: "Sertifikat disahkan menurut tahun", type: "grouped-column", unit: "sertifikat", note: "", categories: data.annual.map(row => String(row.year)), series: series(data.annual) }} href={detail("certificates", "Tahun")} note="2026 masih periode berjalan; dibandingkan tanpa menganggapnya tahun penuh." />
        <PlotCard plot={{ id: "executive-monthly", title: "Sertifikat per bulan · " + year, type: "grouped-column", unit: "sertifikat", note: "", categories: months, series: series(data.monthly, true) }} href={detail("certificates", "Tahun")} note="Bulan setelah tanggal publikasi belum tersedia pada sumber." />
      </div><div className={styles.tableScroll}><table><caption>Ringkasan direktorat · {year}</caption><thead><tr><th>Direktorat</th><th>Sertifikat</th><th>Pelanggan eksternal</th><th>Tagihan tercatat (Rp)</th><th>Permohonan</th></tr></thead><tbody>{data.directorates.map(row => <tr key={row.code}><th scope="row">{row.code.replace("SNSU_", "SNSU ")}</th><td>{count(row.certificates)}</td><td>{count(row.customers)}</td><td>{row.certificates === row.missingAmount ? "–" : money(row.amount)}{row.missingAmount > 0 && <small>{count(row.missingAmount)} nilai belum tersedia</small>}</td><td>{count(row.requests)}</td></tr>)}</tbody></table></div><p className={styles.footnote}>Pelanggan gabungan: {count(data.customers)} nama unik, dideduplikasi lintas direktorat. Tagihan bukan penerimaan PNBP yang telah direkonsiliasi.</p></section>
      <section className={styles.section}><h2>Komposisi layanan</h2><div className={styles.grid}>
        <PlotCard plot={simplePlot("executive-fields", "Sertifikat per laboratorium · " + year, "sertifikat", data.fields)} href={detail("certificates", "Bidang")} />
        <PlotCard plot={simplePlot("executive-kinds", "Jenis permohonan · " + year, "permohonan", data.kinds)} href={detail("operations", "Jenis Layanan")} />
      </div></section>
      <details className={styles.sources} open={coverage || undefined}><summary>Cakupan dan catatan data</summary><ul>{data.notes.map(note => <li key={note}>{note}</li>)}</ul><p>Template Pak Kris tetap memuat Olahan, Rekap1, Rekap2, Rekap3, Rekap4, Rekap7, Catatan, dan LK KAN. Referensi LK KAN belum diimpor. Ringkasan serta Alur Layanan ditambahkan dari data yang tersedia, dengan baris pembentuknya.</p>{profile === "tk" && <p>Dashboard TK saat ini memakai data layanan SPARTA dan publikasi sertifikat yang sudah diimpor. Laporan tambahan direktorat belum tersedia.</p>}</details>
    </>}
  </section>;
}
