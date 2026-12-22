"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { ArrowRight, Building2, Layers3, Table2 } from "lucide-react";
import { type AnalysisOption, type AnalysisPage, analysisChartTitle, analysisDetailPath, analysisOverviewGroups, analysisPath, analysisSource, analysisYears, certificateAnalysisSource, isCertificatePage, serviceCertificateMetric, serviceRevisionMetric } from "../lib/analysis-pages";
import { laboratoriesFor, scopeLabel, type Directorate } from "../lib/executive-pages";
import { apiFetch } from "../lib/portal-api";
import DashboardSettings from "./DashboardSettings";
import { usePortalAccount } from "./PortalAccount";
import { arrange, visibleGroups } from "../lib/dashboard-layout";
import DashboardChartPreview from "./DashboardChartPreview";
import ComparisonRegister from "./ComparisonRegister";
import PostponementRegister from "./PostponementRegister";
import OverviewBars from "./OverviewBars";
import TargetProgress from "./TargetProgress";
import type { ServiceTimingReview } from "../lib/service-timing";
import TurnaroundOverview from "./TurnaroundOverview";
import type { RenderScopeFilters } from "./ServiceSubscopes";
import MaintenanceInsights from "./MaintenanceInsights";
import BudgetInsights from "./BudgetInsights";
import { backlogAgeOption, backlogStatusOption } from "../lib/service-backlog";
import BacklogMassaInsight from "./BacklogMassaInsight";
import OperationsSourceNote from "./OperationsSourceNote";
import SurveyScoreChart from "./SurveyScoreChart";
import { startPortalNavigation } from "./NavigationFeedback";
import { Diagram, type Chart } from "./RecordDiagram";
import MrbVisual from "./MrbVisual";
import type { RecordRow } from "./RecordDrawer";
import { surveyFeedbackPreview } from "../lib/survey-feedback-preview";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { directorAnalysisSource, directorDetailPath, directorOverviewGroups, directorYear } from "../lib/director-period";
import { analysisCohortContext, customerTypeSupported } from "../lib/customer-type";
import { serviceSubscopeSupported, withServiceContext } from "../lib/service-subscopes";
import QuickCustomerFilter from "./QuickCustomerFilter";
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
    return <OverviewBars title={chart.title} points={chart.points} formatValue={value} />;
  }
  if (chart.type === "doughnut") {
    const total = chart.points.reduce((sum, point) => sum + point.value, 0);
    const circumference = 2 * Math.PI * 76;
    return <div className={styles.donut}><svg viewBox="0 0 240 240" role="img" aria-label={chart.title}><circle cx="120" cy="120" r="76" fill="none" stroke="#edf3f7" strokeWidth="45" />{chart.points.map((point, i) => <circle key={point.label} cx="120" cy="120" r="76" fill="none" stroke={"#" + (point.color ?? colors[i % colors.length])} strokeWidth="45" strokeDasharray={(total ? point.value / total * circumference : 0) + " " + circumference} strokeDashoffset={-(total ? chart.points.slice(0, i).reduce((sum, p) => sum + p.value, 0) / total * circumference : 0)} transform="rotate(-90 120 120)"><title>{`${point.label}: ${value(point.value)} (${count(total ? point.value / total * 100 : 0)}%)`}</title></circle>)}<text x="120" y="125" textAnchor="middle" fontSize="22" fontWeight="600" fill="#173d52">{value(total)}</text></svg><ul>{chart.points.map((point, i) => <li key={point.label}><i style={{ background: "#" + (point.color ?? colors[i % colors.length]) }} /><span>{point.label}</span><strong>{point.missing ? "–" : value(point.value)}</strong></li>)}</ul></div>;
  }
  if (chart.type === "progress" || chart.type === "target") {
    return <TargetProgress chart={chart} />;
  }
  if (chart.type === "summary-table") {
    const total = chart.points.reduce((sum, point) => sum + point.value, 0);
    const rupiah = (number: number) => "Rp " + number.toLocaleString("id-ID", { maximumFractionDigits: 0 });
    return <div className={styles.summaryPreview}><p>Total tagihan bertanggal bayar ({count(chart.recordCount ?? 0)} tagihan)<strong>{rupiah(total)}</strong></p><table><thead><tr><th>Sublingkup</th><th>Porsi</th><th>Nilai PNBP</th></tr></thead><tbody>{chart.points.map(point => <tr key={point.label}><th scope="row">{point.label}</th><td>{count(total ? point.value / total * 100 : 0)}%</td><td>{rupiah(point.value)}</td></tr>)}</tbody></table></div>;
  }
  if (["pie", "line", "column", "grouped-column", "stacked-column", "heatmap", "bullet"].includes(chart.type)) return <MrbVisual overview compact={compact} exactCurrencyLabels={chart.exactCurrencyLabels} plot={{ id: "overview", title: chart.title, note: "", unit: chart.currency ? "IDR" : chart.percentage ? "% target" : chart.valueLabel, type: chart.type, categoryLabel: chart.groupLabel || chart.group, pointColors: chart.points.map(point => point.color), categories: chart.points.map(point => point.label), series: chart.series?.map(series => ({ ...series, values: series.values.map((value, i) => series.missing?.[i] ? null : value) })) ?? [{ label: chart.valueLabel, color: "056992", values: chart.points.map(point => point.missing ? null : point.value) }] }} />;
  return <Diagram chart={chart} />;
}

