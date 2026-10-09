"use client";
import { apiFetch } from "../lib/portal-api";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import { ChevronDown, Download, Table2, X } from "lucide-react";
import RecordTable from "./RecordTable";
import DashboardChartPreview from "./DashboardChartPreview";
import DashboardSection from "./DashboardSection";
import { useDashboardReady } from "./DashboardContent";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import styles from "./mrb-performance.module.css";
import detailStyles from "./data-exploration.module.css";
import { useAnalysisShortcut } from "../lib/use-analysis-shortcut";
import { useDismissibleDetails } from "../lib/use-dismissible-details";
import { sourceDataNote } from "../lib/analysis-notes";
import { insightFromPlot } from "../lib/chart-insight";
import ChartInsight, { InsightHeading } from "./ChartInsight";

const widePreviewQuery = "(min-width: 1100px)";
const widePreviewSnapshot = () => window.matchMedia(widePreviewQuery).matches;
function subscribeWidePreview(onChange: () => void) {
  const query = window.matchMedia(widePreviewQuery);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

type Data = { charts: MrbPlot[]; unavailable: string[]; source: { label: string; sourceRows: number; sheets: number; cutoff: string }; checks: { personnelDetail: number; educationManualSummary: number; functionalDetail: number } };
type Active = { plot: MrbPlot; filters?: string };
const chartType = (plot: MrbPlot) => plot.type === "pie" ? "doughnut" : ["line", "grouped-column", "stacked-column", "bullet", "dot"].includes(plot.type) ? plot.type : "column";
const sections = [
  { title: "Sumber daya manusia", layout: "people", ids: ["personnel", "gender", "education", "positions"] },
  { title: "Keuangan & indikator kinerja", layout: "finance", ids: ["pnbp", "iku"] },
  { title: "Kegiatan ilmiah", layout: "scientific", ids: ["cmc-count", "ilc", "guidelines", "development"] },
];

function PlotCard({ plot, onOpen, widePreview }: { plot: MrbPlot; onOpen: (plot: MrbPlot, category?: string, series?: string) => void; widePreview: boolean }) {
  const openData = () => onOpen(plot);
  const insight = insightFromPlot(plot);
  const visualPlot = plot.id === "education" ? { ...plot, type: "column" } : plot;
  const wide = plot.type === "bullet" || plot.id === "pnbp";
  return <article className={`${styles.card} ${plot.type === "bullet" || plot.id === "pnbp" ? styles.wide : ""}`} aria-label={plot.title} data-chart={plot.id}>
    <header><InsightHeading title={plot.title} insight={insight} /></header>
    <ChartInsight insight={insight} wide={wide && widePreview}><DashboardChartPreview className={styles.preview} kind={visualPlot.type} label={plot.title} onOpen={openData}><MrbVisual compact widePreview={plot.id === "pnbp" && widePreview} plot={visualPlot} onPoint={openData} /></DashboardChartPreview></ChartInsight>
    <div className={styles.cardActions}><button type="button" aria-label={`Lihat data ${plot.title}`} onClick={openData}><Table2 size={13} aria-hidden="true" />Lihat data</button></div>
  </article>;
}

export default function MrbPerformance() {
  const shortcut = useAnalysisShortcut();
  const widePreview = useSyncExternalStore(subscribeWidePreview, widePreviewSnapshot, () => false);
  const [data, setData] = useState<Data | null>(null);
  const [error, setError] = useState("");
  useDashboardReady("mrb", !!data || !!error);
  const [exporting, setExporting] = useState(false);
  const [active, setActive] = useState<Active | null>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const exportRef = useDismissibleDetails();
  useEffect(() => { const controller = new AbortController(); apiFetch("/api/analytics/mrb-performance?directorate=mrb", { credentials: "same-origin", cache: "no-store", signal: controller.signal }).then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Rekap MRB belum tersedia"); setData(body); }).catch(cause => { if (cause.name !== "AbortError") setError(cause.message); }); return () => controller.abort(); }, []);
  useEffect(() => {
    if (!active) return;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow; document.body.style.overflow = "hidden"; closeRef.current?.focus();
    const handle = (event: KeyboardEvent) => { if (event.key === "Escape") setActive(null); if (event.key === "Tab") { const nodes = document.querySelectorAll<HTMLElement>("[data-mrb-dialog] button:not(:disabled), [data-mrb-dialog] input:not(:disabled), [data-mrb-dialog] select:not(:disabled), [data-mrb-dialog] a[href]"); const first = nodes[0], last = nodes[nodes.length - 1]; if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); } else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); } } };
    document.addEventListener("keydown", handle); return () => { document.body.style.overflow = overflow; document.removeEventListener("keydown", handle); previous?.focus(); };
  }, [active]);
  function open(plot: MrbPlot, category?: string, series?: string) { if (shortcut({ view: "mrb", metric: plot.id, ...(category || series ? { year: category ?? series ?? 0 } : {}) })) return; const filters = { ...(category ? { Kategori: [category] } : {}), ...(series ? { Seri: [series] } : {}) }; setActive({ plot, filters: Object.keys(filters).length ? JSON.stringify(filters) : undefined }); }
  async function download(workbook: "mrb" | "certificates") {
    if (exportRef.current) exportRef.current.open = false;
    setExporting(true);
    try { const response = await apiFetch(`/api/analytics/mrb-performance/export?workbook=${workbook}`, { credentials: "same-origin", cache: "no-store" }); if (!response.ok) throw new Error((await response.json()).error ?? "Ekspor gagal"); const url = URL.createObjectURL(await response.blob()), link = document.createElement("a"); link.href = url; link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? `satu-snsu-${workbook === "mrb" ? "rekap-capaian-mrb.xlsx" : "analisis-rekap-sertifikat-dan-snsu.xlsx"}`; document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000); } catch (cause) { setError(cause instanceof Error ? cause.message : "Ekspor gagal"); } finally { setExporting(false); }
  }
  return <section className={styles.section} aria-label="Rekap capaian SNSU MRB">
    <div className={styles.heading}><h2>Rekap capaian SNSU MRB</h2><details ref={exportRef} className={styles.exportMenu}><summary aria-disabled={!data || exporting} onClick={event => { if (!data || exporting) event.preventDefault(); }}><Download size={16} aria-hidden="true" />{exporting ? "Menyiapkan Excel…" : "Excel rekap capaian"}<ChevronDown size={14} aria-hidden="true" /></summary><div aria-label="Pilihan workbook rekap"><button type="button" disabled={!data || exporting} onClick={() => download("mrb")}>Rekap Capaian SNSU MRB</button></div></details></div>
    {error && <p className={styles.error} role="alert">{error}</p>}
    {!data && !error && <p role="status">Memuat rekap capaian…</p>}
    {data && <>{sections.map(group => <DashboardSection key={group.layout} title={group.title}>
      <div className={styles.grid} data-layout={group.layout}>{group.ids.map(id => data.charts.find(plot => plot.id === id)).filter((plot): plot is MrbPlot => !!plot).map(plot => <PlotCard plot={plot} key={plot.id} onOpen={open} widePreview={widePreview} />)}</div>
    </DashboardSection>)}
    </>}
    {active && createPortal(<div className={detailStyles.overlay} role="dialog" aria-modal="true" aria-labelledby="mrb-detail-title" data-mrb-dialog><header className={detailStyles.detailTop}><h2 id="mrb-detail-title">{active.plot.title}</h2><button ref={closeRef} type="button" aria-label="Tutup data rekap MRB" onClick={() => setActive(null)}><X size={20} /></button></header><div className={detailStyles.detailBody}><RecordTable key={`${active.plot.id}-${active.filters}`} badge="Capaian MRB" description={sourceDataNote({ view: "mrb", metric: active.plot.id })} initialGroup="Kategori" source={{ view: "mrb", metric: active.plot.id, chartType: chartType(active.plot), ...(active.filters ? { filters: active.filters } : {}) }} /></div></div>, document.body)}
  </section>;
}
