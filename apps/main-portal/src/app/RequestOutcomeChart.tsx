"use client";

import styles from "./request-outcomes.module.css";

type Point = { label: string; value: number };
export default function RequestOutcomeChart({ title, categoryLabel, points, overlapping, onPoint, selection }: { title: string; categoryLabel: string; points: Point[]; overlapping?: boolean; onPoint?: (category: string) => void; selection?: { category: string } | null }) {
  const maximum = Math.max(1, ...points.map(point => point.value));
  const magnitude = 10 ** Math.floor(Math.log10(maximum));
  const domain = Math.ceil(maximum / magnitude) * magnitude;
  const count = (n: number) => n.toLocaleString("id-ID", { maximumFractionDigits: 1 });
  return <div className={styles.chart} data-request-outcomes data-domain={domain} role="group" aria-label={title}>
    <div className={styles.axis} aria-hidden="true"><span>{categoryLabel}</span><div>{[0, .5, 1].map(tick => <span key={tick} data-tick={tick} style={{ left: `${tick * 100}%` }}>{count(domain * tick)}</span>)}</div><span>Jumlah</span></div>
    <div role="list">{points.map(point => {
      const content = <><span data-outcome-label className={styles.label}>{point.label}</span><span className={styles.track} aria-hidden="true">{[0, .25, .5, .75, 1].map(tick => <b key={tick} style={{ left: `${tick * 100}%` }} />)}<i data-outcome-bar style={{ width: `${point.value / domain * 100}%` }} /></span><strong data-outcome-count>{count(point.value)}</strong></>;
      return <div role="listitem" key={point.label}>{onPoint ? <button type="button" className={styles.barRow} data-chart-category={point.label} data-selected={selection ? selection.category === point.label : undefined} aria-label={`${point.label}: ${count(point.value)} pendaftaran. Lihat data pembentuk`} onClick={event => { event.stopPropagation(); onPoint(point.label); }}>{content}</button> : <div className={styles.barRow}>{content}</div>}</div>;
    })}</div>
    <p className={styles.chartNote}>Snapshot SPARTA tersimpan; cutoff resmi belum tersedia, bukan cakupan tahun penuh. {overlapping ? "Pengelompokan awal; periksa alasan asli. Satu pendaftaran dapat masuk beberapa kelompok, sehingga angka antarbatang tidak boleh dijumlahkan." : `${categoryLabel === "Status sumber" ? "Status utama pada snapshot sumber." : "Jumlah ID pendaftaran unik pada snapshot sumber."} Pembatalan dan penolakan tidak otomatis berarti keterbatasan kemampuan laboratorium.`}</p>
  </div>;
}
