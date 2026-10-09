"use client";

import { useState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { type AnalysisPage, analysisPath, analysisSource, analysisYears } from "../lib/analysis-pages";
import { laboratoriesFor, scopeLabel, type Directorate } from "../lib/executive-pages";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import RecordTable from "./RecordTable";
import styles from "./analysis-detail.module.css";

export default function AnalysisDetail({ page, initial }: { page: AnalysisPage; initial: { chart: string; lab: string; year: string; snapshot: string } }) {
  const chart = page.charts.find(item => item.id === initial.chart)!;
  const scope = (chart.source.directorate ?? "mrb") as Directorate;
  const mrbLaboratories = laboratoriesFor(scope);
  const [lab, setLab] = useState(chart.fixedLab ?? (mrbLaboratories.some(item => item.field === initial.lab) ? initial.lab : ""));
  const [snapshot, setSnapshot] = useState(initial.snapshot);
  const years = analysisYears(chart);
  const [year, setYear] = useState(years.includes(initial.year) ? initial.year : "0");
  const [period, setPeriod] = useState<AnalysisPeriodData>();
  const source = analysisSource(chart, lab, year, snapshot);
  const title = analysisPeriodTitle(chart.title, period, String(source.year ?? "0"));
  const overviewQuery = new URLSearchParams();
  if ((page.labEntry || page.labFilter) && lab) overviewQuery.set("lab", lab);
  if (chart.source.directorate !== undefined) overviewQuery.set("directorate", scope);
  if (chart.years && year !== "0") overviewQuery.set("year", year);
  const overview = analysisPath(page) + (overviewQuery.size ? "?" + overviewQuery : "");
  const controls = chart.labs || chart.fixedLab || chart.years || chart.source.view === "recap";
  return <section className={styles.page} aria-label={title + " · " + scopeLabel(scope)}>
    <div className={styles.detailHeading}><Link href={overview} className={styles.back}><ArrowLeft size={16} aria-hidden="true" />Ringkasan {page.label}</Link><h2>{title}</h2></div>
    {controls && <div className={styles.controls}>
      {chart.labs && !chart.fixedLab && <label>Laboratorium<select aria-label={"Laboratorium " + scopeLabel(scope)} value={lab} onChange={event => { setPeriod(undefined); setLab(event.target.value); }}><option value="">Semua laboratorium · {scopeLabel(scope)}</option>{mrbLaboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
      {chart.fixedLab && <div className={styles.fixedLab}><span>Laboratorium</span><strong>{mrbLaboratories.find(item => item.field === chart.fixedLab)?.label}</strong></div>}
      {chart.years && <label>Periode analisis<select aria-label="Periode analisis" value={year} onChange={event => { setPeriod(undefined); setYear(event.target.value); }}><option value="0">Seluruh tahun yang tersedia</option>{years.map(item => <option key={item} value={item}>Rekap {item}{item === "2026" ? " · periode berjalan" : ""}</option>)}</select></label>}
      {chart.source.view === "recap" && <label>Snapshot<select aria-label="Snapshot data" value={snapshot} onChange={event => { setPeriod(undefined); setSnapshot(event.target.value); }}><option value="july">Juli 2026 · sumber Rekap2</option><option value="latest">September 2026 · publikasi terbaru</option></select></label>}
    </div>}
    <RecordTable key={JSON.stringify([chart.id, source, chart.group])} source={source} initialGroup={chart.group} description={chart.title} onPeriodChange={setPeriod} explorable />
  </section>;
}
