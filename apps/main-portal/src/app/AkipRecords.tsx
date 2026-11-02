"use client";

import { useState, type FormEvent } from "react";
import { Download, Plus, Search } from "lucide-react";
import { akipDownload } from "../lib/akip-api";
import { akipDate, akipDisplayValue, akipQuery, akipScopeLabel, type AkipAccess, type AkipFilters, type AkipKind, type AkipRecord, type AkipRecordList } from "../lib/akip";
import { AkipMessage, AkipPagination, AkipStatus, useAkipResource } from "./AkipShared";
import AkipEditor from "./AkipEditor";
import AkipRecordDetails from "./AkipRecordDetails";
import styles from "./akip.module.css";

export default function AkipRecords({ section, access, filters, kinds, refresh, onChanged }: { section: "ro" | "evidence"; access: AkipAccess; filters: AkipFilters; kinds: AkipKind[]; refresh: number; onChanged: () => void }) {
  const availableKinds = kinds.filter(item => section === "ro" ? item.code.startsWith("RO_") : item.code !== "INDICATOR" && !item.code.startsWith("RO_"));
  const [kind, setKind] = useState(section === "ro" ? "RO_ACTIVITY" : "EVENT"), [page, setPage] = useState(1), [search, setSearch] = useState(""), [query, setQuery] = useState(""), [detail, setDetail] = useState<string | null>(null), [editing, setEditing] = useState<AkipRecord | "new" | null>(null), [message, setMessage] = useState(""), [error, setError] = useState(""), [downloading, setDownloading] = useState(false);
  const currentKind = availableKinds.some(item => item.code === kind) ? kind : availableKinds[0]?.code || kind;
  const resource = useAkipResource<AkipRecordList>("/api/akip/records?" + akipQuery(filters, { kind: currentKind, q: query, page }), refresh), data = resource.data;
  const title = availableKinds.find(item => item.code === currentKind)?.label || currentKind;
  async function download() {
    if (downloading) return; setDownloading(true); setError("");
    try { await akipDownload("/api/akip/export?" + akipQuery(filters, { kind: currentKind }), `AKIP-${filters.year}-${currentKind}.xlsx`); setMessage("Unduhan Excel sesuai jenis, cakupan dan periode telah dimulai."); }
    catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Ekspor belum tersedia."); }
    finally { setDownloading(false); }
  }
  function searchRecords(event: FormEvent<HTMLFormElement>) { event.preventDefault(); setQuery(search.trim()); setPage(1); }
  return <div>
    <div className={styles.toolbar}><div><h3>{title}</h3><p className={styles.subtle}>{data ? `${data.total.toLocaleString("id-ID")} rekaman pada organisasi dan periode pilihan` : section === "ro" ? "Kegiatan dan anggaran menurut jenis data." : "Catatan dan bukti pendukung pelaporan."}</p></div><div className={styles.actions}><button type="button" disabled={downloading || resource.busy} onClick={() => void download()}><Download size={14} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button>{access.canEdit && <button type="button" className={styles.primary} onClick={() => { setDetail(null); setEditing("new"); }}><Plus size={14} aria-hidden="true" />Tambah data</button>}</div></div>
    <div className={styles.recordTools}><label className={styles.kindSelect}>Jenis data<select value={currentKind} onChange={event => { setKind(event.target.value); setSearch(""); setQuery(""); setPage(1); setMessage(""); }} disabled={resource.busy}>{availableKinds.map(item => <option value={item.code} key={item.code}>{item.label}</option>)}</select></label><form className={styles.inlineFields} onSubmit={searchRecords}><label>Cari rekaman<input type="search" value={search} maxLength={200} onChange={event => setSearch(event.target.value)} placeholder="Judul, kode, atau sumber" /></label><button type="submit" disabled={resource.busy}><Search size={14} aria-hidden="true" />Cari</button></form></div>
    {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
    <AkipMessage busy={resource.busy && !data} error={resource.error} />
    {data && (data.rows.length ? <><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Rekaman</th><th scope="col">Cakupan / periode</th>{section === "ro" ? <><th scope="col" className={styles.valueCell}>Rencana</th><th scope="col" className={styles.valueCell}>Realisasi</th></> : <th scope="col">Bukti dan sumber</th>}<th scope="col">Pencatatan</th><th scope="col">Aksi</th></tr></thead><tbody>{data.rows.map(row => <tr key={row.id}><td className={styles.titleCell}><strong className={styles.recordTitle}>{row.title}</strong><small>{[row.data.roCode, row.data.componentCode, row.data.code].filter(Boolean).join(" · ")}</small></td><td>{akipScopeLabel(row.scope)}<small>{row.period || row.year}{row.data.laboratory ? " · " + row.data.laboratory : ""}</small></td>{section === "ro" ? <><td className={styles.valueCell}>{akipDisplayValue(row.data.planned, row.data.unit)}<small>{row.data.unit}</small></td><td className={styles.valueCell}>{akipDisplayValue(row.data.realized, row.data.unit)}<small>{row.data.status}</small></td></> : <td>{row.data.evidence?.length ? `${row.data.evidence.length} tautan bukti` : "Bukti belum ditautkan"}<small>{row.data.sourceReference || row.source || "Referensi belum dicantumkan"}</small></td>}<td><AkipStatus value={row.state} /><small>Pembaruan {akipDate(row.updatedAt)}</small></td><td><button type="button" onClick={() => setDetail(row.id)}>Rincian</button></td></tr>)}</tbody></table></div><AkipPagination page={data.page} pageSize={data.pageSize} total={data.total} busy={resource.busy} onPage={setPage} /></> : <p className={styles.empty}>{query ? "Tidak ada rekaman yang sesuai dengan pencarian dan filter ini." : "Belum ada rekaman pada jenis dan periode ini. Data dapat ditambahkan atau diperiksa dari unggahan Excel."}</p>)}
    <p className={styles.sourceNote}>{section === "ro" ? "Pagu, pengajuan, SPP dan SP2D mengikuti jenis nilai pada sumber. Tahap anggaran yang berbeda tidak dijumlahkan sebagai satu realisasi." : "Kegiatan yang masih direncanakan, arsip tahun sebelumnya dan bukti terlapor tetap mengikuti periode serta status sumbernya."}</p>
    {detail && <AkipRecordDetails key={detail} id={detail} onClose={() => setDetail(null)} onEdit={record => { setDetail(null); setEditing(record); }} onChanged={onChanged} />}
    {editing && <AkipEditor record={editing === "new" ? null : editing} initialKind={currentKind} access={access} kinds={kinds} filters={filters} onClose={() => setEditing(null)} onSaved={id => { setEditing(null); setDetail(id); setMessage("Draf tersimpan dan tersedia untuk review. Riwayat sebelumnya dipertahankan."); onChanged(); }} />}
  </div>;
}
