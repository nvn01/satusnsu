"use client";

import { useRouter, useSearchParams } from "./PortalRouting";
import { useId, useTransition, type ReactNode } from "react";
import type { OverviewSummary } from "../lib/sistu-overview";
import { measurementOptions, scopeOptions } from "../lib/sistu-subscopes";
import { SERVICE_COMPARE_VALUE, serviceFilterQuery, serviceOrderSource, serviceSubscopeQuery } from "../lib/service-subscopes";
import { useSistuRequest } from "../lib/use-sistu";
import styles from "./service-laboratories.module.css";
import ServiceSubscopeComparison from "./ServiceSubscopeComparison";

export type RenderScopeFilters = (additional: ReactNode) => ReactNode;

export default function ServiceSubscopes({ children, filters, path = "/services/laboratories", allowComparison = true, inline = false, compact = false, overviewOnScope }: {
  children?: (field: string, renderFilters?: RenderScopeFilters) => ReactNode;
  filters?: ReactNode;
  path?: string;
  allowComparison?: boolean;
  inline?: boolean;
  compact?: boolean;
  overviewOnScope?: "lab" | "subscope";
} = {}) {
  const params = useSearchParams(), router = useRouter(), [pending, transition] = useTransition();
  const filterID = useId(), errorID = filterID + "-error";
  // This request supplies authorized laboratory and subscope choices only.
  // The child analytical queries remain the single source of visible counts.
  const query = serviceSubscopeQuery(params);
  query?.delete("subscope"); query?.delete("measurement");
  const { data, error } = useSistuRequest<OverviewSummary>(query ? "/api/sistu/summary?" + query : null);
  const selected = data?.laboratories.find(item => item.id === query?.get("lab") || item.code === query?.get("lab"));
  const source = serviceOrderSource(params, selected);
  const subscope = params.get("subscope") || "", measurement = params.get("measurement") || "";
  const options = selected ? scopeOptions(data?.subscopes?.options || [], selected.id) : [];
  const measurements = selected ? measurementOptions(options, selected.id, subscope) : [];
  const unavailableSubscope = selected && subscope && subscope !== "unmapped" && !options.some(item => item.code === subscope);
  const unavailableMeasurement = selected && measurement && !measurements.some(item => item.code === measurement);
  const compareRequested = allowComparison && !!params.get("lab") && params.get("compare") === "subscopes" && !params.get("chart");
  const comparing = !!selected && compareRequested;
  const compactWide = compact && [selected?.name.replace(/^Laboratorium\s+SNSU\s+/i, "") || "Seluruh laboratorium", options.find(option => option.code === subscope)?.name || "Semua sublingkup"].some(label => label.length > 20);
  function filter(key: string, value: string) {
    const next = serviceFilterQuery(params.toString(), key, value);
    if (overviewOnScope && (next.has("subscope") || overviewOnScope === "lab" && (key === "lab" || next.has("lab")))) {
      next.delete("chart");
      next.delete("backlogScope");
      next.delete("backlogPublication");
    }
    transition(() => router.replace(path + (next.size ? "?" + next : ""), { scroll: false }));
  }
  const renderFilters = (additional?: ReactNode) => (
    <section className={`${styles.controls} ${compact ? styles.compact : ""}`} data-wide-selection={compactWide} aria-label="Pilihan layanan laboratorium" aria-busy={pending}>
      {!query ? <div className={styles.error} role="alert">Pilihan laboratorium tidak dikenali. <button type="button" onClick={() => filter("lab", "")}>Seluruh laboratorium</button></div> : <>
        <div className={styles.row + (inline ? " " + styles.inlineRow : "")} inert={inline && pending}>
          <label htmlFor={filterID + "-lab"}>Laboratorium<select id={filterID + "-lab"} aria-label="Laboratorium layanan" aria-describedby={error ? errorID : undefined} value={selected?.code || params.get("lab") || ""} disabled={pending || !data} onChange={event => filter("lab", event.target.value)}>
            <option value="">Seluruh laboratorium</option>
            {!data && params.get("lab") && <option value={params.get("lab")!}>Memuat laboratorium…</option>}
            {data?.laboratories.map(lab => <option key={lab.id} value={lab.code}>{lab.name.replace(/^Laboratorium\s+SNSU\s+/i, "")}</option>)}
          </select></label>
            <label htmlFor={filterID + "-subscope"}>Sublingkup<select id={filterID + "-subscope"} aria-label="Sublingkup layanan" aria-invalid={!!unavailableSubscope} aria-describedby={error ? errorID : undefined} value={comparing ? SERVICE_COMPARE_VALUE : subscope} disabled={pending || !selected} onChange={event => filter("subscope", event.target.value)}>
              {!selected ? <option value={subscope}>{subscope ? "Memuat sublingkup…" : "Pilih laboratorium"}</option> : <><option value="">Semua sublingkup</option>{allowComparison && <option value={SERVICE_COMPARE_VALUE}>Bandingkan sublingkup</option>}{unavailableSubscope && <option value={subscope}>Pilihan tidak tersedia ({subscope})</option>}{options.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}<option value="unmapped">Belum terpetakan</option></>}
            </select></label>
            {(measurements.length > 0 || unavailableMeasurement) && <label htmlFor={filterID + "-measurement"}>Detail pengukuran<select id={filterID + "-measurement"} aria-label="Detail pengukuran layanan" aria-invalid={!!unavailableMeasurement} aria-describedby={error ? errorID : undefined} value={measurement} disabled={pending || !selected} onChange={event => filter("measurement", event.target.value)}>
              <option value="">Seluruh detail</option>{unavailableMeasurement && <option value={measurement}>Pilihan tidak tersedia ({measurement})</option>}{measurements.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}
            </select></label>}
          {filters}
          {additional}
        </div>
        {error && <p id={errorID} className={styles.error} role="alert">{error}</p>}
      </>}
    </section>
  );
  const embedded = inline && !!query && !!source && !compareRequested;
  return <>
    {!embedded && renderFilters()}
    {compareRequested && query ? selected ? <ServiceSubscopeComparison laboratory={selected} options={options} /> : <p role="status">Memuat perbandingan sublingkup…</p> : query && source ? children?.(source.field || "", embedded ? renderFilters : undefined) : query && !error ? <p role="status">Memuat laboratorium…</p> : null}
  </>;
}
