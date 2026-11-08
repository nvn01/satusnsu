"use client";

import { useState, type FormEvent } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ArrowRight, Download, Plus, Search } from "lucide-react";
import { akipDownload } from "../lib/akip-api";
import { akipDate, akipDisplayValue, akipQuery, akipScopeLabel, akipWorkStatus, type AkipAccess, type AkipFilters, type AkipKind, type AkipRecord, type AkipRecordList } from "../lib/akip";
import { AkipMessage, AkipPagination, AkipStatus, useAkipResource } from "./AkipShared";
import AkipEditor from "./AkipEditor";
import AkipRecordDetails from "./AkipRecordDetails";
import { WorkspaceRegister } from "./WorkspaceLayout";
import layout from "./workspace-layout.module.css";
import styles from "./akip.module.css";

export default function AkipRecords({ section, access, filters, kinds, refresh, onChanged }: { section: "ro" | "evidence"; access: AkipAccess; filters: AkipFilters; kinds: AkipKind[]; refresh: number; onChanged: () => void }) {
  const availableKinds = kinds.filter(item => section === "ro" ? item.code.startsWith("RO_") : item.code !== "INDICATOR" && !item.code.startsWith("RO_"));
  const params = useSearchParams();
  const router = useRouter();
  const [kind, setKind] = useState(params.get("kind") || (section === "ro" ? "RO_ACTIVITY" : "EVENT")), [state, setState] = useState(["DRAFT","PENDING","REJECTED","VERIFIED","PUBLISHED"].includes(params.get("state") || "") ? params.get("state")! : ""), [page, setPage] = useState(1), [search, setSearch] = useState(""), [query, setQuery] = useState(""), [detail, setDetail] = useState<string | null>(/^[0-9a-f-]{36}$/.test(params.get("record") || "") ? params.get("record") : null), [editing, setEditing] = useState<AkipRecord | "new" | null>(params.get("new") === "1" ? "new" : null), [message, setMessage] = useState(""), [error, setError] = useState(""), [downloading, setDownloading] = useState(false);
  const currentKind = availableKinds.some(item => item.code === kind) ? kind : availableKinds[0]?.code || kind;
  const resource = useAkipResource<AkipRecordList>("/api/akip/records?" + akipQuery(filters, { kind: currentKind, q: query, state, page }), refresh), data = resource.data;
  const title = availableKinds.find(item => item.code === currentKind)?.label || currentKind;
  const financial = currentKind === "RO_FINANCE";
  const addLabel = section === "evidence" ? "Tambah data dukung" : financial ? "Tambah realisasi" : "Tambah kegiatan RO";
  function changeKind(next: string) {
    setKind(next); setSearch(""); setQuery(""); setPage(1); setMessage("");
    router.replace(`/akip/${section}?` + akipQuery(filters, { kind: next, state }), { scroll: false });
  }
  async function download() {
    if (downloading) return; setDownloading(true); setError("");
    try { await akipDownload("/api/akip/export?" + akipQuery(filters, { kind: currentKind, q: query, state }), `AKIP-${filters.year}-${currentKind}.xlsx`); setMessage("Unduhan Excel sesuai filter, isian pekerjaan dan daftar bukti telah dimulai."); }
    catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Ekspor belum tersedia."); }
    finally { setDownloading(false); }
  }
  function searchRecords(event: FormEvent<HTMLFormElement>) { event.preventDefault(); setQuery(search.trim()); setPage(1); }
  return <div>
    {section === "ro" && <div className={`${layout.segmented} ${styles.recordModes}`} role="group" aria-label="Jenis data RO">
      {availableKinds.map(item => <button type="button" key={item.code} aria-pressed={currentKind === item.code} onClick={() => changeKind(item.code)}>{item.code === "RO_ACTIVITY" ? "Kegiatan RO" : item.code === "RO_FINANCE" ? "Keuangan RO" : item.label}</button>)}
    </div>}
    <WorkspaceRegister title={title} count={data?.total}
      description={financial ? "Rencana, realisasi, dan tahap sesuai catatan sumber." : section === "ro" ? "Perkembangan kegiatan dan bukti pendukung." : "Rekaman dan bukti pada jenis pekerjaan yang dipilih."}
      actions={<>
        <button type="button" disabled={downloading || resource.busy} onClick={() => void download()}><Download size={14} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button>
        {access.canEdit && <button type="button" className={styles.primary} onClick={() => { setDetail(null); setEditing("new"); }}><Plus size={14} aria-hidden="true" />{addLabel}</button>}
      </>}
      filters={<div className={styles.recordTools}>
        {section === "evidence" && <label className={styles.kindSelect}>Jenis pekerjaan<select value={currentKind} onChange={event => changeKind(event.target.value)} disabled={resource.busy}>{availableKinds.map(item => <option value={item.code} key={item.code}>{item.label}</option>)}</select></label>}
        <form className={styles.inlineFields} onSubmit={searchRecords}><label>Cari pekerjaan<input type="search" value={search} maxLength={200} onChange={event => setSearch(event.target.value)} placeholder="Judul, personel, lab, atau sumber" /></label><button type="submit" disabled={resource.busy}><Search size={14} aria-hidden="true" />Cari</button></form>
        <label>Status review<select value={state} onChange={event => { setState(event.target.value); setPage(1); }} disabled={resource.busy}><option value="">Semua status</option><option value="DRAFT">Draf</option><option value="PENDING">Menunggu review</option><option value="REJECTED">Ditolak</option><option value="VERIFIED">Terverifikasi</option><option value="PUBLISHED">Dipublikasikan</option></select></label>
      </div>}>
    {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
    <AkipMessage busy={resource.busy && !data} error={resource.error} />
    {data && (data.rows.length ? <>
      <div className={styles.tableWrap}><table className={`${styles.table} ${styles.workTable} ${styles.registerTable} ${styles.recordsTable}`} data-financial={financial}>
        <thead><tr><th scope="col">{financial ? "RO / komponen" : "Pekerjaan"}</th><th scope="col">Organisasi / periode</th>{financial ? <><th scope="col" className={styles.valueCell}>Rencana</th><th scope="col" className={styles.valueCell}>Realisasi</th></> : <th scope="col">Perkembangan &amp; bukti</th>}<th scope="col">Review AKIP</th><th scope="col" className={styles.actionColumn}>Aksi</th></tr></thead>
        <tbody>{data.rows.map(row => <tr key={row.id}>
          <td className={styles.titleCell}><strong className={styles.recordTitle}>{row.title}</strong><small>{[...new Set([row.data.roCode, row.data.componentCode, section === "evidence" && row.data.code, row.data.work?.owner || row.data.work?.person].filter(Boolean))].join(" · ")}</small></td>
          <td data-label="Organisasi / periode">{akipScopeLabel(row.scope)}<small>{row.period || row.year}{row.data.laboratory ? " · " + row.data.laboratory : ""}</small></td>
          {financial ? <>
            <td data-label="Rencana" className={styles.valueCell}>{akipDisplayValue(row.data.planned, row.data.unit)}{row.data.planned != null && row.data.unit && <small>{row.data.unit}</small>}</td>
            <td data-label="Realisasi" className={styles.valueCell}>{akipDisplayValue(row.data.realized, row.data.unit)}
              <small>{row.data.status === "BUDGET_MONTHLY_REPORTED" ? "Persentase bulanan terlapor " + akipDisplayValue(row.data.reportedValue, row.data.unit) : akipWorkStatus(row.data.status)}</small>
            </td>
          </> : <td data-label="Perkembangan / bukti">{akipWorkStatus(row.data.status)}<small>{row.data.evidence?.length ? `${row.data.evidence.length} bukti pendukung` : "Bukti belum ditambahkan"}</small></td>}
          <td data-label="Review AKIP"><AkipStatus value={row.state} /><small>{akipDate(row.updatedAt)} · versi {row.revision}</small></td>
          <td><div className={`${styles.actions} ${styles.recordActions}`}><button type="button" disabled={resource.busy} aria-label={"Lihat rincian " + row.title} onClick={() => setDetail(row.id)}>Rincian <ArrowRight size={13} aria-hidden="true" /></button>{access.canEdit && <button type="button" disabled={resource.busy} aria-label={"Edit " + row.title} onClick={() => { setDetail(null); setEditing(row); }}>Edit</button>}</div></td>
        </tr>)}</tbody>
      </table></div>
      <AkipPagination page={data.page} pageSize={data.pageSize} total={data.total} busy={resource.busy} onPage={setPage} />
    </> : <div className={styles.emptyState}><h3>{query || state ? "Tidak ada pekerjaan sesuai filter" : "Belum ada " + title.toLocaleLowerCase("id-ID")}</h3><p>{query || state ? "Ubah pencarian atau status review untuk melihat pekerjaan lainnya." : "Catat pekerjaan pertama beserta perkembangannya. Berkas dapat langsung disimpan di aplikasi."}</p>{(query || state) && <button type="button" onClick={() => { setSearch(""); setQuery(""); setState(""); setPage(1); }}>Reset filter daftar</button>}</div>)}
    </WorkspaceRegister>
    {detail && <AkipRecordDetails key={detail} id={detail} onClose={() => setDetail(null)} onEdit={record => { setDetail(null); setEditing(record); }} onChanged={onChanged} />}
    {editing && <AkipEditor record={editing === "new" ? null : editing} initialKind={currentKind} access={access} kinds={kinds} filters={filters} onClose={() => setEditing(null)} onSaved={id => { setEditing(null); setDetail(id); setMessage("Draf tersimpan dan tersedia untuk review. Riwayat sebelumnya dipertahankan."); onChanged(); }} />}
  </div>;
}
