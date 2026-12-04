"use client";
import type { ReactNode } from "react";
import Link from "./PortalRouting";
import { useRouter } from "./PortalRouting";
import { ArrowRight, Table2 } from "lucide-react";
import DashboardChartPreview from "./DashboardChartPreview";
import { startPortalNavigation } from "./NavigationFeedback";
import styles from "./analysis-detail.module.css";

// Same card, heading, diagram surface and data footer as OverviewChart.
export default function InsightWidget({ title, href, children, chart, interactive = false, className = "", onOpen, openDisabled = false }: { title: string; href: string; children: ReactNode; chart?: string; interactive?: boolean; className?: string; onOpen?: () => void; openDisabled?: boolean }) {
  const router = useRouter();
  return <article className={`${styles.overviewCard} ${className}`} data-chart={chart} data-insight-widget>
    <h3>{onOpen ? <button className={styles.widgetTitle} type="button" disabled={openDisabled} onClick={onOpen}>{title}</button> : <Link href={href}>{title}</Link>}</h3>
    {interactive ? <div className={styles.overviewVisual}>{children}</div> : <DashboardChartPreview className={styles.overviewVisual} label={title} onOpen={() => { startPortalNavigation(href); router.push(href); }}>{children}</DashboardChartPreview>}
    {onOpen ? <button type="button" className={`${styles.openDetail} ${styles.widgetOpen}`} disabled={openDisabled} onClick={onOpen} aria-label={"Lihat data " + title}><Table2 size={15} aria-hidden="true" />Lihat data<ArrowRight size={14} aria-hidden="true" /></button>
      : <Link href={href} className={styles.openDetail} aria-label={"Lihat data " + title}><Table2 size={15} aria-hidden="true" />Lihat data<ArrowRight size={14} aria-hidden="true" /></Link>}
  </article>;
}
