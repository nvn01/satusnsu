"use client";
import { apiFetch } from "../lib/portal-api";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import RecordTable from "./RecordTable";
import DashboardChartPreview from "./DashboardChartPreview";
import DashboardSection from "./DashboardSection";
import { useDashboardReady } from "./DashboardContent";
import styles from "./certificate-history.module.css";
import { useAnalysisShortcut } from "../lib/use-analysis-shortcut";
import { chartInsight } from "../lib/chart-insight";
import { InsightHeading } from "./ChartInsight";

type Year = { year: number; total: number; mrb: number; tk: number; massa: number; external: number; internal: number; interlab: number };
const format = (value: number) => value.toLocaleString("id-ID");
const relationShades = ["rgba(17, 156, 217, 0.28)", "rgba(17, 156, 217, 0.16)", "rgba(17, 156, 217, 0.08)"];

export default function CertificateHistory() {
  const shortcut = useAnalysisShortcut();
  const [years, setYears] = useState<Year[] | null>(null);
  const [isOpen, setIsOpen] = useState(false);
  const [error, setError] = useState("");
  useDashboardReady("history", !!years || !!error);
  useEffect(() => {
    apiFetch("/api/certificates/history?directorate=mrb", { cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error(); setYears((await response.json()).years); })
      .catch(() => setError("Riwayat sertifikat belum tersedia."));
  }, []);
  useEffect(() => {
    if (!isOpen) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") setIsOpen(false); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [isOpen]);
  if (error) return <p className={styles.message}>{error}</p>;
  if (!years) return <p className={styles.message}>Memuat riwayat sertifikat…</p>;
  const max = Math.max(...years.map(item => item.total), 1);
  const total = years.reduce((sum, item) => sum + item.total, 0);
  const external = years.reduce((sum, item) => sum + item.external, 0);
  const internal = years.reduce((sum, item) => sum + item.internal, 0);
  const interlab = years.reduce((sum, item) => sum + item.interlab, 0);
  const insight = chartInsight({ title: "Sertifikat menurut tahun", group: "Tahun", type: "column", valueLabel: "sertifikat", points: years.map(item => ({ label: String(item.year), value: item.total })) });
  function open() { if (!shortcut({ view: "history", chartId: "history-year", year: 0 })) setIsOpen(true); }
  return <DashboardSection title="Riwayat sertifikat">
    <div className={styles.section}>
    <div className={styles.heading}><InsightHeading title="Perkembangan 2020–2026" insight={insight} /><strong>{format(total)}<small> sertifikat</small></strong></div>
    <div className={styles.layout}>
      <DashboardChartPreview className={styles.chart} label="Sertifikat menurut tahun" onOpen={open}>
        {years.map(item => (
          <button key={item.year} type="button" onClick={open} aria-label={`Lihat data sertifikat menurut tahun · ${item.year}: ${format(item.total)}`}>
            <span><strong style={{ bottom: `calc(${item.total / max * 100}% + 4px)` }}>{format(item.total)}</strong><i style={{ height: `${item.total / max * 100}%` }} /></span><small>{item.year}</small>
          </button>
        ))}
      </DashboardChartPreview>
      <div className={styles.side}>
        {insight && <div className={styles.finding}><strong>Inti temuan</strong><p>{insight.detail}</p><p>Tahun 2026 masih berjalan. Bandingkan periode yang setara sebelum menilai perubahan tahunan.</p></div>}
        <div className={styles.sideHeader}><span>Jenis pelanggan</span><span>Jumlah</span></div>
        <p><span>Eksternal</span><strong style={{ background: relationShades[0] }}>{format(external)}</strong></p>
        <p><span>Internal laboratorium</span><strong style={{ background: relationShades[1] }}>{format(internal)}</strong></p>
        <p><span>Antarlaboratorium</span><strong style={{ background: relationShades[2] }}>{format(interlab)}</strong></p>
      </div>
    </div>
    </div>
    {isOpen && createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-label="Sertifikat menurut tahun">
      <header><div><small>RINCIAN SERTIFIKAT</small><h2>Sertifikat menurut tahun</h2></div><button type="button" onClick={() => setIsOpen(false)} aria-label="Tutup">×</button></header>
      <div className={styles.dialogBody}><RecordTable source={{ view: "history", chartId: "history-year", year: 0 }} description="Baris sertifikat tervalidasi yang membentuk riwayat seluruh tahun." badge="Seluruh tahun" initialGroup="Tahun" /></div>
    </div>, document.body)}
  </DashboardSection>;
}
