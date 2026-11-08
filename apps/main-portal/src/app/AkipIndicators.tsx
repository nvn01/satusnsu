"use client";

import { useState } from "react";
import { ArrowRight, Download, Plus, Search } from "lucide-react";
import { akipDownload } from "../lib/akip-api";
import { akipDisplayValue, akipFilterIndicators, akipQuery, akipRecordValues, akipScopeLabel, type AkipAccessResponse, type AkipFilters, type AkipIndicator, type AkipRecord, type AkipSummary } from "../lib/akip";
import { AkipPagination, AkipStatus } from "./AkipShared";
import AkipEditor from "./AkipEditor";
import AkipRecordDetails, { AkipIndicatorDetails } from "./AkipRecordDetails";
import { WorkspaceRegister } from "./WorkspaceLayout";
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
  return <>
    <WorkspaceRegister title="Rekaman indikator" count={rows.length}
      description={operational ? "Satu baris per indikator dan periode. Nilai sumber dipisahkan dari realisasi terbit." : "Satu baris per indikator dan periode yang dipublikasikan."}
      actions={<><button type="button" disabled={busy || downloading} onClick={() => void download()}><Download size={15} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button>{config.access.canEdit && <button type="button" className={styles.primary} onClick={() => setEditing("new")}><Plus size={15} aria-hidden="true" />Tambah indikator</button>}</>}
      filters={<div className={styles.registerTools}>
        <label className={styles.searchField}><span className={styles.visuallyHidden}>Cari indikator</span><Search size={16} aria-hidden="true" /><input type="search" placeholder="Cari nama atau kode indikator" value={search} maxLength={200} onChange={event => { setSearch(event.target.value); setPage(1); }} /></label>
        {operational && <label className={styles.statusFilter}><span className={styles.visuallyHidden}>Status indikator</span><select value={state} onChange={event => { setState(event.target.value); setPage(1); }}><option value="">Semua status</option><option value="DRAFT">Draf</option><option value="PENDING">Menunggu review</option><option value="VERIFIED">Terverifikasi</option><option value="REJECTED">Ditolak</option><option value="PUBLISHED">Dipublikasikan</option></select></label>}
      </div>}>
    {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
    {visible.length ? <div className={styles.tableWrap}><table className={`${styles.table} ${styles.indicatorTable} ${styles.registerTable}`} data-operational={operational}><thead><tr><th scope="col">Indikator / periode</th><th scope="col" className={styles.valueCell}>Target</th>{operational && <th scope="col" className={styles.valueCell}>Nilai sumber</th>}<th scope="col" className={styles.valueCell}>Realisasi terbit</th><th scope="col">Status &amp; aksi</th></tr></thead><tbody>{visible.map(item => {
      const values = akipRecordValues(item);
      return <tr key={item.id}>
        <td className={styles.indicatorName}><strong className={styles.recordTitle}>{item.title}</strong><small>{[item.code, akipScopeLabel(item.scope), item.period || item.year].filter(Boolean).join(" · ")}</small></td>
        <td className={styles.valueCell} data-label="Target">{akipDisplayValue(item.target ?? item.targetText, item.unit)}<small>{item.unit}</small></td>
        {operational && <td className={styles.valueCell} data-label="Nilai sumber">{values.reported}<small>{item.unit}</small></td>}
        <td className={styles.valueCell} data-label="Realisasi terbit">{values.verified}<small>{item.achievement !== null ? `Capaian ${values.achievement}` : "Capaian belum tersedia"}</small></td>
        <td className={styles.indicatorState}><div className={styles.indicatorReview}><AkipStatus value={item.validationState} /><button type="button" aria-label={`${operational ? "Periksa" : "Rincian"} ${item.title} · ${item.period || item.year}`} onClick={() => open(item)}>{operational ? "Periksa" : "Rincian"}<ArrowRight size={13} aria-hidden="true" /></button></div></td>
      </tr>;
    })}</tbody></table></div> : <div className={styles.emptyState}><h3>{search || state ? "Tidak ada indikator yang cocok" : "Belum ada indikator pada periode ini"}</h3><p>{search || state ? "Ubah pencarian atau status untuk melihat indikator lainnya." : operational ? "Unggah workbook melalui Impor Excel atau tambahkan indikator beserta sumbernya." : "Indikator akan tampil setelah versi terverifikasi dipublikasikan."}</p>{(search || state) && <button type="button" onClick={() => { setSearch(""); setState(""); setPage(1); }}>Hapus pencarian & status</button>}</div>}
    <AkipPagination page={currentPage} pageSize={pageSize} total={rows.length} busy={busy} onPage={setPage} />
    </WorkspaceRegister>
    {detail && <AkipRecordDetails key={detail} id={detail} onClose={() => setDetail(null)} onEdit={record => { setDetail(null); setEditing(record); }} onChanged={onChanged} />}
    {indicator && <AkipIndicatorDetails item={indicator} onClose={() => setIndicator(null)} />}
    {editing && <AkipEditor record={editing === "new" ? null : editing} access={config.access} kinds={config.kinds} filters={filters} onClose={() => setEditing(null)} onSaved={id => { setEditing(null); setDetail(id); setMessage("Indikator tersimpan sebagai draf untuk review."); onChanged(); }} />}
  </>;
}