type OverviewResult = { chart?: Chart; total?: number; period?: AnalysisPeriodData; comments?: RecordRow[]; records?: RecordRow[]; metrics?: { label: string; value: number }[]; customerReview?: { priceKnown: number; priceMissing: number; unmappedProvince: number }; serviceTimingReview?: ServiceTimingReview; error?: string };
type OverviewScope = { page: AnalysisPage; lab: string; year: string; unifiedYear?: boolean; serviceContext?: Record<string, string> };

function TimingOverview({ options, ...scope }: OverviewScope & { options: AnalysisOption[] }) {
  const { page, lab, year, unifiedYear, serviceContext } = scope;
  const first = options[0];
  if (!first) return null;
  const source = unifiedYear ? directorAnalysisSource(first, lab, year) : analysisSource(first, lab, year);
  const params = new URLSearchParams({ projection: "timing-overview", ...analysisCohortContext(first.source, serviceContext) });
  for (const [key, value] of Object.entries(source)) {
    if (key !== "timing" && key !== "chartType" && key !== "group") params.set(key, String(value));
  }
  const query = serviceContext?.customerType ? "" : params.toString();
  return <TimingCards key={query} query={query} options={options} scope={scope} />;
}

function TimingCards({ query, options, scope }: { query: string; options: AnalysisOption[]; scope: OverviewScope }) {
  const [cards, setCards] = useState<Record<string, OverviewResult>>();
  const [error, setError] = useState<string>();
  useEffect(() => {
    if (!query) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => {
        const body = await response.json();
        if (!response.ok) throw new Error(body.error ?? "Diagram belum dapat dimuat.");
        if (!controller.signal.aborted) setCards(body);
      })
      .catch(cause => { if (!controller.signal.aborted) setError(cause.message); });
    return () => controller.abort();
  }, [query]);

  return options.map(option => {
    const card = cards?.[String(option.source.timing)];
    const preview = card ?? { error: error ?? (cards ? "Diagram belum dapat dimuat." : undefined) };
    return <OverviewChart key={option.id} {...scope} option={option} eager preview={preview} />;
  });
}

