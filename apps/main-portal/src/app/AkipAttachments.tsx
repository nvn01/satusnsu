"use client";

import { useRef, useState } from "react";
import { Plus, Search, Upload } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { akipResponse } from "../lib/akip-api";
import { akipDate, akipQuery, akipScopeLabel, type AkipAccess, type AkipAttachment, type AkipAttachmentList, type AkipFilters } from "../lib/akip";
import { AkipMessage, AkipPagination, useAkipResource } from "./AkipShared";
import styles from "./akip.module.css";
import AkipAttachmentDownload from "./AkipAttachmentDownload";

// Also used inside the record editor: no nested form or second modal.
export default function AkipAttachments({ access, filters, onSelect, disabled = false, onBusyChange }: { access: AkipAccess; filters: AkipFilters; onSelect?: (item: AkipAttachment) => void; disabled?: boolean; onBusyChange?: (busy: boolean) => void }) {
  const [page, setPage] = useState(1), [search, setSearch] = useState(""), [query, setQuery] = useState(""), [refresh, setRefresh] = useState(0);
  const [uploadOpen, setUploadOpen] = useState(false), [busy, setBusy] = useState(false), [error, setError] = useState(""), [message, setMessage] = useState("");
  const [scope, setScope] = useState(filters.scope || access.scopes[0] || ""), [year, setYear] = useState(filters.year), [title, setTitle] = useState(""), [file, setFile] = useState<File | null>(null);
  const [allYears,setAllYears] = useState(!!onSelect);
  const retry = useRef({ key: "", id: "" }), fileInput = useRef<HTMLInputElement>(null);
  const resource = useAkipResource<AkipAttachmentList>("/api/akip/attachments?" + akipQuery(filters, { q: query, page, allYears:allYears ? "1" : "" }), refresh), data = resource.data;
  async function upload() {
    if (busy || disabled || !access.canEdit) return;
    setError(""); setMessage("");
    if (!file || !title.trim() || !scope) { setError("Isi judul, organisasi dan pilih berkas."); return; }
    if (!/\.(pdf|png|jpe?g|docx?|xlsx?)$/i.test(file.name) || file.size <= 0 || file.size > 8 * 1024 * 1024) { setError("Pilih PDF, gambar, Word atau Excel, maksimal 8 MiB."); return; }
    const key = JSON.stringify([scope, year, title.trim(), file.name, file.size, file.lastModified]);
    if (retry.current.key !== key) retry.current = { key, id: crypto.randomUUID() };
    setBusy(true); onBusyChange?.(true);
    try {
      const body = new FormData(); body.set("requestId", retry.current.id); body.set("scope", scope); body.set("year", String(year)); body.set("title", title.trim()); body.set("file", file);
      const result = await akipResponse<{ attachment: AkipAttachment; duplicate: boolean }>(await apiFetch("/api/akip/attachments", { method: "POST", credentials: "same-origin", headers: { "X-SatuSNSU-Request": "akip" }, body }));
      setRefresh(value => value + 1); setPage(1); setQuery(""); setSearch(""); if(year!==filters.year)setAllYears(true); setFile(null); setTitle(""); if (fileInput.current) fileInput.current.value = ""; setUploadOpen(false);
      setMessage(result.duplicate ? "Berkas yang sama sudah tersimpan dan dapat digunakan kembali." : "Berkas tersimpan di aplikasi.");
      onSelect?.(result.attachment);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Berkas belum tersimpan."); }
    finally { setBusy(false); onBusyChange?.(false); }
  }
  return <section className={styles.fileLibrary} aria-label={onSelect ? "Pilih berkas pendukung" : "Berkas AKIP"} aria-busy={busy}>
    <div className={styles.toolbar}><div><h3>{onSelect ? "Berkas pendukung" : "Perpustakaan berkas"}</h3><p className={styles.subtle}>Unggah sekali, gunakan kembali pada pekerjaan dalam organisasi yang sama.</p></div>{access.canEdit && <button type="button" disabled={busy || disabled} onClick={() => setUploadOpen(value => !value)} aria-expanded={uploadOpen}><Upload size={14} aria-hidden="true" />Unggah berkas</button>}</div>
    {uploadOpen && <div className={styles.upload}><div className={styles.form}>
      <label>Organisasi<select value={scope} disabled={busy || disabled || !!filters.scope} onChange={event => setScope(event.target.value)}>{access.scopes.filter(item => !onSelect || item === filters.scope).map(item => <option key={item} value={item}>{akipScopeLabel(item)}</option>)}</select></label>
      <label>Tahun arsip<input type="number" min={2000} max={2100} value={year} disabled={busy || disabled} onChange={event => setYear(Number(event.target.value))} /></label>
      <label className={styles.full}>Judul berkas<input value={title} maxLength={240} disabled={busy || disabled} onChange={event => setTitle(event.target.value)} /></label>
      <label className={styles.full}>Berkas<input ref={fileInput} type="file" accept=".pdf,.png,.jpg,.jpeg,.doc,.docx,.xls,.xlsx" disabled={busy || disabled} onChange={event => { const selected = event.target.files?.[0] || null; setFile(selected); retry.current = {key:"",id:""}; if (!title && selected) setTitle(selected.name.slice(0,240)); }} /><small>PDF, PNG, JPG, Word atau Excel · maksimal 8 MiB.</small></label>
    </div><div className={styles.actions}><button type="button" disabled={busy || disabled} onClick={() => setUploadOpen(false)}>Batal unggah</button><button type="button" className={styles.primary} disabled={busy || disabled || !file || !title.trim() || !Number.isInteger(year) || year<2000 || year>2100} onClick={() => void upload()}>{busy ? "Mengunggah…" : onSelect ? "Unggah & gunakan" : "Simpan berkas"}</button></div></div>}
    <div className={styles.recordTools}><label>Tahun berkas<select value={allYears ? "all" : "current"} disabled={busy || disabled} onChange={event=>{setAllYears(event.target.value==="all");setPage(1);}}><option value="current">{filters.year}</option><option value="all">Semua tahun</option></select></label><label className={styles.searchField}>Cari berkas<input type="search" placeholder="Judul atau nama berkas" onKeyDown={event=>{if(event.key==="Enter"){event.preventDefault();setQuery(search.trim());setPage(1);}}} value={search} maxLength={200} disabled={busy || disabled} onChange={event => setSearch(event.target.value)} /></label><button type="button" disabled={busy || disabled} onClick={() => { setQuery(search.trim()); setPage(1); }}><Search size={14} aria-hidden="true" />Cari</button></div>
    {error && <p className={styles.error} role="alert">{error}</p>}{message && <p className={styles.notice} role="status">{message}</p>}
    <AkipMessage busy={resource.busy && !data} error={resource.error} />
    {data && (data.rows.length ? <><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Judul / berkas</th><th scope="col">Arsip</th><th scope="col">Aksi</th></tr></thead><tbody>{data.rows.map(item => <tr key={item.id}><td><strong>{item.title}</strong><small>{item.fileName} · {(item.size/1024/1024).toLocaleString("id-ID",{maximumFractionDigits:2})} MiB</small></td><td>{akipScopeLabel(item.scope)} · {item.year}<small>{akipDate(item.recordedAt)}</small></td><td><div className={styles.actions}><AkipAttachmentDownload id={item.id} name={item.fileName} disabled={busy || disabled} />{onSelect && <button type="button" disabled={busy || disabled} onClick={() => onSelect(item)}><Plus size={14} aria-hidden="true" />Gunakan</button>}</div></td></tr>)}</tbody></table></div><AkipPagination page={data.page} pageSize={data.pageSize} total={data.total} busy={resource.busy || busy || disabled} onPage={setPage} /></> : <p className={styles.empty}>Belum ada berkas pada tahun dan organisasi ini.{access.canEdit ? " Unggah berkas pendukung untuk mulai bekerja di aplikasi." : ""}</p>)}
  </section>;
}
