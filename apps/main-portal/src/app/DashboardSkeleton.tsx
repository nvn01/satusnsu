import DashboardSection from "./DashboardSection";
import styles from "./dashboard-loading.module.css";

const groups = [
  ["Layanan yang perlu perhatian", 4, "services"], ["Keuangan & indikator kinerja", 2, "finance"],
  ["Riwayat sertifikat", 1, "history"],
] as const;

export default function DashboardSkeleton() {
  return <div role="status" aria-label="Memuat dashboard" className={styles.skeleton}>
    <span className={styles.caption}>Memuat dashboard…</span>
    <div className={styles.heading} aria-hidden="true"><i /><i /></div>
    {groups.map(([title, count, layout]) => <DashboardSection key={title} title={title}>
      <div className={styles.grid} data-count={count} data-layout={layout} aria-hidden="true">{Array.from({ length: count }, (_, index) => <div className={styles.card} key={index}><i className={styles.label} /><div className={styles.plot}><i /><i /><i /><i /><i /></div><i className={styles.footer} /></div>)}</div>
    </DashboardSection>)}
  </div>;
}
