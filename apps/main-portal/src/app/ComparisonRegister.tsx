"use client";

import { useCallback, useState } from "react";
import RecordDrawer, { type RecordRow } from "./RecordDrawer";
import { completeRecordDetails } from "../lib/record-table-layout";
import styles from "./analysis-detail.module.css";

export default function ComparisonRegister({ records }: { records: RecordRow[] }) {
  const [selected, setSelected] = useState<string>();
  const close = useCallback(() => setSelected(undefined), []);
  const selectedRow = records.find(row => row.id === selected);
  return <><div className={styles.comparisonRegister}><table role="table" aria-label="Nama dan status kegiatan perbandingan"><thead role="rowgroup"><tr role="row"><th scope="col">Perbandingan / artefak</th><th scope="col">Jenis</th><th scope="col">Laboratorium</th><th scope="col">Status / keterangan sumber</th><th scope="col">Aksi</th></tr></thead><tbody role="rowgroup">{records.map(row => {
    const status = String(row.cells[6] ?? "").trim();
    const missing = !status || status === "-" || status === "–";
    return <tr role="row" key={row.id}><th role="rowheader" scope="row" data-label="Perbandingan"><span className={styles.registerText} title={String(row.cells[7] ?? "–")}>{String(row.cells[7] ?? "–")}</span></th><td role="cell" data-label="Jenis"><span className={styles.registerText}>{String(row.cells[0] ?? "–")}</span></td><td role="cell" data-label="Laboratorium"><span className={styles.registerText}>{String(row.cells[3] ?? "–")}</span></td><td role="cell" data-label="Status sumber"><span className={`${styles.comparisonStatus} ${styles.registerText}`} title={status} data-missing={missing || undefined}>{missing ? "Belum tercatat" : status}</span></td><td role="cell" data-label="Aksi"><button type="button" data-chart-controls className={styles.registerAction} aria-label={`Rincian ${String(row.cells[7] ?? "perbandingan")}`} aria-haspopup="dialog" aria-expanded={selected === row.id} aria-controls={selected === row.id ? `record-${row.id}` : undefined} onClick={() => setSelected(row.id)}>Rincian</button></td></tr>;
  })}</tbody></table></div>{selectedRow && <RecordDrawer row={{ ...selectedRow, details: completeRecordDetails(["Kategori", "Seri", "Tahun Sumber", "Laboratorium", "Nilai", "Satuan", "Status / Keterangan", "Judul / Subjek"].map(label => ({ label, type: "text" as const })), selectedRow, value => value === null || value === "" ? "–" : String(value)) }} onClose={close} />}</>;
}
