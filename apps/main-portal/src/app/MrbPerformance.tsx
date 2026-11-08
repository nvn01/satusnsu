"use client";
import { apiFetch } from "../lib/portal-api";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import { Table2, X } from "lucide-react";
import RecordTable from "./RecordTable";
import DashboardChartPreview from "./DashboardChartPreview";
import DashboardSection from "./DashboardSection";
import { useDashboardReady } from "./DashboardContent";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import styles from "./mrb-performance.module.css";
import detailStyles from "./data-exploration.module.css";
import { useAnalysisShortcut } from "../lib/use-analysis-shortcut";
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
const sections = [
  { title: "Sumber daya manusia", layout: "people", ids: ["personnel", "gender", "education", "positions"] },
  { title: "Keuangan & indikator kinerja", layout: "finance", ids: ["pnbp", "iku"] },
  { title: "Kegiatan ilmiah", layout: "scientific", ids: ["cmc-count", "ilc", "guidelines", "development"] },
];

function PlotCard({ plot, onOpen, widePreview, executive = false }: { plot: MrbPlot; onOpen: (plot: MrbPlot, category?: string, series?: string) => void; widePreview: boolean; executive?: boolean }) {
  const openData = () => onOpen(plot);
  const dashboardPreview = ["personnel", "gender", "education", "positions", "cmc-count", "ilc", "guidelines", "development"].includes(plot.id);
  const previewType = dashboardPreview && ["positions", "ilc"].includes(plot.id) ? "bar" : plot.type;
  return <article className={`${styles.card} ${plot.type === "bullet" || plot.id === "pnbp" ? styles.wide : ""}`} aria-label={plot.title} data-chart={plot.id} data-visual-type={previewType}>
    <header><h3>{plot.title}</h3></header>
    {executive && plot.id === "pnbp" && <div className={styles.financeSummary} aria-label={"PNBP " + plot.categories[plot.categories.length - 1]}><strong>PNBP {plot.categories[plot.categories.length - 1]}</strong><dl>{plot.series.map(series => {
      const value = series.values[plot.categories.length - 1];
      return <div key={series.label}><dt>{series.label}</dt><dd>{value === null || value === undefined ? "Belum tercatat" : "Rp " + value.toLocaleString("id-ID",{maximumFractionDigits:0})}</dd></div>;
    })}</dl><p>{plot.note}</p></div>}
    {executive ? <div className={styles.preview}><MrbVisual compact dashboardPreview={dashboardPreview} widePreview={plot.id === "pnbp" && widePreview} plot={plot} /></div> :
      <DashboardChartPreview className={styles.preview} kind={previewType} label={plot.title} onOpen={openData}><MrbVisual compact dashboardPreview={dashboardPreview} widePreview={plot.id === "pnbp" && widePreview} plot={plot} onPoint={openData} /></DashboardChartPreview>}
    {executive && plot.id === "pnbp" && plot.categories.length > 1 && <p className={styles.scrollHint}>Geser diagram untuk melihat tahun lainnya. Angka memakai rupiah penuh.</p>}
    <div className={styles.cardActions}><button type="button" aria-label={`Lihat data ${plot.title}`} onClick={openData}><Table2 size={13} aria-hidden="true" />Lihat data</button></div>
  </article>;
}

export default function MrbPerformance({ summary = false, executive = false }: { summary?: boolean; executive?: boolean }) {
  const shortcut = useAnalysisShortcut();
  const widePreview = useSyncExternalStore(subscribeWidePreview, widePreviewSnapshot, () => false);
  const [data, setData] = useState<Data | null>(null);
  const [error, setError] = useState("");
  useDashboardReady("mrb", !!data || !!error);
  const [active, setActive] = useState<Active | null>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  useEffect(() => { const controller = new AbortController(); apiFetch("/api/analytics/mrb-performance?directorate=mrb", { credentials: "same-origin", cache: "no-store", signal: controller.signal }).then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Rekap MRB belum tersedia"); setData(body); }).catch(cause => { if (cause.name !== "AbortError") setError(cause.message); }); return () => controller.abort(); }, []);
  useEffect(() => {
    if (!active) return;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow; document.body.style.overflow = "hidden"; closeRef.current?.focus();
    const handle = (event: KeyboardEvent) => { if (event.key === "Escape") setActive(null); if (event.key === "Tab") { const nodes = document.querySelectorAll<HTMLElement>("[data-mrb-dialog] button:not(:disabled), [data-mrb-dialog] input:not(:disabled), [data-mrb-dialog] select:not(:disabled), [data-mrb-dialog] a[href]"); const first = nodes[0], last = nodes[nodes.length - 1]; if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); } else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); } } };
    document.addEventListener("keydown", handle); return () => { document.body.style.overflow = overflow; document.removeEventListener("keydown", handle); previous?.focus(); };
  }, [active]);
  function open(plot: MrbPlot, category?: string, series?: string) { if (shortcut({ view: "mrb", metric: plot.id, ...(category || series ? { year: category ?? series ?? 0 } : {}) })) return; const filters = { ...(category ? { Kategori: [category] } : {}), ...(series ? { Seri: [series] } : {}) }; setActive({ plot, filters: Object.keys(filters).length ? JSON.stringify(filters) : undefined }); }
  const groups = executive ? [sections[1], sections[0], sections[2]] : sections;
  return <section className={styles.section + (executive ? " " + styles.executive : "")} aria-label="Rekap capaian SNSU MRB">
    {!summary && <div className={styles.heading}><h2>Rekap capaian SNSU MRB</h2></div>}
    {error && <p className={styles.error} role="alert">{error}</p>}
    {!data && !error && <p role="status">Memuat rekap capaian…</p>}
    {data && <>{executive && <p className={styles.sourceContext}>{data.source.label} · {data.source.cutoff || "Tanggal pembaruan belum tercatat"}. Periode tiap diagram mengikuti sumbernya.</p>}
    {groups.filter(group => !summary || group.layout === "finance").map(group => <DashboardSection key={group.layout} title={group.title}>
      <div className={styles.grid} data-layout={group.layout}>{group.ids.map(id => data.charts.find(plot => plot.id === id)).filter((plot): plot is MrbPlot => !!plot).map(previewPlot).map(plot => <PlotCard plot={plot} key={plot.id} onOpen={open} widePreview={widePreview} executive={executive} />)}</div>
    </DashboardSection>)}
    {executive && data.unavailable.length > 0 && <p className={styles.sourceContext}>Belum tersedia pada sumber ini · {data.unavailable.map(note => note.replace("analisis alur SPARTA tersedia di bawah","analisis alur SPARTA tersedia di menu Layanan")).join(" · ")}</p>}
    </>}
    {active && createPortal(<div className={detailStyles.overlay} role="dialog" aria-modal="true" aria-labelledby="mrb-detail-title" data-mrb-dialog><header className={detailStyles.detailTop}><h2 id="mrb-detail-title">{active.plot.title}</h2><button ref={closeRef} type="button" aria-label="Tutup data rekap MRB" onClick={() => setActive(null)}><X size={20} /></button></header><div className={detailStyles.detailBody}><RecordTable key={`${active.plot.id}-${active.filters}`} badge="Capaian MRB" description={sourceDataNote({ view: "mrb", metric: active.plot.id })} initialGroup="Kategori" source={{ view: "mrb", metric: active.plot.id, chartType: chartType(active.plot), ...(active.filters ? { filters: active.filters } : {}) }} /></div></div>, document.body)}
  </section>;
}
