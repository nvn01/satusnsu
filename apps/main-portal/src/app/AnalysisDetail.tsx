"use client";

import { useState } from "react";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { ArrowLeft } from "lucide-react";
import { type AnalysisPage, analysisChartTitle, analysisPath, analysisSource, analysisYears, analysisDetailPath, certificateAnalysisSource } from "../lib/analysis-pages";
import { laboratoriesFor, scopeLabel, type Directorate } from "../lib/executive-pages";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { hasPostponementSelection, postponementTableSelection, readPostponementSelection } from "../lib/postponement-selection";
import { readMaintenanceFilters } from "../lib/maintenance-insights";
import { readBudgetFilters } from "../lib/budget-insights";
import { directorAnalysisSource, directorDetailPath, directorYear } from "../lib/director-period";
import { serviceAnalysisContext, serviceSubscopeSupported, withServiceContext } from "../lib/service-subscopes";
import { analysisCohortContext, customerTypeContext, customerTypeSupported } from "../lib/customer-type";
import QuickCustomerFilter from "./QuickCustomerFilter";
import { serviceStandardCohort } from "../lib/service-standards";
import { backlogAgeOption, backlogAgeScope, backlogAgeScopes, backlogV2Metric } from "../lib/service-backlog";
import RecordTable from "./RecordTable";
import styles from "./analysis-detail.module.css";

