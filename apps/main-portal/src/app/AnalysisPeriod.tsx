import styles from "./analysis-detail.module.css";

export type AnalysisPeriodData = { label: string; basis: string; firstDate?: string; lastDate?: string };
const day = (value: string) => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" }).format(new Date(value + "T12:00:00"));

export default function AnalysisPeriod({ period, unit }: { period?: AnalysisPeriodData; unit?: string }) {
  if (!period) return null;
  return <p className={styles.period}>
    <span>{period.label}{unit ? " · " + unit : ""}</span>
    <small>{period.basis}{period.firstDate && period.lastDate ? ` · Tanggal tercatat: ${day(period.firstDate)}–${day(period.lastDate)}` : ""}</small>
  </p>;
}
