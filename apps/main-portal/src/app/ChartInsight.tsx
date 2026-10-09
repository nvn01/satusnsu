import type { ReactNode } from "react";
import type { ChartInsight as Insight } from "../lib/chart-insight";
import styles from "./chart-insight.module.css";

export function InsightHeading({ title, insight, children, id }: { title: string; insight?: Insight; children?: ReactNode; id?: string }) {
  return <div className={styles.heading}>{insight && <p className={styles.subject}>{title}</p>}<h3 id={id}>{insight?.headline ?? title}</h3>{children}</div>;
}

export default function ChartInsight({ insight, children, wide = false }: { insight?: Insight; children: ReactNode; wide?: boolean }) {
  return <div className={`${styles.layout} ${wide ? styles.wide : ""}`} data-chart-insight-layout>
    <div className={styles.visual}>{children}</div>
    {insight && <aside className={styles.insight} aria-label="Inti temuan grafik"><span>Inti temuan</span><p>{insight.detail}</p>{insight.action && <p className={styles.action}>{insight.action}</p>}</aside>}
  </div>;
}
