"use client";
import { useRouter, useSearchParams } from "./PortalRouting";
import { useEffect, useTransition } from "react";
import Link from "./PortalRouting";
import type { OverviewSummary } from "../lib/sistu-overview";
import { useSistuRequest } from "../lib/use-sistu";
import SistuRecap from "./SistuRecap";
import { changeSubscopeFilter, scopeParameters } from "../lib/sistu-subscopes";
import { SubscopeFilters } from "./SistuSubscopes";
import styles from "./sistu.module.css";
import { servicesSubscopeHref } from "../lib/service-subscopes";

export default function SistuInsights({ unifiedYear = false }: { unifiedYear?: boolean }) {
 const params = useSearchParams(), router = useRouter(), [pending, transition] = useTransition();
 const lab = params.get("lab") || "", year = params.get("year") || "2026";
 const { data, error } = useSistuRequest<OverviewSummary>("/api/sistu/summary?" + new URLSearchParams({ lab, year, directorate: params.get("directorate") || "", ...scopeParameters(params) }));
 const servicesHref = data ? servicesSubscopeHref(params, data.laboratories) : null;
 useEffect(() => { if (params.get("scopeview") === "services" && servicesHref) router.replace(servicesHref, { scroll: false }); }, [params, servicesHref, router]);
 function filter(key: string, value: string) { const next = changeSubscopeFilter(params.toString(), key, value); transition(() => router.replace("/sistu/overview?" + next, { scroll: false })); }
 return <section className={styles.page} aria-label="Insight Sistu laboratorium">
  <div className={styles.toolbar}><h2 className={unifiedYear ? styles.srOnly : undefined}>Rekap Sistu laboratorium</h2>{servicesHref && <Link href={servicesHref}>Layanan per sublingkup →</Link>}</div>
  <div className={styles.filterBar}><SubscopeFilters options={data?.subscopes?.options || []} lab={data?.laboratories.find(l => l.id === lab || l.code === lab)?.id || lab} pending={pending || !data} onChange={filter}><label>Laboratorium<select disabled={pending} value={lab} onChange={e => filter("lab", e.target.value)}><option value="">Seluruh lab dalam akses</option>{data?.laboratories.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label>{!unifiedYear && <label>Tahun data sumber<select disabled={pending} value={year} onChange={e => filter("year", e.target.value)}>{[...new Set([0, Number(year), 2026, ...data?.years || []])].sort((a, b) => b - a).map(y => <option key={y} value={y}>{y === 0 ? "Semua tahun" : y}</option>)}</select></label>}</SubscopeFilters></div>
  {error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat rekap Sistu…</p> : <SistuRecap data={data} year={year} lab={lab} />}
 </section>;
}
