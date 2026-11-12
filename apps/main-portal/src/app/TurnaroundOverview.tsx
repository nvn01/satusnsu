"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import type { ComponentProps } from "react";
import { serviceStandardMode } from "../lib/service-standards";
import PostponementExplorer from "./PostponementExplorer";
import ServiceStandards from "./ServiceStandards";
import styles from "./service-standards.module.css";

export default function TurnaroundOverview(props: ComponentProps<typeof PostponementExplorer>) {
  const params = useSearchParams();
  const available = props.lab === "massa" && props.page.charts.some(chart => chart.source.metric === "service-standards");
  if (!available) return <PostponementExplorer {...props} />;
  const filtered = !!(props.serviceContext?.subscope || props.serviceContext?.measurement || props.serviceContext?.customerType);
  const mode = serviceStandardMode(params.get("tat"), filtered, !!props.initialSelection);
  function href(value: string) {
    const query = new URLSearchParams(params);
    query.set("tat", value);
    query.delete("chart");
    if (value === "standards") query.delete("explore");
    return "/services/turnaround-time?" + query;
  }
  return <>
    <nav className={styles.tabs} aria-label="Tampilan Turnaround Time">
      <Link href={href("standards")} aria-current={mode === "standards" ? "page" : undefined}>Standar Layanan</Link>
      <Link href={href("targets")} aria-current={mode === "targets" ? "page" : undefined}>Pengunduran target</Link>
    </nav>
    {mode === "standards" ? <ServiceStandards year={props.year} renderScopeFilters={props.renderScopeFilters} serviceContext={props.serviceContext} /> : <PostponementExplorer {...props} />}
  </>;
}
