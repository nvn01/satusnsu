"use client";

import { findAnalysisPage } from "../lib/analysis-pages";
import { OverviewChart } from "./AnalysisOverview";
import DashboardSection from "./DashboardSection";
import styles from "./analysis-detail.module.css";

// Reuse the source catalogue so the root and detail keep identical cohorts,
// definitions, attention colors, and drill-down queries.
const cards = [
  { page: "turnaround-time", id: "postponed-Bidang", year: "2026" },
  { page: "certificate-accuracy", id: "validated-revisi-lab", year: "2026" },
].flatMap(card => {
  const page = findAnalysisPage("services", card.page);
  const option = page?.charts.find(option => option.id === card.id);
  return page && option ? [{ page, option, year: card.year }] : [];
});

export default function DashboardServiceFocus({ widgets }: { widgets: string[] }) {
  return <DashboardSection title="Pemantauan layanan · 2026" className={styles.page}>
    <div className={`${styles.overviewGrid} ${styles.smallGrid}`}>
      {widgets.map(id => {
        const card = cards.find(value => value.option.id === id);
        return card && <OverviewChart key={id} {...card} lab="" />;
      })}
    </div>
  </DashboardSection>;
}
