"use client";
import Link from "./PortalRouting";
import { useState } from "react";
import { ArrowRight, FolderOpen, Plus } from "lucide-react";
import { akipDate, akipHref, akipQuery, akipReviewState, akipScopeLabel, type AkipAccess, type AkipFilters, type AkipKind, type AkipRecord, type AkipWorkbench } from "../lib/akip";
import { AkipMessage, AkipStatus, useAkipResource } from "./AkipShared";
import AkipRecordDetails from "./AkipRecordDetails";
import AkipEditor from "./AkipEditor";
import styles from "./akip.module.css";

export default function AkipDailyWork({ access, filters, kinds, onChanged }: { access: AkipAccess; filters: AkipFilters; kinds: AkipKind[]; onChanged: () => void }) {
  const [state, setState] = useState(""), [kindToAdd, setKindToAdd] = useState("EVENT"), [detail, setDetail] = useState<string | null>(null), [editing, setEditing] = useState<AkipRecord | string | null>(null), [refresh, setRefresh] = useState(0);
  const resource = useAkipResource<AkipWorkbench>("/api/akip/workbench?" + akipQuery(filters, {state}), refresh), data=resource.data;
  function changed() { setRefresh(n=>n+1); onChanged(); }
  const kindsToAdd = ["EVENT","NARASUMBER","PUBLICATION","RO_ACTIVITY","GUIDE","ILC","RISK","RECALIBRATION"];
  return <section className={styles.dailyWork} aria-labelledby="akip-work-heading">
    <div className={styles.toolbar}><div><h2 id="akip-work-heading">Lanjutkan pekerjaan</h2><p className={styles.subtle}>Lengkapi pencatatan dan bukti sebelum mengajukan review.</p></div><Link className={styles.button} href={akipHref("documents",filters)}><FolderOpen size={15} aria-hidden="true" />Berkas AKIP</Link></div>
    {access.canEdit && <div className={styles.quickAdd}><label>Jenis pekerjaan<select value={kindToAdd} onChange={event => setKindToAdd(event.target.value)}>{kindsToAdd.map(kind => <option key={kind} value={kind}>{kinds.find(item=>item.code===kind)?.label || kind}</option>)}</select></label><button className={styles.primary} type="button" onClick={()=>setEditing(kindToAdd)}><Plus size={15} aria-hidden="true" />Tambah pekerjaan</button></div>}
    <div className={styles.importFilters} role="group" aria-label="Status pekerjaan"><button type="button" aria-pressed={state===""} onClick={()=>setState("")}>Perlu dilanjutkan</button>{["DRAFT","PENDING","REJECTED","VERIFIED"].map(value=><button type="button" key={value} aria-pressed={state===value} onClick={()=>setState(value)}>{akipReviewState(value)} <strong>{data?.counts[value]?.toLocaleString("id-ID") ?? "—"}</strong></button>)}</div>
    <AkipMessage busy={resource.busy && !data} error={resource.error} />
    {data && (data.rows.length ? <div className={styles.tableWrap}><table className={`${styles.table} ${styles.workTable}`}><thead><tr><th scope="col">Pekerjaan / jenis</th><th scope="col">Organisasi</th><th scope="col">Review</th><th scope="col">Aksi</th></tr></thead><tbody>{data.rows.slice(0, 4).map(row=><tr key={row.id}><td className={styles.titleCell}><strong>{row.title}</strong><small>{kinds.find(kind=>kind.code===row.kind)?.label || row.kind} · {row.period || row.year}</small></td><td data-label="Organisasi">{akipScopeLabel(row.scope)}<small>{row.data.laboratory}</small></td><td data-label="Review AKIP"><AkipStatus value={row.state} /><small>{akipDate(row.updatedAt)}</small></td><td><button type="button" disabled={resource.busy} aria-label={(row.state==="REJECTED" ? "Lihat perbaikan " : row.state==="DRAFT" ? "Lengkapi " : "Buka ") + row.title} onClick={()=>setDetail(row.id)}>{row.state==="REJECTED" ? "Lihat perbaikan" : row.state==="DRAFT" ? "Lengkapi" : "Buka"}</button></td></tr>)}</tbody></table></div> : <p className={styles.empty}>Tidak ada pekerjaan pada status dan periode ini. Buka daftar lengkap untuk melihat status lainnya.</p>)}
    {data && <div className={styles.workFooter}><p className={styles.subtle}>Pratinjau hingga 4 pekerjaan. Buka daftar lengkap:</p><nav aria-label="Daftar lengkap pekerjaan AKIP"><Link href={akipHref("indicators",filters)}>Indikator<ArrowRight size={14} aria-hidden="true" /></Link><Link href={akipHref("ro",filters) + (state ? `&state=${state}` : "")}>Rencana & realisasi<ArrowRight size={14} aria-hidden="true" /></Link><Link href={akipHref("evidence",filters) + (state ? `&state=${state}` : "")}>Data dukung<ArrowRight size={14} aria-hidden="true" /></Link></nav></div>}
    {detail && <AkipRecordDetails key={detail} id={detail} onClose={()=>setDetail(null)} onEdit={record=>{setDetail(null);setEditing(record);}} onChanged={changed} />}
    {editing && <AkipEditor key={typeof editing==="string" ? editing : editing.id} record={typeof editing==="string" ? null : editing} initialKind={typeof editing==="string" ? editing : editing.kind} access={access} kinds={kinds} filters={filters} onClose={()=>setEditing(null)} onSaved={id=>{setEditing(null);setDetail(id);changed();}} />}
  </section>;
}
