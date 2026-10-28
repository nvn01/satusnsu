"use client";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, useTransition, type ReactNode } from "react";
import type { OverviewSummary } from "../lib/sistu-overview";
import { changeSubscopeFilter } from "../lib/sistu-subscopes";
import { serviceOrderSource, serviceSubscopeQuery } from "../lib/service-subscopes";
import { useSistuRequest } from "../lib/use-sistu";
import SistuSubscopes, { SubscopeFilters } from "./SistuSubscopes";
import RecordTable from "./RecordTable";
import styles from "./sistu.module.css";

export default function ServiceSubscopes({ children }: { children?: (field: string) => ReactNode } = {}) {
  const params = useSearchParams(), router = useRouter(), [pending, transition] = useTransition();
  const [orders, setOrders] = useState(false);
  const query = serviceSubscopeQuery(params);
  const { data, error } = useSistuRequest<OverviewSummary>(query ? "/api/sistu/summary?" + query : null);
  const selected = data?.laboratories.find(item => item.id === query?.get("lab") || item.code === query?.get("lab"));
  const source = serviceOrderSource(params, selected);
  function filter(key: string, value: string) { const next = changeSubscopeFilter(params.toString(), key, value); transition(() => router.replace("/services/laboratories?" + next, { scroll: false })); }
  return <><section className={`${styles.page} ${styles.overviewPanel}`} aria-label="Layanan menurut sublingkup">
    {!query ? <p className={styles.error} role="alert">Pilihan laboratorium tidak dikenali. Pilih kembali laboratorium pada halaman ini.</p> : error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat layanan per sublingkup…</p> : <>
      <SubscopeFilters options={data.subscopes?.options || []} lab={selected?.id || ""} pending={pending} onChange={filter} />
      <SistuSubscopes data={data.subscopes} lab={selected?.id || ""} year={query.get("year") || "2026"} presentation="services" />
      {source && <div className={styles.actions}><button className={styles.button} type="button" onClick={() => setOrders(!orders)} aria-expanded={orders}>{orders ? "Tutup permohonan & alat" : "Lihat permohonan & alat"}</button></div>}
      {orders && source && <RecordTable key={JSON.stringify(source)} source={source} description="Permohonan dan alat pada sublingkup pilihan" initialGroup="Alat / Skema" explorable />}
    </>}
  </section>{data && !error && source && children?.(source.field || "")}</>;
}
