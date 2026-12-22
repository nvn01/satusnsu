"use client";
import { usePortalResource } from "../lib/use-portal-resource";
import { certificateHistory } from "../lib/portal-entry";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { Table2 } from "lucide-react";
import { RecordTable } from "./RecordTools";
import DashboardChartPreview from "./DashboardChartPreview";
import { WidgetTile } from "./DashboardSettings";
import DashboardSection from "./DashboardSection";
import MrbVisual from "./MrbVisual";
import styles from "./certificate-history.module.css";
import { useAnalysisShortcut } from "./use-analysis-shortcut";

type Year = { year: number; total: number; mrb: number; tk: number; massa: number; external: number; internal: number; interlab: number };
const format = (value: number) => value.toLocaleString("id-ID");

export default function CertificateHistory({ widgets }: { widgets: string[] }) {
  const shortcut = useAnalysisShortcut();
  const { data, error } = usePortalResource<{ years: Year[] }>(certificateHistory, 0, "Riwayat sertifikat belum tersedia.");
  const years = data?.years;
  const [isOpen, setIsOpen] = useState(false);
  useEffect(() => {
    if (!isOpen) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") setIsOpen(false); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [isOpen]);
  if (error) return <p className={styles.message}>{error}</p>;
  if (!years) return <p className={styles.message}>Memuat riwayat sertifikat…</p>;
  const total = years.reduce((sum, item) => sum + item.total, 0);
  const external = years.reduce((sum, item) => sum + item.external, 0);
  const internal = years.reduce((sum, item) => sum + item.internal, 0);
  const interlab = years.reduce((sum, item) => sum + item.interlab, 0);
  function open() { if (!shortcut({ view: "history", chartId: "history-year", year: 0 })) setIsOpen(true); }
  return <DashboardSection title="Riwayat sertifikat">
    <div className={styles.layout}>
      {widgets.map(id => <WidgetTile key={id} id={id}>
        <article className={styles.section} data-chart={id} data-visual-type={id === "history-year" ? "line" : "metric"}>
          <h3>{id === "history-year" ? "Sertifikat menurut tahun" : "Sertifikat menurut jenis pelanggan"}</h3>
          {!years.length ? <p className={styles.message}>Riwayat sertifikat belum tersedia.</p> : id === "history-year" ?
            <DashboardChartPreview className={styles.trend} label="Sertifikat menurut tahun" kind="line" onOpen={open}>
              <MrbVisual overview plot={{ id, title: "Sertifikat menurut tahun", type: "line", note: "2026 masih periode parsial pada sumber.", unit: "sertifikat", categories: years.map(item => String(item.year)), series: [{ label: "Sertifikat", color: "119CD9", values: years.map(item => item.total) }] }} onPoint={open} />
            </DashboardChartPreview> :
            <dl className={styles.numbers}>
              <div><dt>Eksternal</dt><dd>{format(external)}</dd></div>
              <div><dt>Internal laboratorium</dt><dd>{format(internal)}</dd></div>
              <div><dt>Antarlaboratorium</dt><dd>{format(interlab)}</dd></div>
              <div><dt>Total seluruh tahun</dt><dd>{format(total)}</dd></div>
            </dl>}
          {years.length > 0 && <button type="button" className={styles.detail} onClick={open}><Table2 size={14} aria-hidden />Lihat data</button>}
        </article>
      </WidgetTile>)}
    </div>
    {isOpen && createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-label="Sertifikat menurut tahun">
      <header><div><small>RINCIAN SERTIFIKAT</small><h2>Sertifikat menurut tahun</h2></div><button type="button" onClick={() => setIsOpen(false)} aria-label="Tutup">×</button></header>
      <div className={styles.dialogBody}><RecordTable source={{ view: "history", chartId: "history-year", year: 0 }} description="Baris sertifikat tervalidasi yang membentuk riwayat seluruh tahun." badge="Seluruh tahun" initialGroup="Tahun" /></div>
    </div>, document.body)}
  </DashboardSection>;
}
