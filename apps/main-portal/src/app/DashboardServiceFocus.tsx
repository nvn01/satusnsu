"use client";

import { useCallback, useState } from "react";
import { findAnalysisPage } from "../lib/analysis-pages";
import { OverviewChart } from "./AnalysisOverview";
import { useDashboardReady } from "./DashboardContent";
import DashboardSection from "./DashboardSection";
import styles from "./analysis-detail.module.css";

// Reuse the source catalogue so the root and detail keep identical cohorts,
// definitions, attention colors, and drill-down queries.
const cards = [
  { page: "turnaround-time", id: "delays-Bidang", year: "2026" },
  { page: "turnaround-time", id: "postponed-Bidang", year: "2026" },
  { page: "backlog-rate", id: "services-queue-Bidang-count-", year: "0" },
  { page: "backlog-rate", id: "services-queue-Kelompok Umur-count-", year: "0" },
].flatMap(card => {
  const page = findAnalysisPage("services", card.page);
  const option = page?.charts.find(option => option.id === card.id);
  return page && option ? [{ page, option, year: card.year }] : [];
});

export default function DashboardServiceFocus() {
  const [settled, setSettled] = useState<string[]>([]);
  const onReady = useCallback((id: string) => setSettled(previous => previous.includes(id) ? previous : [...previous, id]), []);
  useDashboardReady("services", settled.length === cards.length);
  return <DashboardSection title="Layanan yang perlu perhatian" className={styles.page}>
    <p className={styles.focusNote}>Keterlambatan menghitung alat; pengunduran target menghitung kejadian, bukan order unik. Antrean mencakup seluruh tahun pada snapshot sumber agar permohonan lama tetap terlihat. Klik grafik untuk memeriksa rincian dan periode datanya.</p>
    <div className={`${styles.overviewGrid} ${styles.smallGrid}`}>
      {cards.map(card => <OverviewChart key={card.option.id} {...card} lab="" eager onReady={onReady} />)}
    </div>
  </DashboardSection>;
}
