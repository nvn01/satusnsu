"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState, useTransition, type ReactNode } from "react";
import type { OverviewSummary } from "../lib/sistu-overview";
import { measurementOptions, scopeOptions } from "../lib/sistu-subscopes";
import { serviceFilterQuery, serviceOrderSource, serviceSubscopeQuery } from "../lib/service-subscopes";
import { useSistuRequest } from "../lib/use-sistu";
import styles from "./service-laboratories.module.css";

export default function ServiceSubscopes({ children, filters }: { children?: (field: string) => ReactNode; filters?: ReactNode } = {}) {
  const params = useSearchParams(), router = useRouter(), [pending, transition] = useTransition();
  const [expanded, setExpanded] = useState(Boolean(params.get("subscope") || params.get("measurement")));
  // This request supplies authorized laboratory and subscope choices only.
  // The child analytical queries remain the single source of visible counts.
  const query = serviceSubscopeQuery(params);
  const { data, error } = useSistuRequest<OverviewSummary>(query ? "/api/sistu/summary?" + query : null);
  const selected = data?.laboratories.find(item => item.id === query?.get("lab") || item.code === query?.get("lab"));
  const source = serviceOrderSource(params, selected);
  const subscope = params.get("subscope") || "", measurement = params.get("measurement") || "";
  const options = selected ? scopeOptions(data?.subscopes?.options || [], selected.id) : [];
  const measurements = selected ? measurementOptions(options, selected.id, subscope) : [];
  function filter(key: string, value: string) {
    if (key === "lab") setExpanded(false);
    const next = serviceFilterQuery(params.toString(), key, value);
    transition(() => router.replace("/services/laboratories" + (next.size ? "?" + next : ""), { scroll: false }));
  }
  return <>
    <section className={styles.controls} aria-label="Pilihan layanan laboratorium" aria-busy={pending}>
      {!query ? <div className={styles.error} role="alert">Pilihan laboratorium tidak dikenali. <button type="button" onClick={() => filter("lab", "")}>Seluruh laboratorium</button></div> : <>
        <div className={styles.row}>
          <label>Laboratorium<select aria-label="Laboratorium layanan" value={selected?.code || params.get("lab") || ""} disabled={pending || !data} onChange={event => filter("lab", event.target.value)}>
            <option value="">Seluruh laboratorium</option>
            {!data && params.get("lab") && <option value={params.get("lab")!}>Memuat laboratorium…</option>}
            {data?.laboratories.map(lab => <option key={lab.id} value={lab.code}>{lab.name.replace(/^Laboratorium\s+SNSU\s+/i, "")}</option>)}
          </select></label>
          {filters}
        </div>
        {error && <p className={styles.error} role="alert">{error}</p>}
        {selected && <details className={styles.subscopes} open={expanded} onToggle={event => setExpanded(event.currentTarget.open)}>
          <summary>Rinci sublingkup{subscope ? " · " + (options.find(item => item.code === subscope)?.name || (subscope === "unmapped" ? "Belum terpetakan" : subscope)) : ""}</summary>
          <div className={styles.row}>
            <label>Sublingkup<select aria-label="Sublingkup layanan" value={subscope} disabled={pending} onChange={event => filter("subscope", event.target.value)}>
              <option value="">Semua sublingkup</option>{options.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}<option value="unmapped">Belum terpetakan</option>
            </select></label>
            {measurements.length > 0 && <label>Detail pengukuran<select aria-label="Detail pengukuran layanan" value={measurement} disabled={pending || !subscope} onChange={event => filter("measurement", event.target.value)}>
              <option value="">Seluruh detail</option>{measurements.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}
            </select></label>}
            {subscope && <button type="button" className={styles.reset} disabled={pending} onClick={() => filter("subscope", "")}>Reset sublingkup</button>}
          </div>
        </details>}
      </>}
    </section>
    {query && source ? children?.(source.field || "") : query && !error ? <p role="status">Memuat laboratorium…</p> : null}
  </>;
}
