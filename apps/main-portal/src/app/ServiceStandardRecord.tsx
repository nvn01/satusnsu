import { serviceStandardDate as day, serviceStandardLabels, serviceStandardTargetDirection, type ServiceStandardOrder } from "../lib/service-standards";
import styles from "./service-standard-record.module.css";

const milestones = [
  ["tgl_konfirmasi_pendaftaran", "Konfirmasi pendaftaran"], ["tgl_terima_upk", "Penerimaan UPK"],
  ["tgl_terima_lab", "Penerimaan lab"], ["tgl_ukur_mulai", "Mulai pengukuran"], ["tgl_ukur_selesai", "Selesai pengukuran"],
  ["tgl_laporan_selesai", "Selesai laporan"], ["tgl_penyeliaan", "Penyeliaan"], ["tgl_draft_sertifikat", "Draf sertifikat"],
  ["tgl_verifikasi", "Verifikasi"], ["tgl_persetujuan", "Persetujuan"], ["tgl_pengesahan", "Pengesahan"],
];

export default function ServiceStandardRecord({ order }: { order: ServiceStandardOrder }) {
  return <div className={styles.record} data-service-standard-record>
    <p className={styles.context}>{order.laboratory || "Laboratorium belum terpetakan"} · daftar {day(order.registered)} · {order.sourceStatus || "Status belum tercatat"}</p>
    <section aria-label="Target dan realisasi per tahap"><h3>Target dan realisasi per tahap</h3>
      <div className={styles.stages}>{serviceStandardLabels.map((label, i) => {
        const observation = order.monitoring.find(item => item.stage === String(i + 1));
        return <div key={label} className={styles.stage} data-late={observation?.status === "Terlambat"}>
          <strong>{label === "Kalab" ? "Kepala laboratorium" : label}</strong><span>{observation?.status || "Monitoring belum tercatat"}</span>
          <small>{observation ? `Target ${observation.target} hari · realisasi ${observation.realization} hari` : "Target dan realisasi belum tercatat"}</small>
        </div>;
      })}</div>
      <p className={styles.note}>Target dan status mengikuti monitoring SPARTA. Kalender perhitungan dan setiap putaran review belum dapat dipastikan dari angka ini.</p>
    </section>
    <section aria-label="Riwayat perubahan target"><h3>Perubahan target dan alasan</h3>
      <p className={styles.note}>Tahap terlambat dan perubahan target pada order yang sama belum membuktikan hubungan sebab. Posisi tanggal di bawah bukan penetapan tahap pemicu atau petugas yang bertanggung jawab.</p>
      {order.targetChanges?.length ? <ol className={styles.history}>{order.targetChanges.map(change => <li key={change.sourceId}>
        <div className={styles.changeHeading}><strong>{day(change.changedOn)}</strong><span>{serviceStandardTargetDirection(change.oldTarget, change.newTarget)}</span></div>
        <p>{day(change.oldTarget)} → {day(change.newTarget)}</p>
        <p className={styles.reason}>{change.reason || "Alasan belum tercatat"}</p>
        <p className={styles.note}>Posisi tanggal: {change.timingContext || "Belum dapat dipastikan dari tanggal proses"}.</p>
        <small>{change.approval || "Persetujuan belum tercatat"} · ID perubahan {change.sourceId}{change.processedAt ? ` · diproses ${change.processedAt}` : ""}</small>
      </li>)}</ol> : <p>Belum ada perubahan target tercatat pada snapshot ini.</p>}
    </section>
    <section aria-label="Tanggal proses tercatat"><h3>Tanggal proses tercatat</h3>
      <dl className={styles.milestones}><div><dt>Target selesai terakhir</dt><dd>{day(order.milestones.tgl_target_selesai)}</dd></div>{milestones.map(([field, label]) => <div key={field}><dt>{label}</dt><dd>{day(order.milestones[field])}</dd></div>)}</dl>
    </section>
  </div>;
}
