"use client";
import { apiFetch } from "../lib/portal-api";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import RecordTable from "./RecordTable";
import DashboardChartPreview from "./DashboardChartPreview";
import styles from "./validated-activities.module.css";
import { useAnalysisShortcut } from "../lib/use-analysis-shortcut";

type Chart = {
  kind: string; label: string; count: number; quarterly: number[];
  people?: { name: string; count: number; quarterly: number[] }[];
  sourceRows: number; linkedRows: number; ambiguous: number; unmatched: number; outsideScope: number; undated: number;
  certificates?: number; authorizationYears?: Record<string, number>;
};
type Summary = {
  year: number; through: string; field: string; unit: string; fields: string[];
  source: { sha256: string; file: string; asOf: string; certificateRows: number };
  charts: Chart[];
};
type Selection = { chart: Chart; quarter: number };

const quarters = ["TW I", "TW II", "TW III", "TW IV"];
const cardAccents: Record<string, string> = {
  pelaksana: "#056992",
  penyelia: "#4f86a6",
  target_selesai: "#dc5b41",
  target_terima: "#e09132",
  revisi: "#7da0b6",
  tagihan: "#119cd9",
};
const fallbackAccents = ["#056992", "#4f86a6", "#dc5b41", "#e09132", "#7da0b6", "#119cd9"];
const number = (value: number) => value.toLocaleString("id-ID");
const display = (value: string) => value ? value.replaceAll("&", " & ").toUpperCase() : "Semua bidang";

export default function ValidatedActivities() {
  const shortcut = useAnalysisShortcut();
  const [field, setField] = useState("");
  const [through, setThrough] = useState("");
  const [summary, setSummary] = useState<Summary | null>(null);
  const [summaryError, setSummaryError] = useState("");
  const [selection, setSelection] = useState<Selection | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    const params = new URLSearchParams({ directorate: "mrb" });
    if (field) params.set("field", field);
    if (through) params.set("through", through);
    apiFetch(`/api/analytics/service-activity?${params}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error("unavailable"); setSummary(await response.json()); setSummaryError(""); })
      .catch(error => { if (error.name !== "AbortError") setSummaryError("Analisis aktivitas belum dapat dimuat."); });
    return () => controller.abort();
  }, [field, through]);

  const close = useCallback(() => setSelection(null), []);
  useEffect(() => {
    if (!selection) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") close(); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [selection, close]);

  function open(chart: Chart, quarter = 0) {
    if (shortcut({ view: "validated", kind: chart.kind, field })) return;
    setSelection({ chart, quarter });
  }

  if (summaryError) return <p role="alert" className={styles.message}>{summaryError}</p>;
  if (!summary) return <p className={styles.message}>Memuat analisis aktivitas…</p>;
  const maxThrough = summary.source.asOf.slice(0, 10);

  return <section className={styles.section} aria-labelledby="validated-title">
    <div className={styles.heading}>
      <div><span>AKTIVITAS LAYANAN · SPARTA</span><h2 id="validated-title">Pelaksana, penyelia, target & revisi</h2></div>
      <div className={styles.filters}>
        <label>Bidang <select value={field} onChange={event => { setField(event.target.value); setSummary(null); setSummaryError(""); close(); }}><option value="">Semua bidang</option>{(summary.fields ?? []).map(value => <option key={value} value={value}>{display(value)}</option>)}</select></label>
        <label>Cutoff <input type="date" min="2026-01-01" max={maxThrough} value={through || summary.through} onChange={event => { setThrough(event.target.value); setSummary(null); setSummaryError(""); close(); }} /></label>
      </div>
    </div>
    <div className={styles.grid}>{summary.charts.map((chart, cardIdx) => {
      const max = Math.max(...chart.quarterly, 1);
      const accent = cardAccents[chart.kind] ?? fallbackAccents[cardIdx % fallbackAccents.length];
      return <article className={styles.card} key={chart.kind}>
        <button type="button" className={styles.cardTitle} onClick={() => open(chart)}><span>{chart.label}</span><b aria-hidden="true">↗</b></button>
        <strong>{number(chart.count)}</strong><small>kejadian bertanggal sampai {summary.through}</small>
        {chart.kind === "revisi" && typeof chart.certificates === "number" && <small>{number(chart.certificates)} nomor sertifikat unik · pengesahan asal {Object.entries(chart.authorizationYears || {}).sort(([a], [b]) => a.localeCompare(b)).map(([year, count]) => `${year === "unknown" ? "belum diketahui" : year}: ${number(count)}`).join(" · ") || "belum tersedia"}</small>}
        <DashboardChartPreview className={styles.bars} label={`${chart.label} menurut triwulan`} onOpen={() => open(chart)}>{chart.quarterly.map((count, index) => <button type="button" key={quarters[index]} onClick={() => open(chart)} aria-label={`${chart.label} ${quarters[index]}: ${number(count)} catatan`} title={`${quarters[index]}: ${number(count)}`}><span className={styles.barTrack}><i style={{ height: `${count / max * 100}%`, background: accent }} /></span><span>{quarters[index]}</span><b>{number(count)}</b></button>)}</DashboardChartPreview>
      </article>;
    })}</div>

    {selection && typeof document !== "undefined" ? createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-labelledby="validated-detail-title">
      <div className={styles.modalHeader}><div><small>BARIS PEMBENTUK · {summary.through}</small><h2 id="validated-detail-title">{selection.chart.label}{selection.quarter ? ` · ${quarters[selection.quarter - 1]}` : " · 2026"}</h2></div><button type="button" onClick={close} aria-label="Tutup rincian">×</button></div>
      <div className={styles.modalBody}><RecordTable key={`${selection.chart.kind}:${selection.quarter}:${summary.field}:${summary.through}`} source={{ view: "validated", chartId: "validated-quarters", kind: selection.chart.kind, quarter: selection.quarter, field: summary.field, through: summary.through }} description={selection.chart.kind === "revisi" ? "Satu baris per aktivitas revisi menurut tanggal kejadian. Tanggal/tahun pengesahan sertifikat asal tetap terpisah, termasuk tahun sebelumnya dan yang belum diketahui. Revisi bukan otomatis kesalahan laboratorium." : "Baris pembentuk aktivitas yang sudah terhubung ke sertifikat tervalidasi. Nama dan alasan mengikuti teks sumber."} badge={selection.quarter ? quarters[selection.quarter - 1] : "Seluruh triwulan"} initialGroup="Triwulan" /></div>
    </div>, document.body) : null}
  </section>;
}
