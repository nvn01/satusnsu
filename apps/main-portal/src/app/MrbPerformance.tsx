"use client";
import { usePortalResource } from "../lib/use-portal-resource";
import { mrbPerformance } from "../lib/portal-entry";
import type { WidgetGroup } from "../lib/dashboard-layout";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import { Table2, X } from "lucide-react";
import { RecordTable } from "./RecordTools";
import { WidgetTile } from "./DashboardSettings";
import DashboardChartPreview from "./DashboardChartPreview";
import DashboardSection from "./DashboardSection";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import styles from "./mrb-performance.module.css";
import detailStyles from "./data-exploration.module.css";
import { useAnalysisShortcut } from "./use-analysis-shortcut";
import { sourceDataNote } from "../lib/analysis-notes";

const widePreviewQuery = "(min-width: 1100px)";
const widePreviewSnapshot = () => window.matchMedia(widePreviewQuery).matches;
function subscribeWidePreview(onChange: () => void) {
  const query = window.matchMedia(widePreviewQuery);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

type Data = { charts: MrbPlot[]; unavailable: string[]; source: { label: string; sourceRows: number; sheets: number; cutoff: string }; checks: { personnelDetail: number; educationManualSummary: number; functionalDetail: number } };
type Active = { plot: MrbPlot; filters?: string };
const chartType = (plot: MrbPlot) => ["pie", "line", "grouped-column", "stacked-column", "bullet", "dot", "heatmap"].includes(plot.type) ? plot.type : "column";
// Root previews use the same presentation decisions as the source table API;
// the persisted observations and original analytics response stay intact.
function previewPlot(plot: MrbPlot): MrbPlot {
  if (plot.id === "pnbp") return { ...plot, type: "grouped-column" };
  if (["development", "recalibration", "maintenance"].includes(plot.id)) return { ...plot, series: plot.series.map(s => ({ ...s, color: s.label === "Selesai tercatat" ? "547D70" : s.label === "Status belum diisi" ? "80919F" : s.label === "Alat diterima" ? "7273A5" : s.label === "Pengiriman" ? "B77916" : "056992" })) };
  return plot;
}
export function useMrbPerformance(visible: boolean) {
  return usePortalResource<Data>(visible ? mrbPerformance : null, 0, "Rekap MRB belum tersedia");
}

function PlotCard({ plot, onOpen, widePreview }: { plot: MrbPlot; onOpen: (plot: MrbPlot, category?: string, series?: string) => void; widePreview: boolean }) {
  const openData = () => onOpen(plot);
  const dashboardPreview = ["personnel", "gender", "education", "positions", "cmc-count", "ilc", "guidelines", "development"].includes(plot.id);
  const previewType = dashboardPreview && ["positions", "ilc"].includes(plot.id) ? "bar" : plot.type;
  return <article className={`${styles.card} ${plot.type === "bullet" || plot.id === "pnbp" ? styles.wide : ""}`} aria-label={plot.title} data-chart={plot.id} data-visual-type={previewType}>
    <header><h3>{plot.title}</h3></header>
    <DashboardChartPreview className={styles.preview} kind={previewType} label={plot.title} onOpen={openData}><MrbVisual compact dashboardPreview={dashboardPreview} widePreview={plot.id === "pnbp" && widePreview} plot={plot} onPoint={openData} /></DashboardChartPreview>
    <div className={styles.cardActions}><button type="button" aria-label={`Lihat data ${plot.title}`} onClick={openData}><Table2 size={13} aria-hidden="true" />Lihat data</button></div>
  </article>;
}

export default function MrbPerformance({ group, data }: { group: WidgetGroup; data: Data }) {
  const shortcut = useAnalysisShortcut();
  const widePreview = useSyncExternalStore(subscribeWidePreview, widePreviewSnapshot, () => false);
  const [active, setActive] = useState<Active | null>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (!active) return;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow; document.body.style.overflow = "hidden"; closeRef.current?.focus();
    const handle = (event: KeyboardEvent) => { if (event.key === "Escape") setActive(null); if (event.key === "Tab") { const nodes = document.querySelectorAll<HTMLElement>("[data-mrb-dialog] button:not(:disabled), [data-mrb-dialog] input:not(:disabled), [data-mrb-dialog] select:not(:disabled), [data-mrb-dialog] a[href]"); const first = nodes[0], last = nodes[nodes.length - 1]; if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); } else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); } } };
    document.addEventListener("keydown", handle); return () => { document.body.style.overflow = overflow; document.removeEventListener("keydown", handle); previous?.focus(); };
  }, [active]);
  function open(plot: MrbPlot, category?: string, series?: string) { if (shortcut({ view: "mrb", metric: plot.id, ...(category || series ? { year: category ?? series ?? 0 } : {}) })) return; const filters = { ...(category ? { Kategori: [category] } : {}), ...(series ? { Seri: [series] } : {}) }; setActive({ plot, filters: Object.keys(filters).length ? JSON.stringify(filters) : undefined }); }
  const plots = group.items.map(item => data.charts.find(plot => plot.id === item.id)).filter((plot): plot is MrbPlot => !!plot);
  if (!plots.length) return null;
  return <div className={styles.section}>
    <DashboardSection title={group.label}>
      <div className={styles.grid} data-layout={group.id}>{plots.map(previewPlot).map(plot => <WidgetTile id={plot.id} key={plot.id} wide={plot.type === "bullet" || plot.id === "pnbp"}><PlotCard plot={plot} onOpen={open} widePreview={widePreview} /></WidgetTile>)}</div>
    </DashboardSection>
    {active && createPortal(<div className={detailStyles.overlay} role="dialog" aria-modal="true" aria-labelledby="mrb-detail-title" data-mrb-dialog><header className={detailStyles.detailTop}><h2 id="mrb-detail-title">{active.plot.title}</h2><button ref={closeRef} type="button" aria-label="Tutup data rekap MRB" onClick={() => setActive(null)}><X size={20} /></button></header><div className={detailStyles.detailBody}><RecordTable key={`${active.plot.id}-${active.filters}`} badge="Capaian MRB" description={sourceDataNote({ view: "mrb", metric: active.plot.id })} initialGroup="Kategori" source={{ view: "mrb", metric: active.plot.id, chartType: chartType(active.plot), ...(active.filters ? { filters: active.filters } : {}) }} /></div></div>, document.body)}
  </div>;
}
