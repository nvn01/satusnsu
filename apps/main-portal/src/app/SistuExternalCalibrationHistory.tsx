import Link from "./PortalRouting";
import { scheduleCost } from "../lib/recalibration-calendar";
import { sistuDate } from "../lib/sistu";
import { evidenceDestination } from "../lib/sistu-capabilities";
import { externalCalibrationStages, externalCalibrationTotals, externalCalibrationValue, type ExternalCalibration, type ExternalCalibrationCost, type WorkflowEvidence } from "../lib/sistu-calibration-workflow";
import styles from "./sistu.module.css";

export default function SistuExternalCalibrationHistory({ lab, value, evidence = [], inPlan = false }: { lab: string; value?: ExternalCalibration; evidence?: WorkflowEvidence[]; inPlan?: boolean }) {
  const process = externalCalibrationValue(value), totals = externalCalibrationTotals(process.costs);
  const costs: [ExternalCalibrationCost, string][] = [["estimate", "Estimasi biaya rekalibrasi"], ["quotation", "Biaya pada penawaran"], ["calibration", "Biaya kalibrasi aktual"], ["outboundShipping", "Biaya pengiriman keluar aktual"], ["returnShipping", "Biaya pengiriman kembali aktual"]];
  return <>
    {!inPlan && <p>Total aktual: {scheduleCost(totals.actual)} · {process.proofs.length} versi bukti</p>}
    <details className={styles.workSection}><summary>{inPlan ? `Rincian proses dan bukti (${process.proofs.length})` : "Rincian proses pada versi ini"}</summary>
      <dl className={styles.facts}>{externalCalibrationStages.map(stage => <div key={stage.code}><dt>{stage.label} · tanggal</dt><dd data-history-date={stage.date}>{process.dates[stage.date] ? sistuDate(process.dates[stage.date]) : "Belum tercatat"}</dd></div>)}
        <div><dt>Forwarder pengiriman keluar</dt><dd>{process.outboundForwarder || "Belum tercatat"}</dd></div>
        <div><dt>Forwarder pengiriman kembali</dt><dd>{process.returnForwarder || "Belum tercatat"}</dd></div>
        {costs.map(([key, label]) => <div key={key}><dt>{label}</dt><dd data-history-cost={key}>{scheduleCost(process.costs[key])}</dd></div>)}
        <div><dt>Total pengiriman aktual</dt><dd data-history-total="shipping">{scheduleCost(totals.shipping)}</dd></div>
        <div><dt>Total aktual · kalibrasi dan pengiriman</dt><dd data-history-total="actual">{scheduleCost(totals.actual)}</dd></div>
      </dl>
      <p className={styles.note}>Estimasi, penawaran, dan biaya sumber tidak masuk total aktual.</p>
      {process.proofs.length ? <ul className={styles.reviewList}>{process.proofs.map(proof => {
        const target = evidence.find(item => item.purpose === proof.purpose && item.documentVersionId === proof.documentVersionId)?.target;
        return <li key={proof.purpose + ":" + proof.documentVersionId}><div><strong>{proof.purpose === "QUOTATION" ? "Penawaran" : "Sertifikat"} · {target?.title || "Versi bukti tersimpan"}</strong>
          <p>{target?.label || proof.documentVersionId}{proof.section && " · " + proof.section}</p>
          {target && <Link href={evidenceDestination(target, lab)} target="_blank" rel="noopener noreferrer">Buka versi bukti ↗</Link>}
        </div></li>;
      })}</ul> : <p className={styles.note}>Belum ada versi bukti yang ditautkan pada versi ini.</p>}
    </details>
  </>;
}
