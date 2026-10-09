"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Table2 } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import DashboardSection from "./DashboardSection";
import AnalysisPeriod, { type AnalysisPeriodData } from "./AnalysisPeriod";
import { useDashboardReady } from "./DashboardContent";
import { Diagram, type Chart } from "./RecordTable";
import { startPortalNavigation } from "./NavigationFeedback";
import styles from "./analysis-detail.module.css";
import mapStyles from "./customer-province-map.module.css";

export default function CustomerProvinceMap() {
  const router = useRouter();
  const [result, setResult] = useState<{ chart?: Chart; total?: number; period?: AnalysisPeriodData; error?: string } | null>(null);
  useDashboardReady("locations", result !== null);
  const href = "/services/customers?chart=customer-province-map&year=2026";
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?directorate=mrb&view=services&metric=locations&year=2026&group=Provinsi&chartType=map&pageSize=5", { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Peta belum dapat dimuat."); return body; })
      .then(body => { if (!controller.signal.aborted) setResult(body); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ error: cause.message }); });
    return () => controller.abort();
  }, []);
  const mapped = result?.chart?.points.reduce((sum, point) => sum + point.value, 0) ?? 0;
  return <DashboardSection title="Sebaran pelanggan MRB">
    <article className={styles.overviewCard} aria-busy={!result}>
      <h3>Sebaran permohonan pelanggan per provinsi · 2026</h3>
      <AnalysisPeriod period={result?.period} unit={result?.chart?.valueLabel} />
      <p className={styles.note}>Permohonan kalibrasi dari seluruh laboratorium MRB, berdasarkan alamat pelanggan. Jumlah permohonan, bukan pelanggan unik.</p>
      {result?.chart ? <><div className={mapStyles.viewport} tabIndex={0} role="region" aria-label="Peta provinsi pelanggan, dapat digeser"><Diagram chart={result.chart} onPoint={() => { startPortalNavigation(href); router.push(href); }} /></div><p className={styles.note}>{mapped.toLocaleString("id-ID")} dari {(result.total ?? 0).toLocaleString("id-ID")} permohonan berhasil dipetakan. Alamat yang belum dikenali tersedia pada Lihat data.</p></> : <p role={result?.error ? "alert" : "status"}>{result?.error ?? "Memuat peta pelanggan…"}</p>}
      <Link href={href} className={styles.openDetail}><Table2 size={15} aria-hidden="true" />Lihat data provinsi pelanggan</Link>
    </article>
  </DashboardSection>;
}
