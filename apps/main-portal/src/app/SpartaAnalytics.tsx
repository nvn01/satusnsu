"use client";
import { apiFetch } from "../lib/portal-api";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import RecordTable from "./RecordTable";
import DashboardChartPreview from "./DashboardChartPreview";
import DashboardSection from "./DashboardSection";
import { useDashboardReady } from "./DashboardContent";
import styles from "./sparta-analytics.module.css";
import SpartaActivities from "./SpartaActivities";
import ValidatedActivities from "./ValidatedActivities";
import { useAnalysisShortcut } from "../lib/use-analysis-shortcut";
import { coveredMonthlyValues } from "../lib/time-series";
import MrbVisual from "./MrbVisual";

type Item = { name: string; count: number };
type TargetDivision = { name: string; total: number; known: number; onTime: number };
type Insights = {
  total: number; monthly: number[]; divisions: Item[]; distinctCustomers: number;
  externalDistinctCustomers?: number; customerClassification?: { external: number; internal: number; unknown: number };
  distinctInstruments: number; topCustomers: Item[]; topInstruments: Item[];
  statuses: Item[]; durationBuckets: Item[]; medianDays: number;
  targetKnown: number; onTime: number; late: number; targetByDivision: TargetDivision[];
  surveyFilled: number; sourceAsOf: string | null;
};
type Drilldown = { dimension: string; value: string; title: string; description: string; group?: string; chartId: string; filters?: string };
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const divisionNames: Record<string, string> = {
  massa: "Massa", panjang: "Panjang", suhu: "Suhu", akustik: "Akustik dan Vibrasi",
  "waktu&frekuensi": "Waktu dan Frekuensi", kelistrikan: "Kelistrikan",
  radiasipengion: "Radiasi Pengion", pr: "PR", metkim: "Metkim",
};
const displayDivision = (value: string) => divisionNames[value] ?? value;
const number = (value: number) => value.toLocaleString("id-ID");
const date = (value: string | null) => value ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value)) : "–";

function Panel({ title, kicker, chartId, kind, onOpen, children, className = "" }: {
  title: string; kicker: string; chartId: string; note?: string; onOpen: () => void;
  children: React.ReactNode; className?: string; kind?: string;
}) {
  return <article className={`${styles.panel} ${className}`} data-chart={chartId} data-visual-type={kind}>
    <header className={styles.panelHeader}><div><span>{kicker}</span><h3>{title}</h3></div><button type="button" onClick={onOpen} aria-label={`Lihat data ${title}`}>Lihat data <span aria-hidden="true">↗</span></button></header>
    <DashboardChartPreview label={title} kind={kind} onOpen={onOpen}>{children}</DashboardChartPreview>
  </article>;
}

function RankedBars({ items, total, onSelect, label, color = "#dc5b41" }: { items: Item[]; total: number; onSelect: (item: Item) => void; label?: (name: string) => string; color?: string }) {
  const max = Math.max(...items.map(item => item.count), 1);
  return <div className={styles.rankedBars}>{items.map(item => <button className={styles.rankRow} key={item.name} type="button" onClick={() => onSelect(item)} title={`Lihat ${item.name}`}>
    <span className={styles.rankLabel}>{label ? label(item.name) : item.name}</span><span className={styles.rankTrack}><i style={{ width: `${Math.max(item.count / max * 100, item.count ? 1.5 : 0)}%`, background: color }} /></span><strong>{number(item.count)}</strong><small>{Math.round(item.count / Math.max(total, 1) * 100)}%</small>
  </button>)}</div>;
}