export function OverviewChart({ page, option, lab, year, eager = false, unifiedYear = false, serviceContext, preview }: OverviewScope & { option: AnalysisOption; eager?: boolean; preview?: OverviewResult }) {
  const router = useRouter();
  const root = useRef<HTMLElement>(null);
  const [ready, setReady] = useState(eager);
  const [loaded, setResult] = useState<OverviewResult>({});
  const result = preview ?? loaded;
  const shared = preview !== undefined;
  const customerSummary = page.slug === "customers" && lab === "massa" && ["customer-orders", "history-customer-relations"].includes(option.id);
  const comments = option.source.view === "survey" && option.source.metric === "comments";
  const comparisonRegister = option.preview === "comparison-register";
  const postponementRegister = option.preview === "postponement-register";
  const scores = option.source.metric === "scores";
  const scopeContext = analysisCohortContext(option.source, serviceContext);
  const source = certificateAnalysisSource(page, { ...(unifiedYear ? directorAnalysisSource(option, lab, year) : analysisSource(option, lab, year)), ...scopeContext });
  const unsupportedTimingContext = source.metric === "service-timing" && !!serviceContext?.customerType;
  const query = new URLSearchParams(Object.entries(source).map(([key, value]) => [key, String(value)]));
  query.set("group", String(source.group ?? option.group));
  query.set("pageSize", comments || comparisonRegister ? "100" : "5");
  const queryString = query.toString();
  const destination = new URL(unifiedYear ? directorDetailPath(page, option, lab, year) : analysisDetailPath(page, option, lab, year), "https://portal.invalid");
  for (const [key, value] of Object.entries(scopeContext || {})) destination.searchParams.set(key, value);
  if (unsupportedTimingContext && serviceContext?.customerType) destination.searchParams.set("customerType", serviceContext.customerType);
  const href = destination.pathname + destination.search;
  useEffect(() => {
    if (eager) return;
    // Scrolling to a link can bring another row of charts into the preload
    // margin just as we leave the page. Don't start those queries in transit.
    let timer: number | undefined;
    const observer = new IntersectionObserver(entries => {
      window.clearTimeout(timer);
      if (!entries[entries.length - 1]?.isIntersecting) return;
      timer = window.setTimeout(() => {
        observer.disconnect();
        setReady(true);
      }, 120);
    }, { rootMargin: "250px" });
    if (root.current) observer.observe(root.current);
    return () => { window.clearTimeout(timer); observer.disconnect(); };
  }, [eager]);
  useEffect(() => {
    if (!ready || shared || unsupportedTimingContext) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Diagram belum dapat dimuat."); return body; })
      .then(body => { if (!controller.signal.aborted) setResult({ chart: body.chart, total: body.total, period: body.period, customerReview: body.customerReview, serviceTimingReview: body.serviceTimingReview, ...(comments ? { comments: surveyFeedbackPreview<RecordRow>(body.records) } : {}), ...(comparisonRegister || postponementRegister ? { records: body.records } : {}), ...(scores || postponementRegister || customerSummary ? { metrics: body.metrics } : {}) }); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ error: cause.message }); });
    return () => controller.abort();
  }, [ready, shared, queryString, comments, comparisonRegister, postponementRegister, scores, customerSummary, unsupportedTimingContext]);
  const title = analysisPeriodTitle(option.overviewTitle ?? analysisChartTitle(page, option, lab), result.period, String(source.year ?? "0"));
  const maintenanceEstimates = option.source.view === "mrb" && option.source.metric === "maintenance-estimates";
  const chart = result.chart ? { ...result.chart, title, ...(option.source.metric === "service-timing" ? { recordUnit: "order" } : {}), maintenanceEstimates, exactCurrencyLabels: option.source.view === "mrb" && option.source.metric === "pnbp", ...(maintenanceEstimates ? { type: "bar" } : {}), ...(option.source.view === "mrb" && option.source.metric === "pnbp" ? { type: "grouped-column" } : {}), ...(option.source.view === "mrb" && option.source.metric === "papers" && option.group === "Kategori" ? { type: "heatmap" } : {}) } : undefined;
  const empty = !!chart && (result.total === 0 || !chart.points.length || !!result.serviceTimingReview && result.serviceTimingReview.valid === 0);
  const metric = !!chart && (singleValuePreview(chart) || incompletePeriodPreview(chart));
  const reason = option.source.view === "deadlines" && option.group === "Alasan";
  const heatmap = chart?.type === "heatmap" || option.source.chartType === "heatmap";
  const wideHeatmap = heatmap && (!chart || (chart.series?.length ?? 1) > 3 || chart.points.length > 8);
  const pnbpReporting = page.slug === "pnbp" && option.source.view === "mrb" && ["pnbp", "pnbp-monthly", "pnbp-quarterly"].includes(String(option.source.metric));
  const customerCertificates = page.slug === "customers" && lab === "massa" && source.metric === "customer-certificates";
  const customerOrders = page.slug === "customers" && lab === "massa" && source.metric === "customer-orders";
  const latestRecordDate = (source.metric === serviceCertificateMetric && option.id === "history-quarter-issued")
    || (source.metric === serviceRevisionMetric && option.id === "validated-revisi")
    || customerCertificates
    || customerOrders
    ? result.period?.lastDate
    : undefined;
  const wide = page.slug === "maintenance" || page.slug === "budget" || page.slug === "certificate-issued" && option.group === "Tahun" || pnbpReporting || customerOrders || scores || postponementRegister || comments || comparisonRegister || reason || ["bullet", "map"].includes(String(option.source.chartType)) || option.source.chartId === "mrq-province-map" || wideHeatmap;
  return <article ref={root} data-chart={option.id} data-visual-type={empty ? "empty" : comparisonRegister || postponementRegister ? "register" : comments ? "comments" : metric ? "metric" : chart?.type} className={styles.overviewCard + (wide ? " " + styles.wideCard : "") + (postponementRegister ? " " + styles.postponementCard : "") + (reason ? " " + styles.reasonCard : "") + (empty || metric ? " " + styles.compactCard : "")} aria-label={title} data-deferred={!ready && !unsupportedTimingContext || undefined} aria-busy={ready || unsupportedTimingContext ? !chart && !result.error && !unsupportedTimingContext : undefined}>
    <h3><Link href={href}>{title}</Link></h3>
    {latestRecordDate && <p className={styles.cardNote}>{source.metric === serviceRevisionMetric ? "Revisi" : customerOrders ? "Pendaftaran" : "Pengesahan"} terakhir tercatat · <time dateTime={latestRecordDate}>{new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(latestRecordDate + "T00:00:00Z"))}</time></p>}
    {source.value === "amount" && !!result.customerReview?.priceMissing && <p className={styles.cardNote}>Tagihan belum tercatat pada {count(result.customerReview.priceMissing)} sertifikat pembentuk.</p>}
    {source.metric === "customer-locations" && !!result.customerReview?.unmappedProvince && <p className={styles.cardNote}>{count(result.customerReview.unmappedProvince)} permohonan belum dapat dipetakan dari alamat.</p>}
    {result.metrics && <dl className={styles.insightMetrics}>{result.metrics.map(metric => <div key={metric.label}><dt>{metric.label}</dt><dd>{count(metric.value)}</dd></div>)}</dl>}
    {chart ? <DashboardChartPreview label={title} className={styles.overviewVisual} onOpen={() => { startPortalNavigation(href); router.push(href); }}>{empty ? <p className={styles.emptyPreview}>{result.serviceTimingReview?.requests ? "Belum ada pasangan tanggal valid yang dapat ditampilkan." : "Belum ada catatan sumber untuk pilihan ini."}</p> : comments ? <ul className={styles.feedbackList} aria-label="Cuplikan komentar pelanggan">{result.comments?.map(row => <li key={row.id}>
      <div><strong>{String(row.cells[1])}</strong><time dateTime={String(row.cells[0] ?? "")}>{row.cells[0] ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(String(row.cells[0]) + "T00:00:00Z")) : "Tanpa tanggal"}</time><span>{String(row.cells[2])}</span></div>
      <div><blockquote>{String(row.cells[3])}</blockquote><span className={styles.feedbackTopics}>{String(row.cells[4])}</span></div>
    </li>)}</ul> : comparisonRegister ? <ComparisonRegister records={result.records ?? []} /> : postponementRegister ? <PostponementRegister rows={result.records ?? []} total={result.total ?? 0} /> : <OverviewVisual chart={chart} />}</DashboardChartPreview> : <p className={styles.chartPlaceholder} role={result.error ? "alert" : ready ? "status" : undefined}>{result.error ?? (unsupportedTimingContext ? "Analisis durasi belum mendukung filter asal pelanggan ini." : ready ? "Memuat diagram…" : "Diagram dimuat saat terlihat.")}</p>}
    {result.serviceTimingReview && <p className={styles.cardNote} data-service-timing-review={String(source.timing)} data-timing-requests={result.serviceTimingReview.requests} data-timing-valid={result.serviceTimingReview.valid} data-timing-missing={result.serviceTimingReview.missing} data-timing-invalid={result.serviceTimingReview.invalid}>
      {count(result.serviceTimingReview.valid)} dari {count(result.serviceTimingReview.requests)} order memiliki pasangan tanggal valid; {count(result.serviceTimingReview.missing)} belum lengkap, {count(result.serviceTimingReview.invalid)} perlu diperiksa. {result.serviceTimingReview.yearBasis} · hari kalender.{source.timing === "target" ? " Persentase memakai target selesai tersimpan dan pengesahan yang dapat dibandingkan; bukan SLA resmi." : source.timing === "measurement" ? " Batang menghitung order dengan tanggal mulai–selesai yang valid." : " Tanggal kosong atau terbalik tidak dihitung sebagai durasi nol."}
    </p>}
    <Link href={href} className={styles.openDetail} aria-label={"Lihat data " + title}><Table2 size={15} aria-hidden="true" />{comments && result.total !== undefined ? `Lihat semua masukan (${count(result.total)} isian)` : comparisonRegister && result.total !== undefined ? `Lihat data ${count(result.total)} kegiatan` : "Lihat data"}<ArrowRight size={14} aria-hidden="true" /></Link>
  </article>;
}

