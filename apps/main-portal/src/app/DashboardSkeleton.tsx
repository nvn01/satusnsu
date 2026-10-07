import DashboardSection from "./DashboardSection";
import styles from "./dashboard-loading.module.css";

const groups = [
  ["Sumber daya manusia", 4], ["Keuangan & indikator kinerja", 2], ["Kegiatan ilmiah", 4],
  ["Riwayat sertifikat", 1], ["Volume layanan", 2], ["Proses kalibrasi", 2], ["Permohonan dan antrean layanan", 2],
] as const;

export default function DashboardSkeleton() {
  return <div role="status" aria-label="Memuat dashboard" className={styles.skeleton}>
    <span className={styles.caption}>Memuat dashboard…</span>
    <div className={styles.heading} aria-hidden="true"><i /><i /></div>
    {groups.map(([title, count]) => <DashboardSection key={title} title={title}>
      <div className={styles.grid} data-count={count} aria-hidden="true">{Array.from({ length: count }, (_, index) => <div className={styles.card} key={index}><i className={styles.label} /><div className={styles.plot}><i /><i /><i /><i /><i /></div><i className={styles.footer} /></div>)}</div>
    </DashboardSection>)}
  </div>;
}
