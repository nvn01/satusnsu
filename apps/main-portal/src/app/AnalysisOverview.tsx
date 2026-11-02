"use client";

import { useEffect, useRef, useState, useSyncExternalStore, type CSSProperties } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowRight, Building2, Layers3, Table2 } from "lucide-react";
import { type AnalysisOption, type AnalysisPage, analysisDetailPath, analysisOverviewGroups, analysisPath, analysisSource, analysisYears } from "../lib/analysis-pages";
import { laboratoriesFor, scopeLabel, type Directorate } from "../lib/executive-pages";
import { apiFetch } from "../lib/portal-api";
import DashboardChartPreview from "./DashboardChartPreview";
import ComparisonRegister from "./ComparisonRegister";
import PostponementRegister from "./PostponementRegister";
import PostponementExplorer from "./PostponementExplorer";
import MaintenanceInsights from "./MaintenanceInsights";
import BudgetInsights from "./BudgetInsights";
import SurveyScoreChart from "./SurveyScoreChart";
import { startPortalNavigation } from "./NavigationFeedback";
import { Diagram, type Chart } from "./RecordTable";
import MrbVisual from "./MrbVisual";
import type { RecordRow } from "./RecordDrawer";
import { surveyFeedbackPreview } from "../lib/survey-feedback-preview";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { directorAnalysisSource, directorDetailPath, directorOverviewGroups, directorYear } from "../lib/director-period";
import { quarterCoverageLabel, type QuarterCoverage } from "../lib/quarter-insights";
import styles from "./analysis-detail.module.css";

const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const colors = ["056992", "4f86a6", "547d70", "7273a5", "91aabd"];
const compactQuery = "(max-width: 760px)";
const compactSnapshot = () => window.matchMedia(compactQuery).matches;
const serverCompactSnapshot = () => false;
function subscribeCompact(onChange: () => void) {
  const query = window.matchMedia(compactQuery);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}
const pkSources = [
  ["Jumlah layanan baru", "Topik tersedia; layanan operasional dan target belum dikonfirmasi.", "/scientific/new-development?chart=mrb-development"],
  ["Submit CMC", "Pengajuan, status dan riwayat tersedia; target PK belum tersedia.", "/scientific/cmc"],
  ["Jumlah sertifikat", "Rekap tersedia; target PK perlu dikonfirmasi.", "/services/certificate-issued?chart=mrb-certificates"],
  ["% ketepatan layanan", "Definisi ketepatan layanan dan target PK belum dikonfirmasi.", "/services/turnaround-time"],
  ["Serapan anggaran", "Rekap anggaran tersedia; cakupan PK perlu dikonfirmasi.", "/financial/budget?chart=mrb-budget"],
];

function singleValuePreview(chart: Chart) {
  return ["bar", "column", "line"].includes(chart.type) && chart.points.length === 1 && (chart.series?.length ?? 1) === 1 && !chart.points[0].remainder;
}

function incompletePeriodPreview(chart: Chart) {
  return chart.type === "grouped-column" && chart.points.length === 1 && (chart.series?.length ?? 0) > 1 && chart.series?.some(series => series.missing?.[0]);
}

