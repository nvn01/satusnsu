"use client";
import { apiFetch } from "../lib/portal-api";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import RecordTable from "./RecordTable";
import DashboardChartPreview from "./DashboardChartPreview";
import styles from "./sparta-analytics.module.css";
import { useAnalysisShortcut } from "../lib/use-analysis-shortcut";

type Activity = { kind: string; title: string; count: number; monthly: number[]; undated: number; paymentDateFilled?: number };
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const activityAccents: Record<string, string> = {
  executor: "#056992",
  supervisor: "#4f86a6",
  target_completion: "#dc5b41",
  target_receipt: "#e09132",
  revision: "#7da0b6",
  billing: "#119cd9",
};
const fallbackAccents = ["#056992", "#4f86a6", "#dc5b41", "#e09132", "#7da0b6", "#119cd9"];
const number = (value: number) => value.toLocaleString("id-ID");

export default function SpartaActivities() {
  const shortcut = useAnalysisShortcut();
  const [activities, setActivities] = useState<Activity[]>([]);
  const [error, setError] = useState("");
  const [active, setActive] = useState<{ activity: Activity; month: number } | null>(null);
  useEffect(() => {
    apiFetch("/api/sparta/activities?directorate=mrb", { credentials: "same-origin", cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error("unavailable"); const body = await response.json(); setActivities(body.activities); })
      .catch(() => setError("Riwayat proses belum dapat dimuat."));
  }, []);
  const close = useCallback(() => { setActive(null); }, []);
  useEffect(() => {
    if (!active) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") close(); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [active, close]);
  function open(activity: Activity, month = 0) {
    if (shortcut({ view: "activities", kind: activity.kind })) return;
    setActive({ activity, month });
  }
  return <section className={styles.activitiesSection}>
    <div className={styles.sectionHeading}><div><h2>Perubahan dan catatan layanan MRB</h2></div></div>
    {error ? <p role="alert" className={styles.loadState}>{error}</p> : !activities.length ? <p className={styles.loadState}>Memuat riwayat proses…</p> : <div className={styles.activityGrid}>{activities.map((activity, cardIdx) => {
      const max = Math.max(...activity.monthly, 1);
      const accent = activityAccents[activity.kind] ?? fallbackAccents[cardIdx % fallbackAccents.length];
      return <article className={styles.activityCard} key={activity.kind}>
        <button type="button" className={styles.activityTitle} onClick={() => open(activity)}><span>{activity.title}</span><b>↗</b></button>
        <strong>{number(activity.count)}</strong><small>{activity.kind === "billing" ? `${number(activity.paymentDateFilled ?? 0)} memiliki tanggal bayar` : activity.undated ? `${number(activity.undated)} tanpa tanggal untuk grafik bulanan` : "catatan ekspor yang terkait MRB"}</small>
        <DashboardChartPreview className={styles.activityBars} label={`${activity.title} per bulan`} onOpen={() => open(activity)}>{activity.monthly.map((count, index) => <button key={months[index]} type="button" onClick={() => open(activity)} title={`${months[index]}: ${number(count)} catatan`} aria-label={`${activity.title} ${months[index]}: ${number(count)} catatan`}><i style={{ height: `${count / max * 100}%`, background: accent }} /></button>)}</DashboardChartPreview>
        <div className={styles.activityMonths}><span>Jan</span><span>Jun</span><span>Des</span></div>
      </article>;
    })}</div>}
    {active && typeof document !== "undefined" ? createPortal(<div className={styles.detailOverlay} role="dialog" aria-modal="true" aria-labelledby="activity-title">
      <div className={styles.detailTop}><div><small>RIWAYAT SPARTA · 2026</small><h2 id="activity-title">{active.activity.title}{active.month ? ` · ${months[active.month - 1]}` : ""}</h2></div><button type="button" onClick={close} aria-label="Tutup rincian">×</button></div>
      <div className={styles.detailBody}><RecordTable key={`${active.activity.kind}:${active.month}`} source={{ view: "activities", chartId: "activity-months", kind: active.activity.kind, month: active.month }} description="Catatan yang membentuk angka pada grafik. Data sumber tetap dikelola di SPARTA." badge={active.month ? months[active.month - 1] : "Seluruh bulan"} initialGroup="Bulan" /></div>
    </div>, document.body) : null}
  </section>;
}
