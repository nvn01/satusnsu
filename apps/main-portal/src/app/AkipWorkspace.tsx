"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Info, RefreshCw } from "lucide-react";
import { akipDisplayValue, akipHref, akipMonths, akipQuery, akipReadonlyAccess, akipScopeLabel, akipSections, type AkipAccessResponse, type AkipFilters, type AkipKind, type AkipSection, type AkipSummary } from "../lib/akip";
import { AkipMessage, AkipPanel, useAkipResource } from "./AkipShared";
import AkipImports from "./AkipImports";
import AkipRecords from "./AkipRecords";
import AkipIndicators from "./AkipIndicators";
import AkipOverview from "./AkipOverview";
import styles from "./akip.module.css";

function PublishedCoverage({ summary, kinds, section }: { summary: AkipSummary; kinds: AkipKind[]; section: "ro" | "evidence" }) {
  const rows = summary.coverage.filter(row => section === "ro" ? row.kind.startsWith("RO_") : row.kind !== "INDICATOR" && !row.kind.startsWith("RO_"));
  const roRows = section === "ro" ? summary.roSummary || [] : [];
  return <section>
    {roRows.length > 0 && <><div className={styles.tableWrap}><table className={styles.table}><caption>RO dikelompokkan menurut periode, satuan, dan tahap yang sama.</caption><thead><tr><th scope="col">RO / komponen</th><th scope="col">Organisasi / periode</th><th scope="col">Jenis / tahap</th><th scope="col" className={styles.valueCell}>Rencana</th><th scope="col" className={styles.valueCell}>Realisasi</th><th scope="col" className={styles.valueCell}>Rekaman</th></tr></thead><tbody>{roRows.map(row => <tr key={[row.scope, row.period, row.kind, row.roCode, row.componentCode, row.unit, row.stage].join(":")}><th scope="row">{row.roCode || "Kode belum tercatat"}<small>{row.componentCode || "Komponen belum dicantumkan"}</small></th><td>{akipScopeLabel(row.scope)}<small>{row.period || summary.year}</small></td><td>{kinds.find(kind => kind.code === row.kind)?.label || row.kind}<small>{row.stage || "Tahap belum ditentukan"}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.planned, row.unit)}<small>{row.unit || "Satuan belum tercatat"}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.realized, row.unit)}<small>{row.unit}</small></td><td className={styles.valueCell}>{row.records.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div><p className={styles.sourceNote}>Pagu, pengajuan, SPP dan SP2D dibaca menurut tahap masing-masing. Nilai yang belum tersedia tetap kosong.</p></>}
    {rows.length > 0 && <><div className={styles.sectionHead}><h3>Rekaman dipublikasikan</h3></div><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Jenis data</th><th scope="col">Organisasi</th><th scope="col" className={styles.valueCell}>Jumlah rekaman</th></tr></thead><tbody>{rows.map(row => <tr key={row.scope + ":" + row.kind}><th scope="row">{kinds.find(kind => kind.code === row.kind)?.label || row.kind}</th><td>{akipScopeLabel(row.scope)}</td><td className={styles.valueCell}>{row.count.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div></>}
    {!rows.length && !roRows.length && <div className={styles.emptyState}><h3>Belum ada data yang dipublikasikan</h3><p>Data pada organisasi dan periode ini akan tampil setelah ditinjau dan dipublikasikan oleh Tim AKIP.</p></div>}
    <p className={styles.sourceNote}>Jumlah rekaman tidak menunjukkan skor kepatuhan. Setiap jenis data memiliki satuan dan cakupan tersendiri.</p>
  </section>;
}

export default function AkipWorkspace({ section = "overview", initialYear, initialPeriod = "", initialScope = "" }: { section?: AkipSection; initialYear?: number; initialPeriod?: string; initialScope?: string }) {
  const router = useRouter();
  const [filters, setFilters] = useState<AkipFilters>({ year: initialYear || new Date().getFullYear(), period: initialPeriod, scope: initialScope });
  const [refresh, setRefresh] = useState(0), [showSources, setShowSources] = useState(false);
  const accessResource = useAkipResource<AkipAccessResponse>("/api/akip/access", refresh), config = accessResource.data;
  const access = config?.access || akipReadonlyAccess;
  const scope = filters.scope && access.scopes.includes(filters.scope) ? filters.scope : access.scopes.length === 1 ? access.scopes[0] : "";
  const effectiveFilters = { ...filters, scope };
  const currentSection = access.aggregateOnly && section === "imports" ? "overview" : section;
  const needsSummary = ["overview", "indicators"].includes(currentSection) || access.aggregateOnly || showSources;
  const summaryResource = useAkipResource<AkipSummary>(config?.access.canRead && needsSummary ? "/api/akip/summary?" + akipQuery(effectiveFilters) : null, refresh), summary = summaryResource.data;
  const years = [...new Set([...(config?.years || []), filters.year])].sort((a, b) => b - a);
  const page = akipSections.find(item => item.code === currentSection)!;
  const publishedOnly = access.aggregateOnly && currentSection !== "overview";
  const title = publishedOnly && currentSection === "indicators" ? "Indikator Kinerja" : page.label;
  function reload() { setRefresh(value => value + 1); }
  function change(key: keyof AkipFilters, value: string) {
    const next = key === "year" ? { ...filters, year: Number(value), period: "" } : { ...filters, [key]: value };
    setFilters(next); router.replace(akipHref(currentSection, next), { scroll: false });
  }
  const resourceKey = akipQuery(effectiveFilters);
  return <section className={styles.page} aria-busy={accessResource.busy || summaryResource.busy}>
    <header className={styles.header}><div><h1>{title}</h1><p className={styles.subtle}>{publishedOnly ? "Publikasi kinerja sesuai organisasi dan periode pilihan." : page.description}</p></div><div className={styles.actions}><button type="button" disabled={!config?.access.canRead} onClick={() => setShowSources(true)}><Info size={15} aria-hidden="true" />Sumber data</button><button type="button" className={styles.iconButton} aria-label="Muat ulang data AKIP" title="Muat ulang data" disabled={accessResource.busy || summaryResource.busy} onClick={reload}><RefreshCw size={16} aria-hidden="true" /></button></div></header>
    <AkipMessage busy={accessResource.busy && !config} error={accessResource.error} />
    {config?.access.canRead && <>
      <div className={styles.filters}>
        {currentSection !== "imports" && <label>Organisasi<select value={scope} disabled={access.scopes.length <= 1} onChange={event => change("scope", event.target.value)}>{access.scopes.length > 1 && <option value="">Semua organisasi</option>}{access.scopes.map(value => <option key={value} value={value}>{akipScopeLabel(value)}</option>)}</select></label>}
        <label>Tahun<select value={filters.year} onChange={event => change("year", event.target.value)}>{years.map(year => <option key={year} value={year}>{year}</option>)}</select></label>
        {currentSection !== "imports" && <label>Periode<select value={filters.period} onChange={event => change("period", event.target.value)}><option value="">Semua bulan</option>{akipMonths.map((month, index) => <option key={month} value={`${filters.year}-${String(index + 1).padStart(2, "0")}`}>{month}</option>)}</select></label>}
        <span className={styles.filterHint}>{currentSection === "imports" ? "Riwayat seluruh unggahan tim pada tahun pilihan." : filters.period ? "Termasuk rekaman tahunan." : "Menampilkan seluruh periode pada tahun pilihan."}</span>
      </div>
      {currentSection !== "imports" && needsSummary && <AkipMessage busy={summaryResource.busy && !summary} error={summaryResource.error} />}
      {currentSection === "overview" && summary && <AkipOverview summary={summary} filters={effectiveFilters} />}
      {currentSection === "indicators" && summary && <AkipIndicators key={resourceKey} summary={summary} config={config} filters={effectiveFilters} busy={summaryResource.busy} onChanged={reload} />}
      {(currentSection === "ro" || currentSection === "evidence") && (access.aggregateOnly ? summary && <PublishedCoverage summary={summary} kinds={config.kinds} section={currentSection} /> : <AkipRecords key={currentSection + resourceKey} section={currentSection} access={access} kinds={config.kinds} filters={effectiveFilters} refresh={refresh} onChanged={reload} />)}
      {currentSection === "imports" && !access.aggregateOnly && <AkipImports key={resourceKey} access={access} templates={config.templates} kinds={config.kinds} filters={effectiveFilters} refresh={refresh} onChanged={reload} />}
    </>}
    {config && !config.access.canRead && <p className={styles.empty}>Akun ini belum memiliki akses AKIP.</p>}
    {showSources && <AkipPanel title="Sumber dan cakupan AKIP" onClose={() => setShowSources(false)}><AkipMessage busy={summaryResource.busy} error={summaryResource.error} />{summary && <><p className={styles.subtle}>Tahun {summary.year}{summary.period ? " · " + summary.period : ""} · {akipScopeLabel(summary.scope)}</p>{summary.notices.map((note, index) => <p className={styles.notice} key={index}>{note}</p>)}<h3>Referensi sumber</h3>{summary.sourceReferences.length ? <ul className={styles.eventList}>{summary.sourceReferences.map((source, index) => <li key={index}>{source}</li>)}</ul> : <p className={styles.empty}>Referensi sumber belum tersedia pada publikasi ini.</p>}<p className={styles.sourceNote}>Waktu pembacaan aplikasi bukan batas cakupan sumber. Data kosong, nol terkonfirmasi, dan nilai yang masih perlu review mengikuti statusnya.</p></>}</AkipPanel>}
  </section>;
}