function OverviewVisual({ chart }: { chart: Chart }) {
  const compact = useSyncExternalStore(subscribeCompact, compactSnapshot, serverCompactSnapshot);
  if (chart.maintenanceEstimates && chart.type === "bar") return <Diagram chart={chart} />;
  if (chart.type === "bar" && chart.group === "Pola tanggal snapshot") return <Diagram chart={chart} />;
  if (chart.type === "likert") return <SurveyScoreChart scores={chart.scores ?? []} />;
  const value = (n: number) => chart.currency ? "Rp " + (n >= 1e6 ? count(n / 1e6) + " jt" : count(n)) : count(n);
  if (singleValuePreview(chart)) {
    const point = chart.points[0];
    const missing = point.missing || chart.series?.[0]?.missing?.[0];
    return <div className={styles.metricPreview} role="img" aria-label={`${chart.title}: ${missing ? "Belum tercatat" : value(point.value)}`}>
      <strong style={{ color: point.color ? "#" + point.color : undefined }}>{missing ? "Belum tercatat" : value(point.value) + (chart.percentage ? "%" : "")}</strong>
      <span>{chart.valueLabel} · {point.label}</span>
    </div>;
  }
  if (incompletePeriodPreview(chart)) return <dl className={styles.periodMetrics} aria-label={chart.title}>{chart.series?.map(series => <div key={series.label}>
    <dt><i style={{ background: "#" + series.color }} aria-hidden="true" />{series.label}</dt>
    <dd data-missing={series.missing?.[0] || undefined}>{series.missing?.[0] ? "Belum diisi" : value(series.values[0])}</dd>
  </div>)}</dl>;
  if (chart.type === "bar" || chart.type === "column" && chart.points.length > 6 && (chart.series?.length ?? 1) === 1) {
    const max = Math.max(1, ...chart.points.map(point => point.value));
    const valueWidth = { "--bar-value-width": Math.max(6, ...chart.points.map(point => value(point.value).length + 2)) + "ch" } as CSSProperties;
    return <div className={styles.barList} style={valueWidth} role="img" aria-label={chart.title}>{chart.points.map(point => <div key={point.label} title={point.label + ": " + (point.missing ? "Belum tercatat" : value(point.value))}><span>{point.label}</span><div><i style={{ width: (point.missing ? 0 : point.value / max * 100) + "%", background: "#" + (point.color ?? colors[0]) }} /></div><strong>{point.missing ? "–" : value(point.value)}</strong></div>)}</div>;
  }
  if (chart.type === "doughnut") {
    const total = chart.points.reduce((sum, point) => sum + point.value, 0);
    const circumference = 2 * Math.PI * 76;
    return <div className={styles.donut}><svg viewBox="0 0 240 240" role="img" aria-label={chart.title}><circle cx="120" cy="120" r="76" fill="none" stroke="#edf3f7" strokeWidth="45" />{chart.points.map((point, i) => <circle key={point.label} cx="120" cy="120" r="76" fill="none" stroke={"#" + (point.color ?? colors[i % colors.length])} strokeWidth="45" strokeDasharray={(total ? point.value / total * circumference : 0) + " " + circumference} strokeDashoffset={-(total ? chart.points.slice(0, i).reduce((sum, p) => sum + p.value, 0) / total * circumference : 0)} transform="rotate(-90 120 120)"><title>{point.label}: {value(point.value)} ({count(total ? point.value / total * 100 : 0)}%)</title></circle>)}<text x="120" y="125" textAnchor="middle" fontSize="22" fontWeight="600" fill="#173d52">{value(total)}</text></svg><ul>{chart.points.map((point, i) => <li key={point.label}><i style={{ background: "#" + (point.color ?? colors[i % colors.length]) }} /><span>{point.label}</span><strong>{point.missing ? "–" : value(point.value)}</strong></li>)}</ul></div>;
  }
  if (chart.type === "progress" || chart.type === "target") {
    const series = chart.series ?? [];
    const totals = series.map(item => item.values.reduce((sum, number) => sum + number, 0));
    const total = totals.reduce((sum, number) => sum + number, 0);
    return <div className={styles.progressPreview}><p><strong>{count(totals[0] ?? 0)}</strong> dari {count(total)} sertifikat</p><div className={styles.barList}>{chart.points.map((point, index) => <div key={point.label}><span>{point.label}</span><div>{series.map(item => <i key={item.label} title={`${item.label}: ${count(item.values[index])}`} style={{ width: item.values[index] / Math.max(point.value, 1) * 100 + "%", background: "#" + item.color }} />)}</div><strong>{count((series[0]?.values[index] ?? 0) / Math.max(point.value, 1) * 100)}%</strong></div>)}</div><ul className={styles.seriesLegend}>{series.map((item, index) => <li key={item.label}><i style={{ background: "#" + item.color }} /><span>{item.label}: {count(totals[index])}</span></li>)}</ul></div>;
  }
  if (chart.type === "summary-table") {
    const total = chart.points.reduce((sum, point) => sum + point.value, 0);
    const rupiah = (number: number) => "Rp " + number.toLocaleString("id-ID", { maximumFractionDigits: 0 });
    return <div className={styles.summaryPreview}><p>Total tagihan bertanggal bayar ({count(chart.recordCount ?? 0)} tagihan)<strong>{rupiah(total)}</strong></p><table><thead><tr><th>Sublingkup</th><th>Porsi</th><th>Nilai PNBP</th></tr></thead><tbody>{chart.points.map(point => <tr key={point.label}><th scope="row">{point.label}</th><td>{count(total ? point.value / total * 100 : 0)}%</td><td>{rupiah(point.value)}</td></tr>)}</tbody></table></div>;
  }
  if (["pie", "line", "column", "grouped-column", "stacked-column", "heatmap", "bullet"].includes(chart.type)) return <MrbVisual overview compact={compact} exactCurrencyLabels={chart.exactCurrencyLabels} plot={{ id: "overview", title: chart.title, note: "", unit: chart.currency ? "IDR" : chart.percentage ? "% target" : chart.valueLabel, type: chart.type, categoryLabel: chart.groupLabel || chart.group, pointColors: chart.points.map(point => point.color), categories: chart.points.map(point => point.label), series: chart.series?.map(series => ({ ...series, values: series.values.map((value, i) => series.missing?.[i] ? null : value) })) ?? [{ label: chart.valueLabel, color: "056992", values: chart.points.map(point => point.missing ? null : point.value) }] }} />;
  return <Diagram chart={chart} />;
}

