"use client";

import { useState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { type AnalysisPage, analysisPath, analysisSource, mrbLaboratories } from "../lib/analysis-pages";
import RecordTable from "./RecordTable";
import styles from "./analysis-detail.module.css";

export default function AnalysisDetail({ page, initial }: { page: AnalysisPage; initial: { chart: string; lab: string; year: string; snapshot: string } }) {
  const chart = page.charts.find(item => item.id === initial.chart)!;
  const [lab, setLab] = useState(chart.fixedLab ?? (mrbLaboratories.some(item => item.field === initial.lab) ? initial.lab : ""));
  const years = Array.from({ length: chart.source.metric === "pnbp" && chart.source.view === "mrb" ? 8 : chart.source.view === "services" ? 10 : chart.source.view === "recap" ? 6 : 7 }, (_, i) => String(chart.source.metric === "pnbp" && chart.source.view === "mrb" ? 2029 - i : 2026 - i));
  const [year, setYear] = useState(years.includes(initial.year) || initial.year === "0" && chart.source.view !== "recap" ? initial.year : String(chart.source.year ?? 0));
  const [snapshot, setSnapshot] = useState(initial.snapshot);
  const source = analysisSource(chart, lab, year, snapshot);
  const overview = analysisPath(page) + (page.labEntry && lab ? "?" + new URLSearchParams({ lab }) : "");
  const controls = chart.labs || chart.fixedLab || chart.years || chart.source.view === "recap";
  return <section className={styles.page} aria-label={chart.title + " · MRB"}>
    <div className={styles.detailHeading}><Link href={overview} className={styles.back}><ArrowLeft size={16} aria-hidden="true" />Ringkasan {page.label}</Link><h2>{chart.title}</h2></div>
    {controls && <div className={styles.controls}>
      {chart.labs && !chart.fixedLab && <label>Laboratorium<select aria-label="Laboratorium MRB" value={lab} onChange={event => setLab(event.target.value)}><option value="">Semua laboratorium MRB</option>{mrbLaboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
      {chart.fixedLab && <div className={styles.fixedLab}><span>Laboratorium</span><strong>{mrbLaboratories.find(item => item.field === chart.fixedLab)?.label}</strong></div>}
      {chart.years && <label>Tahun<select aria-label="Tahun data" value={year} onChange={event => setYear(event.target.value)}>{chart.source.view !== "recap" && <option value="0">Semua tahun sumber</option>}{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}
      {chart.source.view === "recap" && <label>Snapshot<select aria-label="Snapshot data" value={snapshot} onChange={event => setSnapshot(event.target.value)}><option value="july">Juli 2026 · sumber Rekap2</option><option value="latest">September 2026 · publikasi terbaru</option></select></label>}
    </div>}
    {page.note && <details className={styles.dataNote}><summary>Catatan data</summary><p>{page.note}</p></details>}
    {chart.source.view === "activities" && <p className={styles.note}>Hanya catatan yang dapat dikaitkan ke laboratorium MRB ikut dihitung. Angka nol belum membuktikan tidak ada kegiatan; catatan tanpa kaitan lab belum tercakup.</p>}
    <RecordTable key={JSON.stringify([chart.id, source, chart.group])} source={source} initialGroup={chart.group} description={chart.title} explorable />
  </section>;
}
