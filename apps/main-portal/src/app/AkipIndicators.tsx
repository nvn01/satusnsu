"use client";

import { useState } from "react";
import { ArrowUpRight, Download, Plus, Search } from "lucide-react";
import { akipDownload } from "../lib/akip-api";
import { akipDisplayValue, akipFilterIndicators, akipQuery, akipRecordValues, akipScopeLabel, type AkipAccessResponse, type AkipFilters, type AkipIndicator, type AkipRecord, type AkipSummary } from "../lib/akip";
import { AkipPagination, AkipStatus } from "./AkipShared";
import AkipEditor from "./AkipEditor";
import AkipRecordDetails, { AkipIndicatorDetails } from "./AkipRecordDetails";
import styles from "./akip.module.css";

export default function AkipIndicators({ summary, config, filters, busy, onChanged }: { summary: AkipSummary; config: AkipAccessResponse; filters: AkipFilters; busy: boolean; onChanged: () => void }) {
  const [search, setSearch] = useState(""), [state, setState] = useState(""), [page, setPage] = useState(1);
  const [detail, setDetail] = useState<string | null>(null), [indicator, setIndicator] = useState<AkipIndicator | null>(null), [editing, setEditing] = useState<AkipRecord | "new" | null>(null);
  const [downloading, setDownloading] = useState(false), [error, setError] = useState(""), [message, setMessage] = useState("");
  const operational = !config.access.aggregateOnly;
  const rows = akipFilterIndicators(summary.indicators, search, state), pageSize = 6;
  const currentPage = Math.min(page, Math.max(1, Math.ceil(rows.length / pageSize)));
  const visible = rows.slice((currentPage - 1) * pageSize, currentPage * pageSize);
  function open(item: AkipIndicator) { if (operational) setDetail(item.id); else setIndicator(item); }
  async function download() {
    if (downloading) return;
    setDownloading(true); setError("");
    try { await akipDownload("/api/akip/export?" + akipQuery(filters, { kind: "INDICATOR" }), `AKIP-Indikator-${filters.year}.xlsx`); setMessage("Excel seluruh indikator pada organisasi dan periode pilihan telah diunduh. Pencarian dan status hanya menyaring tabel."); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Ekspor belum tersedia."); }
    finally { setDownloading(false); }
  }
  return <section aria-label="Daftar indikator PK dan IKU">
    <div className={styles.registerTools}>
      <label className={styles.searchField}><span className={styles.visuallyHidden}>Cari indikator</span><Search size={16} aria-hidden="true" /><input type="search" placeholder="Cari nama atau kode indikator" value={search} maxLength={200} onChange={event => { setSearch(event.target.value); setPage(1); }} /></label>
      {operational && <label className={styles.statusFilter}><span className={styles.visuallyHidden}>Status indikator</span><select value={state} onChange={event => { setState(event.target.value); setPage(1); }}><option value="">Semua status</option><option value="DRAFT">Draf</option><option value="VERIFIED">Terverifikasi</option><option value="REJECTED">Ditolak</option><option value="PUBLISHED">Dipublikasikan</option></select></label>}
      <div className={styles.actions}><button type="button" disabled={busy || downloading} onClick={() => void download()}><Download size={15} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button>{config.access.canEdit && <button type="button" className={styles.primary} onClick={() => setEditing("new")}><Plus size={15} aria-hidden="true" />Tambah indikator</button>}</div>
    </div>
    {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
    <p className={styles.registerNote}>{operational ? "Nilai sumber berasal dari workbook. Realisasi resmi memakai versi yang telah dipublikasikan." : "Target dan realisasi mengikuti versi yang telah dipublikasikan."}</p>
    {visible.length ? <div className={styles.tableWrap}><table className={`${styles.table} ${styles.indicatorTable}`}><thead><tr><th scope="col">Indikator PK / IKU</th><th scope="col" className={styles.valueCell}>Target</th>{operational && <th scope="col" className={styles.valueCell}>Nilai sumber</th>}<th scope="col" className={styles.valueCell}>Realisasi resmi</th><th scope="col">{operational ? "Status versi terkini" : "Status"}</th><th scope="col"><span className={styles.visuallyHidden}>Rincian</span></th></tr></thead><tbody>{visible.map(item => {
      const values = akipRecordValues(item);
      return <tr key={item.id}><td className={styles.indicatorName}><small>{item.code} · {akipScopeLabel(item.scope)} · {item.period || item.year}</small><button type="button" className={styles.indicatorLink} onClick={() => open(item)}><span>{item.title}</span></button></td><td className={styles.valueCell}>{akipDisplayValue(item.target ?? item.targetText, item.unit)}<small>{item.unit}</small></td>{operational && <td className={styles.valueCell}>{values.reported}<small>{item.unit}</small></td>}<td className={styles.valueCell}>{values.verified}<small>{item.achievement !== null ? `Capaian ${values.achievement}` : "Capaian belum tersedia"}</small></td><td><AkipStatus value={item.validationState} /></td><td><button type="button" className={styles.iconButton} aria-label={`Buka rincian ${item.code} ${akipScopeLabel(item.scope)}`} onClick={() => open(item)}><ArrowUpRight size={16} aria-hidden="true" /></button></td></tr>;
    })}</tbody></table></div> : <div className={styles.emptyState}><h3>{search || state ? "Tidak ada indikator yang cocok" : "Belum ada indikator pada periode ini"}</h3><p>{search || state ? "Ubah pencarian atau status untuk melihat indikator lainnya." : operational ? "Unggah workbook melalui Impor Excel atau tambahkan indikator beserta sumbernya." : "Indikator akan tampil setelah versi terverifikasi dipublikasikan."}</p>{(search || state) && <button type="button" onClick={() => { setSearch(""); setState(""); setPage(1); }}>Hapus pencarian & status</button>}</div>}
    <AkipPagination page={currentPage} pageSize={pageSize} total={rows.length} busy={busy} onPage={setPage} />
    {detail && <AkipRecordDetails key={detail} id={detail} onClose={() => setDetail(null)} onEdit={record => { setDetail(null); setEditing(record); }} onChanged={onChanged} />}
    {indicator && <AkipIndicatorDetails item={indicator} onClose={() => setIndicator(null)} />}
    {editing && <AkipEditor record={editing === "new" ? null : editing} access={config.access} kinds={config.kinds} filters={filters} onClose={() => setEditing(null)} onSaved={id => { setEditing(null); setDetail(id); setMessage("Indikator tersimpan sebagai draf untuk review."); onChanged(); }} />}
  </section>;
}