export function OverviewChart({ page, option, lab, year, eager = false, onReady, unifiedYear = false, serviceContext }: { page: AnalysisPage; option: AnalysisOption; lab: string; year: string; eager?: boolean; onReady?: (id: string) => void; unifiedYear?: boolean; serviceContext?: Record<string, string> }) {
  const router = useRouter();
  const root = useRef<HTMLElement>(null);
  const [ready, setReady] = useState(eager);
  const [result, setResult] = useState<{ chart?: Chart; total?: number; period?: AnalysisPeriodData; quarterCoverage?: QuarterCoverage[]; comments?: RecordRow[]; records?: RecordRow[]; metrics?: { label: string; value: number }[]; error?: string }>({});
  const comments = option.source.view === "survey" && option.source.metric === "comments";
  const comparisonRegister = option.preview === "comparison-register";
  const postponementRegister = option.preview === "postponement-register";
  const scores = option.source.metric === "scores";
  const scopeContext = ["history", "services"].includes(String(option.source.view)) ? serviceContext : undefined;
  const source = { ...(unifiedYear ? directorAnalysisSource(option, lab, year) : analysisSource(option, lab, year)), ...scopeContext };
  const query = new URLSearchParams(Object.entries(source).map(([key, value]) => [key, String(value)]));
  query.set("group", option.group);
  query.set("pageSize", comments || comparisonRegister ? "100" : "5");
  const queryString = query.toString();
  const destination = new URL(unifiedYear ? directorDetailPath(page, option, lab, year) : analysisDetailPath(page, option, lab, year), "https://portal.invalid");
  for (const [key, value] of Object.entries(scopeContext || {})) destination.searchParams.set(key, value);
  const href = destination.pathname + destination.search;
  useEffect(() => {
    if (eager) return;
    const observer = new IntersectionObserver(entries => {
      if (entries.some(entry => entry.isIntersecting)) { setReady(true); observer.disconnect(); }
    }, { rootMargin: "250px" });
    if (root.current) observer.observe(root.current);
    return () => observer.disconnect();
  }, [eager]);
  useEffect(() => {
    if (!ready) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Diagram belum dapat dimuat."); return body; })
      .then(body => { if (!controller.signal.aborted) setResult({ chart: body.chart, total: body.total, period: body.period, quarterCoverage: body.quarterCoverage, ...(comments ? { comments: surveyFeedbackPreview<RecordRow>(body.records) } : {}), ...(comparisonRegister || postponementRegister ? { records: body.records } : {}), ...(scores || postponementRegister ? { metrics: body.metrics } : {}) }); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ error: cause.message }); });
    return () => controller.abort();
  }, [ready, queryString, comments, comparisonRegister, postponementRegister, scores]);
  useEffect(() => { if (result.chart || result.error) onReady?.(option.id); }, [result.chart, result.error, onReady, option.id]);
  const title = analysisPeriodTitle(option.overviewTitle ?? option.title, result.period, String(source.year ?? "0"));
  const maintenanceEstimates = option.source.view === "mrb" && option.source.metric === "maintenance-estimates";
  const chart = result.chart ? { ...result.chart, title, maintenanceEstimates, exactCurrencyLabels: option.source.view === "mrb" && option.source.metric === "pnbp", ...(maintenanceEstimates ? { type: "bar" } : {}), ...(option.source.view === "mrb" && option.source.metric === "pnbp" ? { type: "grouped-column" } : {}), ...(option.source.view === "mrb" && option.source.metric === "papers" && option.group === "Kategori" ? { type: "heatmap" } : {}) } : undefined;
  const empty = !!chart && (result.total === 0 || !chart.points.length);
  const metric = !!chart && (singleValuePreview(chart) || incompletePeriodPreview(chart));
  const reason = option.source.view === "deadlines" && option.group === "Alasan";
  const heatmap = chart?.type === "heatmap" || option.source.chartType === "heatmap";
  const wideHeatmap = heatmap && (!chart || (chart.series?.length ?? 1) > 3 || chart.points.length > 8);
  const pnbpReporting = page.slug === "pnbp" && option.source.view === "mrb" && ["pnbp", "pnbp-monthly", "pnbp-quarterly"].includes(String(option.source.metric));
  const wide = page.slug === "maintenance" || page.slug === "budget" || page.slug === "certificate-issued" && option.group === "Tahun" || pnbpReporting || scores || postponementRegister || comments || comparisonRegister || reason || ["bullet", "map"].includes(String(option.source.chartType)) || option.source.chartId === "mrq-province-map" || wideHeatmap;
  return <article ref={root} data-chart={option.id} data-visual-type={empty ? "empty" : comparisonRegister || postponementRegister ? "register" : comments ? "comments" : metric ? "metric" : chart?.type} className={styles.overviewCard + (wide ? " " + styles.wideCard : "") + (postponementRegister ? " " + styles.postponementCard : "") + (reason ? " " + styles.reasonCard : "") + (empty || metric ? " " + styles.compactCard : "")} aria-label={title} aria-busy={!chart && !result.error}>
    <h3><Link href={href}>{title}</Link></h3>
    {result.metrics && <dl className={styles.insightMetrics}>{result.metrics.map(metric => <div key={metric.label}><dt>{metric.label}</dt><dd>{count(metric.value)}</dd></div>)}</dl>}
    {chart ? <DashboardChartPreview label={title} className={styles.overviewVisual} onOpen={() => { startPortalNavigation(href); router.push(href); }}>{empty ? <p className={styles.emptyPreview}>Belum ada catatan sumber untuk pilihan ini.</p> : comments ? <ul className={styles.feedbackList} aria-label="Cuplikan komentar pelanggan">{result.comments?.map(row => <li key={row.id}>
      <div><strong>{String(row.cells[1])}</strong><time dateTime={String(row.cells[0] ?? "")}>{row.cells[0] ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(String(row.cells[0]) + "T00:00:00Z")) : "Tanpa tanggal"}</time><span>{String(row.cells[2])}</span></div>
      <div><blockquote>{String(row.cells[3])}</blockquote><span className={styles.feedbackTopics}>{String(row.cells[4])}</span></div>
    </li>)}</ul> : comparisonRegister ? <ComparisonRegister records={result.records ?? []} /> : postponementRegister ? <PostponementRegister rows={result.records ?? []} total={result.total ?? 0} /> : <OverviewVisual chart={chart} />}</DashboardChartPreview> : <p className={styles.chartPlaceholder} role={result.error ? "alert" : "status"}>{result.error ?? "Memuat diagram…"}</p>}
    {option.group === "Kelompok Alasan" && <p className={styles.cardNote}>Kelompok merupakan olahan kata kunci. Teks alasan asli tersedia pada rincian.</p>}
    {(scores || postponementRegister) && result.period?.lastDate && <p className={styles.cardNote}>Sumber: SPARTA · tanggal {scores ? "survei" : "perubahan"} terakhir {new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(result.period.lastDate + "T00:00:00Z"))}.</p>}
    {page.slug === "certificate-issued" && result.period?.firstDate && result.period.lastDate && <p className={styles.cardNote}>Pengesahan tercatat {new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(result.period.firstDate + "T00:00:00Z"))}–{new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(result.period.lastDate + "T00:00:00Z"))}. Periode mengikuti sertifikat yang tersimpan.</p>}
    {page.periodYears && option.source.view === "mrb" && result.period?.basis && <p className={styles.cardNote}>{result.period.basis}.</p>}
    {!!result.quarterCoverage?.length && <ul className={styles.quarterCoverage} aria-label="Cakupan data per triwulan">{result.quarterCoverage.map(row => <li key={row.year + row.label}><strong>{row.label} · {row.year}</strong><span data-status={row.status}>{quarterCoverageLabel(row)}</span></li>)}</ul>}
    {option.source.chartId === "history-quarters" && <p className={styles.cardNote}>Berdasarkan tanggal pengesahan. Periode dengan cakupan sumber yang belum pasti tetap ditandai parsial atau belum tersedia.</p>}
    <Link href={href} className={styles.openDetail} aria-label={"Lihat data " + title}><Table2 size={15} aria-hidden="true" />{comments && result.total !== undefined ? `Lihat semua masukan (${count(result.total)} isian)` : comparisonRegister && result.total !== undefined ? `Lihat data ${count(result.total)} kegiatan` : "Lihat data"}<ArrowRight size={14} aria-hidden="true" /></Link>
  </article>;
}

