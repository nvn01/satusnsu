"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { analysisPath, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import type { ServiceStageReview, ServicePhaseSummary } from "../lib/service-stages";
import { insightNumber as count } from "../lib/postponement-insights";
import PostponementExplorer from "./PostponementExplorer";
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
  const total = review?.phases.find(phase => phase.code === "lab-total");
  const groups = [
    { label: "Penerimaan, pengukuran dan laporan", codes: ["receipt", "function-check", "measurement-start", "measurement", "report"] },
    { label: "Verifikasi dan pengesahan", codes: ["verification", "approval", "authorization"] },
    { label: "Pengambilan alat", codes: ["ready", "collection"] },
  ];
  function phaseRows(phases: ServicePhaseSummary[]) {
    const maximum = Math.max(1, ...phases.map(phase => phase.medianDays ?? 0));
    return <div className={styles.rows}>{phases.map(phase => <Link key={phase.code} href={detail(phase.code)} className={styles.row} aria-label={`${phase.label}: ${phase.medianDays === null ? "durasi belum tersedia" : count(phase.medianDays) + " hari kalender"}; ${count(phase.valid)} pasangan tanggal valid. Lihat data`}>
      <span>{phase.label}</span><div className={styles.plot} aria-hidden="true"><i style={{ width: `${(phase.medianDays ?? 0) / maximum * 100}%` }} /></div><strong>{phase.medianDays === null ? "—" : count(phase.medianDays)}</strong><small>{count(phase.valid)} pasangan</small>
    </Link>)}</div>;
  }
  return <section aria-label="Turnaround Time berdasarkan parameter SPARTA" className={styles.page}>
    {!unifiedYear && <h1>Turnaround Time</h1>}
    <div className={styles.tabs} role="group" aria-label="Jenis analisis waktu layanan"><button type="button" aria-pressed={mode === "stages"} onClick={() => navigate("stages")}>Durasi tahapan</button><button type="button" aria-pressed={mode === "targets"} onClick={() => navigate("targets")}>Perubahan target</button></div>
    {mode === "targets" ? <>{!unifiedYear && <div className={styles.filters}><label>Tahun kejadian<select aria-label="Tahun perubahan target" value={year} onChange={event => navigate(mode, lab, event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label></div>}<PostponementExplorer {...props} unifiedYear /></> : <>
      <div className={styles.filters}>{!unifiedYear && <label>Tahun pendaftaran<select aria-label="Tahun pendaftaran tahapan" value={year} onChange={event => navigate(mode, lab, event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}<label>Laboratorium<select aria-label="Laboratorium durasi tahapan" value={lab} onChange={event => navigate(mode, event.target.value)}><option value="">Seluruh laboratorium</option>{laboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label><span>Permohonan terdaftar · {year === "0" ? "semua tahun" : year}</span></div>
      {current?.error && <p role="alert">{current.error}</p>}
      {!review && !current?.error && <p role="status">Memuat tanggal tahapan SPARTA…</p>}
      {review && <>
        <div className={styles.metrics}><div><span>Permohonan alat</span><strong>{count(review.requests)}</strong></div><div><span>Median penerimaan lab → pengesahan</span><strong>{total?.medianDays == null ? "—" : count(total.medianDays)}<small> hari kalender</small></strong></div><div><span>Pasangan tanggal total yang valid</span><strong>{count(total?.valid ?? 0)}</strong><Link href={detail("lab-total")}>Lihat data</Link></div></div>
        <div className={styles.grid}>{groups.map(group => <article key={group.label} className={styles.card}><h2>{group.label}</h2><div className={styles.columns}><span>Interval tanggal SPARTA</span><span>Median hari kalender</span></div>{phaseRows(review.phases.filter(phase => group.codes.includes(phase.code)))}</article>)}</div>
      </>}
    </>}
  </section>;
}
