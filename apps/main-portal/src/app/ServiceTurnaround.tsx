"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { analysisPath, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import type { ServiceStageReview, ServicePhaseSummary } from "../lib/service-stages";
import { insightNumber as count } from "../lib/postponement-insights";
import PostponementExplorer from "./PostponementExplorer";
import InsightWidget from "./InsightWidget";
import ServiceTimingWidget, { TimingBars } from "./ServiceTimingWidget";
import { analysisPeriodTitle } from "../lib/analysis-period";
import shared from "./analysis-detail.module.css";
import styles from "./service-turnaround.module.css";

type Props = { page: AnalysisPage; scope: string; lab: string; year: string; initialSelection?: string; laboratories: readonly { field: string; label: string }[]; years: string[]; unifiedYear: boolean; onScopeChange: (lab: string, year: string) => void };

export default function ServiceTurnaround(props: Props) {
  const { page, scope, lab, year, laboratories, years, unifiedYear, onScopeChange } = props;
  const router = useRouter(), params = useSearchParams();
  const [mode, setMode] = useState(params.get("timing") === "targets" || !!props.initialSelection ? "targets" : "stages");
  const [result, setResult] = useState<{ key: string; review?: ServiceStageReview; error?: string }>();
  const query = new URLSearchParams({ view: "services", metric: "service-stages", year, directorate: scope, pageSize: "5", ...(lab ? { field: lab } : {}) });
  const key = query.toString(), current = result?.key === key ? result : undefined, review = current?.review;
  useEffect(() => {
    if (mode !== "stages") return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + key, { signal: controller.signal, cache: "no-store" })
      .then(async response => { const data = await response.json(); if (!response.ok || !data.serviceStageReview) throw new Error(data.error || "Durasi tahapan belum dapat dimuat"); return data; })
      .then(data => { if (!controller.signal.aborted) setResult({ key, review: data.serviceStageReview }); })
      .catch(error => { if (!controller.signal.aborted) setResult({ key, error: error instanceof Error ? error.message : "Durasi tahapan belum dapat dimuat" }); });
    return () => controller.abort();
  }, [key, mode]);

  function navigate(nextMode: string, field = lab, period = year) {
    setMode(nextMode); onScopeChange(field, period);
    const next = new URLSearchParams({ year: period, ...(field ? { lab: field } : {}), ...(scope ? { directorate: scope } : {}), ...(nextMode === "targets" ? { timing: "targets" } : {}) });
    router.replace(analysisPath(page) + "?" + next, { scroll: false });
  }
  function detail(code: string) {
    const next = new URLSearchParams({ chart: "stage-" + code, year, ...(lab ? { lab } : {}), ...(scope ? { directorate: scope } : {}) });
    return analysisPath(page) + "?" + next;
  }
  const delayedCharts = page.charts.filter(option => option.source.view === "delays" && ["Bidang", "Lama Keterlambatan", "Bulan"].includes(option.group));
  const groups = [
    { label: "Median penerimaan dan pengukuran", codes: ["lab-total", "receipt", "function-check", "measurement-start", "measurement"] },
    { label: "Median laporan dan pengesahan", codes: ["report", "verification", "approval", "authorization"] },
    { label: "Median pengambilan alat", codes: ["ready", "collection"] },
  ];
  function phaseChart(phases: ServicePhaseSummary[], title: string) {
    return <><div className={styles.unit}>Hari kalender</div><TimingBars chart={{ title, group: "Interval tanggal", groupLabel: "Interval tanggal", valueLabel: "Hari kalender", type: "bar", currency: false, points: phases.map(phase => ({ label: phase.label, value: phase.medianDays ?? 0, missing: phase.medianDays === null })) }} labelLink={label => { const phase = phases.find(item => item.label === label)!; return <Link href={detail(phase.code)} title={`${phase.from} → ${phase.to} · ${count(phase.valid)} pasangan valid`}>{phase.label}</Link>; }} /></>;
  }
  return <section aria-label="Turnaround Time berdasarkan parameter SPARTA" className={styles.page}>
    {!unifiedYear && <h1>Turnaround Time</h1>}
    <div className={styles.tabs} role="group" aria-label="Jenis analisis waktu layanan"><button type="button" aria-pressed={mode === "stages"} onClick={() => navigate("stages")}>Ringkasan waktu</button><button type="button" aria-pressed={mode === "targets"} onClick={() => navigate("targets")}>Perubahan target</button></div>
    {mode === "targets" ? <>{!unifiedYear && <div className={styles.filters}><label>Tahun kejadian<select aria-label="Tahun perubahan target" value={year} onChange={event => navigate(mode, lab, event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label></div>}<PostponementExplorer {...props} unifiedYear /></> : <>
      <div className={styles.filters}>{!unifiedYear && <label>Tahun pendaftaran<select aria-label="Tahun pendaftaran tahapan" value={year} onChange={event => navigate(mode, lab, event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}<label>Laboratorium<select aria-label="Laboratorium durasi tahapan" value={lab} onChange={event => navigate(mode, event.target.value)}><option value="">Seluruh laboratorium</option>{laboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label><span>Permohonan terdaftar · {year === "0" ? "semua tahun" : year}</span></div>
      <section className={styles.section} aria-label="Pengesahan melewati target terakhir"><h2>Pengesahan melewati target terakhir</h2><div className={shared.overviewGrid + " " + styles.grid}>{delayedCharts.map(option => <ServiceTimingWidget key={option.id} page={page} option={option} lab={lab} year={year} unifiedYear={unifiedYear} />)}</div></section>
      <section className={styles.section} aria-label="Durasi tahapan layanan"><h2>Durasi tahapan · permohonan terdaftar {year === "0" ? "semua tahun" : year}</h2>
      {current?.error && <p role="alert">{current.error}</p>}
      {!review && !current?.error && <p role="status">Memuat tanggal tahapan SPARTA…</p>}
      {review && <>
        <div className={shared.overviewGrid + " " + styles.grid}>{groups.map(group => { const title = analysisPeriodTitle(group.label, undefined, year); return <InsightWidget key={group.label} title={title} href={detail(group.codes[0])} chart={"timing-" + group.codes[0]} interactive>{phaseChart(review.phases.filter(phase => group.codes.includes(phase.code)), title)}</InsightWidget>; })}</div>
      </>}
      </section>
    </>}
  </section>;
}