export default function AnalysisOverview({ page, initialLab, initialYear = "2026", initialForm = "p19", initialSelection, unifiedYear = false, serviceContext }: { page: AnalysisPage; initialLab: string; initialYear?: string; initialForm?: string; initialSelection?: string; unifiedYear?: boolean; serviceContext?: Record<string, string> }) {
  const router = useRouter();
  const scope = (page.charts[0]?.source.directorate ?? "mrb") as Directorate;
  const mrbLaboratories = laboratoriesFor(scope);
  const [lab, setLab] = useState(mrbLaboratories.some(item => item.field === initialLab) ? initialLab : "");
  const scoped = page.labEntry || page.labFilter;
  const focused = unifiedYear || ["satisfaction-score", "turnaround-time"].includes(page.slug) || !!page.periodYears;
  const years = page.periodYears ?? (page.charts[0] ? analysisYears(page.charts[0]) : []);
  const [year, setYear] = useState(unifiedYear ? directorYear(initialYear) : initialYear === "0" || years.includes(initialYear) ? initialYear : "2026");
  const [form, setForm] = useState(["p19", "p10", "p9"].includes(initialForm) ? initialForm : "p19");
  const allGroups = unifiedYear ? directorOverviewGroups(page, scoped ? lab : "", year, form) : analysisOverviewGroups(page, scoped ? lab : "", year, form);
  const groups = serviceContext && Object.keys(serviceContext).length ? allGroups.map(group => ({ ...group, charts: group.charts.filter(chart => ["history", "services"].includes(String(chart.source.view))) })).filter(group => group.charts.length) : allGroups;
  const pairedGroups = groups.length === 2 && groups.every(group => group.charts.length === 1 && !["bullet", "heatmap", "map"].includes(String(group.charts[0].source.chartType)));
  const chooseLab = (field: string) => {
    setLab(field);
    const query = new URLSearchParams();
    if (field) query.set("lab", field);
    if (focused) query.set("year", year);
    if (page.slug === "satisfaction-score") query.set("form", form);
    if (page.charts[0]?.source.directorate !== undefined) query.set("directorate", scope);
    router.replace(analysisPath(page) + (query.size ? "?" + query : ""), { scroll: false });
  };
  if (page.slug === "turnaround-time" && page.charts.some(option => option.preview === "postponement-register")) return <section className={styles.page} aria-label={"Ringkasan " + page.label + " · " + scopeLabel(scope)}><PostponementExplorer page={page} lab={lab} year={year} initialSelection={initialSelection} laboratories={mrbLaboratories} years={years} unifiedYear={unifiedYear} onScopeChange={(field, period) => { setLab(field); setYear(period); }} /></section>;
  if (page.slug === "maintenance") return <section className={styles.page} aria-label={"Ringkasan Maintenance · " + scopeLabel(scope)}><MaintenanceInsights page={page} year={year} onYearChange={setYear} unifiedYear={unifiedYear} /></section>;
  if (page.slug === "budget") return <section className={styles.page} aria-label={"Ringkasan Budget · " + scopeLabel(scope)}><BudgetInsights page={page} year={year} onYearChange={setYear} unifiedYear={unifiedYear} /></section>;
  return <section className={styles.page} aria-label={"Ringkasan " + page.label + " · " + scopeLabel(scope)}>
    {page.pending ? <div className={styles.pending}><h2>Data belum tersedia</h2><p>{page.pending}</p></div> : <>
      {page.labEntry && serviceContext === undefined && <div className={styles.labPicker}><h2>Cakupan laboratorium</h2><div><button type="button" aria-pressed={!lab} onClick={() => chooseLab("")}><Layers3 size={20} aria-hidden="true" /><strong>Seluruh laboratorium · {scopeLabel(scope)}</strong><ArrowRight size={16} aria-hidden="true" /></button>{mrbLaboratories.map(item => <button type="button" key={item.field} aria-pressed={lab === item.field} onClick={() => chooseLab(item.field)}><Building2 size={20} aria-hidden="true" /><strong>{item.label}</strong><ArrowRight size={16} aria-hidden="true" /></button>)}</div><p className={styles.cohortLabel}>{lab ? "Ringkasan laboratorium " + mrbLaboratories.find(item => item.field === lab)?.label : "Ringkasan gabungan " + mrbLaboratories.length + " laboratorium · " + scopeLabel(scope)}</p></div>}
      <>
        {(page.labFilter || page.periodYears && !unifiedYear) && <div className={styles.controls}>
          {page.labFilter && <label>Laboratorium<select aria-label={"Laboratorium " + scopeLabel(scope)} value={lab} onChange={event => chooseLab(event.target.value)}><option value="">Semua laboratorium · {scopeLabel(scope)}</option>{mrbLaboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
          {focused && !unifiedYear && <label>Tahun<select aria-label="Tahun ringkasan" value={year} onChange={event => { setYear(event.target.value); const query = new URLSearchParams({ year: event.target.value }); if (lab) query.set("lab", lab); if (page.slug === "satisfaction-score") query.set("form", form); router.replace(analysisPath(page) + "?" + query, { scroll: false }); }}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}
          {page.slug === "satisfaction-score" && <label>Pola isian<select aria-label="Pola isian survei" value={form} onChange={event => { setForm(event.target.value); const query = new URLSearchParams({ year, form: event.target.value }); if (lab) query.set("lab", lab); router.replace(analysisPath(page) + "?" + query, { scroll: false }); }}><option value="p19">P1–P19</option><option value="p10">P1–P10</option><option value="p9">P1–P9</option></select></label>}
        </div>}
        {page.slug === "satisfaction-score" && <><p className={styles.focusNote}>Skor 1 terendah, 4 tertinggi. Setiap pola isian ditampilkan tersendiri; gunakan Tahun dan Pola isian untuk meninjau periode lain.</p><Link className={styles.back} href={`/services/feedback-followup?${new URLSearchParams({ year, ...(lab ? { lab } : {}) })}`}>Lihat tindak lanjut masukan layanan<ArrowRight size={14} aria-hidden="true" /></Link></>}
        {page.slug === "turnaround-time" && <p className={styles.focusNote}>Telusuri kejadian target dimundurkan per pelaksana dan indikasi tahapnya. Tanggal pada snapshot memberi petunjuk tahap; belum membuktikan pihak penyebab atau status keterlambatan resmi.</p>}
        {page.slug === "budget" && <p className={styles.focusNote}>Anggaran bersumber PNBP, sesuai rekap tahunan 2022–2026. Pilih tahun untuk melihat pagu dan penggunaan yang tersedia. Nilai belum diisi tetap kosong; rincian bulanan belum tersedia.</p>}
        {page.slug === "pnbp" && <p className={styles.focusNote}>PNBP pelaporan {scopeLabel(scope)}. Triwulan menjumlahkan sel bulanan yang tercatat; sel kosong tetap belum tersedia dan angka nol tetap nol. {scope === "mrb" ? "Cakupan MRB 2026 sampai 6 Agustus; TW 3 masih parsial." : "Cakupan waktu resmi TK belum dikonfirmasi. Jumlah gabungan yang masih memiliki sel kosong merupakan jumlah parsial."} Nilai tahunan pada sumber dibaca terpisah dari penjumlahan bulanan.</p>}
        {page.slug === "certificate-issued" && <p className={styles.focusNote}>{unifiedYear ? "Semua diagram mengikuti tahun terpilih. Pilih Semua tahun untuk melihat riwayat lengkap." : "Tahun mengatur rincian bulanan dan laboratorium; grafik tahunan tetap menampilkan seluruh riwayat."} Catatan 2020 terbatas dan 2026 masih parsial. Rekap Biologi dan ekspor 2026 tersedia tersendiri pada rincian sumber.</p>}
        {page.related && <Link href={page.related.href} className={styles.back}>{page.related.label}<ArrowRight size={14} aria-hidden="true" /></Link>}
        {page.slug === "performance" && <div className={styles.pkTable}><h2>Indikator PK MRB</h2><table><thead><tr><th>Indikator</th><th>Status data</th><th>Rincian</th></tr></thead><tbody>{pkSources.map(([label, status, url]) => <tr key={label}><th scope="row">{label}</th><td>{status}</td><td><Link href={url}>Lihat data<ArrowRight size={14} aria-hidden="true" /></Link></td></tr>)}</tbody></table></div>}
        <div className={pairedGroups ? styles.pairedGroups : undefined}>{groups.map(group => <section className={styles.overviewGroup} key={group.label + group.year} aria-label={group.label}>{(groups.length > 1 || group.label !== page.label) && <h2>{group.label}</h2>}<div className={styles.overviewGrid + (group.charts.length <= 4 ? " " + styles.smallGrid : "") + (page.slug === "turnaround-time" ? " " + styles.timingGrid : "") + (group.charts.length === 1 ? " " + styles.singleGrid : "")}>{group.charts.map(option => <OverviewChart key={option.id + lab + group.year} page={page} option={option} lab={scoped ? lab : ""} year={group.year} unifiedYear={unifiedYear} serviceContext={serviceContext} />)}</div></section>)}</div>
        {page.slug === "satisfaction-score" && <details className={styles.sourceDetails}><summary>Rincian survei dan masukan pelanggan</summary><div>{page.charts.filter(chart => chart.overview === false && chart.source.metric !== "scores").map(chart => <Link key={chart.id} href={analysisDetailPath(page, chart, lab, year)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.slug === "certificate-issued" && <details className={styles.sourceDetails}><summary>Rincian sumber pelaporan dan ekspor 2026</summary><p>Rekap pelaporan memuat agregat Biologi. Ekspor 2026 memiliki periode dan rincian tersendiri; angka antarsumber tidak dijumlahkan.</p><div>{page.charts.filter(chart => chart.overview === false).map(chart => <Link key={chart.id} href={analysisDetailPath(page, chart, lab, chart.source.view === "mrb" ? "0" : "2026")}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.slug === "turnaround-time" && <details className={styles.sourceDetails}><summary>Rincian alasan dan indikator layanan lainnya</summary><div>{page.charts.filter(chart => chart.overview === false).map(chart => <Link key={chart.id} href={analysisDetailPath(page, chart, lab, year)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.labEntry && !Object.keys(serviceContext || {}).length && lab === "massa" && page.charts.some(chart => chart.source.view === "mrq") && <details className={styles.sourceDetails}><summary>Rincian tambahan sumber MRQ · Massa</summary><p>Olahan sublingkup dan tagihan bertanggal bayar pada sumber MRQ tersedia khusus Massa.</p><div>{page.charts.filter(chart => chart.source.view === "mrq").map(chart => <Link key={chart.id} href={analysisDetailPath(page, chart)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
      </>
    </>}
  </section>;
}
