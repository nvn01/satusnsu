import DashboardSection from "./DashboardSection";
import styles from "./dashboard-loading.module.css";

const groups = [
  ["Pemantauan layanan · 2026", 2, "attention"], ["Sumber daya manusia", 2, "people"], ["Keuangan & indikator kinerja", 2, "finance"], ["Kegiatan ilmiah", 4, "scientific"],
  ["Riwayat sertifikat", 1, "history"], ["Volume layanan", 2, "services"], ["Proses kalibrasi", 2, "services"], ["Permohonan dan antrean layanan", 2, "services"],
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
