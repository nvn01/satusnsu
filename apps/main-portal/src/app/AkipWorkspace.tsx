"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Download, Info, Plus, RefreshCw } from "lucide-react";
import { akipDownload } from "../lib/akip-api";
import { akipDate, akipDisplayValue, akipQuery, akipReadonlyAccess, akipRecordValues, akipScopeLabel, akipSections, type AkipAccessResponse, type AkipFilters, type AkipIndicator, type AkipKind, type AkipRecord, type AkipSection, type AkipSummary } from "../lib/akip";
import { AkipMessage, AkipPanel, AkipStatus, useAkipResource } from "./AkipShared";
import AkipImports from "./AkipImports";
import AkipRecords from "./AkipRecords";
import AkipEditor from "./AkipEditor";
import AkipRecordDetails, { AkipIndicatorDetails } from "./AkipRecordDetails";
import styles from "./akip.module.css";

function PublishedCoverage({ summary, kinds, section }: { summary: AkipSummary; kinds: AkipKind[]; section: "ro" | "evidence" }) {
  const rows = summary.coverage.filter(row => section === "ro" ? row.kind.startsWith("RO_") : row.kind !== "INDICATOR" && !row.kind.startsWith("RO_"));
  const roRows = section === "ro" ? summary.roSummary || [] : [];
  return <section><div className={styles.toolbar}><div><h3>{section === "ro" ? "Rencana dan realisasi RO dipublikasikan" : "Cakupan data dukung dipublikasikan"}</h3><p className={styles.subtle}>{summary.period || summary.year} · agregat dalam akses akun</p></div></div>
    {roRows.length > 0 && <><div className={styles.tableWrap}><table className={styles.table}><caption>Kelompok memakai periode, satuan dan tahap yang sama.</caption><thead><tr><th scope="col">RO / komponen</th><th scope="col">Cakupan / periode</th><th scope="col">Jenis / tahap</th><th scope="col" className={styles.valueCell}>Rencana</th><th scope="col" className={styles.valueCell}>Realisasi</th><th scope="col" className={styles.valueCell}>Rekaman</th></tr></thead><tbody>{roRows.map(row => <tr key={[row.scope, row.period, row.kind, row.roCode, row.componentCode, row.unit, row.stage].join(":")}><th scope="row">{row.roCode || "Kode belum tercatat"}<small>{row.componentCode || "Komponen belum dicantumkan"}</small></th><td>{akipScopeLabel(row.scope)}<small>{row.period || summary.year}</small></td><td>{kinds.find(kind => kind.code === row.kind)?.label || row.kind}<small>{row.stage || "Tahap belum ditentukan"}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.planned, row.unit)}<small>{row.unit || "Satuan belum tercatat"}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.realized, row.unit)}<small>{row.unit}</small></td><td className={styles.valueCell}>{row.records.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div><p className={styles.sourceNote}>Nilai yang belum dinormalisasi atau belum tersedia tetap kosong. Pagu, pengajuan, SPP dan SP2D dibaca menurut tahap masing-masing.</p></>}
    {rows.length > 0 && <><div className={styles.sectionHead}><h3>Cakupan rekaman</h3></div><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Jenis rekaman</th><th scope="col">Cakupan</th><th scope="col" className={styles.valueCell}>Rekaman dipublikasikan</th></tr></thead><tbody>{rows.map(row => <tr key={row.scope + ":" + row.kind}><th scope="row">{kinds.find(kind => kind.code === row.kind)?.label || row.kind}</th><td>{akipScopeLabel(row.scope)}</td><td className={styles.valueCell}>{row.count.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div></>}
    {!rows.length && !roRows.length && <p className={styles.empty}>Belum ada publikasi pada kelompok dan periode ini. Kelengkapan belum dapat dinilai dari data yang belum dilaporkan.</p>}
    <p className={styles.sourceNote}>Jumlah menunjukkan identitas rekaman yang dipublikasikan. Setiap jenis memiliki satuan dan cakupan tersendiri; angka ini tidak membentuk skor kepatuhan atau jumlah kegiatan lintas jenis.</p>
  </section>;
}

function Overview({ summary, onOpen }: { summary: AkipSummary; onOpen: (item: AkipIndicator) => void }) {
  const operational = !summary.access.aggregateOnly;
  return <>
    <div className={styles.stats}><div className={styles.stat}><strong>{summary.counts.published.toLocaleString("id-ID")}</strong><span>rekaman dipublikasikan</span></div>{operational && <><div className={styles.stat}><strong>{summary.counts.reviewRequired.toLocaleString("id-ID")}</strong><span>perlu review</span></div><div className={styles.stat}><strong>{summary.counts.imports.toLocaleString("id-ID")}</strong><span>unggahan</span></div></>}</div>
    <div className={styles.toolbar}><div><h3>Perjanjian Kinerja & IKU</h3><p className={styles.subtle}>Enam indikator direktorat · lima indikator deputi · definisi mengikuti organisasi dan versi sumber</p></div></div>
    {summary.indicators.length ? <div className={styles.tableWrap}><table className={styles.table}><caption>Realisasi dan capaian memakai versi terverifikasi yang dipublikasikan.</caption><thead><tr><th scope="col">Indikator</th><th scope="col" className={styles.valueCell}>Target</th>{operational && <th scope="col" className={styles.valueCell}>Terlapor</th>}<th scope="col" className={styles.valueCell}>Realisasi</th><th scope="col" className={styles.valueCell}>Capaian</th><th scope="col">Status</th><th scope="col">Aksi</th></tr></thead><tbody>{summary.indicators.map(item => { const values = akipRecordValues(item); return <tr key={item.id}><td className={styles.titleCell}><strong className={styles.recordTitle}>{item.title}</strong><small>{item.code} · {akipScopeLabel(item.scope)} · {item.period || item.year}</small></td><td className={styles.valueCell}>{akipDisplayValue(item.target ?? item.targetText, item.unit)}<small>{item.unit}</small></td>{operational && <td className={styles.valueCell}>{values.reported}</td>}<td className={styles.valueCell}>{values.verified}</td><td className={styles.valueCell}>{values.achievement}</td><td><AkipStatus value={item.validationState} /><small>Sumber sampai {akipDate(item.sourceCutoff)}</small></td><td><button type="button" onClick={() => onOpen(item)}>{operational ? "Review / rincian" : "Rincian"}</button></td></tr>; })}</tbody></table></div> : <p className={styles.empty}>{operational ? "Belum ada indikator pada cakupan ini. Periksa workbook PK atau tambahkan indikator beserta definisi dan sumbernya." : "Belum ada indikator yang dipublikasikan pada periode ini. Nilai yang belum tersedia tetap kosong."}</p>}
    <p className={styles.sourceNote}>Ketepatan waktu, bobot progres tahunan dan persentase capaian dibaca sesuai definisinya. Nilai kategori seperti tingkat SPIP tidak diberi persentase otomatis.</p>
  </>;
}

export default function AkipWorkspace({ section = "overview", initialYear, initialPeriod = "", initialScope = "" }: { section?: AkipSection; initialYear?: number; initialPeriod?: string; initialScope?: string }) {
  const router = useRouter();
  const [filters, setFilters] = useState<AkipFilters>({ year: initialYear || new Date().getFullYear(), period: initialPeriod, scope: initialScope }), [refresh, setRefresh] = useState(0), [showSources, setShowSources] = useState(false), [message, setMessage] = useState(""), [error, setError] = useState(""), [downloading, setDownloading] = useState(false), [detail, setDetail] = useState<string | null>(null), [indicator, setIndicator] = useState<AkipIndicator | null>(null), [editing, setEditing] = useState<AkipRecord | "new" | null>(null);
  const accessResource = useAkipResource<AkipAccessResponse>("/api/akip/access", refresh), config = accessResource.data;
  const access = config?.access || akipReadonlyAccess;
  const scope = filters.scope && access.scopes.includes(filters.scope) ? filters.scope : access.scopes.length === 1 ? access.scopes[0] : "";
  const effectiveFilters = { ...filters, scope };
  const summaryResource = useAkipResource<AkipSummary>(config?.access.canRead ? "/api/akip/summary?" + akipQuery(effectiveFilters) : null, refresh), summary = summaryResource.data;
  const currentSection = access.aggregateOnly && section === "imports" ? "overview" : section;
  const visibleSections = akipSections.filter(item => !access.aggregateOnly || item.code !== "imports");
  const years = [...new Set([...(config?.years || []), filters.year])].sort((a, b) => b - a);
  function reload() { setRefresh(value => value + 1); }
  function change(key: keyof AkipFilters, value: string) { const next = key === "year" ? { ...filters, year: Number(value), period: "" } : { ...filters, [key]: value }; setFilters(next); setMessage(""); setError(""); setDetail(null); setIndicator(null); router.replace(`/akip/${currentSection}?${akipQuery(next)}`, { scroll: false }); }
  async function download() {
    if (downloading) return; setDownloading(true); setError("");
    try { await akipDownload("/api/akip/export?" + akipQuery(effectiveFilters, currentSection === "overview" ? { kind: "INDICATOR" } : {}), `AKIP-${filters.year}.xlsx`); setMessage("Unduhan Excel sesuai cakupan dan periode telah dimulai."); }
    catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Ekspor belum dapat dibuat."); }
    finally { setDownloading(false); }
  }
  const resourceKey = akipQuery(effectiveFilters);
  return <section className={styles.page} aria-busy={accessResource.busy || summaryResource.busy}>
    <div className={styles.header}><div><h2>AKIP</h2><p className={styles.subtle}>{access.aggregateOnly ? "Capaian kinerja dan cakupan publikasi sesuai akses akun." : "Target, realisasi, bukti dukung dan review data kinerja."}</p></div><div className={styles.actions}><button type="button" disabled={!summary} onClick={() => setShowSources(true)}><Info size={15} aria-hidden="true" />Sumber & cakupan</button><button type="button" disabled={accessResource.busy || summaryResource.busy} onClick={reload}><RefreshCw size={15} aria-hidden="true" />Muat ulang</button></div></div>
    <AkipMessage busy={accessResource.busy && !config} error={accessResource.error} />
    {config?.access.canRead && <>
      <div className={styles.filters}><label>Tahun<select value={filters.year} onChange={event => change("year", event.target.value)}>{years.map(year => <option key={year} value={year}>{year}</option>)}</select></label><label>Periode laporan<input type="month" value={filters.period} min={`${filters.year}-01`} max={`${filters.year}-12`} onChange={event => change("period", event.target.value)} /><small className={styles.subtle}>Kosong untuk seluruh periode tahun ini.</small></label><label>Cakupan<select value={scope} disabled={access.scopes.length <= 1} onChange={event => change("scope", event.target.value)}>{access.scopes.length > 1 && <option value="">Seluruh akses</option>}{access.scopes.map(value => <option key={value} value={value}>{akipScopeLabel(value)}</option>)}</select></label></div>
      <nav className={styles.tabs} aria-label="Bagian AKIP">{visibleSections.map(item => <Link key={item.code} aria-current={item.code === currentSection ? "page" : undefined} href={`/akip/${item.code}?${resourceKey}`}>{item.label}</Link>)}</nav>
      {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
      {currentSection !== "imports" && <AkipMessage busy={summaryResource.busy && !summary} error={summaryResource.error} />}
      {currentSection === "overview" && summary && <><div className={styles.toolbar}><p className={styles.subtle}>{akipScopeLabel(scope)} · {filters.period || filters.year}</p><div className={styles.actions}><button type="button" disabled={downloading || summaryResource.busy} onClick={() => void download()}><Download size={14} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button>{access.canEdit && <button type="button" className={styles.primary} onClick={() => setEditing("new")}><Plus size={14} aria-hidden="true" />Tambah indikator</button>}</div></div><Overview summary={summary} onOpen={item => { if (access.aggregateOnly) setIndicator(item); else setDetail(item.id); }} /></>}
      {(currentSection === "ro" || currentSection === "evidence") && (access.aggregateOnly ? summary && <PublishedCoverage summary={summary} kinds={config.kinds} section={currentSection} /> : <AkipRecords key={currentSection + resourceKey} section={currentSection} access={access} kinds={config.kinds} filters={effectiveFilters} refresh={refresh} onChanged={reload} />)}
      {currentSection === "imports" && !access.aggregateOnly && <AkipImports key={resourceKey} access={access} templates={config.templates} kinds={config.kinds} filters={effectiveFilters} refresh={refresh} onChanged={reload} />}
    </>}
    {config && !config.access.canRead && <p className={styles.empty}>Akun ini belum memiliki akses AKIP.</p>}
    {showSources && summary && <AkipPanel title="Sumber dan cakupan AKIP" onClose={() => setShowSources(false)}><p className={styles.subtle}>Tahun {summary.year}{summary.period ? " · " + summary.period : ""} · {akipScopeLabel(summary.scope)}</p>{summary.notices.map((note, index) => <p className={styles.notice} key={index}>{note}</p>)}<h3>Referensi sumber</h3>{summary.sourceReferences.length ? <ul className={styles.eventList}>{summary.sourceReferences.map((source, index) => <li key={index}>{source}</li>)}</ul> : <p className={styles.empty}>Referensi sumber belum tersedia pada publikasi ini.</p>}<p className={styles.sourceNote}>Waktu pembacaan aplikasi bukan cutoff sumber. Data kosong, nol terkonfirmasi dan nilai yang masih perlu review dipertahankan sesuai statusnya.</p></AkipPanel>}
    {indicator && <AkipIndicatorDetails item={indicator} onClose={() => setIndicator(null)} />}
    {detail && <AkipRecordDetails key={detail} id={detail} onClose={() => setDetail(null)} onEdit={record => { setDetail(null); setEditing(record); }} onChanged={reload} />}
    {editing && config && <AkipEditor record={editing === "new" ? null : editing} access={access} kinds={config.kinds} filters={effectiveFilters} onClose={() => setEditing(null)} onSaved={id => { setEditing(null); setDetail(id); setMessage("Indikator tersimpan sebagai draf untuk review."); reload(); }} />}
  </section>;
}
