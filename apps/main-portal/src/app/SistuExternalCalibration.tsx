"use client";

import { useState } from "react";
import { externalCalibrationStages, externalCalibrationTotals, externalCalibrationValue,
  type ExternalCalibration, type ExternalCalibrationCost, type WorkflowEvidence } from "../lib/sistu-calibration-workflow";
import { scheduleCost } from "../lib/recalibration-calendar";
import SistuCalibrationProofs from "./SistuCalibrationProofs";
import SistuRupiahInput from "./SistuRupiahInput";
import styles from "./sistu.module.css";

export default function SistuExternalCalibration({ lab, value, evidence = [], disabled = false, onChange, onBusy }: { lab: string; value?: ExternalCalibration; evidence?: WorkflowEvidence[]; disabled?: boolean; onChange: (value: ExternalCalibration) => void; onBusy: (busy: boolean) => void }) {
  const current = externalCalibrationValue(value);
  const selectedStage = externalCalibrationStages.find(stage => stage.code === current.stage);
  const [addedEvidence, setAddedEvidence] = useState<WorkflowEvidence[]>([]), [proofBusy, setProofBusy] = useState(false);
  const totals = externalCalibrationTotals(current.costs);
  function field<K extends keyof ExternalCalibration>(key: K, next: ExternalCalibration[K]) { onChange({ ...current, [key]: next }); }
  function cost(key: ExternalCalibrationCost, next: number | null) { field("costs", { ...current.costs, [key]: next }); }
  const costField = (label: string, key: ExternalCalibrationCost) => <label>{label}<SistuRupiahInput aria-label={label} value={current.costs[key]} onChange={next => cost(key, next)} /></label>;
  return <section className={styles.section} aria-label="Proses rekalibrasi eksternal" data-external-calibration-stage={current.stage}>
    <h3>Rekalibrasi eksternal</h3><fieldset className={styles.fields} disabled={disabled || proofBusy}><div className={styles.formGrid}>
      <label>Tahap rekalibrasi eksternal<select value={current.stage} onChange={event => field("stage", event.target.value as ExternalCalibration["stage"])}><option value="UNKNOWN">Tahap belum diketahui</option>{externalCalibrationStages.map(stage => <option key={stage.code} value={stage.code}>{stage.label}</option>)}</select></label>
      {selectedStage && <label>{selectedStage.label} · tanggal<input type="date" min="1900-01-01" max="2200-12-31" value={current.dates[selectedStage.date]} onChange={event => field("dates", { ...current.dates, [selectedStage.date]: event.target.value })} /></label>}
    </div>
    <p className={styles.note}>Catat tahap dan tanggal yang diketahui. Tanggal lain, biaya, dan bukti dapat diperbarui di bagian berikut sesuai catatan yang tersedia.</p>
    <details className={styles.workSection}><summary>Tanggal dan pengiriman</summary>
      <div className={styles.formGrid}>{externalCalibrationStages.filter(stage => stage.code !== current.stage).map(stage => <label key={stage.code}>{stage.label} · tanggal<input type="date" min="1900-01-01" max="2200-12-31" value={current.dates[stage.date]} onChange={event => field("dates", { ...current.dates, [stage.date]: event.target.value })} /></label>)}
        <label>Forwarder pengiriman keluar<input value={current.outboundForwarder} maxLength={240} onChange={event => field("outboundForwarder", event.target.value)} /></label>
        <label>Forwarder pengiriman kembali<input value={current.returnForwarder} maxLength={240} onChange={event => field("returnForwarder", event.target.value)} /></label>
      </div>
    </details>
    <details className={styles.workSection}><summary>Rincian biaya rupiah</summary>
      <div className={styles.formGrid}>
        {costField("Estimasi biaya rekalibrasi", "estimate")}{costField("Biaya pada penawaran", "quotation")}
        {costField("Biaya kalibrasi aktual", "calibration")}{costField("Biaya pengiriman keluar aktual", "outboundShipping")}{costField("Biaya pengiriman kembali aktual", "returnShipping")}
      </div>
      <dl className={`${styles.facts} ${styles.externalCostTotals}`} aria-live="polite"><div><dt>Total pengiriman aktual</dt><dd data-external-total="shipping">{scheduleCost(totals.shipping)}</dd></div><div><dt>Total aktual · kalibrasi dan pengiriman</dt><dd data-external-total="actual">{scheduleCost(totals.actual)}</dd></div></dl>
      <p className={styles.note}>Total tersedia bila semua biaya penyusunnya diketahui. Nol perlu dicatat sebagai 0. Estimasi, penawaran, dan biaya sumber tidak masuk total aktual.</p>
    </details>
    </fieldset>
    <details className={styles.workSection}><summary>Bukti penawaran dan sertifikat ({current.proofs.length})</summary>
      <SistuCalibrationProofs lab={lab} proofs={current.proofs} evidence={[...evidence, ...addedEvidence]} disabled={disabled} onBusy={busy => { setProofBusy(busy); onBusy(busy); }} onChange={(proofs, added) => { if (added) setAddedEvidence(items => [...items, added]); field("proofs", proofs); }} />
    </details>
    {!value && <p className={styles.note}>Tahap dan rincian proses belum dicatat. Data sumber lama tetap tersedia melalui Edit rencana.</p>}
  </section>;
}
