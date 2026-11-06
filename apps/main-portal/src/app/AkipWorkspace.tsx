"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { RefreshCw } from "lucide-react";
import { akipDisplayValue, akipHref, akipMonths, akipQuery, akipReadonlyAccess, akipScopeLabel, akipSections, type AkipAccessResponse, type AkipFilters, type AkipKind, type AkipSection, type AkipSummary } from "../lib/akip";
import { AkipMessage, useAkipResource } from "./AkipShared";
import AkipImports from "./AkipImports";
import AkipRecords from "./AkipRecords";
import AkipIndicators from "./AkipIndicators";
import AkipOverview from "./AkipOverview";
import AkipAttachments from "./AkipAttachments";
import { WorkspaceHeading } from "./WorkspaceLayout";
import layout from "./workspace-layout.module.css";
import styles from "./akip.module.css";

function PublishedCoverage({ summary, kinds, section }: { summary: AkipSummary; kinds: AkipKind[]; section: "ro" | "evidence" }) {
  const rows = summary.coverage.filter(row => section === "ro" ? row.kind.startsWith("RO_") : row.kind !== "INDICATOR" && !row.kind.startsWith("RO_"));
  const roRows = section === "ro" ? summary.roSummary || [] : [];
  return <section>
    {roRows.length > 0 && <div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">RO / komponen</th><th scope="col">Organisasi / periode</th><th scope="col">Jenis / tahap</th><th scope="col" className={styles.valueCell}>Rencana</th><th scope="col" className={styles.valueCell}>Realisasi</th><th scope="col" className={styles.valueCell}>Rekaman</th></tr></thead><tbody>{roRows.map(row => <tr key={[row.scope, row.period, row.kind, row.roCode, row.componentCode, row.unit, row.stage].join(":")}><th scope="row">{row.roCode || "Kode belum tercatat"}<small>{row.componentCode || "Komponen belum dicantumkan"}</small></th><td>{akipScopeLabel(row.scope)}<small>{row.period || summary.year}</small></td><td>{kinds.find(kind => kind.code === row.kind)?.label || row.kind}<small>{row.stage || "Tahap belum ditentukan"}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.planned, row.unit)}<small>{row.unit || "Satuan belum tercatat"}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.realized, row.unit)}<small>{row.unit}</small></td><td className={styles.valueCell}>{row.records.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div>}
    {rows.length > 0 && <><div className={styles.sectionHead}><h3>Rekaman dipublikasikan</h3></div><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Jenis data</th><th scope="col">Organisasi</th><th scope="col" className={styles.valueCell}>Jumlah rekaman</th></tr></thead><tbody>{rows.map(row => <tr key={row.scope + ":" + row.kind}><th scope="row">{kinds.find(kind => kind.code === row.kind)?.label || row.kind}</th><td>{akipScopeLabel(row.scope)}</td><td className={styles.valueCell}>{row.count.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div></>}
    {!rows.length && !roRows.length && <div className={styles.emptyState}><h3>Belum ada data yang dipublikasikan</h3><p>Data pada organisasi dan periode ini akan tampil setelah ditinjau dan dipublikasikan oleh Tim AKIP.</p></div>}
  </section>;
}

export default function AkipWorkspace({ section = "overview", initialYear, initialPeriod = "", initialScope = "" }: { section?: AkipSection; initialYear?: number; initialPeriod?: string; initialScope?: string }) {
  const router = useRouter();
  const params = useSearchParams();
  const [filters, setFilters] = useState<AkipFilters>({ year: initialYear || new Date().getFullYear(), period: initialPeriod, scope: initialScope });
  const [refresh, setRefresh] = useState(0);
  const accessResource = useAkipResource<AkipAccessResponse>("/api/akip/access", refresh), config = accessResource.data;
  const access = config?.access || akipReadonlyAccess;
  const scope = filters.scope && access.scopes.includes(filters.scope) ? filters.scope : access.scopes.length === 1 ? access.scopes[0] : "";
  const effectiveFilters = { ...filters, scope };
  const currentSection = access.aggregateOnly && ["imports","documents"].includes(section) ? "overview" : section;
  const needsSummary = ["overview", "indicators"].includes(currentSection) || access.aggregateOnly;
  const summaryResource = useAkipResource<AkipSummary>(config?.access.canRead && needsSummary ? "/api/akip/summary?" + akipQuery(effectiveFilters) : null, refresh), summary = summaryResource.data;
  const years = [...new Set([...(config?.years || []), filters.year])].sort((a, b) => b - a);
  const page = akipSections.find(item => item.code === currentSection)!;
  const publishedOnly = access.aggregateOnly && currentSection !== "overview";
  const title = publishedOnly && currentSection === "indicators" ? "Indikator Kinerja" : page.label;
  const description = access.aggregateOnly ? currentSection === "overview" ? "Pantau hasil yang dipublikasikan dan cakupan data kinerja organisasi." : currentSection === "indicators" ? "Target, realisasi, dan capaian indikator dari versi yang dipublikasikan." : currentSection === "ro" ? "Rencana dan realisasi RO yang telah dipublikasikan pada cakupan pilihan." : "Cakupan data dukung yang telah dipublikasikan oleh Tim AKIP." : page.description;
  function reload() { setRefresh(value => value + 1); }
  function change(key: keyof AkipFilters, value: string) {
    const next = key === "year" ? { ...filters, year: Number(value), period: "" } : { ...filters, [key]: value };
    const kind = currentSection === "ro" || currentSection === "evidence" ? params.get("kind") : null;
    setFilters(next); router.replace(akipHref(currentSection, next) + (kind ? "&" + new URLSearchParams({ kind }) : ""), { scroll: false });
  }
  const resourceKey = akipQuery(effectiveFilters);
  const yearControl = <label>{currentSection === "imports" ? "Tahun unggahan" : "Tahun"}<select value={filters.year} onChange={event => change("year", event.target.value)}>{years.map(year => <option key={year} value={year}>{year}</option>)}</select></label>;
  return <section className={styles.page} aria-busy={accessResource.busy || summaryResource.busy}>
    <WorkspaceHeading title={title} context="AKIP · Pelaporan kinerja" description={description} tools={<>
      {config?.access.canRead && currentSection !== "imports" && <div className={`${layout.scopeControls} ${styles.scopeSelectors}`} role="group" aria-label="Cakupan data AKIP">
        <label>Organisasi<select value={scope} disabled={access.scopes.length <= 1} onChange={event => change("scope", event.target.value)}>{access.scopes.length > 1 && <option value="">Semua organisasi</option>}{access.scopes.map(value => <option key={value} value={value}>{akipScopeLabel(value)}</option>)}</select></label>
        {currentSection !== "documents" && <>{yearControl}<label>Periode<select value={filters.period} onChange={event => change("period", event.target.value)}><option value="">Semua periode</option>{akipMonths.map((month, index) => <option key={month} value={`${filters.year}-${String(index + 1).padStart(2, "0")}`}>{month}</option>)}</select></label></>}
      </div>}
      <button type="button" className={`${styles.iconButton} ${styles.scopeRefresh}`} aria-label="Muat ulang data AKIP" title="Muat ulang data" disabled={accessResource.busy || summaryResource.busy} onClick={reload}><RefreshCw size={16} aria-hidden="true" /></button>
    </>} />
    <AkipMessage busy={accessResource.busy && !config} error={accessResource.error} />
    {config?.access.canRead && <>
      {currentSection !== "imports" && needsSummary && <AkipMessage busy={summaryResource.busy && !summary} error={summaryResource.error} />}
      {currentSection === "overview" && summary && <AkipOverview summary={summary} filters={effectiveFilters} kinds={config.kinds} onChanged={reload} />}
      {currentSection === "indicators" && summary && <AkipIndicators key={resourceKey} summary={summary} config={config} filters={effectiveFilters} busy={summaryResource.busy} onChanged={reload} />}
      {(currentSection === "ro" || currentSection === "evidence") && (access.aggregateOnly ? summary && <PublishedCoverage summary={summary} kinds={config.kinds} section={currentSection} /> : <AkipRecords key={currentSection + resourceKey} section={currentSection} access={access} kinds={config.kinds} filters={effectiveFilters} refresh={refresh} onChanged={reload} />)}
      {currentSection === "imports" && !access.aggregateOnly && <AkipImports key={resourceKey} access={access} templates={config.templates} kinds={config.kinds} filters={effectiveFilters} refresh={refresh} onChanged={reload} yearControl={yearControl} />}
      {currentSection === "documents" && !access.aggregateOnly && <AkipAttachments key={resourceKey+":"+refresh} access={access} filters={effectiveFilters} years={years} onYearChange={year => change("year", year)} />}
    </>}
    {config && !config.access.canRead && <p className={styles.empty}>Akun ini belum memiliki akses AKIP.</p>}
  </section>;
}