export default function AnalysisOverview({ page, initialLab, initialYear = "2026", initialForm = "p19", initialSelection, unifiedYear = false, serviceContext, quickCustomerFilter = false, subscopeFilter = false, renderScopeFilters }: { page: AnalysisPage; initialLab: string; initialYear?: string; initialForm?: string; initialSelection?: string; unifiedYear?: boolean; serviceContext?: Record<string, string>; quickCustomerFilter?: boolean; subscopeFilter?: boolean; renderScopeFilters?: RenderScopeFilters }) {
  const router = useRouter(), params = useSearchParams();
  const scope = (page.charts[0]?.source.directorate ?? "mrb") as Directorate;
  const mrbLaboratories = laboratoriesFor(scope);
  const [lab, setLab] = useState(mrbLaboratories.some(item => item.field === initialLab) ? initialLab : "");
  const scoped = page.labEntry || page.labFilter || subscopeFilter;
  const focused = unifiedYear || ["satisfaction-score", "turnaround-time"].includes(page.slug) || page.slug === "certificate-accuracy" && lab === "massa" || !!page.periodYears;
  const years = page.periodYears ?? (page.charts[0] ? analysisYears(page.charts[0]) : []);
  const [year, setYear] = useState(unifiedYear ? directorYear(initialYear) : initialYear === "0" || years.includes(initialYear) ? initialYear : "2026");
  const [form, setForm] = useState(["p19", "p10", "p9"].includes(initialForm) ? initialForm : "p19");
  const allGroups = unifiedYear ? directorOverviewGroups(page, scoped ? lab : "", year, form) : analysisOverviewGroups(page, scoped ? lab : "", year, form);
  const hasSubscope = !!(serviceContext?.subscope || serviceContext?.measurement);
  const massaBacklog = page.slug === "backlog-rate" && lab === "massa";
  const backlogAvailable = massaBacklog && !serviceContext?.customerType;
  const available = allGroups.map(group => ({ ...group, charts: group.charts.filter(chart => (!hasSubscope || serviceSubscopeSupported(chart.source)) && (!serviceContext?.customerType || customerTypeSupported(chart.source))) })).filter(group => group.charts.length);
  const { user } = usePortalAccount();
  const area = "view." + page.section + "." + page.slug;
  const panels = user?.dashboard?.panels ?? {};
  const groupKey = (group: { label: string }) => group.label.toLowerCase().replace(/[^a-z0-9]+/g, "-") || "charts";
  const catalogue = available.map(group => ({
    id: groupKey(group), // Stable across the active year and scope filters.
    label: group.label,
    items: group.charts.map(chart => ({ id: chart.id, label: chart.overviewTitle || chart.title })),
  }));
  if (backlogAvailable) catalogue.push({
    id: "backlog-massa", label: "Backlog Massa · SPARTA",
    items: [{ id: backlogStatusOption.id, label: "Status pendaftaran" }, { id: backlogAgeOption.id, label: "Umur sejak daftar" }],
  });
  if (page.slug === "performance") catalogue.unshift({
    id: "indicators", label: "Indikator PK MRB", items: [{ id: "sources", label: "Indikator PK MRB" }],
  });
  const visibleSections = visibleGroups(catalogue, panels, area);
  const groups = available.map(group => ({ ...group, charts: arrange(group.charts, panels[area + "." + groupKey(group)], chart => chart.id) }));
  const scopedSources = page.charts.filter(chart => chart.overview === false && chart.source.metric !== "operations" && (!hasSubscope || serviceSubscopeSupported(chart.source)) && (!serviceContext?.customerType || customerTypeSupported(chart.source)));
  const partialScope = hasSubscope && !(page.slug === "operations" && lab === "massa") && page.charts.some(chart => !serviceSubscopeSupported(chart.source));
  const pairedGroups = visibleSections.length === 2 && groups.length === 2 && groups.every(group => group.charts.length === 1 && !["bullet", "heatmap", "map"].includes(String(group.charts[0].source.chartType)));
  const chooseLab = (field: string) => {
    setLab(field);
    const query = new URLSearchParams(params);
    for (const key of ["lab", "subscope", "measurement", "chart", "explore", "p", "page"]) query.delete(key);
    if (field) query.set("lab", field);
    if (focused) query.set("year", year);
    if (page.slug === "satisfaction-score") query.set("form", form);
    if (page.charts[0]?.source.directorate !== undefined) query.set("directorate", scope);
    router.replace(analysisPath(page) + (query.size ? "?" + query : ""), { scroll: false });
  };
  function chooseYear(value: string) {
    setYear(value);
    const query = new URLSearchParams(params);
    query.set("year", value);
    if (lab) query.set("lab", lab); else query.delete("lab");
    if (page.slug === "satisfaction-score") query.set("form", form);
    for (const key of ["p", "page", "explore"]) query.delete(key);
    router.replace(analysisPath(page) + "?" + query, { scroll: false });
  }
  function chooseForm(value: string) {
    setForm(value);
    const query = new URLSearchParams(params);
    query.set("year", year); query.set("form", value);
    if (lab) query.set("lab", lab); else query.delete("lab");
    for (const key of ["chart", "explore", "p", "page"]) query.delete(key);
    router.replace(analysisPath(page) + "?" + query, { scroll: false });
  }
  if (page.slug === "turnaround-time" && page.charts.some(option => option.preview === "postponement-register")) {
    const timing = page.charts.filter(option => option.source.metric === "service-timing");
    const monitoring = [
      ...(page.charts.some(option => option.source.metric === "service-standards") ? [{ id: "standards", label: "Tahap yang melewati target" }] : []),
      { id: "executors", label: "Pengunduran menurut pelaksana" },
    ];
    const sections = [
      { id: "monitoring", label: "Monitoring dan perubahan target", items: monitoring },
      { id: "timing", label: "Durasi dan target penyelesaian", items: timing.map(option => ({ id: option.id, label: option.title })) },
    ];
    const visible = visibleGroups(sections, panels, area);
    const display = (id: string) => visible.find(section => section.id === id)?.items.map(item => item.id) ?? [];
    const displayTiming = display("timing").flatMap(id => timing.filter(option => option.id === id));
    const durations = displayTiming.length ? <section className={styles.overviewGroup} aria-label="Durasi dan target penyelesaian"><h2>Durasi dan target penyelesaian</h2>
      <p className={styles.focusNote}>Mengikuti laboratorium, sublingkup, dan tahun yang dipilih. Pilihan pelaksana hanya berlaku pada riwayat perubahan target.</p>
      <div className={`${styles.overviewGrid} ${styles.smallGrid}`}><TimingOverview options={displayTiming} page={page} lab={lab} year={year} unifiedYear={unifiedYear} serviceContext={serviceContext} /></div>
    </section> : null;
    return <section className={styles.page} aria-label={page.label + " · " + scopeLabel(scope)}>
      <DashboardSettings groups={sections} area={area} />
      <TurnaroundOverview page={page} lab={lab} year={year} initialSelection={initialSelection} laboratories={mrbLaboratories} years={years} unifiedYear={unifiedYear} serviceContext={serviceContext} subscopeFilter={subscopeFilter} renderScopeFilters={renderScopeFilters} onScopeChange={(field, period) => { setLab(field); setYear(period); }}
        widgets={display("monitoring")} before={visible[0]?.id === "timing" ? durations : null} />
      {visible[0]?.id !== "timing" && durations}
    </section>;
  }
  if (page.slug === "maintenance") return <section className={styles.page} aria-label={"Ringkasan Maintenance · " + scopeLabel(scope)}><MaintenanceInsights page={page} year={year} onYearChange={setYear} unifiedYear={unifiedYear} /></section>;
  if (page.slug === "budget") return <section className={styles.page} aria-label={"Ringkasan Budget · " + scopeLabel(scope)}><BudgetInsights page={page} year={year} onYearChange={setYear} unifiedYear={unifiedYear} /></section>;
  return <section className={styles.page} aria-label={"Ringkasan " + page.label + " · " + scopeLabel(scope)}>
    <DashboardSettings groups={catalogue} area={area} />
    {page.pending ? <div className={styles.pending}><h2>Data belum tersedia</h2><p>{page.pending}</p></div> : <>
      {page.labEntry && serviceContext === undefined && <div className={styles.labPicker}><h2>Cakupan laboratorium</h2><div><button type="button" aria-pressed={!lab} onClick={() => chooseLab("")}><Layers3 size={20} aria-hidden="true" /><strong>Seluruh laboratorium · {scopeLabel(scope)}</strong><ArrowRight size={16} aria-hidden="true" /></button>{mrbLaboratories.map(item => <button type="button" key={item.field} aria-pressed={lab === item.field} onClick={() => chooseLab(item.field)}><Building2 size={20} aria-hidden="true" /><strong>{item.label}</strong><ArrowRight size={16} aria-hidden="true" /></button>)}</div><p className={styles.cohortLabel}>{lab ? "Ringkasan laboratorium " + mrbLaboratories.find(item => item.field === lab)?.label : "Ringkasan gabungan " + mrbLaboratories.length + " laboratorium · " + scopeLabel(scope)}</p></div>}
      <>
        {(page.labFilter && !subscopeFilter || page.periodYears && !unifiedYear) && <div className={styles.controls}>
          {page.labFilter && !subscopeFilter && <label>Laboratorium<select aria-label={"Laboratorium " + scopeLabel(scope)} value={lab} onChange={event => chooseLab(event.target.value)}><option value="">Semua laboratorium · {scopeLabel(scope)}</option>{mrbLaboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
          {quickCustomerFilter && <QuickCustomerFilter />}
          {focused && !unifiedYear && <label>Tahun<select aria-label="Tahun ringkasan" value={year} onChange={event => chooseYear(event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}
          {page.slug === "satisfaction-score" && <label>Pola isian<select aria-label="Pola isian survei" value={form} onChange={event => chooseForm(event.target.value)}><option value="p19">P1–P19</option><option value="p10">P1–P10</option><option value="p9">P1–P9</option></select></label>}
        </div>}
        {page.slug === "satisfaction-score" && <Link className={styles.back} href={`/services/feedback-followup?${new URLSearchParams({ year, ...(lab ? { lab } : {}) })}`}>Lihat tindak lanjut masukan layanan<ArrowRight size={14} aria-hidden="true" /></Link>}
        {page.related && <Link href={page.related.href} className={styles.back}>{page.related.label}<ArrowRight size={14} aria-hidden="true" /></Link>}
        {page.slug === "operations" && <OperationsSourceNote lab={lab} year={year} filtered={hasSubscope || !!serviceContext?.customerType} />}
        {isCertificatePage(page) && lab === "massa" && <aside className={styles.dataNote} aria-label="Sumber data sertifikat Massa">
          <p>Grafik menghitung nomor sertifikat unik menurut tanggal pengesahan di data layanan. Cek status order, termasuk tanggal yang belum tercatat, di <Link href={"/services/operations?" + new URLSearchParams({ year, lab })}>Operasional Massa</Link>.</p>
        </aside>}
        {page.slug === "certificate-accuracy" && lab === "massa" && <aside className={styles.dataNote} aria-label="Sumber data revisi Massa">
          <p>Grafik menghitung kejadian revisi menurut tanggal revisi. Satu sertifikat dapat memiliki beberapa revisi.</p>
        </aside>}
        {page.slug === "customers" && lab === "massa" && <aside className={styles.dataNote} aria-label="Sumber data pelanggan Massa">
          <p>Permohonan mengikuti tahun daftar; sertifikat mengikuti tahun pengesahan. Nama pemilik dikelompokkan per tahun. Tagihan kosong tetap belum tercatat.</p>
        </aside>}
        {partialScope && <p className={styles.cohortLabel}>Sublingkup mengikuti pemetaan layanan. Rekap dan aktivitas yang belum mendukung pemetaan ini tidak ditampilkan selama filter aktif.</p>}
        <div className={pairedGroups ? styles.pairedGroups : undefined}>{visibleSections.map(section => {
          if (section.id === "backlog-massa") return <BacklogMassaInsight key={section.id + year} widgets={section.items.map(item => item.id)} page={page} year={year} unifiedYear={unifiedYear} serviceContext={serviceContext} />;
          if (section.id === "indicators") return <div key={section.id} className={styles.pkTable}><h2>Indikator PK MRB</h2><table><thead><tr><th>Indikator</th><th>Status data</th><th>Rincian</th></tr></thead><tbody>{pkSources.map(([label, status, url]) => <tr key={label}><th scope="row">{label}</th><td>{status}</td><td><Link href={url}>Lihat data<ArrowRight size={14} aria-hidden="true" /></Link></td></tr>)}</tbody></table></div>;
          const group = groups.find(entry => groupKey(entry) === section.id);
          if (!group) return null;
          return <section className={styles.overviewGroup} key={group.label + group.year} aria-label={group.label}>{(backlogAvailable || groups.length > 1 || group.label !== page.label) && <h2>{backlogAvailable ? "Antrean layanan tersimpan" : group.label}</h2>}<div className={styles.overviewGrid + (group.charts.length <= 4 ? " " + styles.smallGrid : "") + (page.slug === "turnaround-time" ? " " + styles.timingGrid : "") + (group.charts.length === 1 ? " " + styles.singleGrid : "")}>{group.charts.map(option => <OverviewChart key={option.id + lab + group.year} page={page} option={option} lab={scoped ? lab : ""} year={group.year} unifiedYear={unifiedYear} serviceContext={serviceContext} />)}</div></section>;
        })}</div>
        {massaBacklog && !backlogAvailable && <p className={styles.focusNote}>Backlog Massa tersedia pada pilihan seluruh jenis pelanggan.</p>}
        {page.slug === "operations" && lab === "massa" && <details className={styles.sourceDetails}><summary>Rincian parameter kalibrasi</summary><div>{page.charts.filter(chart => chart.source.metric === "service-parameters").map(chart => <Link key={chart.id} href={withServiceContext(unifiedYear ? directorDetailPath(page,chart,lab,year) : analysisDetailPath(page,chart,lab,year),serviceContext)}>Parameter dan kaitan tarif sumber<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.slug === "customers" && lab === "massa" && <details className={styles.sourceDetails}><summary>Arsip rekap pelanggan dan ekspor sertifikat</summary><div>{page.charts.filter(chart => ["history", "sparta", "recap"].includes(String(chart.source.view))).map(chart => <Link key={chart.id} href={withServiceContext((unifiedYear ? directorDetailPath(page, chart, lab, year) : analysisDetailPath(page, chart, lab, year)) + "&customerArchive=1" + (chart.source.view === "recap" ? "&snapshot=july" : ""), serviceContext)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.slug === "satisfaction-score" && <details className={styles.sourceDetails}><summary>Rincian survei dan masukan pelanggan</summary><div>{page.charts.filter(chart => chart.overview === false && chart.source.metric !== "scores").map(chart => <Link key={chart.id} href={unifiedYear ? directorDetailPath(page, chart, lab, year, form) : analysisDetailPath(page, chart, lab, year, form)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.slug === "certificate-issued" && scopedSources.length > 0 && <details className={styles.sourceDetails}><summary>{lab === "massa" ? "Data pelaporan dan arsip ekspor 2026" : "Data pelaporan dan ekspor 2026"}</summary><div>{scopedSources.map(chart => <Link key={chart.id} href={withServiceContext(analysisDetailPath(page, chart, lab, chart.source.view === "mrb" ? "0" : "2026"), serviceContext)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
        {page.slug === "turnaround-time" && <details className={styles.sourceDetails}><summary>Rincian alasan dan indikator layanan lainnya</summary><div>{page.charts.filter(chart => chart.overview === false).map(chart => <Link key={chart.id} href={analysisDetailPath(page, chart, lab, year)}>{chart.title}<ArrowRight size={14} aria-hidden="true" /></Link>)}</div></details>}
      </>
    </>}
  </section>;
}
