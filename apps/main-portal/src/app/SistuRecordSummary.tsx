import { assetSchedules, calibrationDue, duePrecision, stateLabels, type LabAsset } from "../lib/sistu";
import styles from "./sistu.module.css";

export function Empty({ title, text }: { title: string; text: string }) {
  return <div className={styles.empty}><strong>{title}</strong><p>{text}</p></div>;
}

export function State({ value }: { value: string }) {
  return <span className={styles.tag} data-state={value}>{stateLabels[value] ?? value}</span>;
}

export function YearOnly({ year }: { year: number }) {
  return <span>{year} <span className={styles.yearPrecision}>(tahun saja)</span></span>;
}

export function Schedules({ asset }: { asset: LabAsset }) {
  const schedules = assetSchedules(asset);
  if (!schedules.length) return <>{asset.sourceScheduleText || "Belum tercatat"}</>;
  return <>{schedules.map(c => (
    <span key={c.id} className={styles.scheduleLine}>
      {c.function && <span className={styles.scheduleFunction}>{c.function} · </span>}
      {duePrecision(c) === "year" ? <YearOnly year={c.dueYear} /> : calibrationDue(c)}
    </span>
  ))}</>;
}
