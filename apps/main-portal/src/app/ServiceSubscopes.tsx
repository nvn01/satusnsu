"use client";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, useTransition, type ReactNode } from "react";
import type { OverviewSummary } from "../lib/sistu-overview";
import { changeSubscopeFilter } from "../lib/sistu-subscopes";
import { serviceInsightMonths, serviceOrderSource, serviceSubscopeQuery } from "../lib/service-subscopes";
import { monthLabels } from "../lib/sistu";
import { useSistuRequest } from "../lib/use-sistu";
import SistuSubscopes, { SubscopeFilters } from "./SistuSubscopes";
import RecordTable from "./RecordTable";
import MrbVisual from "./MrbVisual";
import styles from "./sistu.module.css";

export default function ServiceSubscopes({ children }: { children?: (field: string) => ReactNode } = {}) {
  const params = useSearchParams(), router = useRouter(), [pending, transition] = useTransition();
  const [orders, setOrders] = useState(false);
  const query = serviceSubscopeQuery(params);
  const { data, error } = useSistuRequest<OverviewSummary>(query ? "/api/sistu/summary?" + query : null);
  const selected = data?.laboratories.find(item => item.id === query?.get("lab") || item.code === query?.get("lab"));
  const source = serviceOrderSource(params, selected);
  const monthly = serviceInsightMonths(data?.subscopes?.monthly || []);
  function filter(key: string, value: string) { const next = changeSubscopeFilter(params.toString(), key, value); transition(() => router.replace("/services/laboratories?" + next, { scroll: false })); }
  return <><section className={`${styles.page} ${styles.overviewPanel}`} aria-label="Layanan menurut sublingkup">
    {!query ? <div className={styles.error} role="alert"><p>Pilihan laboratorium tidak dikenali.</p><button className={styles.button} type="button" onClick={() => filter("lab", "")}>Pilih kembali laboratorium</button></div> : error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat layanan per sublingkup…</p> : <>
      <div className={styles.filterBar}><SubscopeFilters options={data.subscopes?.options || []} lab={selected?.id || ""} pending={pending} onChange={filter}><label>Laboratorium<select value={selected?.code || ""} disabled={pending} onChange={event => filter("lab", event.target.value)}><option value="">Seluruh laboratorium pada cakupan ini</option>{data.laboratories.map(lab => <option key={lab.id} value={lab.code}>{lab.name}</option>)}</select></label></SubscopeFilters></div>
      <div className={styles.sectionHead}><h2>Insight layanan{selected ? " · " + selected.name : " · seluruh laboratorium"}</h2><p className={styles.note}>{data.subscopes?.options.find(item => item.code === params.get("subscope") && (!selected || item.laboratoryId === selected.id))?.name || (params.get("subscope") === "unmapped" ? "Belum terpetakan" : "Semua sublingkup")}{params.get("measurement") ? " · " + (data.subscopes?.options.flatMap(item => item.measurements).find(item => item.code === params.get("measurement"))?.name || params.get("measurement")) : ""}</p></div>
      <SistuSubscopes data={data.subscopes} lab={selected?.id || ""} year={query.get("year") || "2026"} presentation="services" />
      {monthly.length > 0 && <div className={styles.chartGrid} aria-label="Perkembangan layanan sesuai pilihan">{(["requests", "certificates"] as const).map((metric, index) => <figure key={metric} className={styles.chartFigure}><figcaption>{metric === "requests" ? "Permohonan per bulan" : "Sertifikat per bulan"}<small>{metric === "requests" ? "Tanggal daftar · ID permohonan" : "Tanggal pengesahan · nomor sertifikat"}</small></figcaption><MrbVisual overview plot={{ id: "subscope-monthly-" + metric, title: metric === "requests" ? "Permohonan per bulan" : "Sertifikat per bulan", type: "line", unit: metric === "requests" ? "permohonan" : "sertifikat", note: "Periode tanpa observasi tetap kosong. Permohonan dan sertifikat mengikuti kohort tanggal berbeda.", categories: monthLabels.slice(1), series: monthly.map((row, i) => ({ label: String(row.year), color: ["056992", "547d70", "7273a5", "4f86a6"][i % 4], values: row[metric] })) }} /><p className={styles.note}>{index === 0 ? "Permohonan masuk dan sertifikat terbit bukan rasio penyelesaian satu kohort." : `Pengesahan terakhir pada pilihan ini: ${data.subscopes?.periods.certificateThrough || "belum tersedia"}. Cutoff sumber: ${data.subscopes?.periods.sourceCutoff || "belum diketahui"}.`}</p></figure>)}</div>}
      {source && <div className={styles.actions}><button className={styles.button} type="button" onClick={() => setOrders(!orders)} aria-expanded={orders}>{orders ? "Tutup permohonan & alat" : "Lihat permohonan & alat"}</button></div>}
      {orders && source && <RecordTable key={JSON.stringify(source)} source={source} description="Permohonan dan alat pada sublingkup pilihan" initialGroup="Alat / Skema" explorable />}
    </>}
  </section>{data && !error && source && children?.(source.field || "")}</>;
}
