import styles from "./dashboard-loading.module.css";

export default function PageSkeleton() {
  return <div className={styles.skeleton} role="status" aria-label="Memuat halaman" aria-busy="true">
    <span className={styles.caption}>Memuat halaman…</span>
    <div className={styles.heading} aria-hidden="true"><i /><i /></div>
    <div className={styles.grid} aria-hidden="true">{[0, 1].map(index => <div className={styles.card} key={index}><i className={styles.label} /><div className={styles.plot}><i /><i /><i /><i /><i /></div></div>)}</div>
  </div>;
}
