import { assetSchedules, calibrationDue, duePrecision, stateLabels, type LabAsset } from "../lib/sistu";
import styles from "./sistu.module.css";

export function Empty({ title, text }: { title: string; text: string }) {
  return <div className={styles.empty}><strong>{title}</strong><p>{text}</p></div>;
}

export function State({ value }: { value: string }) {
  return <span className={styles.tag} data-state={value}>{stateLabels[value] ?? value}</span>;
}

export function Schedules({ asset }: { asset: LabAsset }) {
  const schedules = assetSchedules(asset);
  if (!schedules.length) return <>{asset.sourceScheduleText || "Belum tercatat"}</>;
  return <>{schedules.map(c => (
    <span key={c.id} style={{ display: "block", marginBottom: 5 }}>
      {c.function && <small>{c.function}</small>}
      {calibrationDue(c)}
      {duePrecision(c) === "year" && <small>Tahun saja</small>}
    </span>
  ))}</>;
}
