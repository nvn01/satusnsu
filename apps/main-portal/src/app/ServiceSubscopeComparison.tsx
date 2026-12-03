"use client";

import { useEffect, useState } from "react";
import Link from "./PortalRouting";
import { useSearchParams } from "./PortalRouting";
import { ArrowRight, Table2 } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { serviceComparisonHref, serviceComparisonSource } from "../lib/service-subscopes";
import styles from "./service-laboratories.module.css";

type Row = { code: string; name: string; requests: number; certificates: number };
export default function ServiceSubscopeComparison({ laboratory, options }: { laboratory: { id: string; code: string }; options: { code: string; name: string }[] }) {
  const params = useSearchParams();
  const choices = [...options, { code: "unmapped", name: "Belum terpetakan" }];
  const queries = choices.map(row => ({ ...row, queries: (["requests", "certificates"] as const).map(metric => "/api/table-view?" + new URLSearchParams(serviceComparisonSource(params, laboratory, metric, row.code) || {})) }));
  const identity = JSON.stringify(queries);
  const [state, setState] = useState<{ identity: string; rows?: Row[]; error?: string }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    const selections = JSON.parse(identity) as typeof queries;
    const tasks = selections.flatMap(row => row.queries);
    const totals = Array<number>(tasks.length);
    let cursor = 0;
    async function worker() {
      while (cursor < tasks.length) {
        const index = cursor++;
        const response = await apiFetch(tasks[index], { cache: "no-store", signal: controller.signal });
        const body = await response.json();
        if (!response.ok || !Number.isInteger(body.total) || body.total < 0) throw Error(body.error || "Perbandingan belum dapat dimuat.");
        totals[index] = body.total;
      }
    }
    void Promise.all(Array.from({ length: Math.min(3, tasks.length) }, worker)).then(() => {
      if (!controller.signal.aborted) setState({ identity, rows: selections.map((row, i) => ({ code: row.code, name: row.name, requests: totals[i * 2], certificates: totals[i * 2 + 1] })) });
    }).catch(error => { if (!controller.signal.aborted) setState({ identity, error: error instanceof Error ? error.message : "Perbandingan belum dapat dimuat." }); });
    return () => controller.abort();
  }, [identity, revision]);
  const current = state?.identity === identity ? state : undefined;
  if (current?.error) return <p role="alert" className={styles.error}>{current.error} <button type="button" onClick={() => setRevision(value => value + 1)}>Coba lagi</button></p>;
  if (!current?.rows) return <p role="status">Memuat perbandingan sublingkup…</p>;
  const rows = current.rows.filter(row => row.code !== "unmapped" || row.requests > 0 || row.certificates > 0);
  return <div className={styles.comparison} aria-label="Perbandingan sublingkup">
    {(["requests", "certificates"] as const).map(metric => {
      const max = Math.max(1, ...rows.map(row => row[metric]));
      return <article className={styles.card} key={metric}>
        <h2>{metric === "requests" ? "Permohonan" : "Sertifikat"} per sublingkup</h2>
        <div className={styles.bars}>{rows.map(row => <Link key={row.code} className={styles.bar} href={serviceComparisonHref(params, laboratory, metric, row.code)} aria-label={`${row.name}: ${row[metric].toLocaleString("id-ID")} ${metric === "requests" ? "permohonan" : "sertifikat"}. Lihat data.`}><span>{row.name}</span><span className={styles.track} aria-hidden="true"><i style={{ width: row[metric] / max * 100 + "%" }} /></span><strong>{row[metric].toLocaleString("id-ID")}</strong></Link>)}</div>
        <Link className={styles.openData} href={serviceComparisonHref(params, laboratory, metric)}><Table2 size={15} aria-hidden="true" />Lihat data<ArrowRight size={14} aria-hidden="true" /></Link>
      </article>;
    })}
  </div>;
}
