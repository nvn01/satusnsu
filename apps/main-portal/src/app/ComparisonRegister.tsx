import type { RecordRow } from "./RecordDrawer";
import styles from "./analysis-detail.module.css";

export default function ComparisonRegister({ records }: { records: RecordRow[] }) {
  return <div className={styles.comparisonRegister}><table aria-label="Nama dan status kegiatan perbandingan"><thead><tr><th>Perbandingan / artefak</th><th>Jenis</th><th>Laboratorium</th><th>Status / keterangan sumber</th></tr></thead><tbody>{records.map(row => {
    const status = String(row.cells[6] ?? "").trim();
    const missing = !status || status === "-" || status === "–";
    return <tr key={row.id}><th scope="row">{String(row.cells[7] ?? "–")}</th><td>{String(row.cells[0] ?? "–")}</td><td>{String(row.cells[3] ?? "–")}</td><td><span className={styles.comparisonStatus} data-missing={missing || undefined}>{missing ? "Belum tercatat" : status}</span></td></tr>;
  })}</tbody></table></div>;
}
