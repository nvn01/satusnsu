import styles from "./chart-data-note.module.css";

export default function ChartDataNote({ note }: { note: string }) {
  return <details className={styles.note}><summary>Catatan data</summary><p>{note}</p></details>;
}