export default function SpartaAnalytics({ summary = false, showKpis = true, showProcess = true }: { summary?: boolean; showKpis?: boolean; showProcess?: boolean }) {
  const shortcut = useAnalysisShortcut();
  const [data, setData] = useState<Insights | null>(null);
  const [error, setError] = useState("");
  useDashboardReady("certificates", !!data || !!error);
  const [active, setActive] = useState<Drilldown | null>(null);

  useEffect(() => {
    apiFetch("/api/sparta/insights?directorate=mrb", { credentials: "same-origin", cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error("Data belum tersedia."); setData(await response.json()); })
      .catch(() => setError("Data SPARTA belum dapat dimuat. Coba muat ulang halaman."));
  }, []);
  const open = useCallback((dimension: string, value: string, title: string, description: string, group?: string, sourceChart?: string) => {
    const chartIds: Record<string, string> = { all: "sparta-divisions", division: "sparta-divisions", month: "sparta-months", instrument: "sparta-instruments", customer: "sparta-customers", duration: "sparta-duration", target: "sparta-target", status: "sparta-status", survey: "sparta-survey", Bulan: "sparta-months", "Alat Pelanggan": "sparta-instruments", "Kantor Pelanggan": "sparta-customers", "Rentang durasi": "sparta-duration", "Target selesai": "sparta-target", "Status SPARTA": "sparta-status" };
    const choices: Record<string, string[]> = {};
    const labels: Record<string, string> = { division: "Bidang", instrument: "Alat Pelanggan", customer: "Kantor Pelanggan", duration: "Rentang durasi", status: "Status SPARTA", target: "Kepatuhan target", survey: "Kelengkapan survei", month: "Bulan" };
    if (dimension !== "all") {
      const selected = dimension === "division" ? displayDivision(value) : dimension === "month" ? `2026-${value.padStart(2, "0")}` : dimension === "target" ? value === "tepat" ? "Sesuai target" : "Melewati target" : dimension === "survey" ? value === "terisi" ? "Terisi" : "Belum terisi" : value;
      choices[labels[dimension]] = [selected];
    }
    const chartId = sourceChart ?? chartIds[group ?? dimension];
    if (shortcut({ view: "sparta", chartId, dimension: "all" })) return;
    const chartTitles: Record<string, string> = { "sparta-months": "Sertifikat per bulan", "sparta-divisions": "Sertifikat menurut bidang", "sparta-instruments": "Sertifikat menurut alat pelanggan", "sparta-customers": "Sertifikat menurut kantor pelanggan", "sparta-duration": "Durasi penyelesaian", "sparta-target": "Target selesai pada ekspor", "sparta-status": "Status pada sertifikat", "sparta-survey": "Tanggal survei terisi" };
    setActive({ dimension, value, title: chartTitles[chartId] ?? title, description: chartTitles[chartId] ? "Daftar sertifikat pada snapshot SPARTA 2026. Pilihan dari grafik diterapkan melalui filter tabel dan dapat diubah." : description, group, chartId, filters: Object.keys(choices).length ? JSON.stringify(choices) : undefined });
  }, [shortcut]);
  const close = useCallback(() => { setActive(null); }, []);
  useEffect(() => {
    if (!active) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") close(); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [active, close]);
  const onTimePct = data && data.targetKnown ? data.onTime / data.targetKnown * 100 : 0;
  const sourceDate = data?.sourceAsOf ? date(data.sourceAsOf) : "18 Sep 2026";
  const showAll = () => open("all", "", "Semua sertifikat pada ekspor", "Seluruh baris sertifikat yang membentuk angka pada dasbor.");

  if (error) return <div role="alert" className={styles.loadState}>{error}</div>;
  if (!data) return <div className={styles.loadState}>Memuat ringkasan SPARTA…</div>;
  return <>
    {showKpis && <div className={styles.kpiTray}>
      <div className={styles.kpiGrid} data-summary={summary}>
        <button type="button" className={styles.kpi} onClick={showAll}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
            <polyline points="14 2 14 8 20 8" />
            <path d="m9 15 2 2 4-4" />
          </svg>
          <div><span>Sertifikat disahkan</span><strong>{number(data.total)}</strong><small>Bidang MRB pada ekspor ↗</small></div>
        </button>
        {!summary && <button type="button" className={styles.kpi} onClick={() => open("division", "massa", "Sertifikat bidang Massa", "Sertifikat Massa pada ekspor 2026.")}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M12 3a3 3 0 0 0-3 3h6a3 3 0 0 0-3-3Z" />
            <path d="M6.5 6h11L20 20H4L6.5 6Z" />
            <path d="M9.5 13h5" />
          </svg>
          <div><span>Bidang Massa</span><strong>{number(data.divisions.find(item => item.name === "massa")?.count ?? 0)}</strong><small>Bagian dari {number(data.total)} sertifikat ↗</small></div>
        </button>}
        <button type="button" className={styles.kpi} onClick={showAll}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <rect x="4" y="2" width="16" height="20" rx="2" />
            <path d="M9 22v-4h6v4" />
            <path d="M8 6h.01M16 6h.01M12 6h.01M12 10h.01M12 14h.01M16 10h.01M16 14h.01M8 10h.01M8 14h.01" />
          </svg>
          <div><span>Kantor pelanggan</span><strong>{number(data.distinctCustomers)}</strong><small>Nama kantor berbeda pada ekspor ↗</small></div>
        </button>
        {!summary && <button type="button" className={styles.kpi} onClick={() => open("target", "tepat", "Sertifikat sesuai target", "Tanggal pengesahan tidak melewati target selesai yang tercatat pada ekspor.")}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <rect x="3" y="4" width="18" height="18" rx="2" />
            <line x1="16" y1="2" x2="16" y2="6" />
            <line x1="8" y1="2" x2="8" y2="6" />
            <line x1="3" y1="10" x2="21" y2="10" />
            <path d="m9 16 2 2 4-4" />
          </svg>
          <div><span>Sesuai target pada ekspor</span><strong>{onTimePct.toLocaleString("id-ID", { maximumFractionDigits: 1 })}%</strong><small>{number(data.onTime)} dari {number(data.targetKnown)} sertifikat ↗</small></div>
        </button>}
      </div>
    </div>}

    <DashboardSection title="Volume layanan">
    <p className={styles.sectionMeta}>Sertifikat · {sourceDate}</p>
    <div className={styles.heroGrid}>
      <Panel title="Sertifikat per bulan" chartId="sparta-months" kind="line" kicker="TREN 2026" onOpen={() => open("all", "", "Sertifikat per bulan", "Sertifikat disahkan menurut bulan.", "Bulan")}>
        <MrbVisual overview compact plot={{ id: "sparta-months", title: "Sertifikat per bulan · 2026", type: "line", unit: "sertifikat", note: "Bulan setelah cutoff sumber tetap kosong.", categories: months, series: [{ label: "Sertifikat", color: "056992", values: coveredMonthlyValues(data.monthly, data.sourceAsOf, 2026) }] }} />
      </Panel>
      <Panel title="Menurut bidang MRB" chartId="sparta-divisions" kicker="SEBARAN BIDANG" onOpen={showAll} note="Nama bidang mengikuti nilai pada ekspor SPARTA.">
        <RankedBars items={data.divisions} total={data.total} color="#dc5b41" label={displayDivision} onSelect={item => open("division", item.name, `Sertifikat ${displayDivision(item.name)}`, `Sertifikat bidang ${displayDivision(item.name)} pada ekspor 2026.`)} />
      </Panel>
    </div>
    </DashboardSection>

    {!summary && <DashboardSection title="Pelanggan & alat">
    <div className={styles.twoGrid}>
      <Panel title="Alat pelanggan terbanyak" chartId="sparta-instruments" kicker={`${number(data.distinctInstruments)} JENIS NAMA ALAT`} onOpen={() => open("all", "", "Alat pelanggan terbanyak", "Seluruh sertifikat dikelompokkan menurut nama alat.", "Alat Pelanggan")} note="Daftar menunjukkan 8 nama alat teratas.">
        <RankedBars items={data.topInstruments} total={data.total} color="#056992" onSelect={item => open("instrument", item.name, item.name, "Sertifikat untuk nama alat ini pada ekspor SPARTA.")} />
      </Panel>
      <Panel title="Kantor pelanggan eksternal terbanyak" chartId="sparta-customers" kicker={data.externalDistinctCustomers === undefined ? "KANTOR EKSTERNAL" : `${number(data.externalDistinctCustomers)} KANTOR EKSTERNAL`} onOpen={() => open("all", "", "Kantor pelanggan eksternal terbanyak", "Sertifikat berkode pelanggan E dikelompokkan menurut kantor pelanggan. Internal dan klasifikasi kosong tidak masuk peringkat.", "Kantor Pelanggan")} note="Perbedaan ejaan kantor pada SPARTA belum digabungkan.">
        <RankedBars items={data.topCustomers} total={data.total} color="#4f86a6" onSelect={item => open("customer", item.name, item.name, "Sertifikat dari kantor pelanggan ini pada ekspor SPARTA.")} />
      </Panel>
    </div></DashboardSection>}

    {showProcess && <DashboardSection title="Proses kalibrasi">
    <div className={styles.processGrid}>
      <Panel title="Durasi penyelesaian" chartId="sparta-duration" kicker="DARI PENDAFTARAN" onOpen={() => open("all", "", "Durasi penyelesaian", "Rentang dari tanggal daftar hingga pengesahan sertifikat.", "Rentang durasi")} note="Median untuk sertifikat pada ekspor, bukan seluruh permohonan masuk.">
        <div className={styles.median}><strong>{number(data.medianDays)}</strong><span>hari median</span></div>
        <RankedBars items={data.durationBuckets} total={data.total} color="#e09132" onSelect={item => open("duration", item.name, `Durasi ${item.name}`, "Rentang waktu dari pendaftaran hingga pengesahan sertifikat.")} />
      </Panel>
      <Panel title="Target selesai pada ekspor" chartId="sparta-target" kicker="TEPAT WAKTU" onOpen={() => open("all", "", "Target selesai pada ekspor", "Perbandingan pengesahan dengan target selesai pada snapshot.", "Target selesai")} note="Target dapat berubah di SPARTA; perbandingan memakai target yang ada pada snapshot ini.">
        <div className={styles.targetSplit}>
          <button type="button" onClick={() => open("target", "tepat", "Sesuai target selesai", "Tanggal pengesahan tidak melewati target selesai pada ekspor.")}><span>Sesuai target</span><strong>{number(data.onTime)}</strong></button>
          <button type="button" onClick={() => open("target", "lewat", "Melewati target selesai", "Tanggal pengesahan melewati target selesai pada ekspor.")}><span>Melewati target</span><strong>{number(data.late)}</strong></button>
        </div>
        <div className={styles.stackedBar}><span style={{ width: `${onTimePct}%` }} /></div>
        <h4>Menurut bidang</h4>
        <div className={styles.targetList}>{data.targetByDivision.map(item => {
          const pct = Math.round(item.onTime / Math.max(item.known, 1) * 100);
          return <button type="button" key={item.name} onClick={() => open("division", item.name, `Sertifikat ${displayDivision(item.name)}`, "Daftar sertifikat bidang ini, termasuk tanggal target dan pengesahan.", "Bidang", "sparta-target")}><span>{displayDivision(item.name)}</span><i><b style={{ width: `${item.onTime / Math.max(item.known, 1) * 100}%` }} /></i><strong>{pct}%</strong></button>;
        })}</div>
      </Panel>
    </div>

    </DashboardSection>}

    {!summary && <><div className={styles.twoGrid}>
      <Panel title="Status pada sertifikat" chartId="sparta-status" kicker="STATUS DI SPARTA" onOpen={() => open("all", "", "Status pada sertifikat", "Seluruh sertifikat dikelompokkan menurut status sumber.", "Status SPARTA")} note="Status ini hanya untuk baris yang memiliki sertifikat disahkan.">
        <RankedBars items={data.statuses} total={data.total} color="#056992" onSelect={item => open("status", item.name, item.name, "Sertifikat dengan status ini pada snapshot SPARTA.")} />
      </Panel>
      <Panel title="Tanggal survei terisi" chartId="sparta-survey" kicker="KELENGKAPAN DATA" onOpen={() => open("all", "", "Tanggal survei terisi", "Perbandingan sertifikat dengan dan tanpa tanggal pengisian survei.", "Ringkasan", "sparta-survey")} note="Ini menghitung tanggal yang terisi, bukan skor kepuasan.">
        <div className={styles.surveyNumber}><strong>{number(data.surveyFilled)}</strong><span>dari {number(data.total)} sertifikat</span></div>
        <div className={styles.stackedBar}><span style={{ width: `${data.surveyFilled / Math.max(data.total, 1) * 100}%`, background: "#119cd9" }} /></div>
        <div className={styles.surveyActions}><button type="button" onClick={() => open("survey", "terisi", "Tanggal survei terisi", "Baris sertifikat dengan tanggal survei.")}>Lihat yang terisi ↗</button><button type="button" onClick={() => open("survey", "belum", "Tanggal survei belum terisi", "Baris sertifikat tanpa tanggal survei pada ekspor.")}>Lihat yang belum ↗</button></div>
      </Panel>
    </div>
    <ValidatedActivities />
    <SpartaActivities /></>}

    {active && typeof document !== "undefined" ? createPortal(<div className={styles.detailOverlay} role="dialog" aria-modal="true" aria-labelledby="detail-title">
      <div className={styles.detailTop}><div><small>RINCIAN GRAFIK · SPARTA 2026</small><h2 id="detail-title">{active.title}</h2></div><button type="button" onClick={close} aria-label="Tutup rincian">×</button></div>
      <div className={styles.detailBody}><RecordTable key={`${active.dimension}:${active.value}:${active.chartId}`} source={{ view: "sparta", chartId: active.chartId, dimension: "all", ...(active.filters ? { filters: active.filters } : {}) }} description={active.description} badge="Sertifikat SPARTA 2026" initialGroup={active.group ?? ({ all: "Bidang", month: "Bulan", division: "Bidang", instrument: "Alat Pelanggan", customer: "Kantor Pelanggan", status: "Status SPARTA", duration: "Rentang durasi", target: "Target selesai" } as Record<string, string>)[active.dimension]} /></div>
    </div>, document.body) : null}
  </>;
}
