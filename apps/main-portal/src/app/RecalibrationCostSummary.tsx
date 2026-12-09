"use client";

import { useId, useState } from "react";
import { annualRecalibrationCosts, recalibrationBarWidth, recalibrationCostBases, recalibrationCostLabel, type RecalibrationCostBasis } from "../lib/recalibration-costs";
import type { RecalibrationSchedule } from "../lib/recalibration-calendar";
import styles from "./recalibration-calendar.module.css";

export default function RecalibrationCostSummary({ items, year }: { items: RecalibrationSchedule[]; year: number }) {
  const title = useId();
  const [basis, setBasis] = useState<RecalibrationCostBasis>("REALIZATION");
  const groups = annualRecalibrationCosts(items, year, basis);
  const total = groups.reduce<bigint | null>((sum, group) => group.amount === null ? sum : (sum ?? BigInt(0)) + group.amount, null);
  const maximum = groups.reduce((max, group) => group.amount !== null && group.amount > max ? group.amount : max, BigInt(0));
  const count = groups.reduce((sum, group) => sum + group.count, 0), known = groups.reduce((sum, group) => sum + group.known, 0);
  const complete = groups.reduce((sum, group) => sum + group.complete, 0), partial = groups.reduce((sum, group) => sum + group.partial, 0);
  return <section className={styles.costSummary} aria-labelledby={title} data-recalibration-cost-summary>
    <header className={styles.costHeading}><div><h3 id={title}>Biaya rekalibrasi per lab</h3><p>{year ? "Tahun jadwal " + year : "Periode belum tercatat"} · mengikuti filter di atas</p></div>
      <label>Dasar biaya<select value={basis} onChange={event => setBasis(event.target.value as RecalibrationCostBasis)}>{Object.entries(recalibrationCostBases).map(([key, value]) => <option key={key} value={key}>{value.label}</option>)}</select></label>
    </header>
    <p className={styles.costDescription}>{recalibrationCostBases[basis].description}</p>
    {groups.length ? <>
      <dl className={styles.costMetrics} aria-live="polite"><div><dt>{basis === "PROCESS" ? "Subtotal aktual tercatat" : "Total " + recalibrationCostBases[basis].label.toLocaleLowerCase("id-ID")}</dt><dd>{recalibrationCostLabel(total)}</dd></div><div><dt>Rencana dengan nominal</dt><dd>{known}<small> dari {count} rencana</small></dd></div><div><dt>Belum ada nominal pada pilihan ini</dt><dd>{count - known}<small> rencana</small></dd></div></dl>
      <ul className={styles.costRows} aria-label={recalibrationCostBases[basis].label + " per laboratorium"}>{groups.map(group => <li key={group.laboratoryId}>
        <div className={styles.costLab}><strong>{group.labName.replace(/^Laboratorium(?: SNSU)?\s+/, "")}</strong><small>{group.known}/{group.count} rencana memiliki nominal{basis === "PROCESS" && ` · ${group.complete} lengkap, ${group.partial} parsial`}</small></div>
        <div className={styles.costTrack} data-missing={group.amount === null || undefined} aria-hidden="true"><span style={{ width: recalibrationBarWidth(group.amount, maximum) + "%" }} /></div>
        <strong className={styles.costAmount}>{recalibrationCostLabel(group.amount)}</strong>
      </li>)}</ul>
      {basis === "PROCESS" && <p className={styles.costFootnote}>{complete} rencana memiliki ketiga biaya aktual; {partial} rencana masih parsial. Subtotal belum menjadi total biaya lengkap untuk rencana yang parsial.</p>}
    </> : <p className={styles.empty}>Belum ada rencana pada tahun dan filter yang dipilih.</p>}
    <p className={styles.costFootnote}>Satu rencana gabungan dihitung sekali. Pilihan biaya ditampilkan terpisah, tidak dijumlahkan. Tahun mengacu pada jadwal, bukan tanggal pembayaran.</p>
  </section>;
}