export default function AnalysisDetail({ page, initial, unifiedYear = false, quickCustomerFilter = false, subscopeFilter = false }: { page: AnalysisPage; initial: { chart: string; lab: string; year: string; snapshot: string; explore?: string; cmc?: string }; unifiedYear?: boolean; quickCustomerFilter?: boolean; subscopeFilter?: boolean }) {
  const router = useRouter(), params = useSearchParams();
  const chart = page.charts.find(item => item.id === initial.chart)!;
  const scope = (chart.source.directorate ?? "mrb") as Directorate;
  const mrbLaboratories = laboratoriesFor(scope);
  const [lab, setLab] = useState(chart.fixedLab ?? (mrbLaboratories.some(item => item.field === initial.lab) ? initial.lab : ""));
  const [snapshot, setSnapshot] = useState(initial.snapshot);
  const years = analysisYears(chart);
  const year = unifiedYear ? directorYear(initial.year) : years.includes(initial.year) ? initial.year : "0";
  const [period, setPeriod] = useState<AnalysisPeriodData>();
  const context = page.labEntry || subscopeFilter ? serviceAnalysisContext(params) : quickCustomerFilter ? customerTypeContext(params) : {};
  const backlog = chart.source.metric === backlogV2Metric;
  const unsupportedContext = (context.subscope || context.measurement) && !serviceSubscopeSupported(chart.source)
    || context.customerType && !customerTypeSupported(chart.source)
    || page.slug === "certificate-accuracy" && chart.combinedOnly && lab
    || backlog && initial.lab !== "massa";
  const standards = chart.source.metric === "service-standards";
  const sharedStageHeading = unifiedYear && chart.id === "standards-delays";
  const cohort = chart.id === "standards-delays" && params.get("cohort") !== "pilot" ? "year" : serviceStandardCohort(params.get("cohort"));
  const delayView = params.get("delayView") || "late", lateStage = params.get("lateStage") || "";
  const backlogAge = chart.id === backlogAgeOption.id;
  const ageScope = backlogAgeScope(params.get("backlogScope"));
  const backlogPublication = backlog ? params.get("backlogPublication") : null;
  const source = certificateAnalysisSource(page, { ...(unifiedYear ? directorAnalysisSource(chart, lab, year, snapshot) : analysisSource(chart, lab, year, snapshot)), ...analysisCohortContext(chart.source, context), ...(standards ? { cohort } : {}),
    ...(chart.id === "standards-delays" ? { delayView, ...(lateStage ? { lateStage } : {}) } : {}),
    ...(backlogAge ? { backlogScope: ageScope } : {}), ...(backlogPublication ? { backlogPublication } : {}),
    ...(page.slug === "customers" && params.get("customerArchive") === "1" ? { customerArchive: "1" } : {}) });
  const title = analysisPeriodTitle(analysisChartTitle(page,chart,lab,source.customerArchive === "1"), period, String(source.year ?? "0"));
  const overviewQuery = new URLSearchParams();
  const selection = readPostponementSelection(page.slug === "turnaround-time" && chart.source.direction === "postponed" && lab === initial.lab ? initial.explore : "");
  if (unifiedYear || ["turnaround-time", "satisfaction-score"].includes(page.slug) || page.periodYears) overviewQuery.set("year", year);
  if (hasPostponementSelection(selection)) overviewQuery.set("explore", JSON.stringify(selection));
  if ((unifiedYear || page.labEntry || page.labFilter || subscopeFilter) && lab) overviewQuery.set("lab", lab);
  if (page.slug === "satisfaction-score") {
    const form = params.get("form");
    overviewQuery.set("form", form && ["p19", "p10", "p9"].includes(form) ? form : String(chart.source.form ?? "p19"));
  } else if (unifiedYear && params.get("form")) overviewQuery.set("form", params.get("form")!);
  if (unifiedYear && params.get("snapshot")) overviewQuery.set("snapshot", snapshot);
  if (standards) { overviewQuery.set("tat", "standards"); overviewQuery.set("cohort", cohort); }
  else if (params.get("tat")) overviewQuery.set("tat", params.get("tat")!);
  if (chart.source.directorate !== undefined) overviewQuery.set("directorate", scope);
  for (const [key, value] of Object.entries(context)) overviewQuery.set(key, value);
  const overview = analysisPath(page) + (overviewQuery.size ? "?" + overviewQuery : "");
  const controls = chart.labs || chart.fixedLab || chart.source.view === "recap";
  const phaseCharts = chart.source.metric === "service-stages" ? page.charts.filter(option => option.source.metric === "service-stages") : [];
  function updateScope(key: string, value: string) {
    setPeriod(undefined);
    if (key === "lab") setLab(value); else setSnapshot(value);
    const next = new URLSearchParams(params); next.set("chart",chart.id); next.set("year",year); if (value) next.set(key,value); else next.delete(key); next.delete("cmc"); next.delete("explore");
    if (key === "lab") { next.delete("subscope"); next.delete("measurement"); }
    router.replace(analysisPath(page)+"?"+next,{scroll:false});
  }
  if (unsupportedContext) return <section className={styles.page}><Link href={overview} className={styles.back}><ArrowLeft size={16} aria-hidden="true" />Ringkasan {page.label}</Link><p role="alert">Rincian ini belum mendukung pilihan cakupan. Pilih diagram lain pada ringkasan.</p></section>;
  return <section className={`${styles.page} ${standards ? styles.standardsPage : ""}`} aria-label={title + " · " + scopeLabel(scope)}>
    {!sharedStageHeading && <div className={styles.detailHeading}><Link href={overview} className={styles.back}><ArrowLeft size={16} aria-hidden="true" />Ringkasan {page.label}</Link><h2>{title}</h2></div>}
    {page.slug === "cmc" && <nav className={styles.controls} aria-label="Jenis data CMC">
      {page.charts.filter(option => !(context.subscope || context.measurement) || serviceSubscopeSupported(option.source)).map(option => <Link key={option.id} aria-current={option.id === chart.id ? "page" : undefined} href={withServiceContext(unifiedYear ? directorDetailPath(page,option,lab,year) : analysisDetailPath(page,option,lab,year), context)}>{option.id === "mrb-cmc-count" ? "Jumlah CMC" : option.id === "cmc-published" ? "ID terbit KCDB" : "Pengajuan"}</Link>)}
    </nav>}
    {controls && <div className={styles.controls}>
      {standards && <label>Cakupan data<select aria-label="Cakupan Standar Layanan" value={cohort} onChange={event => { const next = new URLSearchParams(params); next.set("cohort", event.target.value); router.replace(analysisPath(page) + "?" + next, { scroll: false }); }}><option value="pilot">Pilot terbaru</option><option value="year">Tahun terpilih</option></select></label>}
      {chart.id === "standards-delays" && <>
        <label>Tampilkan<select value={delayView} onChange={event => { const next = new URLSearchParams(params); next.set("delayView", event.target.value); router.replace(analysisPath(page) + "?" + next, { scroll: false }); }}><option value="late">Ada tahap terlambat</option><option value="all">Semua order</option><option value="final-late">Lewat target akhir</option><option value="missing">Monitoring belum lengkap</option></select></label>
        <label>Tahap terlambat<select value={lateStage} onChange={event => { const next = new URLSearchParams(params); if (event.target.value) next.set("lateStage", event.target.value); else next.delete("lateStage"); router.replace(analysisPath(page) + "?" + next, { scroll: false }); }}><option value="">Semua tahap</option>{["Respons pendaftaran", "Pelaksanaan kalibrasi", "Penyeliaan", "Kalab", "Direktur"].map((label, i) => <option key={label} value={i + 1}>{label}</option>)}</select></label>
      </>}
      {backlogAge && <label>Cakupan umur<select value={ageScope} onChange={event => {
        const next = new URLSearchParams(params);
        next.set("backlogScope", event.target.value);
        setPeriod(undefined);
        router.replace(analysisPath(page) + "?" + next, { scroll: false });
      }}>{backlogAgeScopes.map(option => <option key={option.key} value={option.key}>{option.label}</option>)}</select></label>}
      {!!phaseCharts.length && <label>Interval tanggal<select aria-label="Interval tanggal layanan" value={chart.id} onChange={event => { setPeriod(undefined); const next = new URLSearchParams(params); next.set("chart", event.target.value); next.delete("explore"); next.delete("p"); next.delete("page"); router.replace(analysisPath(page) + "?" + next, { scroll: false }); }}>{phaseCharts.map(option => <option key={option.id} value={option.id}>{option.title}</option>)}</select></label>}
      {chart.labs && !chart.fixedLab && !page.labEntry && !subscopeFilter && <label>Laboratorium<select aria-label={"Laboratorium " + scopeLabel(scope)} value={lab} onChange={event => updateScope("lab",event.target.value)}><option value="">Semua laboratorium · {scopeLabel(scope)}</option>{mrbLaboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
      {chart.fixedLab && <div className={styles.fixedLab}><span>Laboratorium</span><strong>{mrbLaboratories.find(item => item.field === chart.fixedLab)?.label}</strong></div>}
      {source.view === "recap" && <label>Snapshot<select aria-label="Snapshot data" value={snapshot} onChange={event => updateScope("snapshot",event.target.value)}><option value="july">Juli 2026 · sumber Rekap2</option><option value="latest">September 2026 · publikasi terbaru</option></select></label>}
      {quickCustomerFilter && <QuickCustomerFilter />}
    </div>}
    <RecordTable key={JSON.stringify([chart.id, source, chart.group])} source={source} initialGroup={String(source.group ?? chart.group)} initialSelection={page.slug === "turnaround-time" && chart.source.direction === "postponed" ? postponementTableSelection(selection) : page.slug === "maintenance" && chart.source.metric === "maintenance-estimates" ? { search: "", filters: readMaintenanceFilters(initial.explore), bounds: {}, range: { from: "", to: "" } } : page.slug === "budget" ? { search: "", filters: readBudgetFilters(initial.explore), bounds: {}, range: { from: "", to: "" } } : page.slug === "cmc" && initial.cmc ? { search:initial.cmc,filters:{},bounds:{},range:{from:"",to:""} } : undefined} description={analysisChartTitle(page,chart,lab,source.customerArchive === "1")} onPeriodChange={setPeriod} explorable />
  </section>;
}
