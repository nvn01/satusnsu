import { useId, type ReactNode } from "react";
import styles from "./dashboard-section.module.css";

export default function DashboardSection({ title, children, className = "" }: { title: string; children: ReactNode; className?: string }) {
  const id = useId();
  return <section className={`${styles.section} ${className}`} aria-labelledby={id} data-dashboard-section={title}>
    <h2 id={id} className={styles.title}>{title}</h2>
    {children}
  </section>;
}
